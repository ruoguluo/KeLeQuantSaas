import { useEffect, useState } from 'react'
import type { ReactNode } from 'react'
import { useAuthStore } from '../stores/authStore'
import { authApi } from '../shared/services/auth'
import { ApiRequestError } from '../shared/services/api'
import { Loader2 } from 'lucide-react'

export function AuthProvider({ children }: { children: ReactNode }) {
  const [ready, setReady] = useState(false)
  const token = useAuthStore((s) => s.token)
  const login = useAuthStore((s) => s.login)
  const logout = useAuthStore((s) => s.logout)
  const setLoading = useAuthStore((s) => s.setLoading)

  useEffect(() => {
    let cancelled = false

    async function init() {
      if (!token) {
        setLoading(false)
        setReady(true)
        return
      }

      try {
        const data = await authApi.me()
        if (!cancelled) {
          login(token, data as { id: number; email: string; role: string; plan: string })
        }
      } catch (err) {
        if (!cancelled) {
          if (err instanceof ApiRequestError && err.status === 401) {
            logout()
          } else {
            // Network error or other — keep token but mark as not loading
            setLoading(false)
          }
        }
      } finally {
        if (!cancelled) setReady(true)
      }
    }

    init()
    return () => { cancelled = true }
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  if (!ready) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-[#020617]">
        <Loader2 className="w-8 h-8 text-qs-accent animate-spin" />
      </div>
    )
  }

  return <>{children}</>
}
