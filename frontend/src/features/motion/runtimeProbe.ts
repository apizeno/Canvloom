/**
 * Host-side validator and controller for M3 isolated runtime object inspection
 * and editor-only object highlighting.
 *
 * Security invariants:
 * - Sandbox iframe remains strictly sandbox="allow-scripts" (NO allow-same-origin).
 * - All postMessage data from the iframe is treated as untrusted input.
 * - Host validates event.source, requestId, runSessionId, schema, object count,
 *   text length, payload byte budget, and execution timeout.
 */

export const MAX_PROBE_OBJECTS = 64
export const MAX_PROBE_TEXT_CHARS = 200
export const MAX_PROBE_PAYLOAD_BYTES = 65536
export const DEFAULT_PROBE_TIMEOUT_MS = 4000

export interface RuntimeProbeBBox {
  x: number
  y: number
  width: number
  height: number
  px?: number
  py?: number
  pw?: number
  ph?: number
}

export interface RuntimeProbeObject {
  objectId: string
  sceneId?: string
  role?: string
  tag?: string
  isSvg?: boolean
  existsAtRuntime: boolean
  visible: boolean
  effectiveOpacity: number
  hiddenByAncestor?: boolean
  clipped?: boolean
  clippedEdges?: string[]
  rotated?: boolean
  hasClipOrMask?: boolean
  parentObjectId?: string
  text?: string
  scrollWidth?: number
  clientWidth?: number
  scrollHeight?: number
  clientHeight?: number
  textOverflowClipped?: boolean
  ancestorClipped?: boolean
  isDecorativeLayer?: boolean
  bbox: RuntimeProbeBBox
}

export interface RuntimeProbeLandmark {
  id: string
  sceneId?: string
  text?: string
  visible: boolean
  effectiveOpacity: number
  bbox: RuntimeProbeBBox
}

export interface RuntimeProbeThreeInvalidReg {
  partId: string
  reason: string
}

export interface RuntimeProbeViewportState {
  mode: 'responsive_native' | 'fixed_design_scaled' | 'ambiguous_overflow' | string
  adapted: boolean
  viewportWidth: number
  viewportHeight: number
  logicalDesignWidth: number
  logicalDesignHeight: number
  scaleX: number
  scaleY: number
  offsetX: number
  offsetY: number
  diagnostic: string
}

export interface RuntimeProbeThreeStatus {
  isThreePiece: boolean
  available: boolean
  reason?: string
  error?: string
  partIds: string[]
  duplicatePartIds?: string[]
  aliasPartIds?: string[]
  detachedPartIds?: string[]
  invalidPartRegistrations?: RuntimeProbeThreeInvalidReg[]
  rendererInfo?: string
  renderCount?: number
}

export interface RuntimeProbeResult {
  requestId: string
  runSessionId: string
  timeSec: number
  viewportWidth: number
  viewportHeight: number
  objects: RuntimeProbeObject[]
  unregisteredLandmarks?: RuntimeProbeLandmark[]
  truncatedObjects?: boolean
  threeStatus?: RuntimeProbeThreeStatus
  viewportState?: RuntimeProbeViewportState
  rawByteSize: number
  untrustedProbeData: true
}

function isFiniteNum(v: unknown): v is number {
  return typeof v === 'number' && Number.isFinite(v)
}

function validateProbePayload(
  raw: unknown,
  expectedRequestId: string,
  expectedRunSessionId: string,
): RuntimeProbeResult | null {
  if (!raw || typeof raw !== 'object') return null
  const d = raw as Record<string, unknown>
  if (d.type !== 'canvloom-probe-data') return null
  if (String(d.requestId || '') !== expectedRequestId) return null
  if (String(d.runSessionId || '') !== expectedRunSessionId) return null

  const serialized = JSON.stringify(raw)
  const byteSize = new TextEncoder().encode(serialized).length
  if (byteSize > MAX_PROBE_PAYLOAD_BYTES) {
    throw new Error(`Probe payload exceeded ${MAX_PROBE_PAYLOAD_BYTES} byte limit`)
  }
  if (!Array.isArray(d.objects)) {
    throw new Error('Malformed probe payload: objects must be an array')
  }
  if (d.objects.length > MAX_PROBE_OBJECTS) {
    throw new Error(`Probe object count exceeded ${MAX_PROBE_OBJECTS} limit`)
  }

  const objects: RuntimeProbeObject[] = []
  for (const item of d.objects) {
    if (!item || typeof item !== 'object') continue
    const o = item as Record<string, unknown>
    const objectId = String(o.objectId || '').trim()
    if (!objectId || objectId.length > 64) continue
    const b = o.bbox as Record<string, unknown> | undefined
    if (
      !b ||
      !isFiniteNum(b.x) ||
      !isFiniteNum(b.y) ||
      !isFiniteNum(b.width) ||
      !isFiniteNum(b.height) ||
      b.width < 0 ||
      b.height < 0
    ) {
      continue
    }
    objects.push({
      objectId,
      sceneId: o.sceneId ? String(o.sceneId).slice(0, 64) : undefined,
      role: o.role ? String(o.role).slice(0, 32) : undefined,
      tag: o.tag ? String(o.tag).slice(0, 32) : undefined,
      isSvg: Boolean(o.isSvg),
      existsAtRuntime: Boolean(o.existsAtRuntime),
      visible: Boolean(o.visible),
      effectiveOpacity: isFiniteNum(o.effectiveOpacity) ? o.effectiveOpacity : 0,
      hiddenByAncestor: Boolean(o.hiddenByAncestor),
      clipped: Boolean(o.clipped),
      clippedEdges: Array.isArray(o.clippedEdges)
        ? o.clippedEdges.slice(0, 4).map((e) => String(e))
        : undefined,
      rotated: Boolean(o.rotated),
      hasClipOrMask: Boolean(o.hasClipOrMask),
      parentObjectId: o.parentObjectId ? String(o.parentObjectId).slice(0, 64) : undefined,
      text: o.text ? String(o.text).slice(0, MAX_PROBE_TEXT_CHARS) : undefined,
      scrollWidth: isFiniteNum(o.scrollWidth) ? o.scrollWidth : undefined,
      clientWidth: isFiniteNum(o.clientWidth) ? o.clientWidth : undefined,
      scrollHeight: isFiniteNum(o.scrollHeight) ? o.scrollHeight : undefined,
      clientHeight: isFiniteNum(o.clientHeight) ? o.clientHeight : undefined,
      textOverflowClipped: Boolean(o.textOverflowClipped),
      ancestorClipped: Boolean(o.ancestorClipped),
      isDecorativeLayer: Boolean(o.isDecorativeLayer),
      bbox: {
        x: b.x,
        y: b.y,
        width: b.width,
        height: b.height,
        px: isFiniteNum(b.px) ? b.px : undefined,
        py: isFiniteNum(b.py) ? b.py : undefined,
        pw: isFiniteNum(b.pw) ? b.pw : undefined,
        ph: isFiniteNum(b.ph) ? b.ph : undefined,
      },
    })
  }

  const unregisteredLandmarks: RuntimeProbeLandmark[] = []
  if (Array.isArray(d.unregisteredLandmarks)) {
    for (const item of d.unregisteredLandmarks.slice(0, 24)) {
      if (!item || typeof item !== 'object') continue
      const lm = item as Record<string, unknown>
      const id = String(lm.id || '').trim()
      if (!id || id.length > 64) continue
      const b = lm.bbox as Record<string, unknown> | undefined
      if (!b || !isFiniteNum(b.x) || !isFiniteNum(b.y) || !isFiniteNum(b.width) || !isFiniteNum(b.height) || b.width < 0 || b.height < 0) {
        continue
      }
      unregisteredLandmarks.push({
        id,
        sceneId: lm.sceneId ? String(lm.sceneId).slice(0, 64) : undefined,
        text: lm.text ? String(lm.text).slice(0, 80) : undefined,
        visible: Boolean(lm.visible),
        effectiveOpacity: isFiniteNum(lm.effectiveOpacity) ? lm.effectiveOpacity : 0,
        bbox: {
          x: b.x,
          y: b.y,
          width: b.width,
          height: b.height,
          px: isFiniteNum(b.px) ? b.px : undefined,
          py: isFiniteNum(b.py) ? b.py : undefined,
          pw: isFiniteNum(b.pw) ? b.pw : undefined,
          ph: isFiniteNum(b.ph) ? b.ph : undefined,
        },
      })
    }
  }

  let threeStatus: RuntimeProbeThreeStatus | undefined
  if (d.threeStatus && typeof d.threeStatus === 'object') {
    const ts = d.threeStatus as Record<string, unknown>
    threeStatus = {
      isThreePiece: Boolean(ts.isThreePiece),
      available: Boolean(ts.available),
      reason: ts.reason ? String(ts.reason).slice(0, 80) : undefined,
      error: ts.error ? String(ts.error).slice(0, 200) : undefined,
      partIds: Array.isArray(ts.partIds)
        ? ts.partIds.slice(0, MAX_PROBE_OBJECTS).map((p) => String(p).slice(0, 64))
        : [],
      duplicatePartIds: Array.isArray(ts.duplicatePartIds)
        ? ts.duplicatePartIds.slice(0, 16).map((p) => String(p).slice(0, 64))
        : undefined,
      aliasPartIds: Array.isArray(ts.aliasPartIds)
        ? ts.aliasPartIds.slice(0, 16).map((p) => String(p).slice(0, 64))
        : undefined,
      detachedPartIds: Array.isArray(ts.detachedPartIds)
        ? ts.detachedPartIds.slice(0, 16).map((p) => String(p).slice(0, 64))
        : undefined,
      invalidPartRegistrations: Array.isArray(ts.invalidPartRegistrations)
        ? ts.invalidPartRegistrations
            .slice(0, 16)
            .filter((r): r is Record<string, unknown> => Boolean(r && typeof r === 'object'))
            .map((r) => ({
              partId: String(r.partId || '').slice(0, 64),
              reason: String(r.reason || '').slice(0, 80),
            }))
        : undefined,
      rendererInfo: ts.rendererInfo ? String(ts.rendererInfo).slice(0, 160) : undefined,
      renderCount: isFiniteNum(ts.renderCount) ? ts.renderCount : undefined,
    }
  }

  let viewportState: RuntimeProbeViewportState | undefined
  if (d.viewportState && typeof d.viewportState === 'object') {
    const vs = d.viewportState as Record<string, unknown>
    viewportState = {
      mode: String(vs.mode || 'responsive_native').slice(0, 48),
      adapted: Boolean(vs.adapted),
      viewportWidth: isFiniteNum(vs.viewportWidth) ? vs.viewportWidth : 960,
      viewportHeight: isFiniteNum(vs.viewportHeight) ? vs.viewportHeight : 540,
      logicalDesignWidth: isFiniteNum(vs.logicalDesignWidth) ? vs.logicalDesignWidth : 960,
      logicalDesignHeight: isFiniteNum(vs.logicalDesignHeight) ? vs.logicalDesignHeight : 540,
      scaleX: isFiniteNum(vs.scaleX) ? vs.scaleX : 1,
      scaleY: isFiniteNum(vs.scaleY) ? vs.scaleY : 1,
      offsetX: isFiniteNum(vs.offsetX) ? vs.offsetX : 0,
      offsetY: isFiniteNum(vs.offsetY) ? vs.offsetY : 0,
      diagnostic: String(vs.diagnostic || '').slice(0, 160),
    }
  }

  return {
    requestId: expectedRequestId,
    runSessionId: expectedRunSessionId,
    timeSec: isFiniteNum(d.timeSec) ? d.timeSec : 0,
    viewportWidth: isFiniteNum(d.viewportWidth) ? d.viewportWidth : 960,
    viewportHeight: isFiniteNum(d.viewportHeight) ? d.viewportHeight : 540,
    objects,
    unregisteredLandmarks: unregisteredLandmarks.length > 0 ? unregisteredLandmarks : undefined,
    truncatedObjects: Boolean(d.truncatedObjects),
    threeStatus,
    viewportState,
    rawByteSize: byteSize,
    untrustedProbeData: true,
  }
}

/**
 * Inspects bound objects at timeSec inside an existing sandbox="allow-scripts" iframe.
 * Rejects forged source windows, mismatched requestId/runSessionId, oversized payloads,
 * duplicate responses, and timeouts.
 */
export function inspectBoundObjectsInIframe(
  iframe: HTMLIFrameElement,
  opts: {
    runSessionId: string
    timeSec: number
    timeoutMs?: number
    maxObjects?: number
  },
): Promise<RuntimeProbeResult> {
  const win = iframe.contentWindow
  if (!win) {
    return Promise.reject(new Error('Sandbox iframe has no contentWindow'))
  }
  const requestId = `probe-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
  const timeoutMs = Math.max(500, Math.min(10000, opts.timeoutMs ?? DEFAULT_PROBE_TIMEOUT_MS))

  return new Promise<RuntimeProbeResult>((resolve, reject) => {
    let settled = false
    const cleanup = () => {
      window.removeEventListener('message', onMessage)
      window.clearTimeout(timer)
    }
    const timer = window.setTimeout(() => {
      if (settled) return
      settled = true
      cleanup()
      reject(new Error(`Runtime probe timed out after ${timeoutMs}ms`))
    }, timeoutMs)

    const onMessage = (e: MessageEvent) => {
      if (settled) return
      if (e.source !== win) return
      const d = e.data as Record<string, unknown> | undefined
      if (!d || typeof d !== 'object') return
      if (d.type === 'canvloom-probe-error' && String(d.requestId || '') === requestId) {
        settled = true
        cleanup()
        reject(new Error(String(d.error || 'Runtime probe failed')))
        return
      }
      if (d.type !== 'canvloom-probe-data') return
      try {
        const parsed = validateProbePayload(d, requestId, opts.runSessionId)
        if (!parsed) return // ignore mismatched requestId / runSessionId
        settled = true
        cleanup()
        resolve(parsed)
      } catch (err) {
        settled = true
        cleanup()
        reject(err instanceof Error ? err : new Error('Invalid probe payload'))
      }
    }

    window.addEventListener('message', onMessage)
    win.postMessage(
      {
        type: 'canvloom-inspect-objects',
        requestId,
        runSessionId: opts.runSessionId,
        timeSec: opts.timeSec,
        maxObjects: Math.min(MAX_PROBE_OBJECTS, opts.maxObjects ?? MAX_PROBE_OBJECTS),
      },
      '*',
    )
  })
}

/**
 * Highlights a single bound object inside the editor preview iframe.
 * Highlight overlays carry data-cv-editor-overlay="true" and are stripped from
 * all frame captures, VLM critique screenshots, and MP4 exports.
 */
export function highlightObjectInIframe(
  iframe: HTMLIFrameElement | null,
  objectId: string | null,
): void {
  iframe?.contentWindow?.postMessage(
    { type: 'canvloom-highlight-object', objectId },
    '*',
  )
}

/**
 * P0-25: Derives authoritative Three.js runtime status strictly from real
 * runtime probe snapshots (never fabricates available=true or partIds).
 * Fail-closed: if any sampled timestamp reports unavailable or registration
 * integrity anomalies (duplicate/alias/detached/invalid), that failure wins.
 */
export function deriveAuthoritativeThreeStatusFromProbes(
  afterProbes: RuntimeProbeResult[],
): RuntimeProbeThreeStatus | undefined {
  const statuses = afterProbes
    .map((p) => p.threeStatus)
    .filter((s): s is RuntimeProbeThreeStatus => Boolean(s && s.isThreePiece))
  if (statuses.length === 0) {
    return undefined
  }
  const failing = statuses.find(
    (s) =>
      !s.available ||
      (s.duplicatePartIds && s.duplicatePartIds.length > 0) ||
      (s.aliasPartIds && s.aliasPartIds.length > 0) ||
      (s.detachedPartIds && s.detachedPartIds.length > 0) ||
      (s.invalidPartRegistrations && s.invalidPartRegistrations.length > 0),
  )
  if (failing) {
    return failing
  }
  // Intersect partIds across all timestamps so a part missing at any probe anchor is never masked.
  const first = statuses[0]
  const commonPartIds = first.partIds.filter((pid) =>
    statuses.every((s) => s.partIds.includes(pid)),
  )
  return {
    ...first,
    partIds: commonPartIds,
  }
}

export interface MotionPatchVerifyPayloadInput {
  revisionId: string
  htmlSha256: string
  specSha256: string
  runSessionId: string
  jsErrors: string[]
  blankFrameCount: number
  beforeProbes: RuntimeProbeResult[]
  afterProbes: RuntimeProbeResult[]
}

/**
 * P0-25: Single canonical production request builder for `/patch/verify`
 * shared by MotionStudio.tsx and Q7ProductionHarness.tsx so E2E tests exercise
 * the exact same verification payload assembly as the official Studio UI.
 */
export function buildMotionPatchVerifyRequest(input: MotionPatchVerifyPayloadInput): {
  revisionId: string
  htmlSha256: string
  specSha256: string
  action: 'verify'
  runSessionId: string
  jsErrors: string[]
  blankFrameCount: number
  beforeProbes: Record<string, unknown>[]
  afterProbes: Record<string, unknown>[]
  threeStatus?: RuntimeProbeThreeStatus
} {
  const threeStatus = deriveAuthoritativeThreeStatusFromProbes(input.afterProbes)
  return {
    revisionId: input.revisionId,
    htmlSha256: input.htmlSha256,
    specSha256: input.specSha256,
    action: 'verify',
    runSessionId: input.runSessionId,
    jsErrors: input.jsErrors,
    blankFrameCount: input.blankFrameCount,
    beforeProbes: input.beforeProbes as unknown as Record<string, unknown>[],
    afterProbes: input.afterProbes as unknown as Record<string, unknown>[],
    ...(threeStatus ? { threeStatus } : {}),
  }
}
