package registration

import (
	"net/http"
	"net/http/httptest"
	"simple-webser/internal/auth"
	"testing"
	"time"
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

func TestAuthMiddleware(t *testing.T) {
	tm, err := auth.NewTokenManager("test-secret", time.Hour)
	if err != nil {
		t.Fatalf("failed to init token manager: %v", err)
	}
	validToken, err := tm.GenerateToken(42, "test@example.com")
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	t.Run("missing header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/userprofile", nil)
		recorder := httptest.NewRecorder()

		AuthMiddleware(tm)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("next handler should not be called")
		})).ServeHTTP(recorder, req)

		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", recorder.Code)
		}
	})

	t.Run("invalid token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/userprofile", nil)
		req.Header.Set("Authorization", "Bearer bad-token")
		recorder := httptest.NewRecorder()

		AuthMiddleware(tm)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("next handler should not be called")
		})).ServeHTTP(recorder, req)

		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", recorder.Code)
		}
	})

	t.Run("valid token injects userID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/userprofile", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		recorder := httptest.NewRecorder()

		var gotUserID int
		AuthMiddleware(tm)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, ok := UserIDFromContext(r.Context())
			if !ok {
				t.Fatal("expected user ID in context")
			}
			gotUserID = id
			w.WriteHeader(http.StatusOK)
		})).ServeHTTP(recorder, req)

		if recorder.Code != http.StatusOK || gotUserID != 42 {
			t.Fatalf("expected 200 and userID=42, got status=%d userID=%d", recorder.Code, gotUserID)
		}
	})
}
