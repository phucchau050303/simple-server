package workflow

import (
	"fmt"
	"simple-webser/internal/prospect"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func generateOTPCode(ctx workflow.Context) (string, error) {
	var otpCode string

	err := workflow.SideEffect(ctx, func(ctx workflow.Context) any {
		otp, err := prospect.NewOTP()
		if err != nil {
			return ""
		}

		return otp.Code
	}).Get(&otpCode)

	if err != nil {
		return "", fmt.Errorf("failed to retrieve OTP from SideEffect: %w", err)
	}

	if otpCode == "" {
		return "", fmt.Errorf("OTP generation returned an empty code")
	}

	return otpCode, nil
}

func RegistrationWorkflow(ctx workflow.Context, input RegistrationInput) error {
	logger := workflow.GetLogger(ctx)

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	otpCode, err := generateOTPCode(ctx)
	if err != nil || otpCode == "" {
		return fmt.Errorf("failed to generate OTP: %w", err)
	}

	var a *Activities
	if err := workflow.ExecuteActivity(ctx, a.CreateProspect, input.UserID, otpCode).Get(ctx, nil); err != nil {
		return err
	}

	err = workflow.ExecuteActivity(ctx, a.SendOTPEmail, input.Email, otpCode).Get(ctx, nil)

	if err != nil {
		return err
	}

	otpExpiresAt := workflow.Now(ctx).Add(15 * time.Minute)
	attempts := 0
	verified := false
	done := false
	var workflowErr error

	verifyChan := workflow.GetSignalChannel(ctx, SignalVerifyOTP)
	resendChan := workflow.GetSignalChannel(ctx, SignalResendOTP)

	expiryTimer := workflow.NewTimer(ctx, 24*time.Hour)

	for !verified && !done {
		selector := workflow.NewSelector(ctx)
		selector.AddReceive(verifyChan, func(c workflow.ReceiveChannel, more bool) {
			var sig VerifyOTPSignal
			c.Receive(ctx, &sig)

			//If OTP expires, reject
			if workflow.Now(ctx).After(otpExpiresAt) {
				logger.Warn("OTP expired, ignoring verification attempts", "user_id", input.UserID)
				return
			}

			//wrong otp: increment attempts and lock at 5
			if sig.Code != otpCode {
				attempts++
				logger.Warn("Invalid OTP", "user_id", input.UserID, "attempts", attempts)

				if attempts >= 5 {
					workflowErr = temporal.NewNonRetryableApplicationError(
						"account locked due to too many failed attempts",
						"AccountLocked",
						nil,
					)
					done = true
				}
				return
			}

			// A valid OTP completes the registration workflow. Set both state
			// flags explicitly so the selector loop cannot continue waiting on
			// the resend channel or the expiry timer after verification.
			verified = true
			done = true
			logger.Info("OTP verified; completing registration", "user_id", input.UserID)

		})

		selector.AddReceive(resendChan, func(c workflow.ReceiveChannel, more bool) {
			c.Receive(ctx, nil)

			newOTPCode, genErr := generateOTPCode(ctx)
			if genErr != nil {
				workflowErr = genErr
				done = true
				return
			}

			otpCode = newOTPCode
			otpExpiresAt = workflow.Now(ctx).Add(15 * time.Minute)
			attempts = 0

			updateErr := workflow.ExecuteActivity(ctx, a.UpdateProspect, input.UserID, otpCode).Get(ctx, nil)
			if updateErr != nil {
				workflowErr = updateErr
				done = true
				return
			}

			sendErr := workflow.ExecuteActivity(ctx, a.SendOTPEmail, input.Email, otpCode).Get(ctx, nil)
			if sendErr != nil {
				workflowErr = sendErr
				done = true
				return
			}

			logger.Info("Resent new OTP", "email", input.Email)
		})

		selector.AddFuture(expiryTimer, func(f workflow.Future) {
			timerErr := f.Get(ctx, nil)
			if timerErr != nil {
				workflowErr = timerErr
				done = true
				return
			}

			if cleanupErr := workflow.ExecuteActivity(ctx, a.DeleteUnverifiedUser, input.UserID).Get(ctx, nil); cleanupErr != nil {
				workflowErr = cleanupErr
				done = true
				return
			}

			workflowErr = temporal.NewNonRetryableApplicationError(
				"Registration expired after 24 hours",
				"RegistrationExpired",
				nil,
			)
			done = true
		})

		selector.Select(ctx)
	}

	if workflowErr != nil {
		return workflowErr
	}

	return nil
}
