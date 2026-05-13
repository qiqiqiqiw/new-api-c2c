import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useForm, type Resolver } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { SectionPageLayout } from '@/components/layout'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  getSellerEarnings,
  getSellerEarningsSummary,
  submitWithdrawal,
  getSellerWithdrawals,
} from './api'
import {
  WITHDRAWAL_STATUS,
  type SellerEarningsSummary,
  type SellerEarning,
  type SellerWithdrawal,
} from './types'

const withdrawalSchema = z.object({
  amount: z.coerce.number().min(1, 'Amount is required'),
  currency: z.string().min(1, 'Currency is required'),
  real_amount: z.coerce.number().default(0),
  payment_method: z.string().min(1, 'Payment method is required'),
  payment_account: z.string().min(1, 'Payment account is required'),
})

type WithdrawalFormValues = z.infer<typeof withdrawalSchema>

export function SellerEarnings() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [showWithdrawal, setShowWithdrawal] = useState(false)

  const { data: summary } = useQuery({
    queryKey: ['seller-earnings-summary'],
    queryFn: async () => {
      const res = await getSellerEarningsSummary()
      return res.data as SellerEarningsSummary
    },
  })

  const { data: earningsData } = useQuery({
    queryKey: ['seller-earnings'],
    queryFn: async () => {
      const res = await getSellerEarnings()
      return res.data as { items: SellerEarning[]; total: number }
    },
  })

  const { data: withdrawalsData } = useQuery({
    queryKey: ['seller-withdrawals'],
    queryFn: async () => {
      const res = await getSellerWithdrawals()
      return res.data as { items: SellerWithdrawal[]; total: number }
    },
  })

  const form = useForm<WithdrawalFormValues>({
    resolver: zodResolver(withdrawalSchema) as Resolver<WithdrawalFormValues>,
    defaultValues: {
      amount: 0,
      currency: 'USD',
      real_amount: 0,
      payment_method: '',
      payment_account: '',
    },
  })

  const onSubmitWithdrawal = async (values: WithdrawalFormValues) => {
    try {
      await submitWithdrawal(values)
      toast.success(t('Withdrawal submitted'))
      setShowWithdrawal(false)
      form.reset()
      queryClient.invalidateQueries({ queryKey: ['seller-earnings-summary'] })
      queryClient.invalidateQueries({ queryKey: ['seller-withdrawals'] })
    } catch (e: any) {
      toast.error(e?.response?.data?.message || t('Withdrawal failed'))
    }
  }

  const formatQuota = (quota: number) => {
    return `$${(quota / 500000).toFixed(4)}`
  }

  return (
    <SectionPageLayout>
      <SectionPageLayout.Title>{t('Earnings Center')}</SectionPageLayout.Title>
      <SectionPageLayout.Description>
        {t('View your earnings and manage withdrawals')}
      </SectionPageLayout.Description>
      <SectionPageLayout.Content>
        {/* 收益卡片 */}
        <div className='mb-6 grid grid-cols-1 gap-4 md:grid-cols-3'>
          <Card>
            <CardHeader className='pb-2'>
              <CardTitle className='text-sm text-muted-foreground'>
                {t('Total Earnings')}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className='text-2xl font-bold'>
                {formatQuota(summary?.seller_earnings || 0)}
              </div>
            </CardContent>
          </Card>
          <Card>
            <CardHeader className='pb-2'>
              <CardTitle className='text-sm text-muted-foreground'>
                {t('Withdrawable Balance')}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className='text-2xl font-bold'>
                {formatQuota(summary?.seller_balance || 0)}
              </div>
            </CardContent>
          </Card>
          <Card>
            <CardHeader className='pb-2'>
              <CardTitle className='text-sm text-muted-foreground'>
                {t('Withdrawn')}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className='text-2xl font-bold'>
                {formatQuota(summary?.seller_withdrawn || 0)}
              </div>
            </CardContent>
          </Card>
        </div>

        {/* 提现按钮和表单 */}
        <div className='mb-6'>
          <Button onClick={() => setShowWithdrawal(!showWithdrawal)}>
            {t('Withdraw')}
          </Button>
        </div>

        {showWithdrawal && (
          <div className='mb-6 rounded-lg border p-4'>
            <h3 className='mb-4 text-lg font-medium'>{t('Withdraw')}</h3>
            <Form {...form}>
              <form
                onSubmit={form.handleSubmit(onSubmitWithdrawal)}
                className='space-y-4'
              >
                <FormField
                  control={form.control}
                  name='amount'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Amount')} (quota)</FormLabel>
                      <FormControl>
                        <Input type='number' {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name='currency'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Currency')}</FormLabel>
                      <FormControl>
                        <Input {...field} placeholder='USD' />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name='payment_method'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Payment Method')}</FormLabel>
                      <FormControl>
                        <Input {...field} placeholder='paypal' />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name='payment_account'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Payment Account')}</FormLabel>
                      <FormControl>
                        <Input {...field} placeholder='your@email.com' />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <div className='flex gap-2'>
                  <Button type='submit'>{t('Submit')}</Button>
                  <Button
                    variant='outline'
                    onClick={() => setShowWithdrawal(false)}
                  >
                    {t('Cancel')}
                  </Button>
                </div>
              </form>
            </Form>
          </div>
        )}

        {/* 收益明细 */}
        <h3 className='mb-4 text-lg font-medium'>{t('Earnings Detail')}</h3>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('Time')}</TableHead>
              <TableHead>{t('Model')}</TableHead>
              <TableHead>{t('Earned')}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {earningsData?.items?.map((earning: SellerEarning) => (
              <TableRow key={earning.id}>
                <TableCell>
                  {new Date(earning.created_at * 1000).toLocaleString()}
                </TableCell>
                <TableCell>{earning.model}</TableCell>
                <TableCell>{formatQuota(earning.earned_quota)}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>

        {/* 提现记录 */}
        <h3 className='mb-4 mt-8 text-lg font-medium'>
          {t('Withdrawal History')}
        </h3>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('Time')}</TableHead>
              <TableHead>{t('Amount')}</TableHead>
              <TableHead>{t('Currency')}</TableHead>
              <TableHead>{t('Payment Method')}</TableHead>
              <TableHead>{t('Status')}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {withdrawalsData?.items?.map((w: SellerWithdrawal) => {
              const statusInfo = WITHDRAWAL_STATUS[w.status] || {
                label: 'Unknown',
                variant: 'secondary',
              }
              return (
                <TableRow key={w.id}>
                  <TableCell>
                    {new Date(w.created_at * 1000).toLocaleString()}
                  </TableCell>
                  <TableCell>{formatQuota(w.amount)}</TableCell>
                  <TableCell>{w.currency}</TableCell>
                  <TableCell>{w.payment_method}</TableCell>
                  <TableCell>
                    <Badge variant={statusInfo.variant as any}>
                      {t(statusInfo.label)}
                    </Badge>
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}
