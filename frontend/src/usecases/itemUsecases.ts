import type { Item, ItemInput } from '../domain/entities/Item'
import type { PagedResult, PageSize } from '../domain/entities/PagedResult'
import type { ItemRepository } from '../domain/repositories/ItemRepository'
import { ValidationError } from './ingredientUsecases'

function validate(input: ItemInput) {
  if (!input.name.trim()) throw new ValidationError('Name is required')
  if (!input.price || input.price <= 0) throw new ValidationError('Price is required')
  if (input.ingredients.length === 0) throw new ValidationError('At least one ingredient is required')
}

export function createItemUsecases(repo: ItemRepository) {
  return {
    list: (page: number, pageSize: PageSize): Promise<PagedResult<Item>> => repo.list(page, pageSize),
    create: (input: ItemInput): Promise<Item> => {
      validate(input)
      return repo.create(input)
    },
    update: (uuid: string, input: ItemInput): Promise<Item> => {
      validate(input)
      return repo.update(uuid, input)
    },
    remove: (uuid: string): Promise<void> => repo.remove(uuid),
  }
}
