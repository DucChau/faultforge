package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config is the top-level faultforge configuration.
type Config struct {
	Upstream string `yaml:"upstream"`
	Rules    []Rule `yaml:"rules"`
}

// Rule defines a single fault injection rule.
type Rule struct {
	Name       string   `yaml:"name"`
	Match      Match    `yaml:"match"`
	Fault      Fault    `yaml:"fault"`
	Percentage int      `yaml:"percentage"` // 0-100, probability the fault fires
}

// Match controls which requests this rule applies to.
type Match struct {
	Path    string   `yaml:"path"`              // glob pattern, e.g. "/api/*"
	Methods []string `yaml:"methods,omitempty"` // e.g. ["GET","POST"], empty = all
	Headers map[string]string `yaml:"headers,omitempty"`
}

// Fault describes what chaos to inject.
type Fault struct {
	Type       string `yaml:"type"`                  // latency | error | abort | corrupt
	LatencyMs  int    `yaml:"latency_ms,omitempty"`  // for type=latency
	StatusCode int    `yaml:"status_code,omitempty"` // for type=error
	Body       string `yaml:"body,omitempty"`        // custom response body for error/corrupt
}

// Load reads and parses a YAML config file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if cfg.Upstream == "" {
		return nil, fmt.Errorf("upstream is required in config")
	}

	for i, r := range cfg.Rules {
		if r.Percentage == 0 {
			cfg.Rules[i].Percentage = 100 // default: always fire
		}
		if r.Percentage < 0 || r.Percentage > 100 {
			return nil, fmt.Errorf("rule %q: percentage must be 0-100", r.Name)
		}
	}

	return &cfg, nil
}