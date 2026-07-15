package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Item struct {
	UUID        uuid.UUID
	Name        string
	Price       float64
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	DeletedAt   *time.Time
	Ingredients []Ingredient
}

type ItemRepository interface {
	List(ctx context.Context, p Pagination) (PagedResult[Item], error)
	GetByUUID(ctx context.Context, id uuid.UUID) (Item, error)
	ExistsByName(ctx context.Context, name string, excludeUUID *uuid.UUID) (bool, error)
	Create(ctx context.Context, i Item) (Item, error)
	Update(ctx context.Context, i Item) (Item, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
}

type ItemIngredientRepository interface {
	SetIngredients(ctx context.Context, itemUUID uuid.UUID, ingredientUUIDs []uuid.UUID) error
	ListByItem(ctx context.Context, itemUUID uuid.UUID) ([]uuid.UUID, error)
	DeleteByItem(ctx context.Context, itemUUID uuid.UUID) error
}

type ItemIngredientService interface {
	SetIngredients(ctx context.Context, uuidItem string, uuidIngredients []string) error
	ListByItem(ctx context.Context, uuidItem string) ([]string, error)
	DeleteByItem(ctx context.Context, uuidItem string) error
}
