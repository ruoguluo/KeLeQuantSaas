import { Navigate, Outlet } from 'react-router-dom'
import { useAuthStore } from '../stores/authStore'
import { Sidebar } from './Sidebar'
import { Topbar } from './Topbar'

export function AppShell() {
  const token = useAuthStore((s) => s.token)
  const loading = useAuthStore((s) => s.loading)

  // While auth is initializing, don't redirect
  if (loading) return null

  // Not authenticated — redirect to login
  if (!token) return <Navigate to="/login" replace />

  return (
    <div className="flex h-screen bg-[#020617]">
      <Sidebar />
      <div className="flex flex-col flex-1 min-w-0">
        <Topbar />
        <main className="flex-1 overflow-y-auto custom-scrollbar">
          <div className="max-w-[1800px] mx-auto p-4 lg:p-6">
            <Outlet />
          </div>
        </main>
      </div>
    </div>
  )
}
