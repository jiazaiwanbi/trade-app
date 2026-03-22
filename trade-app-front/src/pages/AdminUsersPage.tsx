import { useEffect, useState } from 'react'
import { fetchAdminUsers, updateAdminUser } from '../api/admin'
import type { UsersPageData, User } from '../types'
import { getErrorMessage } from '../utils'

export function AdminUsersPage() {
  const [data, setData] = useState<UsersPageData>({ page: 1, page_size: 20, total: 0, items: [] })
  const [error, setError] = useState('')

  const load = () => { fetchAdminUsers().then(setData).catch((err) => setError(getErrorMessage(err))) }
  useEffect(() => { load() }, [])
  const handleToggle = async (user: User) => { await updateAdminUser(user.id, { status: user.status === 'disabled' ? 'active' : 'disabled' }); load() }

  return <section><div className="section-heading"><p className="eyebrow">管理员</p><h1>用户管理</h1></div>{error ? <div className="error-text">{error}</div> : null}<div className="order-list">{data.items.map((user) => <article className="order-row" key={user.id}><div><h3>{user.nickname}</h3><p>{user.email}</p></div><div><p>角色：{user.role || 'user'}</p><p>状态：{user.status || 'active'}</p></div><div className="order-actions"><button className="ghost-button" onClick={() => handleToggle(user)}>{user.status === 'disabled' ? '恢复用户' : '禁用用户'}</button></div></article>)}</div></section>
}
