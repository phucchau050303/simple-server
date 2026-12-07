package credential

import (
	"context"
	"errors"
	"testing"

	"simple-webser/mocks"
	credentialv1 "simple-webser/proto/credential/v1"

	"github.com/golang/mock/gomock"
)

func TestServerSignIn(t *testing.T) {
	tests := []struct {
		name       string
		response   *credentialv1.SignInResponse
		serviceErr error
	}{
		{
			name: "success",
			response: &credentialv1.SignInResponse{
				IsValid: true,
				UserId:  "42",
			},
		},
		{
			name:       "service error",
			serviceErr: errors.New("sign in failed"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			service := mocks.NewMockService(ctrl)
			ctx := context.Background()

			service.EXPECT().
				SignIn(gomock.Any(), "user@example.com", "Password123!").
				Return(test.response, test.serviceErr)

			response, err := NewServer(service).SignIn(ctx, &credentialv1.SignInRequest{
				Email:    "user@example.com",
				Password: "Password123!",
			})
			if response != test.response {
				t.Errorf("expected response %p, got %p", test.response, response)
			}
			if err != test.serviceErr {
				t.Errorf("expected error %v, got %v", test.serviceErr, err)
			}
		})
	}
}

func TestServerSignUp(t *testing.T) {
	tests := []struct {
		name       string
		response   *credentialv1.SignUpResponse
		serviceErr error
	}{
		{
			name: "success",
			response: &credentialv1.SignUpResponse{
				IsValid: true,
				UserId:  "42",
			},
		},
		{
			name:       "service error",
			serviceErr: errors.New("sign up failed"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			service := mocks.NewMockService(ctrl)

			service.EXPECT().
				SignUp(gomock.Any(), "user@example.com", "Password123!").
				Return(test.response, test.serviceErr)

			response, err := NewServer(service).SignUp(
				context.Background(),
				&credentialv1.SignUpRequest{
					Email:    "user@example.com",
					Password: "Password123!",
				},
			)
			if response != test.response {
				t.Errorf("expected response %p, got %p", test.response, response)
			}
			if err != test.serviceErr {
				t.Errorf("expected error %v, got %v", test.serviceErr, err)
			}
		})
	}
}

func TestServerCreateProspect(t *testing.T) {
	tests := []struct {
		name       string
		response   *credentialv1.CreateProspectResponse
		serviceErr error
	}{
		{
			name: "success",
			response: &credentialv1.CreateProspectResponse{
				IsValid:    true,
				ProspectId: "42",
			},
		},
		{
			name:       "service error",
			serviceErr: errors.New("create prospect failed"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			service := mocks.NewMockService(ctrl)

			service.EXPECT().
				CreateProspect(gomock.Any(), 42, "123456").
				Return(test.response, test.serviceErr)

			response, err := NewServer(service).CreateProspect(
				context.Background(),
				&credentialv1.CreateProspectRequest{
					UserId: 42,
					Otp:    "123456",
				},
			)
			if response != test.response {
				t.Errorf("expected response %p, got %p", test.response, response)
			}
			if err != test.serviceErr {
				t.Errorf("expected error %v, got %v", test.serviceErr, err)
			}
		})
	}
}

func TestServerUpdateProspect(t *testing.T) {
	tests := []struct {
		name            string
		serviceErr      error
		expectedValid   bool
		expectedMessage string
	}{
		{
			name:            "success",
			expectedValid:   true,
			expectedMessage: "prospect updated successfully",
		},
		{
			name:            "service error",
			serviceErr:      errors.New("update failed"),
			expectedMessage: "update failed",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			service := mocks.NewMockService(ctrl)

			service.EXPECT().
				UpdateProspect(gomock.Any(), 42, "123456").
				Return(test.serviceErr)

			response, err := NewServer(service).UpdateProspect(
				context.Background(),
				&credentialv1.UpdateProspectRequest{
					UserId: 42,
					Otp:    "123456",
				},
			)
			if err != nil {
				t.Fatalf("expected nil RPC error, got %v", err)
			}
			if response.GetIsValid() != test.expectedValid {
				t.Errorf("expected IsValid=%v, got %v", test.expectedValid, response.GetIsValid())
			}
			if response.GetMessage() != test.expectedMessage {
				t.Errorf("expected Message=%q, got %q", test.expectedMessage, response.GetMessage())
			}
		})
	}
}

func TestServerVerifyProspect(t *testing.T) {
	tests := []struct {
		name            string
		serviceErr      error
		expectedValid   bool
		expectedMessage string
	}{
		{
			name:            "success",
			expectedValid:   true,
			expectedMessage: "prospect verified successfully",
		},
		{
			name:            "service error",
			serviceErr:      errors.New("verification failed"),
			expectedMessage: "verification failed",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			service := mocks.NewMockService(ctrl)

			service.EXPECT().
				VerifyProspect(gomock.Any(), 42, "123456").
				Return(test.serviceErr)

			response, err := NewServer(service).VerifyProspect(
				context.Background(),
				&credentialv1.VerifyProspectRequest{
					UserId: 42,
					Otp:    "123456",
				},
			)
			if err != nil {
				t.Fatalf("expected nil RPC error, got %v", err)
			}
			if response.GetIsValid() != test.expectedValid {
				t.Errorf("expected IsValid=%v, got %v", test.expectedValid, response.GetIsValid())
			}
			if response.GetMessage() != test.expectedMessage {
				t.Errorf("expected Message=%q, got %q", test.expectedMessage, response.GetMessage())
			}
		})
	}
}

func TestServerDeleteUnverifiedUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	service := mocks.NewMockService(ctrl)
	service.EXPECT().DeleteUnverifiedUser(gomock.Any(), 42).Return(nil)

	resp, err := NewServer(service).DeleteUnverifiedUser(context.Background(), &credentialv1.DeleteUnverifiedUserRequest{UserId: 42})
	if err != nil || !resp.GetIsValid() {
		t.Fatalf("unexpected response: resp=%+v err=%v", resp, err)
	}
}

func TestServerGetProfile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	service := mocks.NewMockService(ctrl)
	want := &credentialv1.GetProfileResponse{IsValid: true, UserId: 42, Email: "user@example.com"}
	service.EXPECT().GetProfile(gomock.Any(), 42).Return(want, nil)

	resp, err := NewServer(service).GetProfile(context.Background(), &credentialv1.GetProfileRequest{UserId: 42})
	if err != nil || resp != want {
		t.Fatalf("unexpected response: resp=%+v err=%v", resp, err)
	}
}
