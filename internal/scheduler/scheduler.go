package scheduler

import (
	"context"
	"time"
)

type TargetRunner interface {
	RunOnce(ctx context.Context)
}

type Scheduler struct {
	Interval time.Duration
	Runner   TargetRunner
}

func (s Scheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(s.Interval)
	defer ticker.Stop()
	s.Runner.RunOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.Runner.RunOnce(ctx)
		}
	}
}
