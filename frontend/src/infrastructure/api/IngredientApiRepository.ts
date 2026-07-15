import type { Ingredient, IngredientInput } from '../../domain/entities/Ingredient'
import type { PagedResult, PageSize } from '../../domain/entities/PagedResult'
import type { IngredientRepository } from '../../domain/repositories/IngredientRepository'
import { apiFetch } from './httpClient'

export class IngredientApiRepository implements IngredientRepository {
  list(page: number, pageSize: PageSize): Promise<PagedResult<Ingredient>> {
    return apiFetch(`/ingredients?page=${page}&page_size=${pageSize}`)
  }

  create(input: IngredientInput): Promise<Ingredient> {
    return apiFetch('/ingredients', { method: 'POST', body: JSON.stringify(input) })
  }

  update(uuid: string, input: IngredientInput): Promise<Ingredient> {
    return apiFetch(`/ingredients/${uuid}`, { method: 'PUT', body: JSON.stringify(input) })
  }

  remove(uuid: string): Promise<void> {
    return apiFetch(`/ingredients/${uuid}`, { method: 'DELETE' })
  }
}
