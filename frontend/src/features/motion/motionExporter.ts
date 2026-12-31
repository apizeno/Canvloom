import {
  exportMotionMp4Api,
  getMotionCapabilitiesApi,
  type AssetItem,
  type MotionFrameSamplePayload,
  type MotionPlannedFrame,
  type MotionRenderCapturePayload,
  type MotionSamplingPlan,
  type MotionSpec,
} from '../../api/client'
import type { MotionAspectRatio } from './motionPresets'
import {
  materializeSandboxedMotionHtml,
  TRUSTED_MOTION_SCRIPTS,
  type AuthoritativeAssetManifestEntry,
} from './sandboxMaterializer'

export { TRUSTED_MOTION_SCRIPTS }

export type MotionExportProfile = '540p24' | '1080p24' | '1080p30'

function resolveExportSize(
  ratio: MotionAspectRatio,
  profile: MotionExportProfile = '540p24',
): {
  width: number
  height: number
} {
  if (profile === '1080p30' || profile === '1080p24') {
    switch (ratio) {
      case '9:16':
        return { width: 1080, height: 1920 }
      case '1:1':
        return { width: 1080, height: 1080 }
      case '4:3':
        return { width: 1440, height: 1080 }
      case '3:4':
        return { width: 1080, height: 1440 }
      case '21:9':
        return { width: 2560, height: 1080 }
      case '2:3':
        return { width: 1080, height: 1620 }
      default:
        return { width: 1920, height: 1080 }
    }
  }
  switch (ratio) {
    case '9:16':
      return { width: 540, height: 960 }
    case '1:1':
      return { width: 720, height: 720 }
    case '4:3':
      return { width: 800, height: 600 }
    case '3:4':
      return { width: 600, height: 800 }
    case '21:9':
      return { width: 1008, height: 432 }
    case '2:3':
      return { width: 540, height: 810 }
    default:
      return { width: 960, height: 540 }
  }
}

export interface MotionExportOutcome {
  format: 'mp4' | 'webm'
  asset?: AssetItem
  downloadUrl: string
  fileName: string
  width: number
  height: number
  fps: number
  durationSec: number
}

function createAbortError(): Error {
  if (typeof DOMException !== 'undefined') {
    return new DOMException('Motion capture aborted', 'AbortError')
  }
  const err = new Error('Motion capture aborted')
  err.name = 'AbortError'
  return err
}

function throwIfAborted(signal?: AbortSignal): void {
  if (signal?.aborted) {
    throw createAbortError()
  }
}

async function prepareIsolatedHtml(
  html: string,
  signal?: AbortSignal,
  assetManifest?: AuthoritativeAssetManifestEntry[] | null,
  legacyLogoUrl?: string | null,
): Promise<string> {
  throwIfAborted(signal)
  const mat = await materializeSandboxedMotionHtml(html, {
    assetManifest,
    legacyLogoUrl,
    signal,
  })
  if (mat.errors.length > 0) {
    const summary = mat.errors.map((e) => `[${e.code}] ${e.detail}`).join('; ')
    throw new Error(`Motion sandbox asset validation failed: ${summary}`)
  }
  return mat.html
}

interface IsolatedSession {
  captureAt: (timeSec: number, quality?: number) => Promise<string>
  dispose: () => void
}

async function openIsolatedSandbox(
  html: string,
  width: number,
  height: number,
  signal?: AbortSignal,
  assetManifest?: AuthoritativeAssetManifestEntry[] | null,
  legacyLogoUrl?: string | null,
): Promise<IsolatedSession> {
  throwIfAborted(signal)
  const isolatedHtml = await prepareIsolatedHtml(html, signal, assetManifest, legacyLogoUrl)
  throwIfAborted(signal)

  const iframe = document.createElement('iframe')
  // STRICT ISOLATION (M1-01): allow-scripts ONLY — NO allow-same-origin!
  iframe.setAttribute('sandbox', 'allow-scripts')
  iframe.style.position = 'fixed'
  iframe.style.left = '-10000px'
  iframe.style.top = '0'
  iframe.style.width = `${width}px`
  iframe.style.height = `${height}px`
  iframe.style.border = '0'
  iframe.style.pointerEvents = 'none'
  document.body.appendChild(iframe)

  const pending = new Map<
    string,
    { resolve: (val: string) => void; reject: (err: Error) => void; timer: number }
  >()
  let disposed = false
  let loadTimer: number | null = null
  let rejectLoad: ((err: Error) => void) | null = null

  const onMessage = (e: MessageEvent) => {
    if (e.source !== iframe.contentWindow) return
    const d = e.data as {
      type?: string
      requestId?: string
      dataUrl?: string
      error?: string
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
    } | null
    if (!d || typeof d !== 'object') return
    if (d.type === 'canvloom-three-error') {
      const errMsg = `Three.js runtime error (${d.threeStatus?.reason || 'three_error'}): ${d.error || d.threeStatus?.error || 'WebGL2 unavailable or context lost'}`
      pending.forEach((p) => {
        window.clearTimeout(p.timer)
        p.reject(new Error(errMsg))
      })
      pending.clear()
      return
    }
    const reqId = String(d.requestId || '')
    const entry = pending.get(reqId)
    if (!entry) return
    if (d.type === 'canvloom-ready') {
      pending.delete(reqId)
      window.clearTimeout(entry.timer)
      if (d.threeStatus?.isThreePiece && !d.threeStatus?.available) {
        entry.reject(
          new Error(
            `Three.js runtime failed (${d.threeStatus.reason || 'webgl_unavailable'}): ${d.threeStatus.error || 'WebGL2 unavailable or no 3D parts registered'}`,
          ),
        )
        return
      }
      const failedAssets = d.assetStatus?.failed ?? []
      if (failedAssets.length > 0) {
        const detail = failedAssets
          .map((f) => `${f.objectId || f.assetId || 'img'}:${f.reason || 'failed'}`)
          .join(', ')
        entry.reject(new Error(`Motion sandbox asset load failed (${failedAssets.length}): ${detail}`))
        return
      }
      entry.resolve('ready')
    } else if (d.type === 'canvloom-frame-data' && d.dataUrl) {
      pending.delete(reqId)
      window.clearTimeout(entry.timer)
      entry.resolve(d.dataUrl)
    } else if (d.type === 'canvloom-frame-error') {
      pending.delete(reqId)
      window.clearTimeout(entry.timer)
      entry.reject(new Error(d.error || 'Isolated frame capture failed'))
    }
  }

  const dispose = (reason?: Error) => {
    if (disposed) return
    disposed = true
    signal?.removeEventListener('abort', onAbort)
    window.removeEventListener('message', onMessage)
    if (loadTimer !== null) {
      window.clearTimeout(loadTimer)
      loadTimer = null
    }
    if (rejectLoad) {
      const fn = rejectLoad
      rejectLoad = null
      fn(reason || new Error('Sandbox closed'))
    }
    try {
      iframe.contentWindow?.postMessage({ type: 'canvloom-dispose' }, '*')
    } catch {
      // Ignore postMessage errors when tearing down an isolated iframe.
    }
    pending.forEach((p) => {
      window.clearTimeout(p.timer)
      p.reject(reason || new Error('Sandbox closed'))
    })
    pending.clear()
    iframe.onload = null
    iframe.remove()
  }

  const onAbort = () => {
    dispose(createAbortError())
  }

  window.addEventListener('message', onMessage)
  signal?.addEventListener('abort', onAbort, { once: true })

  try {
    await new Promise<void>((resolve, reject) => {
      rejectLoad = reject
      loadTimer = window.setTimeout(
        () => {
          loadTimer = null
          rejectLoad = null
          reject(new Error('Isolated motion iframe load timeout'))
        },
        12000,
      )
      iframe.onload = () => {
        if (loadTimer !== null) {
          window.clearTimeout(loadTimer)
          loadTimer = null
        }
        rejectLoad = null
        resolve()
      }
      iframe.srcdoc = isolatedHtml
    })
    throwIfAborted(signal)

    // Ping the trusted runtime bridge inside the null-origin iframe
    await new Promise<string>((resolve, reject) => {
      const reqId = `ping-${Date.now()}`
      const timer = window.setTimeout(
        () => {
          pending.delete(reqId)
          reject(new Error('Motion runtime bridge not responding'))
        },
        6000,
      )
      pending.set(reqId, { resolve, reject, timer })
      iframe.contentWindow?.postMessage(
        { type: 'canvloom-ping', requestId: reqId },
        '*',
      )
    })
  } catch (err) {
    dispose(err instanceof Error ? err : new Error(String(err)))
    throw err
  }

  let seq = 0
  const captureAt = (timeSec: number, quality = 0.88): Promise<string> =>
    new Promise<string>((resolve, reject) => {
      if (signal?.aborted) {
        reject(createAbortError())
        return
      }
      if (disposed) {
        reject(new Error('Sandbox closed'))
        return
      }
      const reqId = `cap-${++seq}-${Date.now()}`
      const timer = window.setTimeout(() => {
        pending.delete(reqId)
        reject(new Error(`Frame capture timed out at ${timeSec.toFixed(2)}s`))
      }, 10000)
      pending.set(reqId, { resolve, reject, timer })
      iframe.contentWindow?.postMessage(
        {
          type: 'canvloom-capture-frame',
          requestId: reqId,
          timeSec,
          width,
          height,
          quality,
        },
        '*',
      )
    })

  return { captureAt, dispose: () => dispose() }
}

/**
 * Deterministically captures frames inside an isolated null-origin sandbox (`allow-scripts` only).
 * Encodes H.264 MP4 via local FFmpeg (+ optional TTS audio mux) when available, or WebM in-browser.
 */
export async function exportMotionVideo(opts: {
  html: string
  durationSec: number
  aspectRatio: MotionAspectRatio
  title: string
  fps?: number
  audioAssetId?: string
  audioPlan?: Record<string, unknown> | null
  requireAudio?: boolean
  templateId?: string | null
  profile?: MotionExportProfile
  assetManifest?: AuthoritativeAssetManifestEntry[] | null
  legacyLogoUrl?: string | null
  signal?: AbortSignal
  onProgress?: (pct: number, stage: 'capture' | 'encode') => void
}): Promise<MotionExportOutcome> {
  throwIfAborted(opts.signal)
  const profile: MotionExportProfile = opts.profile ?? '540p24'
  const { width, height } = resolveExportSize(opts.aspectRatio, profile)
  const capDuration = Math.min(Math.max(1, opts.durationSec), 30)
  const fps =
    typeof opts.fps === 'number' && opts.fps >= 12 && opts.fps <= 60
      ? Math.round(opts.fps)
      : profile === '1080p30'
        ? 30
        : profile === '1080p24'
          ? 24
          : capDuration <= 10
            ? 24
            : 24
  const totalFrames = Math.max(2, Math.round(capDuration * fps))

  const session = await openIsolatedSandbox(
    opts.html,
    width,
    height,
    opts.signal,
    opts.assetManifest,
    opts.legacyLogoUrl,
  )
  const frames: string[] = []
  try {
    for (let i = 0; i < totalFrames; i++) {
      throwIfAborted(opts.signal)
      const t = (i / totalFrames) * capDuration
      const dataUrl = await session.captureAt(t, 0.9)
      frames.push(dataUrl)
      opts.onProgress?.(Math.round(((i + 1) / totalFrames) * 85), 'capture')
    }
  } finally {
    session.dispose()
  }
  throwIfAborted(opts.signal)

  opts.onProgress?.(90, 'encode')
  const caps = await getMotionCapabilitiesApi().catch(() => ({
    ffmpegAvailable: false,
  }))

  if (caps.ffmpegAvailable) {
    const isTemplateExport = Boolean(opts.audioPlan || opts.templateId)
    const asset = await exportMotionMp4Api({
      frames,
      fps,
      audioAssetId: opts.audioAssetId || undefined,
      audioPlan: !opts.audioAssetId && opts.audioPlan ? opts.audioPlan : undefined,
      requireAudio: Boolean(opts.requireAudio),
      templateId: opts.templateId || undefined,
      exportMode: isTemplateExport ? 'template_strict' : undefined,
      title: opts.title,
    })
    opts.onProgress?.(100, 'encode')
    return {
      format: 'mp4',
      asset,
      downloadUrl: asset.url,
      fileName: asset.fileName || 'canvloom_motion.mp4',
      width,
      height,
      fps,
      durationSec: capDuration,
    }
  }

  const webmBlob = await framesToWebmBlob(frames, width, height, fps)
  const blobUrl = URL.createObjectURL(webmBlob)
  const safeName =
    (opts.title || 'canvloom_motion').replace(/[^\w\u4e00-\u9fa5-]+/g, '_') +
    '.webm'
  opts.onProgress?.(100, 'encode')
  return {
    format: 'webm',
    downloadUrl: blobUrl,
    fileName: safeName,
    width,
    height,
    fps,
    durationSec: capDuration,
  }
}

/**
 * Samples 4 representative keyframe screenshots (15%, 40%, 65%, 90%) deterministically
 * inside an isolated null-origin sandbox (`allow-scripts` only) for VLM Visual Critic.
 */
export interface CapturedKeyframe {
  dataUrl: string
  timeSec: number
}

/**
 * Computes adaptive keyframe timestamps from MotionSpec scene boundaries and midpoints
 * (up to 6 frames), falling back to 4 evenly distributed timestamps when no spec is present.
 */
export function planAdaptiveKeyframeTimestamps(
  durationSec: number,
  spec?: MotionSpec | null,
): number[] {
  const dur = Math.max(1, durationSec)
  if (!spec || !spec.scenes || spec.scenes.length === 0) {
    return [0.15, 0.4, 0.65, 0.9].map((r) => Number((dur * r).toFixed(2)))
  }

  const candidates: number[] = []
  for (let i = 0; i < spec.scenes.length; i++) {
    const sc = spec.scenes[i]
    const mid = (sc.start + sc.end) / 2
    candidates.push(mid)
    if (i < spec.scenes.length - 1) {
      candidates.push(Math.max(sc.start, sc.end - 0.15))
    }
  }
  candidates.push(Math.max(0.2, dur - 0.35))

  // Sort, clamp, and deduplicate timestamps closer than 0.35s
  const sorted = candidates
    .map((t) => Math.max(0.1, Math.min(dur - 0.05, t)))
    .sort((a, b) => a - b)

  const unique: number[] = []
  for (const t of sorted) {
    if (unique.length === 0 || t - unique[unique.length - 1] >= 0.35) {
      unique.push(Number(t.toFixed(2)))
    }
  }
  if (unique.length <= 6) return unique

  // Evenly pick 6 representative timestamps preserving first & last
  const picked: number[] = []
  for (let i = 0; i < 6; i++) {
    const idx = Math.round((i * (unique.length - 1)) / 5)
    picked.push(unique[idx])
  }
  return picked
}

export async function captureMotionKeyframes(opts: {
  html: string
  durationSec: number
  aspectRatio: MotionAspectRatio
  spec?: MotionSpec | null
  signal?: AbortSignal
}): Promise<CapturedKeyframe[]> {
  throwIfAborted(opts.signal)
  const { width, height } = resolveExportSize(opts.aspectRatio)
  const sampleW = Math.round(width * 0.75)
  const sampleH = Math.round(height * 0.75)
  const timestamps = planAdaptiveKeyframeTimestamps(opts.durationSec, opts.spec)

  const session = await openIsolatedSandbox(opts.html, sampleW, sampleH, opts.signal)
  const frames: CapturedKeyframe[] = []
  try {
    for (const timeSec of timestamps) {
      throwIfAborted(opts.signal)
      const dataUrl = await session.captureAt(Math.max(0, timeSec), 0.82)
      frames.push({ dataUrl, timeSec })
    }
  } finally {
    session.dispose()
  }
  return frames
}

/**
 * Computes scene- and event-aware keyframe sampling points (Q2.1), honoring
 * a backend SamplingPlan when present and capping at 8 (standard) or 12 (pro).
 */
export function planEventAwareKeyframes(
  durationSec: number,
  spec?: MotionSpec | null,
  plan?: MotionSamplingPlan | null,
  mode: 'fast' | 'standard' | 'pro' = 'standard',
): MotionPlannedFrame[] {
  if (plan?.plannedFrames && plan.plannedFrames.length > 0) {
    const cap = mode === 'pro' ? 12 : 8
    return plan.plannedFrames.slice(0, cap)
  }
  const dur = Math.max(1, durationSec)
  const maxFrames = mode === 'pro' ? 12 : 8
  const raw: Array<{ timeSec: number; sceneId?: string; event: string; priority: number }> = [
    { timeSec: Math.min(0.25, dur * 0.05), sceneId: spec?.scenes?.[0]?.id, event: 'opening', priority: 1 },
    { timeSec: Math.max(0.1, dur - 0.25), sceneId: spec?.scenes?.[spec.scenes.length - 1]?.id, event: 'ending', priority: 1 },
  ]
  if (spec?.scenes && spec.scenes.length > 0) {
    for (let i = 0; i < spec.scenes.length; i++) {
      const sc = spec.scenes[i]
      const span = sc.end - sc.start
      if (span <= 0) continue
      raw.push({ timeSec: sc.start + span * 0.5, sceneId: sc.id, event: 'scene_mid', priority: 2 })
      if (span >= 1.2) {
        raw.push({ timeSec: sc.start + Math.min(0.45, span * 0.2), sceneId: sc.id, event: 'scene_entry', priority: 3 })
      }
      if (i < spec.scenes.length - 1) {
        const next = spec.scenes[i + 1]
        raw.push({ timeSec: Math.max(sc.start + 0.1, sc.end - 0.15), sceneId: sc.id, event: 'transition_pre', priority: 3 })
        raw.push({ timeSec: Math.min(next.end - 0.1, next.start + 0.2), sceneId: next.id, event: 'transition_post', priority: 4 })
      }
    }
  } else {
    for (const r of [0.2, 0.4, 0.6, 0.8]) {
      raw.push({ timeSec: dur * r, event: 'uniform_fill', priority: 2 })
    }
  }

  const picked: Array<{ timeSec: number; sceneId?: string; event: string }> = []
  for (let p = 1; p <= 4 && picked.length < maxFrames; p++) {
    for (const item of raw) {
      if (item.priority !== p || picked.length >= maxFrames) continue
      const t = Number(Math.max(0.05, Math.min(dur - 0.05, item.timeSec)).toFixed(2))
      if (!picked.some((ex) => Math.abs(ex.timeSec - t) < 0.25)) {
        picked.push({ timeSec: t, sceneId: item.sceneId, event: item.event })
      }
    }
  }
  picked.sort((a, b) => a.timeSec - b.timeSec)
  return picked.map((item, idx) => ({
    index: idx + 1,
    timeSec: item.timeSec,
    sceneId: item.sceneId,
    event: item.event,
  }))
}

async function analyzeFrameLuminance(dataUrl: string): Promise<{ isBlank: boolean; meanLuma: number }> {
  try {
    const img = await loadImage(dataUrl)
    const cw = 32
    const ch = 18
    const canvas = document.createElement('canvas')
    canvas.width = cw
    canvas.height = ch
    const ctx = canvas.getContext('2d')
    if (!ctx) return { isBlank: false, meanLuma: 0 }
    ctx.drawImage(img, 0, 0, cw, ch)
    const data = ctx.getImageData(0, 0, cw, ch).data
    const n = cw * ch
    let sum = 0
    let sumSq = 0
    for (let i = 0; i < data.length; i += 4) {
      const luma = 0.2126 * data[i] + 0.7152 * data[i + 1] + 0.0722 * data[i + 2]
      sum += luma
      sumSq += luma * luma
    }
    const mean = sum / n
    const variance = Math.max(0, sumSq / n - mean * mean)
    return { isBlank: variance < 2.0, meanLuma: Number(mean.toFixed(1)) }
  } catch {
    return { isBlank: false, meanLuma: 0 }
  }
}

/**
 * Captures scene- and event-aware screenshots inside the strict null-origin isolated iframe
 * (scripts-only isolation), returning structured render/capture status, blank-frame flags,
 * and covered/uncovered scenes for Q2 VisualCritic.
 */
export async function captureEventAwareKeyframes(opts: {
  html: string
  durationSec: number
  aspectRatio: MotionAspectRatio
  spec?: MotionSpec | null
  samplingPlan?: MotionSamplingPlan | null
  mode?: 'fast' | 'standard' | 'pro'
  signal?: AbortSignal
}): Promise<MotionRenderCapturePayload> {
  throwIfAborted(opts.signal)
  const startMs = performance.now()
  const baseSize = resolveExportSize(opts.aspectRatio)
  const maxLongEdge = opts.samplingPlan?.maxLongEdgePx || 768
  const scale = Math.min(1, maxLongEdge / Math.max(baseSize.width, baseSize.height))
  const sampleW = Math.max(160, Math.round(baseSize.width * scale))
  const sampleH = Math.max(160, Math.round(baseSize.height * scale))
  const quality = opts.samplingPlan?.jpegQuality || 0.8
  const planned = planEventAwareKeyframes(opts.durationSec, opts.spec, opts.samplingPlan, opts.mode ?? 'standard')

  let session: IsolatedSession
  try {
    session = await openIsolatedSandbox(opts.html, sampleW, sampleH, opts.signal)
  } catch (err) {
    if (err instanceof Error && err.name === 'AbortError') throw err
    return {
      status: 'render_failed',
      frames: [],
      blankFrames: 0,
      durationMs: Math.round(performance.now() - startMs),
      failureReason: err instanceof Error ? err.message : String(err),
    }
  }

  const frames: MotionFrameSamplePayload[] = []
  let blankFrames = 0
  let captureErrors = 0
  let lastError = ''
  try {
    for (const pf of planned) {
      throwIfAborted(opts.signal)
      try {
        const dataUrl = await session.captureAt(Math.max(0, pf.timeSec), quality)
        const { isBlank, meanLuma } = await analyzeFrameLuminance(dataUrl)
        if (isBlank) blankFrames++
        const b64Idx = dataUrl.indexOf(';base64,')
        const byteSize = b64Idx > 0 ? Math.floor(((dataUrl.length - b64Idx - 8) * 3) / 4) : 0
        frames.push({
          index: pf.index,
          timeSec: pf.timeSec,
          sceneId: pf.sceneId,
          event: pf.event,
          mimeType: dataUrl.startsWith('data:image/png') ? 'image/png' : 'image/jpeg',
          dataUrl,
          width: sampleW,
          height: sampleH,
          byteSize,
          isBlank,
          meanLuma,
        })
      } catch (err) {
        if (err instanceof Error && err.name === 'AbortError') throw err
        captureErrors++
        lastError = err instanceof Error ? err.message : String(err)
      }
    }
  } finally {
    session.dispose()
  }

  const sampledSet = new Set(frames.map((f) => f.sceneId).filter(Boolean) as string[])
  const allScenes = opts.spec?.scenes?.map((s) => s.id) ?? []
  const sampledScenes = allScenes.filter((id) => sampledSet.has(id))
  const uncoveredScenes = allScenes.filter((id) => !sampledSet.has(id))

  let status: MotionRenderCapturePayload['status'] = 'succeeded'
  if (frames.length === 0) {
    status = lastError.toLowerCase().includes('timed out') ? 'timeout' : 'capture_failed'
  } else if (captureErrors > 0) {
    status = 'partial'
  }

  return {
    status,
    frames,
    sampledScenes,
    uncoveredScenes,
    blankFrames,
    durationMs: Math.round(performance.now() - startMs),
    failureReason: lastError || undefined,
  }
}

export interface StyleframeRenderResult {
  renderStatus: 'rendered' | 'blank_rejected' | 'render_failed'
  dataUrl?: string
  width?: number
  height?: number
  clientIsBlank: boolean
  meanLuma?: number
  failureReason?: string
}

/**
 * Renders a static Q4 Styleframe HTML/SVG/Canvas document inside the strict
 * null-origin isolated iframe (scripts-only isolation) using canvloom-runtime.js
 * captureSnapshot, and runs client luminance variance blank detection
 * (backend also re-verifies pixels independently).
 */
export async function renderStyleframeInSandbox(opts: {
  html: string
  width: number
  height: number
  quality?: number
  signal?: AbortSignal
}): Promise<StyleframeRenderResult> {
  throwIfAborted(opts.signal)
  const w = Math.max(64, Math.min(1920, Math.round(opts.width || 960)))
  const h = Math.max(64, Math.min(1920, Math.round(opts.height || 540)))
  const quality = opts.quality ?? 0.85

  let session: IsolatedSession
  try {
    session = await openIsolatedSandbox(opts.html, w, h, opts.signal)
  } catch (err) {
    if (err instanceof Error && err.name === 'AbortError') throw err
    return {
      renderStatus: 'render_failed',
      clientIsBlank: false,
      failureReason: err instanceof Error ? err.message : String(err),
    }
  }

  try {
    throwIfAborted(opts.signal)
    const dataUrl = await session.captureAt(0, quality)
    const { isBlank, meanLuma } = await analyzeFrameLuminance(dataUrl)
    return {
      renderStatus: isBlank ? 'blank_rejected' : 'rendered',
      dataUrl,
      width: w,
      height: h,
      clientIsBlank: isBlank,
      meanLuma,
      failureReason: isBlank ? 'styleframe rendered blank or flat solid color' : undefined,
    }
  } catch (err) {
    if (err instanceof Error && err.name === 'AbortError') throw err
    return {
      renderStatus: 'render_failed',
      clientIsBlank: false,
      failureReason: err instanceof Error ? err.message : String(err),
    }
  } finally {
    session.dispose()
  }
}

async function framesToWebmBlob(
  frames: string[],
  width: number,
  height: number,
  fps: number,
): Promise<Blob> {
  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('Canvas 2D unavailable')

  const stream = canvas.captureStream(fps)
  const mime = MediaRecorder.isTypeSupported('video/webm;codecs=vp9')
    ? 'video/webm;codecs=vp9'
    : 'video/webm'
  const recorder = new MediaRecorder(stream, {
    mimeType: mime,
    videoBitsPerSecond: 4_500_000,
  })
  const chunks: Blob[] = []
  recorder.ondataavailable = (e) => {
    if (e.data.size > 0) chunks.push(e.data)
  }

  const done = new Promise<Blob>((resolve) => {
    recorder.onstop = () => resolve(new Blob(chunks, { type: mime }))
  })
  recorder.start()

  const intervalMs = Math.max(16, Math.round(1000 / fps))
  for (const src of frames) {
    const img = await loadImage(src)
    ctx.drawImage(img, 0, 0, width, height)
    await new Promise((r) => window.setTimeout(r, intervalMs))
  }
  recorder.stop()
  return done
}

function loadImage(src: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = reject
    img.src = src
  })
}
