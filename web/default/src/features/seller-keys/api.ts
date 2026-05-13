import { api } from '@/lib/api'
import type { SellerKeyFormData } from './types'

export async function getSellerKeys() {
  const res = await api.get('/api/seller/keys')
  return res.data
}

export async function submitSellerKey(data: SellerKeyFormData) {
  const res = await api.post('/api/seller/keys', data)
  return res.data
}

export async function disableSellerKey(id: number) {
  const res = await api.put(`/api/seller/keys/${id}/disable`)
  return res.data
}

export async function enableSellerKey(id: number) {
  const res = await api.put(`/api/seller/keys/${id}/enable`)
  return res.data
}

export async function deleteSellerKey(id: number) {
  const res = await api.delete(`/api/seller/keys/${id}`)
  return res.data
}
