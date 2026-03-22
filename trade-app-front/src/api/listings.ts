import { apiClient } from './client'
import type { ApiEnvelope, Listing, ListingsPageData, ListingStatus } from '../types'

export async function fetchListings(params: { keyword?: string; category_id?: number; page?: number; page_size?: number }) {
  const response = await apiClient.get<ApiEnvelope<ListingsPageData>>('/api/v1/listings', { params })
  return response.data.data
}

export async function fetchListingDetail(id: string) {
  const response = await apiClient.get<ApiEnvelope<Listing>>(`/api/v1/listings/${id}`)
  return response.data.data
}

export async function createListing(payload: { category_id?: number; title: string; description: string; price_cents: number; image_urls: string[]; status: ListingStatus }) {
  const response = await apiClient.post<ApiEnvelope<Listing>>('/api/v1/listings', payload)
  return response.data.data
}

export async function updateListing(id: number, payload: Partial<{ category_id: number; title: string; description: string; price_cents: number; image_urls: string[]; status: ListingStatus; reject_reason: string }>) {
  const response = await apiClient.patch<ApiEnvelope<Listing>>(`/api/v1/listings/${id}`, payload)
  return response.data.data
}

export async function fetchMyListings(page = 1, pageSize = 20) {
  const response = await apiClient.get<ApiEnvelope<ListingsPageData>>('/api/v1/users/me/listings', { params: { page, page_size: pageSize } })
  return response.data.data
}
