import { memo } from 'react'
import { Handle, Position, type NodeProps } from '@xyflow/react'
import { Film, Image as ImageIcon, Mic } from 'lucide-react'
import { useT } from '../../i18n'
import type { CanvloomNode, MediaPlaceholderData } from '../canvas/store'

const MODALITY_STYLES = {
  image: {
    icon: ImageIcon,
    color: 'text-sky-500',
    handle: '!bg-sky-500',
    key: 'modality.image' as const,
  },
  audio: {
    icon: Mic,
    color: 'text-amber-500',
    handle: '!bg-amber-500',
    key: 'modality.audio' as const,
  },
  video: {
    icon: Film,
    color: 'text-violet-500',
    handle: '!bg-violet-500',
    key: 'modality.video' as const,
  },
}

export const MediaPlaceholderNode = memo(function MediaPlaceholderNode({
  data,
  selected,
}: NodeProps<CanvloomNode>) {
  const t = useT()
  const nodeData = data as MediaPlaceholderData
  const style = MODALITY_STYLES[nodeData.modality] ?? MODALITY_STYLES.video
  const Icon = style.icon

  return (
    <div
      className={`w-[240px] rounded-2xl border bg-[var(--cv-card)] shadow-sm transition ${
        selected
          ? 'border-violet-500 ring-2 ring-violet-500/20'
          : 'border-[var(--cv-border)] hover:border-[var(--cv-text-muted)]'
      }`}
    >
      <Handle
        type="target"
        position={Position.Left}
        className={`!h-2.5 !w-2.5 !border-2 !border-[var(--cv-card)] ${style.handle}`}
      />
      <div className="flex items-center gap-2 px-3 py-2.5">
        <Icon className={`h-3.5 w-3.5 shrink-0 ${style.color}`} />
        <span className="truncate text-xs font-medium text-[var(--cv-text)]">
          {nodeData.label || t(style.key)}
        </span>
      </div>
      <div className="px-2 pb-2">
        <div className="flex h-24 items-center justify-center rounded-xl bg-[var(--cv-well)] text-[var(--cv-text-muted)]">
          <Icon className="h-5 w-5 opacity-35" />
        </div>
      </div>
      <Handle
        type="source"
        position={Position.Right}
        className={`!h-2.5 !w-2.5 !border-2 !border-[var(--cv-card)] ${style.handle}`}
      />
    </div>
  )
})
