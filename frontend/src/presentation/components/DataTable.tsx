import type { ReactNode } from 'react'
import { CircleNotch, Tray } from '@phosphor-icons/react'

interface Column<T> {
  header: string
  render: (row: T) => ReactNode
}

interface Props<T> {
  columns: Column<T>[]
  rows: T[]
  rowKey: (row: T) => string
  actions?: (row: T) => ReactNode
  loading?: boolean
}

export function DataTable<T>({ columns, rows, rowKey, actions, loading }: Props<T>) {
  return (
    <table className="w-full text-left text-sm">
      <thead>
        <tr className="border-b border-border">
          {columns.map((col) => (
            <th
              key={col.header}
              className="px-5 py-3 text-xs font-semibold uppercase tracking-wide text-text-faint"
            >
              {col.header}
            </th>
          ))}
          {actions && (
            <th className="px-5 py-3 text-xs font-semibold uppercase tracking-wide text-text-faint">
              Actions
            </th>
          )}
        </tr>
      </thead>
      <tbody>
        {loading ? (
          <tr>
            <td className="px-5 py-14 text-center text-text-faint" colSpan={columns.length + 1}>
              <div className="flex flex-col items-center gap-2">
                <CircleNotch size={20} className="animate-spin text-text-faint" />
                <span className="text-sm">Loading</span>
              </div>
            </td>
          </tr>
        ) : rows.length === 0 ? (
          <tr>
            <td className="px-5 py-14 text-center text-text-faint" colSpan={columns.length + 1}>
              <div className="flex flex-col items-center gap-2">
                <Tray size={22} className="text-text-faint" />
                <span className="text-sm">No data yet</span>
              </div>
            </td>
          </tr>
        ) : (
          rows.map((row) => (
            <tr key={rowKey(row)} className="border-b border-border last:border-0 hover:bg-bg">
              {columns.map((col) => (
                <td key={col.header} className="px-5 py-3 text-text">
                  {col.render(row)}
                </td>
              ))}
              {actions && <td className="px-5 py-3">{actions(row)}</td>}
            </tr>
          ))
        )}
      </tbody>
    </table>
  )
}
