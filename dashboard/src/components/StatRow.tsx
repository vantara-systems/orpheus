import React from "react"

export interface StatItem {
  label: string
  value: React.ReactNode
  loading?: boolean
}

export interface StatRowProps {
  stats: StatItem[]
  className?: string
}

export function StatRow({ stats, className = "" }: StatRowProps) {
  return (
    <div
      className={`grid grid-cols-1 sm:grid-cols-3 divide-y sm:divide-y-0 sm:divide-x divide-[var(--color-border)] ${className}`}
    >
      {stats.map((stat) => (
        <div key={stat.label} className="p-5 sm:p-6">
          <div className="text-xs font-medium text-[var(--color-muted)]">{stat.label}</div>
          {stat.loading ? (
            <div className="mt-2 h-7 w-20 bg-[var(--color-border)] animate-pulse rounded" />
          ) : (
            <div className="mt-1 text-2xl font-semibold tracking-tight text-[var(--color-text)] tabular-nums">
              {stat.value}
            </div>
          )}
        </div>
      ))}
    </div>
  )
}

export default StatRow
