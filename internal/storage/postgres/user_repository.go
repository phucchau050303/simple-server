package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"simple-webser/internal/user"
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
		"SELECT id, password_hash FROM users WHERE email = $1",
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
		"SELECT id FROM users WHERE email = $1",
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
	result, err := r.db.ExecContext(
		ctx,
		"UPDATE prospects SET otp = $2, updated_at = NOW() WHERE user_id = $1",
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

	var storedOTP string
	err = tx.QueryRowContext(
		ctx,
		"SELECT otp FROM prospects WHERE user_id = $1 FOR UPDATE",
		userID,
	).Scan(&storedOTP)
	if err != nil {
		return err
	}
	if storedOTP != otp {
		return fmt.Errorf("invalid OTP")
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
