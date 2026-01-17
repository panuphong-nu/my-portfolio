package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"portfolio-backend/internal/config"
	"portfolio-backend/internal/domain/entity"
	apperrors "portfolio-backend/internal/domain/errors"
	"portfolio-backend/internal/domain/repository"
	"portfolio-backend/internal/infrastructure/auth"
)

type AuthUseCase interface {
	Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error)
	Login(ctx context.Context, req LoginRequest) (*AuthResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error)
	Logout(ctx context.Context, userID uuid.UUID, refreshToken string) error
	LogoutAll(ctx context.Context, userID uuid.UUID) error
}

type authUseCase struct {
	userRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
	jwtManager  *auth.JWTManager
	cfg         *config.JWTConfig
}

func NewAuthUseCase(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	jwtManager *auth.JWTManager,
	cfg *config.JWTConfig,
) AuthUseCase {
	return &authUseCase{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		jwtManager:  jwtManager,
		cfg:         cfg,
	}
}

type RegisterRequest struct {
	Email    string
	Password string
	FullName *string
}

type LoginRequest struct {
	Email     string
	Password  string
	UserAgent string
	IPAddress string
}

type AuthResponse struct {
	User         *entity.User
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}

func (uc *authUseCase) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperrors.Wrap(err, "HASH_ERROR", "failed to hash password", 500)
	}

	user, err := uc.userRepo.Create(ctx, entity.CreateUserParams{
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		FullName:     req.FullName,
	})
	if err != nil {
		return nil, err
	}

	accessToken, err := uc.jwtManager.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return nil, apperrors.Wrap(err, "TOKEN_ERROR", "failed to generate access token", 500)
	}

	refreshToken, err := uc.jwtManager.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, apperrors.Wrap(err, "TOKEN_ERROR", "failed to generate refresh token", 500)
	}

	_, err = uc.sessionRepo.Create(ctx, &entity.UserSession{
		UserID:           user.ID,
		RefreshToken:     refreshToken,
		RefreshTokenHash: hashToken(refreshToken),
		ExpiresAt:        time.Now().Add(uc.cfg.RefreshExpiration),
	})
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(uc.cfg.AccessExpiration),
	}, nil
}

func (uc *authUseCase) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	user, err := uc.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if apperrors.IsAppError(err) {
			return nil, apperrors.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, apperrors.ErrInvalidCredentials
	}

	if user.Status != entity.AccountStatusActive {
		return nil, apperrors.New("ACCOUNT_INACTIVE", "Account is not active", 403)
	}

	if err := uc.userRepo.UpdateLastLogin(ctx, user.ID); err != nil {
		return nil, err
	}

	accessToken, err := uc.jwtManager.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return nil, apperrors.Wrap(err, "TOKEN_ERROR", "failed to generate access token", 500)
	}

	refreshToken, err := uc.jwtManager.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, apperrors.Wrap(err, "TOKEN_ERROR", "failed to generate refresh token", 500)
	}

	userAgent := &req.UserAgent
	ipAddress := &req.IPAddress

	_, err = uc.sessionRepo.Create(ctx, &entity.UserSession{
		UserID:           user.ID,
		RefreshToken:     refreshToken,
		RefreshTokenHash: hashToken(refreshToken),
		UserAgent:        userAgent,
		IPAddress:        ipAddress,
		ExpiresAt:        time.Now().Add(uc.cfg.RefreshExpiration),
	})
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(uc.cfg.AccessExpiration),
	}, nil
}

func (uc *authUseCase) RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	claims, err := uc.jwtManager.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, apperrors.ErrTokenInvalid
	}

	session, err := uc.sessionRepo.GetByTokenHash(ctx, hashToken(refreshToken))
	if err != nil {
		return nil, apperrors.ErrTokenInvalid
	}

	if session.ExpiresAt.Before(time.Now()) {
		return nil, apperrors.ErrTokenExpired
	}

	user, err := uc.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	if err := uc.sessionRepo.Revoke(ctx, session.ID); err != nil {
		return nil, err
	}

	newAccessToken, err := uc.jwtManager.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return nil, apperrors.Wrap(err, "TOKEN_ERROR", "failed to generate access token", 500)
	}

	newRefreshToken, err := uc.jwtManager.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, apperrors.Wrap(err, "TOKEN_ERROR", "failed to generate refresh token", 500)
	}

	_, err = uc.sessionRepo.Create(ctx, &entity.UserSession{
		UserID:           user.ID,
		RefreshToken:     newRefreshToken,
		RefreshTokenHash: hashToken(newRefreshToken),
		UserAgent:        session.UserAgent,
		IPAddress:        session.IPAddress,
		ExpiresAt:        time.Now().Add(uc.cfg.RefreshExpiration),
	})
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:         user,
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		ExpiresAt:    time.Now().Add(uc.cfg.AccessExpiration),
	}, nil
}

func (uc *authUseCase) Logout(ctx context.Context, userID uuid.UUID, refreshToken string) error {
	session, err := uc.sessionRepo.GetByTokenHash(ctx, hashToken(refreshToken))
	if err != nil {
		return nil
	}

	if session.UserID != userID {
		return apperrors.ErrForbidden
	}

	return uc.sessionRepo.Revoke(ctx, session.ID)
}

func (uc *authUseCase) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	return uc.sessionRepo.RevokeAllUserSessions(ctx, userID)
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
