package proxy

import (
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
)

// Stats tracks proxy metrics in a concurrent-safe manner.
type Stats struct {
	TotalRequests  atomic.Int64 `json:"-"`
	FaultsApplied  atomic.Int64 `json:"-"`
	ProxiedOK      atomic.Int64 `json:"-"`
	UpstreamErrors atomic.Int64 `json:"-"`

	mu          sync.RWMutex
	RuleHits    map[string]int64 `json:"-"`
}

// NewStats creates a Stats tracker.
func NewStats() *Stats {
	return &Stats{
		RuleHits: make(map[string]int64),
	}
}

// RecordRuleHit increments the counter for a specific rule.
func (s *Stats) RecordRuleHit(ruleName string) {
	s.mu.Lock()
	s.RuleHits[ruleName]++
	s.mu.Unlock()
}

// Snapshot returns a JSON-serializable snapshot of all stats.
func (s *Stats) Snapshot() map[string]interface{} {
	s.mu.RLock()
	hits := make(map[string]int64, len(s.RuleHits))
	for k, v := range s.RuleHits {
		hits[k] = v
	}
	s.mu.RUnlock()

	return map[string]interface{}{
		"total_requests":  s.TotalRequests.Load(),
		"faults_applied":  s.FaultsApplied.Load(),
		"proxied_ok":      s.ProxiedOK.Load(),
		"upstream_errors": s.UpstreamErrors.Load(),
		"rule_hits":       hits,
	}
}

// Handler returns an HTTP handler that serves stats as JSON.
func (s *Stats) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.Snapshot())
	}
}