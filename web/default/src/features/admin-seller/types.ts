export interface AdminSellerKey {
  id: number
  user_id: number
  type: number
  models: string
  status: number
  channel_id: number
  reject_reason: string
  created_at: number
}

export interface AdminSellerWithdrawal {
  id: number
  user_id: number
  amount: number
  currency: string
  payment_method: string
  payment_account: string
  status: number
  reject_reason: string
  created_at: number
}

export interface SellerSettings {
  enabled: boolean
  revenue_ratio: number
  min_withdrawal: number
  max_keys: number
  allowed_types: string
}
