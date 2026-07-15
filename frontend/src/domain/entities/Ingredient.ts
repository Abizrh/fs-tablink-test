export const IngredientType = {
  None: 0,
  Veggie: 1,
  Vegan: 2,
} as const

export const IngredientTypeLabel: Record<number, string> = {
  0: 'None',
  1: 'Veggie',
  2: 'Vegan',
}

export const Status = {
  Inactive: 0,
  Active: 1,
} as const

export const StatusLabel: Record<number, string> = {
  0: 'Inactive',
  1: 'Active',
}

export interface Ingredient {
  uuid: string
  name: string
  cause_alergy: boolean
  type: number
  status: number
}

export type IngredientInput = Omit<Ingredient, 'uuid'>
