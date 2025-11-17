package probe

import "time"

type Prober interface {
	Probe(target string, timeout time.Duration) (mtu int, err error)
}

type Result struct {
	Target   string
	MTU      int
	Success  bool
	Duration time.Duration
	Error    error
}

