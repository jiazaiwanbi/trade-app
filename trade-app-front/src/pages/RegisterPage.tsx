import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { register } from '../api/auth'
import { useAuthContext } from '../context/AuthContext'
import { getErrorMessage } from '../utils'

export function RegisterPage() {
  const navigate = useNavigate()
  const { onAuthSuccess } = useAuthContext()
  const [form, setForm] = useState({ email: '', password: '', nickname: '' })
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')
  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault(); setSubmitting(true); setError('')
    try { const data = await register(form); onAuthSuccess(data); navigate('/listings') } catch (err) { setError(getErrorMessage(err)) } finally { setSubmitting(false) }
  }
  return <section className="auth-page"><div><p className="eyebrow">演示版二手交易平台</p><h1>注册后即可发布闲置、下单购买。</h1><p className="subtle-text">只接入后端已存在接口，保持流程清晰、演示稳定。</p></div><form className="auth-form" onSubmit={handleSubmit}><h2>创建账号</h2><input placeholder="邮箱" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} /><input placeholder="昵称" value={form.nickname} onChange={(e) => setForm({ ...form, nickname: e.target.value })} /><input type="password" placeholder="密码" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />{error ? <div className="error-text">{error}</div> : null}<button className="primary-button" disabled={submitting} type="submit">{submitting ? '注册中...' : '注册并登录'}</button><p className="subtle-text">已有账号？<Link to="/login">去登录</Link></p></form></section>
}
