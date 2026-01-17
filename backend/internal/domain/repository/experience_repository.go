package repository

import (
	"context"

	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
)

type ExperienceRepository interface {
	Create(ctx context.Context, params entity.CreateExperienceParams) (*entity.Experience, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Experience, error)
	List(ctx context.Context) ([]entity.Experience, error)
	GetCurrent(ctx context.Context) (*entity.Experience, error)
	Update(ctx context.Context, id uuid.UUID, params entity.UpdateExperienceParams) (*entity.Experience, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	AddSkill(ctx context.Context, experienceID, skillID uuid.UUID) error
	RemoveSkill(ctx context.Context, experienceID, skillID uuid.UUID) error
	GetSkills(ctx context.Context, experienceID uuid.UUID) ([]entity.Skill, error)
	SetSkills(ctx context.Context, experienceID uuid.UUID, skillIDs []uuid.UUID) error
}
