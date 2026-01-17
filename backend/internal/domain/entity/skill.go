package entity

import (
	"time"

	"github.com/google/uuid"
)

type SkillCategory string

const (
	SkillCategoryFrontend  SkillCategory = "frontend"
	SkillCategoryBackend   SkillCategory = "backend"
	SkillCategoryDatabase  SkillCategory = "database"
	SkillCategoryDevOps    SkillCategory = "devops"
	SkillCategoryTool      SkillCategory = "tool"
	SkillCategoryLanguage  SkillCategory = "language"
	SkillCategorySoftSkill SkillCategory = "soft_skill"
	SkillCategoryOther     SkillCategory = "other"
)

type Skill struct {
	ID          uuid.UUID
	Name        string
	Category    SkillCategory
	IconURL     *string
	Description *string
	DeletedAt   *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateSkillParams struct {
	Name        string
	Category    SkillCategory
	IconURL     *string
	Description *string
}

type UpdateSkillParams struct {
	Name        string
	Category    SkillCategory
	IconURL     *string
	Description *string
}

type UserSkill struct {
	ID                uuid.UUID
	UserID            uuid.UUID
	SkillID           uuid.UUID
	ProficiencyLevel  int16
	YearsOfExperience *float64
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Skill             *Skill
}
