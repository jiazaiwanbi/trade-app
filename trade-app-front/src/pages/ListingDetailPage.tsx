import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { fetchListingDetail, updateListing } from '../api/listings'
import { createOrder } from '../api/orders'
import { useAuthContext } from '../context/AuthContext'
import type { Listing } from '../types'
import { formatDate, getErrorMessage, normalizeImageUrl } from '../utils'

export function ListingDetailPage() {
  const { id = '' } = useParams()
  const navigate = useNavigate()
  const { isAuthenticated, user } = useAuthContext()
  const [listing, setListing] = useState<Listing | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    setLoading(true)
    setError('')
    fetchListingDetail(id)
      .then(setListing)
      .catch((err) => setError(getErrorMessage(err)))
      .finally(() => setLoading(false))
  }, [id])

  const isOwner = Boolean(user && listing && user.id === listing.seller_id)
  const canArchive = listing ? listing.status === 'draft' || listing.status === 'published' : false
  const canRepublish = listing ? listing.status === 'archived' : false

  const handleBuy = async () => {
    if (!isAuthenticated) {
      navigate('/login', { state: { from: `/listings/${id}` } })
      return
    }
    if (!listing) return

    setSubmitting(true)
    setError('')
    try {
      await createOrder(listing.id)
      navigate('/my-orders')
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  const handleArchive = async () => {
    if (!listing) return
    setSubmitting(true)
    setError('')
    try {
      const next = await updateListing(listing.id, { status: 'archived' })
      setListing(next)
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  const handleRepublish = async () => {
    if (!listing) return
    setSubmitting(true)
    setError('')
    try {
      const next = await updateListing(listing.id, { status: 'published' })
      setListing(next)
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  if (loading) return <div className="empty-state">正在加载商品详情...</div>
  if (!listing) return <div className="empty-state">商品不存在</div>

  return (
    <section className="detail-layout">
      <div className="detail-gallery">
        {listing.image_urls?.length ? listing.image_urls.map((url) => <img key={url} src={normalizeImageUrl(url)} alt={listing.title} />) : <div className="image-fallback large">暂无图片</div>}
      </div>
      <div className="detail-panel">
        <Link className="back-link" to="/listings">← 返回商品列表</Link>
        <p className="eyebrow">商品编号 #{listing.id}</p>
        <h1>{listing.title}</h1>
        <div className="price-text">¥ {(listing.price_cents / 100).toFixed(2)}</div>
        <p className="detail-description">{listing.description}</p>
        <div className="detail-meta">
          <span>状态：{listing.status}</span>
          <span>发布时间：{formatDate(listing.created_at)}</span>
        </div>
        {error ? <div className="error-text">{error}</div> : null}

        {isOwner ? (
          <div className="order-actions" style={{ justifyContent: 'flex-start' }}>
            {canRepublish ? <button className="ghost-button" onClick={handleRepublish} disabled={submitting}>{submitting ? '处理中...' : '重新上架'}</button> : null}
            {canArchive ? <button className="ghost-button danger" onClick={handleArchive} disabled={submitting}>{submitting ? '处理中...' : '下架商品'}</button> : null}
            <button className="ghost-button" onClick={() => navigate('/my-listings')}>去我的商品管理</button>
          </div>
        ) : (
          <button className="primary-button" onClick={handleBuy} disabled={submitting || listing.status !== 'published'}>
            {submitting ? '下单中...' : '立即下单购买'}
          </button>
        )}
      </div>
    </section>
  )
}
