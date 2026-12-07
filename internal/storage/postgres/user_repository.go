package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"simple-webser/internal/user"
	"time"
)

const (
	maxOTPAttempts      = 5
	otpTTL              = 15 * time.Minute
	resendCooldown      = 60 * time.Second
)

var _ user.Repository = (*UserRepository)(nil)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindCredentials(ctx context.Context, email string) (int, string, error) {
	var (
		id           int
		passwordHash string
	)

	err := r.db.QueryRowContext(
		ctx,
		"SELECT id, password_hash FROM users WHERE email = $1 AND verified = TRUE AND deleted_at IS NULL",
		email,
	).Scan(&id, &passwordHash)
	if err != nil {
		return 0, "", err
	}

	return id, passwordHash, nil
}

func (r *UserRepository) Exists(ctx context.Context, email string) (bool, error) {
	var id int

	err := r.db.QueryRowContext(
		ctx,
		"SELECT id FROM users WHERE email = $1 AND deleted_at IS NULL",
		email,
	).Scan(&id)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}

func (r *UserRepository) Create(ctx context.Context, email string, passwordHash string) (int, error) {
	var id int

	err := r.db.QueryRowContext(
		ctx,
		"INSERT INTO users (email, password_hash, created_at) VALUES ($1, $2, NOW()) RETURNING id",
		email,
		passwordHash,
	).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *UserRepository) CreateProspect(ctx context.Context, userID int, otp string) error {
	_, err := r.db.ExecContext(
		ctx,
		"INSERT INTO prospects (user_id, otp, created_at, updated_at) VALUES ($1, $2, NOW(), NOW())",
		userID,
		otp,
	)
	return err
}

func (r *UserRepository) UpdateProspect(ctx context.Context, userID int, otp string) error {
	var (
		updatedAt time.Time
		locked    bool
	)
	err := r.db.QueryRowContext(
		ctx,
		"SELECT updated_at, locked FROM prospects WHERE user_id = $1",
		userID,
	).Scan(&updatedAt, &locked)
	if err != nil {
		return err
	}
	if locked {
		return fmt.Errorf("account is locked due to too many failed attempts")
	}
	if time.Since(updatedAt) < resendCooldown {
		return fmt.Errorf("please wait before requesting a new OTP")
	}

	result, err := r.db.ExecContext(
		ctx,
		"UPDATE prospects SET otp = $2, attempts = 0, updated_at = NOW() WHERE user_id = $1 AND locked = FALSE",
		userID,
		otp,
	)
	if err != nil {
		return err
	}

	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *UserRepository) VerifyProspect(ctx context.Context, userID int, otp string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var (
		storedOTP string
		updatedAt time.Time
		attempts  int
		locked    bool
	)
	err = tx.QueryRowContext(
		ctx,
		"SELECT otp, updated_at, attempts, locked FROM prospects WHERE user_id = $1 FOR UPDATE",
		userID,
	).Scan(&storedOTP, &updatedAt, &attempts, &locked)
	if err != nil {
		return err
	}
	if locked || attempts >= maxOTPAttempts {
		return fmt.Errorf("account is locked due to too many failed attempts")
	}
	if time.Since(updatedAt) > otpTTL {
		return fmt.Errorf("OTP has expired, please request a new one")
	}
	if storedOTP != otp {
		nextAttempts := attempts + 1
		isLocked := nextAttempts >= maxOTPAttempts
		if _, err := tx.ExecContext(
			ctx,
			"UPDATE prospects SET attempts = $2, locked = $3 WHERE user_id = $1",
			userID,
			nextAttempts,
			isLocked,
		); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		if isLocked {
			return fmt.Errorf("account is locked due to too many failed attempts")
		}
		return fmt.Errorf("invalid OTP, %d attempts remaining", maxOTPAttempts-nextAttempts)
	}

	result, err := tx.ExecContext(
		ctx,
		"UPDATE users SET verified = TRUE, updated_at = NOW() WHERE id = $1",
		userID,
	)
	if err != nil {
		return err
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		if err != nil {
			return err
		}
		return sql.ErrNoRows
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM prospects WHERE user_id = $1", userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *UserRepository) DeleteUnverifiedUser(ctx context.Context, userID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM users WHERE id = $1 AND verified = FALSE", userID)
	return err
}

func (r *UserRepository) FindProfile(ctx context.Context, userID int) (user.User, error) {
	var u user.User
	err := r.db.QueryRowContext(
		ctx,
		"SELECT id, email, created_at FROM users WHERE id = $1 AND verified = TRUE AND deleted_at IS NULL",
		userID,
	).Scan(&u.ID, &u.Email, &u.CreatedAt)
	if err != nil {
		return user.User{}, err
	}
	u.Verified = true
	return u, nil
}
