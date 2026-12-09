import { useState } from "react"
import AppShell from "./components/AppShell"
import Panel from "./components/Panel"
import StatRow from "./components/StatRow"
import { SkeletonRow } from "./components/SkeletonRow"
import { UPTIME_WINDOWS, type ProjectWithUptime, type UptimeWindow } from "./types"
import { formatUptime } from "./format"
import UptimeStrip from "./UptimeStrip"
import { useOverviewData } from "./useOverviewData"

export default function Overview() {
  const [range, setRange] = useState<UptimeWindow>("24h")
  const { projects, summary, loading, error, refetch } = useOverviewData(range)
  const current = UPTIME_WINDOWS.find((w) => w.value === range)!

  return (
    <AppShell currentRoute="overview">
      {error && (
        <div className="mb-6 rounded-xl border border-[var(--color-error-border)] bg-[var(--color-error-bg)] p-4 flex items-center justify-between">
          <div className="text-sm text-[var(--color-error-text)]">
            <span className="font-semibold">Failed to load overview data:</span> {error}
          </div>
          <button
            type="button"
            onClick={() => void refetch()}
            className="px-3 py-1.5 text-xs font-medium rounded-lg bg-[var(--color-panel)] border border-[var(--color-error-border)] text-[var(--color-error-text)] hover:bg-[var(--color-error-bg)] focus:outline-none focus:ring-2 focus:ring-[var(--color-error-border)] cursor-pointer"
          >
            Retry
          </button>
        </div>
      )}

      <div role="group" aria-label="Time range" className="mb-3 flex justify-end gap-1">
        {UPTIME_WINDOWS.map((w) => (
          <button
            key={w.value}
            type="button"
            aria-pressed={range === w.value}
            onClick={() => setRange(w.value)}
            className={`px-3 py-1 text-xs font-medium rounded-lg border border-[var(--color-border)] cursor-pointer focus:outline-none focus:ring-1 focus:ring-[var(--color-muted)] ${range === w.value ? "bg-[var(--color-hover)] text-[var(--color-text)]" : "text-[var(--color-muted)] hover:bg-[var(--color-hover)]"}`}
          >
            {w.label}
          </button>
        ))}
      </div>

      <Panel>
        {/* Summary Row */}
        <StatRow
          stats={[
            {
              label: "Operational",
              value: summary.operational.formatted,
              loading,
            },
            {
              label: "Open incidents",
              value: summary.openIncidents,
              loading,
            },
            {
              label: "Median response",
              value: summary.medianResponseMs !== null ? `${summary.medianResponseMs} ms` : "—",
              loading,
            },
          ]}
        />

        {/* Project Rows or Loading / Empty States */}
        <div className="border-t border-[var(--color-border)]">
          {loading ? (
            <SkeletonRow count={3} />
          ) : projects.length === 0 ? (
            <div className="py-16 px-4 text-center">
              <div className="text-base font-semibold text-[var(--color-text)]">No projects yet</div>
              <p className="mt-1 text-sm text-[var(--color-muted)]">
                Start monitoring services by importing them from Cloudflare
              </p>
              <div className="mt-5">
                <a
                  href="#/import"
                  className="inline-flex items-center justify-center px-4 py-2 text-sm font-medium text-[var(--color-panel)] bg-[var(--color-text)] hover:opacity-90 rounded-lg shadow-xs focus:outline-none focus:ring-2 focus:ring-[var(--color-muted)] transition-opacity"
                >
                  Import Cloudflare
                </a>
              </div>
            </div>
          ) : (
            <div className="divide-y divide-[var(--color-border)]">
              {projects.map((project) => (
                <ProjectRow key={project.id} project={project} windowLabel={current.label} />
              ))}
            </div>
          )}
        </div>

        {/* Footer Line: Legend */}
        <div className="border-t border-[var(--color-border)] bg-[var(--color-hover)] px-5 py-3 text-xs text-[var(--color-muted)] flex flex-col sm:flex-row sm:items-center justify-between gap-2">
          <div>Each bar is a {current.bar} window · grey = no data · degraded = failed or slower than 2 s</div>
          <div className="flex items-center gap-4">
            <span className="inline-flex items-center gap-1.5">
              <span className="w-2.5 h-2.5 rounded-full bg-[var(--color-chart-up)]" />
              Up
            </span>
            <span className="inline-flex items-center gap-1.5">
              <span className="w-2.5 h-2.5 rounded-full bg-[var(--color-warning)]" />
              Degraded
            </span>
            <span className="inline-flex items-center gap-1.5">
              <span className="w-2.5 h-2.5 rounded-full bg-[var(--color-chart-down)]" />
              Down
            </span>
            <span className="inline-flex items-center gap-1.5">
              <span className="w-2.5 h-2.5 rounded-full bg-[var(--color-chart-nodata)]" />
              No data
            </span>
          </div>
        </div>
      </Panel>
    </AppShell>
  )
}

function ProjectRow({ project, windowLabel }: { project: ProjectWithUptime; windowLabel: string }) {
  const hasChecks = project.uptime?.buckets.some((b) => b.checks > 0) ?? false
  const uptimePct = hasChecks ? project.uptime!.uptime_percent : null
  const uptimeText = formatUptime(uptimePct)
  const uptimeColor =
    uptimePct === null
      ? "var(--color-muted)"
      : !project.is_up
        ? "var(--color-status-text-down)"
        : uptimePct < 100
          ? "var(--color-warning-text)"
          : "var(--color-text)"

  const responseText =
    project.response_time_ms !== null && project.response_time_ms !== undefined
      ? `${project.response_time_ms} ms`
      : "—"

  return (
    <div className="p-4 sm:p-5 flex flex-col md:flex-row md:items-center justify-between gap-3 md:gap-4 hover:bg-[var(--color-hover)] transition-colors">
      {/* Project name & response time */}
      <div className="w-full md:w-48 shrink-0 flex items-center justify-between md:block">
        <div>
          <a
            href={`#/projects/${project.id}`}
            className="font-semibold text-sm sm:text-base text-[var(--color-text)] hover:underline focus:outline-none focus:ring-1 focus:ring-[var(--color-muted)] rounded"
          >
            {project.name}
          </a>
          <div className="text-xs text-[var(--color-muted)] mt-0.5">{responseText}</div>
        </div>

        {/* On mobile (<768px), display uptime % on the header row as well */}
        <div
          className="md:hidden font-semibold text-sm tabular-nums"
          style={{ color: uptimeColor }}
        >
          {uptimeText}
        </div>
      </div>

      {/* Uptime Strip in the middle */}
      <div className="flex-1 flex items-center justify-start md:justify-center overflow-x-auto py-1">
        <UptimeStrip
          projectName={project.name}
          windowLabel={windowLabel}
          uptimePercent={uptimePct ?? 0}
          buckets={project.uptime?.buckets}
        />
      </div>

      {/* Uptime % text right-aligned (desktop) */}
      <div
        className="hidden md:block w-20 text-right shrink-0 font-semibold text-sm sm:text-base tabular-nums"
        style={{ color: uptimeColor }}
      >
        {uptimeText}
      </div>
    </div>
  )
}
