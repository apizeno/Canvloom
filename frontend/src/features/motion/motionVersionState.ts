import type { MotionAssetManifestEntry, MotionSpec } from '../../api/client'

export interface MotionVersionEntry {
  version: number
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
 * Appends a new edited/repaired version with a strictly monotonic unique version ID,
 * inheriting the AssetManifest from the exact baseVersion being edited unless overridden.
 */
export function appendEditedVersion(
  state: MotionVersionState,
  opts: {
    baseVersion: number
    labelSuffix: string
    html: string
    spec: MotionSpec | null
    model: string | null
    assetManifestOverride?: MotionAssetManifestEntry[]
  },
): { state: MotionVersionState; entry: MotionVersionEntry } {
  const nextVer = nextMonotonicVersion(state.history)
  const baseEntry = getActiveVersionEntry(state.history, opts.baseVersion)
  const inheritedManifest =
    opts.assetManifestOverride !== undefined
      ? [...opts.assetManifestOverride]
      : baseEntry?.assetManifest
        ? [...baseEntry.assetManifest]
        : []

  const entry: MotionVersionEntry = {
    version: nextVer,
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
 * Undoes the most recent version in history and synchronizes activeVersion,
 * HTML, Spec, Model, and AssetManifest to the restored entry.
 */
export function undoLatestVersion(
  state: MotionVersionState,
  serverOverride?: {
    html?: string
    spec?: MotionSpec | null
    assetManifest?: MotionAssetManifestEntry[]
  },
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
  const lastIdx = trimmed.length - 1
  const target = trimmed[lastIdx]
  const synced: MotionVersionEntry = {
    ...target,
    html: serverOverride?.html ?? target.html,
    spec: serverOverride?.spec !== undefined ? serverOverride.spec : target.spec,
    assetManifest:
      serverOverride?.assetManifest !== undefined
        ? [...serverOverride.assetManifest]
        : target.assetManifest
          ? [...target.assetManifest]
          : [],
  }
  const nextHistory = [...trimmed.slice(0, lastIdx), synced]
  return {
    restored: synced,
    state: {
      history: nextHistory,
      activeVersion: synced.version,
    },
  }
}
