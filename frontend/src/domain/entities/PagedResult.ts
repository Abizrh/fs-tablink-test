export interface PagedResult<T> {
  items: T[]
  page: number
  page_size: number
  total_items: number
  total_pages: number
}

export const PAGE_SIZES = [10, 20, 50] as const
export type PageSize = (typeof PAGE_SIZES)[number]
