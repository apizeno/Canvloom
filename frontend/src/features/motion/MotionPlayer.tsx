import { useEffect, useRef, useState } from 'react'
import {
  Check,
  Code2,
  Copy,
  Download,
  Pause,
  Play,
  RotateCcw,
  X,
} from 'lucide-react'
import { useT } from '../../i18n'
import {
  MOTION_ASPECT_RATIOS,
  type MotionAspectRatio,
} from './motionPresets'

interface MotionPlayerProps {
  html: string
  durationSec: number
  aspectRatio: MotionAspectRatio
  title: string
  presetLabel: string
}

export function MotionPlayer({
  html,
  durationSec,
  aspectRatio,
  title,
  presetLabel,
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

  const ratioMeta =
    MOTION_ASPECT_RATIOS.find((r) => r.value === aspectRatio) ??
    MOTION_ASPECT_RATIOS[0]
  const resolutionLabel = ratioMeta.resolution
  const stageSizeClass = ratioMeta.stageClass

  const tickStep =
    durationSec <= 10
      ? 2
      : durationSec <= 20
        ? 4
        : durationSec <= 35
          ? 5
          : durationSec <= 90
            ? 15
            : durationSec <= 180
              ? 30
              : 60
  const ticks: number[] = []
  for (let s = 0; s <= durationSec; s += tickStep) ticks.push(s)
  if (ticks[ticks.length - 1] !== durationSec) ticks.push(durationSec)
  const progressPct = Math.min(100, Math.max(0, (timeSec / durationSec) * 100))

  return (
    <div className="flex min-h-0 flex-1 flex-col bg-[var(--cv-bg)]">
      {/* Top Stage Telemetry Bar */}
      <div className="flex h-11 shrink-0 items-center justify-between border-b border-[var(--cv-border)] bg-[var(--cv-card)] px-4">
        <div className="flex min-w-0 items-center gap-2">
          <span className="truncate text-xs font-semibold text-[var(--cv-text)]">
            {presetLabel}
          </span>
          <span className="rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-0.5 font-mono text-[10px] text-[var(--cv-text-muted)]">
            {resolutionLabel} · 60fps · GSAP 3
          </span>
        </div>

        <div className="flex items-center gap-1.5">
          <button
            type="button"
            onClick={() => setShowCode((v) => !v)}
            className={`inline-flex h-7 items-center gap-1 rounded-lg border px-2.5 text-[11px] font-medium transition ${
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
            className="inline-flex h-7 items-center gap-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-[11px] font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)]"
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
            className="inline-flex h-7 items-center gap-1 rounded-lg bg-[var(--cv-accent)] px-2.5 text-[11px] font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)]"
          >
            <Download className="h-3.5 w-3.5" />
            <span>HTML</span>
          </button>
        </div>
      </div>

      {/* Dot-Grid Engineering Stage */}
      <div
        className="relative flex min-h-0 flex-1 items-center justify-center overflow-hidden p-5 sm:p-8"
        style={{
          backgroundImage:
            'radial-gradient(var(--cv-border) 1px, transparent 1px)',
          backgroundSize: '20px 20px',
        }}
      >
        <div
          className={`relative overflow-hidden rounded-2xl border border-[var(--cv-border)] bg-black shadow-2xl ring-1 ring-black/10 ${stageSizeClass}`}
        >
          <iframe
            ref={iframeRef}
            title={title}
            srcDoc={html}
            sandbox="allow-scripts"
            className="h-full w-full border-0"
          />
        </div>

        {/* Slide-over Source Code Drawer */}
        {showCode && (
          <div className="absolute inset-y-3 right-3 z-20 flex w-[min(480px,92%)] flex-col overflow-hidden rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-card)] shadow-2xl">
            <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-3.5 py-2.5">
              <span className="font-mono text-xs font-semibold text-[var(--cv-text)]">
                scene.html (GSAP 3 Deterministic)
              </span>
              <button
                type="button"
                onClick={() => setShowCode(false)}
                className="rounded-md p-1 text-[var(--cv-text-muted)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <pre className="min-h-0 flex-1 overflow-auto bg-[var(--cv-well)] p-3 font-mono text-[11px] leading-relaxed text-[var(--cv-text-secondary)]">
              {html}
            </pre>
          </div>
        )}
      </div>

      {/* Bottom Precision Timeline Dock */}
      <div className="shrink-0 border-t border-[var(--cv-border)] bg-[var(--cv-card)] px-4 py-3">
        <div className="flex items-center gap-3">
          <div className="flex items-center gap-1.5">
            <button
              type="button"
              onClick={togglePlay}
              className="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-[var(--cv-accent)] text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)]"
              title={playing ? t('motion.pause') : t('motion.play')}
            >
              {playing ? (
                <Pause className="h-4 w-4" />
              ) : (
                <Play className="h-4 w-4" />
              )}
            </button>
            <button
              type="button"
              onClick={handleReplay}
              className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
              title={t('motion.replay')}
            >
              <RotateCcw className="h-3.5 w-3.5" />
            </button>
          </div>

          <div className="w-28 shrink-0 font-mono text-xs font-semibold tabular-nums text-[var(--cv-text)]">
            {timeSec.toFixed(2)}s{' '}
            <span className="font-normal text-[var(--cv-text-muted)]">
              / {durationSec.toFixed(1)}s
            </span>
          </div>

          {/* Ruler + Phase Track */}
          <div className="relative min-w-0 flex-1">
            <div className="mb-1 flex justify-between px-0.5 font-mono text-[9px] text-[var(--cv-text-muted)]">
              {ticks.map((sec) => (
                <span key={sec}>{sec}s</span>
              ))}
            </div>

            <div className="relative h-6 overflow-hidden rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)]">
              {/* Visual Motion Beat Segments */}
              <div className="pointer-events-none flex h-full w-full">
                <div className="flex w-[22%] items-center justify-center border-r border-[var(--cv-border)] bg-[var(--cv-accent-soft)] text-[9px] font-medium text-[var(--cv-accent-text)]">
                  Intro
                </div>
                <div className="flex w-[58%] items-center justify-center border-r border-[var(--cv-border)] text-[9px] font-medium text-[var(--cv-text-muted)]">
                  Motion Beats
                </div>
                <div className="flex w-[20%] items-center justify-center text-[9px] font-medium text-[var(--cv-text-muted)]">
                  Settle
                </div>
              </div>

              {/* Playhead Needle */}
              <div
                style={{ left: `${progressPct}%` }}
                className="pointer-events-none absolute inset-y-0 w-0.5 bg-[var(--cv-accent)] shadow-[0_0_8px_var(--cv-accent)]"
              />

              {/* Transparent Range Scrubber Overlay */}
              <input
                type="range"
                min={0}
                max={durationSec}
                step={0.02}
                value={Math.min(durationSec, timeSec)}
                onChange={(e) => handleSeek(Number(e.target.value))}
                aria-label="Timeline scrubber"
                className="absolute inset-0 h-full w-full cursor-ew-resize opacity-0"
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
