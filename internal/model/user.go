package model

import (
	"database/sql"
	"time"
)

type User struct {
	ID                string         `json:"id"` // UUID
	Name              string         `json:"name"`
	Email             string         `json:"email"`
	PasswordHash      string         `json:"-"`
	Role              string         `json:"role"`
	IsVerified        bool           `json:"is_verified"`
	VerificationToken sql.NullString `json:"-"`
	CreatedAt         time.Time      `json:"created_at"`
	DeletedAt         sql.NullTime   `json:"deleted_at"`
	LastLoginAt       sql.NullTime   `json:"last_login_at"`
	PasswordChangedAt sql.NullTime   `json:"password_changed_at"`
	LoginAttempts     int            `json:"login_attempts"`
	LockedUntil       sql.NullTime   `json:"locked_until"`
}
