package http

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
	"portfolio-backend/internal/usecase"
)

type ProjectHandler struct {
	projectUC usecase.ProjectUseCase
}

func NewProjectHandler(projectUC usecase.ProjectUseCase) *ProjectHandler {
	return &ProjectHandler{projectUC: projectUC}
}

type CreateProjectRequest struct {
	Name             string   `json:"name" binding:"required"`
	Slug             string   `json:"slug" binding:"required"`
	ShortDescription *string  `json:"short_description"`
	Description      *string  `json:"description"`
	ProjectURL       *string  `json:"project_url"`
	RepositoryURL    *string  `json:"repository_url"`
	ThumbnailURL     *string  `json:"thumbnail_url"`
	Images           []string `json:"images"`
	StartDate        *string  `json:"start_date"`
	EndDate          *string  `json:"end_date"`
	IsOngoing        bool     `json:"is_ongoing"`
	IsFeatured       bool     `json:"is_featured"`
	IsPublished      bool     `json:"is_published"`
	DisplayOrder     int32    `json:"display_order"`
	SkillIDs         []string `json:"skill_ids"`
}

type ProjectDTO struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	Slug             string     `json:"slug"`
	ShortDescription *string    `json:"short_description"`
	Description      *string    `json:"description"`
	ProjectURL       *string    `json:"project_url"`
	RepositoryURL    *string    `json:"repository_url"`
	ThumbnailURL     *string    `json:"thumbnail_url"`
	Images           []string   `json:"images"`
	StartDate        *string    `json:"start_date"`
	EndDate          *string    `json:"end_date"`
	IsOngoing        bool       `json:"is_ongoing"`
	IsFeatured       bool       `json:"is_featured"`
	IsPublished      bool       `json:"is_published"`
	DisplayOrder     int32      `json:"display_order"`
	Skills           []SkillDTO `json:"skills"`
	CreatedAt        string     `json:"created_at"`
	UpdatedAt        string     `json:"updated_at"`
}

func (h *ProjectHandler) Create(c *gin.Context) {
	var req CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondValidationError(c, err.Error())
		return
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

	imagesJSON, _ := json.Marshal(req.Images)

	params := entity.CreateProjectParams{
		Name:             req.Name,
		Slug:             req.Slug,
		ShortDescription: req.ShortDescription,
		Description:      req.Description,
		ProjectURL:       req.ProjectURL,
		RepositoryURL:    req.RepositoryURL,
		ThumbnailURL:     req.ThumbnailURL,
		Images:           imagesJSON,
		IsOngoing:        req.IsOngoing,
		IsFeatured:       req.IsFeatured,
		IsPublished:      req.IsPublished,
		DisplayOrder:     req.DisplayOrder,
		SkillIDs:         skillIDs,
	}

	project, err := h.projectUC.Create(c.Request.Context(), params)
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondCreated(c, mapProjectToDTO(project))
}

func (h *ProjectHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid project id")
		return
	}

	project, err := h.projectUC.GetByID(c.Request.Context(), id)
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, mapProjectToDTO(project))
}

func (h *ProjectHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	project, err := h.projectUC.GetBySlug(c.Request.Context(), slug)
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, mapProjectToDTO(project))
}

func (h *ProjectHandler) List(c *gin.Context) {
	projects, err := h.projectUC.List(c.Request.Context())
	if err != nil {
		RespondError(c, err)
		return
	}

	dtos := make([]ProjectDTO, len(projects))
	for i, p := range projects {
		dtos[i] = mapProjectToDTO(&p)
	}

	RespondOK(c, dtos)
}

func (h *ProjectHandler) ListPublished(c *gin.Context) {
	projects, err := h.projectUC.ListPublished(c.Request.Context())
	if err != nil {
		RespondError(c, err)
		return
	}

	dtos := make([]ProjectDTO, len(projects))
	for i, p := range projects {
		dtos[i] = mapProjectToDTO(&p)
	}

	RespondOK(c, dtos)
}

func (h *ProjectHandler) ListFeatured(c *gin.Context) {
	projects, err := h.projectUC.ListFeatured(c.Request.Context(), 6)
	if err != nil {
		RespondError(c, err)
		return
	}

	dtos := make([]ProjectDTO, len(projects))
	for i, p := range projects {
		dtos[i] = mapProjectToDTO(&p)
	}

	RespondOK(c, dtos)
}

func (h *ProjectHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid project id")
		return
	}

	var req CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondValidationError(c, err.Error())
		return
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

	imagesJSON, _ := json.Marshal(req.Images)

	params := entity.UpdateProjectParams{
		Name:             req.Name,
		Slug:             req.Slug,
		ShortDescription: req.ShortDescription,
		Description:      req.Description,
		ProjectURL:       req.ProjectURL,
		RepositoryURL:    req.RepositoryURL,
		ThumbnailURL:     req.ThumbnailURL,
		Images:           imagesJSON,
		IsOngoing:        req.IsOngoing,
		IsFeatured:       req.IsFeatured,
		IsPublished:      req.IsPublished,
		DisplayOrder:     req.DisplayOrder,
		SkillIDs:         skillIDs,
	}

	project, err := h.projectUC.Update(c.Request.Context(), id, params)
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, mapProjectToDTO(project))
}

func (h *ProjectHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid project id")
		return
	}

	if err := h.projectUC.Delete(c.Request.Context(), id); err != nil {
		RespondError(c, err)
		return
	}

	RespondNoContent(c)
}

func (h *ProjectHandler) Publish(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid project id")
		return
	}

	project, err := h.projectUC.Publish(c.Request.Context(), id)
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, mapProjectToDTO(project))
}

func (h *ProjectHandler) Unpublish(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondBadRequest(c, "invalid project id")
		return
	}

	project, err := h.projectUC.Unpublish(c.Request.Context(), id)
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondOK(c, mapProjectToDTO(project))
}

func mapProjectToDTO(p *entity.Project) ProjectDTO {
	dto := ProjectDTO{
		ID:               p.ID.String(),
		Name:             p.Name,
		Slug:             p.Slug,
		ShortDescription: p.ShortDescription,
		Description:      p.Description,
		ProjectURL:       p.ProjectURL,
		RepositoryURL:    p.RepositoryURL,
		ThumbnailURL:     p.ThumbnailURL,
		IsOngoing:        p.IsOngoing,
		IsFeatured:       p.IsFeatured,
		IsPublished:      p.IsPublished,
		DisplayOrder:     p.DisplayOrder,
		CreatedAt:        p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:        p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if p.Images != nil {
		var images []string
		json.Unmarshal(p.Images, &images)
		dto.Images = images
	}

	if p.StartDate != nil {
		s := p.StartDate.Format("2006-01-02")
		dto.StartDate = &s
	}
	if p.EndDate != nil {
		s := p.EndDate.Format("2006-01-02")
		dto.EndDate = &s
	}

	dto.Skills = make([]SkillDTO, len(p.Skills))
	for i, s := range p.Skills {
		dto.Skills[i] = mapSkillToDTO(&s)
	}

	return dto
}
