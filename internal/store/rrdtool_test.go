package store

import (
	"strings"
	"testing"
	"time"
)

type fakeRunner struct {
	calls []string
	out   string
}

func (f *fakeRunner) Run(name string, args ...string) (string, error) {
	f.calls = append(f.calls, strings.Join(append([]string{name}, args...), " "))
	return f.out, nil
}

func TestUpdateCommand(t *testing.T) {
	runner := &fakeRunner{}
	s := RRDToolStore{DataDir: "/tmp", StepValue: 5 * time.Second, Runner: runner}
	rtt := 12.345
	if err := s.Update("google", 1700000000, &rtt, 2.5); err != nil {
		t.Fatalf("update: %v", err)
	}
	if len(runner.calls) != 1 {
		t.Fatalf("expected 1 call got %d", len(runner.calls))
	}
	if !strings.Contains(runner.calls[0], "rrdtool update") {
		t.Fatalf("unexpected call %s", runner.calls[0])
	}
	if !strings.Contains(runner.calls[0], "1700000000:12.345:2.500") {
		t.Fatalf("unexpected update string %s", runner.calls[0])
	}
}

func TestParseFetch(t *testing.T) {
	output := `
                       rtt              loss
1700000000: 10.5000000000 2.0000000000
1700000005: nan 100.0000000000
`
	points, err := parseFetch(output)
	if err != nil {
		t.Fatalf("parse fetch: %v", err)
	}
	if len(points) != 2 {
		t.Fatalf("expected 2 points got %d", len(points))
	}
	if points[0].RTTMillis == nil || *points[0].RTTMillis != 10.5 {
		t.Fatalf("unexpected rtt %#v", points[0].RTTMillis)
	}
	if points[1].RTTMillis != nil {
		t.Fatalf("expected nil rtt")
	}
}
