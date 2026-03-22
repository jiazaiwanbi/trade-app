import axios from 'axios'

export const TOKEN_KEY = 'trade_demo_token'

const rawBaseURL = import.meta.env.VITE_API_BASE_URL || '/api'
const baseURL = rawBaseURL.endsWith('/api') ? rawBaseURL.slice(0, -4) : rawBaseURL

export const apiClient = axios.create({
  baseURL,
})

apiClient.interceptors.request.use((config) => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})
