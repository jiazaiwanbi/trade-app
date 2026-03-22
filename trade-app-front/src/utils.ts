export function formatDate(value?: string) {
  return value ? new Date(value).toLocaleString('zh-CN') : '-'
}

export function normalizeImageUrl(value?: string) {
  if (!value) return ''

  const trimmed = value.trim()
  if (!trimmed) return ''

  if (/^(https?:)?\/\//.test(trimmed)) return trimmed
  if (/^(data:|blob:)/.test(trimmed)) return trimmed
  if (trimmed.startsWith('/')) return trimmed

  return `/${trimmed.replace(/^\.\//, '')}`
}

export function getErrorMessage(error: unknown) {
  if (typeof error === 'object' && error && 'response' in error) {
    const response = (error as { response?: { data?: { message?: string } } }).response
    return response?.data?.message || '请求失败，请稍后重试'
  }

  return '请求失败，请稍后重试'
}
