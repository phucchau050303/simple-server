package user

import "context"

type Repository interface {
	FindCredentials(ctx context.Context, email string) (int, string, error)
	Exists(ctx context.Context, email string) (bool, error)
	Create(ctx context.Context, email string, passwordHash string) (int, error)
	CreateProspect(ctx context.Context, userID int, otp string) error
	UpdateProspect(ctx context.Context, userID int, otp string) error
	VerifyProspect(ctx context.Context, userID int, otp string) error
	DeleteUnverifiedUser(ctx context.Context, userID int) error
	FindProfile(ctx context.Context, userID int) (User, error)
}
