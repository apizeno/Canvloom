import { useState } from 'react'
import {
  BaseEdge,
  EdgeLabelRenderer,
  getBezierPath,
  type EdgeProps,
} from '@xyflow/react'
import { X } from 'lucide-react'
import { useT } from '../../i18n'
import { useCanvasStore } from './store'

export function RemovableEdge({
  id,
  sourceX,
  sourceY,
  targetX,
  targetY,
  sourcePosition,
  targetPosition,
  style = {},
  markerEnd,
  selected,
}: EdgeProps) {
  const t = useT()
  const deleteEdge = useCanvasStore((s) => s.deleteEdge)
  const [hovered, setHovered] = useState(false)

  const [edgePath, labelX, labelY] = getBezierPath({
    sourceX,
    sourceY,
    sourcePosition,
    targetX,
    targetY,
    targetPosition,
  })

  const active = Boolean(selected || hovered)

  return (
    <g
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
    >
      {/* Wide invisible hit target so thin edges are effortless to hover or click */}
      <path
        d={edgePath}
        fill="none"
        stroke="transparent"
        strokeWidth={20}
        className="react-flow__edge-interaction"
      />
      <BaseEdge
        path={edgePath}
        markerEnd={markerEnd}
        style={{
          ...style,
          strokeWidth: active ? 2.4 : 1.6,
          stroke: active ? '#f43f5e' : style.stroke,
          transition: 'stroke 120ms ease, stroke-width 120ms ease',
        }}
      />
      {active && (
        <EdgeLabelRenderer>
          <div
            style={{
              position: 'absolute',
              transform: `translate(-50%, -50%) translate(${labelX}px,${labelY}px)`,
              pointerEvents: 'all',
            }}
            className="nodrag nopan"
            onMouseEnter={() => setHovered(true)}
            onMouseLeave={() => setHovered(false)}
          >
            <button
              type="button"
              onClick={(e) => {
                e.stopPropagation()
                deleteEdge(id)
              }}
              title={t('edge.disconnect')}
              className="flex h-5 w-5 items-center justify-center rounded-full border border-rose-500/40 bg-[var(--cv-card)] text-rose-500 shadow-md transition hover:scale-110 hover:bg-rose-500 hover:text-white"
            >
              <X className="h-3 w-3" />
            </button>
          </div>
        </EdgeLabelRenderer>
      )}
    </g>
  )
}
