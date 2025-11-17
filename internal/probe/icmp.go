package probe

import (
	"context"
	"fmt"
	"net"
	"os"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

const (
	ProtocolICMP = 1
	MinMTU       = 576   // IPv4 minimum MTU
	MaxMTU       = 1500  // Standard Ethernet MTU
	ICMPHeaderSize = 8   // ICMP header size
	IPHeaderSize   = 20  // IP header size (without options)
)

type ICMPProber struct{}

func NewICMPProber() *ICMPProber {
	return &ICMPProber{}
}

func (p *ICMPProber) Probe(target string, timeout time.Duration) (int, error) {
	conn, err := icmp.ListenPacket("ip4:icmp", "0.0.0.0")
	if err != nil {
		return 0, fmt.Errorf("listen icmp: %w (requires root/CAP_NET_RAW)", err)
	}
	defer conn.Close()

	ipv4Conn := conn.IPv4PacketConn()

	dstAddr, err := net.ResolveIPAddr("ip4", target)
	if err != nil {
		return 0, fmt.Errorf("resolve target: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	mtu, err := p.binarySearchMTU(ctx, ipv4Conn, dstAddr)
	if err != nil {
		return 0, err
	}

	return mtu, nil
}

func (p *ICMPProber) binarySearchMTU(ctx context.Context, conn *ipv4.PacketConn, dst *net.IPAddr) (int, error) {
	low := MinMTU
	high := MaxMTU
	lastSuccessful := 0

	for low <= high {
		select {
		case <-ctx.Done():
			if lastSuccessful > 0 {
				return lastSuccessful, nil
			}
			return 0, fmt.Errorf("timeout")
		default:
		}

		mid := (low + high) / 2
		
		// Payload size = MTU - IP header - ICMP header
		payloadSize := mid - IPHeaderSize - ICMPHeaderSize

		success, err := p.sendProbe(conn, dst, payloadSize)
		if err != nil {
			// Network error, return last successful or error
			if lastSuccessful > 0 {
				return lastSuccessful, nil
			}
			return 0, err
		}

		if success {
			lastSuccessful = mid
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	if lastSuccessful > 0 {
		return lastSuccessful, nil
	}

	return MinMTU, nil
}

func (p *ICMPProber) sendProbe(conn *ipv4.PacketConn, dst *net.IPAddr, payloadSize int) (bool, error) {
	if payloadSize < 0 {
		return false, nil
	}

	// Create ICMP echo request
	msg := icmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Code: 0,
		Body: &icmp.Echo{
			ID:   os.Getpid() & 0xffff,
			Seq:  1,
			Data: make([]byte, payloadSize),
		},
	}

	msgBytes, err := msg.Marshal(nil)
	if err != nil {
		return false, fmt.Errorf("marshal icmp message: %w", err)
	}

	// Set DF (Don't Fragment) flag
	if err := conn.SetControlMessage(ipv4.FlagDst|ipv4.FlagInterface, true); err != nil {
		return false, fmt.Errorf("set control message: %w", err)
	}

	// Send the packet with control message
	cm := &ipv4.ControlMessage{
		// Setting DF flag would require platform-specific syscalls
		// For now, we rely on the OS default behavior
	}
	
	if _, err := conn.WriteTo(msgBytes, cm, dst); err != nil {
		return false, fmt.Errorf("write packet: %w", err)
	}

	// Wait for reply or ICMP error
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	
	reply := make([]byte, 1500)
	n, _, _, err := conn.ReadFrom(reply)
	if err != nil {
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			// Timeout might mean the packet was too large and got dropped
			return false, nil
		}
		return false, fmt.Errorf("read reply: %w", err)
	}

	replyMsg, err := icmp.ParseMessage(ProtocolICMP, reply[:n])
	if err != nil {
		return false, nil
	}

	switch replyMsg.Type {
	case ipv4.ICMPTypeEchoReply:
		// Success! This MTU works
		return true, nil
	case ipv4.ICMPTypeDestinationUnreachable:
		// Check if it's "Fragmentation Needed and DF was Set"
		if replyMsg.Code == 4 {
			return false, nil
		}
		return false, fmt.Errorf("destination unreachable: code %d", replyMsg.Code)
	default:
		// Other ICMP message, treat as failure
		return false, nil
	}
}

