export type BucketStatus = "up" | "degraded" | "down" | "no_data"

export interface UptimeBucket {
  start: string
  end: string
  status: BucketStatus
  checks: number
  failed: number
}

export interface ProjectUptime {
  project_id: string
  uptime_percent: number
  buckets: UptimeBucket[]
}

export interface Project {
  id: string
  name: string
  url: string
  cloudflare_zone_id?: string | null
  cloudflare_account_id?: string | null
  cloudflare_worker_name?: string | null
  is_up: boolean
  last_checked_at: string | null
  response_time_ms: number | null
  uptime_24h_percent: number
}

export interface Incident {
  id: number
  project_id: string
  type: string
  started_at: string
  resolved_at: string | null
  description: string | null
}

export interface ProjectWithUptime extends Project {
  uptime?: ProjectUptime
}

export interface OverviewSummary {
  operational: {
    up: number
    total: number
    formatted: string
  }
  openIncidents: number
  medianResponseMs: number | null
}

export interface OverviewDataState {
  projects: ProjectWithUptime[]
  summary: OverviewSummary
  loading: boolean
  error: string | null
  refetch: () => Promise<void>
}

export type UptimeWindow = "1h" | "24h" | "7d" | "30d"

export const UPTIME_WINDOWS: { value: UptimeWindow; label: string; bar: string }[] = [
  { value: "1h", label: "1h", bar: "1 min" },
  { value: "24h", label: "24h", bar: "24 min" },
  { value: "7d", label: "7d", bar: "2.8 h" },
  { value: "30d", label: "30d", bar: "12 h" },
]
