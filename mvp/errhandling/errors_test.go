package errhandling

import (
	"errors"
	"net/http"
	"testing"
)

func TestClassifiedError_Error(t *testing.T) {
	ce := NewValidation("bad input", nil)
	if ce.Error() != "bad input" {
		t.Errorf("expected 'bad input', got %q", ce.Error())
	}
	ce2 := NewInternal("oops", errors.New("underlying"))
	if ce2.Error() != "oops: underlying" {
		t.Errorf("expected 'oops: underlying', got %q", ce2.Error())
	}
}

func TestClientMessage(t *testing.T) {
	if ClientMessage(nil) != "" {
		t.Error("nil should return empty")
	}
	ce := NewValidation("invalid JSON", nil)
	if ClientMessage(ce) != "invalid JSON" {
		t.Errorf("expected validation msg, got %q", ClientMessage(ce))
	}
	unk := errors.New("random")
	if ClientMessage(unk) != "An unexpected error occurred. Please try again later." {
		t.Errorf("unexpected for unknown: %q", ClientMessage(unk))
	}
}

func TestHTTPStatus(t *testing.T) {
	if HTTPStatus(nil) != 0 {
		t.Error("nil should return 0")
	}
	ce := NewValidation("x", nil)
	if HTTPStatus(ce) != 400 {
		t.Errorf("expected 400, got %d", HTTPStatus(ce))
	}
	ce2 := NewTimeout("x", nil)
	if HTTPStatus(ce2) != 408 {
		t.Errorf("expected 408, got %d", HTTPStatus(ce2))
	}
}

func TestKindOf(t *testing.T) {
	if KindOf(nil) != "" {
		t.Error("nil should return empty kind")
	}
	ce := NewUnavailable("x", nil)
	if KindOf(ce) != KindUnavailable {
		t.Errorf("expected unavailable, got %q", KindOf(ce))
	}
}

func TestIsRetryable(t *testing.T) {
	if IsRetryable(nil) {
		t.Error("nil should not be retryable")
	}
	if IsRetryable(NewValidation("x", nil)) {
		t.Error("validation should not be retryable")
	}
	if !IsRetryable(NewTimeout("x", nil)) {
		t.Error("timeout should be retryable")
	}
	if !IsRetryable(NewUnavailable("x", nil)) {
		t.Error("unavailable should be retryable")
	}
}

func TestClassify(t *testing.T) {
	plain := errors.New("plain")
	ce := Classify(plain, KindInternal, "default")
	if ce.Kind != KindInternal || ce.Msg != "default" || ce.Cause != plain {
		t.Errorf("Classify: got %+v", ce)
	}
	already := NewNotFound("not found", nil)
	ce2 := Classify(already, KindInternal, "default")
	if ce2 != already {
		t.Error("already classified should be returned as-is")
	}
}

func TestStatusForKind(t *testing.T) {
	if HTTPStatus(NewValidation("", nil)) != http.StatusBadRequest {
		t.Error("validation should be 400")
	}
	if HTTPStatus(NewNotFound("", nil)) != http.StatusNotFound {
		t.Error("not found should be 404")
	}
	if HTTPStatus(NewInternal("", nil)) != http.StatusInternalServerError {
		t.Error("internal should be 500")
	}
}
