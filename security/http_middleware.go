// Package security provides paranoid HTTP middleware for RPDS services.
package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"

	"pdserver.local/go-platform/packages/platform/tenant"
)

const (
	headerRequestID = "X-Request-Id"
	headerAPIKey    = "X-API-Key"
)

type Config struct {
	APIKey                string
	RequireAPIKey         bool
	RequireExplicitTenant bool
	MaxBodyBytes          int64
	BypassPaths           map[string]bool
}

// Middleware wraps an HTTP handler with baseline RPDS security controls.
func Middleware(next http.Handler, cfg Config) http.Handler {
	maxBody := cfg.MaxBodyBytes
	if maxBody <= 0 {
		maxBody = 1 << 20 // 1 MiB default body cap
	}

	bypass := cfg.BypassPaths
	if bypass == nil {
		bypass = map[string]bool{"/health": true}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w)
		w.Header().Set(headerRequestID, newRequestID())

		if !bypass[r.URL.Path] {
			if cfg.RequireAPIKey {
				key := strings.TrimSpace(r.Header.Get(headerAPIKey))
				if !constantTimeEqual(key, cfg.APIKey) {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
			}

			tenantID, explicit := tenant.ResolveTenantID(r)
			if explicit && !tenant.IsValidID(tenantID) {
				http.Error(w, "invalid tenant id", http.StatusBadRequest)
				return
			}
			if cfg.RequireExplicitTenant && !explicit {
				http.Error(w, "missing tenant id", http.StatusBadRequest)
				return
			}
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}

func setSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	w.Header().Set("Cache-Control", "no-store")
}

func constantTimeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func newRequestID() string {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "req-fallback"
	}
	return "req-" + hex.EncodeToString(buf)
}
