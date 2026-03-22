import { apiClient } from './client'
import type { ApiEnvelope, Category } from '../types'

export async function fetchCategories() {
  const response = await apiClient.get<ApiEnvelope<Category[]>>('/api/v1/categories')
  return response.data.data
}
