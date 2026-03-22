import { apiClient } from './client'
import type { ApiEnvelope, Dispute, DisputeMessage, DisputesPageData } from '../types'

export async function createDispute(orderId: number, content: string) {
  const response = await apiClient.post<ApiEnvelope<Dispute>>(`/api/v1/orders/${orderId}/disputes`, { content })
  return response.data.data
}

export async function fetchMyDisputes(page = 1, pageSize = 20) {
  const response = await apiClient.get<ApiEnvelope<DisputesPageData>>('/api/v1/users/me/disputes', { params: { page, page_size: pageSize } })
  return response.data.data
}

export async function fetchDisputeDetail(id: string) {
  const response = await apiClient.get<ApiEnvelope<Dispute>>(`/api/v1/disputes/${id}`)
  return response.data.data
}

export async function createDisputeMessage(id: number, content: string) {
  const response = await apiClient.post<ApiEnvelope<DisputeMessage>>(`/api/v1/disputes/${id}/messages`, { content })
  return response.data.data
}
