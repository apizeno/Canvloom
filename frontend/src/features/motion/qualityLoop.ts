import {
  checkMotionIntegrityApi,
  critiqueMotionRunApi,
  finalizeMotionRunApi,
  repairMotionRunApi,
  verifyMotionPatchRunApi,
  type MotionIntegrityCheckResponse,
  type MotionMode,
  type MotionRunFinalizeResponse,
  type MotionSamplingPlan,
  type MotionSpec,
  type RouteMode,
} from '../../api/client'
import { captureEventAwareKeyframes } from './motionExporter'
import type { MotionAspectRatio } from './motionPresets'
import { inspectBoundObjectsInIframe, type RuntimeProbeResult } from './runtimeProbe'

function probeDimensionsForAspectRatio(aspectRatio: string): { width: number; height: number } {
  switch (aspectRatio) {
    case '9:16':
      return { width: 540, height: 960 }
    case '1:1':
      return { width: 720, height: 720 }
    case '4:3':
      return { width: 800, height: 600 }
    case '21:9':
      return { width: 1050, height: 450 }
    default:
      return { width: 960, height: 540 }
  }
}

function buildMultiTimestampSchedule(
  durationSec: number,
  plan?: MotionSamplingPlan | null,
): number[] {
  const dur = Math.max(1, durationSec || 8)
  const raw = new Set<number>()
  if (plan?.plannedFrames?.length) {
    raw.add(plan.plannedFrames[0].timeSec)
    raw.add(plan.plannedFrames[Math.floor(plan.plannedFrames.length / 2)].timeSec)
    raw.add(plan.plannedFrames[plan.plannedFrames.length - 1].timeSec)
  } else {
    raw.add(Number(Math.min(0.6, dur * 0.1).toFixed(2)))
    raw.add(Number((dur * 0.45).toFixed(2)))
    raw.add(Number(Math.max(0.5, dur - 0.5).toFixed(2)))
  }
  return Array.from(raw).sort((a, b) => a - b).slice(0, 4)
}

async function probeHtmlMultiTimestampInSandbox(
  html: string,
  timestamps: number[],
  aspectRatio: string,
  runSessionId: string,
): Promise<{ probes: RuntimeProbeResult[]; jsErrors: string[]; blankFrameCount: number }> {
  const { width, height } = probeDimensionsForAspectRatio(aspectRatio)
  const iframe = document.createElement('iframe')
  iframe.sandbox.add('allow-scripts')
  iframe.style.cssText = `position:fixed;left:-9999px;top:-9999px;width:${width}px;height:${height}px;border:0;visibility:hidden;pointer-events:none;`
  const jsErrors: string[] = []
  const onErrMsg = (e: MessageEvent) => {
    if (e.source !== iframe.contentWindow) return
    const d = e.data as { type?: string; error?: string; message?: string } | undefined
    if (d?.type === 'canvloom-error' || d?.type === 'canvloom-runtime-error') {
      jsErrors.push(String(d.error || d.message || 'sandbox runtime error').slice(0, 200))
    }
  }
  window.addEventListener('message', onErrMsg)
  document.body.appendChild(iframe)
  try {
    iframe.srcdoc = html
    await new Promise((r) => window.setTimeout(r, 550))
    const probes: RuntimeProbeResult[] = []
    let blankFrameCount = 0
    for (const ts of timestamps) {
      const probe = await inspectBoundObjectsInIframe(iframe, { timeSec: ts, runSessionId })
      probes.push(probe)
      const hasVisible = probe.objects.some(
        (o) => o.existsAtRuntime && o.visible && o.effectiveOpacity > 0.01 && o.bbox.width > 0 && o.bbox.height > 0,
      )
      if (probe.objects.length > 0 && !hasVisible) {
        blankFrameCount++
      }
    }
    return { probes, jsErrors, blankFrameCount }
  } finally {
    window.removeEventListener('message', onErrMsg)
    iframe.remove()
  }
}

export interface QualityLoopProgress {
  phase: 'capturing' | 'critiquing' | 'repairing' | 'finalizing'
  round: number
  revisionId: string
  message: string
}

export interface RunQualityLoopOptions {
  runId: string
  initialRevisionId: string
  initialHtml: string
  initialHtmlSha256?: string
  durationSec: number
  aspectRatio: MotionAspectRatio
  spec?: MotionSpec | null
  samplingPlan?: MotionSamplingPlan | null
  mode: MotionMode
  maxRepairRounds: number
  locale: 'zh' | 'en'
  critiqueRoute?: {
    routeMode?: RouteMode
    providerId?: string
    channelId?: string
    model?: string
  }
  signal?: AbortSignal
  /**
   * Optional authoritative stop-intent accessor. When the caller initiates an explicit
   * user stop ('accept_draft' | 'cancel'), it sets this intent before aborting `signal`
   * so qualityLoop never fires a competing automatic 'cancel' finalize call.
   */
  getStopIntent?: () => 'accept_draft' | 'cancel' | null
  onProgress?: (progress: QualityLoopProgress) => void
}

/**
 * Executes the unified Q2 QualityLoop against the server-authoritative run endpoints:
 * browser capture -> POST /runs/:runId/critique -> optional POST /runs/:runId/repair
 * -> re-capture & re-verify -> POST /runs/:runId/finalize.
 * Frontend never decides budget, scores, or best-version selection; backend is authoritative.
 */
export async function runMotionQualityLoop(
  opts: RunQualityLoopOptions,
): Promise<MotionRunFinalizeResponse | null> {
  const { runId, locale, signal, getStopIntent } = opts
  let currentRevId = opts.initialRevisionId
  let currentHtml = opts.initialHtml
  let currentSha = opts.initialHtmlSha256
  let currentPlan = opts.samplingPlan
  const maxRounds = Math.max(0, opts.maxRepairRounds)

  const handleAbort = async (): Promise<MotionRunFinalizeResponse | null> => {
    // If an explicit caller stop intent (accept_draft / cancel) is already driving
    // finalizeMotionRunApi, return null so there is strictly ONE authoritative finalize call.
    if (getStopIntent?.()) {
      return null
    }
    return await finalizeMotionRunApi(runId, 'cancel')
  }

  try {
    for (let round = 0; round <= maxRounds; round++) {
      if (signal?.aborted) {
        return await handleAbort()
      }

      opts.onProgress?.({
        phase: 'capturing',
        round,
        revisionId: currentRevId,
        message:
          locale === 'zh'
            ? `初稿尚未完成艺术审片 · 正在隔离渲染抽帧（第 ${round + 1} 轮）…`
            : `Draft pending artistic critique · Capturing isolated frames (round ${round + 1})…`,
      })

      const capture = await captureEventAwareKeyframes({
        html: currentHtml,
        durationSec: opts.durationSec,
        aspectRatio: opts.aspectRatio,
        spec: opts.spec,
        samplingPlan: currentPlan,
        mode: opts.mode,
        signal,
      })

      if (signal?.aborted) {
        return await handleAbort()
      }

      opts.onProgress?.({
        phase: 'critiquing',
        round,
        revisionId: currentRevId,
        message:
          locale === 'zh'
            ? `正在多模态视觉审片（${capture.frames.length} 帧）…`
            : `Running visual critique on ${capture.frames.length} rendered frames…`,
      })

      const critRes = await critiqueMotionRunApi(
        runId,
        {
          revisionId: currentRevId,
          htmlSha256: currentSha,
          idempotencyKey: `crit-r${round}`,
          capture,
          critiqueRoute: opts.critiqueRoute,
        },
        signal,
      )

      if (!critRes.shouldRepair || round >= maxRounds) {
        break
      }

      if (signal?.aborted) {
        return await handleAbort()
      }

      opts.onProgress?.({
        phase: 'repairing',
        round: round + 1,
        revisionId: currentRevId,
        message:
          locale === 'zh'
            ? `发现视觉缺陷，正在定向修复（第 ${round + 1}/${maxRounds} 轮）…`
            : `Visual defects detected; applying targeted repair (${round + 1}/${maxRounds})…`,
      })

      const repRes = await repairMotionRunApi(
        runId,
        {
          parentRevisionId: currentRevId,
          idempotencyKey: `rep-r${round + 1}`,
        },
        signal,
      )

      if (!repRes.eligible || !repRes.shouldRecapture || !repRes.html) {
        break
      }

      // P0 QL2 Guard: local_patch candidates MUST pass real multi-timestamp, aspect-ratio-aware
      // object-level sandbox probe verification via POST /patch/verify before visual re-critique!
      if (repRes.repairMode === 'local_patch') {
        const probeTimes = buildMultiTimestampSchedule(opts.durationSec, currentPlan)
        try {
          const beforeEv = await probeHtmlMultiTimestampInSandbox(
            currentHtml,
            probeTimes,
            opts.aspectRatio,
            runId,
          )
          const afterEv = await probeHtmlMultiTimestampInSandbox(
            repRes.html,
            probeTimes,
            opts.aspectRatio,
            runId,
          )
          const verifyRes = await verifyMotionPatchRunApi(runId, {
            revisionId: repRes.revisionId,
            htmlSha256: repRes.htmlSha256 || '',
            specSha256: repRes.specSha256 || '',
            action: 'verify',
            runSessionId: runId,
            jsErrors: afterEv.jsErrors,
            blankFrameCount: afterEv.blankFrameCount,
            beforeProbes: beforeEv.probes as unknown as Record<string, unknown>[],
            afterProbes: afterEv.probes as unknown as Record<string, unknown>[],
          })
          if (!verifyRes.technicalRuntimeVerified || verifyRes.rolledBack) {
            break
          }
        } catch {
          // Missing/failed probe MUST NOT be treated as passed; abort local patch promotion.
          break
        }
      }

      currentRevId = repRes.revisionId
      currentHtml = repRes.html
      currentSha = repRes.htmlSha256
      if (repRes.samplingPlan) {
        currentPlan = repRes.samplingPlan
      }
    }

    if (signal?.aborted) {
      return await handleAbort()
    }

    opts.onProgress?.({
      phase: 'finalizing',
      round: maxRounds,
      revisionId: currentRevId,
      message:
        locale === 'zh'
          ? '正在确认最佳版本并汇总质量报告…'
          : 'Finalizing best verified revision…',
    })

    return await finalizeMotionRunApi(runId, 'finalize')
  } catch (err) {
    if (err instanceof Error && err.name === 'AbortError') {
      return await handleAbort()
    }
    throw err
  }
}

/**
 * Zero-paid production piece-integrity diagnostic for QualityLoop=OFF default creation paths.
 * Reuses captureEventAwareKeyframes + POST /api/v1/motion/integrity-check (0 model calls).
 */
export async function runZeroPaidIntegrityCheck(opts: {
  html: string
  durationSec: number
  aspectRatio: MotionAspectRatio
  spec?: MotionSpec | null
  runId?: string
  revisionId?: string
  samplingPlan?: MotionSamplingPlan | null
  signal?: AbortSignal
}): Promise<MotionIntegrityCheckResponse> {
  const dur = Math.max(1, opts.durationSec || 8)
  try {
    const capture = await captureEventAwareKeyframes({
      html: opts.html,
      durationSec: dur,
      aspectRatio: opts.aspectRatio,
      spec: opts.spec ?? null,
      samplingPlan: opts.samplingPlan ?? null,
      mode: 'fast',
      signal: opts.signal,
    })
    const runtimeLoaded = capture.status !== 'capture_failed' && capture.status !== 'timeout'
    return await checkMotionIntegrityApi(
      {
        runId: opts.runId,
        revisionId: opts.revisionId,
        capture,
        spec: opts.spec ?? null,
        declaredDurationSec: dur,
        runtimeLoaded,
        gsapLoaded: runtimeLoaded,
      },
      opts.signal,
    )
  } catch (err) {
    if (err instanceof Error && err.name === 'AbortError') {
      throw err
    }
    return await checkMotionIntegrityApi(
      {
        runId: opts.runId,
        revisionId: opts.revisionId,
        spec: opts.spec ?? null,
        declaredDurationSec: dur,
        runtimeLoaded: false,
        gsapLoaded: false,
        jsErrors: [err instanceof Error ? err.message : String(err)],
      },
      opts.signal,
    )
  }
}
