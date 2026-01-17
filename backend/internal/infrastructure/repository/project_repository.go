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

type projectRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewProjectRepository(pool *pgxpool.Pool) repository.ProjectRepository {
	return &projectRepository{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

func (r *projectRepository) Create(ctx context.Context, params entity.CreateProjectParams) (*entity.Project, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to begin transaction", 500)
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)

	project, err := qtx.CreateProject(ctx, sqlc.CreateProjectParams{
		Name:             params.Name,
		Slug:             params.Slug,
		ShortDescription: params.ShortDescription,
		Description:      params.Description,
		ProjectUrl:       params.ProjectURL,
		RepositoryUrl:    params.RepositoryURL,
		ThumbnailUrl:     params.ThumbnailURL,
		Images:           params.Images,
		StartDate:        toPgDate(params.StartDate),
		EndDate:          toPgDate(params.EndDate),
		IsOngoing:        params.IsOngoing,
		IsFeatured:       params.IsFeatured,
		IsPublished:      params.IsPublished,
		DisplayOrder:     params.DisplayOrder,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, apperrors.New("SLUG_EXISTS", "Project slug already exists", 409)
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to create project", 500)
	}

	for _, skillID := range params.SkillIDs {
		_, err := qtx.AddSkillToProject(ctx, sqlc.AddSkillToProjectParams{
			ProjectID: project.ID,
			SkillID:   skillID,
		})
		if err != nil && !isUniqueViolation(err) {
			return nil, apperrors.Wrap(err, "DB_ERROR", "failed to add skill to project", 500)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to commit transaction", 500)
	}

	return r.GetByID(ctx, project.ID)
}

func (r *projectRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Project, error) {
	project, err := r.queries.GetProjectByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("project")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get project", 500)
	}

	skills, err := r.GetSkills(ctx, id)
	if err != nil {
		return nil, err
	}

	p := mapProjectToDomain(&project)
	p.Skills = skills
	return p, nil
}

func (r *projectRepository) GetBySlug(ctx context.Context, slug string) (*entity.Project, error) {
	project, err := r.queries.GetPublishedProjectBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("project")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get project by slug", 500)
	}

	skills, err := r.GetSkills(ctx, project.ID)
	if err != nil {
		return nil, err
	}

	p := mapProjectToDomain(&project)
	p.Skills = skills
	return p, nil
}

func (r *projectRepository) List(ctx context.Context) ([]entity.Project, error) {
	projects, err := r.queries.ListProjects(ctx)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to list projects", 500)
	}

	result := make([]entity.Project, len(projects))
	for i, p := range projects {
		skills, _ := r.GetSkills(ctx, p.ID)
		proj := mapProjectToDomain(&p)
		proj.Skills = skills
		result[i] = *proj
	}

	return result, nil
}

func (r *projectRepository) ListPublished(ctx context.Context) ([]entity.Project, error) {
	projects, err := r.queries.ListPublishedProjects(ctx)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to list published projects", 500)
	}

	result := make([]entity.Project, len(projects))
	for i, p := range projects {
		skills, _ := r.GetSkills(ctx, p.ID)
		proj := mapProjectToDomain(&p)
		proj.Skills = skills
		result[i] = *proj
	}

	return result, nil
}

func (r *projectRepository) ListFeatured(ctx context.Context, limit int32) ([]entity.Project, error) {
	projects, err := r.queries.ListFeaturedProjects(ctx, limit)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to list featured projects", 500)
	}

	result := make([]entity.Project, len(projects))
	for i, p := range projects {
		skills, _ := r.GetSkills(ctx, p.ID)
		proj := mapProjectToDomain(&p)
		proj.Skills = skills
		result[i] = *proj
	}

	return result, nil
}

func (r *projectRepository) ListBySkill(ctx context.Context, skillID uuid.UUID) ([]entity.Project, error) {
	projects, err := r.queries.ListProjectsBySkill(ctx, skillID)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to list projects by skill", 500)
	}

	result := make([]entity.Project, len(projects))
	for i, p := range projects {
		skills, _ := r.GetSkills(ctx, p.ID)
		proj := mapProjectToDomain(&p)
		proj.Skills = skills
		result[i] = *proj
	}

	return result, nil
}

func (r *projectRepository) Update(ctx context.Context, id uuid.UUID, params entity.UpdateProjectParams) (*entity.Project, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to begin transaction", 500)
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)

	_, err = qtx.UpdateProject(ctx, sqlc.UpdateProjectParams{
		ID:               id,
		Name:             params.Name,
		Slug:             params.Slug,
		ShortDescription: params.ShortDescription,
		Description:      params.Description,
		ProjectUrl:       params.ProjectURL,
		RepositoryUrl:    params.RepositoryURL,
		ThumbnailUrl:     params.ThumbnailURL,
		Images:           params.Images,
		StartDate:        toPgDate(params.StartDate),
		EndDate:          toPgDate(params.EndDate),
		IsOngoing:        params.IsOngoing,
		IsFeatured:       params.IsFeatured,
		IsPublished:      params.IsPublished,
		DisplayOrder:     params.DisplayOrder,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("project")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to update project", 500)
	}

	if err := r.setSkillsTx(ctx, qtx, id, params.SkillIDs); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to commit transaction", 500)
	}

	return r.GetByID(ctx, id)
}

func (r *projectRepository) Publish(ctx context.Context, id uuid.UUID) (*entity.Project, error) {
	project, err := r.queries.PublishProject(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("project")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to publish project", 500)
	}

	skills, _ := r.GetSkills(ctx, id)
	p := mapProjectToDomain(&project)
	p.Skills = skills
	return p, nil
}

func (r *projectRepository) Unpublish(ctx context.Context, id uuid.UUID) (*entity.Project, error) {
	project, err := r.queries.UnpublishProject(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("project")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to unpublish project", 500)
	}

	skills, _ := r.GetSkills(ctx, id)
	p := mapProjectToDomain(&project)
	p.Skills = skills
	return p, nil
}

func (r *projectRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return r.queries.SoftDeleteProject(ctx, id)
}

func (r *projectRepository) AddSkill(ctx context.Context, projectID, skillID uuid.UUID) error {
	_, err := r.queries.AddSkillToProject(ctx, sqlc.AddSkillToProjectParams{
		ProjectID: projectID,
		SkillID:   skillID,
	})
	if err != nil && !isUniqueViolation(err) {
		return apperrors.Wrap(err, "DB_ERROR", "failed to add skill", 500)
	}
	return nil
}

func (r *projectRepository) RemoveSkill(ctx context.Context, projectID, skillID uuid.UUID) error {
	return r.queries.RemoveSkillFromProject(ctx, sqlc.RemoveSkillFromProjectParams{
		ProjectID: projectID,
		SkillID:   skillID,
	})
}

func (r *projectRepository) GetSkills(ctx context.Context, projectID uuid.UUID) ([]entity.Skill, error) {
	skills, err := r.queries.GetProjectSkills(ctx, projectID)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get project skills", 500)
	}

	result := make([]entity.Skill, len(skills))
	for i, s := range skills {
		result[i] = *mapSkillToDomain(&s)
	}

	return result, nil
}

func (r *projectRepository) SetSkills(ctx context.Context, projectID uuid.UUID, skillIDs []uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to begin transaction", 500)
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)
	if err := r.setSkillsTx(ctx, qtx, projectID, skillIDs); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *projectRepository) setSkillsTx(ctx context.Context, qtx *sqlc.Queries, projectID uuid.UUID, skillIDs []uuid.UUID) error {
	currentSkills, err := qtx.GetProjectSkills(ctx, projectID)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to get current skills", 500)
	}

	currentMap := make(map[uuid.UUID]bool)
	for _, s := range currentSkills {
		currentMap[s.ID] = true
	}

	newMap := make(map[uuid.UUID]bool)
	for _, id := range skillIDs {
		newMap[id] = true
	}

	for _, s := range currentSkills {
		if !newMap[s.ID] {
			err := qtx.RemoveSkillFromProject(ctx, sqlc.RemoveSkillFromProjectParams{
				ProjectID: projectID,
				SkillID:   s.ID,
			})
			if err != nil {
				return apperrors.Wrap(err, "DB_ERROR", "failed to remove skill", 500)
			}
		}
	}

	for _, id := range skillIDs {
		if !currentMap[id] {
			_, err := qtx.AddSkillToProject(ctx, sqlc.AddSkillToProjectParams{
				ProjectID: projectID,
				SkillID:   id,
			})
			if err != nil && !isUniqueViolation(err) {
				return apperrors.Wrap(err, "DB_ERROR", "failed to add skill", 500)
			}
		}
	}

	return nil
}

func mapProjectToDomain(p *sqlc.Project) *entity.Project {
	project := &entity.Project{
		ID:               p.ID,
		Name:             p.Name,
		Slug:             p.Slug,
		ShortDescription: p.ShortDescription,
		Description:      p.Description,
		ProjectURL:       p.ProjectUrl,
		RepositoryURL:    p.RepositoryUrl,
		ThumbnailURL:     p.ThumbnailUrl,
		Images:           p.Images,
		IsOngoing:        p.IsOngoing,
		IsFeatured:       p.IsFeatured,
		IsPublished:      p.IsPublished,
		DisplayOrder:     p.DisplayOrder,
		CreatedAt:        p.CreatedAt.Time,
		UpdatedAt:        p.UpdatedAt.Time,
	}

	if p.StartDate.Valid {
		t := p.StartDate.Time
		project.StartDate = &t
	}
	if p.EndDate.Valid {
		t := p.EndDate.Time
		project.EndDate = &t
	}
	if p.DeletedAt.Valid {
		project.DeletedAt = &p.DeletedAt.Time
	}

	return project
}
