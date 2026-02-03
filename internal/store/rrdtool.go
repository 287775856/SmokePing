package store

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Runner interface {
	Run(name string, args ...string) (string, error)
}

type ExecRunner struct{}

func (ExecRunner) Run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stdout
	err := cmd.Run()
	return stdout.String(), err
}

type RRDToolStore struct {
	DataDir   string
	StepValue time.Duration
	Runner    Runner
}

func (s RRDToolStore) Step() time.Duration {
	return s.StepValue
}

func (s RRDToolStore) InitTarget(name string) error {
	if s.Runner == nil {
		s.Runner = ExecRunner{}
	}
	if err := os.MkdirAll(s.DataDir, 0o755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}
	path := s.pathFor(name)
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	heartbeat := int(s.StepValue.Seconds()) * 2
	args := []string{
		"create",
		path,
		"--step", strconv.Itoa(int(s.StepValue.Seconds())),
		fmt.Sprintf("DS:rtt:GAUGE:%d:U:U", heartbeat),
		fmt.Sprintf("DS:loss:GAUGE:%d:0:100", heartbeat),
		"RRA:AVERAGE:0.5:1:86400",
	}
	_, err := s.Runner.Run("rrdtool", args...)
	if err != nil {
		return fmt.Errorf("rrdtool create: %w", err)
	}
	return nil
}

func (s RRDToolStore) Update(name string, timestamp int64, rttMillis *float64, loss float64) error {
	if s.Runner == nil {
		s.Runner = ExecRunner{}
	}
	path := s.pathFor(name)
	rttValue := "U"
	if rttMillis != nil {
		rttValue = fmt.Sprintf("%.3f", *rttMillis)
	}
	update := fmt.Sprintf("%d:%s:%.3f", timestamp, rttValue, loss)
	_, err := s.Runner.Run("rrdtool", "update", path, update)
	if err != nil {
		return fmt.Errorf("rrdtool update: %w", err)
	}
	return nil
}

func (s RRDToolStore) Fetch(name string, from, to int64, cf string) ([]SeriesPoint, error) {
	if s.Runner == nil {
		s.Runner = ExecRunner{}
	}
	path := s.pathFor(name)
	args := []string{"fetch", path, cf, "--start", strconv.FormatInt(from, 10), "--end", strconv.FormatInt(to, 10)}
	output, err := s.Runner.Run("rrdtool", args...)
	if err != nil {
		return nil, fmt.Errorf("rrdtool fetch: %w", err)
	}
	points, err := parseFetch(output)
	if err != nil {
		return nil, err
	}
	return points, nil
}

func (s RRDToolStore) pathFor(name string) string {
	return filepath.Join(s.DataDir, fmt.Sprintf("%s.rrd", name))
}

func parseFetch(output string) ([]SeriesPoint, error) {
	scanner := bufio.NewScanner(strings.NewReader(output))
	var points []SeriesPoint
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "rtt") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}
		tsRaw := strings.TrimSuffix(parts[0], ":")
		ts, err := strconv.ParseInt(tsRaw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse timestamp: %w", err)
		}
		rtt, err := parseValue(parts[1])
		if err != nil {
			return nil, err
		}
		loss, err := parseValue(parts[2])
		if err != nil {
			return nil, err
		}
		points = append(points, SeriesPoint{Timestamp: ts, RTTMillis: rtt, LossPct: loss})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan fetch: %w", err)
	}
	return points, nil
}

func parseValue(raw string) (*float64, error) {
	if raw == "nan" || raw == "-nan" || raw == "NaN" {
		return nil, nil
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil, fmt.Errorf("parse value: %w", err)
	}
	return &value, nil
}
