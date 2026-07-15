import type { Ingredient } from './Ingredient'

export interface Item {
  uuid: string
  name: string
  price: number
  status: number
  ingredients: Ingredient[]
}

export interface ItemInput {
  name: string
  price: number
  status: number
  ingredients: string[]
}
