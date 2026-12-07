package workflow

import (
	"context"
	"errors"
	"strings"
	"testing"

	credentialv1 "simple-webser/proto/credential/v1"

	"go.temporal.io/sdk/temporal"
	"google.golang.org/grpc"
)

type credentialClientStub struct {
	credentialv1.CredentialServiceClient
	createProspect       func(*credentialv1.CreateProspectRequest) (*credentialv1.CreateProspectResponse, error)
	updateProspect       func(*credentialv1.UpdateProspectRequest) (*credentialv1.UpdateProspectResponse, error)
	verifyProspect       func(*credentialv1.VerifyProspectRequest) (*credentialv1.VerifyProspectResponse, error)
	deleteUnverifiedUser func(*credentialv1.DeleteUnverifiedUserRequest) (*credentialv1.DeleteUnverifiedUserResponse, error)
}

func (s *credentialClientStub) CreateProspect(
	_ context.Context,
	req *credentialv1.CreateProspectRequest,
	_ ...grpc.CallOption,
) (*credentialv1.CreateProspectResponse, error) {
	return s.createProspect(req)
}

func (s *credentialClientStub) UpdateProspect(
	_ context.Context,
	req *credentialv1.UpdateProspectRequest,
	_ ...grpc.CallOption,
) (*credentialv1.UpdateProspectResponse, error) {
	return s.updateProspect(req)
}

func (s *credentialClientStub) VerifyProspect(
	_ context.Context,
	req *credentialv1.VerifyProspectRequest,
	_ ...grpc.CallOption,
) (*credentialv1.VerifyProspectResponse, error) {
	return s.verifyProspect(req)
}

func (s *credentialClientStub) DeleteUnverifiedUser(
	_ context.Context,
	req *credentialv1.DeleteUnverifiedUserRequest,
	_ ...grpc.CallOption,
) (*credentialv1.DeleteUnverifiedUserResponse, error) {
	return s.deleteUnverifiedUser(req)
}

func TestActivitiesCreateProspect(t *testing.T) {
	tests := []struct {
		name        string
		response    *credentialv1.CreateProspectResponse
		callErr     error
		expectedErr string
	}{
		{
			name: "success",
			response: &credentialv1.CreateProspectResponse{
				IsValid: true,
			},
		},
		{
			name: "rejected",
			response: &credentialv1.CreateProspectResponse{
				Message: "user is not eligible",
			},
			expectedErr: "user is not eligible",
		},
		{
			name:        "gRPC error",
			callErr:     errors.New("credential service unavailable"),
			expectedErr: "credential service unavailable",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := &credentialClientStub{
				createProspect: func(req *credentialv1.CreateProspectRequest) (*credentialv1.CreateProspectResponse, error) {
					if req.GetUserId() != testUser || req.GetOtp() != testOTP {
						t.Errorf("unexpected create prospect request: %+v", req)
					}
					return test.response, test.callErr
				},
			}

			err := NewActivities(client).CreateProspect(context.Background(), testUser, testOTP)
			assertActivityError(t, err, test.expectedErr, test.callErr)
		})
	}
}

func TestActivitiesUpdateProspect(t *testing.T) {
	tests := []struct {
		name        string
		response    *credentialv1.UpdateProspectResponse
		callErr     error
		expectedErr string
	}{
		{
			name: "success",
			response: &credentialv1.UpdateProspectResponse{
				IsValid: true,
			},
		},
		{
			name: "rejected",
			response: &credentialv1.UpdateProspectResponse{
				Message: "prospect not found",
			},
			expectedErr: "prospect not found",
		},
		{
			name:        "gRPC error",
			callErr:     errors.New("credential service unavailable"),
			expectedErr: "credential service unavailable",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := &credentialClientStub{
				updateProspect: func(req *credentialv1.UpdateProspectRequest) (*credentialv1.UpdateProspectResponse, error) {
					if req.GetUserId() != testUser || req.GetOtp() != testOTP {
						t.Errorf("unexpected update prospect request: %+v", req)
					}
					return test.response, test.callErr
				},
			}

			err := NewActivities(client).UpdateProspect(context.Background(), testUser, testOTP)
			assertActivityError(t, err, test.expectedErr, test.callErr)
		})
	}
}

func TestActivitiesVerifyProspect(t *testing.T) {
	tests := []struct {
		name        string
		response    *credentialv1.VerifyProspectResponse
		callErr     error
		expectedErr string
	}{
		{
			name: "success",
			response: &credentialv1.VerifyProspectResponse{
				IsValid: true,
			},
		},
		{
			name: "rejected",
			response: &credentialv1.VerifyProspectResponse{
				Message: "invalid OTP",
			},
			expectedErr: "invalid OTP",
		},
		{
			name:        "gRPC error",
			callErr:     errors.New("credential service unavailable"),
			expectedErr: "credential service unavailable",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := &credentialClientStub{
				verifyProspect: func(req *credentialv1.VerifyProspectRequest) (*credentialv1.VerifyProspectResponse, error) {
					if req.GetUserId() != testUser || req.GetOtp() != testOTP {
						t.Errorf("unexpected verify prospect request: %+v", req)
					}
					return test.response, test.callErr
				},
			}

			err := NewActivities(client).VerifyProspect(context.Background(), testUser, testOTP)
			assertActivityError(t, err, test.expectedErr, test.callErr)
		})
	}
}

func TestActivitiesDeleteUnverifiedUser(t *testing.T) {
	client := &credentialClientStub{
		deleteUnverifiedUser: func(req *credentialv1.DeleteUnverifiedUserRequest) (*credentialv1.DeleteUnverifiedUserResponse, error) {
			if req.GetUserId() != testUser {
				t.Errorf("unexpected delete request: %+v", req)
			}
			return &credentialv1.DeleteUnverifiedUserResponse{IsValid: true}, nil
		},
	}

	if err := NewActivities(client).DeleteUnverifiedUser(context.Background(), testUser); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func assertActivityError(t *testing.T, err error, expectedMessage string, cause error) {
	t.Helper()

	if expectedMessage == "" {
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), expectedMessage) {
		t.Fatalf("expected error containing %q, got %v", expectedMessage, err)
	}
	if cause != nil && errors.Is(err, cause) {
		return
	}

	var appErr *temporal.ApplicationError
	if !errors.As(err, &appErr) || appErr.Type() != "ValidationError" {
		t.Errorf("expected a ValidationError application error, got %T: %v", err, err)
	}
}
