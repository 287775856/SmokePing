package store

import "time"

type SeriesPoint struct {
	Timestamp int64
	RTTMillis *float64
	LossPct   *float64
}

type Store interface {
	InitTarget(name string) error
	Update(name string, timestamp int64, rttMillis *float64, loss float64) error
	Fetch(name string, from, to int64, cf string) ([]SeriesPoint, error)
	Step() time.Duration
}
