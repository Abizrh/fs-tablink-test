import { CaretLeft, CaretRight } from '@phosphor-icons/react'
import { PAGE_SIZES, type PageSize } from '../../domain/entities/PagedResult'

interface Props {
  page: number
  pageSize: PageSize
  totalPages: number
  totalItems: number
  onPageChange: (page: number) => void
  onPageSizeChange: (size: PageSize) => void
}

export function Pagination({ page, pageSize, totalPages, totalItems, onPageChange, onPageSizeChange }: Props) {
  return (
    <div className="flex items-center justify-between gap-4 border-t border-border px-5 py-3 text-sm text-text-muted">
      <span>{totalItems} total</span>
      <div className="flex items-center gap-1">
        <button
          className="flex h-7 w-7 items-center justify-center rounded-control text-text-muted transition-colors hover:bg-bg hover:text-text disabled:pointer-events-none disabled:opacity-30"
          disabled={page <= 1}
          onClick={() => onPageChange(page - 1)}
          aria-label="Previous page"
        >
          <CaretLeft size={15} weight="bold" />
        </button>
        <span className="px-2 tabular-nums">
          {page} / {totalPages || 1}
        </span>
        <button
          className="flex h-7 w-7 items-center justify-center rounded-control text-text-muted transition-colors hover:bg-bg hover:text-text disabled:pointer-events-none disabled:opacity-30"
          disabled={page >= totalPages}
          onClick={() => onPageChange(page + 1)}
          aria-label="Next page"
        >
          <CaretRight size={15} weight="bold" />
        </button>
      </div>
      <label className="flex items-center gap-2">
        Rows
        <select
          className="rounded-control border border-border bg-surface px-2 py-1 text-text focus:border-accent focus:outline-none"
          value={pageSize}
          onChange={(e) => onPageSizeChange(Number(e.target.value) as PageSize)}
        >
          {PAGE_SIZES.map((size) => (
            <option key={size} value={size}>
              {size}
            </option>
          ))}
        </select>
      </label>
    </div>
  )
}
