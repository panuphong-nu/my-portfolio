package http

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
	"portfolio-backend/internal/usecase"
)

type EducationHandler struct {
	educationUC usecase.EducationUseCase
}

func NewEducationHandler(educationUC usecase.EducationUseCase) *EducationHandler {
	return &EducationHandler{educationUC: educationUC}
}

type CreateEducationRequest struct {
	Institution  string  `json:"institution" binding:"required"`
	Degree       string  `json:"degree" binding:"required"`
	FieldOfStudy string  `json:"field_of_study" binding:"required"`
	Location     *string `json:"location"`
	StartDate    string  `json:"start_date" binding:"required"`
	EndDate      *string `json:"end_date"`
	IsCurrent    bool    `json:"is_current"`
	Grade        *string `json:"grade"`
	Description  *string `json:"description"`
	DisplayOrder int32   `json:"display_order"`
}

type EducationDTO struct {
	ID           string  `json:"id"`
	Institution  string  `json:"institution"`
	Degree       string  `json:"degree"`
	FieldOfStudy string  `json:"field_of_study"`
	Location     *string `json:"location"`
	StartDate    string  `json:"start_date"`
	EndDate      *string `json:"end_date"`
	IsCurrent    bool    `json:"is_current"`
	Grade        *string `json:"grade"`
	Description  *string `json:"description"`
	DisplayOrder int32   `json:"display_order"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
}

func (h *EducationHandler) Create(c *gin.Context) {
	var req CreateEducationRequest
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

	education, err := h.educationUC.Create(c.Request.Context(), entity.CreateEducationParams{
		Institution:  req.Institution,
		Degree:       req.Degree,
		FieldOfStudy: req.FieldOfStudy,
		Location:     req.Location,
		StartDate:    startDate,
		EndDate:      endDate,
		IsCurrent:    req.IsCurrent,
		Grade:        req.Grade,
		Description:  req.Description,
		DisplayOrder: req.DisplayOrder,
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondCreated(c, mapEducationToDTO(education))
}

func (h *EducationHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid education id")
		return
	}

	education, err := h.educationUC.GetByID(c.Request.Context(), id)
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, mapEducationToDTO(education))
}

func (h *EducationHandler) List(c *gin.Context) {
	educations, err := h.educationUC.List(c.Request.Context())
	if err != nil {
		RespondError(c, err)
		return
	}

	dtos := make([]EducationDTO, len(educations))
	for i, e := range educations {
		dtos[i] = mapEducationToDTO(&e)
	}

	RespondOK(c, dtos)
}

func (h *EducationHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid education id")
		return
	}

	var req CreateEducationRequest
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

	education, err := h.educationUC.Update(c.Request.Context(), id, entity.UpdateEducationParams{
		Institution:  req.Institution,
		Degree:       req.Degree,
		FieldOfStudy: req.FieldOfStudy,
		Location:     req.Location,
		StartDate:    startDate,
		EndDate:      endDate,
		IsCurrent:    req.IsCurrent,
		Grade:        req.Grade,
		Description:  req.Description,
		DisplayOrder: req.DisplayOrder,
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, mapEducationToDTO(education))
}

func (h *EducationHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid education id")
		return
	}

	if err := h.educationUC.Delete(c.Request.Context(), id); err != nil {
		RespondError(c, err)
		return
	}

	RespondNoContent(c)
}

func mapEducationToDTO(e *entity.Education) EducationDTO {
	dto := EducationDTO{
		ID:           e.ID.String(),
		Institution:  e.Institution,
		Degree:       e.Degree,
		FieldOfStudy: e.FieldOfStudy,
		Location:     e.Location,
		StartDate:    e.StartDate.Format("2006-01-02"),
		IsCurrent:    e.IsCurrent,
		Grade:        e.Grade,
		Description:  e.Description,
		DisplayOrder: e.DisplayOrder,
		CreatedAt:    e.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:    e.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if e.EndDate != nil {
		s := e.EndDate.Format("2006-01-02")
		dto.EndDate = &s
	}

	return dto
}
