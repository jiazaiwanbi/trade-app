import { apiClient } from './client'
import type { ApiEnvelope, Dispute, DisputesPageData, Listing, ListingsPageData, User, UsersPageData } from '../types'

export async function fetchAdminUsers(page = 1, pageSize = 20) {
  const response = await apiClient.get<ApiEnvelope<UsersPageData>>('/api/v1/admin/users', { params: { page, page_size: pageSize } })
  return response.data.data
}

export async function updateAdminUser(id: number, payload: Partial<{ status: 'active' | 'disabled'; role: 'user' | 'admin' }>) {
  const response = await apiClient.patch<ApiEnvelope<User>>(`/api/v1/admin/users/${id}`, payload)
  return response.data.data
}

export async function fetchAdminListings(page = 1, pageSize = 20) {
  const response = await apiClient.get<ApiEnvelope<ListingsPageData>>('/api/v1/admin/listings', { params: { page, page_size: pageSize } })
  return response.data.data
}

export async function approveAdminListing(id: number) {
  const response = await apiClient.post<ApiEnvelope<Listing>>(`/api/v1/admin/listings/${id}/approve`)
  return response.data.data
}

export async function rejectAdminListing(id: number, reason: string) {
  const response = await apiClient.post<ApiEnvelope<Listing>>(`/api/v1/admin/listings/${id}/reject`, { reason })
  return response.data.data
}

export async function fetchAdminDisputes(page = 1, pageSize = 20) {
  const response = await apiClient.get<ApiEnvelope<DisputesPageData>>('/api/v1/admin/disputes', { params: { page, page_size: pageSize } })
  return response.data.data
}

export async function resolveAdminDispute(id: number, payload: { winner: 'buyer' | 'seller'; resolution: 'direct_refund' | 'return_and_refund' | 'invalid' }) {
  const response = await apiClient.post<ApiEnvelope<Dispute>>(`/api/v1/admin/disputes/${id}/resolve`, payload)
  return response.data.data
}
