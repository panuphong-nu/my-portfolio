package entity

import (
	"time"

	"github.com/google/uuid"
)

type AccountStatus string

const (
	AccountStatusActive              AccountStatus = "active"
	AccountStatusInactive            AccountStatus = "inactive"
	AccountStatusSuspended           AccountStatus = "suspended"
	AccountStatusPendingVerification AccountStatus = "pending_verification"
)

type User struct {
	ID              uuid.UUID
	Email           string
	PasswordHash    string
	FullName        *string
	AvatarURL       *string
	Status          AccountStatus
	EmailVerifiedAt *time.Time
	LastLoginAt     *time.Time
	DeletedAt       *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type UserSession struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	RefreshToken     string
	RefreshTokenHash string
	UserAgent        *string
	IPAddress        *string
	ExpiresAt        time.Time
	RevokedAt        *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type CreateUserParams struct {
	Email        string
	PasswordHash string
	FullName     *string
}

type UpdateUserProfileParams struct {
	FullName  *string
	AvatarURL *string
}
