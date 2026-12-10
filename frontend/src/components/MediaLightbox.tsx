import { useEffect, useState } from 'react'
import { Download, RotateCcw, X, ZoomIn, ZoomOut } from 'lucide-react'
import { useT } from '../i18n'
import { useCanvasStore } from '../features/canvas/store'

export function MediaLightbox() {
  const t = useT()
  const lightbox = useCanvasStore((s) => s.lightbox)
  const closeLightbox = useCanvasStore((s) => s.closeLightbox)
  const [zoom, setZoom] = useState(1)

  useEffect(() => {
    setZoom(1)
  }, [lightbox?.url])

  useEffect(() => {
    if (!lightbox) return
    const handleKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        closeLightbox()
      } else if (lightbox.type === 'image' && (e.key === '+' || e.key === '=')) {
        setZoom((z) => Math.min(3, Number((z + 0.25).toFixed(2))))
      } else if (lightbox.type === 'image' && e.key === '-') {
        setZoom((z) => Math.max(0.5, Number((z - 0.25).toFixed(2))))
      } else if (lightbox.type === 'image' && e.key === '0') {
        setZoom(1)
      }
    }
    window.addEventListener('keydown', handleKey)
    return () => window.removeEventListener('keydown', handleKey)
  }, [lightbox, closeLightbox])

  if (!lightbox) return null

  return (
    <div
      className="fixed inset-0 z-50 flex flex-col bg-black/85 backdrop-blur-md"
      onClick={closeLightbox}
      onWheel={(e) => {
        if (lightbox.type !== 'image') return
        e.preventDefault()
        const delta = e.deltaY < 0 ? 0.15 : -0.15
        setZoom((z) => Math.min(3, Math.max(0.5, Number((z + delta).toFixed(2)))))
      }}
    >
      {/* Top Action Bar */}
      <div
        className="flex items-center justify-between gap-4 px-5 py-3.5 text-white"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="min-w-0 truncate text-sm font-medium text-white/90">
          {lightbox.title || lightbox.fileName || t('lightbox.preview')}
        </div>

        <div className="flex shrink-0 items-center gap-1.5">
          {lightbox.type === 'image' && (
            <>
              <button
                type="button"
                onClick={() =>
                  setZoom((z) => Math.max(0.5, Number((z - 0.25).toFixed(2))))
                }
                title={t('lightbox.zoomOut')}
                className="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-white/10 text-white transition hover:bg-white/20"
              >
                <ZoomOut className="h-4 w-4" />
              </button>
              <button
                type="button"
                onClick={() => setZoom(1)}
                title={t('lightbox.resetZoom')}
                className="inline-flex h-8 min-w-[52px] items-center justify-center rounded-lg bg-white/10 px-2 font-mono text-xs text-white transition hover:bg-white/20"
              >
                {Math.round(zoom * 100)}%
              </button>
              <button
                type="button"
                onClick={() =>
                  setZoom((z) => Math.min(3, Number((z + 0.25).toFixed(2))))
                }
                title={t('lightbox.zoomIn')}
                className="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-white/10 text-white transition hover:bg-white/20"
              >
                <ZoomIn className="h-4 w-4" />
              </button>
              {zoom !== 1 && (
                <button
                  type="button"
                  onClick={() => setZoom(1)}
                  title={t('lightbox.resetZoom')}
                  className="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-white/10 text-white transition hover:bg-white/20"
                >
                  <RotateCcw className="h-3.5 w-3.5" />
                </button>
              )}
            </>
          )}

          <a
            href={lightbox.url}
            download={
              lightbox.fileName ||
              (lightbox.type === 'video' ? 'video.mp4' : 'image.png')
            }
            title={t('node.download')}
            className="inline-flex h-8 items-center gap-1.5 rounded-lg bg-white/10 px-3 text-xs font-medium text-white transition hover:bg-white/20"
          >
            <Download className="h-3.5 w-3.5" />
            <span>{t('node.download')}</span>
          </a>

          <button
            type="button"
            onClick={closeLightbox}
            title={t('lightbox.close')}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-white/10 text-white transition hover:bg-white/20"
          >
            <X className="h-4 w-4" />
          </button>
        </div>
      </div>

      {/* Media Stage */}
      <div className="flex min-h-0 flex-1 items-center justify-center overflow-auto p-6">
        {lightbox.type === 'image' ? (
          <img
            src={lightbox.url}
            alt={lightbox.title || 'Preview'}
            onClick={(e) => {
              e.stopPropagation()
              setZoom((z) => (z === 1 ? 1.75 : 1))
            }}
            style={{ transform: `scale(${zoom})` }}
            className="max-h-[82vh] max-w-[90vw] cursor-zoom-in rounded-xl object-contain shadow-2xl transition-transform duration-150"
          />
        ) : (
          <video
            src={lightbox.url}
            controls
            autoPlay
            loop
            onClick={(e) => e.stopPropagation()}
            className="max-h-[82vh] max-w-[90vw] rounded-xl shadow-2xl"
          />
        )}
      </div>
    </div>
  )
}
