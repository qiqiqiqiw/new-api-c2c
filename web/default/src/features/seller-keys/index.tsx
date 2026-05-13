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
  getSellerKeys,
  submitSellerKey,
  disableSellerKey,
  enableSellerKey,
  deleteSellerKey,
} from './api'
import { SELLER_KEY_STATUS, type SellerKey } from './types'

const formSchema = z.object({
  type: z.coerce.number().min(1, 'Provider type is required'),
  key: z.string().min(1, 'API key is required'),
  base_url: z.string(),
  models: z.string().min(1, 'At least one model is required'),
})

type FormValues = z.infer<typeof formSchema>

export function SellerKeys() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [showForm, setShowForm] = useState(false)

  const { data, isLoading } = useQuery({
    queryKey: ['seller-keys'],
    queryFn: async () => {
      const res = await getSellerKeys()
      return res.data as SellerKey[]
    },
  })

  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema) as Resolver<FormValues>,
    defaultValues: { type: 1, key: '', base_url: '', models: '' },
  })

  const onSubmit = async (values: FormValues) => {
    try {
      await submitSellerKey(values)
      toast.success(t('Submitted, verifying...'))
      setShowForm(false)
      form.reset()
      queryClient.invalidateQueries({ queryKey: ['seller-keys'] })
    } catch (e: any) {
      toast.error(e?.response?.data?.message || t('Submission failed'))
    }
  }

  const handleDisable = async (id: number) => {
    await disableSellerKey(id)
    toast.success(t('Disabled'))
    queryClient.invalidateQueries({ queryKey: ['seller-keys'] })
  }

  const handleEnable = async (id: number) => {
    await enableSellerKey(id)
    toast.success(t('Enabled'))
    queryClient.invalidateQueries({ queryKey: ['seller-keys'] })
  }

  const handleDelete = async (id: number) => {
    await deleteSellerKey(id)
    toast.success(t('Deleted'))
    queryClient.invalidateQueries({ queryKey: ['seller-keys'] })
  }

  return (
    <SectionPageLayout>
      <SectionPageLayout.Title>{t('Seller Keys')}</SectionPageLayout.Title>
      <SectionPageLayout.Description>
        {t('Submit your upstream API keys to earn revenue share')}
      </SectionPageLayout.Description>
      <SectionPageLayout.Actions>
        <Button onClick={() => setShowForm(!showForm)}>
          {t('Submit API Key')}
        </Button>
      </SectionPageLayout.Actions>
      <SectionPageLayout.Content>
        {showForm && (
          <div className='mb-6 rounded-lg border p-4'>
            <h3 className='mb-4 text-lg font-medium'>{t('Submit API Key')}</h3>
            <Form {...form}>
              <form onSubmit={form.handleSubmit(onSubmit)} className='space-y-4'>
                <FormField
                  control={form.control}
                  name='type'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Provider Type')}</FormLabel>
                      <FormControl>
                        <Input type='number' {...field} placeholder='1' />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name='key'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('API Key')}</FormLabel>
                      <FormControl>
                        <Input {...field} type='password' placeholder='sk-...' />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name='base_url'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Base URL')}</FormLabel>
                      <FormControl>
                        <Input {...field} placeholder='https://api.openai.com' />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name='models'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Models')}</FormLabel>
                      <FormControl>
                        <Input {...field} placeholder='gpt-4o,gpt-4o-mini' />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <div className='flex gap-2'>
                  <Button type='submit'>{t('Submit')}</Button>
                  <Button variant='outline' onClick={() => setShowForm(false)}>
                    {t('Cancel')}
                  </Button>
                </div>
              </form>
            </Form>
          </div>
        )}

        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('ID')}</TableHead>
              <TableHead>{t('Provider Type')}</TableHead>
              <TableHead>{t('Models')}</TableHead>
              <TableHead>{t('Status')}</TableHead>
              <TableHead>{t('Channel ID')}</TableHead>
              <TableHead>{t('Created At')}</TableHead>
              <TableHead>{t('Actions')}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {data?.map((key: SellerKey) => {
              const statusInfo = SELLER_KEY_STATUS[key.status] || {
                label: 'Unknown',
                variant: 'secondary',
              }
              return (
                <TableRow key={key.id}>
                  <TableCell>{key.id}</TableCell>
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
                    {new Date(key.created_at * 1000).toLocaleString()}
                  </TableCell>
                  <TableCell>
                    <div className='flex gap-1'>
                      {key.status === 1 && (
                        <Button
                          size='sm'
                          variant='outline'
                          onClick={() => handleDisable(key.id)}
                        >
                          {t('Disable')}
                        </Button>
                      )}
                      {key.status === 3 && (
                        <Button
                          size='sm'
                          variant='outline'
                          onClick={() => handleEnable(key.id)}
                        >
                          {t('Enable')}
                        </Button>
                      )}
                      {key.status === 2 && (
                        <span className='text-sm text-muted-foreground'>
                          {key.reject_reason}
                        </span>
                      )}
                      <Button
                        size='sm'
                        variant='destructive'
                        onClick={() => handleDelete(key.id)}
                      >
                        {t('Delete')}
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>
        {(!data || data.length === 0) && !isLoading && (
          <div className='py-8 text-center text-muted-foreground'>
            {t('No seller keys found')}
          </div>
        )}
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}
