import type { ReactNode } from 'react'
import { useEffect, useRef, useState } from 'react'
import {
  Check,
  Code2,
  Copy,
  Download,
  Eye,
  Film,
  Layers,
  Loader2,
  Mic,
  MoreHorizontal,
  Pause,
  Play,
  RotateCcw,
  X,
} from 'lucide-react'
import type { AssetItem } from '../../api/client'
import { useT } from '../../i18n'
import type { MotionExportProfile } from './motionExporter'
import {
  materializeSandboxedMotionHtml,
  type AuthoritativeAssetManifestEntry,
} from './sandboxMaterializer'
import {
  highlightObjectInIframe,
  inspectBoundObjectsInIframe,
  type RuntimeProbeResult,
} from './runtimeProbe'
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
  audioAssets?: AssetItem[]
  selectedAudioId?: string
  onSelectAudioId?: (id: string) => void
  exporting?: boolean
  exportProgress?: number
  exportProfile?: MotionExportProfile
  onChangeExportProfile?: (profile: MotionExportProfile) => void
  exportedResult?: {
    format: 'mp4' | 'webm'
    downloadUrl: string
    fileName: string
    width?: number
    height?: number
    fps?: number
    durationSec?: number
  } | null
  exportError?: string | null
  onExportMp4?: () => void
  onSendToCanvas?: () => void
  critiquing?: boolean
  critiqueBanner?: {
    status: 'passed' | 'repaired' | 'needs_review' | 'failed'
    message: string
  } | null
  onRunCritique?: () => void
  onCancelCritique?: () => void
  onAcceptDraft?: () => void
  sourceKind?: 'preset' | 'ai'
  assetManifest?: AuthoritativeAssetManifestEntry[] | null
  legacyLogoUrl?: string | null
  leadingSlot?: ReactNode
  externalSeekSec?: number | null
  highlightObjectId?: string | null
  onRegisterProbeApi?: (
    api: {
      probeAt: (
        timeSec: number,
        runSessionId: string,
      ) => Promise<{
        probe: RuntimeProbeResult
        jsErrors: string[]
        blankFrameCount: number
      }>
    } | null,
  ) => void
}

export function MotionPlayer({
  html,
  durationSec,
  aspectRatio,
  title,
  presetLabel,
  audioAssets = [],
  selectedAudioId = '',
  onSelectAudioId,
  exporting = false,
  exportProgress = 0,
  exportProfile = '540p24',
  onChangeExportProfile,
  exportedResult = null,
  exportError = null,
  onExportMp4,
  onSendToCanvas,
  critiquing = false,
  critiqueBanner = null,
  onRunCritique,
  onCancelCritique,
  onAcceptDraft,
  sourceKind = 'preset',
  assetManifest = null,
  legacyLogoUrl = null,
  leadingSlot,
  externalSeekSec = null,
  highlightObjectId = null,
  onRegisterProbeApi,
}: MotionPlayerProps) {
  const t = useT()
  const iframeRef = useRef<HTMLIFrameElement>(null)
  const runtimeErrorsRef = useRef<string[]>([])
  const runtimeReadyRef = useRef(false)
  const [integrityAlert, setIntegrityAlert] = useState<{
    status: 'INVALID_RENDER' | 'PIECE_INTEGRITY_FAILED'
    detail: string
  } | null>(null)
  const toolbarRef = useRef<HTMLDivElement>(null)
  const moreMenuRef = useRef<HTMLDivElement>(null)
  const [toolbarWidth, setToolbarWidth] = useState(1100)
  const [playing, setPlaying] = useState(true)
  const [timeSec, setTimeSec] = useState(0)
  const [showCode, setShowCode] = useState(false)
  const [showAudioMenu, setShowAudioMenu] = useState(false)
  const [showMoreMenu, setShowMoreMenu] = useState(false)
  const [copied, setCopied] = useState(false)
  const [materializedHtml, setMaterializedHtml] = useState(html)

  useEffect(() => {
    let active = true
    const needsMaterialize =
      html.includes('/api/v1/assets/') ||
      html.includes('data-cv-asset-id') ||
      html.includes('/motion/vendor/three/') ||
      html.includes('/motion/canvloom-three-bridge.js') ||
      (assetManifest !== null && assetManifest !== undefined && assetManifest.length > 0)
    if (!needsMaterialize) {
      setMaterializedHtml(html)
      return
    }
    const ctrl = new AbortController()
    void materializeSandboxedMotionHtml(html, {
      assetManifest,
      legacyLogoUrl,
      signal: ctrl.signal,
    })
      .then((res) => {
        if (!active) return
        if (res.errors.length > 0) {
          // P1-6: Refuse to load unsafe / unauthorized candidate HTML into the preview iframe.
          setMaterializedHtml(
            '<!doctype html><html><head><meta http-equiv="Content-Security-Policy" content="default-src \'none\'; style-src \'unsafe-inline\'" /></head><body style="margin:0;background:#0f172a;color:#fca5a5;font-family:system-ui,sans-serif;display:flex;align-items:center;justify-content:center;height:100vh;padding:24px;text-align:center;"><div>Blocked unsafe motion asset candidate</div></body></html>',
          )
          setIntegrityAlert({
            status: 'PIECE_INTEGRITY_FAILED',
            detail: `素材安全校验失败（已拒绝加载不安全候选）：${res.errors.map((e) => `[${e.code}] ${e.detail}`).join('；')}`,
          })
          return
        }
        setMaterializedHtml(res.html)
      })
      .catch((err) => {
        if (!active || ctrl.signal.aborted) return
        setMaterializedHtml(
          '<!doctype html><html><head><meta http-equiv="Content-Security-Policy" content="default-src \'none\'" /></head><body style="margin:0;background:#0f172a;"></body></html>',
        )
        setIntegrityAlert({
          status: 'INVALID_RENDER',
          detail: `可信宿主素材准备失败（已阻止加载）：${err instanceof Error ? err.message : String(err)}`,
        })
      })
    return () => {
      active = false
      ctrl.abort()
    }
  }, [assetManifest, html, legacyLogoUrl])

  useEffect(() => {
    const el = toolbarRef.current
    if (!el) return
    const update = () => {
      const w = el.getBoundingClientRect().width
      if (w > 0) setToolbarWidth(Math.round(w))
    }
    update()
    if (typeof ResizeObserver !== 'undefined') {
      const ro = new ResizeObserver(update)
      ro.observe(el)
      return () => ro.disconnect()
    }
    window.addEventListener('resize', update)
    return () => window.removeEventListener('resize', update)
  }, [])

  useEffect(() => {
    if (!showMoreMenu && !showAudioMenu) return
    const onPointerDown = (e: PointerEvent) => {
      if (
        showMoreMenu &&
        moreMenuRef.current &&
        !moreMenuRef.current.contains(e.target as Node)
      ) {
        setShowMoreMenu(false)
      }
    }
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setShowMoreMenu(false)
        setShowAudioMenu(false)
      }
    }
    window.addEventListener('pointerdown', onPointerDown)
    window.addEventListener('keydown', onKeyDown)
    return () => {
      window.removeEventListener('pointerdown', onPointerDown)
      window.removeEventListener('keydown', onKeyDown)
    }
  }, [showMoreMenu, showAudioMenu])

  // Container-width-aware responsive tiers (works cleanly across all viewports & browser zoom levels).
  const toolbarTier: 'wide' | 'medium' | 'compact' | 'narrow' =
    toolbarWidth >= 980
      ? 'wide'
      : toolbarWidth >= 720
        ? 'medium'
        : toolbarWidth >= 520
          ? 'compact'
          : 'narrow'

  const showResolutionPill = toolbarTier === 'wide'
  const showSourceBadge = toolbarTier !== 'narrow'
  const inlineSecondaryButtons = toolbarTier === 'wide' || toolbarTier === 'medium'
  const showSecondaryLabels = toolbarTier === 'wide'
  const showInlineSendToCanvas = toolbarTier === 'wide' || toolbarTier === 'medium'
  const showInlineCritique = toolbarTier !== 'narrow'
  const showCritiqueLabel = toolbarTier === 'wide' || toolbarTier === 'medium'
  const showInlineProfile = toolbarTier === 'wide' || toolbarTier === 'medium'
  const showMoreTrigger = toolbarTier === 'compact' || toolbarTier === 'narrow'

  useEffect(() => {
    setPlaying(true)
    setTimeSec(0)
  }, [html])

  useEffect(() => {
    if (externalSeekSec === null || externalSeekSec === undefined) return
    setTimeSec(externalSeekSec)
    setPlaying(false)
    iframeRef.current?.contentWindow?.postMessage(
      { type: 'canvloom-seek', timeSec: externalSeekSec },
      '*',
    )
  }, [externalSeekSec])

  useEffect(() => {
    runtimeErrorsRef.current = []
    runtimeReadyRef.current = false
    setIntegrityAlert(null)
    highlightObjectInIframe(iframeRef.current, highlightObjectId ?? null)
    if (!html || sourceKind !== 'ai') return
    const timer = window.setTimeout(() => {
      if (!runtimeReadyRef.current) {
        setIntegrityAlert({
          status: 'INVALID_RENDER',
          detail:
            'Runtime/GSAP 未在沙盒内就绪（可能受 CSP 或脚本初始化阻塞）。预览仍保留，可使用手动微调或重新检查代码。',
        })
      }
    }, 4500)
    return () => window.clearTimeout(timer)
  }, [highlightObjectId, html, sourceKind])

  useEffect(() => {
    if (!onRegisterProbeApi) return
    onRegisterProbeApi({
      probeAt: async (targetTimeSec: number, runSessionId: string) => {
        if (!iframeRef.current) {
          throw new Error('Motion preview iframe is not mounted')
        }
        const probe = await inspectBoundObjectsInIframe(iframeRef.current, {
          timeSec: targetTimeSec,
          runSessionId,
        })
        const hasVisibleObject = probe.objects.some(
          (o) =>
            o.existsAtRuntime &&
            o.visible &&
            o.effectiveOpacity > 0.01 &&
            o.bbox.width > 0 &&
            o.bbox.height > 0,
        )
        return {
          probe,
          jsErrors: [...runtimeErrorsRef.current],
          blankFrameCount: probe.objects.length > 0 && !hasVisibleObject ? 1 : 0,
        }
      },
    })
    return () => onRegisterProbeApi(null)
  }, [onRegisterProbeApi])

  useEffect(() => {
    const onMsg = (e: MessageEvent) => {
      if (iframeRef.current && e.source !== iframeRef.current.contentWindow) {
        return
      }
      const d = e.data as
        | {
            type?: string
            timeSec?: number
            playing?: boolean
            hasBridge?: boolean
            durationSec?: number
            error?: string
            message?: string
            assetStatus?: {
              total?: number
              loaded?: number
              failed?: Array<{ objectId?: string; assetId?: string; reason?: string }>
            }
            threeStatus?: {
              isThreePiece?: boolean
              available?: boolean
              reason?: string
              error?: string
            }
          }
        | undefined
      if (d?.type === 'canvloom-three-error') {
        setIntegrityAlert({
          status: 'INVALID_RENDER',
          detail: `Three.js 三维渲染失败（${d.threeStatus?.reason || 'three_error'}）：${d.error || d.threeStatus?.error || 'WebGL2 不可用或上下文丢失'}`,
        })
        return
      }
      if (d?.type === 'canvloom-ready') {
        runtimeReadyRef.current = true
        const failedAssets = d.assetStatus?.failed ?? []
        if (d.threeStatus?.isThreePiece && !d.threeStatus?.available) {
          setIntegrityAlert({
            status: 'INVALID_RENDER',
            detail: `Three.js 三维渲染不可用（${d.threeStatus.reason || 'webgl_unavailable'}）：${d.threeStatus.error || 'WebGL2 不可用或未注册三维对象'}`,
          })
        } else if (failedAssets.length > 0) {
          setIntegrityAlert({
            status: 'PIECE_INTEGRITY_FAILED',
            detail: `沙盒素材加载失败（${failedAssets.length} 项）：${failedAssets.map((f) => `${f.objectId || f.assetId || 'img'}:${f.reason || 'failed'}`).join(', ')}`,
          })
        } else if (d.hasBridge === false) {
          setIntegrityAlert({
            status: 'INVALID_RENDER',
            detail: '沙盒缺少 CanvloomMotion 时间轴桥接（hasBridge=false）。',
          })
        } else if (
          typeof d.durationSec === 'number' &&
          durationSec > 0 &&
          Math.abs(d.durationSec - durationSec) > Math.max(1.5, durationSec * 0.2)
        ) {
          setIntegrityAlert({
            status: 'PIECE_INTEGRITY_FAILED',
            detail: `时间轴注册时长 (${d.durationSec.toFixed(1)}s) 与声明时长 (${durationSec}s) 不一致。`,
          })
        }
      } else if (d?.type === 'canvloom-time' && typeof d.timeSec === 'number') {
        runtimeReadyRef.current = true
        setTimeSec(d.timeSec)
        if (typeof d.playing === 'boolean') setPlaying(d.playing)
      } else if (
        d?.type === 'canvloom-error' ||
        d?.type === 'canvloom-runtime-error'
      ) {
        const msg = String(d.error || d.message || 'unknown sandbox error').slice(0, 200)
        runtimeErrorsRef.current = [...runtimeErrorsRef.current.slice(-9), msg]
        setIntegrityAlert({
          status: 'PIECE_INTEGRITY_FAILED',
          detail: `运行时脚本异常：${msg}（未自动触发付费重生成，可手动微调或查看代码）`,
        })
      }
    }
    window.addEventListener('message', onMsg)
    return () => window.removeEventListener('message', onMsg)
  }, [durationSec])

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
    <div className="flex min-h-0 min-w-0 flex-1 flex-col bg-[var(--cv-bg)]">
      {/* Top Stage Telemetry Bar */}
      <div
        ref={toolbarRef}
        data-testid="motion-toolbar"
        data-toolbar-tier={toolbarTier}
        className="flex h-11 shrink-0 items-center justify-between gap-2 border-b border-[var(--cv-border)] bg-[var(--cv-card)] px-3 sm:px-4"
      >
        <div className="flex min-w-0 flex-1 items-center gap-2 overflow-hidden">
          {leadingSlot}
          {showSourceBadge && (
            <span
              className={`shrink-0 whitespace-nowrap rounded-md px-1.5 py-0.5 text-[10px] font-semibold ${
                sourceKind === 'ai'
                  ? 'bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                  : 'border border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-muted)]'
              }`}
            >
              {sourceKind === 'ai' ? t('motion.sourceAI') : t('motion.sourcePreset')}
            </span>
          )}
          <span
            data-testid="motion-toolbar-title"
            title={presetLabel}
            className="min-w-0 truncate text-xs font-semibold text-[var(--cv-text)]"
          >
            {presetLabel}
          </span>
          {showResolutionPill && (
            <span className="shrink-0 whitespace-nowrap rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-0.5 font-mono text-[10px] text-[var(--cv-text-muted)]">
              {resolutionLabel} · 60fps · GSAP 3
            </span>
          )}
        </div>

        <div className="relative flex shrink-0 items-center gap-1.5">
          {inlineSecondaryButtons && onSelectAudioId && (
            <div className="relative shrink-0">
              <button
                type="button"
                onClick={() => setShowAudioMenu((v) => !v)}
                className={`inline-flex h-7 shrink-0 items-center justify-center gap-1 whitespace-nowrap rounded-lg border text-[11px] font-medium transition ${
                  showSecondaryLabels ? 'px-2' : 'w-7 px-0'
                } ${
                  selectedAudioId
                    ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                    : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
                }`}
                title={t('motion.audioTrack')}
                aria-label={t('motion.audioTrack')}
              >
                <Mic className="h-3.5 w-3.5 shrink-0" />
                {showSecondaryLabels && <span>{t('motion.audioTrack')}</span>}
              </button>

              {showAudioMenu && (
                <div className="absolute right-0 top-full z-40 mt-1.5 w-60 max-w-[calc(100vw-2rem)] space-y-1 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-2 shadow-2xl">
                  <div className="px-1.5 pb-1 text-[10px] font-semibold text-[var(--cv-text-muted)]">
                    {t('motion.audioTrack')}
                  </div>
                  <button
                    type="button"
                    onClick={() => {
                      onSelectAudioId('')
                      setShowAudioMenu(false)
                    }}
                    className={`flex w-full items-center justify-between rounded-lg px-2 py-1.5 text-left text-[11px] ${
                      !selectedAudioId
                        ? 'bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                        : 'text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
                    }`}
                  >
                    <span>{t('motion.noAudioTrack')}</span>
                    {!selectedAudioId && <Check className="h-3 w-3 shrink-0" />}
                  </button>
                  {audioAssets.map((a) => (
                    <button
                      key={a.id}
                      type="button"
                      onClick={() => {
                        onSelectAudioId(a.id)
                        setShowAudioMenu(false)
                      }}
                      className={`flex w-full items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-left text-[11px] ${
                        selectedAudioId === a.id
                          ? 'bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                          : 'text-[var(--cv-text)] hover:bg-[var(--cv-hover)]'
                      }`}
                    >
                      <span className="truncate">{a.fileName}</span>
                      {selectedAudioId === a.id && (
                        <Check className="h-3 w-3 shrink-0" />
                      )}
                    </button>
                  ))}
                </div>
              )}
            </div>
          )}

          {inlineSecondaryButtons && (
            <>
              <button
                type="button"
                onClick={() => setShowCode((v) => !v)}
                title={t('motion.code')}
                aria-label={t('motion.code')}
                className={`inline-flex h-7 shrink-0 items-center justify-center gap-1 whitespace-nowrap rounded-lg border text-[11px] font-medium transition ${
                  showSecondaryLabels ? 'px-2' : 'w-7 px-0'
                } ${
                  showCode
                    ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                    : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
                }`}
              >
                <Code2 className="h-3.5 w-3.5 shrink-0" />
                {showSecondaryLabels && <span>{t('motion.code')}</span>}
              </button>

              <button
                type="button"
                onClick={() => void handleCopyCode()}
                title={copied ? t('motion.copied') : t('motion.copy')}
                aria-label={copied ? t('motion.copied') : t('motion.copy')}
                className={`inline-flex h-7 shrink-0 items-center justify-center gap-1 whitespace-nowrap rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] text-[11px] font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] ${
                  showSecondaryLabels ? 'px-2' : 'w-7 px-0'
                }`}
              >
                {copied ? (
                  <Check className="h-3.5 w-3.5 shrink-0 text-emerald-500" />
                ) : (
                  <Copy className="h-3.5 w-3.5 shrink-0" />
                )}
                {showSecondaryLabels && (
                  <span>{copied ? t('motion.copied') : t('motion.copy')}</span>
                )}
              </button>

              <button
                type="button"
                onClick={handleDownloadHtml}
                title="HTML"
                aria-label="HTML"
                className={`inline-flex h-7 shrink-0 items-center justify-center gap-1 whitespace-nowrap rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] text-[11px] font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] ${
                  showSecondaryLabels ? 'px-2' : 'w-7 px-0'
                }`}
              >
                <Download className="h-3.5 w-3.5 shrink-0" />
                {showSecondaryLabels && <span>HTML</span>}
              </button>
            </>
          )}

          {showInlineCritique && onRunCritique && (
            <button
              type="button"
              disabled={critiquing}
              onClick={onRunCritique}
              className={`inline-flex h-7 shrink-0 items-center justify-center gap-1 whitespace-nowrap rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] text-[11px] font-medium text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)] disabled:opacity-60 ${
                showCritiqueLabel ? 'px-2' : 'w-7 px-0'
              }`}
              title={critiquing ? t('motion.vlmChecking') : t('motion.vlmCritic')}
              aria-label={critiquing ? t('motion.vlmChecking') : t('motion.vlmCritic')}
            >
              {critiquing ? (
                <Loader2 className="h-3.5 w-3.5 shrink-0 animate-spin text-[var(--cv-accent)]" />
              ) : (
                <Eye className="h-3.5 w-3.5 shrink-0 text-[var(--cv-accent)]" />
              )}
              {showCritiqueLabel && (
                <span>
                  {critiquing ? t('motion.vlmChecking') : t('motion.vlmCritic')}
                </span>
              )}
            </button>
          )}

          {showInlineSendToCanvas && onSendToCanvas && (
            <button
              type="button"
              onClick={onSendToCanvas}
              title={t('motion.sendToCanvas')}
              className="inline-flex h-7 shrink-0 items-center justify-center gap-1 whitespace-nowrap rounded-lg border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-2.5 text-[11px] font-medium text-[var(--cv-accent-text)] transition hover:opacity-85"
            >
              <Layers className="h-3.5 w-3.5 shrink-0" />
              <span>{t('motion.sendToCanvas')}</span>
            </button>
          )}

          {showInlineProfile && onExportMp4 && onChangeExportProfile && !exporting && (
            <button
              type="button"
              onClick={() =>
                onChangeExportProfile(
                  exportProfile === '1080p30' ? '540p24' : '1080p30',
                )
              }
              title={
                exportProfile === '1080p30'
                  ? 'Switch to 540p·24fps fast export'
                  : 'Switch to 1080p·30fps HD export'
              }
              className={`inline-flex h-7 shrink-0 items-center justify-center whitespace-nowrap rounded-lg border px-2 font-mono text-[10px] font-medium transition ${
                exportProfile === '1080p30'
                  ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                  : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
              }`}
            >
              {exportProfile === '1080p30'
                ? t('motion.exportHd')
                : t('motion.exportFast')}
            </button>
          )}

          {onExportMp4 && (
            <button
              type="button"
              disabled={exporting}
              onClick={onExportMp4}
              title={t('motion.exportMp4')}
              className="inline-flex h-7 shrink-0 items-center justify-center gap-1 whitespace-nowrap rounded-lg bg-[var(--cv-accent)] px-2.5 text-[11px] font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)] disabled:opacity-60"
            >
              {exporting ? (
                <>
                  <Loader2 className="h-3.5 w-3.5 shrink-0 animate-spin" />
                  <span>
                    {t('motion.exporting')} {exportProgress}%
                  </span>
                </>
              ) : (
                <>
                  <Film className="h-3.5 w-3.5 shrink-0" />
                  <span>{t('motion.exportMp4')}</span>
                </>
              )}
            </button>
          )}

          {showMoreTrigger && (
            <div ref={moreMenuRef} className="relative shrink-0">
              <button
                type="button"
                data-testid="motion-toolbar-more-btn"
                aria-expanded={showMoreMenu}
                aria-haspopup="menu"
                title={t('motion.moreActions')}
                aria-label={t('motion.moreActions')}
                onClick={() => setShowMoreMenu((v) => !v)}
                className={`inline-flex h-7 w-7 shrink-0 items-center justify-center whitespace-nowrap rounded-lg border text-[11px] font-medium transition ${
                  showMoreMenu
                    ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                    : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
                }`}
              >
                <MoreHorizontal className="h-3.5 w-3.5 shrink-0" />
              </button>

              {showMoreMenu && (
                <div
                  role="menu"
                  data-testid="motion-toolbar-more-menu"
                  className="absolute right-0 top-full z-40 mt-1.5 w-52 max-w-[calc(100vw-2rem)] space-y-1 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-1.5 shadow-2xl"
                >
                  <div className="truncate px-2 py-1 font-mono text-[10px] text-[var(--cv-text-muted)]">
                    {resolutionLabel} · 60fps · GSAP 3
                  </div>
                  {!showInlineCritique && onRunCritique && (
                    <button
                      type="button"
                      role="menuitem"
                      disabled={critiquing}
                      onClick={() => {
                        setShowMoreMenu(false)
                        onRunCritique()
                      }}
                      className="flex w-full items-center gap-2 whitespace-nowrap rounded-lg px-2 py-1.5 text-left text-[11px] font-medium text-[var(--cv-text)] transition hover:bg-[var(--cv-hover)] disabled:opacity-60"
                    >
                      {critiquing ? (
                        <Loader2 className="h-3.5 w-3.5 shrink-0 animate-spin text-[var(--cv-accent)]" />
                      ) : (
                        <Eye className="h-3.5 w-3.5 shrink-0 text-[var(--cv-accent)]" />
                      )}
                      <span>
                        {critiquing ? t('motion.vlmChecking') : t('motion.vlmCritic')}
                      </span>
                    </button>
                  )}
                  {onSendToCanvas && (
                    <button
                      type="button"
                      role="menuitem"
                      onClick={() => {
                        setShowMoreMenu(false)
                        onSendToCanvas()
                      }}
                      className="flex w-full items-center gap-2 whitespace-nowrap rounded-lg px-2 py-1.5 text-left text-[11px] font-medium text-[var(--cv-accent-text)] transition hover:bg-[var(--cv-accent-soft)]"
                    >
                      <Layers className="h-3.5 w-3.5 shrink-0" />
                      <span>{t('motion.sendToCanvas')}</span>
                    </button>
                  )}
                  <button
                    type="button"
                    role="menuitem"
                    onClick={() => {
                      setShowCode((v) => !v)
                      setShowMoreMenu(false)
                    }}
                    className="flex w-full items-center gap-2 whitespace-nowrap rounded-lg px-2 py-1.5 text-left text-[11px] font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)]"
                  >
                    <Code2 className="h-3.5 w-3.5 shrink-0" />
                    <span>{t('motion.code')}</span>
                  </button>
                  <button
                    type="button"
                    role="menuitem"
                    onClick={() => {
                      void handleCopyCode()
                      setShowMoreMenu(false)
                    }}
                    className="flex w-full items-center gap-2 whitespace-nowrap rounded-lg px-2 py-1.5 text-left text-[11px] font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)]"
                  >
                    {copied ? (
                      <Check className="h-3.5 w-3.5 shrink-0 text-emerald-500" />
                    ) : (
                      <Copy className="h-3.5 w-3.5 shrink-0" />
                    )}
                    <span>{copied ? t('motion.copied') : t('motion.copy')}</span>
                  </button>
                  <button
                    type="button"
                    role="menuitem"
                    onClick={() => {
                      handleDownloadHtml()
                      setShowMoreMenu(false)
                    }}
                    className="flex w-full items-center gap-2 whitespace-nowrap rounded-lg px-2 py-1.5 text-left text-[11px] font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)]"
                  >
                    <Download className="h-3.5 w-3.5 shrink-0" />
                    <span>HTML</span>
                  </button>
                  {onExportMp4 && onChangeExportProfile && !exporting && (
                    <button
                      type="button"
                      role="menuitem"
                      onClick={() => {
                        onChangeExportProfile(
                          exportProfile === '1080p30' ? '540p24' : '1080p30',
                        )
                        setShowMoreMenu(false)
                      }}
                      className="flex w-full items-center justify-between gap-2 whitespace-nowrap rounded-lg px-2 py-1.5 text-left text-[11px] font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)]"
                    >
                      <span>{t('motion.exportMp4')}</span>
                      <span className="font-mono text-[10px] text-[var(--cv-accent-text)]">
                        {exportProfile === '1080p30'
                          ? t('motion.exportHd')
                          : t('motion.exportFast')}
                      </span>
                    </button>
                  )}
                  {onSelectAudioId && (
                    <div className="border-t border-[var(--cv-border)] pt-1">
                      <div className="px-2 py-1 text-[10px] font-semibold text-[var(--cv-text-muted)]">
                        {t('motion.audioTrack')}
                      </div>
                      <button
                        type="button"
                        role="menuitem"
                        onClick={() => {
                          onSelectAudioId('')
                          setShowMoreMenu(false)
                        }}
                        className={`flex w-full items-center justify-between whitespace-nowrap rounded-lg px-2 py-1 text-left text-[11px] ${
                          !selectedAudioId
                            ? 'bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                            : 'text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
                        }`}
                      >
                        <span>{t('motion.noAudioTrack')}</span>
                        {!selectedAudioId && <Check className="h-3 w-3 shrink-0" />}
                      </button>
                      {audioAssets.map((a) => (
                        <button
                          key={a.id}
                          type="button"
                          role="menuitem"
                          onClick={() => {
                            onSelectAudioId(a.id)
                            setShowMoreMenu(false)
                          }}
                          className={`flex w-full items-center justify-between gap-2 rounded-lg px-2 py-1 text-left text-[11px] ${
                            selectedAudioId === a.id
                              ? 'bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                              : 'text-[var(--cv-text)] hover:bg-[var(--cv-hover)]'
                          }`}
                        >
                          <span className="truncate">{a.fileName}</span>
                          {selectedAudioId === a.id && (
                            <Check className="h-3 w-3 shrink-0" />
                          )}
                        </button>
                      ))}
                    </div>
                  )}
                </div>
              )}
            </div>
          )}
        </div>
      </div>

      {integrityAlert && (
        <div
          data-testid="motion-integrity-warning"
          data-integrity-status={integrityAlert.status}
          className="flex items-center justify-between gap-2 border-b border-amber-500/40 bg-amber-500/10 px-4 py-1.5 text-[11px] text-amber-400"
        >
          <span>
            <strong>[{integrityAlert.status}]</strong> {integrityAlert.detail}
          </span>
          <button
            type="button"
            onClick={() => setIntegrityAlert(null)}
            className="shrink-0 rounded border border-amber-500/30 px-1.5 py-0.5 text-[10px] hover:bg-amber-500/20"
          >
            ✕
          </button>
        </div>
      )}

      {(exportError || exportedResult || critiqueBanner) && (
        <div
          className={`flex items-center justify-between gap-2 border-b border-[var(--cv-border)] px-4 py-1.5 text-[11px] ${
            exportError || (!exportedResult && critiqueBanner?.status === 'failed')
              ? 'bg-rose-500/10 text-rose-500'
              : !exportedResult && critiqueBanner?.status === 'needs_review'
                ? 'bg-amber-500/10 text-amber-500'
                : 'bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
          }`}
        >
          <span>
            {exportError
              ? exportError
              : exportedResult
                ? `${t('motion.exportSuccess')} (${exportedResult.format.toUpperCase()}${
                    exportedResult.width && exportedResult.fps
                      ? ` · ${exportedResult.width}×${exportedResult.height} · ${exportedResult.fps}fps · ${exportedResult.durationSec}s`
                      : ''
                  })`
                : critiqueBanner?.message}
          </span>
          <div className="flex shrink-0 items-center gap-1.5">
            {critiquing && onAcceptDraft && (
              <button
                type="button"
                data-testid="motion-accept-draft-btn"
                onClick={onAcceptDraft}
                className="rounded-md border border-current/30 px-2 py-0.5 font-medium hover:bg-current/10"
              >
                {t('motion.acceptDraft')}
              </button>
            )}
            {critiquing && onCancelCritique && (
              <button
                type="button"
                data-testid="motion-cancel-critique-btn"
                onClick={onCancelCritique}
                className="rounded-md border border-current/30 px-2 py-0.5 font-medium hover:bg-current/10"
              >
                {t('motion.cancelCritique')}
              </button>
            )}
            {exportedResult && (
              <a
                href={exportedResult.downloadUrl}
                download={exportedResult.fileName}
                className="inline-flex items-center gap-1 rounded-md bg-[var(--cv-accent)] px-2 py-0.5 font-semibold text-[var(--cv-accent-fg)] hover:bg-[var(--cv-accent-hover)]"
              >
                <Download className="h-3 w-3" />
                <span>{exportedResult.fileName}</span>
              </a>
            )}
          </div>
        </div>
      )}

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
            srcDoc={materializedHtml}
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
