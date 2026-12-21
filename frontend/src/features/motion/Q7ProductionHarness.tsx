import { useRef, useState } from 'react'
import {
  generateMotionApi,
  verifyMotionPatchRunApi,
  type MotionAssetManifestEntry,
  type MotionPatchVerifyResponse,
  type MotionResult,
} from '../../api/client'
import { MotionPlayer } from './MotionPlayer'
import { exportMotionVideo, type MotionExportOutcome } from './motionExporter'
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
      }) => Promise<MotionExportOutcome>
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
        aspectRatio: '16:9',
        title: opts.title,
        profile: '540p24',
      }),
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
