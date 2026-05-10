import { Link } from 'react-router-dom'
import { Plus } from 'lucide-react'
import { useI18n } from '../../i18n'
import { Card } from '../../shared/ui/Card'

const templates = [
  {
    id: 1,
    name: 'Sigmoid Dynamic Balance',
    description:
      'BTC spot accumulation with adaptive rebalancing',
    symbol: 'BTCUSDT',
    isSpot: true,
  },
]

export function TemplatesPage() {
  const { t } = useI18n()

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-lg font-semibold text-slate-200">
          {t('template.title')}
        </h1>
        <p className="text-sm text-slate-500 mt-1">
          {t('template.description')}
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        {templates.map((tpl) => (
          <Card key={tpl.id} className="flex flex-col">
            <div className="flex items-center gap-2 mb-2">
              <h3 className="text-sm font-medium text-slate-200">
                {tpl.name}
              </h3>
              {tpl.isSpot && (
                <span className="px-2 py-0.5 rounded-full text-[10px] font-medium bg-qs-accent/10 text-qs-accent">
                  {t('common.spot')}
                </span>
              )}
            </div>
            <p className="text-xs text-slate-500 mb-1">{tpl.symbol}</p>
            <p className="text-sm text-slate-400 flex-1">{tpl.description}</p>
            <Link
              to={`/instances/new?template=${tpl.id}`}
              className="mt-4 flex items-center justify-center gap-2 py-2 rounded-lg bg-qs-accent text-slate-900 text-sm font-semibold hover:brightness-110 transition-all"
            >
              <Plus className="w-4 h-4" />
              {t('template.create_from')}
            </Link>
          </Card>
        ))}
      </div>
    </div>
  )
}
