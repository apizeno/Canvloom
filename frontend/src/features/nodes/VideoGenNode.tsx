import { memo } from 'react'
import { Handle, Position, type NodeProps } from '@xyflow/react'
import { useQueryClient } from '@tanstack/react-query'
import { AlertTriangle, Download, Film, Loader2, Maximize2, Play } from 'lucide-react'
import type { Provider } from '../../api/client'
import { useT } from '../../i18n'
import {
  useCanvasStore,
  type CanvloomNode,
  type VideoGenNodeData,
} from '../canvas/store'

export const VideoGenNode = memo(function VideoGenNode({
  id,
  data,
  selected,
}: NodeProps<CanvloomNode>) {
  const t = useT()
  const nodeData = data as VideoGenNodeData
  const runVideoNode = useCanvasStore((s) => s.runVideoNode)
  const openLightbox = useCanvasStore((s) => s.openLightbox)
  const queryClient = useQueryClient()

  const isBusy =
    nodeData.status === 'queued' ||
    nodeData.status === 'submitting' ||
    nodeData.status === 'polling'

  const handleRun = (e: React.MouseEvent) => {
    e.stopPropagation()
    if (isBusy) return
    const providers = queryClient.getQueryData<Provider[]>(['providers']) ?? []
    void runVideoNode(id, providers, () => {
      void queryClient.invalidateQueries({ queryKey: ['tasks'] })
    })
  }

  return (
    <div
      className={`group w-[264px] rounded-2xl border bg-[var(--cv-card)] shadow-sm transition ${
        selected
          ? 'border-violet-500 ring-2 ring-violet-500/20'
          : 'border-[var(--cv-border)] hover:border-[var(--cv-text-muted)]'
      }`}
    >
      <Handle
        type="target"
        position={Position.Left}
        className="!h-2.5 !w-2.5 !border-2 !border-[var(--cv-card)] !bg-violet-500"
      />

      {/* Minimal Header */}
      <div className="flex items-center justify-between gap-2 px-3 py-2.5">
        <div className="flex min-w-0 items-center gap-2">
          <Film className="h-3.5 w-3.5 shrink-0 text-violet-500" />
          <span className="truncate text-xs font-medium text-[var(--cv-text)]">
            {nodeData.label || t('node.videoDefault')}
          </span>
        </div>

        <button
          type="button"
          disabled={isBusy}
          onClick={handleRun}
          title={t('node.run')}
          className="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-violet-500/15 text-violet-500 transition hover:bg-violet-500/25 disabled:opacity-60"
        >
          {isBusy ? (
            <Loader2 className="h-3 w-3 animate-spin" />
          ) : (
            <Play className="h-2.5 w-2.5 translate-x-[0.5px] fill-current" />
          )}
        </button>
      </div>

      {/* Clean Video Frame */}
      <div className="px-2 pb-2">
        {nodeData.status === 'unknown' ? (
          <div className="flex items-start gap-2 rounded-xl bg-amber-500/10 px-2.5 py-2 text-[11px] leading-snug text-amber-500">
            <AlertTriangle className="mt-0.5 h-3.5 w-3.5 shrink-0" />
            <span>{nodeData.error || t('tasks.status.unknown')}</span>
          </div>
        ) : nodeData.error ? (
          <p className="rounded-xl bg-rose-500/10 px-2.5 py-2 text-[11px] leading-snug text-rose-500">
            {nodeData.error}
          </p>
        ) : isBusy ? (
          <div className="flex h-28 flex-col items-center justify-center gap-2 rounded-xl bg-[var(--cv-well)] px-4">
            <div className="flex items-center gap-1.5 text-[11px] text-violet-400">
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
              <span>
                {nodeData.status === 'queued'
                  ? t('tasks.status.queued')
                  : nodeData.status === 'submitting'
                    ? t('tasks.status.submitting')
                    : `${t('tasks.status.polling')} ${nodeData.progress ?? 0}%`}
              </span>
            </div>
            <div className="h-1.5 w-full overflow-hidden rounded-full bg-[var(--cv-border)]">
              <div
                className="h-full rounded-full bg-violet-500 transition-all"
                style={{ width: `${Math.max(8, nodeData.progress ?? 8)}%` }}
              />
            </div>
          </div>
        ) : nodeData.assetUrl ? (
          <div className="nodrag relative overflow-hidden rounded-xl bg-[var(--cv-well)]">
            <video
              controls
              src={nodeData.assetUrl}
              className="max-h-48 w-full object-cover"
            />
            <div className="absolute right-2 top-2 flex items-center gap-1 opacity-0 transition group-hover:opacity-100">
              <button
                type="button"
                onClick={(e) => {
                  e.stopPropagation()
                  openLightbox({
                    type: 'video',
                    url: nodeData.assetUrl!,
                    title: nodeData.label || t('node.videoDefault'),
                    fileName: nodeData.label || 'video.mp4',
                  })
                }}
                title={t('lightbox.preview')}
                className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-black/55 text-white backdrop-blur-sm transition hover:bg-black/75"
              >
                <Maximize2 className="h-3.5 w-3.5" />
              </button>
              <a
                href={nodeData.assetUrl}
                download={nodeData.label || 'video.mp4'}
                onClick={(e) => e.stopPropagation()}
                title={t('node.download')}
                className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-black/55 text-white backdrop-blur-sm transition hover:bg-black/75"
              >
                <Download className="h-3.5 w-3.5" />
              </a>
            </div>
          </div>
        ) : (
          <div className="flex h-28 items-center justify-center rounded-xl bg-[var(--cv-well)] text-[var(--cv-text-muted)]">
            <Film className="h-5 w-5 opacity-35" />
          </div>
        )}
      </div>

      <Handle
        type="source"
        position={Position.Right}
        className="!h-2.5 !w-2.5 !border-2 !border-[var(--cv-card)] !bg-violet-500"
      />
    </div>
  )
})
