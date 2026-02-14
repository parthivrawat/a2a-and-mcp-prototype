package security

import (
	"net/http"
	"strings"
)

// DefaultCSP is a restrictive Content-Security-Policy (no inline script, same-origin by default).
const DefaultCSP = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

// HeadersConfig configures security headers and CORS.
type HeadersConfig struct {
	CORSOrigins      []string // allowed origins; nil or empty = no CORS headers
	CORSAllowMethods []string // default: GET, POST, OPTIONS
	CORSAllowHeaders []string // default: Content-Type, X-Request-ID
	CSP              string   // Content-Security-Policy; empty = DefaultCSP
}

// SecurityHeaders returns middleware that sets security headers on every response
// and handles CORS preflight (OPTIONS). XSS and other headers are always set.
func SecurityHeaders(cfg HeadersConfig) func(http.Handler) http.Handler {
	methods := cfg.CORSAllowMethods
	if len(methods) == 0 {
		methods = []string{"GET", "POST", "OPTIONS"}
	}
	headers := cfg.CORSAllowHeaders
	if len(headers) == 0 {
		headers = []string{"Content-Type", "X-Request-ID"}
	}
	csp := cfg.CSP
	if csp == "" {
		csp = DefaultCSP
	}
	originSet := make(map[string]struct{})
	for _, o := range cfg.CORSOrigins {
		originSet[strings.TrimSpace(o)] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Security headers (always)
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("X-XSS-Protection", "1; mode=block")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			w.Header().Set("Content-Security-Policy", csp)
			w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

			// CORS: only if origins are configured
			if len(originSet) > 0 {
				origin := r.Header.Get("Origin")
				if _, allow := originSet[origin]; allow && origin != "" {
					w.Header().Set("Access-Control-Allow-Origin", origin)
				}
				w.Header().Set("Access-Control-Allow-Methods", strings.Join(methods, ", "))
				w.Header().Set("Access-Control-Allow-Headers", strings.Join(headers, ", "))
				w.Header().Set("Access-Control-Max-Age", "86400")
				if r.Method == http.MethodOptions {
					w.WriteHeader(http.StatusNoContent)
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}
