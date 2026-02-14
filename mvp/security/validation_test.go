package security

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestValidation_MaxBody(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	handler := RequestValidation(ValidationConfig{MaxBodyBytes: 10, RequireJSONPost: false})(next)

	// Within limit
	req := httptest.NewRequest("POST", "/", bytes.NewReader([]byte("12345")))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	// Over limit: handler that reads body will get error from MaxBytesReader
	nextOver := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(200)
	})
	handlerOver := RequestValidation(ValidationConfig{MaxBodyBytes: 10, RequireJSONPost: false})(nextOver)
	req2 := httptest.NewRequest("POST", "/", bytes.NewReader(make([]byte, 20)))
	rec2 := httptest.NewRecorder()
	handlerOver.ServeHTTP(rec2, req2)
	if rec2.Code != 413 {
		t.Errorf("expected 413 when reading oversized body, got %d", rec2.Code)
	}
}

func TestRequestValidation_RequireJSONPost(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	handler := RequestValidation(ValidationConfig{MaxBodyBytes: 1024, RequireJSONPost: true})(next)

	// POST with application/json
	req := httptest.NewRequest("POST", "/", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("expected 200 with application/json, got %d", rec.Code)
	}

	// POST with wrong Content-Type
	req2 := httptest.NewRequest("POST", "/", bytes.NewReader([]byte("x")))
	req2.Header.Set("Content-Type", "text/plain")
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != 415 {
		t.Errorf("expected 415 for non-JSON POST, got %d", rec2.Code)
	}

	// GET not affected
	req3 := httptest.NewRequest("GET", "/", nil)
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req3)
	if rec3.Code != 200 {
		t.Errorf("expected 200 for GET, got %d", rec3.Code)
	}
}

func TestSanitizePath(t *testing.T) {
	tests := []struct{ in, want string }{
		{"/mcp/init", "/mcp/init"},
		{"/agents/abc", "/agents/abc"},
		{"", ""},
	}
	for _, tt := range tests {
		got := sanitizePath(tt.in, 2048)
		if got != tt.want {
			t.Errorf("sanitizePath(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestReadBodyLimit(t *testing.T) {
	body := []byte("hello")
	req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
	b, err := ReadBodyLimit(req, 10)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "hello" {
		t.Errorf("got %q", b)
	}
	// Body should be restorable
	again, _ := io.ReadAll(req.Body)
	if string(again) != "hello" {
		t.Errorf("body not restorable: %q", again)
	}
}
