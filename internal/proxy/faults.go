package proxy

import (
	"math/rand"
	"net/http"
	"time"

	"github.com/DucChau/faultforge/internal/config"
)

// applyFault executes the fault described in the rule.
// Returns true if the fault was applied (request should NOT be proxied).
func applyFault(w http.ResponseWriter, r *http.Request, rule config.Rule) bool {
	switch rule.Fault.Type {
	case "latency":
		return applyLatency(rule)
	case "error":
		return applyError(w, rule)
	case "abort":
		return applyAbort(w)
	case "corrupt":
		return applyCorrupt(w, rule)
	default:
		return false
	}
}

// applyLatency adds artificial delay but still proxies the request.
func applyLatency(rule config.Rule) bool {
	if rule.Fault.LatencyMs > 0 {
		time.Sleep(time.Duration(rule.Fault.LatencyMs) * time.Millisecond)
	}
	return false // still proxy after delay
}

// applyError returns a fixed HTTP error and stops proxying.
func applyError(w http.ResponseWriter, rule config.Rule) bool {
	code := rule.Fault.StatusCode
	if code == 0 {
		code = http.StatusInternalServerError
	}
	body := rule.Fault.Body
	if body == "" {
		body = `{"error":"faultforge injected fault","rule":"` + rule.Name + `"}`
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Faultforge-Rule", rule.Name)
	w.WriteHeader(code)
	w.Write([]byte(body))
	return true
}

// applyAbort drops the connection immediately (simulates network failure).
func applyAbort(w http.ResponseWriter) bool {
	hj, ok := w.(http.Hijacker)
	if !ok {
		// Fallback: just close with 502
		w.WriteHeader(http.StatusBadGateway)
		return true
	}
	conn, _, err := hj.Hijack()
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return true
	}
	conn.Close()
	return true
}

// applyCorrupt returns a garbled response body.
func applyCorrupt(w http.ResponseWriter, rule config.Rule) bool {
	body := rule.Fault.Body
	if body == "" {
		body = "OK"
	}
	// Scramble bytes
	corrupted := []byte(body)
	for i := range corrupted {
		if rand.Intn(3) == 0 {
			corrupted[i] = byte(rand.Intn(256))
		}
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Faultforge-Rule", rule.Name)
	w.WriteHeader(http.StatusOK)
	w.Write(corrupted)
	return true
}