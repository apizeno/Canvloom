import { useState } from 'react'
import {
  generateMotionApi,
  type MotionAssetManifestEntry,
  type MotionResult,
} from '../../api/client'
import { MotionPlayer } from './MotionPlayer'
import { exportMotionVideo, type MotionExportOutcome } from './motionExporter'
import { materializeSandboxedMotionHtml } from './sandboxMaterializer'

declare global {
  interface Window {
    __Q7_PROD_HARNESS__?: {
      generate: typeof generateMotionApi
      setPlayerPayload: (payload: {
        html: string
        assetManifest: MotionAssetManifestEntry[]
        durationSec?: number
      }) => void
      exportVideo: (opts: {
        html: string
        assetManifest: MotionAssetManifestEntry[]
        durationSec: number
        title: string
      }) => Promise<MotionExportOutcome>
      materialize: typeof materializeSandboxedMotionHtml
    }
  }
}

/**
 * Minimal zero-duplication test host page (?__q7_harness=1) that mounts the real
 * production MotionPlayer.tsx and directly invokes the real generateMotionApi,
 * sandboxMaterializer.ts, and motionExporter.ts without re-implementing any logic.
 */
export function Q7ProductionHarness() {
  const [html, setHtml] = useState('')
  const [manifest, setManifest] = useState<MotionAssetManifestEntry[]>([])
  const [durationSec, setDurationSec] = useState(3)

  window.__Q7_PROD_HARNESS__ = {
    generate: (params, signal): Promise<MotionResult> =>
      generateMotionApi(params, signal),
    setPlayerPayload: (payload) => {
      setHtml(payload.html)
      setManifest(payload.assetManifest)
      if (typeof payload.durationSec === 'number' && payload.durationSec > 0) {
        setDurationSec(payload.durationSec)
      }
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
