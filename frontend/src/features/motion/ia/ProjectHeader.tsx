import { CheckCircle2, Clock, FolderKanban, Layers } from 'lucide-react'
import type { WorkflowStageId } from '../motionStudioStore'

interface ProjectHeaderProps {
  locale: 'zh' | 'en'
  projectTitle: string
  sourceLabel: string
  versionNumber: number
  hasUnsavedChanges: boolean
  lastSavedAt: string | null
  workflowStage: WorkflowStageId
}

const STAGES: { id: WorkflowStageId; zh: string; en: string }[] = [
  { id: 'source', zh: '选择来源', en: 'Source' },
  { id: 'content', zh: '填写内容', en: 'Content' },
  { id: 'preview', zh: '预览', en: 'Preview' },
  { id: 'edit', zh: '编辑', en: 'Edit' },
  { id: 'export', zh: '导出', en: 'Export' },
]

function formatSavedTime(iso: string | null, locale: 'zh' | 'en'): string {
  if (!iso) return locale === 'zh' ? '未保存' : 'Not saved'
  try {
    const d = new Date(iso)
    return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })
  } catch {
    return iso
  }
}

export function ProjectHeader({
  locale,
  projectTitle,
  sourceLabel,
  versionNumber,
  hasUnsavedChanges,
  lastSavedAt,
  workflowStage,
}: ProjectHeaderProps) {
  const activeIndex = STAGES.findIndex((s) => s.id === workflowStage)

  return (
    <section
      data-testid="motion-project-header"
      className="space-y-2 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5"
    >
      {/* Top row: project name + version */}
      <div className="flex items-start justify-between gap-2">
        <div className="min-w-0">
          <div className="flex items-center gap-1.5">
            <FolderKanban className="h-3.5 w-3.5 shrink-0 text-[var(--cv-accent)]" />
            <span
              data-testid="motion-project-name"
              className="truncate text-[11px] font-semibold text-[var(--cv-text)]"
            >
              {projectTitle || (locale === 'zh' ? '未命名动效项目' : 'Untitled Motion Project')}
            </span>
          </div>
          <div className="mt-0.5 flex flex-wrap items-center gap-1.5 text-[9.5px] text-[var(--cv-text-muted)]">
            <span
              data-testid="motion-project-source"
              className="inline-flex items-center gap-1 rounded bg-[var(--cv-card)] px-1.5 py-0.5 font-medium text-[var(--cv-text-secondary)]"
            >
              <Layers className="h-2.5 w-2.5" />
              {sourceLabel}
            </span>
            <span
              data-testid="motion-project-version"
              className="rounded bg-[var(--cv-accent-soft)] px-1.5 py-0.5 font-mono font-semibold text-[var(--cv-accent-text)]"
            >
              {versionNumber > 0 ? `v${versionNumber}` : locale === 'zh' ? '草稿' : 'Draft'}
            </span>
          </div>
        </div>

        {/* Save status */}
        <div className="shrink-0 text-right">
          <span
            data-testid="motion-project-save-status"
            className={`inline-flex items-center gap-1 rounded-full px-1.5 py-0.5 text-[9px] font-medium ${
              hasUnsavedChanges
                ? 'bg-amber-500/15 text-amber-500'
                : 'bg-emerald-500/15 text-emerald-500'
            }`}
          >
            {hasUnsavedChanges ? (
              <>
                <Clock className="h-2.5 w-2.5" />
                {locale === 'zh' ? '未保存' : 'Unsaved'}
              </>
            ) : (
              <>
                <CheckCircle2 className="h-2.5 w-2.5" />
                {locale === 'zh' ? '已同步' : 'Synced'}
              </>
            )}
          </span>
          <div className="mt-0.5 font-mono text-[8.5px] text-[var(--cv-text-muted)]">
            {formatSavedTime(lastSavedAt, locale)}
          </div>
        </div>
      </div>

      {/* Workflow stage stepper: 选择来源 → 填写内容 → 预览 → 编辑 → 导出 */}
      <div
        data-testid="motion-workflow-stepper"
        data-stage={workflowStage}
        className="flex items-center justify-between gap-0.5 border-t border-[var(--cv-border)] pt-1.5"
      >
        {STAGES.map((st, idx) => {
          const isCurrent = st.id === workflowStage
          const isDone = idx < activeIndex
          return (
            <div
              key={st.id}
              data-testid={`motion-stage-${st.id}`}
              data-active={isCurrent ? 'true' : 'false'}
              className={`flex items-center gap-0.5 text-[9px] ${
                isCurrent
                  ? 'font-bold text-[var(--cv-accent-text)]'
                  : isDone
                    ? 'font-medium text-[var(--cv-text-secondary)]'
                    : 'text-[var(--cv-text-muted)]'
              }`}
            >
              <span
                className={`inline-block h-1.5 w-1.5 rounded-full ${
                  isCurrent
                    ? 'bg-[var(--cv-accent)]'
                    : isDone
                      ? 'bg-emerald-500'
                      : 'bg-[var(--cv-border)]'
                }`}
              />
              <span>{locale === 'zh' ? st.zh : st.en}</span>
            </div>
          )
        })}
      </div>
    </section>
  )
}
