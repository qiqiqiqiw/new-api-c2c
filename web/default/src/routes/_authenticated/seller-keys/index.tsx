import { createFileRoute } from '@tanstack/react-router'
import { SellerKeys } from '@/features/seller-keys'

export const Route = createFileRoute('/_authenticated/seller-keys/')({
  component: SellerKeys,
})
