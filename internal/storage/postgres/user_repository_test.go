package postgres

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func newTestUserRepository(t *testing.T) (*UserRepository, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create SQL mock: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	return NewUserRepository(db), mock
}

func expectQuery(mock sqlmock.Sqlmock, query string) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery(regexp.QuoteMeta(query))
}

func expectExec(mock sqlmock.Sqlmock, query string) *sqlmock.ExpectedExec {
	return mock.ExpectExec(regexp.QuoteMeta(query))
}

func TestUserRepositoryFindCredentials(t *testing.T) {
	tests := []struct {
		name         string
		rows         *sqlmock.Rows
		queryErr     error
		expectedID   int
		expectedHash string
		wantErr      error
	}{
		{
			name:         "found",
			rows:         sqlmock.NewRows([]string{"id", "password_hash"}).AddRow(42, "hashed-password"),
			expectedID:   42,
			expectedHash: "hashed-password",
		},
		{
			name:     "not found",
			queryErr: sql.ErrNoRows,
			wantErr:  sql.ErrNoRows,
		},
		{
			name:     "query error",
			queryErr: errors.New("database unavailable"),
			wantErr:  errors.New("database unavailable"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo, mock := newTestUserRepository(t)
			query := expectQuery(mock, "SELECT id, password_hash FROM users WHERE email = $1 AND verified = TRUE AND deleted_at IS NULL").
				WithArgs("user@example.com")
			if test.queryErr != nil {
				query.WillReturnError(test.queryErr)
			} else {
				query.WillReturnRows(test.rows)
			}

			id, hash, err := repo.FindCredentials(context.Background(), "user@example.com")
			if test.wantErr != nil {
				if err == nil || err.Error() != test.wantErr.Error() {
					t.Fatalf("expected error %v, got %v", test.wantErr, err)
				}
			} else if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if id != test.expectedID {
				t.Errorf("expected ID %d, got %d", test.expectedID, id)
			}
			if hash != test.expectedHash {
				t.Errorf("expected password hash %q, got %q", test.expectedHash, hash)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func TestUserRepositoryExists(t *testing.T) {
	tests := []struct {
		name        string
		rows        *sqlmock.Rows
		queryErr    error
		expected    bool
		expectedErr error
	}{
		{
			name:     "exists",
			rows:     sqlmock.NewRows([]string{"id"}).AddRow(42),
			expected: true,
		},
		{
			name:        "does not exist",
			queryErr:    sql.ErrNoRows,
			expected:    false,
			expectedErr: nil,
		},
		{
			name:        "query error",
			queryErr:    errors.New("database unavailable"),
			expectedErr: errors.New("database unavailable"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo, mock := newTestUserRepository(t)
			query := expectQuery(mock, "SELECT id FROM users WHERE email = $1 AND deleted_at IS NULL").
				WithArgs("user@example.com")
			if test.queryErr != nil {
				query.WillReturnError(test.queryErr)
			} else {
				query.WillReturnRows(test.rows)
			}

			exists, err := repo.Exists(context.Background(), "user@example.com")
			if exists != test.expected {
				t.Errorf("expected exists=%v, got %v", test.expected, exists)
			}
			if test.expectedErr == nil {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
			} else if err == nil || err.Error() != test.expectedErr.Error() {
				t.Fatalf("expected error %v, got %v", test.expectedErr, err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func TestUserRepositoryCreate(t *testing.T) {
	tests := []struct {
		name       string
		queryErr   error
		expectedID int
		wantErr    error
	}{
		{name: "success", expectedID: 42},
		{
			name:     "insert error",
			queryErr: errors.New("insert failed"),
			wantErr:  errors.New("insert failed"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo, mock := newTestUserRepository(t)
			query := expectQuery(mock,
				"INSERT INTO users (email, password_hash, created_at) VALUES ($1, $2, NOW()) RETURNING id",
			).WithArgs("user@example.com", "hashed-password")
			if test.queryErr != nil {
				query.WillReturnError(test.queryErr)
			} else {
				query.WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(test.expectedID))
			}

			id, err := repo.Create(context.Background(), "user@example.com", "hashed-password")
			if test.wantErr != nil {
				if err == nil || err.Error() != test.wantErr.Error() {
					t.Fatalf("expected error %v, got %v", test.wantErr, err)
				}
			} else if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if id != test.expectedID {
				t.Errorf("expected ID %d, got %d", test.expectedID, id)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func TestUserRepositoryCreateProspect(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "success"},
		{name: "insert error", err: errors.New("insert failed")},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo, mock := newTestUserRepository(t)
			exec := expectExec(mock,
				"INSERT INTO prospects (user_id, otp, created_at, updated_at) VALUES ($1, $2, NOW(), NOW())",
			).WithArgs(42, "123456")
			if test.err != nil {
				exec.WillReturnError(test.err)
			} else {
				exec.WillReturnResult(sqlmock.NewResult(0, 1))
			}

			err := repo.CreateProspect(context.Background(), 42, "123456")
			if test.err == nil {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
			} else if err == nil || err.Error() != test.err.Error() {
				t.Fatalf("expected error %v, got %v", test.err, err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func TestUserRepositoryUpdateProspect(t *testing.T) {
	tests := []struct {
		name        string
		updatedAt   time.Time
		locked      bool
		selectErr   error
		result      driver.Result
		execErr     error
		expectedErr error
	}{
		{
			name:      "success",
			updatedAt: time.Now().Add(-2 * time.Minute),
			result:    sqlmock.NewResult(0, 1),
		},
		{
			name:        "prospect not found on select",
			selectErr:   sql.ErrNoRows,
			expectedErr: sql.ErrNoRows,
		},
		{
			name:        "account locked",
			updatedAt:   time.Now().Add(-2 * time.Minute),
			locked:      true,
			expectedErr: errors.New("account is locked due to too many failed attempts"),
		},
		{
			name:        "rate limited",
			updatedAt:   time.Now().Add(-10 * time.Second),
			expectedErr: errors.New("please wait before requesting a new OTP"),
		},
		{
			name:        "prospect not found on update",
			updatedAt:   time.Now().Add(-2 * time.Minute),
			result:      sqlmock.NewResult(0, 0),
			expectedErr: sql.ErrNoRows,
		},
		{
			name:        "update error",
			updatedAt:   time.Now().Add(-2 * time.Minute),
			execErr:     errors.New("update failed"),
			expectedErr: errors.New("update failed"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo, mock := newTestUserRepository(t)
			selectQuery := expectQuery(mock, "SELECT updated_at, locked FROM prospects WHERE user_id = $1").WithArgs(42)
			if test.selectErr != nil {
				selectQuery.WillReturnError(test.selectErr)
			} else {
				selectQuery.WillReturnRows(sqlmock.NewRows([]string{"updated_at", "locked"}).AddRow(test.updatedAt, test.locked))
				if !test.locked && time.Since(test.updatedAt) >= resendCooldown {
					exec := expectExec(mock,
						"UPDATE prospects SET otp = $2, attempts = 0, updated_at = NOW() WHERE user_id = $1 AND locked = FALSE",
					).WithArgs(42, "654321")
					if test.execErr != nil {
						exec.WillReturnError(test.execErr)
					} else {
						exec.WillReturnResult(test.result)
					}
				}
			}

			err := repo.UpdateProspect(context.Background(), 42, "654321")
			if test.expectedErr == nil {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
			} else if err == nil || err.Error() != test.expectedErr.Error() {
				t.Fatalf("expected error %v, got %v", test.expectedErr, err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func TestUserRepositoryVerifyProspect(t *testing.T) {
	freshUpdatedAt := time.Now().Add(-1 * time.Minute)
	expiredUpdatedAt := time.Now().Add(-20 * time.Minute)

	tests := []struct {
		name           string
		storedOTP      string
		updatedAt      time.Time
		attempts       int
		locked         bool
		beginErr       error
		queryErr       error
		attemptExecErr error
		updateErr      error
		updateRows     int64
		deleteErr      error
		commitErr      error
		expectedErr    error
	}{
		{
			name:       "success",
			storedOTP:  "123456",
			updatedAt:  freshUpdatedAt,
			updateRows: 1,
		},
		{
			name:        "begin error",
			beginErr:    errors.New("begin failed"),
			expectedErr: errors.New("begin failed"),
		},
		{
			name:        "prospect not found",
			queryErr:    sql.ErrNoRows,
			expectedErr: sql.ErrNoRows,
		},
		{
			name:        "already locked",
			storedOTP:   "123456",
			updatedAt:   freshUpdatedAt,
			attempts:    5,
			locked:      true,
			expectedErr: errors.New("account is locked due to too many failed attempts"),
		},
		{
			name:        "expired OTP",
			storedOTP:   "123456",
			updatedAt:   expiredUpdatedAt,
			expectedErr: errors.New("OTP has expired, please request a new one"),
		},
		{
			name:        "invalid OTP increments attempts",
			storedOTP:   "000000",
			updatedAt:   freshUpdatedAt,
			attempts:    1,
			expectedErr: errors.New("invalid OTP, 3 attempts remaining"),
		},
		{
			name:        "fifth invalid OTP locks account",
			storedOTP:   "000000",
			updatedAt:   freshUpdatedAt,
			attempts:    4,
			expectedErr: errors.New("account is locked due to too many failed attempts"),
		},
		{
			name:           "invalid OTP update attempts error",
			storedOTP:      "000000",
			updatedAt:      freshUpdatedAt,
			attempts:       0,
			attemptExecErr: errors.New("attempts update failed"),
			expectedErr:    errors.New("attempts update failed"),
		},
		{
			name:        "user update error",
			storedOTP:   "123456",
			updatedAt:   freshUpdatedAt,
			updateErr:   errors.New("user update failed"),
			expectedErr: errors.New("user update failed"),
		},
		{
			name:        "user not found during update",
			storedOTP:   "123456",
			updatedAt:   freshUpdatedAt,
			updateRows:  0,
			expectedErr: sql.ErrNoRows,
		},
		{
			name:        "delete error",
			storedOTP:   "123456",
			updatedAt:   freshUpdatedAt,
			updateRows:  1,
			deleteErr:   errors.New("delete failed"),
			expectedErr: errors.New("delete failed"),
		},
		{
			name:        "commit error",
			storedOTP:   "123456",
			updatedAt:   freshUpdatedAt,
			updateRows:  1,
			commitErr:   errors.New("commit failed"),
			expectedErr: errors.New("commit failed"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo, mock := newTestUserRepository(t)
			if test.beginErr != nil {
				mock.ExpectBegin().WillReturnError(test.beginErr)
			} else {
				mock.ExpectBegin()
				if test.queryErr != nil {
					expectQuery(mock, "SELECT otp, updated_at, attempts, locked FROM prospects WHERE user_id = $1 FOR UPDATE").
						WithArgs(42).
						WillReturnError(test.queryErr)
					mock.ExpectRollback()
				} else {
					expectQuery(mock, "SELECT otp, updated_at, attempts, locked FROM prospects WHERE user_id = $1 FOR UPDATE").
						WithArgs(42).
						WillReturnRows(sqlmock.NewRows([]string{"otp", "updated_at", "attempts", "locked"}).
							AddRow(test.storedOTP, test.updatedAt, test.attempts, test.locked))

					if test.locked || test.attempts >= maxOTPAttempts || time.Since(test.updatedAt) > otpTTL {
						mock.ExpectRollback()
					} else if test.storedOTP != "123456" {
						nextAttempts := test.attempts + 1
						isLocked := nextAttempts >= maxOTPAttempts
						exec := expectExec(mock, "UPDATE prospects SET attempts = $2, locked = $3 WHERE user_id = $1").
							WithArgs(42, nextAttempts, isLocked)
						if test.attemptExecErr != nil {
							exec.WillReturnError(test.attemptExecErr)
							mock.ExpectRollback()
						} else {
							exec.WillReturnResult(sqlmock.NewResult(0, 1))
							mock.ExpectCommit()
						}
					} else if test.updateErr != nil {
						expectExec(mock, "UPDATE users SET verified = TRUE, updated_at = NOW() WHERE id = $1").
							WithArgs(42).
							WillReturnError(test.updateErr)
						mock.ExpectRollback()
					} else {
						expectExec(mock, "UPDATE users SET verified = TRUE, updated_at = NOW() WHERE id = $1").
							WithArgs(42).
							WillReturnResult(sqlmock.NewResult(0, test.updateRows))

						if test.updateRows == 0 {
							mock.ExpectRollback()
						} else if test.deleteErr != nil {
							expectExec(mock, "DELETE FROM prospects WHERE user_id = $1").
								WithArgs(42).
								WillReturnError(test.deleteErr)
							mock.ExpectRollback()
						} else if test.commitErr != nil {
							expectExec(mock, "DELETE FROM prospects WHERE user_id = $1").
								WithArgs(42).
								WillReturnResult(sqlmock.NewResult(0, 1))
							mock.ExpectCommit().WillReturnError(test.commitErr)
						} else {
							expectExec(mock, "DELETE FROM prospects WHERE user_id = $1").
								WithArgs(42).
								WillReturnResult(sqlmock.NewResult(0, 1))
							mock.ExpectCommit()
						}
					}
				}
			}

			err := repo.VerifyProspect(context.Background(), 42, "123456")
			if test.expectedErr == nil {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
			} else if err == nil || err.Error() != test.expectedErr.Error() {
				t.Fatalf("expected error %v, got %v", test.expectedErr, err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func TestUserRepositoryDeleteUnverifiedUser(t *testing.T) {
	repo, mock := newTestUserRepository(t)
	expectExec(mock, "DELETE FROM users WHERE id = $1 AND verified = FALSE").
		WithArgs(42).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.DeleteUnverifiedUser(context.Background(), 42); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet SQL expectations: %v", err)
	}
}

func TestUserRepositoryFindProfile(t *testing.T) {
	createdAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	repo, mock := newTestUserRepository(t)
	expectQuery(mock, "SELECT id, email, created_at FROM users WHERE id = $1 AND verified = TRUE AND deleted_at IS NULL").
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "created_at"}).AddRow(42, "user@example.com", createdAt))

	profile, err := repo.FindProfile(context.Background(), 42)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if profile.ID != 42 || profile.Email != "user@example.com" || !profile.Verified || !profile.CreatedAt.Equal(createdAt) {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet SQL expectations: %v", err)
	}
}
