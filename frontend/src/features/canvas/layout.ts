import type { Edge } from '@xyflow/react'
import type { CanvloomNode } from './store'

const NODE_WIDTH = 264
const COL_GAP = 100
const ROW_GAP = 44
const START_X = 60
const START_Y = 60

function estimateHeight(node: CanvloomNode): number {
  if (node.measured?.height && node.measured.height > 40) {
    return node.measured.height
  }
  switch (node.type) {
    case 'textGen':
      return 112
    case 'audioGen':
      return 116
    case 'imageGen':
      return 184
    case 'videoGen':
      return 180
    default:
      return 152
  }
}

/**
 * Computes a clean, compact left-to-right layered layout:
 * 1. Breaks any cycles via 3-color DFS so the layering graph is strictly a DAG.
 * 2. Assigns each node its compact longest-path column (0..K).
 * 3. Orders nodes inside each column by parent barycenter Y to untangle edges.
 * 4. Places isolated nodes in tidy rows below the connected graph.
 */
export function computeAutoLayout(
  nodes: CanvloomNode[],
  edges: Edge[],
): CanvloomNode[] {
  if (nodes.length === 0) return nodes

  const nodeMap = new Map<string, CanvloomNode>()
  for (const n of nodes) nodeMap.set(n.id, n)

  const rawChildren = new Map<string, string[]>()
  const rawInDegree = new Map<string, number>()
  const connected = new Set<string>()

  for (const n of nodes) {
    rawChildren.set(n.id, [])
    rawInDegree.set(n.id, 0)
  }

  for (const e of edges) {
    if (!nodeMap.has(e.source) || !nodeMap.has(e.target) || e.source === e.target) {
      continue
    }
    rawChildren.get(e.source)!.push(e.target)
    rawInDegree.set(e.target, (rawInDegree.get(e.target) ?? 0) + 1)
    connected.add(e.source)
    connected.add(e.target)
  }

  const connectedNodes = nodes.filter((n) => connected.has(n.id))
  const isolatedNodes = nodes.filter((n) => !connected.has(n.id))

  // Step 1: 3-color DFS to filter out cycle back-edges (0=unvisited, 1=visiting, 2=done).
  const color = new Map<string, number>()
  const dagChildren = new Map<string, string[]>()
  const dagParents = new Map<string, string[]>()
  const dagInDegree = new Map<string, number>()

  for (const n of connectedNodes) {
    color.set(n.id, 0)
    dagChildren.set(n.id, [])
    dagParents.set(n.id, [])
    dagInDegree.set(n.id, 0)
  }

  // Visit roots (inDegree === 0) first, then leftmost remaining nodes.
  const visitOrder = [...connectedNodes].sort((a, b) => {
    const aRoot = (rawInDegree.get(a.id) ?? 0) === 0 ? 0 : 1
    const bRoot = (rawInDegree.get(b.id) ?? 0) === 0 ? 0 : 1
    if (aRoot !== bRoot) return aRoot - bRoot
    return a.position.x - b.position.x
  })

  const dfs = (u: string) => {
    color.set(u, 1)
    for (const v of rawChildren.get(u) ?? []) {
      const c = color.get(v) ?? 0
      if (c === 1) {
        // Back-edge creating a cycle: skip for layering.
        continue
      }
      dagChildren.get(u)!.push(v)
      dagParents.get(v)!.push(u)
      dagInDegree.set(v, (dagInDegree.get(v) ?? 0) + 1)
      if (c === 0) {
        dfs(v)
      }
    }
    color.set(u, 2)
  }

  for (const n of visitOrder) {
    if ((color.get(n.id) ?? 0) === 0) {
      dfs(n.id)
    }
  }

  // Step 2: Kahn's topological sort + longest-path column assignment on the guaranteed DAG.
  const layer = new Map<string, number>()
  const queue: string[] = []
  for (const n of connectedNodes) {
    layer.set(n.id, 0)
    if ((dagInDegree.get(n.id) ?? 0) === 0) {
      queue.push(n.id)
    }
  }

  while (queue.length > 0) {
    const u = queue.shift()!
    const uLayer = layer.get(u) ?? 0
    for (const v of dagChildren.get(u) ?? []) {
      if (uLayer + 1 > (layer.get(v) ?? 0)) {
        layer.set(v, uLayer + 1)
      }
      const rem = (dagInDegree.get(v) ?? 1) - 1
      dagInDegree.set(v, rem)
      if (rem === 0) {
        queue.push(v)
      }
    }
  }

  // Step 3: Compact column indices and place nodes with barycenter Y ordering.
  const usedCols = Array.from(new Set(connectedNodes.map((n) => layer.get(n.id) ?? 0))).sort(
    (a, b) => a - b,
  )
  const colIndexMap = new Map<number, number>()
  usedCols.forEach((rawCol, compactIdx) => colIndexMap.set(rawCol, compactIdx))

  const columns = new Map<number, CanvloomNode[]>()
  for (const n of connectedNodes) {
    const col = colIndexMap.get(layer.get(n.id) ?? 0) ?? 0
    if (!columns.has(col)) columns.set(col, [])
    columns.get(col)!.push(n)
  }

  const nextPos = new Map<string, { x: number; y: number }>()
  let maxFlowBottom = START_Y

  for (let col = 0; col < usedCols.length; col++) {
    const colNodes = columns.get(col) ?? []
    if (col === 0) {
      colNodes.sort((a, b) => a.position.y - b.position.y)
    } else {
      colNodes.sort((a, b) => {
        const avgY = (id: string, fallback: number) => {
          const ps = (dagParents.get(id) ?? []).filter((p) => nextPos.has(p))
          if (ps.length === 0) return fallback
          return ps.reduce((acc, p) => acc + nextPos.get(p)!.y, 0) / ps.length
        }
        return avgY(a.id, a.position.y) - avgY(b.id, b.position.y)
      })
    }

    let cursorY = START_Y
    const x = START_X + col * (NODE_WIDTH + COL_GAP)
    for (const n of colNodes) {
      nextPos.set(n.id, { x, y: cursorY })
      cursorY += estimateHeight(n) + ROW_GAP
    }
    if (cursorY > maxFlowBottom) {
      maxFlowBottom = cursorY
    }
  }

  // Step 4: Place isolated nodes neatly below the connected flow.
  if (isolatedNodes.length > 0) {
    const modalityOrder: Record<string, number> = {
      text: 0,
      image: 1,
      audio: 2,
      video: 3,
    }
    const sortedIsolated = [...isolatedNodes].sort(
      (a, b) =>
        (modalityOrder[a.data.modality] ?? 9) -
        (modalityOrder[b.data.modality] ?? 9),
    )

    const colsPerRow = 4
    let rowTop = connectedNodes.length > 0 ? maxFlowBottom + 32 : START_Y
    for (let i = 0; i < sortedIsolated.length; i += colsPerRow) {
      const slice = sortedIsolated.slice(i, i + colsPerRow)
      let rowMaxHeight = 0
      slice.forEach((n, idx) => {
        const x = START_X + idx * (NODE_WIDTH + COL_GAP * 0.65)
        nextPos.set(n.id, { x, y: rowTop })
        rowMaxHeight = Math.max(rowMaxHeight, estimateHeight(n))
      })
      rowTop += rowMaxHeight + ROW_GAP
    }
  }

  return nodes.map((n) => {
    const pos = nextPos.get(n.id)
    if (!pos) return n
    return {
      ...n,
      position: pos,
    }
  })
}
