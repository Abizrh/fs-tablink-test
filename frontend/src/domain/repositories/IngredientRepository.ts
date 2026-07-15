import type { Ingredient, IngredientInput } from '../entities/Ingredient'
import type { PagedResult, PageSize } from '../entities/PagedResult'

export interface IngredientRepository {
  list(page: number, pageSize: PageSize): Promise<PagedResult<Ingredient>>
  create(input: IngredientInput): Promise<Ingredient>
  update(uuid: string, input: IngredientInput): Promise<Ingredient>
  remove(uuid: string): Promise<void>
}
