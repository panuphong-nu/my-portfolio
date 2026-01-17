package http

import (
	"github.com/gin-gonic/gin"

	"portfolio-backend/internal/usecase"
)

type AuthHandler struct {
	authUC usecase.AuthUseCase
}

func NewAuthHandler(authUC usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{authUC: authUC}
}

type RegisterRequest struct {
	Email    string  `json:"email" binding:"required,email"`
	Password string  `json:"password" binding:"required,min=8"`
	FullName *string `json:"full_name"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type AuthResponseDTO struct {
	User         UserDTO `json:"user"`
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
	ExpiresAt    string  `json:"expires_at"`
}

type UserDTO struct {
	ID        string  `json:"id"`
	Email     string  `json:"email"`
	FullName  *string `json:"full_name"`
	AvatarURL *string `json:"avatar_url"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondValidationError(c, err.Error())
		return
	}

	result, err := h.authUC.Register(c.Request.Context(), usecase.RegisterRequest{
		Email:    req.Email,
		Password: req.Password,
		FullName: req.FullName,
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondCreated(c, AuthResponseDTO{
		User: UserDTO{
			ID:        result.User.ID.String(),
			Email:     result.User.Email,
			FullName:  result.User.FullName,
			AvatarURL: result.User.AvatarURL,
			Status:    string(result.User.Status),
			CreatedAt: result.User.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresAt:    result.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondValidationError(c, err.Error())
		return
	}

	result, err := h.authUC.Login(c.Request.Context(), usecase.LoginRequest{
		Email:     req.Email,
		Password:  req.Password,
		UserAgent: c.Request.UserAgent(),
		IPAddress: c.ClientIP(),
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, AuthResponseDTO{
		User: UserDTO{
			ID:        result.User.ID.String(),
			Email:     result.User.Email,
			FullName:  result.User.FullName,
			AvatarURL: result.User.AvatarURL,
			Status:    string(result.User.Status),
			CreatedAt: result.User.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresAt:    result.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondValidationError(c, err.Error())
		return
	}

	result, err := h.authUC.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, AuthResponseDTO{
		User: UserDTO{
			ID:        result.User.ID.String(),
			Email:     result.User.Email,
			FullName:  result.User.FullName,
			AvatarURL: result.User.AvatarURL,
			Status:    string(result.User.Status),
			CreatedAt: result.User.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresAt:    result.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		RespondError(c, nil)
		return
	}

	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondValidationError(c, err.Error())
		return
	}

	if err := h.authUC.Logout(c.Request.Context(), userID.(usecase.UserID), req.RefreshToken); err != nil {
		RespondError(c, err)
		return
	}

	RespondNoContent(c)
}

func (h *AuthHandler) LogoutAll(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		RespondError(c, nil)
		return
	}

	if err := h.authUC.LogoutAll(c.Request.Context(), userID.(usecase.UserID)); err != nil {
		RespondError(c, err)
		return
	}

	RespondNoContent(c)
}
