import { useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { useMutation } from '@tanstack/react-query'
import { Loader2, Check } from 'lucide-react'
import { useI18n } from '../../i18n'
import { instancesApi } from '../../shared/services/instances'
import { Card } from '../../shared/ui/Card'

const templates = [
  {
    id: 1,
    name: 'Sigmoid Dynamic Balance',
    description: 'BTC spot accumulation with adaptive rebalancing',
    symbol: 'BTCUSDT',
    isSpot: true,
  },
]

export function InstanceCreatePage() {
  const { t } = useI18n()
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const preselectedTemplate = searchParams.get('template')

  const [step, setStep] = useState(preselectedTemplate ? 2 : 1)
  const [templateId, setTemplateId] = useState<number>(
    preselectedTemplate ? Number(preselectedTemplate) : 0,
  )
  const [name, setName] = useState('')
  const [initialUsdt, setInitialUsdt] = useState('10000')
  const [symbol, setSymbol] = useState('BTCUSDT')
  const [error, setError] = useState('')

  const selectedTemplate = templates.find((tpl) => tpl.id === templateId)

  // When a template is pre-selected, auto-fill symbol
  if (selectedTemplate && symbol === 'BTCUSDT' && selectedTemplate.symbol !== 'BTCUSDT') {
    setSymbol(selectedTemplate.symbol)
  }

  const createMut = useMutation({
    mutationFn: () =>
      instancesApi.create({
        template_id: templateId,
        name,
        symbol,
        initial_usdt: Number(initialUsdt),
      }),
    onSuccess: (data: { id?: number }) => {
      const id = data?.id
      navigate(id ? `/?instance=${id}` : '/', { replace: true })
    },
    onError: (err: Error) => {
      setError(err.message)
    },
  })

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError('')
    createMut.mutate()
  }

  return (
    <div className="max-w-xl mx-auto">
      <h1 className="text-lg font-semibold text-slate-200 mb-6">
        {t('instance.create_new')}
      </h1>

      {/* Step indicator */}
      <div className="flex items-center gap-3 mb-6">
        <StepDot active={step >= 1} completed={step > 1} num={1} />
        <div className="flex-1 h-px bg-slate-700" />
        <StepDot active={step >= 2} completed={false} num={2} />
      </div>

      {step === 1 && (
        <div>
          <h2 className="text-sm font-medium text-slate-400 mb-4">
            {t('instance.select_template')}
          </h2>
          <div className="grid gap-3">
            {templates.map((tpl) => (
              <Card
                key={tpl.id}
                className={`cursor-pointer transition-colors ${
                  templateId === tpl.id
                    ? 'border-qs-accent bg-qs-accent/[0.04]'
                    : 'hover:bg-slate-800/30'
                }`}
                onClick={() => {
                  setTemplateId(tpl.id)
                  setSymbol(tpl.symbol)
                }}
              >
                <div className="flex items-center gap-2">
                  <div
                    className={`w-4 h-4 rounded-full border-2 flex items-center justify-center ${
                      templateId === tpl.id
                        ? 'border-qs-accent'
                        : 'border-slate-600'
                    }`}
                  >
                    {templateId === tpl.id && (
                      <div className="w-2 h-2 rounded-full bg-qs-accent" />
                    )}
                  </div>
                  <span className="text-sm font-medium text-slate-200">
                    {tpl.name}
                  </span>
                  {tpl.isSpot && (
                    <span className="px-2 py-0.5 rounded-full text-[10px] font-medium bg-qs-accent/10 text-qs-accent">
                      {t('common.spot')}
                    </span>
                  )}
                </div>
                <p className="text-sm text-slate-400 mt-2 ml-6">
                  {tpl.description}
                </p>
              </Card>
            ))}
          </div>
          <button
            disabled={!templateId}
            onClick={() => setStep(2)}
            className="mt-6 w-full py-2.5 rounded-lg bg-qs-accent text-slate-900 font-semibold text-sm hover:brightness-110 transition-all disabled:opacity-50"
          >
            {t('common.next')}
          </button>
        </div>
      )}

      {step === 2 && (
        <form onSubmit={handleSubmit} className="space-y-4">
          <h2 className="text-sm font-medium text-slate-400 mb-2">
            {t('instance.configure')}
          </h2>

          {selectedTemplate && (
            <Card className="mb-4">
              <p className="text-xs text-slate-500">{t('instance.select_template')}</p>
              <p className="text-sm text-slate-200">{selectedTemplate.name}</p>
            </Card>
          )}

          <div>
            <label className="block text-sm text-slate-400 mb-1.5">
              {t('instance.name_label')}
            </label>
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
              className="w-full px-3 py-2.5 rounded-lg bg-slate-900/80 border border-slate-700 text-slate-200 text-sm placeholder-slate-600 focus:outline-none focus:border-qs-accent transition-colors"
              placeholder={t('instance.name_placeholder')}
            />
          </div>

          <div>
            <label className="block text-sm text-slate-400 mb-1.5">
              {t('instance.initial_capital')} (USDT)
            </label>
            <input
              type="number"
              value={initialUsdt}
              onChange={(e) => setInitialUsdt(e.target.value)}
              required
              min={1}
              className="w-full px-3 py-2.5 rounded-lg bg-slate-900/80 border border-slate-700 text-slate-200 text-sm font-mono placeholder-slate-600 focus:outline-none focus:border-qs-accent transition-colors"
            />
          </div>

          <div>
            <label className="block text-sm text-slate-400 mb-1.5">
              {t('common.symbol')}
            </label>
            <input
              value={symbol}
              onChange={(e) => setSymbol(e.target.value)}
              required
              className="w-full px-3 py-2.5 rounded-lg bg-slate-900/80 border border-slate-700 text-slate-200 text-sm placeholder-slate-600 focus:outline-none focus:border-qs-accent transition-colors"
            />
          </div>

          {error && <p className="text-sm text-red-400">{error}</p>}

          <div className="flex gap-3">
            <button
              type="button"
              onClick={() => setStep(1)}
              className="flex-1 py-2.5 rounded-lg border border-slate-700 text-slate-400 text-sm hover:text-slate-200 transition-colors"
            >
              {t('common.back')}
            </button>
            <button
              type="submit"
              disabled={createMut.isPending}
              className="flex-1 py-2.5 rounded-lg bg-qs-accent text-slate-900 font-semibold text-sm hover:brightness-110 transition-all disabled:opacity-50 flex items-center justify-center gap-2"
            >
              {createMut.isPending && (
                <Loader2 className="w-4 h-4 animate-spin" />
              )}
              {t('instance.create_new')}
            </button>
          </div>
        </form>
      )}
    </div>
  )
}

function StepDot({
  active,
  completed,
  num,
}: {
  active: boolean
  completed: boolean
  num: number
}) {
  return (
    <div
      className={`w-8 h-8 rounded-full flex items-center justify-center text-xs font-semibold transition-colors ${
        completed
          ? 'bg-qs-accent text-slate-900'
          : active
            ? 'border-2 border-qs-accent text-qs-accent'
            : 'border-2 border-slate-600 text-slate-600'
      }`}
    >
      {completed ? <Check className="w-4 h-4" /> : num}
    </div>
  )
}
