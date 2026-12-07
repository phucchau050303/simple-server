package credential

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"simple-webser/internal/user"
	"simple-webser/mocks"

	"github.com/golang/mock/gomock"
)

const validSignupPassword = "ValidPassword123!"

func TestServiceSignUpValidation(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		message  string
	}{
		{name: "empty email", email: "", password: validSignupPassword, message: "Email and password cannot be null!"},
		{name: "empty password", email: "user@example.com", password: "", message: "Email and password cannot be null!"},
		{name: "invalid password format", email: "user@example.com", password: "password", message: "Password is not in correct format!"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			repo := mocks.NewMockRepository(ctrl)

			response, err := NewService(repo).SignUp(context.Background(), test.email, test.password)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if response.GetIsValid() || response.GetMessage() != test.message {
				t.Fatalf("unexpected response: %+v", response)
			}
		})
	}
}

func TestServiceSignUpRejectsExistingUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	repo := mocks.NewMockRepository(ctrl)
	repo.EXPECT().Exists(gomock.Any(), "user@example.com").Return(true, nil)

	response, err := NewService(repo).SignUp(context.Background(), "user@example.com", validSignupPassword)
	if err != nil || response.GetIsValid() || response.GetMessage() != "User already registered" {
		t.Fatalf("unexpected result: response=%+v err=%v", response, err)
	}
}

func TestServiceSignUpReturnsExistsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	repo := mocks.NewMockRepository(ctrl)
	wantErr := errors.New("database unavailable")
	repo.EXPECT().Exists(gomock.Any(), "user@example.com").Return(false, wantErr)

	response, err := NewService(repo).SignUp(context.Background(), "user@example.com", validSignupPassword)
	if response != nil || !errors.Is(err, wantErr) || !strings.Contains(err.Error(), "failed to check user") {
		t.Fatalf("unexpected result: response=%+v err=%v", response, err)
	}
}

func TestServiceSignUpCreatesUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	repo := mocks.NewMockRepository(ctrl)
	repo.EXPECT().Exists(gomock.Any(), "user@example.com").Return(false, nil)
	repo.EXPECT().Create(gomock.Any(), "user@example.com", gomock.Any()).DoAndReturn(
		func(_ context.Context, _ string, passwordHash string) (int, error) {
			if passwordHash == validSignupPassword || passwordHash == "" {
				t.Errorf("expected password to be hashed, got %q", passwordHash)
			}
			match, err := Verify(validSignupPassword, passwordHash)
			if err != nil || !match {
				t.Errorf("expected hash to verify, match=%v err=%v", match, err)
			}
			return 42, nil
		},
	)

	response, err := NewService(repo).SignUp(context.Background(), "user@example.com", validSignupPassword)
	if err != nil || !response.GetIsValid() || response.GetUserId() != "42" {
		t.Fatalf("unexpected result: response=%+v err=%v", response, err)
	}
}

func TestServiceSignUpReturnsCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	repo := mocks.NewMockRepository(ctrl)
	wantErr := errors.New("insert failed")
	repo.EXPECT().Exists(gomock.Any(), "user@example.com").Return(false, nil)
	repo.EXPECT().Create(gomock.Any(), "user@example.com", gomock.Any()).Return(0, wantErr)

	response, err := NewService(repo).SignUp(context.Background(), "user@example.com", validSignupPassword)
	if response != nil || !errors.Is(err, wantErr) || !strings.Contains(err.Error(), "failed to insert user") {
		t.Fatalf("unexpected result: response=%+v err=%v", response, err)
	}
}

func TestServiceSignIn(t *testing.T) {
	passwordHash, err := Hash(validSignupPassword)
	if err != nil {
		t.Fatalf("failed to hash test password: %v", err)
	}

	tests := []struct {
		name            string
		email           string
		password        string
		userID          int
		storedHash      string
		findErr         error
		expectedValid   bool
		expectedUserID  string
		expectedMessage string
		wantErr         bool
	}{
		{
			name:            "success",
			email:           "user@example.com",
			password:        validSignupPassword,
			userID:          42,
			storedHash:      passwordHash,
			expectedValid:   true,
			expectedUserID:  "42",
			expectedMessage: "Sucessfully logged in",
		},
		{
			name:            "user not found",
			email:           "missing@example.com",
			password:        validSignupPassword,
			findErr:         sql.ErrNoRows,
			expectedMessage: "user not found",
		},
		{
			name:            "password does not match",
			email:           "user@example.com",
			password:        "DifferentPassword123!",
			userID:          42,
			storedHash:      passwordHash,
			expectedMessage: "Password not match",
		},
		{
			name:     "repository error",
			email:    "user@example.com",
			password: validSignupPassword,
			findErr:  errors.New("database unavailable"),
			wantErr:  true,
		},
		{
			name:       "invalid stored password hash",
			email:      "user@example.com",
			password:   validSignupPassword,
			userID:     42,
			storedHash: "invalid-hash",
			wantErr:    true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			repo := mocks.NewMockRepository(ctrl)
			repo.EXPECT().
				FindCredentials(gomock.Any(), test.email).
				Return(test.userID, test.storedHash, test.findErr)

			response, err := NewService(repo).SignIn(context.Background(), test.email, test.password)
			if test.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				if response != nil {
					t.Fatalf("expected nil response on error, got %+v", response)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if response == nil {
				t.Fatal("expected a response, got nil")
			}
			if response.GetIsValid() != test.expectedValid {
				t.Errorf("expected IsValid=%v, got %v", test.expectedValid, response.GetIsValid())
			}
			if response.GetUserId() != test.expectedUserID {
				t.Errorf("expected UserId=%q, got %q", test.expectedUserID, response.GetUserId())
			}
			if response.GetMessage() != test.expectedMessage {
				t.Errorf("expected Message=%q, got %q", test.expectedMessage, response.GetMessage())
			}
		})
	}
}

func TestServiceCreateProspect(t *testing.T) {
	tests := []struct {
		name            string
		userID          int
		otp             string
		repositoryErr   error
		expectedValid   bool
		expectedMessage string
		expectedID      string
		wantErr         bool
	}{
		{
			name:            "success",
			userID:          42,
			otp:             "123456",
			expectedValid:   true,
			expectedMessage: "prospect created successfully",
			expectedID:      "42",
		},
		{
			name:            "invalid user ID",
			userID:          0,
			otp:             "123456",
			expectedMessage: "User ID and OTP are required",
		},
		{
			name:            "missing OTP",
			userID:          42,
			expectedMessage: "User ID and OTP are required",
		},
		{
			name:          "repository error",
			userID:        42,
			otp:           "123456",
			repositoryErr: errors.New("insert failed"),
			wantErr:       true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			repo := mocks.NewMockRepository(ctrl)
			if test.userID > 0 && test.otp != "" {
				repo.EXPECT().
					CreateProspect(gomock.Any(), test.userID, test.otp).
					Return(test.repositoryErr)
			}

			response, err := NewService(repo).CreateProspect(context.Background(), test.userID, test.otp)
			if test.wantErr {
				if !errors.Is(err, test.repositoryErr) || !strings.Contains(err.Error(), "failed to create prospect") {
					t.Fatalf("expected wrapped repository error, got %v", err)
				}
				if response != nil {
					t.Fatalf("expected nil response on error, got %+v", response)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if response == nil {
				t.Fatal("expected a response, got nil")
			}
			if response.GetIsValid() != test.expectedValid {
				t.Errorf("expected IsValid=%v, got %v", test.expectedValid, response.GetIsValid())
			}
			if response.GetMessage() != test.expectedMessage {
				t.Errorf("expected Message=%q, got %q", test.expectedMessage, response.GetMessage())
			}
			if response.GetProspectId() != test.expectedID {
				t.Errorf("expected ProspectId=%q, got %q", test.expectedID, response.GetProspectId())
			}
		})
	}
}

func TestServiceUpdateProspect(t *testing.T) {
	tests := []struct {
		name          string
		userID        int
		otp           string
		repositoryErr error
		wantErr       string
	}{
		{
			name:   "success",
			userID: 42,
			otp:    "123456",
		},
		{
			name:    "invalid user ID",
			userID:  0,
			otp:     "123456",
			wantErr: "user ID and OTP are required",
		},
		{
			name:    "missing OTP",
			userID:  42,
			wantErr: "user ID and OTP are required",
		},
		{
			name:          "repository error",
			userID:        42,
			otp:           "123456",
			repositoryErr: errors.New("update failed"),
			wantErr:       "failed to update prospect",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			repo := mocks.NewMockRepository(ctrl)
			if test.userID > 0 && test.otp != "" {
				repo.EXPECT().
					UpdateProspect(gomock.Any(), test.userID, test.otp).
					Return(test.repositoryErr)
			}

			err := NewService(repo).UpdateProspect(context.Background(), test.userID, test.otp)
			if test.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("expected error containing %q, got %v", test.wantErr, err)
			}
			if test.repositoryErr != nil && !errors.Is(err, test.repositoryErr) {
				t.Errorf("expected wrapped error %v, got %v", test.repositoryErr, err)
			}
		})
	}
}

func TestServiceVerifyProspect(t *testing.T) {
	tests := []struct {
		name          string
		userID        int
		otp           string
		repositoryErr error
		wantErr       string
	}{
		{
			name:   "success",
			userID: 42,
			otp:    "123456",
		},
		{
			name:    "invalid user ID",
			userID:  0,
			otp:     "123456",
			wantErr: "user ID and OTP are required",
		},
		{
			name:    "missing OTP",
			userID:  42,
			wantErr: "user ID and OTP are required",
		},
		{
			name:          "repository error",
			userID:        42,
			otp:           "123456",
			repositoryErr: errors.New("verification failed"),
			wantErr:       "failed to verify prospect",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			repo := mocks.NewMockRepository(ctrl)
			if test.userID > 0 && test.otp != "" {
				repo.EXPECT().
					VerifyProspect(gomock.Any(), test.userID, test.otp).
					Return(test.repositoryErr)
			}

			err := NewService(repo).VerifyProspect(context.Background(), test.userID, test.otp)
			if test.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("expected error containing %q, got %v", test.wantErr, err)
			}
			if test.repositoryErr != nil && !errors.Is(err, test.repositoryErr) {
				t.Errorf("expected wrapped error %v, got %v", test.repositoryErr, err)
			}
		})
	}
}

func TestServiceDeleteUnverifiedUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	repo := mocks.NewMockRepository(ctrl)
	repo.EXPECT().DeleteUnverifiedUser(gomock.Any(), 42).Return(nil)

	if err := NewService(repo).DeleteUnverifiedUser(context.Background(), 42); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := NewService(repo).DeleteUnverifiedUser(context.Background(), 0); err == nil {
		t.Fatal("expected validation error for userID=0")
	}
}

func TestServiceGetProfile(t *testing.T) {
	createdAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		repo := mocks.NewMockRepository(ctrl)
		repo.EXPECT().FindProfile(gomock.Any(), 42).Return(user.User{
			ID:        42,
			Email:     "user@example.com",
			Verified:  true,
			CreatedAt: createdAt,
		}, nil)

		resp, err := NewService(repo).GetProfile(context.Background(), 42)
		if err != nil || !resp.GetIsValid() || resp.GetEmail() != "user@example.com" || resp.GetUserId() != 42 {
			t.Fatalf("unexpected response: resp=%+v err=%v", resp, err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		repo := mocks.NewMockRepository(ctrl)
		repo.EXPECT().FindProfile(gomock.Any(), 42).Return(user.User{}, sql.ErrNoRows)

		resp, err := NewService(repo).GetProfile(context.Background(), 42)
		if err != nil || resp.GetIsValid() || resp.GetMessage() != "user not found" {
			t.Fatalf("unexpected response: resp=%+v err=%v", resp, err)
		}
	})
}
