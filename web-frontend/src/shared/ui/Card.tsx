import type { HTMLAttributes } from 'react'

interface CardProps extends HTMLAttributes<HTMLDivElement> {
  children: React.ReactNode
}

export function Card({ children, className = '', ...props }: CardProps) {
  return (
    <div
      className={`border border-white/[0.04] bg-slate-900/20 backdrop-blur-sm rounded-xl p-4 ${className}`}
      {...props}
    >
      {children}
    </div>
  )
}
