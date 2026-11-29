package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDenyIfReadOnly(t *testing.T) {
	called := false
	h := func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(http.StatusOK) }

	rec := httptest.NewRecorder()
	denyIfReadOnly(true, h)(rec, httptest.NewRequest(http.MethodPost, "/api/send", nil))
	if rec.Code != http.StatusForbidden || called {
		t.Fatalf("read-only: got %d called=%v, want 403 and not called", rec.Code, called)
	}

	rec = httptest.NewRecorder()
	denyIfReadOnly(false, h)(rec, httptest.NewRequest(http.MethodPost, "/api/send", nil))
	if rec.Code != http.StatusOK || !called {
		t.Fatalf("read-write: got %d called=%v, want 200 and called", rec.Code, called)
	}
}

func TestReadOnlyFromEnv(t *testing.T) {
	for v, want := range map[string]bool{"": false, "0": false, "1": true, "true": true, " ON ": true, "no": false} {
		t.Setenv("WHATSAPP_READ_ONLY", v)
		if got := readOnlyFromEnv(); got != want {
			t.Errorf("WHATSAPP_READ_ONLY=%q: got %v want %v", v, got, want)
		}
	}
}
