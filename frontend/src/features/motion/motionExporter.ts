import { toJpeg } from 'html-to-image'
import {
  exportMotionMp4Api,
  getMotionCapabilitiesApi,
  type AssetItem,
} from '../../api/client'
import type { MotionAspectRatio } from './motionPresets'

function resolveExportSize(ratio: MotionAspectRatio): {
  width: number
  height: number
} {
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

interface MotionBridge {
  fps?: number
  durationSec?: number
  seek: (timeSec: number) => void
  pause?: () => void
}

function nextFrame(): Promise<void> {
  return new Promise((resolve) =>
    window.requestAnimationFrame(() => window.requestAnimationFrame(() => resolve())),
  )
}

export interface MotionExportOutcome {
  format: 'mp4' | 'webm'
  asset?: AssetItem
  downloadUrl: string
  fileName: string
}

/**
 * Deterministically steps `window.__canvloomMotion.seek(t)` frame-by-frame in an offscreen iframe.
 * If local FFmpeg is installed on the backend, encodes a broadcast H.264 MP4 (+ optional TTS audio mux)
 * and saves it to the Canvloom Asset Library. Otherwise, gracefully falls back to an in-browser WebM download.
 */
export async function exportMotionVideo(opts: {
  html: string
  durationSec: number
  aspectRatio: MotionAspectRatio
  title: string
  audioAssetId?: string
  onProgress?: (pct: number, stage: 'capture' | 'encode') => void
}): Promise<MotionExportOutcome> {
  const { width, height } = resolveExportSize(opts.aspectRatio)
  const capDuration = Math.min(opts.durationSec, 30)
  const fps = capDuration <= 10 ? 24 : 15
  const totalFrames = Math.max(2, Math.round(capDuration * fps))

  const iframe = document.createElement('iframe')
  iframe.setAttribute('sandbox', 'allow-scripts allow-same-origin')
  iframe.style.position = 'fixed'
  iframe.style.left = '-10000px'
  iframe.style.top = '0'
  iframe.style.width = `${width}px`
  iframe.style.height = `${height}px`
  iframe.style.border = '0'
  iframe.style.pointerEvents = 'none'
  document.body.appendChild(iframe)

  const frames: string[] = []
  try {
    await new Promise<void>((resolve, reject) => {
      const timer = window.setTimeout(
        () => reject(new Error('Motion render frame timeout')),
        12000,
      )
      iframe.onload = () => {
        window.clearTimeout(timer)
        resolve()
      }
      iframe.srcdoc = opts.html
    })

    const win = iframe.contentWindow as (Window & {
      __canvloomMotion?: MotionBridge
    }) | null
    const doc = iframe.contentDocument
    if (!win || !doc?.body) {
      throw new Error('Unable to access motion sandbox document')
    }

    // Wait briefly for GSAP script initialization
    let waited = 0
    while (!win.__canvloomMotion && waited < 4000) {
      await new Promise((r) => window.setTimeout(r, 80))
      waited += 80
    }
    const bridge = win.__canvloomMotion
    bridge?.pause?.()

    for (let i = 0; i < totalFrames; i++) {
      const t = (i / totalFrames) * capDuration
      bridge?.seek(t)
      await nextFrame()
      const dataUrl = await toJpeg(doc.body, {
        quality: 0.9,
        width,
        height,
        canvasWidth: width,
        canvasHeight: height,
        pixelRatio: 1,
      })
      frames.push(dataUrl)
      opts.onProgress?.(Math.round(((i + 1) / totalFrames) * 85), 'capture')
    }
  } finally {
    iframe.remove()
  }

  opts.onProgress?.(90, 'encode')
  const caps = await getMotionCapabilitiesApi().catch(() => ({
    ffmpegAvailable: false,
  }))

  if (caps.ffmpegAvailable) {
    const asset = await exportMotionMp4Api({
      frames,
      fps,
      audioAssetId: opts.audioAssetId || undefined,
      title: opts.title,
    })
    opts.onProgress?.(100, 'encode')
    return {
      format: 'mp4',
      asset,
      downloadUrl: asset.url,
      fileName: asset.fileName || 'canvloom_motion.mp4',
    }
  }

  // Zero-FFmpeg fallback: encode captured frames into a local WebM blob via Canvas + MediaRecorder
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

/**
 * Samples 4 representative keyframe screenshots (15%, 40%, 65%, 90%) deterministically
 * for the VLM Visual Critic self-check loop.
 */
export async function captureMotionKeyframes(opts: {
  html: string
  durationSec: number
  aspectRatio: MotionAspectRatio
}): Promise<string[]> {
  const { width, height } = resolveExportSize(opts.aspectRatio)
  const sampleW = Math.round(width * 0.75)
  const sampleH = Math.round(height * 0.75)
  const ratios = [0.15, 0.4, 0.65, 0.9]

  const iframe = document.createElement('iframe')
  iframe.setAttribute('sandbox', 'allow-scripts allow-same-origin')
  iframe.style.position = 'fixed'
  iframe.style.left = '-10000px'
  iframe.style.top = '0'
  iframe.style.width = `${sampleW}px`
  iframe.style.height = `${sampleH}px`
  iframe.style.border = '0'
  iframe.style.pointerEvents = 'none'
  document.body.appendChild(iframe)

  const frames: string[] = []
  try {
    await new Promise<void>((resolve, reject) => {
      const timer = window.setTimeout(
        () => reject(new Error('Keyframe sampler timeout')),
        10000,
      )
      iframe.onload = () => {
        window.clearTimeout(timer)
        resolve()
      }
      iframe.srcdoc = opts.html
    })

    const win = iframe.contentWindow as (Window & {
      __canvloomMotion?: MotionBridge
    }) | null
    const doc = iframe.contentDocument
    if (!win || !doc?.body) throw new Error('Unable to access motion sandbox')

    let waited = 0
    while (!win.__canvloomMotion && waited < 4000) {
      await new Promise((r) => window.setTimeout(r, 80))
      waited += 80
    }
    const bridge = win.__canvloomMotion
    bridge?.pause?.()

    for (const r of ratios) {
      bridge?.seek(Math.max(0, opts.durationSec * r))
      await nextFrame()
      const dataUrl = await toJpeg(doc.body, {
        quality: 0.82,
        width: sampleW,
        height: sampleH,
        canvasWidth: sampleW,
        canvasHeight: sampleH,
        pixelRatio: 1,
      })
      frames.push(dataUrl)
    }
  } finally {
    iframe.remove()
  }
  return frames
}
