package probe

import "time"

type Result struct {
	RTTMillis *float64
	LossPct   float64
	Duration  time.Duration
	Err       error
}

type Probe interface {
	Run(target Target) Result
}

type Target struct {
	Name     string
	Host     string
	Count    int
	Timeout  time.Duration
	Interval time.Duration
}
