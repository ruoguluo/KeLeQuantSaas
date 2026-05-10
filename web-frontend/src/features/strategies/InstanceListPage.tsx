import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { Plus, Trash2, Eye } from 'lucide-react'
import { useI18n } from '../../i18n'
import { instancesApi } from '../../shared/services/instances'
import { Card } from '../../shared/ui/Card'
import { StatusBadge } from '../../shared/ui/StatusBadge'
import { TableSkeleton } from '../../shared/ui/Skeleton'

interface Instance {
  id: number
  name: string
  strategy_type?: string
  symbol: string
  status: string
  total_equity?: number
  created_at?: string
}

export function InstanceListPage() {
  const { t } = useI18n()
  const queryClient = useQueryClient()

  const { data: instances, isLoading } = useQuery<Instance[]>({
    queryKey: ['instances'],
    queryFn: instancesApi.list,
  })

  const deleteMut = useMutation({
    mutationFn: (id: number) => instancesApi.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['instances'] })
    },
  })

  function handleDelete(id: number) {
    if (window.confirm(t('instance.delete_confirm'))) {
      deleteMut.mutate(id)
    }
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-lg font-semibold text-slate-200">
          {t('nav.instances')}
        </h1>
        <Link
          to="/instances/new"
          className="flex items-center gap-2 px-4 py-2 rounded-lg bg-qs-accent text-slate-900 text-sm font-semibold hover:brightness-110 transition-all"
        >
          <Plus className="w-4 h-4" />
          {t('instance.create_new')}
        </Link>
      </div>

      {isLoading ? (
        <TableSkeleton rows={4} />
      ) : instances && instances.length > 0 ? (
        <div className="space-y-2">
          {instances.map((inst) => (
            <Card
              key={inst.id}
              className="flex items-center gap-4"
            >
              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-3">
                  <span className="text-sm font-medium text-slate-200 truncate">
                    {inst.name}
                  </span>
                  <StatusBadge status={inst.status} t={t} />
                </div>
                <div className="flex items-center gap-4 mt-1 text-xs text-slate-500">
                  {inst.strategy_type && (
                    <span>
                      {t('instance.strategy_type')}: {inst.strategy_type}
                    </span>
                  )}
                  <span>{inst.symbol}</span>
                  {inst.created_at && (
                    <span>
                      {t('common.created_at')}:{' '}
                      {new Date(inst.created_at).toLocaleDateString()}
                    </span>
                  )}
                </div>
              </div>

              {inst.total_equity !== undefined && (
                <span className="text-sm font-mono text-slate-300 shrink-0">
                  {inst.total_equity.toLocaleString()} USDT
                </span>
              )}

              <div className="flex items-center gap-1 shrink-0">
                <Link
                  to={`/?instance=${inst.id}`}
                  className="p-2 rounded-lg text-slate-400 hover:text-qs-accent hover:bg-white/[0.04] transition-colors"
                  title={t('common.view')}
                >
                  <Eye className="w-4 h-4" />
                </Link>
                <button
                  onClick={() => handleDelete(inst.id)}
                  disabled={deleteMut.isPending}
                  className="p-2 rounded-lg text-slate-400 hover:text-qs-danger hover:bg-white/[0.04] transition-colors disabled:opacity-50"
                  title={t('common.delete')}
                >
                  <Trash2 className="w-4 h-4" />
                </button>
              </div>
            </Card>
          ))}
        </div>
      ) : (
        <Card className="flex flex-col items-center justify-center py-12">
          <p className="text-sm text-slate-500 mb-4">
            {t('instance.no_instances')}
          </p>
          <Link
            to="/instances/new"
            className="flex items-center gap-2 px-4 py-2 rounded-lg bg-qs-accent text-slate-900 text-sm font-semibold hover:brightness-110 transition-all"
          >
            <Plus className="w-4 h-4" />
            {t('instance.create_new')}
          </Link>
        </Card>
      )}
    </div>
  )
}
