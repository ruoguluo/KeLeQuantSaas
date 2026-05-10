import { Outlet } from 'react-router-dom'

export function AuthScaffold() {
  return (
    <div className="min-h-screen bg-[#020617] flex items-center justify-center relative overflow-hidden">
      {/* Subtle radial gradient glow */}
      <div className="absolute inset-0 bg-[radial-gradient(ellipse_at_center,rgba(45,212,191,0.06)_0%,transparent_70%)]" />
      <div className="relative z-10 w-full px-4">
        <Outlet />
      </div>
    </div>
  )
}
