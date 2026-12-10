import { memo, useState } from 'react'
import { Handle, Position, type NodeProps } from '@xyflow/react'
import { useQueryClient } from '@tanstack/react-query'
import { Check, Copy, Loader2, Play, Square, Type } from 'lucide-react'
import type { Provider } from '../../api/client'
import { useT } from '../../i18n'
import {
  useCanvasStore,
  type CanvloomNode,
  type TextGenNodeData,
} from '../canvas/store'

export const TextGenNode = memo(function TextGenNode({
  id,
  data,
  selected,
}: NodeProps<CanvloomNode>) {
  const t = useT()
  const nodeData = data as TextGenNodeData
  const runTextNode = useCanvasStore((s) => s.runTextNode)
  const stopTextNode = useCanvasStore((s) => s.stopTextNode)
  const queryClient = useQueryClient()
  const [copied, setCopied] = useState(false)

  const isStreaming = nodeData.status === 'streaming'

  const handleRun = (e: React.MouseEvent) => {
    e.stopPropagation()
    if (isStreaming) {
      stopTextNode(id)
      return
    }
    const providers = queryClient.getQueryData<Provider[]>(['providers']) ?? []
    void runTextNode(id, providers)
  }

  const handleCopy = (e: React.MouseEvent) => {
    e.stopPropagation()
    if (!nodeData.output) return
    void navigator.clipboard.writeText(nodeData.output)
    setCopied(true)
    setTimeout(() => setCopied(false), 1500)
  }

  const previewText = nodeData.output || nodeData.prompt?.trim()

  return (
    <div
      className={`group w-[264px] rounded-2xl border bg-[var(--cv-card)] shadow-sm transition ${
        selected
          ? 'border-[var(--cv-accent)] ring-2 ring-[var(--cv-accent-soft)]'
          : 'border-[var(--cv-border)] hover:border-[var(--cv-text-muted)]'
      }`}
    >
      <Handle
        type="target"
        position={Position.Left}
        className="!h-2.5 !w-2.5 !border-2 !border-[var(--cv-card)] !bg-[var(--cv-accent)]"
      />

      {/* Minimal Header */}
      <div className="flex items-center justify-between gap-2 px-3 py-2.5">
        <div className="flex min-w-0 items-center gap-2">
          <Type className="h-3.5 w-3.5 shrink-0 text-[var(--cv-accent)]" />
          <span className="truncate text-xs font-medium text-[var(--cv-text)]">
            {nodeData.label || t('node.textDefault')}
          </span>
          {nodeData.model && (
            <span className="truncate rounded bg-[var(--cv-hover)] px-1.5 py-0.5 font-mono text-[10px] text-[var(--cv-text-muted)]">
              {nodeData.model}
            </span>
          )}
        </div>

        <div className="flex shrink-0 items-center gap-1">
          {nodeData.output && (
            <button
              type="button"
              onClick={handleCopy}
              title={t('node.copyOutput')}
              className="inline-flex h-6 w-6 items-center justify-center rounded-full text-[var(--cv-text-muted)] opacity-0 transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)] group-hover:opacity-100"
            >
              {copied ? (
                <Check className="h-3 w-3 text-[var(--cv-accent)]" />
              ) : (
                <Copy className="h-3 w-3" />
              )}
            </button>
          )}
          <button
            type="button"
            onClick={handleRun}
            title={isStreaming ? t('node.stop') : t('node.run')}
            className={`inline-flex h-6 w-6 items-center justify-center rounded-full transition ${
              isStreaming
                ? 'bg-rose-500/15 text-rose-500 hover:bg-rose-500/25'
                : 'bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)] hover:opacity-85'
            }`}
          >
            {isStreaming ? (
              <Square className="h-2.5 w-2.5 fill-current" />
            ) : (
              <Play className="h-2.5 w-2.5 translate-x-[0.5px] fill-current" />
            )}
          </button>
        </div>
      </div>

      {/* Single Clean Body */}
      <div className="px-3 pb-3">
        {nodeData.error ? (
          <p className="rounded-lg bg-rose-500/10 px-2.5 py-2 text-[11px] leading-snug text-rose-500">
            {nodeData.error}
          </p>
        ) : previewText ? (
          <div className="nodrag nowheel max-h-36 overflow-y-auto whitespace-pre-wrap text-xs leading-relaxed text-[var(--cv-text-secondary)]">
            {previewText}
          </div>
        ) : (
          <div className="flex items-center gap-1.5 text-[11px] text-[var(--cv-text-muted)]">
            {isStreaming && (
              <Loader2 className="h-3 w-3 animate-spin text-[var(--cv-accent)]" />
            )}
            <span>{isStreaming ? t('node.streaming') : t('node.noOutput')}</span>
          </div>
        )}
      </div>

      <Handle
        type="source"
        position={Position.Right}
        className="!h-2.5 !w-2.5 !border-2 !border-[var(--cv-card)] !bg-[var(--cv-accent)]"
      />
    </div>
  )
})
