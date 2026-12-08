// null means no checks, which is neither healthy nor failing
export function formatUptime(pct: number | null): string {
  if (pct === null) return "—"
  return Number.isInteger(pct) ? `${pct}%` : `${pct.toFixed(1)}%`
}
