export interface SellerKey {
  id: number
  user_id: number
  base_url: string
  type: number
  models: string
  groups: string
  status: number
  channel_id: number
  reject_reason: string
  created_at: number
  updated_at: number
  reviewed_at: number
}

export interface SellerKeyFormData {
  type: number
  key: string
  base_url: string
  models: string
}

export const SELLER_KEY_STATUS: Record<number, { label: string; variant: string }> = {
  0: { label: 'Verifying', variant: 'secondary' },
  1: { label: 'Active', variant: 'default' },
  2: { label: 'Rejected', variant: 'destructive' },
  3: { label: 'Disabled', variant: 'outline' },
  4: { label: 'Banned', variant: 'destructive' },
}
