package probe

import (
	"context"
	"fmt"
	"net"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

type UDPProber struct {
	port int
}

func NewUDPProber(port int) *UDPProber {
	if port == 0 {
		port = 33434 // Default traceroute port
	}
	return &UDPProber{
		port: port,
	}
}

func (p *UDPProber) Probe(target string, timeout time.Duration) (int, error) {
	// Resolve target address
	dstAddr, err := net.ResolveUDPAddr("udp4", fmt.Sprintf("%s:%d", target, p.port))
	if err != nil {
		return 0, fmt.Errorf("resolve target: %w", err)
	}

	// Create UDP connection
	udpConn, err := net.DialUDP("udp4", nil, dstAddr)
	if err != nil {
		return 0, fmt.Errorf("dial udp: %w", err)
	}
	defer udpConn.Close()

	// Listen for ICMP messages
	icmpConn, err := icmp.ListenPacket("ip4:icmp", "0.0.0.0")
	if err != nil {
		return 0, fmt.Errorf("listen icmp: %w", err)
	}
	defer icmpConn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	mtu, err := p.binarySearchMTU(ctx, udpConn, icmpConn, dstAddr.IP)
	if err != nil {
		return 0, err
	}

	return mtu, nil
}

func (p *UDPProber) binarySearchMTU(ctx context.Context, udpConn *net.UDPConn, icmpConn *icmp.PacketConn, dstIP net.IP) (int, error) {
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
		
		// Payload size = MTU - IP header - UDP header (8 bytes)
		payloadSize := mid - IPHeaderSize - 8

		success, err := p.sendUDPProbe(udpConn, icmpConn, payloadSize, dstIP)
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

func (p *UDPProber) sendUDPProbe(udpConn *net.UDPConn, icmpConn *icmp.PacketConn, payloadSize int, dstIP net.IP) (bool, error) {
	if payloadSize < 0 {
		return false, nil
	}

	// Create payload
	payload := make([]byte, payloadSize)
	for i := range payload {
		payload[i] = byte(i % 256)
	}

	// Send UDP packet
	if _, err := udpConn.Write(payload); err != nil {
		return false, fmt.Errorf("write udp: %w", err)
	}

	// Wait for ICMP response
	icmpConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	
	reply := make([]byte, 1500)
	n, peer, err := icmpConn.ReadFrom(reply)
	if err != nil {
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			// Timeout could mean:
			// 1. Packet reached destination (no response expected)
			// 2. Packet was too large and dropped
			// We treat this as success for UDP probing
			return true, nil
		}
		return false, fmt.Errorf("read icmp: %w", err)
	}

	// Check if the ICMP message is from our target
	peerIP := peer.(*net.IPAddr).IP
	if !peerIP.Equal(dstIP) {
		// ICMP from different host, might be intermediate router
		// Parse to see if it's fragmentation needed
	}

	replyMsg, err := icmp.ParseMessage(ProtocolICMP, reply[:n])
	if err != nil {
		return false, nil
	}

	switch replyMsg.Type {
	case ipv4.ICMPTypeDestinationUnreachable:
		// Check if it's "Fragmentation Needed and DF was Set" (code 4)
		if replyMsg.Code == 4 {
			// Packet too large
			return false, nil
		}
		// Other unreachable codes might indicate success
		// (port unreachable is expected for UDP probes)
		if replyMsg.Code == 3 { // Port unreachable
			return true, nil
		}
		return false, fmt.Errorf("destination unreachable: code %d", replyMsg.Code)
	case ipv4.ICMPTypeTimeExceeded:
		// TTL exceeded, treat as success (packet was sent)
		return true, nil
	default:
		// Unknown ICMP type, assume failure
		return false, nil
	}
}

