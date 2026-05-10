interface StatusBadgeProps {
  status: string
  t?: (key: string) => string
}

const statusConfig: Record<string, { color: string; dotColor: string; labelKey: string }> = {
  RUNNING: { color: 'text-qs-safe', dotColor: 'bg-qs-safe', labelKey: 'instance.running' },
  STOPPED: { color: 'text-qs-text-muted', dotColor: 'bg-slate-500', labelKey: 'instance.stopped' },
  ERROR: { color: 'text-qs-danger', dotColor: 'bg-qs-danger', labelKey: 'instance.error' },
  running: { color: 'text-qs-safe', dotColor: 'bg-qs-safe', labelKey: 'instance.running' },
  stopped: { color: 'text-qs-text-muted', dotColor: 'bg-slate-500', labelKey: 'instance.stopped' },
  error: { color: 'text-qs-danger', dotColor: 'bg-qs-danger', labelKey: 'instance.error' },
}

export function StatusBadge({ status, t }: StatusBadgeProps) {
  const cfg = statusConfig[status] || statusConfig['STOPPED']
  const label = t ? t(cfg.labelKey) : status

  return (
    <span className={`inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium ${cfg.color} bg-white/[0.04]`}>
      <span className={`w-1.5 h-1.5 rounded-full ${cfg.dotColor}`} />
      {label}
    </span>
  )
}
