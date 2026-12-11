import { useEffect, useRef, useState } from 'react'
import {
  Check,
  Code2,
  Copy,
  Download,
  Pause,
  Play,
  RotateCcw,
} from 'lucide-react'
import { useT } from '../../i18n'

interface MotionPlayerProps {
  html: string
  durationSec: number
  aspectRatio: '16:9' | '9:16' | '1:1'
  title: string
}

export function MotionPlayer({
  html,
  durationSec,
  aspectRatio,
  title,
}: MotionPlayerProps) {
  const t = useT()
  const iframeRef = useRef<HTMLIFrameElement>(null)
  const [playing, setPlaying] = useState(true)
  const [timeSec, setTimeSec] = useState(0)
  const [showCode, setShowCode] = useState(false)
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    setPlaying(true)
    setTimeSec(0)
  }, [html])

  useEffect(() => {
    const onMsg = (e: MessageEvent) => {
      if (iframeRef.current && e.source !== iframeRef.current.contentWindow) {
        return
      }
      const d = e.data as
        | { type?: string; timeSec?: number; playing?: boolean }
        | undefined
      if (d?.type === 'canvloom-time' && typeof d.timeSec === 'number') {
        setTimeSec(d.timeSec)
        if (typeof d.playing === 'boolean') setPlaying(d.playing)
      }
    }
    window.addEventListener('message', onMsg)
    return () => window.removeEventListener('message', onMsg)
  }, [])

  const togglePlay = () => {
    const next = !playing
    setPlaying(next)
    iframeRef.current?.contentWindow?.postMessage(
      { type: 'canvloom-play', playing: next },
      '*',
    )
  }

  const handleSeek = (nextSec: number) => {
    setTimeSec(nextSec)
    setPlaying(false)
    iframeRef.current?.contentWindow?.postMessage(
      { type: 'canvloom-seek', timeSec: nextSec },
      '*',
    )
  }

  const handleReplay = () => {
    setTimeSec(0)
    setPlaying(true)
    iframeRef.current?.contentWindow?.postMessage(
      { type: 'canvloom-seek', timeSec: 0 },
      '*',
    )
    iframeRef.current?.contentWindow?.postMessage(
      { type: 'canvloom-play', playing: true },
      '*',
    )
  }

  const handleCopyCode = async () => {
    try {
      await navigator.clipboard.writeText(html)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1600)
    } catch {
      // ignore clipboard errors
    }
  }

  const handleDownloadHtml = () => {
    const blob = new Blob([html], { type: 'text/html;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${(title || 'canvloom-motion').replace(/[^\w\u4e00-\u9fa5-]+/g, '_')}.html`
    a.click()
    URL.revokeObjectURL(url)
  }

  const stageAspectClass =
    aspectRatio === '9:16'
      ? 'aspect-[9/16] max-h-[520px] mx-auto'
      : aspectRatio === '1:1'
        ? 'aspect-square max-h-[480px] mx-auto'
        : 'aspect-video w-full'

  return (
    <div className="overflow-hidden rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-card)] shadow-lg">
      <div className="bg-[var(--cv-well)] p-3">
        <div
          className={`relative overflow-hidden rounded-xl border border-[var(--cv-border)] bg-black shadow-inner ${stageAspectClass}`}
        >
          <iframe
            ref={iframeRef}
            title={title}
            srcDoc={html}
            sandbox="allow-scripts"
            className="h-full w-full border-0"
          />
        </div>
      </div>

      {/* Deterministic Timeline Scrubber & Controls */}
      <div className="flex flex-wrap items-center gap-2.5 border-t border-[var(--cv-border)] px-3.5 py-2.5">
        <button
          type="button"
          onClick={togglePlay}
          className="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-[var(--cv-accent)] text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)]"
          title={playing ? t('motion.pause') : t('motion.play')}
        >
          {playing ? <Pause className="h-4 w-4" /> : <Play className="h-4 w-4" />}
        </button>

        <button
          type="button"
          onClick={handleReplay}
          className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          title={t('motion.replay')}
        >
          <RotateCcw className="h-3.5 w-3.5" />
        </button>

        <input
          type="range"
          min={0}
          max={durationSec}
          step={0.02}
          value={Math.min(durationSec, timeSec)}
          onChange={(e) => handleSeek(Number(e.target.value))}
          className="h-1.5 min-w-[120px] flex-1 cursor-pointer accent-[var(--cv-accent)]"
        />

        <span className="font-mono text-[11px] tabular-nums text-[var(--cv-text-muted)]">
          {timeSec.toFixed(2)}s / {durationSec.toFixed(1)}s · 60fps
        </span>

        <div className="ml-auto flex items-center gap-1.5">
          <button
            type="button"
            onClick={() => setShowCode((v) => !v)}
            className={`inline-flex h-8 items-center gap-1 rounded-lg border px-2.5 text-xs font-medium transition ${
              showCode
                ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
            }`}
          >
            <Code2 className="h-3.5 w-3.5" />
            <span>{t('motion.code')}</span>
          </button>

          <button
            type="button"
            onClick={() => void handleCopyCode()}
            className="inline-flex h-8 items-center gap-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)]"
          >
            {copied ? (
              <Check className="h-3.5 w-3.5 text-emerald-500" />
            ) : (
              <Copy className="h-3.5 w-3.5" />
            )}
            <span>{copied ? t('motion.copied') : t('motion.copy')}</span>
          </button>

          <button
            type="button"
            onClick={handleDownloadHtml}
            className="inline-flex h-8 items-center gap-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)]"
          >
            <Download className="h-3.5 w-3.5" />
            <span>HTML</span>
          </button>
        </div>
      </div>

      {showCode && (
        <div className="max-h-64 overflow-auto border-t border-[var(--cv-border)] bg-[var(--cv-well)] p-3">
          <pre className="font-mono text-[11px] leading-relaxed text-[var(--cv-text-secondary)]">
            {html}
          </pre>
        </div>
      )}
    </div>
  )
}
