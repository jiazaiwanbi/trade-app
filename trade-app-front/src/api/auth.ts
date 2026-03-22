import { apiClient, TOKEN_KEY } from './client'
import type { ApiEnvelope, AuthData, User } from '../types'

export async function register(payload: { email: string; password: string; nickname: string }) {
  const response = await apiClient.post<ApiEnvelope<AuthData>>('/api/v1/auth/register', payload)
  return response.data.data
}

export async function login(payload: { email: string; password: string }) {
  const response = await apiClient.post<ApiEnvelope<AuthData>>('/api/v1/auth/login', payload)
  return response.data.data
}

export async function getMe() {
  const response = await apiClient.get<ApiEnvelope<User>>('/api/v1/users/me')
  return response.data.data
}

export async function updateMe(payload: { nickname?: string; bio?: string }) {
  const response = await apiClient.patch<ApiEnvelope<User>>('/api/v1/users/me', payload)
  return response.data.data
}

export function saveToken(token: string) { localStorage.setItem(TOKEN_KEY, token) }
export function clearToken() { localStorage.removeItem(TOKEN_KEY) }
export function getToken() { return localStorage.getItem(TOKEN_KEY) }
