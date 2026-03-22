import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { createDispute } from '../api/disputes'
import { cancelOrder, fetchMyOrders, payOrder, receiveOrder, shipOrder } from '../api/orders'
import { useAuthContext } from '../context/AuthContext'
import type { Order, OrdersPageData } from '../types'
import { formatDate, getErrorMessage } from '../utils'

type OrderAction = 'pay' | 'cancel' | 'ship' | 'receive'

function getAvailableActions(order: Order, currentUserId?: number): OrderAction[] {
  const isBuyer = currentUserId === order.buyer_id
  const isSeller = currentUserId === order.seller_id

  if (order.status === 'pending_payment' && isBuyer) return ['pay', 'cancel']
  if (order.status === 'pending_shipment' && isSeller) return ['ship']
  if (order.status === 'shipped' && isBuyer) return ['receive']
  return []
}

function getStatusText(order: Order, currentUserId?: number) {
  const isBuyer = currentUserId === order.buyer_id
  const isSeller = currentUserId === order.seller_id

  if (order.status === 'pending_payment') return '等待支付'
  if (order.status === 'pending_shipment') return isSeller ? '等待确认发货' : '等待发货'
  if (order.status === 'shipped') return isBuyer ? '等待确认收货' : '已发货'
  if (order.status === 'completed') return '已完成'
  if (order.status === 'cancelled') return '已取消'
  return order.status
}

export function MyOrdersPage() {
  const navigate = useNavigate()
  const { user } = useAuthContext()
  const [data, setData] = useState<OrdersPageData>({ page: 1, page_size: 20, total: 0, items: [] })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const loadOrders = () => {
    setLoading(true)
    setError('')
    fetchMyOrders().then(setData).catch((err) => setError(getErrorMessage(err))).finally(() => setLoading(false))
  }

  useEffect(() => {
    loadOrders()
  }, [])

  const handleAction = async (order: Order, action: OrderAction) => {
    setError('')
    try {
      if (action === 'pay') await payOrder(order.id)
      if (action === 'cancel') await cancelOrder(order.id)
      if (action === 'ship') await shipOrder(order.id)
      if (action === 'receive') await receiveOrder(order.id)
      loadOrders()
    } catch (err) {
      setError(getErrorMessage(err))
    }
  }

  const handleCreateDispute = async (order: Order) => {
    const content = window.prompt('请输入争议说明') || ''
    if (!content) return
    try {
      const dispute = await createDispute(order.id, content)
      navigate(`/disputes/${dispute.id}`)
    } catch (err) {
      setError(getErrorMessage(err))
    }
  }

  const getRoleText = (order: Order) => {
    if (!user) return '-'
    if (user.id === order.buyer_id) return '我是买家'
    if (user.id === order.seller_id) return '我是卖家'
    return '-'
  }

  return (
    <section>
      <div className="section-heading">
        <p className="eyebrow">我的订单</p>
        <h1>订单状态</h1>
      </div>
      {loading ? <div className="empty-state">正在加载订单...</div> : null}
      {error ? <div className="error-text">{error}</div> : null}

      <div className="order-list">
        {data.items.map((order) => {
          const actions = getAvailableActions(order, user?.id)
          const canDispute = order.status === 'completed'
          return (
            <article className="order-row" key={order.id}>
              <div>
                <h3>订单 #{order.id}</h3>
                <p>商品 #{order.listing_id}</p>
              </div>
              <div>
                <p>状态：{getStatusText(order, user?.id)}</p>
                <p>{getRoleText(order)}</p>
                <p>创建时间：{formatDate(order.created_at)}</p>
              </div>
              <div className="order-actions">
                {actions.includes('pay') ? <button className="ghost-button" onClick={() => handleAction(order, 'pay')}>去支付</button> : null}
                {actions.includes('cancel') ? <button className="ghost-button danger" onClick={() => handleAction(order, 'cancel')}>取消订单</button> : null}
                {actions.includes('ship') ? <button className="ghost-button" onClick={() => handleAction(order, 'ship')}>确认发货</button> : null}
                {actions.includes('receive') ? <button className="ghost-button" onClick={() => handleAction(order, 'receive')}>确认收货</button> : null}
                {canDispute ? <button className="ghost-button danger" onClick={() => handleCreateDispute(order)}>发起争议</button> : null}
              </div>
            </article>
          )
        })}
      </div>

      {!loading && !data.items.length ? <div className="empty-state">当前没有订单</div> : null}
    </section>
  )
}
