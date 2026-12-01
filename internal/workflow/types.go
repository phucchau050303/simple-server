package workflow

const RegistrationTaskQueue = "REGISTRATION_TASK_QUEUE"

const SignalVerifyOTP = "verify-otp"
const SignalResendOTP = "resend-otp"

type RegistrationInput struct {
	UserID int32
	Email  string
}

type VerifyOTPSignal struct {
	Code string
}
