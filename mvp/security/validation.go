package security

import (
	"bytes"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"
)

// DefaultMaxBodyBytes is the default maximum request body size (1MB).
const DefaultMaxBodyBytes = 1 << 20

// ValidationConfig configures request validation middleware.
type ValidationConfig struct {
	MaxBodyBytes    int  // max body size; 0 = DefaultMaxBodyBytes
	RequireJSONPost bool // for POST/PUT/PATCH with body, require Content-Type: application/json
}

// RequestValidation returns middleware that enforces body size limits, optional Content-Type
// for JSON bodies, and sanitizes path/query parameters before passing to next handler.
func RequestValidation(cfg ValidationConfig) func(http.Handler) http.Handler {
	maxBody := cfg.MaxBodyBytes
	if maxBody <= 0 {
		maxBody = DefaultMaxBodyBytes
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Enforce body size: wrap body with LimitReader
			r.Body = http.MaxBytesReader(w, r.Body, int64(maxBody))

			// For methods that typically have a body, require application/json when we have body
			if cfg.RequireJSONPost && hasRequestBody(r) {
				ct := r.Header.Get("Content-Type")
				// Allow "application/json" or "application/json; charset=utf-8"
				if !strings.HasPrefix(strings.TrimSpace(strings.Split(ct, ";")[0]), "application/json") {
					http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
					return
				}
			}

			// Sanitize path and query: replace raw path/query with sanitized copies
			r.URL.RawPath = sanitizeString(r.URL.RawPath, 2048)
			r.URL.RawQuery = sanitizeString(r.URL.RawQuery, 4096)
			// Path is derived from RawPath or URL path; ensure path is safe for routing
			if r.URL.Path != "" {
				r.URL.Path = sanitizePath(r.URL.Path, 2048)
			}

			next.ServeHTTP(w, r)
		})
	}
}

func hasRequestBody(r *http.Request) bool {
	return r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch
}

// sanitizeString keeps only safe characters and enforces max length; prevents injection in path/query.
var safeQueryPathRe = regexp.MustCompile(`[^\w\-\.\~\/\?\&\=\%\:\,\;\[\]\!\$\'\(\)\*\+]`)

func sanitizeString(s string, maxLen int) string {
	if s == "" {
		return s
	}
	if !utf8.ValidString(s) {
		return ""
	}
	if len(s) > maxLen {
		s = s[:maxLen]
	}
	return safeQueryPathRe.ReplaceAllString(s, "")
}

func sanitizePath(p string, maxLen int) string {
	if p == "" {
		return p
	}
	if !utf8.ValidString(p) {
		return "/"
	}
	if len(p) > maxLen {
		p = p[:maxLen]
	}
	// Remove path traversal and null bytes
	p = strings.ReplaceAll(p, "\x00", "")
	for strings.Contains(p, "..") {
		p = strings.ReplaceAll(p, "..", "")
	}
	return safeQueryPathRe.ReplaceAllString(p, "")
}

// ReadBodyLimit reads and returns the request body up to limit bytes.
// The body is replaced so the next handler can read it again.
func ReadBodyLimit(r *http.Request, limit int64) ([]byte, error) {
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, limit))
	if err != nil {
		return nil, err
	}
	r.Body = io.NopCloser(bytes.NewReader(b))
	return b, nil
}
