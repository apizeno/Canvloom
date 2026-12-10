import { useEffect, useRef, useState } from 'react'
import { Check, ChevronDown } from 'lucide-react'

export interface SelectOption {
  value: string
  label: string
  description?: string
}

interface SelectProps {
  value: string
  options: SelectOption[]
  placeholder?: string
  onChange: (value: string) => void
}

export function Select({ value, options, placeholder, onChange }: SelectProps) {
  const [open, setOpen] = useState(false)
  const containerRef = useRef<HTMLDivElement>(null)

  const selected = options.find((o) => o.value === value)

  useEffect(() => {
    if (!open) return
    const handleOutside = (e: MouseEvent) => {
      if (
        containerRef.current &&
        !containerRef.current.contains(e.target as Node)
      ) {
        setOpen(false)
      }
    }
    const handleEsc = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', handleOutside)
    document.addEventListener('keydown', handleEsc)
    return () => {
      document.removeEventListener('mousedown', handleOutside)
      document.removeEventListener('keydown', handleEsc)
    }
  }, [open])

  return (
    <div ref={containerRef} className="relative">
      <button
        type="button"
        onClick={() => setOpen((prev) => !prev)}
        className={`flex h-9 w-full items-center justify-between gap-2 rounded-md border bg-[var(--cv-well)] px-2.5 text-left text-xs transition outline-none ${
          open
            ? 'border-[var(--cv-accent)] ring-1 ring-[var(--cv-accent-border)]'
            : 'border-[var(--cv-border)] hover:border-[var(--cv-text-muted)]'
        }`}
      >
        <div className="flex min-w-0 items-center gap-1.5">
          <span
            className={`truncate ${
              selected ? 'text-[var(--cv-text)]' : 'text-[var(--cv-text-muted)]'
            }`}
          >
            {selected?.label ?? placeholder ?? '—'}
          </span>
          {selected?.description && (
            <span className="shrink-0 rounded bg-[var(--cv-hover)] px-1.5 py-0.5 font-mono text-[10px] text-[var(--cv-text-muted)]">
              {selected.description}
            </span>
          )}
        </div>
        <ChevronDown
          className={`h-3.5 w-3.5 shrink-0 text-[var(--cv-text-muted)] transition-transform ${
            open ? 'rotate-180 text-[var(--cv-accent)]' : ''
          }`}
        />
      </button>

      {open && (
        <div className="absolute left-0 right-0 z-40 mt-1.5 max-h-56 overflow-y-auto rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-1 shadow-xl">
          {options.map((opt) => {
            const isSelected = opt.value === value
            return (
              <button
                key={opt.value}
                type="button"
                onClick={() => {
                  onChange(opt.value)
                  setOpen(false)
                }}
                className={`flex w-full items-center justify-between gap-2 rounded-md px-2.5 py-2 text-left text-xs transition ${
                  isSelected
                    ? 'bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                    : 'text-[var(--cv-text)] hover:bg-[var(--cv-hover)]'
                }`}
              >
                <div className="flex min-w-0 items-center gap-1.5">
                  <span className="truncate font-medium">{opt.label}</span>
                  {opt.description && (
                    <span className="shrink-0 rounded bg-[var(--cv-hover)] px-1.5 py-0.5 font-mono text-[10px] text-[var(--cv-text-muted)]">
                      {opt.description}
                    </span>
                  )}
                </div>
                {isSelected && (
                  <Check className="h-3.5 w-3.5 shrink-0 text-[var(--cv-accent)]" />
                )}
              </button>
            )
          })}
        </div>
      )}
    </div>
  )
}
