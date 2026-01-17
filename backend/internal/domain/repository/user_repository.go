package repository

import (
	"context"

	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
)

type UserRepository interface {
	Create(ctx context.Context, params entity.CreateUserParams) (*entity.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	UpdateProfile(ctx context.Context, id uuid.UUID, params entity.UpdateUserProfileParams) (*entity.User, error)
	UpdateLastLogin(ctx context.Context, id uuid.UUID) error
	UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error
	VerifyEmail(ctx context.Context, id uuid.UUID) (*entity.User, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
}

type SessionRepository interface {
	Create(ctx context.Context, session *entity.UserSession) (*entity.UserSession, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (*entity.UserSession, error)
	GetUserSessions(ctx context.Context, userID uuid.UUID) ([]entity.UserSession, error)
	Revoke(ctx context.Context, id uuid.UUID) error
	RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error
	DeleteExpired(ctx context.Context) error
}
