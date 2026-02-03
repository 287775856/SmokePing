package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Interval time.Duration `yaml:"interval"`
	DataDir  string        `yaml:"data_dir"`
	Targets  []Target      `yaml:"targets"`
}

type Target struct {
	Name     string        `yaml:"name"`
	Host     string        `yaml:"host"`
	Count    int           `yaml:"count"`
	Timeout  time.Duration `yaml:"timeout"`
	Interval time.Duration `yaml:"interval"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	cfg, err := parseConfig(string(data))
	if err != nil {
		return Config{}, err
	}
	if cfg.Interval <= 0 {
		return Config{}, fmt.Errorf("interval must be > 0")
	}
	if cfg.DataDir == "" {
		return Config{}, fmt.Errorf("data_dir must be set")
	}
	if len(cfg.Targets) == 0 {
		return Config{}, fmt.Errorf("targets must be set")
	}
	for i := range cfg.Targets {
		t := &cfg.Targets[i]
		if t.Name == "" || t.Host == "" {
			return Config{}, fmt.Errorf("target name and host must be set")
		}
		if t.Count <= 0 {
			return Config{}, fmt.Errorf("target %s count must be > 0", t.Name)
		}
		if t.Timeout <= 0 {
			return Config{}, fmt.Errorf("target %s timeout must be > 0", t.Name)
		}
		if t.Interval <= 0 {
			t.Interval = time.Second
		}
	}
	return cfg, nil
}

func parseConfig(raw string) (Config, error) {
	var cfg Config
	scanner := bufio.NewScanner(strings.NewReader(raw))
	var current *Target
	inTargets := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if strings.HasPrefix(line, "targets:") {
			inTargets = true
			continue
		}
		if strings.HasPrefix(line, "- ") {
			inTargets = true
			item := strings.TrimPrefix(line, "- ")
			key, value := splitKeyValue(item)
			t := Target{}
			if key != "" {
				if err := setTargetField(&t, key, value); err != nil {
					return Config{}, err
				}
			}
			cfg.Targets = append(cfg.Targets, t)
			current = &cfg.Targets[len(cfg.Targets)-1]
			continue
		}
		key, value := splitKeyValue(line)
		if key == "" {
			continue
		}
		if inTargets {
			if current == nil {
				return Config{}, fmt.Errorf("target field without list item")
			}
			if err := setTargetField(current, key, value); err != nil {
				return Config{}, err
			}
			continue
		}
		if err := setConfigField(&cfg, key, value); err != nil {
			return Config{}, err
		}
	}
	if err := scanner.Err(); err != nil {
		return Config{}, fmt.Errorf("scan config: %w", err)
	}
	return cfg, nil
}

func splitKeyValue(line string) (string, string) {
	parts := strings.SplitN(line, ":", 2)
	if len(parts) != 2 {
		return "", ""
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
}

func setConfigField(cfg *Config, key, value string) error {
	switch key {
	case "interval":
		dur, err := time.ParseDuration(value)
		if err != nil {
			return fmt.Errorf("parse interval: %w", err)
		}
		cfg.Interval = dur
	case "data_dir":
		cfg.DataDir = value
	}
	return nil
}

func setTargetField(target *Target, key, value string) error {
	switch key {
	case "name":
		target.Name = value
	case "host":
		target.Host = value
	case "count":
		count, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("parse count: %w", err)
		}
		target.Count = count
	case "timeout":
		dur, err := time.ParseDuration(value)
		if err != nil {
			return fmt.Errorf("parse timeout: %w", err)
		}
		target.Timeout = dur
	case "interval":
		dur, err := time.ParseDuration(value)
		if err != nil {
			return fmt.Errorf("parse interval: %w", err)
		}
		target.Interval = dur
	}
	return nil
}
