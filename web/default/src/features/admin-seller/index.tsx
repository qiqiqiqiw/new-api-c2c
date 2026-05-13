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
import { Switch } from '@/components/ui/switch'
import { Card, CardContent } from '@/components/ui/card'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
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
  getAdminSellerKeys,
  banSellerKey,
  getAdminSellerWithdrawals,
  approveWithdrawal,
  rejectWithdrawal,
  getSellerSettings,
  updateSellerSettings,
} from './api'
import {
  type AdminSellerKey,
  type AdminSellerWithdrawal,
  type SellerSettings,
} from './types'

const SELLER_KEY_STATUS_MAP: Record<number, { label: string; variant: string }> = {
  0: { label: 'Verifying', variant: 'secondary' },
  1: { label: 'Active', variant: 'default' },
  2: { label: 'Rejected', variant: 'destructive' },
  3: { label: 'Disabled', variant: 'outline' },
  4: { label: 'Banned', variant: 'destructive' },
}

const WITHDRAWAL_STATUS_MAP: Record<number, { label: string; variant: string }> = {
  0: { label: 'Pending', variant: 'secondary' },
  1: { label: 'Approved', variant: 'default' },
  2: { label: 'Rejected', variant: 'destructive' },
  3: { label: 'Completed', variant: 'default' },
}

const settingsSchema = z.object({
  enabled: z.boolean(),
  revenue_ratio: z.coerce.number().min(0).max(1),
  min_withdrawal: z.coerce.number().min(0),
  max_keys: z.coerce.number().min(1),
  allowed_types: z.string(),
})

export function AdminSeller() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [rejectId, setRejectId] = useState<number | null>(null)
  const [rejectReason, setRejectReason] = useState('')

  const { data: keysData } = useQuery({
    queryKey: ['admin-seller-keys'],
    queryFn: async () => {
      const res = await getAdminSellerKeys()
      return res.data as { items: AdminSellerKey[]; total: number }
    },
  })

  const { data: withdrawalsData } = useQuery({
    queryKey: ['admin-seller-withdrawals'],
    queryFn: async () => {
      const res = await getAdminSellerWithdrawals()
      return res.data as { items: AdminSellerWithdrawal[]; total: number }
    },
  })

  const { data: settingsData } = useQuery({
    queryKey: ['admin-seller-settings'],
    queryFn: async () => {
      const res = await getSellerSettings()
      return res.data as SellerSettings
    },
  })

  const settingsForm = useForm<SellerSettings>({
    resolver: zodResolver(settingsSchema) as Resolver<SellerSettings>,
    values: settingsData || {
      enabled: false,
      revenue_ratio: 0.7,
      min_withdrawal: 1000000,
      max_keys: 10,
      allowed_types: '',
    },
  })

  const handleBan = async (id: number) => {
    await banSellerKey(id)
    toast.success(t('Seller key banned'))
    queryClient.invalidateQueries({ queryKey: ['admin-seller-keys'] })
  }

  const handleApprove = async (id: number) => {
    await approveWithdrawal(id)
    toast.success(t('Withdrawal approved'))
    queryClient.invalidateQueries({ queryKey: ['admin-seller-withdrawals'] })
  }

  const handleReject = async (id: number) => {
    await rejectWithdrawal(id, rejectReason)
    toast.success(t('Withdrawal rejected'))
    setRejectId(null)
    setRejectReason('')
    queryClient.invalidateQueries({ queryKey: ['admin-seller-withdrawals'] })
  }

  const handleSaveSettings = async (values: SellerSettings) => {
    await updateSellerSettings(values)
    toast.success(t('Settings saved'))
    queryClient.invalidateQueries({ queryKey: ['admin-seller-settings'] })
  }

  return (
    <SectionPageLayout>
      <SectionPageLayout.Title>
        {t('Seller Management')}
      </SectionPageLayout.Title>
      <SectionPageLayout.Content>
        {/* 卖家 Key 列表 */}
        <h3 className='mb-4 text-lg font-medium'>{t('Seller Keys')}</h3>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('ID')}</TableHead>
              <TableHead>{t('User ID')}</TableHead>
              <TableHead>{t('Provider Type')}</TableHead>
              <TableHead>{t('Models')}</TableHead>
              <TableHead>{t('Status')}</TableHead>
              <TableHead>{t('Channel ID')}</TableHead>
              <TableHead>{t('Actions')}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {keysData?.items?.map((key: AdminSellerKey) => {
              const statusInfo = SELLER_KEY_STATUS_MAP[key.status] || {
                label: 'Unknown',
                variant: 'secondary',
              }
              return (
                <TableRow key={key.id}>
                  <TableCell>{key.id}</TableCell>
                  <TableCell>{key.user_id}</TableCell>
                  <TableCell>{key.type}</TableCell>
                  <TableCell className='max-w-[200px] truncate'>
                    {key.models}
                  </TableCell>
                  <TableCell>
                    <Badge variant={statusInfo.variant as any}>
                      {t(statusInfo.label)}
                    </Badge>
                  </TableCell>
                  <TableCell>{key.channel_id || '-'}</TableCell>
                  <TableCell>
                    {key.status !== 4 && (
                      <Button
                        size='sm'
                        variant='destructive'
                        onClick={() => handleBan(key.id)}
                      >
                        {t('Ban')}
                      </Button>
                    )}
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>

        {/* 提现审核 */}
        <h3 className='mb-4 mt-8 text-lg font-medium'>
          {t('Withdrawal Review')}
        </h3>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('ID')}</TableHead>
              <TableHead>{t('User ID')}</TableHead>
              <TableHead>{t('Amount')}</TableHead>
              <TableHead>{t('Currency')}</TableHead>
              <TableHead>{t('Payment')}</TableHead>
              <TableHead>{t('Status')}</TableHead>
              <TableHead>{t('Actions')}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {withdrawalsData?.items?.map((w: AdminSellerWithdrawal) => {
              const statusInfo = WITHDRAWAL_STATUS_MAP[w.status] || {
                label: 'Unknown',
                variant: 'secondary',
              }
              return (
                <TableRow key={w.id}>
                  <TableCell>{w.id}</TableCell>
                  <TableCell>{w.user_id}</TableCell>
                  <TableCell>{w.amount}</TableCell>
                  <TableCell>{w.currency}</TableCell>
                  <TableCell>
                    {w.payment_method}: {w.payment_account}
                  </TableCell>
                  <TableCell>
                    <Badge variant={statusInfo.variant as any}>
                      {t(statusInfo.label)}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    {w.status === 0 && (
                      <div className='flex gap-1'>
                        <Button
                          size='sm'
                          onClick={() => handleApprove(w.id)}
                        >
                          {t('Approve')}
                        </Button>
                        {rejectId === w.id ? (
                          <div className='flex gap-1'>
                            <Input
                              size={1}
                              value={rejectReason}
                              onChange={(e) => setRejectReason(e.target.value)}
                              placeholder={t('Reason')}
                              className='h-8 w-32'
                            />
                            <Button
                              size='sm'
                              variant='destructive'
                              onClick={() => handleReject(w.id)}
                            >
                              {t('Confirm')}
                            </Button>
                          </div>
                        ) : (
                          <Button
                            size='sm'
                            variant='outline'
                            onClick={() => setRejectId(w.id)}
                          >
                            {t('Reject')}
                          </Button>
                        )}
                      </div>
                    )}
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>

        {/* 卖家设置 */}
        <h3 className='mb-4 mt-8 text-lg font-medium'>
          {t('Seller Settings')}
        </h3>
        <Card>
          <CardContent className='pt-6'>
            <Form {...settingsForm}>
              <form
                onSubmit={settingsForm.handleSubmit(handleSaveSettings)}
                className='space-y-4'
              >
                <FormField
                  control={settingsForm.control}
                  name='enabled'
                  render={({ field }) => (
                    <FormItem className='flex items-center justify-between'>
                      <FormLabel>{t('Enable Seller Feature')}</FormLabel>
                      <FormControl>
                        <Switch
                          checked={field.value}
                          onCheckedChange={field.onChange}
                        />
                      </FormControl>
                    </FormItem>
                  )}
                />
                <FormField
                  control={settingsForm.control}
                  name='revenue_ratio'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Revenue Ratio')}</FormLabel>
                      <FormControl>
                        <Input type='number' step='0.01' {...field} />
                      </FormControl>
                    </FormItem>
                  )}
                />
                <FormField
                  control={settingsForm.control}
                  name='min_withdrawal'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Minimum Withdrawal')}</FormLabel>
                      <FormControl>
                        <Input type='number' {...field} />
                      </FormControl>
                    </FormItem>
                  )}
                />
                <FormField
                  control={settingsForm.control}
                  name='max_keys'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Maximum Keys')}</FormLabel>
                      <FormControl>
                        <Input type='number' {...field} />
                      </FormControl>
                    </FormItem>
                  )}
                />
                <FormField
                  control={settingsForm.control}
                  name='allowed_types'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Allowed Provider Types')}</FormLabel>
                      <FormControl>
                        <Input {...field} placeholder={t('Empty for all')} />
                      </FormControl>
                    </FormItem>
                  )}
                />
                <Button type='submit'>{t('Save Settings')}</Button>
              </form>
            </Form>
          </CardContent>
        </Card>
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}
