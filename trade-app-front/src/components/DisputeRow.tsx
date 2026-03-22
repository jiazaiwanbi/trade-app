import { Link } from 'react-router-dom'
import type { Dispute } from '../types'
import { formatDate } from '../utils'

export function DisputeRow({ dispute }: { dispute: Dispute }) {
  return (
    <article className="order-row">
      <div>
        <h3>争议 #{dispute.id}</h3>
        <p>订单 #{dispute.order_id}</p>
      </div>
      <div>
        <p>状态：{dispute.status}</p>
        <p>发起时间：{formatDate(dispute.created_at)}</p>
      </div>
      <div className="order-actions">
        <Link className="primary-link" to={`/disputes/${dispute.id}`}>查看详情</Link>
      </div>
    </article>
  )
}
