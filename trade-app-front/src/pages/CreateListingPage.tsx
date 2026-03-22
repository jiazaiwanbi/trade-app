import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { fetchCategories } from '../api/categories'
import { createListing, updateListing } from '../api/listings'
import type { Category } from '../types'
import { getErrorMessage, normalizeImageUrl } from '../utils'

export function CreateListingPage() {
  const navigate = useNavigate()
  const [categories, setCategories] = useState<Category[]>([])
  const [form, setForm] = useState({
    title: '',
    description: '',
    price_cents: '0',
    category_id: '',
    image_urls: '',
  })
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    fetchCategories().then(setCategories).catch(() => undefined)
  }, [])

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    setSubmitting(true)
    setError('')
    try {
      const created = await createListing({
        title: form.title,
        description: form.description,
        price_cents: Math.round(Number(form.price_cents) * 100),
        category_id: form.category_id ? Number(form.category_id) : undefined,
        image_urls: form.image_urls
          .split('\n')
          .map((item) => normalizeImageUrl(item))
          .filter(Boolean),
        status: 'published',
      })

      const finalListing = created.status === 'published' ? created : await updateListing(created.id, { status: 'published' })
      navigate(`/listings/${finalListing.id}`)
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <section className="form-page">
      <div>
        <p className="eyebrow">发布闲置</p>
        <h1>商品发布。</h1>
        <p className="subtle-text"></p>
      </div>
      <form className="content-form" onSubmit={handleSubmit}>
        <input placeholder="商品标题" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
        <textarea placeholder="商品描述" rows={6} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
        <input
          placeholder="价格（元）"
          type="number"
          min="0"
          step="0.01"
          value={form.price_cents}
          onChange={(e) => setForm({ ...form, price_cents: e.target.value })}
        />
        <select value={form.category_id} onChange={(e) => setForm({ ...form, category_id: e.target.value })}>
          <option value="">不选择分类</option>
          {categories.map((category) => (
            <option key={category.id} value={category.id}>
              {category.name}
            </option>
          ))}
        </select>
        <textarea
          placeholder="每行一个图片 URL 或本地图片名（如 /computer.jpg 或 computer.jpg）"
          rows={5}
          value={form.image_urls}
          onChange={(e) => setForm({ ...form, image_urls: e.target.value })}
        />
        {error ? <div className="error-text">{error}</div> : null}
        <button className="primary-button" disabled={submitting} type="submit">
          {submitting ? '发布中...' : '确认发布'}
        </button>
      </form>
    </section>
  )
}
