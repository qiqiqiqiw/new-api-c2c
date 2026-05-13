import { api } from '@/lib/api'
import type { SellerSettings } from './types'

export async function getAdminSellerKeys(params = { p: 1, size: 10, status: -1 }) {
  const res = await api.get(`/api/admin/seller/keys?p=${params.p}&size=${params.size}&status=${params.status}`)
  return res.data
}

export async function banSellerKey(id: number) {
  const res = await api.put(`/api/admin/seller/keys/${id}/ban`)
  return res.data
}

export async function getAdminSellerWithdrawals(params = { p: 1, size: 10, status: -1 }) {
  const res = await api.get(`/api/admin/seller/withdrawals?p=${params.p}&size=${params.size}&status=${params.status}`)
  return res.data
}

export async function approveWithdrawal(id: number) {
  const res = await api.put(`/api/admin/seller/withdrawals/${id}/approve`)
  return res.data
}

export async function rejectWithdrawal(id: number, reason: string) {
  const res = await api.put(`/api/admin/seller/withdrawals/${id}/reject`, { reason })
  return res.data
}

export async function getSellerSettings() {
  const res = await api.get('/api/admin/seller/settings')
  return res.data
}

export async function updateSellerSettings(data: SellerSettings) {
  const res = await api.put('/api/admin/seller/settings', data)
  return res.data
}
