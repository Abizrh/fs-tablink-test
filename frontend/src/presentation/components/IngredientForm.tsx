import { useState } from 'react'
import { X } from '@phosphor-icons/react'
import type { Ingredient, IngredientInput } from '../../domain/entities/Ingredient'
import { IngredientTypeLabel, StatusLabel } from '../../domain/entities/Ingredient'

interface Props {
  initial?: Ingredient
  onSubmit: (input: IngredientInput) => Promise<void>
  onCancel: () => void
}

export function IngredientForm({ initial, onSubmit, onCancel }: Props) {
  const [name, setName] = useState(initial?.name ?? '')
  const [causeAlergy, setCauseAlergy] = useState(initial?.cause_alergy ?? false)
  const [type, setType] = useState(initial?.type ?? 0)
  const [status, setStatus] = useState(initial?.status ?? 1)
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      await onSubmit({ name, cause_alergy: causeAlergy, type, status })
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save ingredient')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="fixed inset-0 z-10 flex items-center justify-center bg-black/40 backdrop-blur-sm px-4">
      <form
        onSubmit={handleSubmit}
        className="w-full max-w-sm space-y-5 rounded-xl border border-border bg-surface-raised p-6 shadow-2xl"
      >
        <div className="flex items-center justify-between">
          <h2 className="text-base font-semibold">{initial ? 'Edit ingredient' : 'New ingredient'}</h2>
          <button
            type="button"
            onClick={onCancel}
            className="flex h-7 w-7 items-center justify-center rounded-control text-text-muted hover:bg-bg hover:text-text"
            aria-label="Close"
          >
            <X size={16} />
          </button>
        </div>

        <label className="block text-sm">
          <span className="mb-1.5 block text-xs font-medium uppercase tracking-wide text-text-faint">Name</span>
          <input
            className="w-full rounded-control border border-border bg-surface px-3 py-2 text-sm text-text placeholder:text-text-faint focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent-soft"
            value={name}
            onChange={(e) => setName(e.target.value)}
            required
          />
        </label>

        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            className="h-4 w-4 accent-accent"
            checked={causeAlergy}
            onChange={(e) => setCauseAlergy(e.target.checked)}
          />
          Causes allergy
        </label>

        <label className="block text-sm">
          <span className="mb-1.5 block text-xs font-medium uppercase tracking-wide text-text-faint">Type</span>
          <select
            className="w-full rounded-control border border-border bg-surface px-3 py-2 text-sm text-text focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent-soft"
            value={type}
            onChange={(e) => setType(Number(e.target.value))}
          >
            {Object.entries(IngredientTypeLabel).map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
        </label>

        <label className="block text-sm">
          <span className="mb-1.5 block text-xs font-medium uppercase tracking-wide text-text-faint">Status</span>
          <select
            className="w-full rounded-control border border-border bg-surface px-3 py-2 text-sm text-text focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent-soft"
            value={status}
            onChange={(e) => setStatus(Number(e.target.value))}
          >
            {Object.entries(StatusLabel).map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
        </label>

        {error && <p className="text-sm text-danger">{error}</p>}

        <div className="flex justify-end gap-2 pt-1">
          <button
            type="button"
            className="rounded-control border border-border px-3.5 py-2 text-sm font-medium text-text-muted hover:bg-bg"
            onClick={onCancel}
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={submitting}
            className="rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-white transition-colors hover:bg-accent-hover disabled:opacity-50"
          >
            {submitting ? 'Saving' : 'Save'}
          </button>
        </div>
      </form>
    </div>
  )
}
