import { memo } from 'react'
import { Handle, Position, type NodeProps } from '@xyflow/react'
import { useQueryClient } from '@tanstack/react-query'
import { Download, Loader2, Mic, Play } from 'lucide-react'
import type { Provider } from '../../api/client'
import { useT } from '../../i18n'
import {
  useCanvasStore,
  type AudioGenNodeData,
  type CanvloomNode,
} from '../canvas/store'

export const AudioGenNode = memo(function AudioGenNode({
  id,
  data,
  selected,
}: NodeProps<CanvloomNode>) {
  const t = useT()
  const nodeData = data as AudioGenNodeData
  const runAudioNode = useCanvasStore((s) => s.runAudioNode)
  const queryClient = useQueryClient()

  const isRunning = nodeData.status === 'running'

  const handleRun = (e: React.MouseEvent) => {
    e.stopPropagation()
    if (isRunning) return
    const providers = queryClient.getQueryData<Provider[]>(['providers']) ?? []
    void runAudioNode(id, providers, () => {
      void queryClient.invalidateQueries({ queryKey: ['assets'] })
    })
  }

  return (
    <div
      className={`group w-[264px] rounded-2xl border bg-[var(--cv-card)] shadow-sm transition ${
        selected
          ? 'border-amber-500 ring-2 ring-amber-500/20'
          : 'border-[var(--cv-border)] hover:border-[var(--cv-text-muted)]'
      }`}
    >
      <Handle
        type="target"
        position={Position.Left}
        className="!h-2.5 !w-2.5 !border-2 !border-[var(--cv-card)] !bg-amber-500"
      />

      {/* Minimal Header */}
      <div className="flex items-center justify-between gap-2 px-3 py-2.5">
        <div className="flex min-w-0 items-center gap-2">
          <Mic className="h-3.5 w-3.5 shrink-0 text-amber-500" />
          <span className="truncate text-xs font-medium text-[var(--cv-text)]">
            {nodeData.label || t('node.audioDefault')}
          </span>
        </div>

        <div className="flex shrink-0 items-center gap-1">
          {nodeData.assetUrl && (
            <a
              href={nodeData.assetUrl}
              download={nodeData.label || 'audio.mp3'}
              onClick={(e) => e.stopPropagation()}
              title={t('node.download')}
              className="inline-flex h-6 w-6 items-center justify-center rounded-full text-[var(--cv-text-muted)] opacity-0 transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)] group-hover:opacity-100"
            >
              <Download className="h-3 w-3" />
            </a>
          )}
          <button
            type="button"
            disabled={isRunning}
            onClick={handleRun}
            title={t('node.run')}
            className="inline-flex h-6 w-6 items-center justify-center rounded-full bg-amber-500/15 text-amber-500 transition hover:bg-amber-500/25 disabled:opacity-60"
          >
            {isRunning ? (
              <Loader2 className="h-3 w-3 animate-spin" />
            ) : (
              <Play className="h-2.5 w-2.5 translate-x-[0.5px] fill-current" />
            )}
          </button>
        </div>
      </div>

      {/* Slim Audio Body */}
      <div className="px-2.5 pb-2.5">
        {nodeData.error ? (
          <p className="rounded-xl bg-rose-500/10 px-2.5 py-2 text-[11px] leading-snug text-rose-500">
            {nodeData.error}
          </p>
        ) : nodeData.assetUrl ? (
          <div className="nodrag rounded-xl bg-[var(--cv-well)] px-2 py-1.5">
            <audio controls src={nodeData.assetUrl} className="h-8 w-full" />
          </div>
        ) : (
          <div className="flex h-11 items-center justify-center gap-2 rounded-xl bg-[var(--cv-well)] text-[11px] text-[var(--cv-text-muted)]">
            {isRunning ? (
              <Loader2 className="h-3.5 w-3.5 animate-spin text-amber-500" />
            ) : (
              <Mic className="h-3.5 w-3.5 opacity-40" />
            )}
            <span>
              {isRunning
                ? t('node.generating')
                : nodeData.voice &&
                    ['alloy', 'echo', 'fable', 'onyx', 'nova', 'shimmer'].includes(
                      nodeData.voice,
                    )
                  ? t(`voice.${nodeData.voice}` as 'voice.alloy')
                  : nodeData.voice || t('voice.alloy')}
            </span>
          </div>
        )}
      </div>

      <Handle
        type="source"
        position={Position.Right}
        className="!h-2.5 !w-2.5 !border-2 !border-[var(--cv-card)] !bg-amber-500"
      />
    </div>
  )
})
