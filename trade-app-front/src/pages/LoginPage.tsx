import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { login } from '../api/auth'
import { useAuthContext } from '../context/AuthContext'
import { getErrorMessage } from '../utils'

export function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const from = (location.state as { from?: string } | null)?.from || '/listings'
  const { onAuthSuccess } = useAuthContext()
  const [form, setForm] = useState({ email: '', password: '' })
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')
  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault(); setSubmitting(true); setError('')
    try { const data = await login(form); onAuthSuccess(data); navigate(from, { replace: true }) } catch (err) { setError(getErrorMessage(err)) } finally { setSubmitting(false) }
  }
  return <section className="auth-page"><div><p className="eyebrow">欢迎回来</p><h1>登录后继续浏览商品、发布闲置、管理订单。</h1><p className="subtle-text">JWT token 会保存在 localStorage，后续请求自动带上认证。</p></div><form className="auth-form" onSubmit={handleSubmit}><h2>登录账号</h2><input placeholder="邮箱" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} /><input type="password" placeholder="密码" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />{error ? <div className="error-text">{error}</div> : null}<button className="primary-button" disabled={submitting} type="submit">{submitting ? '登录中...' : '立即登录'}</button><p className="subtle-text">还没有账号？<Link to="/register">去注册</Link></p></form></section>
}
