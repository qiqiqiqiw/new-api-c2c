import { api } from '@/lib/api'
import type { WithdrawalFormData } from './types'

export async function getSellerEarnings(params = { p: 1, size: 10 }) {
  const res = await api.get(`/api/seller/earnings?p=${params.p}&size=${params.size}`)
  return res.data
}

export async function getSellerEarningsSummary() {
  const res = await api.get('/api/seller/earnings/summary')
  return res.data
}

export async function submitWithdrawal(data: WithdrawalFormData) {
  const res = await api.post('/api/seller/withdrawals', data)
  return res.data
}

export async function getSellerWithdrawals(params = { p: 1, size: 10 }) {
  const res = await api.get(`/api/seller/withdrawals?p=${params.p}&size=${params.size}`)
  return res.data
}
