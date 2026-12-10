import { useEffect, useRef } from 'react'
import { Film, Image as ImageIcon, ImageUp, Mic, Type } from 'lucide-react'
import { useT } from '../../i18n'
import type { ModalityKind } from './store'

export interface ConnectMenuState {
  screenX: number
  screenY: number
  flowX: number
  flowY: number
  peerNodeId?: string
  peerModality?: string
  direction: 'downstream' | 'upstream' | 'free'
}

interface ConnectNodeMenuProps {
  menu: ConnectMenuState
  onSelect: (modality: ModalityKind) => void
  onClose: () => void
}

const ITEMS: {
  modality: ModalityKind
  icon: typeof Type
  colorClass: string
}[] = [
  { modality: 'mediaInput', icon: ImageUp, colorClass: 'text-teal-500' },
  { modality: 'text', icon: Type, colorClass: 'text-emerald-500' },
  { modality: 'image', icon: ImageIcon, colorClass: 'text-sky-500' },
  { modality: 'audio', icon: Mic, colorClass: 'text-amber-500' },
  { modality: 'video', icon: Film, colorClass: 'text-violet-500' },
]

export function ConnectNodeMenu({
  menu,
  onSelect,
  onClose,
}: ConnectNodeMenuProps) {
  const t = useT()
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const handleDown = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) {
        onClose()
      }
    }
    const handleKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('mousedown', handleDown)
    window.addEventListener('keydown', handleKey)
    return () => {
      window.removeEventListener('mousedown', handleDown)
      window.removeEventListener('keydown', handleKey)
    }
  }, [onClose])

  // Clamp menu within viewport bounds
  const left = Math.min(menu.screenX, window.innerWidth - 230)
  const top = Math.min(menu.screenY, window.innerHeight - 250)

  const isFromImage =
    menu.direction === 'downstream' &&
    (menu.peerModality === 'image' || menu.peerModality === 'mediaInput')

  // Reference image has no left target handle, so hide it for downstream creation
  const visibleItems =
    menu.direction === 'downstream'
      ? ITEMS.filter((i) => i.modality !== 'mediaInput')
      : ITEMS

  const labelFor = (m: ModalityKind) => {
    if (m === 'mediaInput') return t('node.mediaInputDefault')
    if (m === 'text') return t('node.textDefault')
    if (m === 'image') return t('node.imageDefault')
    if (m === 'audio') return t('node.audioDefault')
    return t('node.videoDefault')
  }

  const badgeFor = (m: ModalityKind) => {
    if (!isFromImage) return null
    if (m === 'text') return 'Vision'
    if (m === 'image') return 'Img2Img'
    if (m === 'video') return 'Img2Video'
    return null
  }

  const title =
    menu.direction === 'downstream'
      ? t('connectMenu.downstreamTitle')
      : menu.direction === 'upstream'
        ? t('connectMenu.upstreamTitle')
        : t('connectMenu.freeTitle')

  return (
    <div
      ref={ref}
      style={{ left, top }}
      className="fixed z-50 w-52 overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-1.5 shadow-xl"
    >
      <div className="px-2 py-1 text-[10px] font-semibold uppercase tracking-wider text-[var(--cv-text-muted)]">
        {title}
      </div>
      <div className="mt-0.5 space-y-0.5">
        {visibleItems.map(({ modality, icon: Icon, colorClass }) => {
          const badge = badgeFor(modality)
          return (
            <button
              key={modality}
              type="button"
              onClick={() => onSelect(modality)}
              className="flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left text-xs text-[var(--cv-text)] transition hover:bg-[var(--cv-hover)]"
            >
              <span className="flex items-center gap-2">
                <Icon className={`h-3.5 w-3.5 shrink-0 ${colorClass}`} />
                <span>{labelFor(modality)}</span>
              </span>
              {badge && (
                <span className="rounded bg-teal-500/15 px-1.5 py-0.5 font-mono text-[10px] font-medium text-teal-600 dark:text-teal-400">
                  {badge}
                </span>
              )}
            </button>
          )
        })}
      </div>
    </div>
  )
}
