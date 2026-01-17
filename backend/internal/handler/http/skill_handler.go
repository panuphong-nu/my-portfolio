package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
	"portfolio-backend/internal/usecase"
)

type SkillHandler struct {
	skillUC usecase.SkillUseCase
}

func NewSkillHandler(skillUC usecase.SkillUseCase) *SkillHandler {
	return &SkillHandler{skillUC: skillUC}
}

type CreateSkillRequest struct {
	Name        string  `json:"name" binding:"required"`
	Category    string  `json:"category" binding:"required"`
	IconURL     *string `json:"icon_url"`
	Description *string `json:"description"`
}

type SkillDTO struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	IconURL     *string `json:"icon_url"`
	Description *string `json:"description"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

func (h *SkillHandler) Create(c *gin.Context) {
	var req CreateSkillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondValidationError(c, err.Error())
		return
	}

	skill, err := h.skillUC.Create(c.Request.Context(), entity.CreateSkillParams{
		Name:        req.Name,
		Category:    entity.SkillCategory(req.Category),
		IconURL:     req.IconURL,
		Description: req.Description,
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondCreated(c, mapSkillToDTO(skill))
}

func (h *SkillHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid skill id")
		return
	}

	skill, err := h.skillUC.GetByID(c.Request.Context(), id)
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, mapSkillToDTO(skill))
}

func (h *SkillHandler) List(c *gin.Context) {
	category := c.Query("category")

	var skills []entity.Skill
	var err error

	if category != "" {
		skills, err = h.skillUC.ListByCategory(c.Request.Context(), entity.SkillCategory(category))
	} else {
		skills, err = h.skillUC.List(c.Request.Context())
	}

	if err != nil {
		RespondError(c, err)
		return
	}

	dtos := make([]SkillDTO, len(skills))
	for i, s := range skills {
		dtos[i] = mapSkillToDTO(&s)
	}

	RespondOK(c, dtos)
}

func (h *SkillHandler) Search(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		RespondBadRequest(c, "query parameter 'q' is required")
		return
	}

	skills, err := h.skillUC.Search(c.Request.Context(), query, 20)
	if err != nil {
		RespondError(c, err)
		return
	}

	dtos := make([]SkillDTO, len(skills))
	for i, s := range skills {
		dtos[i] = mapSkillToDTO(&s)
	}

	RespondOK(c, dtos)
}

func (h *SkillHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid skill id")
		return
	}

	var req CreateSkillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondValidationError(c, err.Error())
		return
	}

	skill, err := h.skillUC.Update(c.Request.Context(), id, entity.UpdateSkillParams{
		Name:        req.Name,
		Category:    entity.SkillCategory(req.Category),
		IconURL:     req.IconURL,
		Description: req.Description,
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, mapSkillToDTO(skill))
}

func (h *SkillHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid skill id")
		return
	}

	if err := h.skillUC.Delete(c.Request.Context(), id); err != nil {
		RespondError(c, err)
		return
	}

	RespondNoContent(c)
}

func mapSkillToDTO(s *entity.Skill) SkillDTO {
	return SkillDTO{
		ID:          s.ID.String(),
		Name:        s.Name,
		Category:    string(s.Category),
		IconURL:     s.IconURL,
		Description: s.Description,
		CreatedAt:   s.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   s.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
