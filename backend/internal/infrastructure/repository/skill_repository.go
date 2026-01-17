package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"portfolio-backend/internal/domain/entity"
	apperrors "portfolio-backend/internal/domain/errors"
	"portfolio-backend/internal/domain/repository"
	"portfolio-backend/internal/infrastructure/database/sqlc"
)

type skillRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewSkillRepository(pool *pgxpool.Pool) repository.SkillRepository {
	return &skillRepository{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

func (r *skillRepository) Create(ctx context.Context, params entity.CreateSkillParams) (*entity.Skill, error) {
	skill, err := r.queries.CreateSkill(ctx, sqlc.CreateSkillParams{
		Name:        params.Name,
		Category:    sqlc.SkillCategory(params.Category),
		IconUrl:     params.IconURL,
		Description: params.Description,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, apperrors.New("SKILL_EXISTS", "Skill name already exists", 409)
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to create skill", 500)
	}

	return mapSkillToDomain(&skill), nil
}

func (r *skillRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Skill, error) {
	skill, err := r.queries.GetSkillByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("skill")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get skill", 500)
	}

	return mapSkillToDomain(&skill), nil
}

func (r *skillRepository) GetByName(ctx context.Context, name string) (*entity.Skill, error) {
	skill, err := r.queries.GetSkillByName(ctx, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("skill")
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get skill by name", 500)
	}

	return mapSkillToDomain(&skill), nil
}

func (r *skillRepository) List(ctx context.Context) ([]entity.Skill, error) {
	skills, err := r.queries.ListSkills(ctx)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to list skills", 500)
	}

	result := make([]entity.Skill, len(skills))
	for i, s := range skills {
		result[i] = *mapSkillToDomain(&s)
	}

	return result, nil
}

func (r *skillRepository) ListByCategory(ctx context.Context, category entity.SkillCategory) ([]entity.Skill, error) {
	skills, err := r.queries.ListSkillsByCategory(ctx, sqlc.SkillCategory(category))
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to list skills by category", 500)
	}

	result := make([]entity.Skill, len(skills))
	for i, s := range skills {
		result[i] = *mapSkillToDomain(&s)
	}

	return result, nil
}

func (r *skillRepository) Search(ctx context.Context, query string, limit int32) ([]entity.Skill, error) {
	skills, err := r.queries.SearchSkills(ctx, sqlc.SearchSkillsParams{
		Lower: "%" + query + "%",
		Limit: limit,
	})
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to search skills", 500)
	}

	result := make([]entity.Skill, len(skills))
	for i, s := range skills {
		result[i] = *mapSkillToDomain(&s)
	}

	return result, nil
}

func (r *skillRepository) Update(ctx context.Context, id uuid.UUID, params entity.UpdateSkillParams) (*entity.Skill, error) {
	skill, err := r.queries.UpdateSkill(ctx, sqlc.UpdateSkillParams{
		ID:          id,
		Name:        params.Name,
		Category:    sqlc.SkillCategory(params.Category),
		IconUrl:     params.IconURL,
		Description: params.Description,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("skill")
		}
		if isUniqueViolation(err) {
			return nil, apperrors.New("SKILL_EXISTS", "Skill name already exists", 409)
		}
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to update skill", 500)
	}

	return mapSkillToDomain(&skill), nil
}

func (r *skillRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	err := r.queries.SoftDeleteSkill(ctx, id)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to delete skill", 500)
	}
	return nil
}

func mapSkillToDomain(s *sqlc.Skill) *entity.Skill {
	skill := &entity.Skill{
		ID:          s.ID,
		Name:        s.Name,
		Category:    entity.SkillCategory(s.Category),
		IconURL:     s.IconUrl,
		Description: s.Description,
		CreatedAt:   s.CreatedAt.Time,
		UpdatedAt:   s.UpdatedAt.Time,
	}

	if s.DeletedAt.Valid {
		skill.DeletedAt = &s.DeletedAt.Time
	}

	return skill
}
