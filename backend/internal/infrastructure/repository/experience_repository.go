package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"portfolio-backend/internal/domain/entity"
	apperrors "portfolio-backend/internal/domain/errors"
	"portfolio-backend/internal/domain/repository"
	"portfolio-backend/internal/infrastructure/database/sqlc"
)

type experienceRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewExperienceRepository(pool *pgxpool.Pool) repository.ExperienceRepository {
	return &experienceRepository{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

func (r *experienceRepository) Create(ctx context.Context, params entity.CreateExperienceParams) (*entity.Experience, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to begin transaction", 500)
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)

	exp, err := qtx.CreateExperience(ctx, sqlc.CreateExperienceParams{
		CompanyName:    params.CompanyName,
		Position:       params.Position,
		Location:       params.Location,
		EmploymentType: params.EmploymentType,
		StartDate:      pgtype.Date{Time: params.StartDate, Valid: true},
		EndDate:        toPgDate(params.EndDate),
		IsCurrent:      params.IsCurrent,
		Description:    params.Description,
		DisplayOrder:   params.DisplayOrder,
	})
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to create experience", 500)
	}

	for _, skillID := range params.SkillIDs {
		_, err := qtx.AddSkillToExperience(ctx, sqlc.AddSkillToExperienceParams{
			ExperienceID: exp.ID,
			SkillID:      skillID,
		})
		if err != nil && !isUniqueViolation(err) {
			return nil, apperrors.Wrap(err, "DB_ERROR", "failed to add skill to experience", 500)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to commit transaction", 500)
	}

	return r.GetByID(ctx, exp.ID)
}

func (r *experienceRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Experience, error) {
	exp, err := r.queries.GetExperienceByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("experience")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get experience", 500)
	}

	skills, err := r.GetSkills(ctx, id)
	if err != nil {
		return nil, err
	}

	e := mapExperienceToDomain(&exp)
	e.Skills = skills
	return e, nil
}

func (r *experienceRepository) List(ctx context.Context) ([]entity.Experience, error) {
	experiences, err := r.queries.ListExperiences(ctx)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to list experiences", 500)
	}

	result := make([]entity.Experience, len(experiences))
	for i, e := range experiences {
		skills, _ := r.GetSkills(ctx, e.ID)
		exp := mapExperienceToDomain(&e)
		exp.Skills = skills
		result[i] = *exp
	}

	return result, nil
}

func (r *experienceRepository) GetCurrent(ctx context.Context) (*entity.Experience, error) {
	exp, err := r.queries.GetCurrentExperience(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("current experience")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get current experience", 500)
	}

	skills, err := r.GetSkills(ctx, exp.ID)
	if err != nil {
		return nil, err
	}

	e := mapExperienceToDomain(&exp)
	e.Skills = skills
	return e, nil
}

func (r *experienceRepository) Update(ctx context.Context, id uuid.UUID, params entity.UpdateExperienceParams) (*entity.Experience, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to begin transaction", 500)
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)

	_, err = qtx.UpdateExperience(ctx, sqlc.UpdateExperienceParams{
		ID:             id,
		CompanyName:    params.CompanyName,
		Position:       params.Position,
		Location:       params.Location,
		EmploymentType: params.EmploymentType,
		StartDate:      pgtype.Date{Time: params.StartDate, Valid: true},
		EndDate:        toPgDate(params.EndDate),
		IsCurrent:      params.IsCurrent,
		Description:    params.Description,
		DisplayOrder:   params.DisplayOrder,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("experience")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to update experience", 500)
	}

	if err := r.setSkillsTx(ctx, qtx, id, params.SkillIDs); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to commit transaction", 500)
	}

	return r.GetByID(ctx, id)
}

func (r *experienceRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return r.queries.SoftDeleteExperience(ctx, id)
}

func (r *experienceRepository) AddSkill(ctx context.Context, experienceID, skillID uuid.UUID) error {
	_, err := r.queries.AddSkillToExperience(ctx, sqlc.AddSkillToExperienceParams{
		ExperienceID: experienceID,
		SkillID:      skillID,
	})
	if err != nil && !isUniqueViolation(err) {
		return apperrors.Wrap(err, "DB_ERROR", "failed to add skill", 500)
	}
	return nil
}

func (r *experienceRepository) RemoveSkill(ctx context.Context, experienceID, skillID uuid.UUID) error {
	return r.queries.RemoveSkillFromExperience(ctx, sqlc.RemoveSkillFromExperienceParams{
		ExperienceID: experienceID,
		SkillID:      skillID,
	})
}

func (r *experienceRepository) GetSkills(ctx context.Context, experienceID uuid.UUID) ([]entity.Skill, error) {
	skills, err := r.queries.GetExperienceSkills(ctx, experienceID)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get experience skills", 500)
	}

	result := make([]entity.Skill, len(skills))
	for i, s := range skills {
		result[i] = *mapSkillToDomain(&s)
	}

	return result, nil
}

func (r *experienceRepository) SetSkills(ctx context.Context, experienceID uuid.UUID, skillIDs []uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to begin transaction", 500)
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)
	if err := r.setSkillsTx(ctx, qtx, experienceID, skillIDs); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *experienceRepository) setSkillsTx(ctx context.Context, qtx *sqlc.Queries, experienceID uuid.UUID, skillIDs []uuid.UUID) error {
	currentSkills, err := qtx.GetExperienceSkills(ctx, experienceID)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to get current skills", 500)
	}

	currentMap := make(map[uuid.UUID]bool)
	for _, s := range currentSkills {
		currentMap[s.ID] = true
	}

	newMap := make(map[uuid.UUID]bool)
	for _, id := range skillIDs {
		newMap[id] = true
	}

	for _, s := range currentSkills {
		if !newMap[s.ID] {
			err := qtx.RemoveSkillFromExperience(ctx, sqlc.RemoveSkillFromExperienceParams{
				ExperienceID: experienceID,
				SkillID:      s.ID,
			})
			if err != nil {
				return apperrors.Wrap(err, "DB_ERROR", "failed to remove skill", 500)
			}
		}
	}

	for _, id := range skillIDs {
		if !currentMap[id] {
			_, err := qtx.AddSkillToExperience(ctx, sqlc.AddSkillToExperienceParams{
				ExperienceID: experienceID,
				SkillID:      id,
			})
			if err != nil && !isUniqueViolation(err) {
				return apperrors.Wrap(err, "DB_ERROR", "failed to add skill", 500)
			}
		}
	}

	return nil
}

func mapExperienceToDomain(e *sqlc.Experience) *entity.Experience {
	exp := &entity.Experience{
		ID:             e.ID,
		CompanyName:    e.CompanyName,
		Position:       e.Position,
		Location:       e.Location,
		EmploymentType: e.EmploymentType,
		StartDate:      e.StartDate.Time,
		IsCurrent:      e.IsCurrent,
		Description:    e.Description,
		DisplayOrder:   e.DisplayOrder,
		CreatedAt:      e.CreatedAt.Time,
		UpdatedAt:      e.UpdatedAt.Time,
	}

	if e.EndDate.Valid {
		exp.EndDate = &e.EndDate.Time
	}
	if e.DeletedAt.Valid {
		exp.DeletedAt = &e.DeletedAt.Time
	}

	return exp
}

func toPgDate(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{Valid: false}
	}
	return pgtype.Date{Time: *t, Valid: true}
}
