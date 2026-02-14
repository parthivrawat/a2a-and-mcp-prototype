package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTokenBucket_Allow(t *testing.T) {
	tb := NewTokenBucket(10, 5)
	key := "client1"
	for i := 0; i < 5; i++ {
		allowed, _, _ := tb.Allow(key)
		if !allowed {
			t.Errorf("request %d: expected allowed", i+1)
		}
	}
	allowed, remaining, _ := tb.Allow(key)
	if allowed {
		t.Error("expected rate limited after burst")
	}
	if remaining != 0 {
		t.Errorf("remaining want 0, got %d", remaining)
	}
}

func TestRateLimit_Middleware_Headers(t *testing.T) {
	tb := NewTokenBucket(100, 2)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	handler := RateLimit(tb)(next)
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	req2 := httptest.NewRequest("GET", "/", nil)
	req2.RemoteAddr = "192.168.1.1:12345"
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	// Third request from same client should be 429
	req3 := httptest.NewRequest("GET", "/", nil)
	req3.RemoteAddr = "192.168.1.1:12345"
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429, got %d", rec3.Code)
	}
	if rec3.Header().Get(RetryAfterHeader) == "" {
		t.Error("expected Retry-After header on 429")
	}
}

func TestClientKey_XForwardedFor(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Forwarded-For", " 203.0.113.1 , 70.41.3.18")
	req.RemoteAddr = "127.0.0.1:9999"
	if got := ClientKey(req); got != "203.0.113.1" {
		t.Errorf("ClientKey with X-Forwarded-For: got %q", got)
	}
}

func TestClientKey_RemoteAddr(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.168.1.1:45678"
	if got := ClientKey(req); got != "192.168.1.1" {
		t.Errorf("ClientKey from RemoteAddr: got %q", got)
	}
}

func TestRateLimit_NilBucket_Passthrough(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	handler := RateLimit(nil)(next)
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("nil bucket should pass through: got %d", rec.Code)
	}
}
