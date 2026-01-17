package entity

import (
	"time"

	"github.com/google/uuid"
)

type Experience struct {
	ID             uuid.UUID
	CompanyName    string
	Position       string
	Location       *string
	EmploymentType *string
	StartDate      time.Time
	EndDate        *time.Time
	IsCurrent      bool
	Description    *string
	DisplayOrder   int32
	DeletedAt      *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Skills         []Skill
}

type CreateExperienceParams struct {
	CompanyName    string
	Position       string
	Location       *string
	EmploymentType *string
	StartDate      time.Time
	EndDate        *time.Time
	IsCurrent      bool
	Description    *string
	DisplayOrder   int32
	SkillIDs       []uuid.UUID
}

type UpdateExperienceParams struct {
	CompanyName    string
	Position       string
	Location       *string
	EmploymentType *string
	StartDate      time.Time
	EndDate        *time.Time
	IsCurrent      bool
	Description    *string
	DisplayOrder   int32
	SkillIDs       []uuid.UUID
}
