package registration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"simple-webser/internal/auth"
	"simple-webser/mocks"
	credentialv1 "simple-webser/proto/credential/v1"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
)

func TestVerifyOTPHandler(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		body           string
		setupMock      func(*mocks.MockCredentialService)
		expectedStatus int
		expectedBody   map[string]any
	}{
		{
			name:           "success",
			method:         http.MethodPost,
			body:           `{"userId":42,"otp":"123456"}`,
			expectedStatus: http.StatusOK,
			setupMock: func(service *mocks.MockCredentialService) {
				service.EXPECT().
					VerifyOTP(gomock.Any(), 42, "123456").
					Return(&credentialv1.VerifyProspectResponse{
						IsValid: true,
						Message: "prospect verified succesfully",
					}, nil)
			},
			expectedBody: map[string]any{
				"verified": true,
			},
		},
		{
			name:           "invalid method",
			method:         http.MethodGet,
			body:           `{}`,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "invalid JSON",
			method:         http.MethodPost,
			body:           `{invalid}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "missing user ID",
			method:         http.MethodPost,
			body:           `{"otp":"123456"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid OTP",
			method:         http.MethodPost,
			body:           `{"userId":42,"otp":"000000"}`,
			expectedStatus: http.StatusUnauthorized,
			setupMock: func(service *mocks.MockCredentialService) {
				service.EXPECT().
					VerifyOTP(gomock.Any(), 42, "000000").
					Return(&credentialv1.VerifyProspectResponse{
						IsValid: false,
						Message: "invalid OTP",
					}, nil)
			},
			expectedBody: map[string]any{
				"verified": false,
			},
		},
		{
			name:   "service error",
			method: http.MethodPost,
			body:   `{"userId":42,"otp":"123456"}`,
			setupMock: func(service *mocks.MockCredentialService) {
				service.EXPECT().
					VerifyOTP(gomock.Any(), 42, "123456").
					Return(nil, errors.New("verification service unavailable"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mocks.NewMockCredentialService(ctrl)

			if test.setupMock != nil {
				test.setupMock(mockService)
			}

			req := httptest.NewRequest(
				test.method,
				"/otp/verify",
				strings.NewReader(test.body),
			)
			recorder := httptest.NewRecorder()

			VerifyOTPHandler(mockService)(recorder, req)

			if recorder.Code != test.expectedStatus {
				t.Fatalf(
					"expected status %d, got %d",
					test.expectedStatus,
					recorder.Code,
				)
			}

			if test.expectedBody != nil {
				var actual map[string]any

				if err := json.NewDecoder(recorder.Body).Decode(&actual); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				for key, expected := range test.expectedBody {
					if actual[key] != expected {
						t.Errorf(
							"expected %s=%v, got %v",
							key,
							expected,
							actual[key],
						)
					}
				}
			}

		})
	}
}

func TestSignInHandler(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		body           string
		setupMock      func(*mocks.MockCredentialService)
		expectedStatus int
		expectedBody   map[string]any
	}{
		{
			name:           "success",
			method:         http.MethodPost,
			body:           `{"email": "test@example.com","password":"ivhj*#ddFCasc112"}`,
			expectedStatus: http.StatusOK,
			setupMock: func(service *mocks.MockCredentialService) {
				service.EXPECT().
					SignIn(gomock.Any(), "test@example.com", "ivhj*#ddFCasc112").
					Return(&credentialv1.SignInResponse{
						IsValid: true,
						UserId:  "1",
						Message: "Sucessfully logged in",
					}, nil)
			},
			expectedBody: map[string]any{
				"message": "succesfully logged in",
			},
		},
		{
			name:           "invalid method",
			method:         http.MethodGet,
			body:           `{}`,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "invalid JSON",
			method:         http.MethodPost,
			body:           `{invalid}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "unable to call grpc",
			method: http.MethodPost,
			body:   `{"email": "test@example.com","password":"ivhj*#ddFCasc112"}`,
			setupMock: func(service *mocks.MockCredentialService) {
				service.EXPECT().
					SignIn(gomock.Any(), "test@example.com", "ivhj*#ddFCasc112").
					Return(nil, errors.New("gRPC unavailable"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody: map[string]any{
				"error": "gRPC unavailable",
			},
		},
	}

	tokenManager, err := auth.NewTokenManager("test-secret", time.Hour)
	if err != nil {
		t.Fatalf("failed to create token manager: %v", err)
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mocks.NewMockCredentialService(ctrl)

			if test.setupMock != nil {
				test.setupMock(mockService)
			}

			req := httptest.NewRequest(
				test.method,
				"/signin",
				strings.NewReader(test.body),
			)
			recorder := httptest.NewRecorder()

			SignInHandler(mockService, tokenManager)(recorder, req)

			if recorder.Code != test.expectedStatus {
				t.Fatalf(
					"expected status %d, got %d",
					test.expectedStatus,
					recorder.Code,
				)
			}

			if test.expectedBody != nil {
				var actual map[string]any

				if err := json.NewDecoder(recorder.Body).Decode(&actual); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				for key, expected := range test.expectedBody {
					if actual[key] != expected {
						t.Errorf(
							"expected %s=%v, got %v",
							key,
							expected,
							actual[key],
						)
					}
				}

				if test.expectedStatus == http.StatusOK {
					tokenStr, _ := actual["token"].(string)
					if tokenStr == "" {
						t.Fatal("expected non-empty JWT token in response")
					}
					claims, err := tokenManager.ValidateToken(tokenStr)
					if err != nil || claims.UserID != 1 {
						t.Fatalf("expected valid JWT for user 1, got claims=%+v err=%v", claims, err)
					}
				}
			}

		})
	}
}

func TestUserProfileHandler(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockService := mocks.NewMockCredentialService(ctrl)
		mockService.EXPECT().
			GetProfile(gomock.Any(), 42).
			Return(&credentialv1.GetProfileResponse{
				IsValid:   true,
				UserId:    42,
				Email:     "test@example.com",
				CreatedAt: "2026-12-01T10:00:00Z",
			}, nil)

		req := httptest.NewRequest(http.MethodGet, "/userprofile", nil)
		req = req.WithContext(context.WithValue(req.Context(), userIDContextKey{}, 42))
		recorder := httptest.NewRecorder()

		UserProfileHandler(mockService)(recorder, req)

		if recorder.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", recorder.Code)
		}
		var body map[string]any
		if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if body["email"] != "test@example.com" {
			t.Fatalf("unexpected body: %+v", body)
		}
	})

	t.Run("unauthorized without user context", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockService := mocks.NewMockCredentialService(ctrl)

		req := httptest.NewRequest(http.MethodGet, "/userprofile", nil)
		recorder := httptest.NewRecorder()

		UserProfileHandler(mockService)(recorder, req)
		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", recorder.Code)
		}
	})
}

func TestResendOTPHandler(t *testing.T) {
	tests := []struct {
		name            string
		method          string
		body            string
		setupMock       func(*mocks.MockCredentialService)
		expectedStatus  int
		expectedMessage string
	}{
		{
			name:   "success",
			method: http.MethodPost,
			body:   `{"userId":42}`,
			setupMock: func(service *mocks.MockCredentialService) {
				service.EXPECT().
					ResendOTP(gomock.Any(), 42).
					Return(nil)
			},
			expectedStatus:  http.StatusAccepted,
			expectedMessage: "OTP resend requested",
		},
		{
			name:           "invalid method",
			method:         http.MethodGet,
			body:           `{}`,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "invalid JSON",
			method:         http.MethodPost,
			body:           `{invalid}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "missing user ID",
			method:         http.MethodPost,
			body:           `{"userId":0}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "service error",
			method: http.MethodPost,
			body:   `{"userId":42}`,
			setupMock: func(service *mocks.MockCredentialService) {
				service.EXPECT().
					ResendOTP(gomock.Any(), 42).
					Return(errors.New("resend failed"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mocks.NewMockCredentialService(ctrl)
			if test.setupMock != nil {
				test.setupMock(mockService)
			}

			req := httptest.NewRequest(
				test.method,
				"/otp/resend",
				strings.NewReader(test.body),
			)
			recorder := httptest.NewRecorder()

			ResendOTPHandler(mockService)(recorder, req)

			if recorder.Code != test.expectedStatus {
				t.Fatalf("expected status %d, got %d", test.expectedStatus, recorder.Code)
			}

			if test.expectedMessage != "" {
				var actual map[string]string
				if err := json.NewDecoder(recorder.Body).Decode(&actual); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if actual["message"] != test.expectedMessage {
					t.Errorf("expected message %q, got %q", test.expectedMessage, actual["message"])
				}
			}
		})
	}
}

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()

	HealthHandler(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", got)
	}

	var response HealthResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Status != "OK" {
		t.Errorf("expected status %q, got %q", "OK", response.Status)
	}
	if response.Timestamp.IsZero() {
		t.Error("expected a non-zero timestamp")
	}
}

func TestSignUpHandler(t *testing.T) {
	const (
		email    = "test@example.com"
		password = "ivhj*#ddFCasc112"
	)

	tests := []struct {
		name           string
		method         string
		body           string
		setupMock      func(*mocks.MockCredentialService)
		expectedStatus int
		expectedJSON   map[string]string
		expectedPlain  string
	}{
		{
			name:   "success",
			method: http.MethodPost,
			body:   `{"email":"test@example.com","password":"ivhj*#ddFCasc112"}`,
			setupMock: func(service *mocks.MockCredentialService) {
				service.EXPECT().
					SignUp(gomock.Any(), email, password).
					Return(&credentialv1.SignUpResponse{
						IsValid: true,
						UserId:  "42",
					}, nil)
				service.EXPECT().
					StartRegistration(gomock.Any(), 42, email).
					Return(nil)
			},
			expectedStatus: http.StatusCreated,
			expectedJSON: map[string]string{
				"message": " user created succesfully",
			},
		},
		{
			name:           "invalid method",
			method:         http.MethodGet,
			body:           `{}`,
			expectedStatus: http.StatusMethodNotAllowed,
			expectedJSON:   map[string]string{"error": "method not allowed"},
		},
		{
			name:           "invalid JSON",
			method:         http.MethodPost,
			body:           `{invalid}`,
			expectedStatus: http.StatusBadRequest,
			expectedJSON:   map[string]string{"error": "invalid request body"},
		},
		{
			name:   "credential service error",
			method: http.MethodPost,
			body:   `{"email":"test@example.com","password":"ivhj*#ddFCasc112"}`,
			setupMock: func(service *mocks.MockCredentialService) {
				service.EXPECT().
					SignUp(gomock.Any(), email, password).
					Return(nil, errors.New("gRPC unavailable"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedPlain:  "gRPC unavailable",
		},
		{
			name:   "signup rejected",
			method: http.MethodPost,
			body:   `{"email":"test@example.com","password":"ivhj*#ddFCasc112"}`,
			setupMock: func(service *mocks.MockCredentialService) {
				service.EXPECT().
					SignUp(gomock.Any(), email, password).
					Return(&credentialv1.SignUpResponse{
						IsValid: false,
						Message: "email already exists",
					}, nil)
			},
			expectedStatus: http.StatusBadRequest,
			expectedJSON:   map[string]string{"error": "email already exists"},
		},
		{
			name:   "invalid returned user ID",
			method: http.MethodPost,
			body:   `{"email":"test@example.com","password":"ivhj*#ddFCasc112"}`,
			setupMock: func(service *mocks.MockCredentialService) {
				service.EXPECT().
					SignUp(gomock.Any(), email, password).
					Return(&credentialv1.SignUpResponse{
						IsValid: true,
						UserId:  "not-a-number",
					}, nil)
			},
			expectedStatus: http.StatusInternalServerError,
			expectedPlain:  "invalid user ID returned by credential service",
		},
		{
			name:   "registration workflow error",
			method: http.MethodPost,
			body:   `{"email":"test@example.com","password":"ivhj*#ddFCasc112"}`,
			setupMock: func(service *mocks.MockCredentialService) {
				service.EXPECT().
					SignUp(gomock.Any(), email, password).
					Return(&credentialv1.SignUpResponse{
						IsValid: true,
						UserId:  "42",
					}, nil)
				service.EXPECT().
					StartRegistration(gomock.Any(), 42, email).
					Return(errors.New("workflow unavailable"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedJSON:   map[string]string{"error": "workflow unavailable"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mocks.NewMockCredentialService(ctrl)
			if test.setupMock != nil {
				test.setupMock(mockService)
			}

			req := httptest.NewRequest(
				test.method,
				"/signup",
				strings.NewReader(test.body),
			)
			recorder := httptest.NewRecorder()

			SignUpHandler(mockService)(recorder, req)

			if recorder.Code != test.expectedStatus {
				t.Fatalf("expected status %d, got %d", test.expectedStatus, recorder.Code)
			}

			if test.expectedJSON != nil {
				var actual map[string]string
				if err := json.NewDecoder(recorder.Body).Decode(&actual); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				for key, expected := range test.expectedJSON {
					if actual[key] != expected {
						t.Errorf("expected %s=%q, got %q", key, expected, actual[key])
					}
				}
			}

			if test.expectedPlain != "" &&
				strings.TrimSpace(recorder.Body.String()) != test.expectedPlain {
				t.Errorf(
					"expected body %q, got %q",
					test.expectedPlain,
					strings.TrimSpace(recorder.Body.String()),
				)
			}
		})
	}
}
