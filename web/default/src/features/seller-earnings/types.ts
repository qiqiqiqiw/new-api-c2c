export interface SellerEarning {
  id: number
  seller_id: number
  seller_key_id: number
  log_id: number
  earned_quota: number
  model: string
  prompt_tokens: number
  completion_tokens: number
  created_at: number
}

export interface SellerEarningsSummary {
  seller_earnings: number
  seller_balance: number
  seller_withdrawn: number
  seller_frozen: number
}

export interface SellerWithdrawal {
  id: number
  user_id: number
  amount: number
  currency: string
  real_amount: number
  payment_method: string
  payment_account: string
  status: number
  reject_reason: string
  created_at: number
  processed_at: number
}

export interface WithdrawalFormData {
  amount: number
  currency: string
  real_amount: number
  payment_method: string
  payment_account: string
}

export const WITHDRAWAL_STATUS: Record<number, { label: string; variant: string }> = {
  0: { label: 'Pending', variant: 'secondary' },
  1: { label: 'Approved', variant: 'default' },
  2: { label: 'Rejected', variant: 'destructive' },
  3: { label: 'Completed', variant: 'default' },
}
