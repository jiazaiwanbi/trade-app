import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { createDisputeMessage, fetchDisputeDetail } from '../api/disputes'
import type { Dispute } from '../types'
import { formatDate, getErrorMessage } from '../utils'

function getWinnerText(winner: Dispute['winner']) {
  if (winner === 'buyer') return '买家胜'
  if (winner === 'seller') return '卖家胜'
  return '待判定'
}

function getResolutionText(dispute: Dispute) {
  if (!dispute.resolution) return '待处理'
  if (dispute.winner === 'buyer' && dispute.resolution === 'direct_refund') return '买家胜（直接退款）'
  if (dispute.winner === 'buyer' && dispute.resolution === 'return_and_refund') return '买家胜（退货退款）'
  if (dispute.winner === 'seller' && dispute.resolution === 'invalid') return '卖家胜'
  return dispute.resolution
}

export function DisputeDetailPage() {
  const { id = '' } = useParams()
  const [dispute, setDispute] = useState<Dispute | null>(null)
  const [message, setMessage] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const loadDetail = () => {
    setLoading(true)
    fetchDisputeDetail(id).then(setDispute).catch((err) => setError(getErrorMessage(err))).finally(() => setLoading(false))
  }

  useEffect(() => { loadDetail() }, [id])

  const handleSend = async () => {
    if (!dispute || !message.trim()) return
    try {
      await createDisputeMessage(dispute.id, message)
      setMessage('')
      loadDetail()
    } catch (err) { setError(getErrorMessage(err)) }
  }

  if (loading) return <div className="empty-state">正在加载争议详情...</div>
  if (!dispute) return <div className="empty-state">争议不存在</div>

  return (
    <section>
      <div className="section-heading"><p className="eyebrow">争议详情</p><h1>争议 #{dispute.id}</h1></div>
      <div className="content-form"><p>订单 #{dispute.order_id}</p><p>状态：{dispute.status}</p><p>处理结果：{getResolutionText(dispute)}</p><p>胜方：{getWinnerText(dispute.winner)}</p></div>
      <div className="order-list">{dispute.messages.map((item) => <article className="order-row" key={item.id}><div><strong>{item.sender_role}</strong></div><div><p>{item.content}</p></div><div><p>{formatDate(item.created_at)}</p></div></article>)}</div>
      {dispute.status === 'open' ? <div className="content-form"><textarea rows={4} value={message} onChange={(e) => setMessage(e.target.value)} placeholder="补充争议说明" />{error ? <div className="error-text">{error}</div> : null}<button className="primary-button" onClick={handleSend}>发送消息</button></div> : null}
    </section>
  )
}
