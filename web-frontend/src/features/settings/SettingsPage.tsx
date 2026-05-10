import { useI18n } from '../../i18n'
import { useAuthStore } from '../../stores/authStore'
import { Card } from '../../shared/ui/Card'

export function SettingsPage() {
  const { t, locale, setLocale } = useI18n()
  const user = useAuthStore((s) => s.user)

  return (
    <div className="max-w-2xl space-y-6">
      <h1 className="text-lg font-semibold text-slate-200">
        {t('settings.title')}
      </h1>

      {/* Account info */}
      <Card>
        <h2 className="text-sm font-medium text-slate-400 mb-4">
          {t('settings.account')}
        </h2>
        <div className="space-y-3">
          <InfoRow label={t('settings.email')} value={user?.email ?? '—'} />
          <InfoRow label={t('settings.role')} value={user?.role ?? '—'} />
          <InfoRow label={t('settings.plan')} value={user?.plan ?? '—'} />
        </div>
      </Card>

      {/* Language switcher */}
      <Card>
        <h2 className="text-sm font-medium text-slate-400 mb-4">
          {t('settings.language')}
        </h2>
        <div className="flex gap-2">
          <button
            onClick={() => setLocale('zh')}
            className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
              locale === 'zh'
                ? 'bg-qs-accent/10 text-qs-accent border border-qs-accent/30'
                : 'text-slate-400 border border-slate-700 hover:text-slate-200'
            }`}
          >
            {t('settings.chinese')}
          </button>
          <button
            onClick={() => setLocale('en')}
            className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
              locale === 'en'
                ? 'bg-qs-accent/10 text-qs-accent border border-qs-accent/30'
                : 'text-slate-400 border border-slate-700 hover:text-slate-200'
            }`}
          >
            {t('settings.english')}
          </button>
        </div>
      </Card>
    </div>
  )
}

function InfoRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-center justify-between py-2 border-b border-white/[0.04] last:border-0">
      <span className="text-sm text-slate-500">{label}</span>
      <span className="text-sm text-slate-200">{value}</span>
    </div>
  )
}
