import { memo } from 'react'
import { Handle, Position, type NodeProps } from '@xyflow/react'
import { useQueryClient } from '@tanstack/react-query'
import { Download, Image as ImageIcon, Loader2, Maximize2, Play } from 'lucide-react'
import type { Provider } from '../../api/client'
import { useT } from '../../i18n'
import {
  useCanvasStore,
  type CanvloomNode,
  type ImageGenNodeData,
} from '../canvas/store'

export const ImageGenNode = memo(function ImageGenNode({
  id,
  data,
  selected,
}: NodeProps<CanvloomNode>) {
  const t = useT()
  const nodeData = data as ImageGenNodeData
  const runImageNode = useCanvasStore((s) => s.runImageNode)
  const openLightbox = useCanvasStore((s) => s.openLightbox)
  const queryClient = useQueryClient()

  const isRunning = nodeData.status === 'running'

  const handleRun = (e: React.MouseEvent) => {
    e.stopPropagation()
    if (isRunning) return
    const providers = queryClient.getQueryData<Provider[]>(['providers']) ?? []
    void runImageNode(id, providers, () => {
      void queryClient.invalidateQueries({ queryKey: ['assets'] })
    })
  }

  return (
    <div
      className={`group w-[264px] rounded-2xl border bg-[var(--cv-card)] shadow-sm transition ${
        selected
          ? 'border-sky-500 ring-2 ring-sky-500/20'
          : 'border-[var(--cv-border)] hover:border-[var(--cv-text-muted)]'
      }`}
    >
      <Handle
        type="target"
        position={Position.Left}
        className="!h-2.5 !w-2.5 !border-2 !border-[var(--cv-card)] !bg-sky-500"
      />

      {/* Minimal Header */}
      <div className="flex items-center justify-between gap-2 px-3 py-2.5">
        <div className="flex min-w-0 items-center gap-2">
          <ImageIcon className="h-3.5 w-3.5 shrink-0 text-sky-500" />
          <span className="truncate text-xs font-medium text-[var(--cv-text)]">
            {nodeData.label || t('node.imageDefault')}
          </span>
        </div>

        <button
          type="button"
          disabled={isRunning}
          onClick={handleRun}
          title={t('node.run')}
          className="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-sky-500/15 text-sky-500 transition hover:bg-sky-500/25 disabled:opacity-60"
        >
          {isRunning ? (
            <Loader2 className="h-3 w-3 animate-spin" />
          ) : (
            <Play className="h-2.5 w-2.5 translate-x-[0.5px] fill-current" />
          )}
        </button>
      </div>

      {/* Clean Media Frame */}
      <div className="px-2 pb-2">
        {nodeData.error ? (
          <p className="rounded-xl bg-rose-500/10 px-2.5 py-2 text-[11px] leading-snug text-rose-500">
            {nodeData.error}
          </p>
        ) : nodeData.assetUrl ? (
          <div className="relative overflow-hidden rounded-xl bg-[var(--cv-well)]">
            <img
              src={nodeData.assetUrl}
              alt={nodeData.label || 'Generated image'}
              onClick={(e) => {
                e.stopPropagation()
                openLightbox({
                  type: 'image',
                  url: nodeData.assetUrl!,
                  title: nodeData.label || t('node.imageDefault'),
                  fileName: nodeData.label || 'image.png',
                })
              }}
              className="max-h-56 w-full cursor-zoom-in object-cover"
              loading="lazy"
            />
            <div className="absolute right-2 top-2 flex items-center gap-1 opacity-0 transition group-hover:opacity-100">
              <button
                type="button"
                onClick={(e) => {
                  e.stopPropagation()
                  openLightbox({
                    type: 'image',
                    url: nodeData.assetUrl!,
                    title: nodeData.label || t('node.imageDefault'),
                    fileName: nodeData.label || 'image.png',
                  })
                }}
                title={t('lightbox.preview')}
                className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-black/55 text-white backdrop-blur-sm transition hover:bg-black/75"
              >
                <Maximize2 className="h-3.5 w-3.5" />
              </button>
              <a
                href={nodeData.assetUrl}
                download={nodeData.label || 'image.png'}
                onClick={(e) => e.stopPropagation()}
                title={t('node.download')}
                className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-black/55 text-white backdrop-blur-sm transition hover:bg-black/75"
              >
                <Download className="h-3.5 w-3.5" />
              </a>
            </div>
          </div>
        ) : (
          <div className="flex h-32 items-center justify-center rounded-xl bg-[var(--cv-well)] text-[var(--cv-text-muted)]">
            {isRunning ? (
              <Loader2 className="h-5 w-5 animate-spin text-sky-500" />
            ) : (
              <ImageIcon className="h-5 w-5 opacity-35" />
            )}
          </div>
        )}
      </div>

      <Handle
        type="source"
        position={Position.Right}
        className="!h-2.5 !w-2.5 !border-2 !border-[var(--cv-card)] !bg-sky-500"
      />
    </div>
  )
})
