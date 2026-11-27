package workflow

const RegistrationTaskQueue = "REGISTRATION_TASK_QUEUE"

const SignalVerifyOTP = "verify-otp"
const SignalResendOTP = "resend-otp"

type RegistrationInput struct {
	Email    string
	Password string
}

type VerifyOTPSignal struct {
	Code string
}
