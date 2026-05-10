export type AppFeature = 'dashboard' | 'strategies' | 'agents' | 'backtesting' | 'settings'

// In dev mode all features are enabled
let appRole = 'dev'

export function setAppRole(role: string) { appRole = role }

export function hasFeature(feature?: string): boolean {
  if (!feature) return true
  if (appRole === 'dev') return true
  if (appRole === 'lab') return ['strategies', 'backtesting'].includes(feature)
  return false
}
