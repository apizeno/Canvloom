import type { Edge } from '@xyflow/react'
import type { SubjectItem } from '../../api/client'
import type { CanvloomNode, TextGenNodeData } from './store'

export interface DAGValidationResult {
  ok: boolean
  waves: CanvloomNode[][]
  cycleNodeIds: string[]
}

/**
 * Validates that the runnable subgraph is acyclic (a DAG) and partitions
 * nodes into topological execution waves where nodes in the same wave
 * have all upstream dependencies satisfied and can run concurrently.
 */
export function buildExecutionWaves(
  nodes: CanvloomNode[],
  edges: Edge[],
): DAGValidationResult {
  const runnableTypes = new Set(['textGen', 'imageGen', 'audioGen', 'videoGen'])
  const runnableNodes = nodes.filter((n) => runnableTypes.has(n.type ?? ''))
  if (runnableNodes.length === 0) {
    return { ok: true, waves: [], cycleNodeIds: [] }
  }

  const nodeMap = new Map<string, CanvloomNode>()
  for (const n of runnableNodes) nodeMap.set(n.id, n)

  const inDegree = new Map<string, number>()
  const children = new Map<string, string[]>()
  for (const n of runnableNodes) {
    inDegree.set(n.id, 0)
    children.set(n.id, [])
  }

  for (const e of edges) {
    if (!nodeMap.has(e.source) || !nodeMap.has(e.target)) continue
    if (e.source === e.target) {
      return { ok: false, waves: [], cycleNodeIds: [e.source] }
    }
    children.get(e.source)!.push(e.target)
    inDegree.set(e.target, (inDegree.get(e.target) ?? 0) + 1)
  }

  const waves: CanvloomNode[][] = []
  let currentWave: string[] = []
  for (const n of runnableNodes) {
    if ((inDegree.get(n.id) ?? 0) === 0) {
      currentWave.push(n.id)
    }
  }

  let visited = 0
  while (currentWave.length > 0) {
    waves.push(currentWave.map((id) => nodeMap.get(id)!))
    visited += currentWave.length

    const nextWave: string[] = []
    for (const u of currentWave) {
      for (const v of children.get(u) ?? []) {
        const rem = (inDegree.get(v) ?? 1) - 1
        inDegree.set(v, rem)
        if (rem === 0) {
          nextWave.push(v)
        }
      }
    }
    currentWave = nextWave
  }

  if (visited < runnableNodes.length) {
    const cycleNodeIds = runnableNodes
      .filter((n) => (inDegree.get(n.id) ?? 0) > 0)
      .map((n) => n.id)
    return { ok: false, waves: [], cycleNodeIds }
  }

  return { ok: true, waves, cycleNodeIds: [] }
}

export interface UpstreamInputInfo {
  nodeId: string
  label: string
  modality: string
  text: string
  assetId?: string
  assetUrl?: string
}

/**
 * Collects outputs from direct upstream nodes connected into targetNodeId.
 */
export function collectUpstreamInputs(
  targetNodeId: string,
  nodes: CanvloomNode[],
  edges: Edge[],
): UpstreamInputInfo[] {
  const incomingSourceIds = edges
    .filter((e) => e.target === targetNodeId)
    .map((e) => e.source)

  const uniqueIds = Array.from(new Set(incomingSourceIds))
  const results: UpstreamInputInfo[] = []

  for (const srcId of uniqueIds) {
    const src = nodes.find((n) => n.id === srcId)
    if (!src) continue
    if (src.type === 'textGen') {
      const td = src.data as TextGenNodeData
      results.push({
        nodeId: src.id,
        label: td.label || src.id,
        modality: 'text',
        text: (td.output || '').trim(),
      })
    } else if (
      src.type === 'mediaInput' ||
      src.type === 'imageGen' ||
      src.type === 'audioGen' ||
      src.type === 'videoGen'
    ) {
      const d = src.data as {
        label?: string
        assetId?: string
        assetUrl?: string
        modality: string
      }
      results.push({
        nodeId: src.id,
        label: d.label || src.id,
        modality: src.type === 'mediaInput' ? 'image' : d.modality,
        text: '',
        assetId: d.assetId,
        assetUrl: d.assetUrl,
      })
    }
  }
  return results
}

/**
 * Extracts up to 4 ready image asset IDs from connected upstream image / reference nodes.
 */
export function collectUpstreamImageAssetIds(
  upstreams: UpstreamInputInfo[],
): string[] {
  const ids: string[] = []
  for (const u of upstreams) {
    if (u.modality === 'image' && u.assetId && !ids.includes(u.assetId)) {
      ids.push(u.assetId)
      if (ids.length >= 4) break
    }
  }
  return ids
}

/**
 * Resolves a node's effective prompt by combining its own prompt with upstream text outputs:
 * - If prompt contains `{{upstream}}`, replaces it with joined upstream text.
 * - If prompt is empty and upstream text exists, uses upstream text directly.
 * - If both exist without `{{upstream}}`, prepends upstream text cleanly as context.
 */
export function resolveEffectivePrompt(
  ownPrompt: string,
  upstreams: UpstreamInputInfo[],
): string {
  const upstreamTexts = upstreams
    .map((u) => u.text.trim())
    .filter((t) => t.length > 0)
  const combinedUpstream = upstreamTexts.join('\n\n')
  const trimmedOwn = ownPrompt.trim()

  if (!combinedUpstream) return trimmedOwn
  if (!trimmedOwn) return combinedUpstream
  if (trimmedOwn.includes('{{upstream}}')) {
    return trimmedOwn.replaceAll('{{upstream}}', combinedUpstream)
  }
  return `${combinedUpstream}\n\n${trimmedOwn}`
}

/**
 * Resolves `@SubjectName` mentions in a prompt using the saved Subject Consistency Library,
 * expanding descriptions inline and returning any referenced subject image asset IDs.
 */
export function resolveSubjectMentions(
  prompt: string,
  subjects: SubjectItem[],
): { prompt: string; assetIds: string[] } {
  if (!prompt || subjects.length === 0) {
    return { prompt, assetIds: [] }
  }
  let resolved = prompt
  const assetIds: string[] = []
  // Match longest subject names first so partial prefixes don't collide
  const ordered = [...subjects].sort((a, b) => b.name.length - a.name.length)
  for (const sub of ordered) {
    const token = `@${sub.name}`
    if (!resolved.includes(token)) continue
    const replacement = sub.description
      ? `${sub.name}（${sub.description}）`
      : sub.name
    resolved = resolved.replaceAll(token, replacement)
    if (sub.assetId && !assetIds.includes(sub.assetId)) {
      assetIds.push(sub.assetId)
    }
  }
  return { prompt: resolved, assetIds }
}
