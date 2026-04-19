package proxy

import (
	"path"
	"strings"

	"github.com/DucChau/faultforge/internal/config"
	"net/http"
)

// matchesRule checks whether an incoming request matches a rule's criteria.
func matchesRule(r *http.Request, rule config.Rule) bool {
	// Check path glob
	if rule.Match.Path != "" {
		matched, _ := path.Match(rule.Match.Path, r.URL.Path)
		if !matched {
			return false
		}
	}

	// Check methods
	if len(rule.Match.Methods) > 0 {
		found := false
		for _, m := range rule.Match.Methods {
			if strings.EqualFold(m, r.Method) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check headers
	for key, val := range rule.Match.Headers {
		if r.Header.Get(key) != val {
			return false
		}
	}

	return true
}