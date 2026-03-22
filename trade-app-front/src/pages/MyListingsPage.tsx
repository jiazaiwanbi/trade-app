import { useEffect, useState } from 'react'
import { fetchCategories } from '../api/categories'
import { fetchMyListings, updateListing } from '../api/listings'
import { ListingRow } from '../components/ListingRow'
import type { Category, Listing, ListingsPageData } from '../types'
import { getErrorMessage, normalizeImageUrl } from '../utils'

interface EditFormState {
  title: string
  description: string
  price: string
  category_id: string
  image_urls: string
}

export function MyListingsPage() {
  const [categories, setCategories] = useState<Category[]>([])
  const [data, setData] = useState<ListingsPageData>({ page: 1, page_size: 20, total: 0, items: [] })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [editingId, setEditingId] = useState<number | null>(null)
  const [editForm, setEditForm] = useState<EditFormState | null>(null)

  const loadListings = () => {
    setLoading(true)
    setError('')
    fetchMyListings()
      .then(setData)
      .catch((err) => setError(getErrorMessage(err)))
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    fetchCategories().then(setCategories).catch(() => undefined)
    loadListings()
  }, [])

  const startEdit = (listing: Listing) => {
    setEditingId(listing.id)
    setEditForm({
      title: listing.title,
      description: listing.description,
      price: (listing.price_cents / 100).toFixed(2),
      category_id: listing.category_id ? String(listing.category_id) : '',
      image_urls: listing.image_urls.join('\n'),
    })
  }

  const cancelEdit = () => {
    setEditingId(null)
    setEditForm(null)
  }

  const saveEdit = async (listing: Listing) => {
    if (!editForm) return
    try {
      await updateListing(listing.id, {
        title: editForm.title,
        description: editForm.description,
        price_cents: Math.round(Number(editForm.price) * 100),
        category_id: editForm.category_id ? Number(editForm.category_id) : undefined,
        image_urls: editForm.image_urls
          .split('\n')
          .map((item) => normalizeImageUrl(item))
          .filter(Boolean),
      })
      cancelEdit()
      loadListings()
    } catch (err) {
      setError(getErrorMessage(err))
    }
  }

  const handlePublish = async (listing: Listing) => {
    try {
      await updateListing(listing.id, { status: 'published' })
      loadListings()
    } catch (err) {
      setError(getErrorMessage(err))
    }
  }

  const handleArchive = async (listing: Listing) => {
    try {
      await updateListing(listing.id, { status: 'archived' })
      loadListings()
    } catch (err) {
      setError(getErrorMessage(err))
    }
  }

  return (
    <section>
      <div className="section-heading">
        <p className="eyebrow">我的商品</p>
        <h1>管理你的商品</h1>
      </div>
      {loading ? <div className="empty-state">正在加载我的商品...</div> : null}
      {error ? <div className="error-text">{error}</div> : null}

      <div className="listing-list">
        {data.items.map((listing) => {
          const canEdit = listing.status !== 'sold'
          const canPublish = listing.status === 'draft' || listing.status === 'archived'
          const canArchive = listing.status === 'draft' || listing.status === 'published'

          return (
            <div key={listing.id} className="listing-manage-block">
              <ListingRow listing={listing} />
              {(canEdit || canPublish || canArchive) ? (
                <div className="order-actions listing-actions-row" style={{ justifyContent: 'flex-start' }}>
                  {canEdit ? <button className="ghost-button" onClick={() => startEdit(listing)}>编辑商品</button> : null}
                  {canPublish ? (
                    <button className="ghost-button" onClick={() => handlePublish(listing)}>
                      {listing.status === 'archived' ? '重新上架' : '发布上架'}
                    </button>
                  ) : null}
                  {canArchive ? <button className="ghost-button danger" onClick={() => handleArchive(listing)}>下架商品</button> : null}
                </div>
              ) : null}

              {canEdit && editingId === listing.id && editForm ? (
                <div className="content-form listing-edit-panel">
                  <input value={editForm.title} onChange={(e) => setEditForm({ ...editForm, title: e.target.value })} placeholder="商品标题" />
                  <textarea value={editForm.description} onChange={(e) => setEditForm({ ...editForm, description: e.target.value })} rows={5} placeholder="商品描述" />
                  <input value={editForm.price} onChange={(e) => setEditForm({ ...editForm, price: e.target.value })} type="number" min="0" step="0.01" placeholder="价格（元）" />
                  <select value={editForm.category_id} onChange={(e) => setEditForm({ ...editForm, category_id: e.target.value })}>
                    <option value="">不选择分类</option>
                    {categories.map((category) => (
                      <option key={category.id} value={category.id}>{category.name}</option>
                    ))}
                  </select>
                  <textarea value={editForm.image_urls} onChange={(e) => setEditForm({ ...editForm, image_urls: e.target.value })} rows={4} placeholder="每行一个图片 URL 或本地图片名" />
                  <div className="order-actions" style={{ justifyContent: 'flex-start' }}>
                    <button className="primary-button" onClick={() => saveEdit(listing)}>保存修改</button>
                    <button className="ghost-button" onClick={cancelEdit}>取消</button>
                  </div>
                </div>
              ) : null}
            </div>
          )
        })}
      </div>

      {!loading && !data.items.length ? <div className="empty-state">你还没有发布商品</div> : null}
    </section>
  )
}
