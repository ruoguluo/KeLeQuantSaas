import { LogOut } from 'lucide-react'
import { useAuthStore } from '../stores/authStore'
import { useSystemStore } from '../stores/systemStore'
import { useI18n } from '../i18n'

export function Topbar() {
  const { t } = useI18n()
  const user = useAuthStore((s) => s.user)
  const logout = useAuthStore((s) => s.logout)
  const agentConnected = useSystemStore((s) => s.agentConnected)

  return (
    <header className="h-16 flex items-center justify-end px-4 lg:px-6 border-b border-white/[0.04] shrink-0">
      <div className="flex items-center gap-4">
        {/* Agent status dot */}
        <div className="flex items-center gap-2">
          <span
            className={`w-2 h-2 rounded-full ${agentConnected ? 'bg-qs-safe' : 'bg-slate-600'}`}
          />
          <span className="text-xs text-slate-500 hidden sm:block">
            {agentConnected ? t('agent.connected') : t('agent.disconnected')}
          </span>
        </div>

        {/* User email */}
        {user && (
          <span className="text-sm text-slate-400">{user.email}</span>
        )}

        {/* Logout */}
        <button
          onClick={logout}
          className="text-slate-500 hover:text-slate-300 transition-colors p-2 rounded-lg hover:bg-white/[0.04]"
          title={t('common.logout')}
        >
          <LogOut className="w-4 h-4" />
        </button>
      </div>
    </header>
  )
}
