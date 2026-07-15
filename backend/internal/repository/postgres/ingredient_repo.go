package postgres

import (
	"context"
	"errors"

	"tablelink-fstest/backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type IngredientRepo struct {
	db *pgxpool.Pool
}

func NewIngredientRepo(db *pgxpool.Pool) *IngredientRepo {
	return &IngredientRepo{db: db}
}

func scanIngredient(row pgx.CollectableRow) (domain.Ingredient, error) {
	var i domain.Ingredient
	err := row.Scan(&i.UUID, &i.Name, &i.CauseAlergy, &i.Type, &i.Status, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

func (r *IngredientRepo) List(ctx context.Context, p domain.Pagination) (domain.PagedResult[domain.Ingredient], error) {
	var total int64
	if err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM tm_ingredient WHERE deleted_at IS NULL`,
	).Scan(&total); err != nil {
		return domain.PagedResult[domain.Ingredient]{}, err
	}

	rows, err := r.db.Query(ctx,
		`SELECT uuid, name, cause_alergy, type, status, created_at, updated_at, deleted_at
		 FROM tm_ingredient
		 WHERE deleted_at IS NULL
		 ORDER BY created_at DESC
		 LIMIT $1 OFFSET $2`,
		p.PageSize, p.Offset(),
	)
	if err != nil {
		return domain.PagedResult[domain.Ingredient]{}, err
	}
	items, err := pgx.CollectRows(rows, scanIngredient)
	if err != nil {
		return domain.PagedResult[domain.Ingredient]{}, err
	}

	totalPages := int(total) / p.PageSize
	if int(total)%p.PageSize != 0 {
		totalPages++
	}

	return domain.PagedResult[domain.Ingredient]{
		Data:       items,
		Page:       p.Page,
		PageSize:   p.PageSize,
		TotalItems: total,
		TotalPages: totalPages,
	}, nil
}

func (r *IngredientRepo) GetByUUID(ctx context.Context, id uuid.UUID) (domain.Ingredient, error) {
	rows, err := r.db.Query(ctx,
		`SELECT uuid, name, cause_alergy, type, status, created_at, updated_at, deleted_at
		 FROM tm_ingredient WHERE uuid = $1 AND deleted_at IS NULL`,
		id,
	)
	if err != nil {
		return domain.Ingredient{}, err
	}
	i, err := pgx.CollectExactlyOneRow(rows, scanIngredient)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Ingredient{}, domain.ErrNotFound
	}
	return i, err
}

func (r *IngredientRepo) ExistsByName(ctx context.Context, name string, excludeUUID *uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS(
			SELECT 1 FROM tm_ingredient
			WHERE lower(name) = lower($1) AND deleted_at IS NULL
			AND ($2::uuid IS NULL OR uuid != $2)
		 )`,
		name, excludeUUID,
	).Scan(&exists)
	return exists, err
}

func (r *IngredientRepo) Create(ctx context.Context, i domain.Ingredient) (domain.Ingredient, error) {
	i.UUID = uuid.New()
	err := r.db.QueryRow(ctx,
		`INSERT INTO tm_ingredient (uuid, name, cause_alergy, type, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, now())
		 RETURNING uuid, name, cause_alergy, type, status, created_at, updated_at, deleted_at`,
		i.UUID, i.Name, i.CauseAlergy, i.Type, i.Status,
	).Scan(&i.UUID, &i.Name, &i.CauseAlergy, &i.Type, &i.Status, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

func (r *IngredientRepo) Update(ctx context.Context, i domain.Ingredient) (domain.Ingredient, error) {
	rows, err := r.db.Query(ctx,
		`UPDATE tm_ingredient
		 SET name = $2, cause_alergy = $3, type = $4, status = $5, updated_at = now()
		 WHERE uuid = $1 AND deleted_at IS NULL
		 RETURNING uuid, name, cause_alergy, type, status, created_at, updated_at, deleted_at`,
		i.UUID, i.Name, i.CauseAlergy, i.Type, i.Status,
	)
	if err != nil {
		return domain.Ingredient{}, err
	}
	updated, err := pgx.CollectExactlyOneRow(rows, scanIngredient)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Ingredient{}, domain.ErrNotFound
	}
	return updated, err
}

func (r *IngredientRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE tm_ingredient SET deleted_at = now() WHERE uuid = $1 AND deleted_at IS NULL`,
		id,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
