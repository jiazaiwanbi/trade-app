export interface ApiEnvelope<T> { code?: number; message?: string; data: T }

export type UserRole = 'user' | 'admin'

export interface User {
  id: number
  email: string
  nickname: string
  bio?: string
  role?: UserRole
  status?: 'active' | 'disabled'
  created_at?: string
  updated_at?: string
}

export interface AuthData {
  access_token: string
  user: User
}

export interface Category {
  id: number
  name: string
}

export type ListingStatus = 'draft' | 'pending_review' | 'published' | 'reserved' | 'sold' | 'archived' | 'rejected'

export interface Listing {
  id: number
  seller_id: number
  category_id: number | null
  title: string
  description: string
  price_cents: number
  image_urls: string[]
  status: ListingStatus
  reject_reason?: string | null
  created_at?: string
  updated_at?: string
}

export interface ListingsPageData {
  page: number
  page_size: number
  total: number
  items: Listing[]
}

export type OrderStatus = 'pending_payment' | 'pending_shipment' | 'shipped' | 'completed' | 'cancelled'

export interface Order {
  id: number
  listing_id: number
  buyer_id: number
  seller_id: number
  status: OrderStatus
  created_at?: string
  updated_at?: string
}

export interface OrdersPageData {
  page: number
  page_size: number
  total: number
  items: Order[]
}

export type DisputeStatus = 'open' | 'resolved'
export type DisputeWinner = 'buyer' | 'seller' | null
export type DisputeResolution = 'direct_refund' | 'return_and_refund' | 'invalid' | null
export type DisputeSenderRole = 'buyer' | 'seller' | 'admin'

export interface DisputeMessage {
  id: number
  dispute_id: number
  sender_id: number
  sender_role: DisputeSenderRole
  content: string
  created_at?: string
}

export interface Dispute {
  id: number
  order_id: number
  buyer_id: number
  seller_id: number
  status: DisputeStatus
  winner: DisputeWinner
  resolution: DisputeResolution
  messages: DisputeMessage[]
  created_at?: string
  updated_at?: string
  resolved_at?: string | null
  resolved_by?: number | null
}

export interface DisputesPageData {
  page: number
  page_size: number
  total: number
  items: Dispute[]
}

export interface UsersPageData {
  page: number
  page_size: number
  total: number
  items: User[]
}
