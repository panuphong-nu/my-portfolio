package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"portfolio-backend/internal/domain/entity"
	apperrors "portfolio-backend/internal/domain/errors"
	"portfolio-backend/internal/domain/repository"
	"portfolio-backend/internal/infrastructure/database/sqlc"
)

type educationRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewEducationRepository(pool *pgxpool.Pool) repository.EducationRepository {
	return &educationRepository{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

func (r *educationRepository) Create(ctx context.Context, params entity.CreateEducationParams) (*entity.Education, error) {
	edu, err := r.queries.CreateEducation(ctx, sqlc.CreateEducationParams{
		Institution:  params.Institution,
		Degree:       params.Degree,
		FieldOfStudy: params.FieldOfStudy,
		Location:     params.Location,
		StartDate:    pgtype.Date{Time: params.StartDate, Valid: true},
		EndDate:      toPgDate(params.EndDate),
		IsCurrent:    params.IsCurrent,
		Grade:        params.Grade,
		Description:  params.Description,
		DisplayOrder: params.DisplayOrder,
	})
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to create education", 500)
	}

	return mapEducationToDomain(&edu), nil
}

func (r *educationRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Education, error) {
	edu, err := r.queries.GetEducationByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("education")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get education", 500)
	}

	return mapEducationToDomain(&edu), nil
}

func (r *educationRepository) List(ctx context.Context) ([]entity.Education, error) {
	educations, err := r.queries.ListEducations(ctx)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to list educations", 500)
	}

	result := make([]entity.Education, len(educations))
	for i, e := range educations {
		result[i] = *mapEducationToDomain(&e)
	}

	return result, nil
}

func (r *educationRepository) Update(ctx context.Context, id uuid.UUID, params entity.UpdateEducationParams) (*entity.Education, error) {
	edu, err := r.queries.UpdateEducation(ctx, sqlc.UpdateEducationParams{
		ID:           id,
		Institution:  params.Institution,
		Degree:       params.Degree,
		FieldOfStudy: params.FieldOfStudy,
		Location:     params.Location,
		StartDate:    pgtype.Date{Time: params.StartDate, Valid: true},
		EndDate:      toPgDate(params.EndDate),
		IsCurrent:    params.IsCurrent,
		Grade:        params.Grade,
		Description:  params.Description,
		DisplayOrder: params.DisplayOrder,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("education")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to update education", 500)
	}

	return mapEducationToDomain(&edu), nil
}

func (r *educationRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return r.queries.SoftDeleteEducation(ctx, id)
}

func mapEducationToDomain(e *sqlc.Education) *entity.Education {
	edu := &entity.Education{
		ID:           e.ID,
		Institution:  e.Institution,
		Degree:       e.Degree,
		FieldOfStudy: e.FieldOfStudy,
		Location:     e.Location,
		StartDate:    e.StartDate.Time,
		IsCurrent:    e.IsCurrent,
		Grade:        e.Grade,
		Description:  e.Description,
		DisplayOrder: e.DisplayOrder,
		CreatedAt:    e.CreatedAt.Time,
		UpdatedAt:    e.UpdatedAt.Time,
	}

	if e.EndDate.Valid {
		edu.EndDate = &e.EndDate.Time
	}
	if e.DeletedAt.Valid {
		edu.DeletedAt = &e.DeletedAt.Time
	}

	return edu
}
