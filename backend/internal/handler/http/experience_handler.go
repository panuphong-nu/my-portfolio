package http

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
	"portfolio-backend/internal/usecase"
)

type ExperienceHandler struct {
	experienceUC usecase.ExperienceUseCase
}

func NewExperienceHandler(experienceUC usecase.ExperienceUseCase) *ExperienceHandler {
	return &ExperienceHandler{experienceUC: experienceUC}
}

type CreateExperienceRequest struct {
	CompanyName    string   `json:"company_name" binding:"required"`
	Position       string   `json:"position" binding:"required"`
	Location       *string  `json:"location"`
	EmploymentType *string  `json:"employment_type"`
	StartDate      string   `json:"start_date" binding:"required"`
	EndDate        *string  `json:"end_date"`
	IsCurrent      bool     `json:"is_current"`
	Description    *string  `json:"description"`
	DisplayOrder   int32    `json:"display_order"`
	SkillIDs       []string `json:"skill_ids"`
}

type ExperienceDTO struct {
	ID             string     `json:"id"`
	CompanyName    string     `json:"company_name"`
	Position       string     `json:"position"`
	Location       *string    `json:"location"`
	EmploymentType *string    `json:"employment_type"`
	StartDate      string     `json:"start_date"`
	EndDate        *string    `json:"end_date"`
	IsCurrent      bool       `json:"is_current"`
	Description    *string    `json:"description"`
	DisplayOrder   int32      `json:"display_order"`
	Skills         []SkillDTO `json:"skills"`
	CreatedAt      string     `json:"created_at"`
	UpdatedAt      string     `json:"updated_at"`
}

func (h *ExperienceHandler) Create(c *gin.Context) {
	var req CreateExperienceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondValidationError(c, err.Error())
		return
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		RespondBadRequest(c, "invalid start_date format, use YYYY-MM-DD")
		return
	}

	var endDate *time.Time
	if req.EndDate != nil {
		t, err := time.Parse("2006-01-02", *req.EndDate)
		if err != nil {
			RespondBadRequest(c, "invalid end_date format, use YYYY-MM-DD")
			return
		}
		endDate = &t
	}

	skillIDs := make([]uuid.UUID, len(req.SkillIDs))
	for i, id := range req.SkillIDs {
		uid, err := uuid.Parse(id)
		if err != nil {
			RespondBadRequest(c, "invalid skill_id: "+id)
			return
		}
		skillIDs[i] = uid
	}

	experience, err := h.experienceUC.Create(c.Request.Context(), entity.CreateExperienceParams{
		CompanyName:    req.CompanyName,
		Position:       req.Position,
		Location:       req.Location,
		EmploymentType: req.EmploymentType,
		StartDate:      startDate,
		EndDate:        endDate,
		IsCurrent:      req.IsCurrent,
		Description:    req.Description,
		DisplayOrder:   req.DisplayOrder,
		SkillIDs:       skillIDs,
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondCreated(c, mapExperienceToDTO(experience))
}

func (h *ExperienceHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid experience id")
		return
	}

	experience, err := h.experienceUC.GetByID(c.Request.Context(), id)
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, mapExperienceToDTO(experience))
}

func (h *ExperienceHandler) List(c *gin.Context) {
	experiences, err := h.experienceUC.List(c.Request.Context())
	if err != nil {
		RespondError(c, err)
		return
	}

	dtos := make([]ExperienceDTO, len(experiences))
	for i, e := range experiences {
		dtos[i] = mapExperienceToDTO(&e)
	}

	RespondOK(c, dtos)
}

func (h *ExperienceHandler) GetCurrent(c *gin.Context) {
	experience, err := h.experienceUC.GetCurrent(c.Request.Context())
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, mapExperienceToDTO(experience))
}

func (h *ExperienceHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid experience id")
		return
	}

	var req CreateExperienceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondValidationError(c, err.Error())
		return
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		RespondBadRequest(c, "invalid start_date format, use YYYY-MM-DD")
		return
	}

	var endDate *time.Time
	if req.EndDate != nil {
		t, err := time.Parse("2006-01-02", *req.EndDate)
		if err != nil {
			RespondBadRequest(c, "invalid end_date format, use YYYY-MM-DD")
			return
		}
		endDate = &t
	}

	skillIDs := make([]uuid.UUID, len(req.SkillIDs))
	for i, sid := range req.SkillIDs {
		uid, err := uuid.Parse(sid)
		if err != nil {
			RespondBadRequest(c, "invalid skill_id: "+sid)
			return
		}
		skillIDs[i] = uid
	}

	experience, err := h.experienceUC.Update(c.Request.Context(), id, entity.UpdateExperienceParams{
		CompanyName:    req.CompanyName,
		Position:       req.Position,
		Location:       req.Location,
		EmploymentType: req.EmploymentType,
		StartDate:      startDate,
		EndDate:        endDate,
		IsCurrent:      req.IsCurrent,
		Description:    req.Description,
		DisplayOrder:   req.DisplayOrder,
		SkillIDs:       skillIDs,
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, mapExperienceToDTO(experience))
}

func (h *ExperienceHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid experience id")
		return
	}

	if err := h.experienceUC.Delete(c.Request.Context(), id); err != nil {
		RespondError(c, err)
		return
	}

	RespondNoContent(c)
}

func mapExperienceToDTO(e *entity.Experience) ExperienceDTO {
	dto := ExperienceDTO{
		ID:             e.ID.String(),
		CompanyName:    e.CompanyName,
		Position:       e.Position,
		Location:       e.Location,
		EmploymentType: e.EmploymentType,
		StartDate:      e.StartDate.Format("2006-01-02"),
		IsCurrent:      e.IsCurrent,
		Description:    e.Description,
		DisplayOrder:   e.DisplayOrder,
		CreatedAt:      e.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:      e.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if e.EndDate != nil {
		s := e.EndDate.Format("2006-01-02")
		dto.EndDate = &s
	}

	dto.Skills = make([]SkillDTO, len(e.Skills))
	for i, s := range e.Skills {
		dto.Skills[i] = mapSkillToDTO(&s)
	}

	return dto
}
