import { useEffect, useState } from 'react'
import { fetchMyDisputes } from '../api/disputes'
import { DisputeRow } from '../components/DisputeRow'
import type { DisputesPageData } from '../types'
import { getErrorMessage } from '../utils'

export function MyDisputesPage() {
  const [data, setData] = useState<DisputesPageData>({ page: 1, page_size: 20, total: 0, items: [] })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    fetchMyDisputes().then(setData).catch((err) => setError(getErrorMessage(err))).finally(() => setLoading(false))
  }, [])

  return (
    <section>
      <div className="section-heading"><p className="eyebrow">我的争议</p><h1>查看订单争议与处理进度</h1></div>
      {loading ? <div className="empty-state">正在加载争议...</div> : null}
      {error ? <div className="error-text">{error}</div> : null}
      <div className="order-list">{data.items.map((item) => <DisputeRow key={item.id} dispute={item} />)}</div>
      {!loading && !data.items.length ? <div className="empty-state">当前没有争议</div> : null}
    </section>
  )
}
