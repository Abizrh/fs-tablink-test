import { useState } from 'react'
import { PencilSimple, Plus, TrashSimple } from '@phosphor-icons/react'
import type { Item } from '../../domain/entities/Item'
import { StatusLabel } from '../../domain/entities/Ingredient'
import { DataTable } from '../components/DataTable'
import { Pagination } from '../components/Pagination'
import { ItemForm } from '../components/ItemForm'
import { useItems } from '../hooks/useItems'

const currency = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 })

export function ItemPage() {
  const { items, page, pageSize, totalItems, totalPages, loading, error, setPage, setPageSize, create, update, remove } = useItems()
  const [editing, setEditing] = useState<Item | 'new' | null>(null)

  const handleDelete = async (item: Item) => {
    if (!confirm(`Delete "${item.name}"?`)) return
    await remove(item.uuid)
  }

  return (
    <div className="space-y-5">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-lg font-semibold tracking-tight">Items</h1>
          <p className="text-sm text-text-muted">Menu items built from ingredients</p>
        </div>
        <button
          className="flex items-center gap-1.5 rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-white transition-colors hover:bg-accent-hover"
          onClick={() => setEditing('new')}
        >
          <Plus size={15} weight="bold" />
          New item
        </button>
      </div>

      {error && <p className="text-sm text-danger">{error}</p>}

      <div className="overflow-hidden rounded-xl border border-border bg-surface">
        <DataTable
          rows={items}
          rowKey={(i) => i.uuid}
          loading={loading}
          columns={[
            { header: 'Name', render: (i) => <span className="font-medium">{i.name}</span> },
            { header: 'Price', render: (i) => <span className="tabular-nums">{currency.format(i.price)}</span> },
            {
              header: 'Status',
              render: (i) =>
                i.status === 1 ? (
                  <span className="rounded-full bg-accent-soft px-2 py-0.5 text-xs font-medium text-accent">Active</span>
                ) : (
                  <span className="rounded-full bg-bg px-2 py-0.5 text-xs font-medium text-text-faint">
                    {StatusLabel[i.status]}
                  </span>
                ),
            },
          ]}
          actions={(i) => (
            <div className="flex gap-1">
              <button
                className="flex h-7 w-7 items-center justify-center rounded-control text-text-muted hover:bg-bg hover:text-text"
                onClick={() => setEditing(i)}
                aria-label={`Edit ${i.name}`}
              >
                <PencilSimple size={15} />
              </button>
              <button
                className="flex h-7 w-7 items-center justify-center rounded-control text-text-muted hover:bg-danger-soft hover:text-danger"
                onClick={() => handleDelete(i)}
                aria-label={`Delete ${i.name}`}
              >
                <TrashSimple size={15} />
              </button>
            </div>
          )}
        />
        <Pagination
          page={page}
          pageSize={pageSize}
          totalItems={totalItems}
          totalPages={totalPages}
          onPageChange={setPage}
          onPageSizeChange={(size) => {
            setPageSize(size)
            setPage(1)
          }}
        />
      </div>

      {editing && (
        <ItemForm
          initial={editing === 'new' ? undefined : editing}
          onCancel={() => setEditing(null)}
          onSubmit={async (input) => {
            if (editing === 'new') await create(input)
            else await update(editing.uuid, input)
            setEditing(null)
          }}
        />
      )}
    </div>
  )
}
