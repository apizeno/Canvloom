import { create } from 'zustand'
import {
  addEdge,
  applyEdgeChanges,
  applyNodeChanges,
  reconnectEdge,
  type Connection,
  type Edge,
  type EdgeChange,
  type Node,
  type NodeChange,
} from '@xyflow/react'
import {
  runAudioNodeApi,
  runImageNodeApi,
  streamTextNode,
  submitVideoNodeApi,
  type AssetItem,
  type Project,
  type Provider,
  type RouteMode,
  type SubjectItem,
  type TaskItem,
} from '../../api/client'
import { tNow } from '../../i18n'
import { computeAutoLayout } from './layout'
import {
  buildExecutionWaves,
  collectUpstreamImageAssetIds,
  collectUpstreamInputs,
  resolveEffectivePrompt,
  resolveSubjectMentions,
} from './workflow'
import {
  buildDemoAudioBlobUrl,
  buildDemoImageDataUrl,
  buildDemoTextOutput,
} from './demo'

export type ModalityKind = 'text' | 'image' | 'audio' | 'video' | 'mediaInput'

export interface TextGenNodeData extends Record<string, unknown> {
  label: string
  modality: 'text'
  routeMode?: RouteMode
  providerId?: string
  channelId?: string
  model: string
  systemPrompt: string
  prompt: string
  temperatureEnabled?: boolean
  temperature: number
  maxTokens?: number
  output: string
  status?: 'idle' | 'streaming' | 'done' | 'error'
  error?: string
  totalTokens?: number
}

export interface ImageGenNodeData extends Record<string, unknown> {
  label: string
  modality: 'image'
  routeMode?: RouteMode
  providerId?: string
  channelId?: string
  model: string
  prompt: string
  size: string
  assetId?: string
  assetUrl?: string
  maskAssetId?: string
  maskAssetUrl?: string
  inpaintSourceAssetId?: string
  revisedPrompt?: string
  status?: 'idle' | 'running' | 'done' | 'error'
  error?: string
}

export interface AudioGenNodeData extends Record<string, unknown> {
  label: string
  modality: 'audio'
  routeMode?: RouteMode
  providerId?: string
  channelId?: string
  model: string
  input: string
  voice: string
  responseFormat: string
  assetId?: string
  assetUrl?: string
  status?: 'idle' | 'running' | 'done' | 'error'
  error?: string
}

export interface VideoGenNodeData extends Record<string, unknown> {
  label: string
  modality: 'video'
  routeMode?: RouteMode
  providerId?: string
  channelId?: string
  model: string
  prompt: string
  aspectRatio: string
  durationSec: number
  resolution?: string
  fps?: number
  cameraMotion?: string
  lastFrameAssetId?: string
  lastFrameAssetUrl?: string
  taskId?: string
  progress?: number
  assetId?: string
  assetUrl?: string
  status?: 'idle' | 'queued' | 'submitting' | 'polling' | 'done' | 'error' | 'unknown' | 'canceled'
  error?: string
}

export interface MediaInputNodeData extends Record<string, unknown> {
  label: string
  modality: 'mediaInput'
  assetId?: string
  assetUrl?: string
  fileName?: string
  mimeType?: string
}

export interface MotionGenNodeData extends Record<string, unknown> {
  label: string
  modality: 'motion'
  html: string
  aspectRatio: string
  durationSec: number
  exportedAssetId?: string
  exportedUrl?: string
}

export interface MediaPlaceholderData extends Record<string, unknown> {
  label: string
  modality: 'image' | 'audio' | 'video'
  summary: string
}

export type CanvloomNodeData =
  | TextGenNodeData
  | ImageGenNodeData
  | AudioGenNodeData
  | VideoGenNodeData
  | MediaInputNodeData
  | MotionGenNodeData
  | MediaPlaceholderData

export type CanvloomNode = Node<CanvloomNodeData>

export type SaveStatus = 'idle' | 'dirty' | 'saving' | 'saved' | 'error'

export interface LightboxMedia {
  type: 'image' | 'video'
  url: string
  title?: string
  fileName?: string
}

interface HistorySnapshot {
  nodes: CanvloomNode[]
  edges: Edge[]
}

const MAX_HISTORY = 50

function cloneSnapshot(nodes: CanvloomNode[], edges: Edge[]): HistorySnapshot {
  return {
    nodes: nodes.map((n) => ({
      ...n,
      position: { ...n.position },
      data: { ...n.data },
    })),
    edges: edges.map((e) => ({ ...e })),
  }
}

interface CanvasState {
  projectId: string | null
  projectName: string
  canvasVersion: number
  saveStatus: SaveStatus
  nodes: CanvloomNode[]
  edges: Edge[]
  past: HistorySnapshot[]
  future: HistorySnapshot[]
  selectedNodeId: string | null
  abortControllers: Record<string, AbortController>
  lastRunVersion: number
  workflowRunning: boolean
  workflowProgress: { done: number; total: number } | null
  workflowError: string | null
  workflowAborted: boolean
  lightbox: LightboxMedia | null
  subjects: SubjectItem[]

  hydrateProject: (project: Project) => void
  setSubjects: (subjects: SubjectItem[]) => void
  setProjectMeta: (name: string, version: number) => void
  setSaveStatus: (status: SaveStatus) => void
  setSelectedNodeId: (id: string | null) => void
  openLightbox: (media: LightboxMedia) => void
  closeLightbox: () => void

  pushHistory: () => void
  undo: () => void
  redo: () => void

  onNodesChange: (changes: NodeChange<CanvloomNode>[]) => void
  onEdgesChange: (changes: EdgeChange[]) => void
  onConnect: (connection: Connection) => void
  deleteEdge: (edgeId: string) => void
  reconnectEdgeById: (oldEdge: Edge, newConnection: Connection) => void
  addNode: (modality: ModalityKind) => void
  addNodeAtPosition: (
    modality: ModalityKind,
    position: { x: number; y: number },
    connectTo?: { peerNodeId: string; direction: 'downstream' | 'upstream' },
  ) => void
  importStudioResultToCanvas: (params: {
    modality: 'text' | 'image' | 'audio' | 'video'
    prompt: string
    model: string
    providerId?: string
    outputText?: string
    assetId?: string
    assetUrl?: string
    voice?: string
    refAsset?: { id: string; url: string; fileName: string; mimeType: string } | null
  }) => void
  addAssetNode: (asset: AssetItem, position?: { x: number; y: number }) => void
  addMotionNode: (params: {
    label: string
    html: string
    aspectRatio: string
    durationSec: number
    exportedAssetId?: string
    exportedUrl?: string
  }) => void
  duplicateNode: (nodeId: string) => void
  autoLayout: () => void
  loadTemplate: (nodes: CanvloomNode[], edges: Edge[]) => void
  clearWorkflowError: () => void
  updateNodeData: (nodeId: string, patch: Record<string, unknown>) => void
  deleteNode: (nodeId: string) => void

  runTextNode: (nodeId: string, providers: Provider[]) => Promise<void>
  stopTextNode: (nodeId: string) => void
  runImageNode: (
    nodeId: string,
    providers: Provider[],
    onAssetCreated?: () => void,
  ) => Promise<void>
  runAudioNode: (
    nodeId: string,
    providers: Provider[],
    onAssetCreated?: () => void,
  ) => Promise<void>
  runVideoNode: (
    nodeId: string,
    providers: Provider[],
    onTaskEnqueued?: (task: TaskItem) => void,
  ) => Promise<void>
  runWorkflow: (
    providers: Provider[],
    callbacks?: {
      onAssetCreated?: () => void
      onTaskEnqueued?: (task: TaskItem) => void
    },
  ) => Promise<void>
  runDemoWorkflow: () => Promise<void>
  stopWorkflow: () => void
  applyTaskUpdate: (task: TaskItem) => void
}

export const useCanvasStore = create<CanvasState>((set, get) => ({
  projectId: null,
  projectName: 'Untitled Canvas',
  canvasVersion: 1,
  saveStatus: 'idle',
  nodes: [],
  edges: [],
  past: [],
  future: [],
  selectedNodeId: null,
  abortControllers: {},
  lastRunVersion: 0,
  workflowRunning: false,
  workflowProgress: null,
  workflowError: null,
  workflowAborted: false,
  lightbox: null,
  subjects: [],

  hydrateProject: (project) => {
    const rawNodes = (project.canvas?.nodes ?? []) as CanvloomNode[]
    const rawEdges = (project.canvas?.edges ?? []) as Edge[]
    set({
      projectId: project.id,
      projectName: project.name,
      canvasVersion: project.canvasVersion,
      saveStatus: 'saved',
      nodes: rawNodes,
      edges: rawEdges,
      past: [],
      future: [],
      selectedNodeId: rawNodes[0]?.id ?? null,
    })
  },

  setProjectMeta: (name, version) =>
    set({ projectName: name, canvasVersion: version }),

  setSubjects: (subjects) => set({ subjects }),

  setSaveStatus: (status) => set({ saveStatus: status }),

  setSelectedNodeId: (id) => set({ selectedNodeId: id }),

  openLightbox: (media) => set({ lightbox: media }),

  closeLightbox: () => set({ lightbox: null }),

  pushHistory: () =>
    set((state) => ({
      past: [
        ...state.past.slice(-(MAX_HISTORY - 1)),
        cloneSnapshot(state.nodes, state.edges),
      ],
      future: [],
    })),

  undo: () =>
    set((state) => {
      if (state.past.length === 0) return state
      const previous = state.past[state.past.length - 1]
      const current = cloneSnapshot(state.nodes, state.edges)
      return {
        nodes: previous.nodes,
        edges: previous.edges,
        past: state.past.slice(0, -1),
        future: [current, ...state.future.slice(0, MAX_HISTORY - 1)],
        saveStatus: 'dirty',
      }
    }),

  redo: () =>
    set((state) => {
      if (state.future.length === 0) return state
      const next = state.future[0]
      const current = cloneSnapshot(state.nodes, state.edges)
      return {
        nodes: next.nodes,
        edges: next.edges,
        past: [...state.past.slice(-(MAX_HISTORY - 1)), current],
        future: state.future.slice(1),
        saveStatus: 'dirty',
      }
    }),

  onNodesChange: (changes) => {
    const hasRemove = changes.some((c) => c.type === 'remove')
    if (hasRemove) {
      get().pushHistory()
    }
    const hasMeaningfulChange = changes.some(
      (c) => c.type !== 'select' && c.type !== 'dimensions',
    )
    set((state) => ({
      nodes: applyNodeChanges(changes, state.nodes),
      saveStatus: hasMeaningfulChange ? 'dirty' : state.saveStatus,
    }))
  },

  onEdgesChange: (changes) => {
    const hasRemove = changes.some((c) => c.type === 'remove')
    if (hasRemove) {
      get().pushHistory()
    }
    const hasMeaningfulChange = changes.some((c) => c.type !== 'select')
    set((state) => ({
      edges: applyEdgeChanges(changes, state.edges),
      saveStatus: hasMeaningfulChange ? 'dirty' : state.saveStatus,
    }))
  },

  onConnect: (connection) => {
    get().pushHistory()
    set((state) => ({
      edges: addEdge({ ...connection, animated: true }, state.edges),
      saveStatus: 'dirty',
    }))
  },

  deleteEdge: (edgeId) => {
    const exists = get().edges.some((e) => e.id === edgeId)
    if (!exists) return
    get().pushHistory()
    set((state) => ({
      edges: state.edges.filter((e) => e.id !== edgeId),
      saveStatus: 'dirty',
    }))
  },

  reconnectEdgeById: (oldEdge, newConnection) => {
    get().pushHistory()
    set((state) => ({
      edges: reconnectEdge(oldEdge, newConnection, state.edges),
      saveStatus: 'dirty',
    }))
  },

  addNode: (modality) => {
    const count = get().nodes.length + 1
    const position = {
      x: 160 + (count % 5) * 56,
      y: 120 + (count % 4) * 52,
    }
    get().addNodeAtPosition(modality, position)
  },

  addNodeAtPosition: (modality, position, connectTo) => {
    get().pushHistory()
    const id = `node-${modality}-${Date.now()}`

    let newNode: CanvloomNode
    if (modality === 'text') {
      newNode = {
        id,
        type: 'textGen',
        position,
        data: {
          label: '',
          modality: 'text',
          model: '',
          systemPrompt: '',
          prompt: '',
          temperatureEnabled: false,
          temperature: 0.7,
          output: '',
          status: 'idle',
        },
      }
    } else if (modality === 'image') {
      newNode = {
        id,
        type: 'imageGen',
        position,
        data: {
          label: '',
          modality: 'image',
          model: '',
          prompt: '',
          size: '',
          assetId: '',
          assetUrl: '',
          status: 'idle',
        },
      }
    } else if (modality === 'audio') {
      newNode = {
        id,
        type: 'audioGen',
        position,
        data: {
          label: '',
          modality: 'audio',
          model: '',
          input: '',
          voice: 'alloy',
          responseFormat: 'mp3',
          assetId: '',
          assetUrl: '',
          status: 'idle',
        },
      }
    } else if (modality === 'mediaInput') {
      newNode = {
        id,
        type: 'mediaInput',
        position,
        data: {
          label: '',
          modality: 'mediaInput',
          assetId: '',
          assetUrl: '',
          fileName: '',
          mimeType: '',
        },
      }
    } else {
      newNode = {
        id,
        type: 'videoGen',
        position,
        data: {
          label: '',
          modality: 'video',
          model: '',
          prompt: '',
          aspectRatio: '',
          durationSec: 0,
          resolution: '',
          fps: 0,
          assetId: '',
          assetUrl: '',
          status: 'idle',
        },
      }
    }

    set((state) => {
      let nextEdges = state.edges
      if (connectTo?.peerNodeId) {
        const edge: Edge =
          connectTo.direction === 'downstream'
            ? {
                id: `e-${connectTo.peerNodeId}-${id}-${Date.now()}`,
                source: connectTo.peerNodeId,
                target: id,
                animated: true,
              }
            : {
                id: `e-${id}-${connectTo.peerNodeId}-${Date.now()}`,
                source: id,
                target: connectTo.peerNodeId,
                animated: true,
              }
        nextEdges = [...state.edges, edge]
      }
      return {
        nodes: [...state.nodes, newNode],
        edges: nextEdges,
        selectedNodeId: id,
        saveStatus: 'dirty',
      }
    })
  },

  addAssetNode: (asset, position) => {
    get().pushHistory()
    const count = get().nodes.length + 1
    const isAudio = asset.mimeType.startsWith('audio/')
    const pos = position ?? {
      x: 200 + (count % 5) * 48,
      y: 140 + (count % 4) * 48,
    }
    const id = `node-${isAudio ? 'audio' : 'image'}-${Date.now()}`
    const newNode: CanvloomNode = isAudio
      ? {
          id,
          type: 'audioGen',
          position: pos,
          data: {
            label: asset.fileName,
            modality: 'audio',
            model: '',
            input: '',
            voice: 'alloy',
            responseFormat: 'mp3',
            assetId: asset.id,
            assetUrl: asset.url,
            status: 'done',
          },
        }
      : {
          id: `node-mediaInput-${Date.now()}`,
          type: 'mediaInput',
          position: pos,
          data: {
            label: asset.fileName,
            modality: 'mediaInput',
            assetId: asset.id,
            assetUrl: asset.url,
            fileName: asset.fileName,
            mimeType: asset.mimeType,
          },
        }

    set((state) => ({
      nodes: [...state.nodes, newNode],
      selectedNodeId: id,
      saveStatus: 'dirty',
    }))
  },

  addMotionNode: (params) => {
    get().pushHistory()
    const count = get().nodes.length + 1
    const id = `node-motion-${Date.now()}`
    const newNode: CanvloomNode = {
      id,
      type: 'motionGen',
      position: {
        x: 200 + (count % 5) * 48,
        y: 140 + (count % 4) * 48,
      },
      data: {
        label: params.label,
        modality: 'motion',
        html: params.html,
        aspectRatio: params.aspectRatio,
        durationSec: params.durationSec,
        exportedAssetId: params.exportedAssetId,
        exportedUrl: params.exportedUrl,
      },
    }
    set((state) => ({
      nodes: [...state.nodes, newNode],
      selectedNodeId: id,
      saveStatus: 'dirty',
    }))
  },

  importStudioResultToCanvas: (params) => {
    get().pushHistory()
    const ts = Date.now()
    const baseOffsetY = 80 + (get().nodes.length % 4) * 50
    const createdNodes: CanvloomNode[] = []
    const createdEdges: Edge[] = []

    let refNodeId: string | null = null
    if (params.refAsset) {
      refNodeId = `node-mediaInput-${ts}`
      createdNodes.push({
        id: refNodeId,
        type: 'mediaInput',
        position: { x: 80, y: baseOffsetY },
        data: {
          label: params.refAsset.fileName,
          modality: 'mediaInput',
          assetId: params.refAsset.id,
          assetUrl: params.refAsset.url,
          fileName: params.refAsset.fileName,
          mimeType: params.refAsset.mimeType,
        },
      })
    }

    const mainId = `node-${params.modality}-${ts + 1}`
    const mainPos = { x: refNodeId ? 440 : 160, y: baseOffsetY }

    if (params.modality === 'text') {
      createdNodes.push({
        id: mainId,
        type: 'textGen',
        position: mainPos,
        data: {
          label: '',
          modality: 'text',
          providerId: params.providerId,
          model: params.model,
          systemPrompt: '',
          prompt: params.prompt,
          temperatureEnabled: false,
          temperature: 0.7,
          output: params.outputText ?? '',
          status: params.outputText ? 'done' : 'idle',
        },
      })
    } else if (params.modality === 'image') {
      createdNodes.push({
        id: mainId,
        type: 'imageGen',
        position: mainPos,
        data: {
          label: '',
          modality: 'image',
          providerId: params.providerId,
          model: params.model,
          prompt: params.prompt,
          size: '',
          assetId: params.assetId ?? '',
          assetUrl: params.assetUrl ?? '',
          status: params.assetUrl ? 'done' : 'idle',
        },
      })
    } else if (params.modality === 'audio') {
      createdNodes.push({
        id: mainId,
        type: 'audioGen',
        position: mainPos,
        data: {
          label: '',
          modality: 'audio',
          providerId: params.providerId,
          model: params.model,
          input: params.prompt,
          voice: params.voice || 'alloy',
          responseFormat: 'mp3',
          assetId: params.assetId ?? '',
          assetUrl: params.assetUrl ?? '',
          status: params.assetUrl ? 'done' : 'idle',
        },
      })
    } else {
      createdNodes.push({
        id: mainId,
        type: 'videoGen',
        position: mainPos,
        data: {
          label: '',
          modality: 'video',
          providerId: params.providerId,
          model: params.model,
          prompt: params.prompt,
          aspectRatio: '',
          durationSec: 0,
          resolution: '',
          fps: 0,
          assetId: params.assetId ?? '',
          assetUrl: params.assetUrl ?? '',
          status: params.assetUrl ? 'done' : 'idle',
        },
      })
    }

    if (refNodeId) {
      createdEdges.push({
        id: `e-${refNodeId}-${mainId}`,
        source: refNodeId,
        target: mainId,
        animated: true,
      })
    }

    set((state) => ({
      nodes: [...state.nodes, ...createdNodes],
      edges: [...state.edges, ...createdEdges],
      selectedNodeId: mainId,
      saveStatus: 'dirty',
    }))
  },

  duplicateNode: (nodeId) => {
    const src = get().nodes.find((n) => n.id === nodeId)
    if (!src) return
    get().pushHistory()
    const newId = `node-${src.data.modality}-${Date.now()}`
    const cloned: CanvloomNode = {
      ...src,
      id: newId,
      selected: false,
      position: {
        x: src.position.x + 44,
        y: src.position.y + 44,
      },
      data: { ...src.data } as CanvloomNodeData,
    }
    set((state) => ({
      nodes: [...state.nodes, cloned],
      selectedNodeId: newId,
      saveStatus: 'dirty',
    }))
  },

  autoLayout: () => {
    const state = get()
    if (state.nodes.length === 0) return
    get().pushHistory()
    const laidOut = computeAutoLayout(state.nodes, state.edges)
    set({
      nodes: laidOut,
      saveStatus: 'dirty',
    })
  },

  loadTemplate: (templateNodes, templateEdges) => {
    get().pushHistory()
    const laidOut = computeAutoLayout(templateNodes, templateEdges)
    set({
      nodes: laidOut,
      edges: templateEdges,
      selectedNodeId: laidOut[0]?.id ?? null,
      workflowError: null,
      saveStatus: 'dirty',
    })
  },

  clearWorkflowError: () => set({ workflowError: null }),

  updateNodeData: (nodeId, patch) => {
    set((state) => ({
      nodes: state.nodes.map((n) =>
        n.id === nodeId
          ? { ...n, data: { ...n.data, ...patch } as CanvloomNodeData }
          : n,
      ),
      saveStatus: 'dirty',
    }))
  },

  deleteNode: (nodeId) => {
    get().pushHistory()
    get().stopTextNode(nodeId)
    set((state) => ({
      nodes: state.nodes.filter((n) => n.id !== nodeId),
      edges: state.edges.filter((e) => e.source !== nodeId && e.target !== nodeId),
      selectedNodeId: state.selectedNodeId === nodeId ? null : state.selectedNodeId,
      saveStatus: 'dirty',
    }))
  },

  stopTextNode: (nodeId) => {
    const ctrl = get().abortControllers[nodeId]
    if (ctrl) {
      ctrl.abort()
      const next = { ...get().abortControllers }
      delete next[nodeId]
      set({ abortControllers: next })
      get().updateNodeData(nodeId, { status: 'idle' })
    }
  },

  runTextNode: async (nodeId, providers) => {
    const state = get()
    const projectId = state.projectId
    const node = state.nodes.find((n) => n.id === nodeId)
    if (!projectId || !node || node.data.modality !== 'text') return

    const data = node.data as TextGenNodeData
    const routeMode: RouteMode = data.routeMode ?? 'manual'
    const enabledProviders = providers.filter((p) => p.enabled)
    const provider =
      enabledProviders.find((p) => p.id === data.providerId) ?? enabledProviders[0]

    if (routeMode === 'manual') {
      if (!provider) {
        get().updateNodeData(nodeId, {
          status: 'error',
          error: tNow('node.errNoProvider'),
        })
        return
      }
      if (!data.model.trim()) {
        get().updateNodeData(nodeId, {
          status: 'error',
          error: tNow('node.errEmptyModel'),
        })
        return
      }
    }

    const channel = provider
      ? provider.channels.find((ch) => ch.id === data.channelId && ch.enabled) ??
        provider.channels.find(
          (ch) =>
            (ch.protocolType === 'openai.chat' ||
              ch.protocolType === 'openai.responses' ||
              ch.protocolType === 'anthropic.messages' ||
              ch.protocolType === 'gemini.generate') &&
            ch.enabled,
        ) ??
        provider.channels.find((ch) => ch.enabled)
      : undefined

    const upstreams = collectUpstreamInputs(nodeId, state.nodes, state.edges)
    const upstreamImageIds = collectUpstreamImageAssetIds(upstreams)
    const rawPrompt = resolveEffectivePrompt(data.prompt, upstreams)
    const subResolved = resolveSubjectMentions(rawPrompt, state.subjects)
    const effectivePrompt = subResolved.prompt
    const mergedImageIds = Array.from(
      new Set([...upstreamImageIds, ...subResolved.assetIds]),
    )
    if (!effectivePrompt) {
      get().updateNodeData(nodeId, {
        status: 'error',
        error: tNow('node.errEmptyPrompt'),
      })
      return
    }

    get().stopTextNode(nodeId)
    const controller = new AbortController()
    set((s) => ({
      abortControllers: { ...s.abortControllers, [nodeId]: controller },
    }))

    get().updateNodeData(nodeId, {
      providerId: provider?.id ?? data.providerId,
      channelId: channel?.id ?? '',
      status: 'streaming',
      output: '',
      error: undefined,
      totalTokens: undefined,
    })

    let accumulated = ''
    try {
      await streamTextNode({
        projectId,
        nodeId,
        routeMode,
        providerId: provider?.id,
        channelId: channel?.id,
        model: data.model.trim(),
        systemPrompt: data.systemPrompt,
        prompt: effectivePrompt,
        inputAssetIds: mergedImageIds,
        temperature: data.temperatureEnabled ? data.temperature : undefined,
        maxTokens: data.maxTokens,
        signal: controller.signal,
        onDelta: (delta) => {
          accumulated += delta
          set((s) => ({
            nodes: s.nodes.map((n) =>
              n.id === nodeId
                ? {
                    ...n,
                    data: {
                      ...n.data,
                      output: accumulated,
                      status: 'streaming',
                    } as CanvloomNodeData,
                  }
                : n,
            ),
          }))
        },
        onDone: (payload) => {
          get().updateNodeData(nodeId, {
            output: payload.text || accumulated,
            status: 'done',
            error: undefined,
            totalTokens: payload.usage?.totalTokens,
          })
          set((s) => ({ lastRunVersion: s.lastRunVersion + 1 }))
        },
        onError: (message) => {
          get().updateNodeData(nodeId, {
            status: 'error',
            error: message,
          })
          set((s) => ({ lastRunVersion: s.lastRunVersion + 1 }))
        },
      })
    } catch (err) {
      if ((err as Error).name !== 'AbortError') {
        get().updateNodeData(nodeId, {
          status: 'error',
          error: (err as Error).message || 'Stream failed',
        })
      }
    } finally {
      set((s) => {
        const next = { ...s.abortControllers }
        delete next[nodeId]
        return { abortControllers: next }
      })
    }
  },

  runImageNode: async (nodeId, providers, onAssetCreated) => {
    const state = get()
    const projectId = state.projectId
    const node = state.nodes.find((n) => n.id === nodeId)
    if (!projectId || !node || node.type !== 'imageGen') return

    const data = node.data as ImageGenNodeData
    const routeMode: RouteMode = data.routeMode ?? 'manual'
    const enabledProviders = providers.filter((p) => p.enabled)
    const provider =
      enabledProviders.find((p) => p.id === data.providerId) ?? enabledProviders[0]

    if (routeMode === 'manual') {
      if (!provider) {
        get().updateNodeData(nodeId, {
          status: 'error',
          error: tNow('node.errNoProvider'),
        })
        return
      }
      if (!data.model.trim()) {
        get().updateNodeData(nodeId, {
          status: 'error',
          error: tNow('node.errEmptyModel'),
        })
        return
      }
    }
    const upstreams = collectUpstreamInputs(nodeId, state.nodes, state.edges)
    const upstreamImageIds = collectUpstreamImageAssetIds(upstreams)
    const rawPrompt = resolveEffectivePrompt(data.prompt, upstreams)
    const subResolved = resolveSubjectMentions(rawPrompt, state.subjects)
    const effectivePrompt = subResolved.prompt
    if (!effectivePrompt) {
      get().updateNodeData(nodeId, {
        status: 'error',
        error: tNow('node.errEmptyPrompt'),
      })
      return
    }

    const channel = provider
      ? provider.channels.find(
          (ch) =>
            (ch.protocolType === 'openai.images.generate' ||
              ch.protocolType === 'fal.queue') &&
            ch.enabled,
        ) ?? provider.channels.find((ch) => ch.enabled)
      : undefined

    get().updateNodeData(nodeId, {
      providerId: provider?.id ?? data.providerId,
      channelId: channel?.id ?? '',
      status: 'running',
      error: undefined,
    })

    try {
      const baseImageIds =
        upstreamImageIds.length > 0
          ? upstreamImageIds
          : data.inpaintSourceAssetId
            ? [data.inpaintSourceAssetId]
            : []
      const effectiveImageIds = Array.from(
        new Set([...baseImageIds, ...subResolved.assetIds]),
      )
      const res = await runImageNodeApi({
        projectId,
        nodeId,
        routeMode,
        providerId: provider?.id,
        channelId: channel?.id,
        model: data.model.trim(),
        prompt: effectivePrompt,
        size: data.size || undefined,
        inputAssetIds: effectiveImageIds,
        maskAssetId: data.maskAssetId || undefined,
      })
      get().updateNodeData(nodeId, {
        assetId: res.asset.id,
        assetUrl: res.asset.url,
        revisedPrompt: res.revisedPrompt,
        status: 'done',
        error: undefined,
      })
      set((s) => ({ lastRunVersion: s.lastRunVersion + 1 }))
      onAssetCreated?.()
    } catch (err) {
      get().updateNodeData(nodeId, {
        status: 'error',
        error: (err as Error).message || 'Image generation failed',
      })
      set((s) => ({ lastRunVersion: s.lastRunVersion + 1 }))
    }
  },

  runAudioNode: async (nodeId, providers, onAssetCreated) => {
    const state = get()
    const projectId = state.projectId
    const node = state.nodes.find((n) => n.id === nodeId)
    if (!projectId || !node || node.type !== 'audioGen') return

    const data = node.data as AudioGenNodeData
    const routeMode: RouteMode = data.routeMode ?? 'manual'
    const enabledProviders = providers.filter((p) => p.enabled)
    const provider =
      enabledProviders.find((p) => p.id === data.providerId) ?? enabledProviders[0]

    if (routeMode === 'manual') {
      if (!provider) {
        get().updateNodeData(nodeId, {
          status: 'error',
          error: tNow('node.errNoProvider'),
        })
        return
      }
      if (!data.model.trim()) {
        get().updateNodeData(nodeId, {
          status: 'error',
          error: tNow('node.errEmptyModel'),
        })
        return
      }
    }
    const upstreams = collectUpstreamInputs(nodeId, state.nodes, state.edges)
    const effectiveInput = resolveEffectivePrompt(data.input, upstreams)
    if (!effectiveInput) {
      get().updateNodeData(nodeId, {
        status: 'error',
        error: tNow('node.errEmptyPrompt'),
      })
      return
    }

    const channel = provider
      ? provider.channels.find(
          (ch) => ch.protocolType === 'openai.audio.speech' && ch.enabled,
        ) ?? provider.channels.find((ch) => ch.enabled)
      : undefined

    get().updateNodeData(nodeId, {
      providerId: provider?.id ?? data.providerId,
      channelId: channel?.id ?? '',
      status: 'running',
      error: undefined,
    })

    try {
      const res = await runAudioNodeApi({
        projectId,
        nodeId,
        routeMode,
        providerId: provider?.id,
        channelId: channel?.id,
        model: data.model.trim(),
        input: effectiveInput,
        voice: data.voice || 'alloy',
        responseFormat: data.responseFormat || 'mp3',
      })
      get().updateNodeData(nodeId, {
        assetId: res.asset.id,
        assetUrl: res.asset.url,
        status: 'done',
        error: undefined,
      })
      set((s) => ({ lastRunVersion: s.lastRunVersion + 1 }))
      onAssetCreated?.()
    } catch (err) {
      get().updateNodeData(nodeId, {
        status: 'error',
        error: (err as Error).message || 'Audio generation failed',
      })
      set((s) => ({ lastRunVersion: s.lastRunVersion + 1 }))
    }
  },

  runVideoNode: async (nodeId, providers, onTaskEnqueued) => {
    const state = get()
    const projectId = state.projectId
    const node = state.nodes.find((n) => n.id === nodeId)
    if (!projectId || !node || node.type !== 'videoGen') return

    const data = node.data as VideoGenNodeData
    const routeMode: RouteMode = data.routeMode ?? 'manual'
    const enabledProviders = providers.filter((p) => p.enabled)
    const provider =
      enabledProviders.find((p) => p.id === data.providerId) ?? enabledProviders[0]

    if (routeMode === 'manual') {
      if (!provider) {
        get().updateNodeData(nodeId, {
          status: 'error',
          error: tNow('node.errNoProvider'),
        })
        return
      }
      if (!data.model.trim()) {
        get().updateNodeData(nodeId, {
          status: 'error',
          error: tNow('node.errEmptyModel'),
        })
        return
      }
    }
    const upstreams = collectUpstreamInputs(nodeId, state.nodes, state.edges)
    const upstreamImageIds = collectUpstreamImageAssetIds(upstreams)
    const rawPrompt = resolveEffectivePrompt(data.prompt, upstreams)
    const subResolved = resolveSubjectMentions(rawPrompt, state.subjects)
    const effectivePrompt = subResolved.prompt
    if (!effectivePrompt) {
      get().updateNodeData(nodeId, {
        status: 'error',
        error: tNow('node.errEmptyPrompt'),
      })
      return
    }

    const channel = provider
      ? provider.channels.find(
          (ch) =>
            (ch.protocolType === 'openai.videos' ||
              ch.protocolType === 'fal.queue') &&
            ch.enabled,
        ) ?? provider.channels.find((ch) => ch.enabled)
      : undefined

    get().updateNodeData(nodeId, {
      providerId: provider?.id ?? data.providerId,
      channelId: channel?.id ?? '',
      status: 'queued',
      progress: 0,
      error: undefined,
    })

    try {
      const allImgIds = Array.from(
        new Set([...upstreamImageIds, ...subResolved.assetIds]),
      )
      const firstFrameId = allImgIds[0]
      const lastFrameId = data.lastFrameAssetId || allImgIds[1]
      const task = await submitVideoNodeApi({
        projectId,
        nodeId,
        routeMode,
        providerId: provider?.id,
        channelId: channel?.id,
        model: data.model.trim(),
        prompt: effectivePrompt,
        aspectRatio: data.aspectRatio || undefined,
        durationSec: data.durationSec || undefined,
        resolution: data.resolution || undefined,
        fps: data.fps || undefined,
        cameraMotion: data.cameraMotion || undefined,
        inputAssetId: firstFrameId,
        lastFrameAssetId: lastFrameId,
      })
      get().updateNodeData(nodeId, {
        taskId: task.id,
        status: 'queued',
        progress: task.progress,
      })
      onTaskEnqueued?.(task)
    } catch (err) {
      get().updateNodeData(nodeId, {
        status: 'error',
        error: (err as Error).message || 'Video submission failed',
      })
    }
  },

  stopWorkflow: () => {
    const ctrls = get().abortControllers
    for (const id of Object.keys(ctrls)) {
      ctrls[id].abort()
    }
    set({
      workflowRunning: false,
      workflowAborted: true,
      workflowProgress: null,
      abortControllers: {},
    })
  },

  runWorkflow: async (providers, callbacks) => {
    const state = get()
    const validation = buildExecutionWaves(state.nodes, state.edges)
    if (!validation.ok) {
      set({
        workflowError: tNow('workflow.cycleError'),
        workflowRunning: false,
        workflowProgress: null,
      })
      return
    }
    const total = validation.waves.reduce((acc, w) => acc + w.length, 0)
    if (total === 0) return

    set({
      workflowRunning: true,
      workflowAborted: false,
      workflowError: null,
      workflowProgress: { done: 0, total },
    })

    let completed = 0
    for (const wave of validation.waves) {
      if (get().workflowAborted) break
      await Promise.all(
        wave.map(async (node) => {
          if (get().workflowAborted) return
          if (node.type === 'textGen') {
            await get().runTextNode(node.id, providers)
          } else if (node.type === 'imageGen') {
            await get().runImageNode(node.id, providers, callbacks?.onAssetCreated)
          } else if (node.type === 'audioGen') {
            await get().runAudioNode(node.id, providers, callbacks?.onAssetCreated)
          } else if (node.type === 'videoGen') {
            await get().runVideoNode(node.id, providers, callbacks?.onTaskEnqueued)
          }
          completed += 1
          set({ workflowProgress: { done: completed, total } })
        }),
      )
    }

    set({ workflowRunning: false })
  },

  runDemoWorkflow: async () => {
    const sleep = (ms: number) =>
      new Promise<void>((resolve) => window.setTimeout(resolve, ms))

    let state = get()
    let validation = buildExecutionWaves(state.nodes, state.edges)
    if (!validation.ok) {
      set({
        workflowError: tNow('workflow.cycleError'),
        workflowRunning: false,
        workflowProgress: null,
      })
      return
    }

    // If canvas has no runnable nodes yet, seed a crisp 3-node demo pipeline automatically
    if (validation.waves.length === 0) {
      const ts = Date.now()
      const tId = `demo-text-${ts}`
      const iId = `demo-img-${ts}`
      const aId = `demo-aud-${ts}`
      get().loadTemplate(
        [
          {
            id: tId,
            type: 'textGen',
            position: { x: 60, y: 120 },
            data: {
              label: tNow('node.textDefault'),
              modality: 'text',
              model: 'demo-llm',
              systemPrompt: '',
              prompt: '',
              temperatureEnabled: false,
              temperature: 0.7,
              output: '',
              status: 'idle',
            },
          },
          {
            id: iId,
            type: 'imageGen',
            position: { x: 420, y: 60 },
            data: {
              label: tNow('node.imageDefault'),
              modality: 'image',
              model: 'demo-image',
              prompt: '',
              size: '1792x1024',
              assetId: '',
              assetUrl: '',
              status: 'idle',
            },
          },
          {
            id: aId,
            type: 'audioGen',
            position: { x: 420, y: 270 },
            data: {
              label: tNow('node.audioDefault'),
              modality: 'audio',
              model: 'demo-tts',
              input: '',
              voice: 'nova',
              responseFormat: 'wav',
              assetId: '',
              assetUrl: '',
              status: 'idle',
            },
          },
        ],
        [
          { id: `e-${tId}-${iId}`, source: tId, target: iId, animated: true },
          { id: `e-${tId}-${aId}`, source: tId, target: aId, animated: true },
        ],
      )
      state = get()
      validation = buildExecutionWaves(state.nodes, state.edges)
    }

    const total = validation.waves.reduce((acc, w) => acc + w.length, 0)
    if (total === 0) return

    set({
      workflowRunning: true,
      workflowAborted: false,
      workflowError: null,
      workflowProgress: { done: 0, total },
    })

    let completed = 0
    for (const wave of validation.waves) {
      if (get().workflowAborted) break
      await Promise.all(
        wave.map(async (node) => {
          if (get().workflowAborted) return
          const freshState = get()
          const upstreams = collectUpstreamInputs(
            node.id,
            freshState.nodes,
            freshState.edges,
          )
          if (node.type === 'textGen') {
            const td = node.data as TextGenNodeData
            const effective = resolveEffectivePrompt(td.prompt, upstreams)
            const fullText = buildDemoTextOutput(td.label, effective)
            get().updateNodeData(node.id, {
              status: 'streaming',
              output: '',
              error: undefined,
            })
            let acc = ''
            const chunkSize = 6
            for (let i = 0; i < fullText.length; i += chunkSize) {
              if (get().workflowAborted) {
                get().updateNodeData(node.id, { status: 'idle' })
                return
              }
              acc += fullText.slice(i, i + chunkSize)
              get().updateNodeData(node.id, {
                output: acc,
                status: 'streaming',
              })
              await sleep(28)
            }
            get().updateNodeData(node.id, {
              output: fullText,
              status: 'done',
              totalTokens: Math.round(fullText.length * 1.3),
            })
          } else if (node.type === 'imageGen') {
            const idata = node.data as ImageGenNodeData
            const effective = resolveEffectivePrompt(idata.prompt, upstreams)
            get().updateNodeData(node.id, { status: 'running', error: undefined })
            await sleep(750)
            if (get().workflowAborted) {
              get().updateNodeData(node.id, { status: 'idle' })
              return
            }
            const dataUrl = buildDemoImageDataUrl(
              idata.label || tNow('node.imageDefault'),
              effective,
            )
            get().updateNodeData(node.id, {
              assetUrl: dataUrl,
              status: 'done',
              error: undefined,
            })
          } else if (node.type === 'audioGen') {
            get().updateNodeData(node.id, { status: 'running', error: undefined })
            await sleep(650)
            if (get().workflowAborted) {
              get().updateNodeData(node.id, { status: 'idle' })
              return
            }
            const blobUrl = buildDemoAudioBlobUrl()
            get().updateNodeData(node.id, {
              assetUrl: blobUrl,
              status: 'done',
              error: undefined,
            })
          } else if (node.type === 'videoGen') {
            get().updateNodeData(node.id, {
              status: 'queued',
              progress: 5,
              error: undefined,
            })
            await sleep(300)
            for (const pct of [25, 58, 86, 100]) {
              if (get().workflowAborted) {
                get().updateNodeData(node.id, { status: 'idle' })
                return
              }
              get().updateNodeData(node.id, {
                status: 'polling',
                progress: pct,
              })
              await sleep(280)
            }
            get().updateNodeData(node.id, {
              status: 'done',
              progress: 100,
              error: undefined,
            })
          }
          completed += 1
          set({ workflowProgress: { done: completed, total } })
        }),
      )
    }

    set({ workflowRunning: false })
  },

  applyTaskUpdate: (task) => {
    const target = get().nodes.find((n) => n.id === task.nodeId && n.type === 'videoGen')
    if (!target) return

    let mappedStatus: VideoGenNodeData['status'] = 'idle'
    if (task.status === 'queued') mappedStatus = 'queued'
    else if (task.status === 'submitting') mappedStatus = 'submitting'
    else if (task.status === 'polling' || task.status === 'cancel_requested') mappedStatus = 'polling'
    else if (task.status === 'succeeded') mappedStatus = 'done'
    else if (task.status === 'failed') mappedStatus = 'error'
    else if (task.status === 'unknown') mappedStatus = 'unknown'
    else if (task.status === 'canceled') mappedStatus = 'canceled'

    get().updateNodeData(target.id, {
      taskId: task.id,
      status: mappedStatus,
      progress: task.progress,
      assetId: task.outputAssetId || (target.data as VideoGenNodeData).assetId,
      assetUrl: task.outputAssetUrl || (target.data as VideoGenNodeData).assetUrl,
      error: task.errorMessage || undefined,
    })
    if (task.status === 'succeeded' || task.status === 'failed') {
      set((s) => ({ lastRunVersion: s.lastRunVersion + 1 }))
    }
  },
}))
