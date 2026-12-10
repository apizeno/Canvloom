import { useEffect, useRef, useState } from 'react'
import {
  Check,
  Eraser,
  Loader2,
  Paintbrush,
  RotateCcw,
  Trash2,
  X,
} from 'lucide-react'
import { uploadAsset, type AssetItem } from '../../api/client'
import { useT } from '../../i18n'

interface MaskEditorModalProps {
  open: boolean
  imageUrl: string
  onSaved: (maskAsset: AssetItem) => void
  onClose: () => void
}

export function MaskEditorModal({
  open,
  imageUrl,
  onSaved,
  onClose,
}: MaskEditorModalProps) {
  const t = useT()
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const historyRef = useRef<ImageData[]>([])
  const drawingRef = useRef(false)
  const lastPointRef = useRef<{ x: number; y: number } | null>(null)

  const [tool, setTool] = useState<'brush' | 'eraser'>('brush')
  const [brushSize, setBrushSize] = useState(44)
  const [imgSize, setImgSize] = useState<{ w: number; h: number } | null>(null)
  const [hasStrokes, setHasStrokes] = useState(false)
  const [saving, setSaving] = useState(false)
  const [errMsg, setErrMsg] = useState('')

  useEffect(() => {
    if (!open || !imageUrl) return
    historyRef.current = []
    setHasStrokes(false)
    setErrMsg('')
    const img = new Image()
    img.crossOrigin = 'anonymous'
    img.onload = () => {
      const w = img.naturalWidth || 1024
      const h = img.naturalHeight || 1024
      setImgSize({ w, h })
      window.requestAnimationFrame(() => {
        const cvs = canvasRef.current
        if (!cvs) return
        cvs.width = w
        cvs.height = h
        const ctx = cvs.getContext('2d')
        ctx?.clearRect(0, 0, w, h)
      })
    }
    img.src = imageUrl
  }, [open, imageUrl])

  if (!open) return null

  const getCanvasPoint = (e: React.PointerEvent<HTMLCanvasElement>) => {
    const cvs = canvasRef.current
    if (!cvs) return null
    const rect = cvs.getBoundingClientRect()
    const scaleX = cvs.width / rect.width
    const scaleY = cvs.height / rect.height
    return {
      x: (e.clientX - rect.left) * scaleX,
      y: (e.clientY - rect.top) * scaleY,
    }
  }

  const drawSegment = (
    from: { x: number; y: number },
    to: { x: number; y: number },
  ) => {
    const cvs = canvasRef.current
    const ctx = cvs?.getContext('2d')
    if (!cvs || !ctx) return

    ctx.save()
    ctx.lineCap = 'round'
    ctx.lineJoin = 'round'
    // Scale brush radius relative to natural image width so brush feels consistent
    const scaledSize = Math.max(8, (brushSize * cvs.width) / 700)
    ctx.lineWidth = scaledSize

    if (tool === 'eraser') {
      ctx.globalCompositeOperation = 'destination-out'
      ctx.strokeStyle = 'rgba(0,0,0,1)'
    } else {
      ctx.globalCompositeOperation = 'source-over'
      ctx.strokeStyle = 'rgba(244, 63, 94, 0.58)'
    }
    ctx.beginPath()
    ctx.moveTo(from.x, from.y)
    ctx.lineTo(to.x, to.y)
    ctx.stroke()
    ctx.restore()
  }

  const handlePointerDown = (e: React.PointerEvent<HTMLCanvasElement>) => {
    const cvs = canvasRef.current
    const ctx = cvs?.getContext('2d')
    const pt = getCanvasPoint(e)
    if (!cvs || !ctx || !pt) return

    e.currentTarget.setPointerCapture(e.pointerId)
    // Snapshot for undo
    historyRef.current.push(ctx.getImageData(0, 0, cvs.width, cvs.height))
    if (historyRef.current.length > 25) historyRef.current.shift()

    drawingRef.current = true
    lastPointRef.current = pt
    drawSegment(pt, { x: pt.x + 0.1, y: pt.y + 0.1 })
    setHasStrokes(true)
  }

  const handlePointerMove = (e: React.PointerEvent<HTMLCanvasElement>) => {
    if (!drawingRef.current || !lastPointRef.current) return
    const pt = getCanvasPoint(e)
    if (!pt) return
    drawSegment(lastPointRef.current, pt)
    lastPointRef.current = pt
  }

  const handlePointerUp = () => {
    drawingRef.current = false
    lastPointRef.current = null
  }

  const handleUndo = () => {
    const cvs = canvasRef.current
    const ctx = cvs?.getContext('2d')
    const prev = historyRef.current.pop()
    if (!cvs || !ctx || !prev) return
    ctx.putImageData(prev, 0, 0)
  }

  const handleClear = () => {
    const cvs = canvasRef.current
    const ctx = cvs?.getContext('2d')
    if (!cvs || !ctx) return
    historyRef.current.push(ctx.getImageData(0, 0, cvs.width, cvs.height))
    ctx.clearRect(0, 0, cvs.width, cvs.height)
    setHasStrokes(false)
  }

  const handleSave = async () => {
    const srcCvs = canvasRef.current
    if (!srcCvs) return
    setSaving(true)
    setErrMsg('')
    try {
      // Export standard OpenAI RGBA PNG mask:
      // Unpainted regions = opaque (alpha 255), painted regions = transparent hole (alpha 0).
      const out = document.createElement('canvas')
      out.width = srcCvs.width
      out.height = srcCvs.height
      const octx = out.getContext('2d')
      if (!octx) throw new Error('Canvas context unavailable')

      octx.fillStyle = '#000000'
      octx.fillRect(0, 0, out.width, out.height)
      octx.globalCompositeOperation = 'destination-out'
      octx.drawImage(srcCvs, 0, 0)

      const blob = await new Promise<Blob | null>((resolve) =>
        out.toBlob((b) => resolve(b), 'image/png'),
      )
      if (!blob) throw new Error('Failed to encode mask PNG')

      const file = new File([blob], 'inpaint-mask.png', { type: 'image/png' })
      const asset = await uploadAsset(file)
      onSaved(asset)
      onClose()
    } catch (err) {
      setErrMsg((err as Error).message || 'Failed to save mask')
    } finally {
      setSaving(false)
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4 backdrop-blur-sm"
      onClick={onClose}
    >
      <div
        className="flex max-h-[90vh] w-full max-w-3xl flex-col overflow-hidden rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-surface)] shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Header */}
        <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-5 py-3">
          <div className="flex items-center gap-2">
            <Paintbrush className="h-4 w-4 text-rose-500" />
            <div>
              <h2 className="text-sm font-semibold text-[var(--cv-text)]">
                {t('inpaint.title')}
              </h2>
              <p className="text-[11px] text-[var(--cv-text-muted)]">
                {t('inpaint.subtitle')}
              </p>
            </div>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded-md p-1 text-[var(--cv-text-muted)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {/* Toolbar */}
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--cv-border)] bg-[var(--cv-well)] px-5 py-2.5">
          <div className="flex items-center gap-2">
            <div className="inline-flex rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-0.5">
              <button
                type="button"
                onClick={() => setTool('brush')}
                className={`inline-flex h-7 items-center gap-1 rounded-md px-2.5 text-xs font-medium transition ${
                  tool === 'brush'
                    ? 'bg-rose-500 text-white'
                    : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                }`}
              >
                <Paintbrush className="h-3.5 w-3.5" />
                <span>{t('inpaint.brush')}</span>
              </button>
              <button
                type="button"
                onClick={() => setTool('eraser')}
                className={`inline-flex h-7 items-center gap-1 rounded-md px-2.5 text-xs font-medium transition ${
                  tool === 'eraser'
                    ? 'bg-[var(--cv-accent)] text-[var(--cv-accent-fg)]'
                    : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                }`}
              >
                <Eraser className="h-3.5 w-3.5" />
                <span>{t('inpaint.eraser')}</span>
              </button>
            </div>

            <div className="flex items-center gap-2 text-xs text-[var(--cv-text-muted)]">
              <span>{t('inpaint.brushSize')}</span>
              <input
                type="range"
                min={12}
                max={120}
                value={brushSize}
                onChange={(e) => setBrushSize(Number(e.target.value))}
                className="w-24 accent-rose-500"
              />
              <span className="w-8 font-mono text-[11px]">{brushSize}</span>
            </div>
          </div>

          <div className="flex items-center gap-1.5">
            <button
              type="button"
              onClick={handleUndo}
              title={t('nav.undo')}
              className="inline-flex h-7 items-center gap-1 rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 text-xs text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]"
            >
              <RotateCcw className="h-3.5 w-3.5" />
              <span>{t('inpaint.undo')}</span>
            </button>
            <button
              type="button"
              onClick={handleClear}
              className="inline-flex h-7 items-center gap-1 rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 text-xs text-[var(--cv-text-secondary)] hover:bg-rose-500/10 hover:text-rose-500"
            >
              <Trash2 className="h-3.5 w-3.5" />
              <span>{t('inpaint.clear')}</span>
            </button>
          </div>
        </div>

        {/* Interactive Canvas Stage */}
        <div className="flex min-h-0 flex-1 items-center justify-center overflow-auto bg-neutral-950/60 p-4">
          <div className="relative inline-block max-h-[58vh] max-w-full overflow-hidden rounded-xl border border-[var(--cv-border)] shadow-lg">
            <img
              src={imageUrl}
              alt="Inpaint source"
              draggable={false}
              className="block max-h-[58vh] max-w-full select-none object-contain"
            />
            <canvas
              ref={canvasRef}
              onPointerDown={handlePointerDown}
              onPointerMove={handlePointerMove}
              onPointerUp={handlePointerUp}
              onPointerCancel={handlePointerUp}
              className="absolute inset-0 h-full w-full cursor-crosshair touch-none"
            />
          </div>
        </div>

        {/* Footer */}
        <div className="flex items-center justify-between gap-3 border-t border-[var(--cv-border)] px-5 py-3">
          <div className="text-[11px] text-[var(--cv-text-muted)]">
            {errMsg ? (
              <span className="text-rose-500">{errMsg}</span>
            ) : imgSize ? (
              <span>
                {imgSize.w} × {imgSize.h} · {t('inpaint.hint')}
              </span>
            ) : null}
          </div>
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={onClose}
              className="h-8 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-3 text-xs font-medium text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]"
            >
              {t('tasks.cancel')}
            </button>
            <button
              type="button"
              disabled={saving || !hasStrokes}
              onClick={() => void handleSave()}
              className="inline-flex h-8 items-center gap-1.5 rounded-lg bg-rose-500 px-3.5 text-xs font-semibold text-white transition hover:bg-rose-400 disabled:opacity-50"
            >
              {saving ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Check className="h-3.5 w-3.5" />
              )}
              <span>{t('inpaint.saveMask')}</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}
