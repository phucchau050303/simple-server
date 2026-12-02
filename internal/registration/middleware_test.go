package registration

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

var (
	requestIDFromRequest string
	nextCalled           bool
)

func TestRequestIDMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		requestIDFromRequest = r.Header.Get("X-Request-ID")
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()

	handler := RequestIDMiddleware(next)
	handler.ServeHTTP(recorder, req)

	requestIDFromResponse := recorder.Header().Get("X-Request-ID")

	if !nextCalled {
		t.Fatal("expected wrapped handler to be called")
	}

	if requestIDFromRequest == "" {
		t.Fatal("expected request ID on request")
	}

	if requestIDFromResponse == "" {
		t.Fatal("expected request ID on response")
	}

	if requestIDFromRequest != requestIDFromResponse {
		t.Fatalf(
			"expected request and response IDs to match: request=%q response=%q",
			requestIDFromRequest,
			requestIDFromResponse,
		)
	}
}
