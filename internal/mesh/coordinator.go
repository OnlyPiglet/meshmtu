package mesh

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/onlypiglet/meshmtu/internal/config"
	"github.com/onlypiglet/meshmtu/internal/metrics"
	"github.com/onlypiglet/meshmtu/internal/probe"
)

type Coordinator struct {
	cfg      *config.Config
	prober   probe.Prober
	nodes    map[string]*NodeStatus
	hostname string
	mu       sync.RWMutex
}

func NewCoordinator(cfg *config.Config, prober probe.Prober) (*Coordinator, error) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	c := &Coordinator{
		cfg:      cfg,
		prober:   prober,
		nodes:    make(map[string]*NodeStatus),
		hostname: hostname,
	}

	for _, target := range cfg.Targets {
		c.nodes[target.Host] = NewNodeStatus(target.Host, target.Name)
	}

	return c, nil
}

func (c *Coordinator) Start(ctx context.Context) {
	log.Printf("Starting mesh coordinator with %d targets", len(c.nodes))
	
	// Initial probe
	c.probeAll(ctx)

	ticker := time.NewTicker(c.cfg.ProbeInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Stopping mesh coordinator")
			return
		case <-ticker.C:
			c.probeAll(ctx)
		}
	}
}

func (c *Coordinator) probeAll(ctx context.Context) {
	var wg sync.WaitGroup
	
	// Limit concurrent probes
	sem := make(chan struct{}, 10)

	for _, node := range c.nodes {
		wg.Add(1)
		
		go func(n *NodeStatus) {
			defer wg.Done()
			
			sem <- struct{}{}
			defer func() { <-sem }()

			c.probeNode(ctx, n)
		}(node)
	}

	wg.Wait()
}

func (c *Coordinator) probeNode(ctx context.Context, node *NodeStatus) {
	start := time.Now()
	
	mtu, err := c.prober.Probe(node.Target, c.cfg.ProbeTimeout)
	duration := time.Since(start)
	
	success := err == nil
	if !success {
		log.Printf("Probe failed for %s (%s): %v", node.Name, node.Target, err)
	} else {
		log.Printf("Probe succeeded for %s (%s): MTU=%d, duration=%v", 
			node.Name, node.Target, mtu, duration)
	}

	node.Update(mtu, success, duration, err)

	// Record metrics
	metrics.RecordProbeResult(
		c.hostname,
		node.Target,
		node.Name,
		mtu,
		success,
		float64(duration.Milliseconds()),
	)
}

func (c *Coordinator) GetStatus() map[string]*NodeStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()

	status := make(map[string]*NodeStatus)
	for k, v := range c.nodes {
		status[k] = v
	}
	return status
}

func (c *Coordinator) GetNodeStatus(target string) (*NodeStatus, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	node, ok := c.nodes[target]
	if !ok {
		return nil, fmt.Errorf("target not found: %s", target)
	}
	return node, nil
}

