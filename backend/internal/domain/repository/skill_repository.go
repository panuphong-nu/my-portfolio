package repository

import (
	"context"

	"github.com/google/uuid"

	"portfolio-backend/internal/domain/entity"
)

type SkillRepository interface {
	Create(ctx context.Context, params entity.CreateSkillParams) (*entity.Skill, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Skill, error)
	GetByName(ctx context.Context, name string) (*entity.Skill, error)
	List(ctx context.Context) ([]entity.Skill, error)
	ListByCategory(ctx context.Context, category entity.SkillCategory) ([]entity.Skill, error)
	Search(ctx context.Context, query string, limit int32) ([]entity.Skill, error)
	Update(ctx context.Context, id uuid.UUID, params entity.UpdateSkillParams) (*entity.Skill, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
}

type UserSkillRepository interface {
	Add(ctx context.Context, userID, skillID uuid.UUID, proficiency int16, years *float64) (*entity.UserSkill, error)
	GetUserSkills(ctx context.Context, userID uuid.UUID) ([]entity.UserSkill, error)
	GetUserSkillsByCategory(ctx context.Context, userID uuid.UUID, category entity.SkillCategory) ([]entity.UserSkill, error)
	GetTopSkills(ctx context.Context, userID uuid.UUID, limit int32) ([]entity.UserSkill, error)
	Update(ctx context.Context, userID, skillID uuid.UUID, proficiency int16, years *float64) (*entity.UserSkill, error)
	Remove(ctx context.Context, userID, skillID uuid.UUID) error
}
