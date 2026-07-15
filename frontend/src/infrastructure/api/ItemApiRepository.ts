import type { Item, ItemInput } from '../../domain/entities/Item'
import type { PagedResult, PageSize } from '../../domain/entities/PagedResult'
import type { ItemRepository } from '../../domain/repositories/ItemRepository'
import { apiFetch } from './httpClient'

export class ItemApiRepository implements ItemRepository {
  list(page: number, pageSize: PageSize): Promise<PagedResult<Item>> {
    return apiFetch(`/items?page=${page}&page_size=${pageSize}`)
  }

  create(input: ItemInput): Promise<Item> {
    return apiFetch('/items', { method: 'POST', body: JSON.stringify(input) })
  }

  update(uuid: string, input: ItemInput): Promise<Item> {
    return apiFetch(`/items/${uuid}`, { method: 'PUT', body: JSON.stringify(input) })
  }

  remove(uuid: string): Promise<void> {
    return apiFetch(`/items/${uuid}`, { method: 'DELETE' })
  }
}
