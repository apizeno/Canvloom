import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  Activity,
  AlertTriangle,
  CheckCircle2,
  Loader2,
  RotateCcw,
  Square,
  X,
  XCircle,
} from 'lucide-react'
import { cancelTask, retryTask, type TaskItem, type TaskStatus } from '../../api/client'
import { useT, type TranslationKey } from '../../i18n'

interface TaskCenterProps {
  open: boolean
  tasks: TaskItem[]
  onClose: () => void
  onSelectNode: (nodeId: string) => void
}

const STATUS_BADGE: Record<TaskStatus, string> = {
  queued: 'bg-neutral-500/15 text-[var(--cv-text-muted)]',
  submitting: 'bg-sky-500/15 text-sky-500',
  polling: 'bg-violet-500/15 text-violet-500',
  succeeded: 'bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]',
  failed: 'bg-rose-500/15 text-rose-500',
  unknown: 'bg-amber-500/15 text-amber-500',
  cancel_requested: 'bg-amber-500/15 text-amber-500',
  canceled: 'bg-neutral-500/15 text-[var(--cv-text-muted)]',
}

export function TaskCenter({
  open,
  tasks,
  onClose,
  onSelectNode,
}: TaskCenterProps) {
  const t = useT()
  const queryClient = useQueryClient()

  const cancelMut = useMutation({
    mutationFn: cancelTask,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['tasks'] })
    },
  })

  const retryMut = useMutation({
    mutationFn: ({ id, force }: { id: string; force: boolean }) =>
      retryTask(id, force),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['tasks'] })
    },
  })

  if (!open) return null

  const handleRetry = (task: TaskItem) => {
    if (task.status === 'unknown' && !task.upstreamTaskId) {
      if (!window.confirm(t('tasks.forceConfirm'))) return
      retryMut.mutate({ id: task.id, force: true })
      return
    }
    retryMut.mutate({ id: task.id, force: false })
  }

  return (
    <section className="flex h-56 shrink-0 flex-col border-t border-[var(--cv-border)] bg-[var(--cv-surface)]">
      <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-4 py-2">
        <div className="flex items-center gap-2">
          <Activity className="h-3.5 w-3.5 text-violet-500" />
          <h3 className="text-xs font-semibold text-[var(--cv-text)]">
            {t('tasks.title')} ({tasks.length})
          </h3>
        </div>
        <button
          type="button"
          onClick={onClose}
          className="rounded p-1 text-[var(--cv-text-muted)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
        >
          <X className="h-3.5 w-3.5" />
        </button>
      </div>

      <div className="flex-1 overflow-y-auto p-3">
        {tasks.length === 0 ? (
          <div className="flex h-full items-center justify-center text-xs text-[var(--cv-text-muted)]">
            {t('tasks.empty')}
          </div>
        ) : (
          <div className="space-y-2">
            {tasks.map((task) => {
              const isActive =
                task.status === 'queued' ||
                task.status === 'submitting' ||
                task.status === 'polling'
              const canRetry =
                task.status === 'failed' ||
                task.status === 'canceled' ||
                task.status === 'unknown'
              const statusKey = `tasks.status.${task.status}` as TranslationKey

              return (
                <div
                  key={task.id}
                  onClick={() => onSelectNode(task.nodeId)}
                  className="flex cursor-pointer items-center justify-between gap-3 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-3 py-2 transition hover:border-[var(--cv-text-muted)]"
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <span
                        className={`inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[10px] font-medium ${STATUS_BADGE[task.status]}`}
                      >
                        {isActive && <Loader2 className="h-2.5 w-2.5 animate-spin" />}
                        {task.status === 'succeeded' && <CheckCircle2 className="h-2.5 w-2.5" />}
                        {task.status === 'failed' && <XCircle className="h-2.5 w-2.5" />}
                        {task.status === 'unknown' && <AlertTriangle className="h-2.5 w-2.5" />}
                        <span>{t(statusKey)}</span>
                      </span>
                      <span className="truncate font-mono text-[11px] font-medium text-[var(--cv-text)]">
                        {task.modelId}
                      </span>
                      <span className="truncate text-[10px] text-[var(--cv-text-muted)]">
                        {task.nodeId}
                      </span>
                      {task.upstreamTaskId && (
                        <span className="truncate rounded bg-[var(--cv-hover)] px-1 py-0.5 font-mono text-[10px] text-[var(--cv-text-muted)]">
                          {task.upstreamTaskId}
                        </span>
                      )}
                    </div>

                    {isActive && (
                      <div className="mt-1.5 h-1 w-48 overflow-hidden rounded-full bg-[var(--cv-border)]">
                        <div
                          className="h-full rounded-full bg-violet-500 transition-all"
                          style={{ width: `${Math.max(6, task.progress)}%` }}
                        />
                      </div>
                    )}

                    {task.errorMessage && (
                      <p className="mt-1 truncate text-[11px] text-rose-500">
                        {task.errorMessage}
                      </p>
                    )}
                  </div>

                  <div
                    className="flex shrink-0 items-center gap-1.5"
                    onClick={(e) => e.stopPropagation()}
                  >
                    {isActive && (
                      <button
                        type="button"
                        onClick={() => cancelMut.mutate(task.id)}
                        className="inline-flex items-center gap-1 rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-1 text-[11px] text-[var(--cv-text-secondary)] transition hover:bg-rose-500/10 hover:text-rose-500"
                      >
                        <Square className="h-2.5 w-2.5 fill-current" />
                        <span>{t('tasks.cancel')}</span>
                      </button>
                    )}
                    {canRetry && (
                      <button
                        type="button"
                        onClick={() => handleRetry(task)}
                        className={`inline-flex items-center gap-1 rounded border px-2 py-1 text-[11px] transition ${
                          task.status === 'unknown' && !task.upstreamTaskId
                            ? 'border-amber-500/40 bg-amber-500/10 text-amber-500 hover:bg-amber-500/20'
                            : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text)] hover:bg-[var(--cv-hover)]'
                        }`}
                      >
                        <RotateCcw className="h-3 w-3" />
                        <span>
                          {task.status === 'unknown' && !task.upstreamTaskId
                            ? t('tasks.forceRetry')
                            : t('tasks.retry')}
                        </span>
                      </button>
                    )}
                  </div>
                </div>
              )
            })}
          </div>
        )}
      </div>
    </section>
  )
}
