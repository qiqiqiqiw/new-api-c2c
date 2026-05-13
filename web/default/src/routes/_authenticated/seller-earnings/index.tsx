import { createFileRoute } from '@tanstack/react-router'
import { SellerEarnings } from '@/features/seller-earnings'

export const Route = createFileRoute('/_authenticated/seller-earnings/')({
  component: SellerEarnings,
})
