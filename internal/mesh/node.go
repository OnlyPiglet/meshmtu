package mesh

import (
	"sync"
	"time"
)

type NodeStatus struct {
	Target      string
	Name        string
	MTU         int
	Success     bool
	LastProbe   time.Time
	Duration    time.Duration
	Error       error
	mu          sync.RWMutex
}

func NewNodeStatus(target, name string) *NodeStatus {
	return &NodeStatus{
		Target: target,
		Name:   name,
	}
}

func (n *NodeStatus) Update(mtu int, success bool, duration time.Duration, err error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.MTU = mtu
	n.Success = success
	n.LastProbe = time.Now()
	n.Duration = duration
	n.Error = err
}

func (n *NodeStatus) Get() (int, bool, time.Time, time.Duration, error) {
	n.mu.RLock()
	defer n.mu.RUnlock()

	return n.MTU, n.Success, n.LastProbe, n.Duration, n.Error
}

func (n *NodeStatus) IsUp() bool {
	n.mu.RLock()
	defer n.mu.RUnlock()

	return n.Success
}

