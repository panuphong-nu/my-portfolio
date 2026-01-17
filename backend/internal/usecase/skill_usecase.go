package usecase

import (
	"context"

	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
	"portfolio-backend/internal/domain/repository"
)

type SkillUseCase interface {
	Create(ctx context.Context, params entity.CreateSkillParams) (*entity.Skill, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Skill, error)
	List(ctx context.Context) ([]entity.Skill, error)
	ListByCategory(ctx context.Context, category entity.SkillCategory) ([]entity.Skill, error)
	Search(ctx context.Context, query string, limit int32) ([]entity.Skill, error)
	Update(ctx context.Context, id uuid.UUID, params entity.UpdateSkillParams) (*entity.Skill, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type skillUseCase struct {
	skillRepo repository.SkillRepository
}

func NewSkillUseCase(skillRepo repository.SkillRepository) SkillUseCase {
	return &skillUseCase{skillRepo: skillRepo}
}

func (uc *skillUseCase) Create(ctx context.Context, params entity.CreateSkillParams) (*entity.Skill, error) {
	return uc.skillRepo.Create(ctx, params)
}

func (uc *skillUseCase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Skill, error) {
	return uc.skillRepo.GetByID(ctx, id)
}

func (uc *skillUseCase) List(ctx context.Context) ([]entity.Skill, error) {
	return uc.skillRepo.List(ctx)
}

func (uc *skillUseCase) ListByCategory(ctx context.Context, category entity.SkillCategory) ([]entity.Skill, error) {
	return uc.skillRepo.ListByCategory(ctx, category)
}

func (uc *skillUseCase) Search(ctx context.Context, query string, limit int32) ([]entity.Skill, error) {
	if limit <= 0 {
		limit = 20
	}
	return uc.skillRepo.Search(ctx, query, limit)
}

func (uc *skillUseCase) Update(ctx context.Context, id uuid.UUID, params entity.UpdateSkillParams) (*entity.Skill, error) {
	return uc.skillRepo.Update(ctx, id, params)
}

func (uc *skillUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.skillRepo.SoftDelete(ctx, id)
}
