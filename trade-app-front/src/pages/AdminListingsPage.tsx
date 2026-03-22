import { useEffect, useState } from 'react'
import { approveAdminListing, fetchAdminListings, rejectAdminListing } from '../api/admin'
import { ListingRow } from '../components/ListingRow'
import type { Listing, ListingsPageData } from '../types'
import { getErrorMessage } from '../utils'

export function AdminListingsPage() {
  const [data, setData] = useState<ListingsPageData>({ page: 1, page_size: 20, total: 0, items: [] })
  const [error, setError] = useState('')

  const load = () => { fetchAdminListings().then(setData).catch((err) => setError(getErrorMessage(err))) }
  useEffect(() => { load() }, [])
  const handleApprove = async (listing: Listing) => { await approveAdminListing(listing.id); load() }
  const handleReject = async (listing: Listing) => { const reason = window.prompt('请输入驳回原因') || ''; if (!reason) return; await rejectAdminListing(listing.id, reason); load() }

  return <section><div className="section-heading"><p className="eyebrow">管理员</p><h1>商品审核</h1></div>{error ? <div className="error-text">{error}</div> : null}<div className="listing-list">{data.items.map((listing) => <div key={listing.id} className="listing-manage-block"><ListingRow listing={listing} /><div className="order-actions listing-actions-row" style={{ justifyContent: 'flex-start' }}>{listing.status === 'pending_review' ? <button className="ghost-button" onClick={() => handleApprove(listing)}>审核通过</button> : null}{listing.status === 'pending_review' ? <button className="ghost-button danger" onClick={() => handleReject(listing)}>驳回</button> : null}</div></div>)}</div></section>
}
