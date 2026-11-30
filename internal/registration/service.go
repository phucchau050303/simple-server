package registration

import (
	"context"
	"fmt"
	"simple-webser/internal/credential"
	"simple-webser/internal/workflow"
	credentialv1 "simple-webser/proto/credential/v1"

	"go.temporal.io/sdk/client"
)

type CredentialService interface {
	SignUp(ctx context.Context, email string, password string) (*credentialv1.SignUpResponse, error)
	SignIn(ctx context.Context, email string, password string) (*credentialv1.SignInResponse, error)

	StartRegistration(ctx context.Context, email string, password string) error
	VerifyOTP(ctx context.Context, email string, code string) error
	ResendOTP(ctx context.Context, email string) error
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
	email string,
	password string,
) error {
	workflowID := "registration-" + email
	if email == "" || password == "" {
		return fmt.Errorf("email and password cannot be empty")
	}
	if !credential.FormatCheck(password) {
		return fmt.Errorf("password is not in correct format")
	}

	passwordHash, err := credential.Hash(password)
	if err != nil {
		return err
	}

	_, err = s.temporalClient.ExecuteWorkflow(
		ctx,
		client.StartWorkflowOptions{
			ID:        workflowID,
			TaskQueue: workflow.RegistrationTaskQueue,
		},
		workflow.RegistrationWorkflow,
		workflow.RegistrationInput{
			Email:        email,
			PasswordHash: passwordHash,
		},
	)

	return err
}
func (s *service) VerifyOTP(
	ctx context.Context,
	email string,
	code string,
) error {
	workflowID := "registration-" + email

	return s.temporalClient.SignalWorkflow(
		ctx,
		workflowID,
		"",
		workflow.SignalVerifyOTP,
		workflow.VerifyOTPSignal{
			Code: code,
		},
	)
}

func (s *service) ResendOTP(
	ctx context.Context,
	email string,
) error {
	workflowID := "registration-" + email

	return s.temporalClient.SignalWorkflow(
		ctx,
		workflowID,
		"",
		workflow.SignalResendOTP,
		nil,
	)
}
