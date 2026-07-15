package postgres

import (
	"context"
	"errors"

	"tablelink-fstest/backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ItemRepo struct {
	db *pgxpool.Pool
}

func NewItemRepo(db *pgxpool.Pool) *ItemRepo {
	return &ItemRepo{db: db}
}

func scanItem(row pgx.CollectableRow) (domain.Item, error) {
	var i domain.Item
	err := row.Scan(&i.UUID, &i.Name, &i.Price, &i.Status, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

func (r *ItemRepo) List(ctx context.Context, p domain.Pagination) (domain.PagedResult[domain.Item], error) {
	var total int64
	if err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM tm_item WHERE deleted_at IS NULL`,
	).Scan(&total); err != nil {
		return domain.PagedResult[domain.Item]{}, err
	}

	rows, err := r.db.Query(ctx,
		`SELECT uuid, name, price, status, created_at, updated_at, deleted_at
		 FROM tm_item
		 WHERE deleted_at IS NULL
		 ORDER BY created_at DESC
		 LIMIT $1 OFFSET $2`,
		p.PageSize, p.Offset(),
	)
	if err != nil {
		return domain.PagedResult[domain.Item]{}, err
	}
	items, err := pgx.CollectRows(rows, scanItem)
	if err != nil {
		return domain.PagedResult[domain.Item]{}, err
	}

	totalPages := int(total) / p.PageSize
	if int(total)%p.PageSize != 0 {
		totalPages++
	}

	return domain.PagedResult[domain.Item]{
		Data:       items,
		Page:       p.Page,
		PageSize:   p.PageSize,
		TotalItems: total,
		TotalPages: totalPages,
	}, nil
}

func (r *ItemRepo) GetByUUID(ctx context.Context, id uuid.UUID) (domain.Item, error) {
	rows, err := r.db.Query(ctx,
		`SELECT uuid, name, price, status, created_at, updated_at, deleted_at
		 FROM tm_item WHERE uuid = $1 AND deleted_at IS NULL`,
		id,
	)
	if err != nil {
		return domain.Item{}, err
	}
	i, err := pgx.CollectExactlyOneRow(rows, scanItem)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Item{}, domain.ErrNotFound
	}
	return i, err
}

func (r *ItemRepo) ExistsByName(ctx context.Context, name string, excludeUUID *uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS(
			SELECT 1 FROM tm_item
			WHERE lower(name) = lower($1) AND deleted_at IS NULL
			AND ($2::uuid IS NULL OR uuid != $2)
		 )`,
		name, excludeUUID,
	).Scan(&exists)
	return exists, err
}

func (r *ItemRepo) Create(ctx context.Context, i domain.Item) (domain.Item, error) {
	i.UUID = uuid.New()
	err := r.db.QueryRow(ctx,
		`INSERT INTO tm_item (uuid, name, price, status, created_at)
		 VALUES ($1, $2, $3, $4, now())
		 RETURNING uuid, name, price, status, created_at, updated_at, deleted_at`,
		i.UUID, i.Name, i.Price, i.Status,
	).Scan(&i.UUID, &i.Name, &i.Price, &i.Status, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

func (r *ItemRepo) Update(ctx context.Context, i domain.Item) (domain.Item, error) {
	rows, err := r.db.Query(ctx,
		`UPDATE tm_item
		 SET name = $2, price = $3, status = $4, updated_at = now()
		 WHERE uuid = $1 AND deleted_at IS NULL
		 RETURNING uuid, name, price, status, created_at, updated_at, deleted_at`,
		i.UUID, i.Name, i.Price, i.Status,
	)
	if err != nil {
		return domain.Item{}, err
	}
	updated, err := pgx.CollectExactlyOneRow(rows, scanItem)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Item{}, domain.ErrNotFound
	}
	return updated, err
}

func (r *ItemRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE tm_item SET deleted_at = now() WHERE uuid = $1 AND deleted_at IS NULL`,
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
