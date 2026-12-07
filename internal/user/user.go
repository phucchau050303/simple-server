package user

import "time"

type User struct {
	ID           int
	Email        string
	PasswordHash string
	Verified     bool
	CreatedAt    time.Time
	DeletedAt    time.Time
}
