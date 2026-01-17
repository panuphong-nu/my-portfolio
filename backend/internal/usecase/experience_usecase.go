package usecase

import (
	"context"

	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
	"portfolio-backend/internal/domain/repository"
)

type ExperienceUseCase interface {
	Create(ctx context.Context, params entity.CreateExperienceParams) (*entity.Experience, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Experience, error)
	List(ctx context.Context) ([]entity.Experience, error)
	GetCurrent(ctx context.Context) (*entity.Experience, error)
	Update(ctx context.Context, id uuid.UUID, params entity.UpdateExperienceParams) (*entity.Experience, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type experienceUseCase struct {
	experienceRepo repository.ExperienceRepository
}

func NewExperienceUseCase(experienceRepo repository.ExperienceRepository) ExperienceUseCase {
	return &experienceUseCase{experienceRepo: experienceRepo}
}

func (uc *experienceUseCase) Create(ctx context.Context, params entity.CreateExperienceParams) (*entity.Experience, error) {
	return uc.experienceRepo.Create(ctx, params)
}

func (uc *experienceUseCase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Experience, error) {
	return uc.experienceRepo.GetByID(ctx, id)
}

func (uc *experienceUseCase) List(ctx context.Context) ([]entity.Experience, error) {
	return uc.experienceRepo.List(ctx)
}

func (uc *experienceUseCase) GetCurrent(ctx context.Context) (*entity.Experience, error) {
	return uc.experienceRepo.GetCurrent(ctx)
}

func (uc *experienceUseCase) Update(ctx context.Context, id uuid.UUID, params entity.UpdateExperienceParams) (*entity.Experience, error) {
	return uc.experienceRepo.Update(ctx, id, params)
}

func (uc *experienceUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.experienceRepo.SoftDelete(ctx, id)
}
