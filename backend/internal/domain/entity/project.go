package entity

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Project struct {
	ID               uuid.UUID
	Name             string
	Slug             string
	ShortDescription *string
	Description      *string
	ProjectURL       *string
	RepositoryURL    *string
	ThumbnailURL     *string
	Images           json.RawMessage
	StartDate        *time.Time
	EndDate          *time.Time
	IsOngoing        bool
	IsFeatured       bool
	IsPublished      bool
	DisplayOrder     int32
	DeletedAt        *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Skills           []Skill
}

type CreateProjectParams struct {
	Name             string
	Slug             string
	ShortDescription *string
	Description      *string
	ProjectURL       *string
	RepositoryURL    *string
	ThumbnailURL     *string
	Images           json.RawMessage
	StartDate        *time.Time
	EndDate          *time.Time
	IsOngoing        bool
	IsFeatured       bool
	IsPublished      bool
	DisplayOrder     int32
	SkillIDs         []uuid.UUID
}

type UpdateProjectParams struct {
	Name             string
	Slug             string
	ShortDescription *string
	Description      *string
	ProjectURL       *string
	RepositoryURL    *string
	ThumbnailURL     *string
	Images           json.RawMessage
	StartDate        *time.Time
	EndDate          *time.Time
	IsOngoing        bool
	IsFeatured       bool
	IsPublished      bool
	DisplayOrder     int32
	SkillIDs         []uuid.UUID
}
