package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type IngredientType int

const (
	IngredientTypeNone   IngredientType = 0
	IngredientTypeVeggie IngredientType = 1
	IngredientTypeVegan  IngredientType = 2
)

type Status int

const (
	StatusInactive Status = 0
	StatusActive   Status = 1
)

type Ingredient struct {
	UUID        uuid.UUID
	Name        string
	CauseAlergy bool
	Type        IngredientType
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	DeletedAt   *time.Time
}

type IngredientRepository interface {
	List(ctx context.Context, p Pagination) (PagedResult[Ingredient], error)
	GetByUUID(ctx context.Context, id uuid.UUID) (Ingredient, error)
	ExistsByName(ctx context.Context, name string, excludeUUID *uuid.UUID) (bool, error)
	Create(ctx context.Context, i Ingredient) (Ingredient, error)
	Update(ctx context.Context, i Ingredient) (Ingredient, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
}
