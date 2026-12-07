package workflow

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
)

const (
	testOTP   = "123456"
	testEmail = "user@example.com"
	testUser  = int32(42)
)

func newRegistrationTestEnv() *testsuite.TestWorkflowEnvironment {
	return (&testsuite.WorkflowTestSuite{}).NewTestWorkflowEnvironment()
}

func TestRegistrationWorkflowCompletesWhenOTPIsVerified(t *testing.T) {
	env := newRegistrationTestEnv()
	env.OnSideEffect().Return(testOTP).Once()

	var activities *Activities
	env.OnActivity(activities.CreateProspect, mock.Anything, testUser, testOTP).
		Return(nil).
		Once()
	env.OnActivity(activities.SendOTPEmail, mock.Anything, testEmail, testOTP).
		Return(nil).
		Once()

	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(SignalVerifyOTP, VerifyOTPSignal{Code: testOTP})
	}, time.Second)

	env.ExecuteWorkflow(RegistrationWorkflow, RegistrationInput{
		UserID: testUser,
		Email:  testEmail,
	})

	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("expected workflow to complete successfully, got %v", err)
	}
	env.AssertExpectations(t)
}

func TestRegistrationWorkflowReturnsCreateProspectError(t *testing.T) {
	env := newRegistrationTestEnv()
	env.OnSideEffect().Return(testOTP).Once()

	var activities *Activities
	env.OnActivity(activities.CreateProspect, mock.Anything, testUser, testOTP).
		Return(temporal.NewNonRetryableApplicationError("create failed", "CreateFailed", nil)).
		Once()

	env.ExecuteWorkflow(RegistrationWorkflow, RegistrationInput{
		UserID: testUser,
		Email:  testEmail,
	})

	if err := env.GetWorkflowError(); err == nil || !strings.Contains(err.Error(), "create failed") {
		t.Fatalf("expected create error, got %v", err)
	}
	env.AssertExpectations(t)
}

func TestRegistrationWorkflowReturnsEmailError(t *testing.T) {
	env := newRegistrationTestEnv()
	env.OnSideEffect().Return(testOTP).Once()

	var activities *Activities
	env.OnActivity(activities.CreateProspect, mock.Anything, testUser, testOTP).
		Return(nil).
		Once()
	env.OnActivity(activities.SendOTPEmail, mock.Anything, testEmail, testOTP).
		Return(temporal.NewNonRetryableApplicationError("email failed", "EmailFailed", nil)).
		Once()

	env.ExecuteWorkflow(RegistrationWorkflow, RegistrationInput{
		UserID: testUser,
		Email:  testEmail,
	})

	if err := env.GetWorkflowError(); err == nil || !strings.Contains(err.Error(), "email failed") {
		t.Fatalf("expected email error, got %v", err)
	}
	env.AssertExpectations(t)
}

func TestRegistrationWorkflowLocksAfterFiveInvalidOTPs(t *testing.T) {
	env := newRegistrationTestEnv()
	env.OnSideEffect().Return(testOTP).Once()

	var activities *Activities
	env.OnActivity(activities.CreateProspect, mock.Anything, testUser, testOTP).
		Return(nil).
		Once()
	env.OnActivity(activities.SendOTPEmail, mock.Anything, testEmail, testOTP).
		Return(nil).
		Once()

	for attempt := 1; attempt <= 5; attempt++ {
		env.RegisterDelayedCallback(func() {
			env.SignalWorkflow(SignalVerifyOTP, VerifyOTPSignal{Code: "000000"})
		}, time.Duration(attempt)*time.Second)
	}

	env.ExecuteWorkflow(RegistrationWorkflow, RegistrationInput{
		UserID: testUser,
		Email:  testEmail,
	})

	if err := env.GetWorkflowError(); err == nil || !strings.Contains(err.Error(), "account locked due to too many failed attempts") {
		t.Fatalf("expected account lock error, got %v", err)
	}
	env.AssertExpectations(t)
}

func TestRegistrationWorkflowResendsOTPAndCompletes(t *testing.T) {
	env := newRegistrationTestEnv()
	env.OnSideEffect().Return("111111").Once()
	env.OnSideEffect().Return("222222").Once()

	var activities *Activities
	env.OnActivity(activities.CreateProspect, mock.Anything, testUser, "111111").
		Return(nil).
		Once()
	env.OnActivity(activities.SendOTPEmail, mock.Anything, testEmail, "111111").
		Return(nil).
		Once()
	env.OnActivity(activities.UpdateProspect, mock.Anything, testUser, "222222").
		Return(nil).
		Once()
	env.OnActivity(activities.SendOTPEmail, mock.Anything, testEmail, "222222").
		Return(nil).
		Once()

	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(SignalResendOTP, struct{}{})
	}, time.Second)
	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(SignalVerifyOTP, VerifyOTPSignal{Code: "222222"})
	}, 2*time.Second)

	env.ExecuteWorkflow(RegistrationWorkflow, RegistrationInput{
		UserID: testUser,
		Email:  testEmail,
	})

	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("expected workflow to complete after resend, got %v", err)
	}
	env.AssertExpectations(t)
}

func TestRegistrationWorkflowExpiresAfter24Hours(t *testing.T) {
	env := newRegistrationTestEnv()
	env.OnSideEffect().Return(testOTP).Once()

	var activities *Activities
	env.OnActivity(activities.CreateProspect, mock.Anything, testUser, testOTP).
		Return(nil).
		Once()
	env.OnActivity(activities.SendOTPEmail, mock.Anything, testEmail, testOTP).
		Return(nil).
		Once()
	env.OnActivity(activities.DeleteUnverifiedUser, mock.Anything, testUser).
		Return(nil).
		Once()

	env.ExecuteWorkflow(RegistrationWorkflow, RegistrationInput{
		UserID: testUser,
		Email:  testEmail,
	})

	if err := env.GetWorkflowError(); err == nil || !strings.Contains(err.Error(), "Registration expired after 24 hours") {
		t.Fatalf("expected registration expiry error, got %v", err)
	}
	env.AssertExpectations(t)
}
