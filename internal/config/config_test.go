package config

import (
	"os"
	"testing"
)

func TestLoadValidConfig(t *testing.T) {
	content := `
upstream: http://localhost:8080
rules:
  - name: slow-api
    match:
      path: "/api/*"
    fault:
      type: latency
      latency_ms: 500
    percentage: 50
`
	f, err := os.CreateTemp("", "faultforge-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())

	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
	f.Close()

	cfg, err := Load(f.Name())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Upstream != "http://localhost:8080" {
		t.Errorf("upstream = %q, want %q", cfg.Upstream, "http://localhost:8080")
	}
	if len(cfg.Rules) != 1 {
		t.Fatalf("got %d rules, want 1", len(cfg.Rules))
	}
	if cfg.Rules[0].Percentage != 50 {
		t.Errorf("percentage = %d, want 50", cfg.Rules[0].Percentage)
	}
}

func TestLoadMissingUpstream(t *testing.T) {
	content := `rules: []`
	f, err := os.CreateTemp("", "faultforge-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.WriteString(content)
	f.Close()

	_, err = Load(f.Name())
	if err == nil {
		t.Error("expected error for missing upstream")
	}
}

func TestLoadDefaultPercentage(t *testing.T) {
	content := `
upstream: http://localhost:8080
rules:
  - name: always-error
    match:
      path: "/"
    fault:
      type: error
      status_code: 503
`
	f, err := os.CreateTemp("", "faultforge-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.WriteString(content)
	f.Close()

	cfg, err := Load(f.Name())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Rules[0].Percentage != 100 {
		t.Errorf("default percentage = %d, want 100", cfg.Rules[0].Percentage)
	}
}