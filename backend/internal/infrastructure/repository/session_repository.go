package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"portfolio-backend/internal/domain/entity"
	apperrors "portfolio-backend/internal/domain/errors"
	"portfolio-backend/internal/domain/repository"
	"portfolio-backend/internal/infrastructure/database/sqlc"
)

type sessionRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewSessionRepository(pool *pgxpool.Pool) repository.SessionRepository {
	return &sessionRepository{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

func (r *sessionRepository) Create(ctx context.Context, session *entity.UserSession) (*entity.UserSession, error) {
	var ipAddr string
	if session.IPAddress != nil {
		ipAddr = *session.IPAddress
	}

	s, err := r.queries.CreateSession(ctx, sqlc.CreateSessionParams{
		UserID:           session.UserID,
		RefreshToken:     session.RefreshToken,
		RefreshTokenHash: session.RefreshTokenHash,
		UserAgent:        session.UserAgent,
		IpAddress:        ipAddr,
		ExpiresAt:        toPgTimestamptz(session.ExpiresAt),
	})
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to create session", 500)
	}

	return mapSessionToDomain(&s), nil
}

func (r *sessionRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*entity.UserSession, error) {
	session, err := r.queries.GetSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("session")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get session", 500)
	}

	return mapSessionToDomain(&session), nil
}

func (r *sessionRepository) GetUserSessions(ctx context.Context, userID uuid.UUID) ([]entity.UserSession, error) {
	sessions, err := r.queries.GetUserSessions(ctx, userID)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get user sessions", 500)
	}

	result := make([]entity.UserSession, len(sessions))
	for i, s := range sessions {
		result[i] = *mapSessionToDomain(&s)
	}

	return result, nil
}

func (r *sessionRepository) Revoke(ctx context.Context, id uuid.UUID) error {
	err := r.queries.RevokeSession(ctx, id)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to revoke session", 500)
	}
	return nil
}

func (r *sessionRepository) RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	err := r.queries.RevokeAllUserSessions(ctx, userID)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to revoke all sessions", 500)
	}
	return nil
}

func (r *sessionRepository) DeleteExpired(ctx context.Context) error {
	err := r.queries.DeleteExpiredSessions(ctx)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to delete expired sessions", 500)
	}
	return nil
}

func mapSessionToDomain(s *sqlc.UserSession) *entity.UserSession {
	var ipAddr *string
	if s.IpAddress != "" {
		ipAddr = &s.IpAddress
	}

	session := &entity.UserSession{
		ID:               s.ID,
		UserID:           s.UserID,
		RefreshToken:     s.RefreshToken,
		RefreshTokenHash: s.RefreshTokenHash,
		UserAgent:        s.UserAgent,
		IPAddress:        ipAddr,
		ExpiresAt:        s.ExpiresAt.Time,
		CreatedAt:        s.CreatedAt.Time,
		UpdatedAt:        s.UpdatedAt.Time,
	}

	if s.RevokedAt.Valid {
		session.RevokedAt = &s.RevokedAt.Time
	}

	return session
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func toPgTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}
