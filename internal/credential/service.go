package credential

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"simple-webser/internal/user"
	credentialv1 "simple-webser/proto/credential/v1"
)

type Service interface {
	SignIn(ctx context.Context, email string, password string) (*credentialv1.SignInResponse, error)
	SignUp(ctx context.Context, email string, password string) (*credentialv1.SignUpResponse, error)
	CreateProspect(ctx context.Context, userID int, otp string) (*credentialv1.CreateProspectResponse, error)
	UpdateProspect(ctx context.Context, userID int, otp string) error
	VerifyProspect(ctx context.Context, userID int, otp string) error
}

type service struct {
	users user.Repository
}

func NewService(users user.Repository) Service {
	return &service{users: users}
}

func (s *service) SignIn(ctx context.Context, email string, password string) (*credentialv1.SignInResponse, error) {
	id, storedHash, err := s.users.FindCredentials(ctx, email)
	if err == sql.ErrNoRows {
		return &credentialv1.SignInResponse{
			IsValid: false,
			Message: "user not found",
		}, nil
	}
	if err != nil {
		return nil, err
	}

	match, err := Verify(password, storedHash)
	if err != nil {
		return nil, err
	}
	if !match {
		return &credentialv1.SignInResponse{
			IsValid: false,
			Message: "Password not match",
		}, nil
	}

	return &credentialv1.SignInResponse{
		IsValid: true,
		UserId:  fmt.Sprint(id),
		Message: "Sucessfully logged in",
	}, nil
}

func (s *service) SignUp(ctx context.Context, email string, password string) (*credentialv1.SignUpResponse, error) {
	if email == "" || password == "" {
		return &credentialv1.SignUpResponse{
			IsValid: false,
			Message: "Email and password cannot be null!",
			UserId:  "",
		}, nil
	}
	if FormatCheck(password) == false {
		return &credentialv1.SignUpResponse{
			IsValid: false,
			Message: "Password is not in correct format!",
			UserId:  "",
		}, nil
	}

	exists, err := s.users.Exists(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to check user: %w", err)
	}
	if exists {
		return &credentialv1.SignUpResponse{
			IsValid: false,
			Message: "User already registered",
			UserId:  "",
		}, nil
	}

	passwordHash, err := Hash(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}
	userId, err := s.users.Create(ctx, email, passwordHash)
	if err != nil {
		return nil, fmt.Errorf("failed to insert user: %w", err)
	}

	return &credentialv1.SignUpResponse{
		IsValid: true,
		Message: "user created sucessfully",
		UserId:  strconv.Itoa(userId),
	}, nil
}

func (s *service) CreateProspect(ctx context.Context, userID int, otp string) (*credentialv1.CreateProspectResponse, error) {
	if userID <= 0 || otp == "" {
		return &credentialv1.CreateProspectResponse{
			IsValid:    false,
			Message:    "User ID and OTP are required",
			ProspectId: "",
		}, nil
	}

	if err := s.users.CreateProspect(ctx, userID, otp); err != nil {
		return nil, fmt.Errorf("failed to create prospect: %w", err)
	}

	return &credentialv1.CreateProspectResponse{
		IsValid:    true,
		Message:    "prospect created successfully",
		ProspectId: strconv.Itoa(userID),
	}, nil
}

func (s *service) UpdateProspect(ctx context.Context, userID int, otp string) error {
	if userID <= 0 || otp == "" {
		return fmt.Errorf("user ID and OTP are required")
	}

	if err := s.users.UpdateProspect(ctx, userID, otp); err != nil {
		return fmt.Errorf("failed to update prospect: %w", err)
	}
	return nil
}

func (s *service) VerifyProspect(ctx context.Context, userID int, otp string) error {
	if userID <= 0 || otp == "" {
		return fmt.Errorf("user ID and OTP are required")
	}

	if err := s.users.VerifyProspect(ctx, userID, otp); err != nil {
		return fmt.Errorf("failed to verify prospect: %w", err)
	}
	return nil
}
