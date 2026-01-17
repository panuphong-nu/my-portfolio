package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"portfolio-backend/internal/domain/entity"
	apperrors "portfolio-backend/internal/domain/errors"
	"portfolio-backend/internal/domain/repository"
	"portfolio-backend/internal/infrastructure/database/sqlc"
)

type userRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewUserRepository(pool *pgxpool.Pool) repository.UserRepository {
	return &userRepository{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

func (r *userRepository) Create(ctx context.Context, params entity.CreateUserParams) (*entity.User, error) {
	var fullName *string
	if params.FullName != nil {
		fullName = params.FullName
	}

	user, err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Email:        params.Email,
		PasswordHash: params.PasswordHash,
		FullName:     fullName,
		Status:       sqlc.AccountStatusPendingVerification,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, apperrors.ErrEmailAlreadyExists
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to create user", 500)
	}

	return mapUserToDomain(&user), nil
}

func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	user, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("user")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get user", 500)
	}

	return mapUserToDomain(&user), nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	user, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("user")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get user by email", 500)
	}

	return mapUserToDomain(&user), nil
}

func (r *userRepository) UpdateProfile(ctx context.Context, id uuid.UUID, params entity.UpdateUserProfileParams) (*entity.User, error) {
	user, err := r.queries.UpdateUserProfile(ctx, sqlc.UpdateUserProfileParams{
		ID:        id,
		FullName:  params.FullName,
		AvatarUrl: params.AvatarURL,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("user")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to update user profile", 500)
	}

	return mapUserToDomain(&user), nil
}

func (r *userRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	err := r.queries.UpdateUserLastLogin(ctx, id)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to update last login", 500)
	}
	return nil
}

func (r *userRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	err := r.queries.UpdateUserPassword(ctx, sqlc.UpdateUserPasswordParams{
		ID:           id,
		PasswordHash: passwordHash,
	})
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to update password", 500)
	}
	return nil
}

func (r *userRepository) VerifyEmail(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	user, err := r.queries.VerifyUserEmail(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("user")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to verify email", 500)
	}

	return mapUserToDomain(&user), nil
}

func (r *userRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	err := r.queries.SoftDeleteUser(ctx, id)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to delete user", 500)
	}
	return nil
}

func mapUserToDomain(u *sqlc.User) *entity.User {
	user := &entity.User{
		ID:           u.ID,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		FullName:     u.FullName,
		AvatarURL:    u.AvatarUrl,
		Status:       entity.AccountStatus(u.Status),
		CreatedAt:    u.CreatedAt.Time,
		UpdatedAt:    u.UpdatedAt.Time,
	}

	if u.EmailVerifiedAt.Valid {
		user.EmailVerifiedAt = &u.EmailVerifiedAt.Time
	}
	if u.LastLoginAt.Valid {
		user.LastLoginAt = &u.LastLoginAt.Time
	}
	if u.DeletedAt.Valid {
		user.DeletedAt = &u.DeletedAt.Time
	}

	return user
}
