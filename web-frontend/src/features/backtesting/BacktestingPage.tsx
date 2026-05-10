import { useState } from 'react'
import type { FormEvent } from 'react'
import { AreaChart, Area, XAxis, YAxis, Tooltip, ResponsiveContainer } from 'recharts'
import { useI18n } from '../../i18n'
import { Card } from '../../shared/ui/Card'

type ParamSource = 'champion' | 'custom'

// Sample NAV data for the placeholder chart
const sampleNavData = [
  { day: 1, nav: 10000 },
  { day: 5, nav: 10240 },
  { day: 10, nav: 10180 },
  { day: 15, nav: 10520 },
  { day: 20, nav: 10380 },
  { day: 25, nav: 10780 },
  { day: 30, nav: 10650 },
  { day: 35, nav: 11020 },
  { day: 40, nav: 11350 },
  { day: 45, nav: 11200 },
  { day: 50, nav: 11580 },
]

export function BacktestingPage() {
  const { t } = useI18n()
  const [paramSource, setParamSource] = useState<ParamSource>('champion')
  const [customJson, setCustomJson] = useState('{}')
  const [showResults, setShowResults] = useState(false)

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    // In a real implementation, this would call a backtest API
    setShowResults(true)
  }

  return (
    <div className="max-w-3xl space-y-6">
      <h1 className="text-lg font-semibold text-slate-200">
        {t('backtest.title')}
      </h1>

      {/* Trigger form */}
      <Card>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm text-slate-400 mb-1.5">
              {t('backtest.param_source')}
            </label>
            <div className="flex gap-2">
              <button
                type="button"
                onClick={() => setParamSource('champion')}
                className={`px-4 py-2 rounded-lg text-sm transition-colors ${
                  paramSource === 'champion'
                    ? 'bg-qs-accent/10 text-qs-accent border border-qs-accent/30'
                    : 'text-slate-400 border border-slate-700 hover:text-slate-200'
                }`}
              >
                {t('backtest.current_champion')}
              </button>
              <button
                type="button"
                onClick={() => setParamSource('custom')}
                className={`px-4 py-2 rounded-lg text-sm transition-colors ${
                  paramSource === 'custom'
                    ? 'bg-qs-accent/10 text-qs-accent border border-qs-accent/30'
                    : 'text-slate-400 border border-slate-700 hover:text-slate-200'
                }`}
              >
                {t('backtest.custom_json')}
              </button>
            </div>
          </div>

          {paramSource === 'custom' && (
            <div>
              <label className="block text-sm text-slate-400 mb-1.5">
                JSON
              </label>
              <textarea
                value={customJson}
                onChange={(e) => setCustomJson(e.target.value)}
                rows={6}
                className="w-full px-3 py-2.5 rounded-lg bg-slate-900/80 border border-slate-700 text-slate-200 text-sm font-mono placeholder-slate-600 focus:outline-none focus:border-qs-accent transition-colors resize-y"
              />
            </div>
          )}

          <button
            type="submit"
            className="w-full py-2.5 rounded-lg bg-qs-accent text-slate-900 font-semibold text-sm hover:brightness-110 transition-all"
          >
            {t('backtest.start_backtest')}
          </button>
        </form>
      </Card>

      {/* Results */}
      {showResults ? (
        <>
          <h2 className="text-sm font-medium text-slate-400">
            {t('backtest.results')}
          </h2>
          <div className="qs-bento-grid">
            <ResultCard label={t('backtest.roi')} value="+15.80%" />
            <ResultCard label={t('backtest.max_dd')} value="-4.32%" />
            <ResultCard label={t('backtest.alpha')} value="0.87" />
          </div>

          <Card>
            <h3 className="text-sm font-medium text-slate-400 mb-4">
              {t('backtest.nav_chart')}
            </h3>
            <ResponsiveContainer width="100%" height={240}>
              <AreaChart data={sampleNavData}>
                <defs>
                  <linearGradient id="navGrad" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="#2dd4bf" stopOpacity={0.3} />
                    <stop offset="95%" stopColor="#2dd4bf" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <XAxis
                  dataKey="day"
                  stroke="#334155"
                  tick={{ fill: '#64748b', fontSize: 11 }}
                />
                <YAxis
                  stroke="#334155"
                  tick={{ fill: '#64748b', fontSize: 11 }}
                  domain={['dataMin - 200', 'dataMax + 200']}
                />
                <Tooltip
                  contentStyle={{
                    background: '#1e293b',
                    border: '1px solid rgba(255,255,255,0.06)',
                    borderRadius: 8,
                    fontSize: 12,
                    color: '#e2e8f0',
                  }}
                />
                <Area
                  type="monotone"
                  dataKey="nav"
                  stroke="#2dd4bf"
                  fill="url(#navGrad)"
                  strokeWidth={2}
                />
              </AreaChart>
            </ResponsiveContainer>
          </Card>
        </>
      ) : (
        <Card className="text-center py-12">
          <p className="text-sm text-slate-500">{t('backtest.no_results')}</p>
        </Card>
      )}
    </div>
  )
}

function ResultCard({ label, value }: { label: string; value: string }) {
  return (
    <Card>
      <p className="text-xs text-slate-500 mb-1">{label}</p>
      <p className="text-xl font-mono text-slate-200">{value}</p>
    </Card>
  )
}
