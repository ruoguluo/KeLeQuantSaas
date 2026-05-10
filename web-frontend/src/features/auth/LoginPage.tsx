import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { Activity, Loader2 } from 'lucide-react'
import { useI18n } from '../../i18n'
import { useAuthStore } from '../../stores/authStore'
import { authApi } from '../../shared/services/auth'
import { ApiRequestError } from '../../shared/services/api'

export function LoginPage() {
  const { t } = useI18n()
  const navigate = useNavigate()
  const login = useAuthStore((s) => s.login)

  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError('')
    setLoading(true)

    try {
      const data = await authApi.login(email, password)
      login(data.token, data.user)
      navigate('/', { replace: true })
    } catch (err) {
      if (err instanceof ApiRequestError) {
        setError(err.message)
      } else {
        setError('Network error')
      }
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="max-w-[400px] mx-auto">
      <div className="border border-white/[0.06] bg-slate-900/40 backdrop-blur-md rounded-2xl p-8">
        {/* Brand */}
        <div className="flex flex-col items-center mb-8">
          <Activity className="w-10 h-10 text-qs-warm mb-3" />
          <h1 className="text-2xl font-bold text-slate-100">QuantSaaS</h1>
          <p className="text-sm text-slate-500 mt-1">Quantitative Trading Platform</p>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm text-slate-400 mb-1.5">{t('auth.email')}</label>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              disabled={loading}
              className="w-full px-3 py-2.5 rounded-lg bg-slate-900/80 border border-slate-700 text-slate-200 text-sm placeholder-slate-600 focus:outline-none focus:border-qs-accent transition-colors disabled:opacity-50"
              placeholder="you@example.com"
            />
          </div>

          <div>
            <label className="block text-sm text-slate-400 mb-1.5">{t('auth.password')}</label>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              disabled={loading}
              className="w-full px-3 py-2.5 rounded-lg bg-slate-900/80 border border-slate-700 text-slate-200 text-sm placeholder-slate-600 focus:outline-none focus:border-qs-accent transition-colors disabled:opacity-50"
              placeholder="********"
            />
          </div>

          {error && (
            <p className="text-sm text-red-400">{error}</p>
          )}

          <button
            type="submit"
            disabled={loading}
            className="w-full py-2.5 rounded-lg bg-qs-accent text-slate-900 font-semibold text-sm hover:brightness-110 transition-all disabled:opacity-50 flex items-center justify-center gap-2"
          >
            {loading && <Loader2 className="w-4 h-4 animate-spin" />}
            {t('auth.login')}
          </button>
        </form>

        <p className="text-center text-sm text-slate-500 mt-6">
          {t('auth.no_account')}{' '}
          <Link to="/register" className="text-qs-accent hover:underline">
            {t('auth.register')}
          </Link>
        </p>
      </div>
    </div>
  )
}
