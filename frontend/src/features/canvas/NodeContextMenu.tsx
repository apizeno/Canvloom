import { useEffect, useRef } from 'react'
import { Copy, Play, Trash2 } from 'lucide-react'
import { useT } from '../../i18n'

interface NodeContextMenuProps {
  x: number
  y: number
  canRun: boolean
  onRun: () => void
  onDuplicate: () => void
  onDelete: () => void
  onClose: () => void
}

export function NodeContextMenu({
  x,
  y,
  canRun,
  onRun,
  onDuplicate,
  onDelete,
  onClose,
}: NodeContextMenuProps) {
  const t = useT()
  const menuRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const handleOutside = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        onClose()
      }
    }
    const handleEsc = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('mousedown', handleOutside)
    document.addEventListener('keydown', handleEsc)
    return () => {
      document.removeEventListener('mousedown', handleOutside)
      document.removeEventListener('keydown', handleEsc)
    }
  }, [onClose])

  return (
    <div
      ref={menuRef}
      style={{ left: x, top: y }}
      className="fixed z-50 w-44 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-1 shadow-xl"
    >
      {canRun && (
        <button
          type="button"
          onClick={() => {
            onRun()
            onClose()
          }}
          className="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-left text-xs text-[var(--cv-text)] transition hover:bg-[var(--cv-hover)]"
        >
          <Play className="h-3.5 w-3.5 text-[var(--cv-accent)]" />
          <span>{t('menu.run')}</span>
        </button>
      )}
      <button
        type="button"
        onClick={() => {
          onDuplicate()
          onClose()
        }}
        className="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-left text-xs text-[var(--cv-text)] transition hover:bg-[var(--cv-hover)]"
      >
        <Copy className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
        <span>{t('menu.duplicate')}</span>
      </button>
      <div className="my-1 border-t border-[var(--cv-border)]" />
      <button
        type="button"
        onClick={() => {
          onDelete()
          onClose()
        }}
        className="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-left text-xs text-rose-500 transition hover:bg-rose-500/10"
      >
        <Trash2 className="h-3.5 w-3.5" />
        <span>{t('menu.delete')}</span>
      </button>
    </div>
  )
}
