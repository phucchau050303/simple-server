package registration

import (
	"context"
	"simple-webser/internal/workflow"
	credentialv1 "simple-webser/proto/credential/v1"
	"strconv"

	"go.temporal.io/sdk/client"
)

type CredentialService interface {
	SignUp(ctx context.Context, email string, password string) (*credentialv1.SignUpResponse, error)
	SignIn(ctx context.Context, email string, password string) (*credentialv1.SignInResponse, error)

	StartRegistration(ctx context.Context, userID int, email string) error
	VerifyOTP(ctx context.Context, userID int, code string) (*credentialv1.VerifyProspectResponse, error)
	ResendOTP(ctx context.Context, userID int) error
	GetProfile(ctx context.Context, userID int) (*credentialv1.GetProfileResponse, error)
}

type service struct {
	credentialClient credentialv1.CredentialServiceClient
	temporalClient   client.Client
}

func NewService(
	client credentialv1.CredentialServiceClient,
	temporalClient client.Client,
) CredentialService {

	return &service{
		credentialClient: client,
		temporalClient:   temporalClient,
	}
}

func (s *service) SignUp(
	ctx context.Context,
	email string,
	password string,
) (*credentialv1.SignUpResponse, error) {
	return s.credentialClient.SignUp(
		ctx,
		&credentialv1.SignUpRequest{
			Email:    email,
			Password: password,
		},
	)
}

func (s *service) SignIn(
	ctx context.Context,
	email string,
	password string,
) (*credentialv1.SignInResponse, error) {
	return s.credentialClient.SignIn(
		ctx,
		&credentialv1.SignInRequest{
			Email:    email,
			Password: password,
		},
	)
}

func (s *service) StartRegistration(
	ctx context.Context,
	userID int,
	email string,
) error {
	workflowID := "registration-" + strconv.Itoa(userID)

	_, err := s.temporalClient.ExecuteWorkflow(
		ctx,
		client.StartWorkflowOptions{
			ID:        workflowID,
			TaskQueue: workflow.RegistrationTaskQueue,
		},
		workflow.RegistrationWorkflow,
		workflow.RegistrationInput{
			UserID: int32(userID),
			Email:  email,
		},
	)

	return err
}
func (s *service) VerifyOTP(
	ctx context.Context,
	userID int,
	code string,
) (*credentialv1.VerifyProspectResponse, error) {
	response, err := s.credentialClient.VerifyProspect(
		ctx,
		&credentialv1.VerifyProspectRequest{
			UserId: int32(userID),
			Otp:    code,
		},
	)
	if err != nil {
		return nil, err
	}

	workflowID := "registration-" + strconv.Itoa(userID)
	signalErr := s.temporalClient.SignalWorkflow(
		ctx,
		workflowID,
		"",
		workflow.SignalVerifyOTP,
		workflow.VerifyOTPSignal{Code: code},
	)
	if !response.GetIsValid() {
		return response, nil
	}
	if signalErr != nil {
		return nil, signalErr
	}

	return response, nil
}

func (s *service) ResendOTP(
	ctx context.Context,
	userID int,
) error {
	workflowID := "registration-" + strconv.Itoa(userID)

	return s.temporalClient.SignalWorkflow(
		ctx,
		workflowID,
		"",
		workflow.SignalResendOTP,
		nil,
	)
}

func (s *service) GetProfile(
	ctx context.Context,
	userID int,
) (*credentialv1.GetProfileResponse, error) {
	return s.credentialClient.GetProfile(
		ctx,
		&credentialv1.GetProfileRequest{
			UserId: int32(userID),
		},
	)
}
