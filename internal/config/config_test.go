package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	data := []byte(`interval: 5s
 data_dir: ./data
 targets:
   - name: google
     host: 8.8.8.8
     count: 10
     timeout: 1s
`)
	path := "test_config.yaml"
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	defer os.Remove(path)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.Interval != 5*time.Second {
		t.Fatalf("expected interval 5s got %v", cfg.Interval)
	}
	if cfg.Targets[0].Interval != time.Second {
		t.Fatalf("expected default interval 1s got %v", cfg.Targets[0].Interval)
	}
}
