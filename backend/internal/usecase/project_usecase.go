package usecase

import (
	"context"

	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
	"portfolio-backend/internal/domain/repository"
)

type ProjectUseCase interface {
	Create(ctx context.Context, params entity.CreateProjectParams) (*entity.Project, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Project, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Project, error)
	List(ctx context.Context) ([]entity.Project, error)
	ListPublished(ctx context.Context) ([]entity.Project, error)
	ListFeatured(ctx context.Context, limit int32) ([]entity.Project, error)
	Update(ctx context.Context, id uuid.UUID, params entity.UpdateProjectParams) (*entity.Project, error)
	Publish(ctx context.Context, id uuid.UUID) (*entity.Project, error)
	Unpublish(ctx context.Context, id uuid.UUID) (*entity.Project, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type projectUseCase struct {
	projectRepo repository.ProjectRepository
	skillRepo   repository.SkillRepository
}

func NewProjectUseCase(
	projectRepo repository.ProjectRepository,
	skillRepo repository.SkillRepository,
) ProjectUseCase {
	return &projectUseCase{
		projectRepo: projectRepo,
		skillRepo:   skillRepo,
	}
}

func (uc *projectUseCase) Create(ctx context.Context, params entity.CreateProjectParams) (*entity.Project, error) {
	return uc.projectRepo.Create(ctx, params)
}

func (uc *projectUseCase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Project, error) {
	return uc.projectRepo.GetByID(ctx, id)
}

func (uc *projectUseCase) GetBySlug(ctx context.Context, slug string) (*entity.Project, error) {
	return uc.projectRepo.GetBySlug(ctx, slug)
}

func (uc *projectUseCase) List(ctx context.Context) ([]entity.Project, error) {
	return uc.projectRepo.List(ctx)
}

func (uc *projectUseCase) ListPublished(ctx context.Context) ([]entity.Project, error) {
	return uc.projectRepo.ListPublished(ctx)
}

func (uc *projectUseCase) ListFeatured(ctx context.Context, limit int32) ([]entity.Project, error) {
	return uc.projectRepo.ListFeatured(ctx, limit)
}

func (uc *projectUseCase) Update(ctx context.Context, id uuid.UUID, params entity.UpdateProjectParams) (*entity.Project, error) {
	return uc.projectRepo.Update(ctx, id, params)
}

func (uc *projectUseCase) Publish(ctx context.Context, id uuid.UUID) (*entity.Project, error) {
	return uc.projectRepo.Publish(ctx, id)
}

func (uc *projectUseCase) Unpublish(ctx context.Context, id uuid.UUID) (*entity.Project, error) {
	return uc.projectRepo.Unpublish(ctx, id)
}

func (uc *projectUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.projectRepo.SoftDelete(ctx, id)
}
