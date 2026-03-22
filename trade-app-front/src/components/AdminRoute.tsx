import { Navigate, useLocation } from 'react-router-dom'
import type { ReactNode } from 'react'
import { useAuthContext } from '../context/AuthContext'

export function AdminRoute({ children }: { children: ReactNode }) {
  const { isAuthenticated, loading, user } = useAuthContext()
  const location = useLocation()

  if (loading) return <div className="empty-state">正在验证管理员身份...</div>
  if (!isAuthenticated) return <Navigate to="/login" replace state={{ from: location.pathname }} />
  if (user?.role !== 'admin') return <Navigate to="/listings" replace />
  return <>{children}</>
}
