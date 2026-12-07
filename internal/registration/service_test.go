package registration

import (
	"context"
	"errors"
	"testing"

	"simple-webser/internal/workflow"
	credentialv1 "simple-webser/proto/credential/v1"

	"go.temporal.io/sdk/client"
	"google.golang.org/grpc"
)

type credentialClientStub struct {
	credentialv1.CredentialServiceClient
	signUpResponse  *credentialv1.SignUpResponse
	signInResponse  *credentialv1.SignInResponse
	verifyResponse  *credentialv1.VerifyProspectResponse
	profileResponse *credentialv1.GetProfileResponse
	err             error
	lastSignUp      *credentialv1.SignUpRequest
	lastSignIn      *credentialv1.SignInRequest
	lastVerify      *credentialv1.VerifyProspectRequest
	lastProfile     *credentialv1.GetProfileRequest
}

func (c *credentialClientStub) SignUp(_ context.Context, req *credentialv1.SignUpRequest, _ ...grpc.CallOption) (*credentialv1.SignUpResponse, error) {
	c.lastSignUp = req
	return c.signUpResponse, c.err
}
func (c *credentialClientStub) SignIn(_ context.Context, req *credentialv1.SignInRequest, _ ...grpc.CallOption) (*credentialv1.SignInResponse, error) {
	c.lastSignIn = req
	return c.signInResponse, c.err
}
func (c *credentialClientStub) VerifyProspect(_ context.Context, req *credentialv1.VerifyProspectRequest, _ ...grpc.CallOption) (*credentialv1.VerifyProspectResponse, error) {
	c.lastVerify = req
	return c.verifyResponse, c.err
}
func (c *credentialClientStub) GetProfile(_ context.Context, req *credentialv1.GetProfileRequest, _ ...grpc.CallOption) (*credentialv1.GetProfileResponse, error) {
	c.lastProfile = req
	return c.profileResponse, c.err
}

type temporalClientStub struct {
	client.Client
	executeOptions       client.StartWorkflowOptions
	executeArgs          []any
	signalID, signalName string
	signalArg            any
	err                  error
}

func (c *temporalClientStub) ExecuteWorkflow(_ context.Context, options client.StartWorkflowOptions, workflowFn any, args ...any) (client.WorkflowRun, error) {
	c.executeOptions = options
	c.executeArgs = append([]any{workflowFn}, args...)
	return nil, c.err
}
func (c *temporalClientStub) SignalWorkflow(_ context.Context, workflowID, _ string, signalName string, arg any) error {
	c.signalID = workflowID
	c.signalName = signalName
	c.signalArg = arg
	return c.err
}

func TestServiceSignUpAndSignInForwardRequests(t *testing.T) {
	credentials := &credentialClientStub{signUpResponse: &credentialv1.SignUpResponse{IsValid: true}, signInResponse: &credentialv1.SignInResponse{IsValid: true}}
	svc := &service{credentialClient: credentials}
	if _, err := svc.SignUp(context.Background(), "a@b.com", "secret"); err != nil {
		t.Fatal(err)
	}
	if credentials.lastSignUp.GetEmail() != "a@b.com" || credentials.lastSignUp.GetPassword() != "secret" {
		t.Fatalf("unexpected signup request: %+v", credentials.lastSignUp)
	}
	if _, err := svc.SignIn(context.Background(), "a@b.com", "secret"); err != nil {
		t.Fatal(err)
	}
	if credentials.lastSignIn.GetEmail() != "a@b.com" || credentials.lastSignIn.GetPassword() != "secret" {
		t.Fatalf("unexpected signin request: %+v", credentials.lastSignIn)
	}
}

func TestServiceStartRegistration(t *testing.T) {
	temporal := &temporalClientStub{}
	if err := (&service{temporalClient: temporal}).StartRegistration(context.Background(), 42, "a@b.com"); err != nil {
		t.Fatal(err)
	}
	if temporal.executeOptions.ID != "registration-42" || temporal.executeOptions.TaskQueue != workflow.RegistrationTaskQueue {
		t.Fatalf("unexpected workflow options: %+v", temporal.executeOptions)
	}
	input, ok := temporal.executeArgs[1].(workflow.RegistrationInput)
	if !ok || input.UserID != 42 || input.Email != "a@b.com" {
		t.Fatalf("unexpected workflow input: %+v", temporal.executeArgs)
	}
}

func TestServiceVerifyOTPSignalsTemporal(t *testing.T) {
	credentials := &credentialClientStub{verifyResponse: &credentialv1.VerifyProspectResponse{IsValid: true}}
	temporal := &temporalClientStub{}
	svc := &service{credentialClient: credentials, temporalClient: temporal}
	response, err := svc.VerifyOTP(context.Background(), 42, "123456")
	if err != nil || !response.GetIsValid() {
		t.Fatalf("unexpected result: response=%v err=%v", response, err)
	}
	if credentials.lastVerify.GetUserId() != 42 || credentials.lastVerify.GetOtp() != "123456" {
		t.Fatalf("unexpected verify request: %+v", credentials.lastVerify)
	}
	if temporal.signalID != "registration-42" || temporal.signalName != workflow.SignalVerifyOTP {
		t.Fatalf("unexpected signal: %q %q", temporal.signalID, temporal.signalName)
	}

	credentials.verifyResponse = &credentialv1.VerifyProspectResponse{IsValid: false, Message: "invalid OTP"}
	temporal.signalID = ""
	temporal.err = errors.New("workflow already closed")
	response, err = svc.VerifyOTP(context.Background(), 42, "000000")
	if err != nil || response.GetIsValid() {
		t.Fatalf("unexpected invalid result: response=%v err=%v", response, err)
	}
	if temporal.signalID != "registration-42" {
		t.Fatal("invalid OTP should still signal Temporal to keep attempt count synced")
	}
}

func TestServiceGetProfile(t *testing.T) {
	credentials := &credentialClientStub{
		profileResponse: &credentialv1.GetProfileResponse{IsValid: true, UserId: 42, Email: "a@b.com"},
	}
	svc := &service{credentialClient: credentials}
	resp, err := svc.GetProfile(context.Background(), 42)
	if err != nil || !resp.GetIsValid() || credentials.lastProfile.GetUserId() != 42 {
		t.Fatalf("unexpected profile result: resp=%+v err=%v", resp, err)
	}
}

func TestServicePropagatesDependencyErrors(t *testing.T) {
	wantErr := errors.New("dependency unavailable")
	if _, err := (&service{credentialClient: &credentialClientStub{err: wantErr}}).SignUp(context.Background(), "a@b.com", "secret"); !errors.Is(err, wantErr) {
		t.Fatalf("expected %v, got %v", wantErr, err)
	}
	temporal := &temporalClientStub{err: wantErr}
	svc := &service{credentialClient: &credentialClientStub{verifyResponse: &credentialv1.VerifyProspectResponse{IsValid: true}}, temporalClient: temporal}
	if _, err := svc.VerifyOTP(context.Background(), 42, "123456"); !errors.Is(err, wantErr) {
		t.Fatalf("expected %v, got %v", wantErr, err)
	}
}
