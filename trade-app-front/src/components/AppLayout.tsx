import { Link, NavLink, Outlet } from 'react-router-dom'
import { useAuthContext } from '../context/AuthContext'

export function AppLayout() {
  const { user, logout } = useAuthContext()
  const isAdmin = user?.role === 'admin'

  return (
    <div className="app-shell">
      <header className="topbar">
        <Link className="brand" to={isAdmin ? '/admin/listings' : '/listings'}>校园转转</Link>
        <nav className="nav-links">
          {isAdmin ? (
            <>
              <NavLink to="/admin/listings">商品审核</NavLink>
              <NavLink to="/admin/users">用户管理</NavLink>
              <NavLink to="/admin/disputes">判决单</NavLink>
            </>
          ) : (
            <>
              <NavLink to="/listings">逛商品</NavLink>
              <NavLink to="/sell">发布商品</NavLink>
              <NavLink to="/my-listings">我的商品</NavLink>
              <NavLink to="/my-orders">我的订单</NavLink>
              <NavLink to="/my-disputes">我的争议</NavLink>
            </>
          )}
        </nav>
        <div className="nav-actions">
          {user ? (
            <>
              <span className="user-pill">{user.nickname || user.email}</span>
              <button className="ghost-button" onClick={logout}>退出登录</button>
            </>
          ) : (
            <>
              <Link className="ghost-link" to="/login">登录</Link>
              <Link className="primary-link" to="/register">注册</Link>
            </>
          )}
        </div>
      </header>
      <main className="page-shell"><Outlet /></main>
    </div>
  )
}
