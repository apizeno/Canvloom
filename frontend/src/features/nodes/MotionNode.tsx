import { memo, useRef, useState } from 'react'
import { Handle, Position, type NodeProps } from '@xyflow/react'
import { Download, Pause, Play, Sparkles } from 'lucide-react'
import { useT } from '../../i18n'
import type { CanvloomNode, MotionGenNodeData } from '../canvas/store'

export const MotionNode = memo(function MotionNode({
  data,
  selected,
}: NodeProps<CanvloomNode>) {
  const t = useT()
  const nodeData = data as MotionGenNodeData
  const iframeRef = useRef<HTMLIFrameElement>(null)
  const [playing, setPlaying] = useState(true)

  const togglePlay = (e: React.MouseEvent) => {
    e.stopPropagation()
    const next = !playing
    setPlaying(next)
    iframeRef.current?.contentWindow?.postMessage(
      { type: 'canvloom-play', playing: next },
      '*',
    )
  }

  return (
    <div
      className={`group w-[300px] rounded-2xl border bg-[var(--cv-card)] shadow-sm transition ${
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
          <Sparkles className="h-3.5 w-3.5 shrink-0 text-amber-500" />
          <span className="truncate text-xs font-medium text-[var(--cv-text)]">
            {nodeData.label || t('node.motionDefault')}
          </span>
        </div>

        <div className="flex items-center gap-1">
          <span className="rounded bg-amber-500/15 px-1.5 py-0.5 font-mono text-[9px] font-semibold text-amber-500">
            {nodeData.durationSec || 8}s · {nodeData.aspectRatio || '16:9'}
          </span>
          <button
            type="button"
            onClick={togglePlay}
            title={playing ? t('motion.pause') : t('motion.play')}
            className="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-amber-500/15 text-amber-500 transition hover:bg-amber-500/25"
          >
            {playing ? (
              <Pause className="h-3 w-3" />
            ) : (
              <Play className="h-2.5 w-2.5 translate-x-[0.5px] fill-current" />
            )}
          </button>
        </div>
      </div>

      {/* Live Embedded 60fps GSAP Mini-Stage */}
      <div className="px-2 pb-2">
        <div className="relative aspect-video overflow-hidden rounded-xl border border-[var(--cv-border)] bg-black">
          <iframe
            ref={iframeRef}
            title={nodeData.label || 'Motion'}
            srcDoc={nodeData.html}
            sandbox="allow-scripts"
            className="pointer-events-none h-full w-full border-0"
          />
          {nodeData.exportedUrl && (
            <a
              href={nodeData.exportedUrl}
              download
              onClick={(e) => e.stopPropagation()}
              title={t('motion.exportMp4')}
              className="absolute bottom-2 right-2 inline-flex h-6 items-center gap-1 rounded-full bg-black/70 px-2 text-[10px] font-semibold text-white backdrop-blur-sm hover:bg-black"
            >
              <Download className="h-3 w-3" />
              <span>MP4</span>
            </a>
          )}
        </div>
      </div>

      <Handle
        type="source"
        position={Position.Right}
        className="!h-2.5 !w-2.5 !border-2 !border-[var(--cv-card)] !bg-amber-500"
      />
    </div>
  )
})
