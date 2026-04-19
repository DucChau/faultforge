package proxy

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DucChau/faultforge/internal/config"
)

func TestErrorFaultReturnsConfiguredStatus(t *testing.T) {
	cfg := &config.Config{
		Upstream: "http://localhost:65535", // won't be reached
		Rules: []config.Rule{
			{
				Name: "always-503",
				Match: config.Match{
					Path: "/*",
				},
				Fault: config.Fault{
					Type:       "error",
					StatusCode: 503,
					Body:       `{"msg":"down"}`,
				},
				Percentage: 100,
			},
		},
	}

	p := New(cfg)
	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()

	p.ServeHTTP(rec, req)

	if rec.Code != 503 {
		t.Errorf("status = %d, want 503", rec.Code)
	}
	if rec.Header().Get("X-Faultforge-Rule") != "always-503" {
		t.Errorf("missing X-Faultforge-Rule header")
	}
}

func TestLatencyFaultStillProxies(t *testing.T) {
	// Stand up a tiny upstream
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	}))
	defer upstream.Close()

	cfg := &config.Config{
		Upstream: upstream.URL,
		Rules: []config.Rule{
			{
				Name: "slow",
				Match: config.Match{
					Path: "/*",
				},
				Fault: config.Fault{
					Type:      "latency",
					LatencyMs: 10, // 10ms — fast enough for test
				},
				Percentage: 100,
			},
		},
	}

	p := New(cfg)
	req := httptest.NewRequest("GET", "/ping", nil)
	rec := httptest.NewRecorder()

	p.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestNoMatchingRuleProxiesNormally(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("upstream-ok"))
	}))
	defer upstream.Close()

	cfg := &config.Config{
		Upstream: upstream.URL,
		Rules: []config.Rule{
			{
				Name: "only-post",
				Match: config.Match{
					Path:    "/*",
					Methods: []string{"POST"},
				},
				Fault: config.Fault{
					Type:       "error",
					StatusCode: 500,
				},
				Percentage: 100,
			},
		},
	}

	p := New(cfg)
	req := httptest.NewRequest("GET", "/anything", nil)
	rec := httptest.NewRecorder()

	p.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Errorf("status = %d, want 200 (should proxy through)", rec.Code)
	}
}