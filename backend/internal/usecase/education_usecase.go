package usecase

import (
	"context"

	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
	"portfolio-backend/internal/domain/repository"
)

type EducationUseCase interface {
	Create(ctx context.Context, params entity.CreateEducationParams) (*entity.Education, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Education, error)
	List(ctx context.Context) ([]entity.Education, error)
	Update(ctx context.Context, id uuid.UUID, params entity.UpdateEducationParams) (*entity.Education, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type educationUseCase struct {
	educationRepo repository.EducationRepository
}

func NewEducationUseCase(educationRepo repository.EducationRepository) EducationUseCase {
	return &educationUseCase{educationRepo: educationRepo}
}

func (uc *educationUseCase) Create(ctx context.Context, params entity.CreateEducationParams) (*entity.Education, error) {
	return uc.educationRepo.Create(ctx, params)
}

func (uc *educationUseCase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Education, error) {
	return uc.educationRepo.GetByID(ctx, id)
}

func (uc *educationUseCase) List(ctx context.Context) ([]entity.Education, error) {
	return uc.educationRepo.List(ctx)
}

func (uc *educationUseCase) Update(ctx context.Context, id uuid.UUID, params entity.UpdateEducationParams) (*entity.Education, error) {
	return uc.educationRepo.Update(ctx, id, params)
}

func (uc *educationUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.educationRepo.SoftDelete(ctx, id)
}
