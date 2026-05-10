import {
  LayoutDashboard, BookOpen, Layers, Dna,
  Radio, LineChart, Settings
} from 'lucide-react'
import type { LucideIcon } from 'lucide-react'

export interface NavItem {
  to: string
  labelKey: string
  icon: LucideIcon
  placement: 'main' | 'footer'
  feature?: string
  end?: boolean
}

export const navItems: NavItem[] = [
  { to: '/', labelKey: 'nav.dashboard', icon: LayoutDashboard, placement: 'main', end: true },
  { to: '/templates', labelKey: 'nav.templates', icon: BookOpen, placement: 'main' },
  { to: '/instances', labelKey: 'nav.instances', icon: Layers, placement: 'main' },
  { to: '/evolution', labelKey: 'nav.evolution', icon: Dna, placement: 'main', feature: 'strategies' },
  { to: '/agents', labelKey: 'nav.agents', icon: Radio, placement: 'main' },
  { to: '/backtesting', labelKey: 'nav.backtesting', icon: LineChart, placement: 'main', feature: 'backtesting' },
  { to: '/settings', labelKey: 'nav.settings', icon: Settings, placement: 'footer' },
]
