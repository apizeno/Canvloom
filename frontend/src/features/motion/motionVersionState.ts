import type { MotionAssetManifestEntry, MotionSpec } from '../../api/client'

export interface MotionVersionEntry {
  version: number
  revisionId?: string
  templateId?: string | null
  label: string
  html: string
  spec: MotionSpec | null
  model: string | null
  assetManifest?: MotionAssetManifestEntry[]
}

export interface MotionVersionState {
  history: MotionVersionEntry[]
  activeVersion: number
}

export function createInitialVersionState(entry: MotionVersionEntry): MotionVersionState {
  return {
    history: [
      {
        ...entry,
        assetManifest: entry.assetManifest ? [...entry.assetManifest] : [],
      },
    ],
    activeVersion: entry.version,
  }
}

export function nextMonotonicVersion(history: MotionVersionEntry[]): number {
  let maxVer = 0
  for (const item of history) {
    if (item.version > maxVer) {
      maxVer = item.version
    }
  }
  return maxVer + 1
}

/**
 * Strictly looks up the active version entry by exact version ID.
 * Never silently falls back to the last version in history.
 */
export function getActiveVersionEntry(
  history: MotionVersionEntry[],
  activeVersion: number,
): MotionVersionEntry | null {
  if (activeVersion <= 0) return null
  return history.find((v) => v.version === activeVersion) ?? null
}

/**
 * Finds the exact local version entry mapped to a server Revision ID (e.g. "rev-000", "rev-001").
 */
export function findVersionByRevisionId(
  history: MotionVersionEntry[],
  revisionId?: string | null,
): MotionVersionEntry | null {
  const rid = (revisionId ?? '').trim()
  if (!rid) return null
  for (let i = history.length - 1; i >= 0; i--) {
    if (history[i].revisionId === rid) {
      return history[i]
    }
  }
  return null
}

/**
 * Returns the exact AssetManifest bound to activeVersion, or [] if not found.
 * Never silently falls back to the last entry in history.
 */
export function getActiveAssetManifest(
  history: MotionVersionEntry[],
  activeVersion: number,
): MotionAssetManifestEntry[] {
  const entry = getActiveVersionEntry(history, activeVersion)
  return entry?.assetManifest ? [...entry.assetManifest] : []
}

/**
 * Returns the authoritative templateId bound to the exact activeVersion entry (or its MotionSpec),
 * or null for non-template free-form works. Prevents state cross-talk across Undo/switches.
 */
export function getActiveTemplateId(
  history: MotionVersionEntry[],
  activeVersion: number,
  fallbackSpec?: MotionSpec | null,
): string | null {
  const entry = getActiveVersionEntry(history, activeVersion)
  if (entry) {
    if (entry.templateId !== undefined) {
      const tid = (entry.templateId ?? '').trim()
      return tid || null
    }
    const specTid = ((entry.spec as unknown as { templateId?: string } | null)?.templateId ?? '').trim()
    return specTid || null
  }
  const fbTid = ((fallbackSpec as unknown as { templateId?: string } | null)?.templateId ?? '').trim()
  return fbTid || null
}

/**
 * Appends a new edited/repaired version with a strictly monotonic unique version ID,
 * inheriting the AssetManifest from the exact baseVersion (or baseRevisionId when specified)
 * unless assetManifestOverride is provided by the authoritative server response.
 */
export function appendEditedVersion(
  state: MotionVersionState,
  opts: {
    baseVersion: number
    baseRevisionId?: string | null
    revisionId?: string
    labelSuffix: string
    html: string
    spec: MotionSpec | null
    model: string | null
    assetManifestOverride?: MotionAssetManifestEntry[]
  },
): { state: MotionVersionState; entry: MotionVersionEntry } {
  const nextVer = nextMonotonicVersion(state.history)
  const baseEntry =
    findVersionByRevisionId(state.history, opts.baseRevisionId) ??
    getActiveVersionEntry(state.history, opts.baseVersion)
  const inheritedManifest = Array.isArray(opts.assetManifestOverride)
    ? [...opts.assetManifestOverride]
    : baseEntry?.assetManifest
      ? [...baseEntry.assetManifest]
      : []

  const entry: MotionVersionEntry = {
    version: nextVer,
    revisionId: opts.revisionId,
    templateId: baseEntry?.templateId ?? null,
    label: `v${nextVer} · ${opts.labelSuffix}`,
    html: opts.html,
    spec: opts.spec,
    model: opts.model,
    assetManifest: inheritedManifest,
  }

  return {
    entry,
    state: {
      history: [...state.history, entry],
      activeVersion: nextVer,
    },
  }
}

/**
 * Selects an existing version by exact version ID.
 */
export function selectVersion(
  state: MotionVersionState,
  version: number,
): { state: MotionVersionState; entry: MotionVersionEntry | null } {
  const entry = getActiveVersionEntry(state.history, version)
  if (!entry) {
    return { state, entry: null }
  }
  return {
    entry,
    state: {
      history: state.history,
      activeVersion: entry.version,
    },
  }
}

/**
 * Synchronizes local version state with an authoritative server Rollback/Undo/Reject/Verify-Fail response.
 * Matches the exact local version by server targetRevisionId (never overwriting a guessed local entry),
 * optionally prunes an explicitly discarded candidateRevisionId (rejected or failed verification),
 * and synchronizes HTML, Spec, AssetManifest, Model, and activeVersion atomically.
 */
export function syncServerUndo(
  state: MotionVersionState,
  serverRollback: {
    targetRevisionId: string
    dropCandidateRevisionId?: string | null
    html: string
    spec?: MotionSpec | null
    assetManifest?: MotionAssetManifestEntry[]
    model?: string | null
  },
): { state: MotionVersionState; restored: MotionVersionEntry } {
  const dropId = (serverRollback.dropCandidateRevisionId ?? '').trim()
  const baseHistory =
    dropId && dropId !== serverRollback.targetRevisionId
      ? state.history.filter((item) => item.revisionId !== dropId)
      : state.history

  const exactMatch = findVersionByRevisionId(baseHistory, serverRollback.targetRevisionId)
  if (exactMatch) {
    const updated: MotionVersionEntry = {
      ...exactMatch,
      html: serverRollback.html,
      spec: serverRollback.spec !== undefined ? serverRollback.spec : exactMatch.spec,
      assetManifest: Array.isArray(serverRollback.assetManifest)
        ? [...serverRollback.assetManifest]
        : exactMatch.assetManifest
          ? [...exactMatch.assetManifest]
          : [],
    }
    const nextHistory = baseHistory.map((item) =>
      item.version === exactMatch.version ? updated : item,
    )
    return {
      restored: updated,
      state: {
        history: nextHistory,
        activeVersion: updated.version,
      },
    }
  }

  // If the server revision wasn't previously recorded locally, append it cleanly with its exact
  // revisionId and authoritative AssetManifest instead of overwriting an unrelated local version.
  const nextVer = nextMonotonicVersion(baseHistory)
  const restored: MotionVersionEntry = {
    version: nextVer,
    revisionId: serverRollback.targetRevisionId,
    label: `v${nextVer} · restored:${serverRollback.targetRevisionId}`,
    html: serverRollback.html,
    spec: serverRollback.spec ?? null,
    model: serverRollback.model ?? null,
    assetManifest: Array.isArray(serverRollback.assetManifest)
      ? [...serverRollback.assetManifest]
      : [],
  }
  return {
    restored,
    state: {
      history: [...baseHistory, restored],
      activeVersion: restored.version,
    },
  }
}

/**
 * Local-only fallback undo when no server run is active: pops the most recent version
 * and synchronizes activeVersion, HTML, Spec, Model, and AssetManifest.
 */
export function undoLatestVersion(
  state: MotionVersionState,
): { state: MotionVersionState; restored: MotionVersionEntry | null } {
  if (state.history.length <= 1) {
    const only = state.history[0] ?? null
    return {
      restored: only,
      state: {
        history: state.history,
        activeVersion: only ? only.version : 0,
      },
    }
  }
  const trimmed = state.history.slice(0, -1)
  const target = trimmed[trimmed.length - 1]
  return {
    restored: target,
    state: {
      history: trimmed,
      activeVersion: target.version,
    },
  }
}
