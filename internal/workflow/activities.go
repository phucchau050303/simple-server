package workflow

import (
	"context"
	credentialv1 "simple-webser/proto/credential/v1"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
)

type Activities struct {
	CredentialClient credentialv1.CredentialServiceClient
}

func NewActivities(credentialClient credentialv1.CredentialServiceClient) *Activities {
	return &Activities{
		CredentialClient: credentialClient,
	}
}

func (a *Activities) SendOTPEmail(ctx context.Context, email string, otp string) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Sending OTP email", "email", email, "otp", otp)
	return nil
}

func (a *Activities) CreateProspect(ctx context.Context, userID int32, otp string) error {
	response, err := a.CredentialClient.CreateProspect(ctx, &credentialv1.CreateProspectRequest{UserId: userID, Otp: otp})
	if err != nil {
		return err
	}
	if !response.GetIsValid() {
		return temporal.NewNonRetryableApplicationError(response.GetMessage(), "ValidationError", nil)
	}
	return nil
}

func (a *Activities) UpdateProspect(ctx context.Context, userID int32, otp string) error {
	response, err := a.CredentialClient.UpdateProspect(ctx, &credentialv1.UpdateProspectRequest{UserId: userID, Otp: otp})
	if err != nil {
		return err
	}
	if !response.GetIsValid() {
		return temporal.NewNonRetryableApplicationError(response.GetMessage(), "ValidationError", nil)
	}
	return nil
}

func (a *Activities) VerifyProspect(ctx context.Context, userID int32, otp string) error {
	response, err := a.CredentialClient.VerifyProspect(ctx, &credentialv1.VerifyProspectRequest{UserId: userID, Otp: otp})
	if err != nil {
		return err
	}
	if !response.GetIsValid() {
		return temporal.NewNonRetryableApplicationError(response.GetMessage(), "ValidationError", nil)
	}
	return nil
}

func (a *Activities) DeleteUnverifiedUser(ctx context.Context, userID int32) error {
	response, err := a.CredentialClient.DeleteUnverifiedUser(ctx, &credentialv1.DeleteUnverifiedUserRequest{UserId: userID})
	if err != nil {
		return err
	}
	if !response.GetIsValid() {
		return temporal.NewNonRetryableApplicationError(response.GetMessage(), "ValidationError", nil)
	}
	return nil
}
