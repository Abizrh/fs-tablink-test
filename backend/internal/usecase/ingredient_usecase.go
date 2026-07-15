package usecase

import (
	"context"

	"tablelink-fstest/backend/internal/domain"

	"github.com/google/uuid"
)

type IngredientUsecase struct {
	repo domain.IngredientRepository
}

func NewIngredientUsecase(repo domain.IngredientRepository) *IngredientUsecase {
	return &IngredientUsecase{repo: repo}
}

func (u *IngredientUsecase) List(ctx context.Context, p domain.Pagination) (domain.PagedResult[domain.Ingredient], error) {
	return u.repo.List(ctx, p)
}

func (u *IngredientUsecase) Get(ctx context.Context, id uuid.UUID) (domain.Ingredient, error) {
	return u.repo.GetByUUID(ctx, id)
}

func (u *IngredientUsecase) Create(ctx context.Context, in domain.Ingredient) (domain.Ingredient, error) {
	exists, err := u.repo.ExistsByName(ctx, in.Name, nil)
	if err != nil {
		return domain.Ingredient{}, err
	}
	if exists {
		return domain.Ingredient{}, domain.ErrDuplicateName
	}
	return u.repo.Create(ctx, in)
}

func (u *IngredientUsecase) Update(ctx context.Context, in domain.Ingredient) (domain.Ingredient, error) {
	exists, err := u.repo.ExistsByName(ctx, in.Name, &in.UUID)
	if err != nil {
		return domain.Ingredient{}, err
	}
	if exists {
		return domain.Ingredient{}, domain.ErrDuplicateName
	}
	return u.repo.Update(ctx, in)
}

func (u *IngredientUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	return u.repo.SoftDelete(ctx, id)
}
