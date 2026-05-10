import { useQuery } from '@tanstack/react-query'
import { useI18n } from '../../i18n'
import { systemApi } from '../../shared/services/system'
import { Card } from '../../shared/ui/Card'
import { CardSkeleton } from '../../shared/ui/Skeleton'

interface AgentStatus {
  connected: boolean
  api_configured: boolean
}

export function AgentsPage() {
  const { t } = useI18n()

  const { data: status, isLoading } = useQuery<AgentStatus>({
    queryKey: ['agent-status'],
    queryFn: systemApi.agentStatus,
    refetchInterval: 10000,
  })

  if (isLoading) {
    return (
      <div className="space-y-4 max-w-2xl">
        <CardSkeleton />
        <CardSkeleton />
      </div>
    )
  }

  const connected = status?.connected ?? false
  const apiConfigured = status?.api_configured ?? false

  return (
    <div className="max-w-2xl space-y-6">
      {/* Connection status */}
      <Card>
        <h2 className="text-sm font-medium text-slate-400 mb-4">
          {t('agent.status')}
        </h2>
        <div className="flex items-center gap-4">
          <div className="relative">
            <div
              className={`w-12 h-12 rounded-full flex items-center justify-center ${
                connected ? 'bg-qs-safe/10' : 'bg-slate-700/30'
              }`}
            >
              <div
                className={`w-4 h-4 rounded-full ${
                  connected ? 'bg-qs-safe' : 'bg-slate-600'
                }`}
              />
              {connected && (
                <div className="absolute inset-0 rounded-full bg-qs-safe/20 animate-ping" />
              )}
            </div>
          </div>
          <div>
            <p className="text-base font-medium text-slate-200">
              {connected ? t('agent.connected') : t('agent.disconnected')}
            </p>
            <p className="text-xs text-slate-500 mt-0.5">
              {apiConfigured
                ? t('agent.api_configured')
                : t('agent.api_not_configured')}
            </p>
          </div>
        </div>
      </Card>

      {/* Setup guide */}
      <Card>
        <h2 className="text-sm font-medium text-slate-400 mb-4">
          {t('agent.setup_guide')}
        </h2>
        <div className="space-y-4">
          {[1, 2, 3].map((num) => (
            <div key={num} className="flex gap-3">
              <div className="w-6 h-6 rounded-full bg-qs-accent/10 text-qs-accent flex items-center justify-center shrink-0 text-xs font-semibold">
                {num}
              </div>
              <p className="text-sm text-slate-300 leading-relaxed">
                {t(`agent.step${num}`)}
              </p>
            </div>
          ))}
        </div>
      </Card>
    </div>
  )
}
