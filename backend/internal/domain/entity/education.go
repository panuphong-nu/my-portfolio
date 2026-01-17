package entity

import (
	"time"

	"github.com/google/uuid"
)

type Education struct {
	ID           uuid.UUID
	Institution  string
	Degree       string
	FieldOfStudy string
	Location     *string
	StartDate    time.Time
	EndDate      *time.Time
	IsCurrent    bool
	Grade        *string
	Description  *string
	DisplayOrder int32
	DeletedAt    *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type CreateEducationParams struct {
	Institution  string
	Degree       string
	FieldOfStudy string
	Location     *string
	StartDate    time.Time
	EndDate      *time.Time
	IsCurrent    bool
	Grade        *string
	Description  *string
	DisplayOrder int32
}

type UpdateEducationParams struct {
	Institution  string
	Degree       string
	FieldOfStudy string
	Location     *string
	StartDate    time.Time
	EndDate      *time.Time
	IsCurrent    bool
	Grade        *string
	Description  *string
	DisplayOrder int32
}
