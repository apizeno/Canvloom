import { useRef, useState } from 'react'
import {
  generateMotionApi,
  verifyMotionPatchRunApi,
  type MotionAssetManifestEntry,
  type MotionPatchVerifyResponse,
  type MotionResult,
} from '../../api/client'
import { MotionPlayer } from './MotionPlayer'
import {
  exportMotionVideo,
  type MotionExportOutcome,
  type MotionExportProfile,
} from './motionExporter'
import type { MotionAspectRatio } from './motionPresets'
import {
  buildMotionPatchVerifyRequest,
  inspectBoundObjectsInIframe,
  type MotionPatchVerifyPayloadInput,
} from './runtimeProbe'
import { materializeSandboxedMotionHtml } from './sandboxMaterializer'

export interface HarnessVersionEntry {
  id: string
  html: string
  assetManifest: MotionAssetManifestEntry[]
  durationSec: number
}

declare global {
  interface Window {
    __Q7_PROD_HARNESS__?: {
      generate: typeof generateMotionApi
      setPlayerPayload: (payload: {
        html: string
        assetManifest: MotionAssetManifestEntry[]
        durationSec?: number
      }) => void
      setVersions: (versions: HarnessVersionEntry[], activeId: string) => void
      selectVersion: (id: string) => void
      getActiveVersionManifest: () => MotionAssetManifestEntry[]
      exportActiveVersion: (title: string) => Promise<MotionExportOutcome>
      exportVideo: (opts: {
        html: string
        assetManifest: MotionAssetManifestEntry[]
        durationSec: number
        title: string
        aspectRatio?: MotionAspectRatio
        profile?: MotionExportProfile
      }) => Promise<MotionExportOutcome>
      verifyRuntimeAndSeek: (opts: {
        html: string
        assetManifest: MotionAssetManifestEntry[]
        durationSec: number
        width?: number
        height?: number
        seekSequence?: number[]
        resizeSequence?: Array<{ width: number; height: number }>
      }) => Promise<{
        viewportState: unknown
        threeStatus: unknown
        assetStatus: unknown
        probeAtMid: unknown
        probesByTime: Array<{ timeSec: number; probe: unknown }>
        resizeStates?: Array<{ width: number; height: number; viewportState: unknown }>
        frames: Array<{ timeSec: number; dataUrl: string }>
      }>
      materialize: typeof materializeSandboxedMotionHtml
      probe: typeof inspectBoundObjectsInIframe
      verifyPatchViaOfficialFlow: (
        runId: string,
        input: MotionPatchVerifyPayloadInput,
      ) => Promise<MotionPatchVerifyResponse>
    }
  }
}

/**
 * Compile-time-gated test host page (VITE_ENABLE_Q7_HARNESS=true + ?__q7_harness=1)
 * that mounts the real production MotionPlayer.tsx and invokes the real generateMotionApi,
 * sandboxMaterializer.ts, and motionExporter.ts with explicit version-bound AssetManifests.
 * Completely tree-shaken from normal release builds (P1-07).
 */
export function Q7ProductionHarness() {
  const [versions, setVersionsState] = useState<HarnessVersionEntry[]>([])
  const [activeVersionId, setActiveVersionId] = useState<string>('')
  const versionsRef = useRef<HarnessVersionEntry[]>([])
  const activeVersionIdRef = useRef<string>('')

  const activeEntry = versions.find((v) => v.id === activeVersionId) ?? null
  const html = activeEntry?.html ?? ''
  const manifest = activeEntry?.assetManifest ?? []
  const durationSec = activeEntry?.durationSec ?? 3

  const getCurrentEntry = () =>
    versionsRef.current.find((v) => v.id === activeVersionIdRef.current) ?? null

  window.__Q7_PROD_HARNESS__ = {
    generate: (params, signal): Promise<MotionResult> =>
      generateMotionApi(params, signal),
    setPlayerPayload: (payload) => {
      const entry: HarnessVersionEntry = {
        id: 'single',
        html: payload.html,
        assetManifest: payload.assetManifest,
        durationSec: payload.durationSec ?? 3,
      }
      versionsRef.current = [entry]
      activeVersionIdRef.current = 'single'
      setVersionsState([entry])
      setActiveVersionId('single')
    },
    setVersions: (list, activeId) => {
      versionsRef.current = list
      activeVersionIdRef.current = activeId
      setVersionsState(list)
      setActiveVersionId(activeId)
    },
    selectVersion: (id) => {
      activeVersionIdRef.current = id
      setActiveVersionId(id)
    },
    getActiveVersionManifest: () => getCurrentEntry()?.assetManifest ?? [],
    exportActiveVersion: (title) => {
      const cur = getCurrentEntry()
      if (!cur) {
        return Promise.reject(new Error('No active version selected'))
      }
      return exportMotionVideo({
        html: cur.html,
        assetManifest: cur.assetManifest,
        durationSec: cur.durationSec,
        aspectRatio: '16:9',
        title,
        profile: '540p24',
      })
    },
    exportVideo: (opts) =>
      exportMotionVideo({
        html: opts.html,
        assetManifest: opts.assetManifest,
        durationSec: opts.durationSec,
        aspectRatio: opts.aspectRatio ?? '16:9',
        title: opts.title,
        profile: opts.profile ?? '540p24',
      }),
    verifyRuntimeAndSeek: async (opts) => {
      const w = Math.max(64, Math.min(1920, opts.width ?? 960))
      const h = Math.max(64, Math.min(1920, opts.height ?? 540))
      const dur = Math.max(1, opts.durationSec || 8)
      const seq =
        opts.seekSequence && opts.seekSequence.length > 0
          ? opts.seekSequence
          : [dur * 0.4, dur * 0.8, dur * 0.4, dur * 0.1, dur * 0.4]
      const mat = await materializeSandboxedMotionHtml(opts.html, {
        assetManifest: opts.assetManifest,
      })
      if (mat.errors.length > 0) {
        throw new Error(
          `Materialize failed: ${mat.errors.map((e) => `${e.code}:${e.detail}`).join('; ')}`,
        )
      }
      const iframe = document.createElement('iframe')
      iframe.setAttribute('sandbox', 'allow-scripts')
      iframe.style.position = 'fixed'
      iframe.style.left = '-10000px'
      iframe.style.top = '0'
      iframe.style.width = `${w}px`
      iframe.style.height = `${h}px`
      iframe.style.border = '0'
      document.body.appendChild(iframe)

      const sendMsg = (payload: Record<string, unknown>, expectType: string, timeoutMs = 15000) =>
        new Promise<Record<string, unknown>>((resolve, reject) => {
          const reqId = `v_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`
          const timer = window.setTimeout(() => {
            window.removeEventListener('message', onMsg)
            reject(new Error(`Timeout waiting for ${expectType}`))
          }, timeoutMs)
          const onMsg = (e: MessageEvent) => {
            if (e.source !== iframe.contentWindow) return
            const d = e.data as Record<string, unknown> | null
            if (!d || typeof d !== 'object') return
            if (d.type === 'canvloom-three-error') {
              window.clearTimeout(timer)
              window.removeEventListener('message', onMsg)
              reject(new Error(String(d.error || 'Three.js runtime error')))
              return
            }
            if (String(d.requestId || '') !== reqId) return
            if (d.type === expectType) {
              window.clearTimeout(timer)
              window.removeEventListener('message', onMsg)
              resolve(d)
            } else if (d.type === 'canvloom-frame-error' || d.type === 'canvloom-probe-error') {
              window.clearTimeout(timer)
              window.removeEventListener('message', onMsg)
              reject(new Error(String(d.error || 'Runtime error')))
            }
          }
          window.addEventListener('message', onMsg)
          iframe.contentWindow?.postMessage({ ...payload, requestId: reqId }, '*')
        })

      try {
        await new Promise<void>((resolve, reject) => {
          const t = window.setTimeout(() => reject(new Error('iframe load timeout')), 15000)
          iframe.onload = () => {
            window.clearTimeout(t)
            resolve()
          }
          iframe.srcdoc = mat.html
        })
        const ready = await sendMsg({ type: 'canvloom-ping' }, 'canvloom-ready', 15000)
        const frames: Array<{ timeSec: number; dataUrl: string }> = []
        for (const tSec of seq) {
          const cap = await sendMsg(
            { type: 'canvloom-capture-frame', timeSec: tSec, width: w, height: h, quality: 0.92 },
            'canvloom-frame-data',
            15000,
          )
          frames.push({ timeSec: tSec, dataUrl: String(cap.dataUrl || '') })
        }
        const probeTimes = [dur * 0.2, dur * 0.5, dur * 0.8]
        const probesByTime: Array<{ timeSec: number; probe: unknown }> = []
        for (const pt of probeTimes) {
          const pr = await inspectBoundObjectsInIframe(iframe, {
            runSessionId: 'p030-verify',
            timeSec: pt,
            timeoutMs: 8000,
          })
          probesByTime.push({ timeSec: pt, probe: pr })
        }
        const probeAtMid = (probesByTime[1]?.probe ?? probesByTime[0]?.probe) as {
          viewportState?: unknown
          threeStatus?: unknown
        }
        let resizeStates: Array<{ width: number; height: number; viewportState: unknown }> | undefined
        if (opts.resizeSequence && opts.resizeSequence.length > 0) {
          resizeStates = []
          for (const rs of opts.resizeSequence) {
            iframe.style.width = `${rs.width}px`
            iframe.style.height = `${rs.height}px`
            const prAfter = await inspectBoundObjectsInIframe(iframe, {
              runSessionId: 'p030-resize',
              timeSec: dur * 0.5,
              timeoutMs: 8000,
            })
            resizeStates.push({
              width: rs.width,
              height: rs.height,
              viewportState: prAfter.viewportState ?? null,
            })
          }
        }
        return {
          viewportState: probeAtMid?.viewportState ?? ready.viewportState ?? null,
          threeStatus: probeAtMid?.threeStatus ?? ready.threeStatus ?? null,
          assetStatus: ready.assetStatus ?? null,
          probeAtMid,
          probesByTime,
          resizeStates,
          frames,
        }
      } finally {
        try {
          iframe.contentWindow?.postMessage({ type: 'canvloom-dispose' }, '*')
        } catch {
          // ignore
        }
        iframe.remove()
      }
    },
    materialize: materializeSandboxedMotionHtml,
    probe: inspectBoundObjectsInIframe,
    verifyPatchViaOfficialFlow: (runId, input) => {
      const payload = buildMotionPatchVerifyRequest(input)
      return verifyMotionPatchRunApi(runId, payload)
    },
  }

  return (
    <div style={{ width: '1280px', height: '760px', background: '#0b1220' }}>
      <MotionPlayer
        html={html}
        assetManifest={manifest}
        durationSec={durationSec}
        aspectRatio="16:9"
        title="Q7 Production Harness"
        presetLabel="q7-harness"
        sourceKind="ai"
      />
    </div>
  )
}
