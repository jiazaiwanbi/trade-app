import { apiClient } from './client'
import type { ApiEnvelope, Order, OrdersPageData } from '../types'

export async function createOrder(listingId: number) {
  const response = await apiClient.post<ApiEnvelope<Order>>('/api/v1/orders', { listing_id: listingId })
  return response.data.data
}

export async function fetchMyOrders(page = 1, pageSize = 20) {
  const response = await apiClient.get<ApiEnvelope<OrdersPageData>>('/api/v1/users/me/orders', { params: { page, page_size: pageSize } })
  return response.data.data
}

export async function cancelOrder(id: number) { return (await apiClient.post<ApiEnvelope<Order>>(`/api/v1/orders/${id}/cancel`)).data.data }
export async function payOrder(id: number) { return (await apiClient.post<ApiEnvelope<Order>>(`/api/v1/orders/${id}/pay`)).data.data }
export async function shipOrder(id: number) { return (await apiClient.post<ApiEnvelope<Order>>(`/api/v1/orders/${id}/ship`)).data.data }
export async function receiveOrder(id: number) { return (await apiClient.post<ApiEnvelope<Order>>(`/api/v1/orders/${id}/receive`)).data.data }
