package probe

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	lossRegex = regexp.MustCompile(`(?m)([0-9.]+)%\s+packet\s+loss`)
	rttRegex  = regexp.MustCompile(`(?m)=\s+([0-9.]+)/([0-9.]+)/([0-9.]+)`)
)

type PingProbe struct {
	Binary string
}

func (p PingProbe) Run(target Target) Result {
	start := time.Now()
	binary := p.Binary
	if binary == "" {
		binary = "ping"
	}
	args := []string{
		"-c", strconv.Itoa(target.Count),
		"-W", strconv.Itoa(int(target.Timeout.Seconds())),
		"-i", fmt.Sprintf("%.3f", target.Interval.Seconds()),
		"-n",
		target.Host,
	}
	cmd := exec.Command(binary, args...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stdout
	err := cmd.Run()
	output := stdout.String()
	loss, lossErr := parseLoss(output)
	var rtt *float64
	rttVal, rttErr := parseRTT(output)
	if rttErr == nil {
		rtt = &rttVal
	}
	if lossErr != nil && err == nil {
		err = lossErr
	}
	if err != nil && lossErr == nil {
		loss = 100
		if rtt == nil {
			rtt = nil
		}
	}
	if err != nil && lossErr != nil {
		loss = 100
	}
	if loss >= 100 {
		rtt = nil
	}
	return Result{
		RTTMillis: rtt,
		LossPct:   loss,
		Duration:  time.Since(start),
		Err:       err,
	}
}

func parseLoss(output string) (float64, error) {
	match := lossRegex.FindStringSubmatch(output)
	if len(match) < 2 {
		return 0, fmt.Errorf("loss not found")
	}
	loss, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0, fmt.Errorf("parse loss: %w", err)
	}
	return loss, nil
}

func parseRTT(output string) (float64, error) {
	match := rttRegex.FindStringSubmatch(output)
	if len(match) < 3 {
		return 0, fmt.Errorf("rtt not found")
	}
	avg, err := strconv.ParseFloat(strings.TrimSpace(match[2]), 64)
	if err != nil {
		return 0, fmt.Errorf("parse rtt: %w", err)
	}
	return avg, nil
}
