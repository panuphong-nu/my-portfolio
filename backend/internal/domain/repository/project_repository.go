package repository

import (
	"context"

	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
)

type ProjectRepository interface {
	Create(ctx context.Context, params entity.CreateProjectParams) (*entity.Project, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Project, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Project, error)
	List(ctx context.Context) ([]entity.Project, error)
	ListPublished(ctx context.Context) ([]entity.Project, error)
	ListFeatured(ctx context.Context, limit int32) ([]entity.Project, error)
	ListBySkill(ctx context.Context, skillID uuid.UUID) ([]entity.Project, error)
	Update(ctx context.Context, id uuid.UUID, params entity.UpdateProjectParams) (*entity.Project, error)
	Publish(ctx context.Context, id uuid.UUID) (*entity.Project, error)
	Unpublish(ctx context.Context, id uuid.UUID) (*entity.Project, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	AddSkill(ctx context.Context, projectID, skillID uuid.UUID) error
	RemoveSkill(ctx context.Context, projectID, skillID uuid.UUID) error
	GetSkills(ctx context.Context, projectID uuid.UUID) ([]entity.Skill, error)
	SetSkills(ctx context.Context, projectID uuid.UUID, skillIDs []uuid.UUID) error
}
