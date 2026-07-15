import { useCallback, useEffect, useState } from 'react'
import type { Ingredient, IngredientInput } from '../../domain/entities/Ingredient'
import type { PageSize } from '../../domain/entities/PagedResult'
import { IngredientApiRepository } from '../../infrastructure/api/IngredientApiRepository'
import { createIngredientUsecases } from '../../usecases/ingredientUsecases'

const usecases = createIngredientUsecases(new IngredientApiRepository())

export function useIngredients() {
  const [items, setItems] = useState<Ingredient[]>([])
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState<PageSize>(10)
  const [totalItems, setTotalItems] = useState(0)
  const [totalPages, setTotalPages] = useState(0)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const refresh = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const result = await usecases.list(page, pageSize)
      setItems(result.items)
      setTotalItems(result.total_items)
      setTotalPages(result.total_pages)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load ingredients')
    } finally {
      setLoading(false)
    }
  }, [page, pageSize])

  useEffect(() => {
    refresh()
  }, [refresh])

  const create = async (input: IngredientInput) => {
    await usecases.create(input)
    await refresh()
  }
  const update = async (uuid: string, input: IngredientInput) => {
    await usecases.update(uuid, input)
    await refresh()
  }
  const remove = async (uuid: string) => {
    await usecases.remove(uuid)
    await refresh()
  }

  return {
    items,
    page,
    pageSize,
    totalItems,
    totalPages,
    loading,
    error,
    setPage,
    setPageSize,
    create,
    update,
    remove,
  }
}
