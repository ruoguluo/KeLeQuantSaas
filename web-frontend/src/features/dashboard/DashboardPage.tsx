import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useSearchParams, Link } from 'react-router-dom'
import { Plus } from 'lucide-react'
import { useI18n } from '../../i18n'
import { instancesApi } from '../../shared/services/instances'
import { dashboardApi } from '../../shared/services/dashboard'
import { Card } from '../../shared/ui/Card'
import { StatusBadge } from '../../shared/ui/StatusBadge'
import { CardSkeleton, ChartSkeleton } from '../../shared/ui/Skeleton'

interface Instance {
  id: number
  name: string
  symbol: string
  status: string
  total_equity?: number
}

interface DashboardData {
  total_assets?: number
  dead_btc?: number
  float_btc?: number
  available_usdt?: number
  cold_sealed?: number
}

export function DashboardPage() {
  const { t } = useI18n()
  const [searchParams, setSearchParams] = useSearchParams()
  const paramId = searchParams.get('instance')
  const [selectedId, setSelectedId] = useState<number | null>(
    paramId ? Number(paramId) : null,
  )

  const { data: instances, isLoading: instancesLoading } = useQuery<Instance[]>({
    queryKey: ['instances'],
    queryFn: instancesApi.list,
    refetchInterval: 60000,
  })

  const { data: dashboard, isLoading: dashLoading } = useQuery<DashboardData>({
    queryKey: ['dashboard', selectedId],
    queryFn: dashboardApi.overview,
    enabled: selectedId !== null,
  })

  function selectInstance(id: number) {
    setSelectedId(id)
    setSearchParams({ instance: String(id) })
  }

  return (
    <div className="flex gap-6 min-h-0">
      {/* Left panel — instance selector */}
      <div className="w-72 shrink-0 flex flex-col gap-2">
        <h2 className="text-sm font-medium text-slate-400 mb-1">
          {t('nav.instances')}
        </h2>

        {instancesLoading ? (
          <>
            <CardSkeleton />
            <CardSkeleton />
          </>
        ) : instances && instances.length > 0 ? (
          instances.map((inst) => (
            <Card
              key={inst.id}
              className={`cursor-pointer transition-colors hover:bg-slate-800/30 ${
                selectedId === inst.id
                  ? 'border-l-2 border-qs-accent'
                  : ''
              }`}
              onClick={() => selectInstance(inst.id)}
            >
              <div className="flex items-center justify-between mb-1">
                <span className="text-sm font-medium text-slate-200 truncate">
                  {inst.name}
                </span>
                <StatusBadge status={inst.status} t={t} />
              </div>
              <div className="flex items-center justify-between">
                <span className="text-xs text-slate-500">{inst.symbol}</span>
                {inst.total_equity !== undefined && (
                  <span className="text-sm font-mono text-slate-300">
                    {inst.total_equity.toLocaleString()} USDT
                  </span>
                )}
              </div>
            </Card>
          ))
        ) : (
          <p className="text-sm text-slate-500">{t('dashboard.no_instances')}</p>
        )}

        <Link
          to="/instances/new"
          className="mt-2 flex items-center justify-center gap-2 py-2.5 rounded-lg border border-dashed border-slate-700 text-sm text-slate-400 hover:text-qs-accent hover:border-qs-accent transition-colors"
        >
          <Plus className="w-4 h-4" />
          {t('instance.create_new')}
        </Link>
      </div>

      {/* Right panel — selected instance overview */}
      <div className="flex-1 min-w-0">
        {selectedId === null ? (
          <div className="flex items-center justify-center h-64">
            <p className="text-slate-500">{t('dashboard.select_instance')}</p>
          </div>
        ) : dashLoading ? (
          <div className="space-y-4">
            <div className="qs-bento-grid">
              <CardSkeleton />
              <CardSkeleton />
              <CardSkeleton />
              <CardSkeleton />
            </div>
            <ChartSkeleton />
          </div>
        ) : (
          <div className="space-y-4">
            {/* Overview stats */}
            <h2 className="text-lg font-semibold text-slate-200">
              {t('dashboard.overview')}
            </h2>

            <div className="qs-bento-grid">
              <StatCard
                label={t('dashboard.total_assets')}
                value={dashboard?.total_assets}
                suffix="USDT"
              />
              <StatCard
                label={t('dashboard.long_term_holding')}
                value={dashboard?.dead_btc}
                suffix="BTC"
              />
              <StatCard
                label={t('dashboard.active_position')}
                value={dashboard?.float_btc}
                suffix="BTC"
              />
              <StatCard
                label={t('dashboard.available_funds')}
                value={dashboard?.available_usdt}
                suffix="USDT"
              />
              <StatCard
                label={t('dashboard.locked_assets')}
                value={dashboard?.cold_sealed}
                suffix="USDT"
              />
            </div>

            {/* NAV Curve placeholder */}
            <Card>
              <h3 className="text-sm font-medium text-slate-400 mb-4">
                {t('dashboard.nav_curve')}
              </h3>
              <div className="h-48 flex items-center justify-center rounded bg-slate-800/30">
                <span className="text-sm text-slate-600">
                  {t('dashboard.nav_curve')}
                </span>
              </div>
            </Card>
          </div>
        )}
      </div>
    </div>
  )
}

function StatCard({
  label,
  value,
  suffix,
}: {
  label: string
  value?: number
  suffix: string
}) {
  return (
    <Card>
      <p className="text-xs text-slate-500 mb-1">{label}</p>
      <p className="text-xl font-mono text-slate-200">
        {value !== undefined ? value.toLocaleString() : '—'}
        <span className="text-xs text-slate-500 ml-1">{suffix}</span>
      </p>
    </Card>
  )
}
