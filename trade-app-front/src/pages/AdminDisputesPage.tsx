import { useEffect, useState } from 'react'
import { fetchAdminDisputes, resolveAdminDispute } from '../api/admin'
import { DisputeRow } from '../components/DisputeRow'
import type { Dispute, DisputesPageData } from '../types'
import { getErrorMessage } from '../utils'

export function AdminDisputesPage() {
  const [data, setData] = useState<DisputesPageData>({ page: 1, page_size: 20, total: 0, items: [] })
  const [error, setError] = useState('')

  const load = () => { fetchAdminDisputes().then(setData).catch((err) => setError(getErrorMessage(err))) }
  useEffect(() => { load() }, [])
  const handleResolve = async (dispute: Dispute, winner: 'buyer' | 'seller', resolution: 'direct_refund' | 'return_and_refund' | 'invalid') => { await resolveAdminDispute(dispute.id, { winner, resolution }); load() }

  return <section><div className="section-heading"><p className="eyebrow">管理员</p><h1>争议处理</h1></div>{error ? <div className="error-text">{error}</div> : null}<div className="listing-list">{data.items.map((dispute) => <div key={dispute.id} className="listing-manage-block"><DisputeRow dispute={dispute} />{dispute.status === 'open' ? <div className="order-actions listing-actions-row" style={{ justifyContent: 'flex-start' }}><button className="ghost-button" onClick={() => handleResolve(dispute, 'buyer', 'direct_refund')}>判买家胜（直接退款）</button><button className="ghost-button" onClick={() => handleResolve(dispute, 'buyer', 'return_and_refund')}>判买家胜（退货退款）</button><button className="ghost-button danger" onClick={() => handleResolve(dispute, 'seller', 'invalid')}>判卖家胜</button></div> : null}</div>)}</div></section>
}
