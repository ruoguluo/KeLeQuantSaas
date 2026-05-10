import { Activity } from 'lucide-react'
import { NavLink } from 'react-router-dom'
import { navItems } from '../shared/config/navigation'
import { hasFeature } from '../shared/config/features'
import { useI18n } from '../i18n'

export function Sidebar() {
  const { t } = useI18n()

  const mainItems = navItems.filter((n) => n.placement === 'main' && hasFeature(n.feature))
  const footerItems = navItems.filter((n) => n.placement === 'footer' && hasFeature(n.feature))

  return (
    <aside className="flex flex-col h-screen w-16 lg:w-64 border-r border-white/[0.04] bg-[#0a0d12] shrink-0">
      {/* Brand */}
      <div className="flex items-center gap-3 px-4 h-16 border-b border-white/[0.04]">
        <Activity className="w-7 h-7 text-qs-warm shrink-0" />
        <span className="hidden lg:block text-lg font-semibold text-slate-200 tracking-tight">
          QuantSaaS
        </span>
      </div>

      {/* Main nav */}
      <nav className="flex-1 py-3 overflow-y-auto custom-scrollbar">
        {mainItems.map((item) => (
          <SidebarLink key={item.to} item={item} t={t} />
        ))}
      </nav>

      {/* Footer nav */}
      <div className="border-t border-white/[0.04] py-3">
        {footerItems.map((item) => (
          <SidebarLink key={item.to} item={item} t={t} />
        ))}
      </div>
    </aside>
  )
}

function SidebarLink({
  item,
  t,
}: {
  item: (typeof navItems)[number]
  t: (key: string) => string
}) {
  const Icon = item.icon
  return (
    <NavLink
      to={item.to}
      end={item.end}
      className={({ isActive }) =>
        [
          'flex items-center gap-3 px-4 py-2.5 mx-2 rounded-lg transition-colors text-sm',
          isActive
            ? 'text-qs-accent border-l-2 border-qs-accent bg-qs-accent/[0.06]'
            : 'text-slate-500 hover:text-slate-300',
        ].join(' ')
      }
    >
      <Icon className="w-5 h-5 shrink-0" />
      <span className="hidden lg:block">{t(item.labelKey)}</span>
    </NavLink>
  )
}
