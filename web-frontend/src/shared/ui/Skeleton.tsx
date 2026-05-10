export function CardSkeleton({ className = '' }: { className?: string }) {
  return (
    <div className={`border border-white/[0.04] bg-slate-800/40 rounded-xl p-4 animate-pulse ${className}`}>
      <div className="h-4 bg-slate-700/50 rounded w-1/3 mb-3" />
      <div className="h-8 bg-slate-700/50 rounded w-2/3 mb-2" />
      <div className="h-3 bg-slate-700/50 rounded w-1/2" />
    </div>
  )
}

export function ChartSkeleton({ className = '' }: { className?: string }) {
  return (
    <div className={`border border-white/[0.04] bg-slate-800/40 rounded-xl p-4 animate-pulse ${className}`}>
      <div className="h-4 bg-slate-700/50 rounded w-1/4 mb-4" />
      <div className="h-48 bg-slate-700/30 rounded" />
    </div>
  )
}

export function TableSkeleton({ rows = 5, className = '' }: { rows?: number; className?: string }) {
  return (
    <div className={`space-y-2 ${className}`}>
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="h-10 bg-slate-800/40 rounded animate-pulse" />
      ))}
    </div>
  )
}
