import { useQuery } from '@tanstack/react-query'
import { BarChart3, X } from 'lucide-react'
import { fetchUsage } from '../../api/client'
import { useT } from '../../i18n'

interface UsageModalProps {
  open: boolean
  onClose: () => void
}

export function UsageModal({ open, onClose }: UsageModalProps) {
  const t = useT()
  const usageQuery = useQuery({
    queryKey: ['usage'],
    queryFn: fetchUsage,
    enabled: open,
  })

  if (!open) return null

  const summary = usageQuery.data?.summary
  const records = usageQuery.data?.records ?? []

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4 backdrop-blur-sm"
      style={{ backgroundColor: 'var(--cv-overlay)' }}
    >
      <div className="flex max-h-[85vh] w-full max-w-3xl flex-col overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-surface)] shadow-2xl">
        <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-5 py-3.5">
          <div className="flex items-center gap-2">
            <BarChart3 className="h-4 w-4 text-[var(--cv-accent)]" />
            <h2 className="text-sm font-semibold text-[var(--cv-text)]">
              {t('usage.title')}
            </h2>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded p-1 text-[var(--cv-text-muted)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="flex-1 space-y-4 overflow-y-auto p-5">
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <div className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-3.5">
              <div className="text-[11px] text-[var(--cv-text-muted)]">
                {t('usage.totalRequests')}
              </div>
              <div className="mt-1 font-mono text-lg font-semibold text-[var(--cv-text)]">
                {summary?.totalRequests ?? 0}
              </div>
            </div>
            <div className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-3.5">
              <div className="text-[11px] text-[var(--cv-text-muted)]">
                {t('usage.totalTokens')}
              </div>
              <div className="mt-1 font-mono text-lg font-semibold text-[var(--cv-text)]">
                {(summary?.totalTokens ?? 0).toLocaleString()}
              </div>
            </div>
            <div className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-3.5">
              <div className="text-[11px] text-[var(--cv-text-muted)]">
                {t('usage.estimatedCost')}
              </div>
              <div className="mt-1 font-mono text-lg font-semibold text-[var(--cv-accent-text)]">
                ${(summary?.estimatedCostUsd ?? 0).toFixed(4)}
              </div>
              {(summary?.unknownCostCount ?? 0) > 0 && (
                <div className="mt-0.5 text-[10px] text-[var(--cv-text-muted)]">
                  {summary?.unknownCostCount} {t('usage.unknownNote')}
                </div>
              )}
            </div>
          </div>

          {records.length === 0 ? (
            <div className="rounded-lg border border-dashed border-[var(--cv-border)] bg-[var(--cv-card)] p-8 text-center text-xs text-[var(--cv-text-muted)]">
              {t('usage.empty')}
            </div>
          ) : (
            <div className="space-y-1.5">
              {records.map((r) => (
                <div
                  key={r.id}
                  className="flex items-center justify-between gap-3 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-3 py-2 text-xs"
                >
                  <div className="flex min-w-0 items-center gap-2">
                    <span className="rounded bg-[var(--cv-hover)] px-1.5 py-0.5 text-[10px] uppercase text-[var(--cv-text-muted)]">
                      {r.modality}
                    </span>
                    <span className="rounded bg-[var(--cv-accent-soft)] px-1.5 py-0.5 text-[10px] uppercase text-[var(--cv-accent-text)]">
                      {r.routeMode}
                    </span>
                    <span className="truncate font-mono text-[11px] text-[var(--cv-text)]">
                      {r.modelId}
                    </span>
                    <span className="truncate text-[11px] text-[var(--cv-text-muted)]">
                      {r.providerName}
                    </span>
                  </div>

                  <div className="flex shrink-0 items-center gap-3 font-mono text-[11px] text-[var(--cv-text-muted)]">
                    {r.totalTokens > 0 && <span>{r.totalTokens} tok</span>}
                    {r.durationMs > 0 && <span>{r.durationMs}ms</span>}
                    <span>
                      {r.billingMode === 'estimated'
                        ? `$${r.estimatedCostUsd.toFixed(4)}`
                        : '—'}
                    </span>
                    <span
                      className={
                        r.status === 'succeeded' || r.status === 'queued'
                          ? 'text-[var(--cv-accent-text)]'
                          : 'text-rose-500'
                      }
                    >
                      {r.status}
                    </span>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
