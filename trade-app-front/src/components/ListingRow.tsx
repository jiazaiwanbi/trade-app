import { Link } from 'react-router-dom'
import type { Listing } from '../types'
import { normalizeImageUrl } from '../utils'

export function ListingRow({ listing }: { listing: Listing }) {
  return (
    <article className="listing-row">
      <div className="listing-cover">
        {listing.image_urls?.[0] ? <img src={normalizeImageUrl(listing.image_urls[0])} alt={listing.title} /> : <div className="image-fallback">无图</div>}
      </div>
      <div className="listing-content">
        <div className="listing-meta-line"><span className="status-tag">{listing.status}</span><span>商品编号 #{listing.id}</span></div>
        <h3>{listing.title}</h3>
        <p>{listing.description}</p>
      </div>
      <div className="listing-side"><strong>¥ {(listing.price_cents / 100).toFixed(2)}</strong><Link className="primary-link" to={`/listings/${listing.id}`}>查看详情</Link></div>
    </article>
  )
}
