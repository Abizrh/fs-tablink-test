package usecase

import (
	"context"

	"tablelink-fstest/backend/internal/domain"

	"github.com/google/uuid"
)

type ItemUsecase struct {
	repo          domain.ItemRepository
	ingredientSvc domain.ItemIngredientService
	ingredientQry domain.IngredientRepository
}

func NewItemUsecase(repo domain.ItemRepository, ingredientSvc domain.ItemIngredientService, ingredientQry domain.IngredientRepository) *ItemUsecase {
	return &ItemUsecase{repo: repo, ingredientSvc: ingredientSvc, ingredientQry: ingredientQry}
}

func (u *ItemUsecase) List(ctx context.Context, p domain.Pagination) (domain.PagedResult[domain.Item], error) {
	return u.repo.List(ctx, p)
}

func (u *ItemUsecase) Get(ctx context.Context, id uuid.UUID) (domain.Item, error) {
	item, err := u.repo.GetByUUID(ctx, id)
	if err != nil {
		return domain.Item{}, err
	}
	item.Ingredients, err = u.loadIngredients(ctx, id)
	return item, err
}

func (u *ItemUsecase) Create(ctx context.Context, in domain.Item, ingredientUUIDs []uuid.UUID) (domain.Item, error) {
	exists, err := u.repo.ExistsByName(ctx, in.Name, nil)
	if err != nil {
		return domain.Item{}, err
	}
	if exists {
		return domain.Item{}, domain.ErrDuplicateName
	}

	created, err := u.repo.Create(ctx, in)
	if err != nil {
		return domain.Item{}, err
	}

	if err := u.ingredientSvc.SetIngredients(ctx, created.UUID.String(), uuidsToStrings(ingredientUUIDs)); err != nil {
		return domain.Item{}, err
	}

	created.Ingredients, err = u.loadIngredients(ctx, created.UUID)
	return created, err
}

func (u *ItemUsecase) Update(ctx context.Context, in domain.Item, ingredientUUIDs []uuid.UUID) (domain.Item, error) {
	exists, err := u.repo.ExistsByName(ctx, in.Name, &in.UUID)
	if err != nil {
		return domain.Item{}, err
	}
	if exists {
		return domain.Item{}, domain.ErrDuplicateName
	}

	updated, err := u.repo.Update(ctx, in)
	if err != nil {
		return domain.Item{}, err
	}

	if err := u.ingredientSvc.SetIngredients(ctx, updated.UUID.String(), uuidsToStrings(ingredientUUIDs)); err != nil {
		return domain.Item{}, err
	}

	updated.Ingredients, err = u.loadIngredients(ctx, updated.UUID)
	return updated, err
}

func (u *ItemUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	if err := u.repo.SoftDelete(ctx, id); err != nil {
		return err
	}
	return u.ingredientSvc.DeleteByItem(ctx, id.String())
}

func (u *ItemUsecase) loadIngredients(ctx context.Context, itemUUID uuid.UUID) ([]domain.Ingredient, error) {
	ids, err := u.ingredientSvc.ListByItem(ctx, itemUUID.String())
	if err != nil {
		return nil, err
	}
	ingredients := make([]domain.Ingredient, 0, len(ids))
	for _, raw := range ids {
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, err
		}
		ingredient, err := u.ingredientQry.GetByUUID(ctx, id)
		if err != nil {
			return nil, err
		}
		ingredients = append(ingredients, ingredient)
	}
	return ingredients, nil
}

func uuidsToStrings(ids []uuid.UUID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}
