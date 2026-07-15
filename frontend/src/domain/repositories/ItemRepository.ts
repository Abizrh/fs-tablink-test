import type { Item, ItemInput } from '../entities/Item'
import type { PagedResult, PageSize } from '../entities/PagedResult'

export interface ItemRepository {
  list(page: number, pageSize: PageSize): Promise<PagedResult<Item>>
  create(input: ItemInput): Promise<Item>
  update(uuid: string, input: ItemInput): Promise<Item>
  remove(uuid: string): Promise<void>
}
