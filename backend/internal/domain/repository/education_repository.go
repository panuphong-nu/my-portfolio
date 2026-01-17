package repository

import (
	"context"

	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
)

type EducationRepository interface {
	Create(ctx context.Context, params entity.CreateEducationParams) (*entity.Education, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Education, error)
	List(ctx context.Context) ([]entity.Education, error)
	Update(ctx context.Context, id uuid.UUID, params entity.UpdateEducationParams) (*entity.Education, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
}
