import type { Ingredient, IngredientInput } from '../domain/entities/Ingredient'
import type { PagedResult, PageSize } from '../domain/entities/PagedResult'
import type { IngredientRepository } from '../domain/repositories/IngredientRepository'

export class ValidationError extends Error {}

function validate(input: IngredientInput) {
  if (!input.name.trim()) throw new ValidationError('Name is required')
}

export function createIngredientUsecases(repo: IngredientRepository) {
  return {
    list: (page: number, pageSize: PageSize): Promise<PagedResult<Ingredient>> => repo.list(page, pageSize),
    create: (input: IngredientInput): Promise<Ingredient> => {
      validate(input)
      return repo.create(input)
    },
    update: (uuid: string, input: IngredientInput): Promise<Ingredient> => {
      validate(input)
      return repo.update(uuid, input)
    },
    remove: (uuid: string): Promise<void> => repo.remove(uuid),
  }
}
