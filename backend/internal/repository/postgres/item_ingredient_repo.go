package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ItemIngredientRepo struct {
	db *pgxpool.Pool
}

func NewItemIngredientRepo(db *pgxpool.Pool) *ItemIngredientRepo {
	return &ItemIngredientRepo{db: db}
}

func (r *ItemIngredientRepo) SetIngredients(ctx context.Context, itemUUID uuid.UUID, ingredientUUIDs []uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM tm_item_ingredient WHERE uuid_item = $1`, itemUUID); err != nil {
		return err
	}

	if len(ingredientUUIDs) > 0 {
		batch := &pgx.Batch{}
		for _, ingredientUUID := range ingredientUUIDs {
			batch.Queue(`INSERT INTO tm_item_ingredient (uuid_item, uuid_ingredient) VALUES ($1, $2)`, itemUUID, ingredientUUID)
		}
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *ItemIngredientRepo) ListByItem(ctx context.Context, itemUUID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.Query(ctx, `SELECT uuid_ingredient FROM tm_item_ingredient WHERE uuid_item = $1`, itemUUID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

func (r *ItemIngredientRepo) DeleteByItem(ctx context.Context, itemUUID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM tm_item_ingredient WHERE uuid_item = $1`, itemUUID)
	return err
}
