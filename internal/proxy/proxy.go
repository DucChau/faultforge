package proxy

import (
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/DucChau/faultforge/internal/config"
)

// Proxy is the core HTTP handler that intercepts requests,
// applies fault rules, and forwards to the upstream.
type Proxy struct {
	upstream *url.URL
	rules    []config.Rule
	client   *http.Client
}

// New creates a Proxy from the given configuration.
func New(cfg *config.Config) *Proxy {
	u, err := url.Parse(cfg.Upstream)
	if err != nil {
		log.Fatalf("invalid upstream URL %q: %v", cfg.Upstream, err)
	}
	return &Proxy{
		upstream: u,
		rules:    cfg.Rules,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Evaluate rules in order; first matching rule wins.
	for _, rule := range p.rules {
		if !matchesRule(r, rule) {
			continue
		}

		// Roll the dice for percentage-based firing.
		if rule.Percentage < 100 && rand.Intn(100) >= rule.Percentage {
			continue
		}

		log.Printf("🎯 rule %q matched %s %s", rule.Name, r.Method, r.URL.Path)

		if applyFault(w, r, rule) {
			log.Printf("⚡ fault applied (%s) in %v", rule.Fault.Type, time.Since(start))
			return
		}
		// If fault was latency-only, break and proxy normally with the added delay.
		break
	}

	// Forward to upstream
	p.forward(w, r, start)
}

func (p *Proxy) forward(w http.ResponseWriter, r *http.Request, start time.Time) {
	targetURL := *p.upstream
	targetURL.Path = singleJoiningSlash(targetURL.Path, r.URL.Path)
	targetURL.RawQuery = r.URL.RawQuery

	proxyReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL.String(), r.Body)
	if err != nil {
		http.Error(w, "faultforge: failed to create upstream request", http.StatusBadGateway)
		return
	}

	// Copy headers
	for key, values := range r.Header {
		for _, v := range values {
			proxyReq.Header.Add(key, v)
		}
	}
	proxyReq.Header.Set("X-Forwarded-For", r.RemoteAddr)
	proxyReq.Header.Set("X-Forwarded-Host", r.Host)

	resp, err := p.client.Do(proxyReq)
	if err != nil {
		log.Printf("❌ upstream error: %v", err)
		http.Error(w, "faultforge: upstream unreachable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, v := range values {
			w.Header().Add(key, v)
		}
	}
	w.Header().Set("X-Faultforge-Proxied", "true")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)

	log.Printf("✅ proxied %s %s → %d in %v", r.Method, r.URL.Path, resp.StatusCode, time.Since(start))
}

func singleJoiningSlash(a, b string) string {
	aslash := strings.HasSuffix(a, "/")
	bslash := strings.HasPrefix(b, "/")
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	}
	return a + b
}