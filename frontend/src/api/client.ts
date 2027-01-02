export type URLMode = 'root' | 'prefix' | 'custom'

export interface ProviderChannel {
  id: string
  providerId: string
  protocolType: string
  baseUrlOverride: string
  baseUrlMode: URLMode
  hasCredential: boolean
  credentialHint: string
  headers: Record<string, string>
  timeoutMs: number
  maxConcurrency: number
  enabled: boolean
  finalUrl: string
}

export interface Provider {
  id: string
  name: string
  baseUrl: string
  hasCredential: boolean
  credentialHint: string
  enabled: boolean
  channels: ProviderChannel[]
  createdAt: string
  updatedAt: string
}

export interface ProviderInput {
  name: string
  baseUrl: string
  apiKey?: string
  enabled?: boolean
  channels?: {
    id?: string
    protocolType: string
    baseUrlOverride?: string
    baseUrlMode: URLMode
    apiKey?: string
    enabled?: boolean
  }[]
}

export interface TestConnectionResult {
  ok: boolean
  finalUrl: string
  status: number
  latencyMs: number
  models?: string[]
  message: string
}

export interface CanvasDocument {
  schemaVersion: string
  nodes: unknown[]
  edges: unknown[]
  viewport: { x: number; y: number; zoom: number }
}

export interface Project {
  id: string
  name: string
  description: string
  canvasVersion: number
  canvas: CanvasDocument
  createdAt: string
  updatedAt: string
}

export interface NodeRun {
  id: string
  projectId: string
  nodeId: string
  providerId: string
  channelId: string
  modelId: string
  status: string
  outputText: string
  usage?: {
    promptTokens?: number
    completionTokens?: number
    totalTokens?: number
  }
  errorMessage: string
  createdAt: string
}

export interface AssetItem {
  id: string
  sha256: string
  mimeType: string
  fileName: string
  sizeBytes: number
  width?: number
  height?: number
  usageClass?: string
  verified?: boolean
  source: string
  url: string
  createdAt: string
}

export type TaskStatus =
  | 'queued'
  | 'submitting'
  | 'polling'
  | 'succeeded'
  | 'failed'
  | 'unknown'
  | 'cancel_requested'
  | 'canceled'

export type RouteMode = 'manual' | 'auto'

export interface RegisteredModel {
  id: string
  displayName: string
  providerId: string
  providerName?: string
  channelId: string
  providerModelId: string
  modality: 'text' | 'image' | 'audio' | 'video'
  priority: number
  priceInputPer1M: number
  priceOutputPer1M: number
  enabled: boolean
  createdAt: string
  updatedAt: string
}

export interface UsageSummary {
  totalRequests: number
  succeededCount: number
  failedCount: number
  totalTokens: number
  estimatedCostUsd: number
  unknownCostCount: number
}

export interface UsageRecord {
  id: string
  projectId: string
  nodeId: string
  providerId: string
  providerName?: string
  channelId: string
  modelId: string
  modality: string
  routeMode: string
  status: string
  durationMs: number
  promptTokens: number
  completionTokens: number
  totalTokens: number
  billingMode: 'actual' | 'estimated' | 'unknown'
  estimatedCostUsd: number
  currency: string
  createdAt: string
}

export interface TaskItem {
  id: string
  projectId: string
  nodeId: string
  providerId: string
  channelId: string
  modelId: string
  kind: string
  status: TaskStatus
  progress: number
  upstreamTaskId: string
  outputAssetId?: string
  outputAssetUrl?: string
  errorCode?: string
  errorMessage?: string
  attempt: number
  createdAt: string
  updatedAt: string
}

async function apiJson<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) },
    ...init,
  })
  if (!res.ok) {
    let msg = `Request failed (${res.status})`
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) msg = body.error
    } catch {
      // ignore non-json error
    }
    throw new Error(msg)
  }
  if (res.status === 204) return undefined as T
  return res.json() as Promise<T>
}

export async function listProjects(): Promise<Project[]> {
  const data = await apiJson<{ projects: Project[] }>('/api/v1/projects')
  return data.projects
}

export async function getProject(id: string): Promise<Project> {
  return apiJson<Project>(`/api/v1/projects/${id}`)
}

export async function createProject(
  name: string,
  canvas?: CanvasDocument,
): Promise<Project> {
  return apiJson<Project>('/api/v1/projects', {
    method: 'POST',
    body: JSON.stringify(canvas ? { name, canvas } : { name }),
  })
}

export async function renameProject(id: string, name: string): Promise<Project> {
  return apiJson<Project>(`/api/v1/projects/${id}`, {
    method: 'PUT',
    body: JSON.stringify({ name }),
  })
}

export async function deleteProject(id: string): Promise<void> {
  return apiJson<void>(`/api/v1/projects/${id}`, { method: 'DELETE' })
}

export async function saveCanvas(
  id: string,
  canvasVersion: number,
  canvas: CanvasDocument,
): Promise<Project> {
  return apiJson<Project>(`/api/v1/projects/${id}/canvas`, {
    method: 'PUT',
    body: JSON.stringify({ canvasVersion, canvas }),
  })
}

export async function importProjectZip(file: File): Promise<Project> {
  const form = new FormData()
  form.append('file', file)
  const res = await fetch('/api/v1/projects/import', {
    method: 'POST',
    body: form,
  })
  if (!res.ok) {
    let msg = `Import failed (${res.status})`
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) msg = body.error
    } catch {
      // ignore
    }
    throw new Error(msg)
  }
  return res.json() as Promise<Project>
}

export async function listProviders(): Promise<Provider[]> {
  const data = await apiJson<{ providers: Provider[] }>('/api/v1/providers')
  return data.providers
}

export async function createProvider(input: ProviderInput): Promise<Provider> {
  return apiJson<Provider>('/api/v1/providers', {
    method: 'POST',
    body: JSON.stringify(input),
  })
}

export async function updateProvider(id: string, input: ProviderInput): Promise<Provider> {
  return apiJson<Provider>(`/api/v1/providers/${id}`, {
    method: 'PUT',
    body: JSON.stringify(input),
  })
}

export async function deleteProvider(id: string): Promise<void> {
  return apiJson<void>(`/api/v1/providers/${id}`, { method: 'DELETE' })
}

export async function testProviderChannel(
  providerId: string,
  channelId: string,
): Promise<TestConnectionResult> {
  return apiJson<TestConnectionResult>(
    `/api/v1/providers/${providerId}/channels/${channelId}/test`,
    { method: 'POST' },
  )
}

export async function fetchProviderModels(
  providerId: string,
  channelId?: string,
): Promise<{ models: string[]; finalUrl: string; latencyMs: number }> {
  const qs = channelId ? `?channelId=${encodeURIComponent(channelId)}` : ''
  return apiJson<{ models: string[]; finalUrl: string; latencyMs: number }>(
    `/api/v1/providers/${providerId}/models${qs}`,
  )
}

export async function listNodeRuns(projectId: string, nodeId: string): Promise<NodeRun[]> {
  const data = await apiJson<{ runs: NodeRun[] }>(
    `/api/v1/projects/${projectId}/nodes/${nodeId}/runs`,
  )
  return data.runs
}

export async function listAssets(): Promise<AssetItem[]> {
  const data = await apiJson<{ assets: AssetItem[] }>('/api/v1/assets')
  return data.assets
}

export async function uploadAsset(file: File): Promise<AssetItem> {
  const form = new FormData()
  form.append('file', file)
  const res = await fetch('/api/v1/assets', {
    method: 'POST',
    body: form,
  })
  if (!res.ok) {
    let msg = `Upload failed (${res.status})`
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) msg = body.error
    } catch {
      // ignore
    }
    throw new Error(msg)
  }
  return res.json() as Promise<AssetItem>
}

export async function uploadMotionStyleframeApi(file: File): Promise<AssetItem> {
  const form = new FormData()
  form.append('file', file)
  const res = await fetch('/api/v1/motion/styleframes/upload', {
    method: 'POST',
    body: form,
  })
  if (!res.ok) {
    let msg = `Styleframe upload failed (${res.status})`
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) msg = body.error
    } catch {
      // ignore
    }
    throw new Error(msg)
  }
  return res.json() as Promise<AssetItem>
}

export async function deleteAsset(id: string): Promise<void> {
  return apiJson<void>(`/api/v1/assets/${id}`, { method: 'DELETE' })
}

export async function importAsset(
  source: string,
  fileName?: string,
): Promise<AssetItem> {
  return apiJson<AssetItem>('/api/v1/assets/import', {
    method: 'POST',
    body: JSON.stringify({
      source,
      fileName: fileName ?? '',
    }),
  })
}

export async function runImageNodeApi(params: {
  projectId: string
  nodeId: string
  routeMode?: RouteMode
  providerId?: string
  channelId?: string
  model?: string
  prompt: string
  size?: string
  quality?: string
  count?: number
  background?: string
  inputAssetIds?: string[]
  maskAssetId?: string
}): Promise<{
  runId: string
  asset: AssetItem
  assets?: AssetItem[]
  revisedPrompt?: string
  model?: string
}> {
  return apiJson(`/api/v1/projects/${params.projectId}/nodes/${params.nodeId}/image`, {
    method: 'POST',
    body: JSON.stringify({
      routeMode: params.routeMode ?? 'manual',
      providerId: params.providerId ?? '',
      channelId: params.channelId ?? '',
      model: params.model ?? '',
      prompt: params.prompt,
      size: params.size ?? '',
      quality: params.quality ?? '',
      count: params.count ?? 1,
      background: params.background ?? '',
      inputAssetIds: params.inputAssetIds ?? [],
      maskAssetId: params.maskAssetId ?? '',
    }),
  })
}

export async function runAudioNodeApi(params: {
  projectId: string
  nodeId: string
  routeMode?: RouteMode
  providerId?: string
  channelId?: string
  model?: string
  input: string
  voice?: string
  responseFormat?: string
}): Promise<{ runId: string; asset: AssetItem; model?: string }> {
  return apiJson(`/api/v1/projects/${params.projectId}/nodes/${params.nodeId}/audio`, {
    method: 'POST',
    body: JSON.stringify({
      routeMode: params.routeMode ?? 'manual',
      providerId: params.providerId ?? '',
      channelId: params.channelId ?? '',
      model: params.model ?? '',
      input: params.input,
      voice: params.voice ?? 'alloy',
      responseFormat: params.responseFormat ?? 'mp3',
    }),
  })
}

export async function submitVideoNodeApi(params: {
  projectId: string
  nodeId: string
  routeMode?: RouteMode
  providerId?: string
  channelId?: string
  model?: string
  prompt: string
  aspectRatio?: string
  durationSec?: number
  resolution?: string
  fps?: number
  cameraMotion?: string
  inputAssetId?: string
  lastFrameAssetId?: string
  referenceAssetIds?: string[]
}): Promise<TaskItem> {
  return apiJson(`/api/v1/projects/${params.projectId}/nodes/${params.nodeId}/video`, {
    method: 'POST',
    body: JSON.stringify({
      routeMode: params.routeMode ?? 'manual',
      providerId: params.providerId ?? '',
      channelId: params.channelId ?? '',
      model: params.model ?? '',
      prompt: params.prompt,
      aspectRatio: params.aspectRatio ?? '',
      durationSec: params.durationSec ?? 0,
      resolution: params.resolution ?? '',
      fps: params.fps ?? 0,
      cameraMotion: params.cameraMotion ?? '',
      inputAssetId: params.inputAssetId ?? '',
      lastFrameAssetId: params.lastFrameAssetId ?? '',
      referenceAssetIds: params.referenceAssetIds ?? [],
    }),
  })
}

export async function listTasks(projectId?: string): Promise<TaskItem[]> {
  const qs = projectId ? `?projectId=${encodeURIComponent(projectId)}` : ''
  const data = await apiJson<{ tasks: TaskItem[] }>(`/api/v1/tasks${qs}`)
  return data.tasks
}

export async function cancelTask(id: string): Promise<TaskItem> {
  return apiJson<TaskItem>(`/api/v1/tasks/${id}/cancel`, { method: 'POST' })
}

export async function retryTask(id: string, force = false): Promise<TaskItem> {
  return apiJson<TaskItem>(`/api/v1/tasks/${id}/retry`, {
    method: 'POST',
    body: JSON.stringify({ force }),
  })
}

export async function listModels(modality?: string): Promise<RegisteredModel[]> {
  const qs = modality ? `?modality=${encodeURIComponent(modality)}` : ''
  const data = await apiJson<{ models: RegisteredModel[] }>(`/api/v1/models${qs}`)
  return data.models
}

export async function createModel(input: {
  displayName?: string
  providerId: string
  channelId?: string
  providerModelId: string
  modality: 'text' | 'image' | 'audio' | 'video'
  priority?: number
  priceInputPer1M?: number
  priceOutputPer1M?: number
  enabled?: boolean
}): Promise<RegisteredModel> {
  return apiJson<RegisteredModel>('/api/v1/models', {
    method: 'POST',
    body: JSON.stringify(input),
  })
}

export async function deleteModel(id: string): Promise<void> {
  return apiJson<void>(`/api/v1/models/${id}`, { method: 'DELETE' })
}

export async function fetchUsage(): Promise<{
  summary: UsageSummary
  records: UsageRecord[]
}> {
  return apiJson('/api/v1/usage')
}

export interface SubjectItem {
  id: string
  name: string
  kind: 'character' | 'product' | 'style'
  description: string
  assetId?: string
  assetUrl?: string
  createdAt: string
  updatedAt: string
}

export async function listSubjects(): Promise<SubjectItem[]> {
  const data = await apiJson<{ subjects: SubjectItem[] }>('/api/v1/subjects')
  return data.subjects
}

export async function createSubject(input: {
  name: string
  kind: 'character' | 'product' | 'style'
  description: string
  assetId?: string
}): Promise<SubjectItem> {
  return apiJson<SubjectItem>('/api/v1/subjects', {
    method: 'POST',
    body: JSON.stringify(input),
  })
}

export async function deleteSubject(id: string): Promise<void> {
  return apiJson<void>(`/api/v1/subjects/${id}`, { method: 'DELETE' })
}

export async function getComposeCapabilities(): Promise<{
  ffmpegAvailable: boolean
}> {
  return apiJson('/api/v1/compose/capabilities')
}

export async function composeStoryboardVideo(params: {
  clips: { assetId: string; durationSec?: number }[]
  audioAssetId?: string
  width?: number
  height?: number
  fps?: number
}): Promise<AssetItem> {
  return apiJson<AssetItem>('/api/v1/compose/video', {
    method: 'POST',
    body: JSON.stringify(params),
  })
}

export interface AgentPlanNode {
  id: string
  type: 'textGen' | 'imageGen' | 'videoGen' | 'audioGen'
  label: string
  prompt: string
  systemPrompt?: string
  aspectRatio?: string
  durationSec?: number
  voice?: string
}

export interface AgentPlanEdge {
  source: string
  target: string
}

export interface AgentWorkflowPlan {
  title: string
  summary: string
  styleGuide: string
  nodes: AgentPlanNode[]
  edges: AgentPlanEdge[]
  model?: string
  routeMode?: string
}

export async function agentPlanWorkflowApi(params: {
  goal: string
  language: 'zh' | 'en'
  shotCount: number
  includeVideo: boolean
  includeAudio: boolean
  aspectRatio?: string
  routeMode: RouteMode
  providerId?: string
  channelId?: string
  model?: string
}): Promise<AgentWorkflowPlan> {
  return apiJson<AgentWorkflowPlan>('/api/v1/agent/plan', {
    method: 'POST',
    body: JSON.stringify(params),
  })
}

export interface DirectorQuestion {
  id: string
  question: string
  options: string[]
}

export interface DirectorClarifyResponse {
  summary: string
  questions: DirectorQuestion[]
  model: string
  routeMode: string
}

export async function directorClarifyApi(params: {
  modality: 'video' | 'image'
  prompt: string
  language: 'zh' | 'en'
  routeMode: RouteMode
  providerId?: string
  channelId?: string
  model?: string
}): Promise<DirectorClarifyResponse> {
  return apiJson('/api/v1/director/clarify', {
    method: 'POST',
    body: JSON.stringify(params),
  })
}

export async function directorRefineStreamApi(params: {
  modality: 'video' | 'image'
  prompt: string
  language: 'zh' | 'en'
  answers?: { question: string; answer: string }[]
  extraNote?: string
  routeMode: RouteMode
  providerId?: string
  channelId?: string
  model?: string
  signal?: AbortSignal
  onDelta?: (delta: string) => void
  onDone?: (payload: { text: string; model?: string }) => void
  onError?: (message: string) => void
}): Promise<void> {
  const res = await fetch('/api/v1/director/refine', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    signal: params.signal,
    body: JSON.stringify({
      modality: params.modality,
      prompt: params.prompt,
      language: params.language,
      answers: params.answers ?? [],
      extraNote: params.extraNote ?? '',
      routeMode: params.routeMode,
      providerId: params.providerId ?? '',
      channelId: params.channelId ?? '',
      model: params.model ?? '',
    }),
  })
  if (!res.ok) {
    let msg = `Director refine failed (${res.status})`
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) msg = body.error
    } catch {
      // ignore
    }
    throw new Error(msg)
  }
  const reader = res.body?.getReader()
  if (!reader) throw new Error('Stream is not readable')

  const decoder = new TextDecoder()
  let buffer = ''
  let currentEvent = ''

  while (true) {
    const { done, value } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    const lines = buffer.split('\n')
    buffer = lines.pop() ?? ''

    for (const rawLine of lines) {
      const line = rawLine.trimEnd()
      if (line === '') {
        currentEvent = ''
        continue
      }
      if (line.startsWith('event:')) {
        currentEvent = line.slice(6).trim()
        continue
      }
      if (line.startsWith('data:')) {
        const jsonStr = line.slice(5).trim()
        if (!jsonStr) continue
        try {
          const payload = JSON.parse(jsonStr) as Record<string, unknown>
          if (currentEvent === 'delta') {
            params.onDelta?.(String(payload.delta ?? ''))
          } else if (currentEvent === 'done') {
            params.onDone?.({
              text: String(payload.text ?? ''),
              model: payload.model ? String(payload.model) : undefined,
            })
          } else if (currentEvent === 'error') {
            params.onError?.(String(payload.error ?? 'Unknown error'))
          }
        } catch {
          // ignore malformed frame
        }
      }
    }
  }
}

export interface StreamTextParams {
  projectId: string
  nodeId: string
  routeMode?: RouteMode
  providerId?: string
  channelId?: string
  model?: string
  systemPrompt?: string
  prompt: string
  inputAssetIds?: string[]
  temperature?: number
  maxTokens?: number
  signal?: AbortSignal
  onStart?: (runId: string) => void
  onDelta?: (delta: string) => void
  onDone?: (payload: {
    runId: string
    text: string
    usage?: { promptTokens?: number; completionTokens?: number; totalTokens?: number }
  }) => void
  onError?: (message: string) => void
}

export async function streamTextNode(params: StreamTextParams): Promise<void> {
  const res = await fetch(
    `/api/v1/projects/${params.projectId}/nodes/${params.nodeId}/stream`,
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      signal: params.signal,
      body: JSON.stringify({
        routeMode: params.routeMode ?? 'manual',
        providerId: params.providerId ?? '',
        channelId: params.channelId ?? '',
        model: params.model ?? '',
        systemPrompt: params.systemPrompt ?? '',
        prompt: params.prompt,
        inputAssetIds: params.inputAssetIds ?? [],
        temperature: params.temperature,
        maxTokens: params.maxTokens,
      }),
    },
  )

  if (!res.ok) {
    let msg = `Stream request failed (${res.status})`
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) msg = body.error
    } catch {
      // ignore
    }
    throw new Error(msg)
  }

  const reader = res.body?.getReader()
  if (!reader) {
    throw new Error('Response stream is not readable')
  }

  const decoder = new TextDecoder()
  let buffer = ''
  let currentEvent = ''

  while (true) {
    const { done, value } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })

    const lines = buffer.split('\n')
    buffer = lines.pop() ?? ''

    for (const rawLine of lines) {
      const line = rawLine.trimEnd()
      if (line === '') {
        currentEvent = ''
        continue
      }
      if (line.startsWith('event:')) {
        currentEvent = line.slice(6).trim()
        continue
      }
      if (line.startsWith('data:')) {
        const jsonStr = line.slice(5).trim()
        if (!jsonStr) continue
        try {
          const payload = JSON.parse(jsonStr) as Record<string, unknown>
          if (currentEvent === 'start') {
            params.onStart?.(String(payload.runId ?? ''))
          } else if (currentEvent === 'delta') {
            params.onDelta?.(String(payload.delta ?? ''))
          } else if (currentEvent === 'done') {
            params.onDone?.({
              runId: String(payload.runId ?? ''),
              text: String(payload.text ?? ''),
              usage: payload.usage as {
                promptTokens?: number
                completionTokens?: number
                totalTokens?: number
              },
            })
          } else if (currentEvent === 'error') {
            params.onError?.(String(payload.error ?? 'Unknown stream error'))
          }
        } catch {
          // ignore malformed SSE JSON frame
        }
      }
    }
  }
}

export type MotionMode = 'fast' | 'standard' | 'pro'
export type MotionEntryMode = 'free' | 'template' | 'pro'

export interface MotionCapabilityDegradation {
  capability: string
  status: string
  reason: string
  fallbackAction: string
}

export interface MotionModePolicy {
  schemaVersion: string
  mode: MotionMode
  entryMode: MotionEntryMode
  defaultStrategy: string
  planningEnabled: boolean
  planningMaxAttempts: number
  implementingMaxOutputTokens: number
  technicalRepairMaxAttempts: number
  maxCalls: number
  maxCandidates: number
  autoCritiqueDefault: boolean
  autoCritiqueEffective: boolean
  critiqueSamplingDepth: string
  critiqueMaxFrames: number
  autoCritiqueMaxFrames?: number
  manualSamplingMaxFrames?: number
  maxArtisticRepairRounds: number
  activeInRun?: Record<string, boolean>
  styleframePolicy: string
  multimodalPolicy: string
  threeHybridPolicy: string
  deduplicationGuards?: string[]
  capabilityDegradations?: MotionCapabilityDegradation[]
  degraded: boolean
}

export interface MotionRecipeSummary {
  id: string
  version: string
  workTypes?: string[]
  title: string
  summary: string
  recommendedSkills?: string[]
  recommendedPrimitives?: string[]
  pacingAndCamera?: string
  license?: string
}

export interface MotionEditableCapability {
  property: string
  candidate: boolean
  verified: boolean
  reason?: string
}

export interface MotionAnchor {
  timeSec: number
  action: string
  targetProp?: string
  note?: string
}

export interface MotionSceneObject {
  id: string
  label: string
  role: string
  renderKind: 'html' | 'svg' | 'canvas-custom' | 'hybrid' | 'three_object' | string
  capabilityTier?: 'html_dom' | 'svg_vector' | 'canvas_custom' | 'three_object' | 'image_layer' | 'unbound' | 'partial_bound' | string
  threeProps?: {
    color?: string
    scale?: number
    rotationYDeg?: number
    explodeScale?: number
    visible?: boolean
  }
  parentId?: string
  zIndex?: number
  lifecycle: [number, number]
  persistsAcrossScenes?: boolean
  crossSceneId?: string
  copyText?: string
  semanticMeaning?: string
  dependsOn?: string[]
  editableProps?: string[]
  editableCapabilities?: MotionEditableCapability[]
  motionAnchors?: MotionAnchor[]
}

export interface MotionObjectRelation {
  from: string
  to: string
  kind: string
  note?: string
}

export interface MotionNarrative {
  contentCategory: string
  narrativeMode: string
  audience?: string
  audienceKnowledgeLevel?: string
  communicationPurpose?: string
  coreThesis?: string
  viewerTakeaway?: string
  allowMultiTheme?: boolean
  allowTextless?: boolean
  terminologyGloss?: Array<{ term: string; plainAnalogy: string; visualEntityId?: string }>
  factBoundaries?: Array<{ kind: string; statement: string; note?: string }>
  factGuardrails?: string[]
  externalFactChecked?: boolean
}

export interface MotionSemanticBinding {
  concept: string
  visualEntityId?: string
  visualForm: string
  motionBehavior: string
  visualRationale?: string
}

export interface MotionSpecScene {
  id: string
  start: number
  end: number
  purpose: string
  narrativeBeat?: string
  visual: string
  camera?: string
  engine?: string
  primitives?: string[]
  transition?: string
  objects?: MotionSceneObject[]
  relations?: MotionObjectRelation[]
}

export interface MotionSpec {
  schemaVersion: string
  title: string
  intent?: {
    type: string
    objective: string
    audience?: string
    constraints?: string[]
  }
  narrative?: MotionNarrative
  semanticBindings?: MotionSemanticBinding[]
  canvas?: {
    width: number
    height: number
    fps: number
    duration: number
  }
  seed?: number
  artDirection?: {
    concept: string
    palette: string[]
    typography: string
    composition: string
    motionLanguage: string
  }
  scenes: MotionSpecScene[]
  qualityRequirements?: string[]
  skillRefs?: string[]
  primitiveRefs?: string[]
}

export interface MotionStageTrace {
  stage: string
  durationMs: number
  skillRefs?: string[]
  status: string
}

export interface MotionSkillInfo {
  id: string
  name: string
  stage: string
  description: string
  tags?: string[]
  priority: number
}

export interface MotionTechCheckItem {
  id: string
  passed: boolean
  blocking: boolean
  detail: string
}

export interface MotionTechReport {
  passed: boolean
  score: number
  checks: MotionTechCheckItem[]
}

export interface MotionCritiqueDimensions {
  visual: number
  motion: number
  rhythm: number
  creativity: number
  intent: number
  layout: number
  technical: number
}

export interface MotionCritiqueIssue {
  id: string
  sceneId?: string
  timeRange: [number, number]
  severity: 'critical' | 'major' | 'minor'
  type: string
  evidence: string
  suggestion: string
  repairScope: 'param' | 'scene' | 'global'
}

export interface MotionPlannedFrame {
  index: number
  timeSec: number
  sceneId?: string
  event: string
  reason?: string
}

export interface MotionSamplingPlan {
  maxFrames: number
  maxLongEdgePx: number
  jpegQuality: number
  plannedFrames?: MotionPlannedFrame[]
  sampledScenes?: string[]
  uncoveredScenes?: string[]
}

export interface MotionQualityLoopInfo {
  runId: string
  enabled: boolean
  autoCritiqueEligible: boolean
  visionCapable: boolean
  maxRepairRounds: number
  status: string
}

export interface MotionFrameSamplePayload {
  index: number
  timeSec: number
  sceneId?: string
  event: string
  mimeType: string
  dataUrl: string
  width: number
  height: number
  byteSize: number
  isBlank: boolean
  meanLuma: number
}

export interface MotionRenderCapturePayload {
  status: 'succeeded' | 'partial' | 'capture_failed' | 'render_failed' | 'timeout'
  frames: MotionFrameSamplePayload[]
  sampledScenes?: string[]
  uncoveredScenes?: string[]
  blankFrames: number
  durationMs: number
  failureReason?: string
}

export interface MotionVisualDefect {
  id: string
  category: string
  type: string
  severity: 'critical' | 'major' | 'minor'
  sceneId?: string
  timeRange: [number, number]
  evidenceFrames?: number[]
  elementHint?: string
  confidence: string
  evidence: string
  suggestion: string
  repairScope: 'param' | 'scene' | 'global'
}

export interface MotionVisualCritiqueReport {
  schemaVersion: string
  evaluationStatus: 'evaluated' | 'partial' | 'not_evaluated' | 'failed'
  technical: MotionTechReport
  coverage: string[]
  missingDimensions?: string[]
  artisticScore?: number | null
  passed: boolean
  defects: MotionVisualDefect[]
  summary: string
  reviewLimitations: string[]
  model?: string
  routeMode?: string
  truncated: boolean
  sampledFrameCount: number
  sampledTimestamps?: number[]
}

export interface MotionRunCritiqueResponse {
  runId: string
  revisionId: string
  status: 'succeeded' | 'degraded' | 'failed'
  critique?: MotionVisualCritiqueReport
  promoted?: boolean
  shouldRepair: boolean
  selectedRevisionId?: string
  rolledBack?: boolean
  selectionReason?: string
  stopReason?: string
}

export interface MotionRunRepairResponse {
  runId: string
  revisionId: string
  parentRevisionId?: string
  repairMode?: 'local_patch' | 'full_repair' | 'local_patch_failed'
  eligible: boolean
  shouldRecapture: boolean
  truncated?: boolean
  html?: string
  htmlSha256?: string
  specSha256?: string
  technicalReport?: MotionTechReport
  selectedRevisionId?: string
  rolledBack?: boolean
  stopReason?: string
  samplingPlan?: MotionSamplingPlan
  status: 'succeeded' | 'degraded' | 'failed'
}

export interface MotionRunFinalizeResponse {
  runId: string
  status: 'succeeded' | 'degraded' | 'failed'
  qualityLoopStatus?: string
  selectedRevisionId?: string
  html?: string
  htmlSha256?: string
  technicalReport?: MotionTechReport
  critique?: MotionVisualCritiqueReport
  rolledBack?: boolean
  selectionReason?: string
  stopReason?: string
}

export interface MotionObjectBindingAuditItem {
  objectId: string
  sceneId: string
  renderKind: string
  status: string
  capabilityTier: string
  domMatchCount: number
  matchedTag?: string
  hasTextSlot: boolean
  textEditMode?: string
  hasTimingAnchor: boolean
  hasChildObjects?: boolean
  verifiedCapabilities?: MotionEditableCapability[]
  notes?: string[]
}

export interface MotionObjectBindingReport {
  staticOnly: boolean
  declaredObjects: number
  uniqueMatchedObjects: number
  editableObjectCount: number
  missingBindings?: string[]
  duplicateBindings?: string[]
  unregisteredObjects?: string[]
  unsupportedObjects?: string[]
  sceneBindingsFound?: string[]
  effectiveBindingCoverage: number
  items?: MotionObjectBindingAuditItem[]
}

export interface MotionQ6EffectiveFlags {
  requested: Record<string, boolean>
  configured: Record<string, boolean>
  available: Record<string, boolean>
  activeInRun: Record<string, boolean>
  narrativeDirector: boolean
  motionSpecV2: boolean
  localPatchEdit: boolean
  qualityLoopV2: boolean
  objectLevelCheckAvailable: boolean
  degradedReasons?: string[]
}

export interface MotionNarrativeOverride {
  contentCategory?: string
  narrativeMode?: string
  audience?: string
  audienceKnowledgeLevel?: string
  coreThesis?: string
  viewerTakeaway?: string
  allowMultiTheme?: boolean
  allowTextless?: boolean
  factConstraints?: string[]
}

export interface MotionPatchOp {
  op:
    | 'set_text'
    | 'set_transform'
    | 'set_style'
    | 'set_z_index'
    | 'set_visibility'
    | 'set_timing'
    | 'replace_object_subtree'
    | 'replace_asset'
    | 'set_image_frame'
    | 'set_three_part'
  objectId: string
  text?: string
  dx?: number
  dy?: number
  scale?: number
  color?: string
  backgroundColor?: string
  fill?: string
  stroke?: string
  opacity?: number
  zIndex?: number
  visible?: boolean
  explodeScale?: number
  rotationYDeg?: number
  startSec?: number
  endSec?: number
  replacementHtml?: string
  assetId?: string
  fit?: 'contain' | 'cover' | 'fill'
  zoom?: number
  posX?: number
  posY?: number
  cropInset?: [number, number, number, number]
}

export interface MotionPatchResponse {
  runId: string
  status: string
  applied: boolean
  revisionId?: string
  parentRevisionId?: string
  selectedRevisionId?: string
  activeRevisionId?: string
  runtimeVerified?: boolean
  verificationState?: string
  source?: string
  html?: string
  htmlSha256?: string
  spec?: MotionSpec | null
  specSha256?: string
  assetManifest?: MotionAssetManifestEntry[]
  appliedOps?: number
  affectedObjectIds?: string[]
  nonTargetCheckPassed?: boolean
  objectBindingReport?: MotionObjectBindingReport | null
  warnings?: string[]
  fallbackReason?: string
  error?: string
  fullRefineAvailable?: boolean
  autoFullRegenBlocked?: boolean
  llmCallsUsed?: number
  imageCallsUsed?: number
}

export interface MotionPatchConflictDetail {
  kind: string
  objectId: string
  conflictObjectId?: string
  timeSec: number
  detail: string
}

export interface MotionPatchVerifyResponse {
  runId: string
  status: string
  verified: boolean
  runtimeVerified: boolean
  technicalRuntimeVerified?: boolean
  visualQualityVerified?: boolean
  technicalExecutionPassed?: boolean
  visualSafetyPassed?: boolean
  visualEffectObserved?: 'effective' | 'weak_or_imperceptible' | 'not_evaluated' | string
  visualEffectNote?: string
  distinctTimestampsVerified?: number
  conflictDetails?: MotionPatchConflictDetail[]
  verificationState: string
  verificationNote?: string
  candidateRevisionId?: string
  revisionId: string
  selectedRevisionId: string
  activeRevisionId: string
  rolledBack?: boolean
  html?: string
  htmlSha256?: string
  spec?: MotionSpec | null
  specSha256?: string
  assetManifest?: MotionAssetManifestEntry[]
  objectBindingReport?: MotionObjectBindingReport | null
  reasons?: string[]
}

export interface MotionRollbackResponse {
  runId: string
  status: string
  revisionId: string
  selectedRevisionId: string
  html: string
  htmlSha256: string
  spec?: MotionSpec | null
  specSha256?: string
  assetManifest?: MotionAssetManifestEntry[]
  objectBindingReport?: MotionObjectBindingReport | null
}

export interface MotionAssetManifestEntry {
  assetId: string
  url: string
  mimeType: string
  width?: number
  height?: number
  sha256?: string
  hasAlpha?: boolean
  usageClass: 'production_asset' | 'reference_only' | 'subject_anchor' | string
  originKind?: string
  authorizedForProduction: boolean
  objectId?: string
  label?: string
}

export interface MotionResult {
  status?: 'succeeded' | 'degraded' | 'failed'
  runId?: string
  revisionId?: string
  htmlSha256?: string
  specSha256?: string
  html: string
  spec?: MotionSpec | null
  skillRefs?: string[]
  styleProfileId?: string
  recipeId?: string
  knowledgeRefs?: string[]
  caseRefs?: string[]
  primitiveRefs?: string[]
  technicalReport?: MotionTechReport
  stages?: MotionStageTrace[]
  mode?: MotionMode
  sourceKind?: 'ai' | 'preset'
  durationMs?: number
  finishReason?: string
  durationSec: number
  aspectRatio: string
  model?: string
  routeMode?: string
  samplingPlan?: MotionSamplingPlan
  qualityLoop?: MotionQualityLoopInfo
  modePolicy?: MotionModePolicy | null
  budgetPlan?: {
    maxCalls?: number
    totalTokenCap?: number
    imageCallsCap?: number
    imageGenerationAuthorized?: boolean
  } | null
  runReport?: {
    status?: string
    totalCalls?: number
    textCalls?: number
    imageCalls?: number
    imageCallsCap?: number
    totalTokens?: number | null
    estimatedCostUsd?: number | null
    planningStatus?: string
    degradedReasons?: string[]
  } | null
  q7Report?: {
    styleframeEvidence?: {
      reusedExistingStyleframe?: boolean
      attachedToTextModel?: boolean
      degradedReason?: string
    } | null
    productionAssetEvidence?: {
      imageGenerated?: boolean
      degradedReason?: string
    } | null
  } | null
  q6Flags?: MotionQ6EffectiveFlags | null
  objectBindingReport?: MotionObjectBindingReport | null
  assetManifest?: MotionAssetManifestEntry[] | null
}

export async function listMotionSkillsApi(): Promise<MotionSkillInfo[]> {
  const data = await apiJson<{ skills: MotionSkillInfo[] }>(
    '/api/v1/motion/skills',
  )
  return data.skills ?? []
}

export interface MotionVisualReference {
  id: string
  version: string
  title: string
  titleZh?: string
  category: string
  workTypes?: string[]
  recipeIds?: string[]
  license: string
  maturity?: string
  productionAdmitted?: boolean
  structuredTextSummary?: string
  recommendedPrimitives?: string[]
  preview?: {
    thumbnailPath?: string
    videoPath?: string
    width?: number
    height?: number
    fps?: number
  }
  keyframes?: Array<{
    id: string
    timeSec: number
    role: string
    path: string
    caption?: string
  }>
  reuseBoundary?: {
    reusablePatterns?: string[]
    forbiddenReuse?: string[]
  }
  humanReview?: {
    status: string
    reviewedAt?: string
    rubricScores?: Record<string, number>
  }
}

export async function listMotionResourcesApi(): Promise<{
  visualReferences: MotionVisualReference[]
  recipes: MotionRecipeSummary[]
}> {
  const data = await apiJson<{
    visualReferences?: MotionVisualReference[]
    recipes?: MotionRecipeSummary[]
  }>('/api/v1/motion/resources')
  return {
    visualReferences: data.visualReferences ?? [],
    recipes: data.recipes ?? [],
  }
}

export async function generateMotionApi(
  params: {
    prompt: string
    stylePreset?: string
    aspectRatio?: string
    durationSec?: number
    logoUrl?: string
    language?: 'zh' | 'en'
    mode?: MotionMode
    entryMode?: MotionEntryMode
    recipeId?: string
    routeMode?: RouteMode
    providerId?: string
    channelId?: string
    model?: string
    enableVisualReferences?: boolean
    disableVisualReferences?: boolean
    enableQ5Primitives?: boolean
    disableQ5Primitives?: boolean
    enableNarrativeDirector?: boolean
    disableNarrativeDirector?: boolean
    enableMotionSpecV2?: boolean
    disableMotionSpecV2?: boolean
    enableLocalPatchEdit?: boolean
    disableLocalPatchEdit?: boolean
    enableQualityLoopV2?: boolean
    disableQualityLoopV2?: boolean
    narrativeOverride?: MotionNarrativeOverride
    referenceIds?: string[]
    enableNativeStyleframe?: boolean
    disableNativeStyleframe?: boolean
    enableMultimodalAssets?: boolean
    disableMultimodalAssets?: boolean
    enableThreeHybrid?: boolean
    disableThreeHybrid?: boolean
    authorizeImageGeneration?: boolean
    maxImageCalls?: number
    imageRouteMode?: RouteMode
    imageProviderId?: string
    imageChannelId?: string
    imageModel?: string
    imagePrompt?: string
    styleframeAssetId?: string
    strictStyleframeReuse?: boolean
    authorizedAssetIds?: string[]
  },
  signal?: AbortSignal,
): Promise<MotionResult> {
  return apiJson<MotionResult>('/api/v1/motion/generate', {
    method: 'POST',
    body: JSON.stringify(params),
    signal,
  })
}

export async function patchMotionRunApi(
  runId: string,
  params: {
    baseRevisionId: string
    baseHtmlSha256: string
    baseSpecSha256: string
    source?: 'user_direct' | 'user_nl_local' | 'quality_loop_local'
    targetObjectIds?: string[]
    ops: MotionPatchOp[]
    idempotencyKey?: string
  },
): Promise<MotionPatchResponse> {
  return apiJson<MotionPatchResponse>(
    `/api/v1/motion/runs/${encodeURIComponent(runId)}/patch`,
    {
      method: 'POST',
      body: JSON.stringify(params),
    },
  )
}

export interface MotionPatchVerifyThreeStatus {
  isThreePiece: boolean
  available: boolean
  reason?: string
  error?: string
  partIds: string[]
  duplicatePartIds?: string[]
  aliasPartIds?: string[]
  detachedPartIds?: string[]
  invalidPartRegistrations?: Array<{ partId: string; reason: string }>
  rendererInfo?: string
  renderCount?: number
}

export async function verifyMotionPatchRunApi(
  runId: string,
  params: {
    revisionId: string
    htmlSha256: string
    specSha256: string
    action: 'verify' | 'accept_unverified' | 'reject'
    runSessionId?: string
    jsErrors?: string[]
    blankFrameCount?: number
    beforeProbe?: Record<string, unknown>
    afterProbe?: Record<string, unknown>
    beforeProbes?: Record<string, unknown>[]
    afterProbes?: Record<string, unknown>[]
    threeStatus?: MotionPatchVerifyThreeStatus
    notes?: string
  },
): Promise<MotionPatchVerifyResponse> {
  return apiJson<MotionPatchVerifyResponse>(
    `/api/v1/motion/runs/${encodeURIComponent(runId)}/patch/verify`,
    {
      method: 'POST',
      body: JSON.stringify(params),
    },
  )
}

export async function rollbackMotionRunApi(
  runId: string,
  params: {
    action?: 'undo' | 'select_revision'
    targetRevisionId?: string
  },
): Promise<MotionRollbackResponse> {
  return apiJson<MotionRollbackResponse>(
    `/api/v1/motion/runs/${encodeURIComponent(runId)}/rollback`,
    {
      method: 'POST',
      body: JSON.stringify(params),
    },
  )
}

export async function refineMotionApi(
  params: {
    currentHtml: string
    instruction: string
    sceneId?: string
    timeRange?: [number, number]
    spec?: MotionSpec | null
    aspectRatio?: string
    durationSec?: number
    logoUrl?: string
    language?: 'zh' | 'en'
    routeMode?: RouteMode
    providerId?: string
    channelId?: string
    model?: string
  },
  signal?: AbortSignal,
): Promise<MotionResult> {
  return apiJson<MotionResult>('/api/v1/motion/refine', {
    method: 'POST',
    body: JSON.stringify(params),
    signal,
  })
}

export async function getMotionCapabilitiesApi(): Promise<{
  ffmpegAvailable: boolean
}> {
  return apiJson<{ ffmpegAvailable: boolean }>('/api/v1/motion/capabilities')
}

export interface MotionTemplateSpec {
  schemaVersion: string
  templateId: string
  version: string
  title: { zh: string; en: string }
  category: string
  license: string
  renderer: {
    engine: string
    supportedAspectRatios: string[]
    defaultFPS: number
    defaultDurationSec: number
  }
  audioPlan?: Record<string, unknown>
}

export interface MotionTemplateInstantiateResponse {
  runId: string
  revisionId: string
  templateId: string
  templateVersion: string
  aspectRatio: string
  width: number
  height: number
  seed: number
  strictCspEnabled: boolean
  html: string
  htmlSha256: string
  spec: MotionSpec
  specSha256: string
  audioPlan?: Record<string, unknown>
  authorizedAssets?: MotionAssetManifestEntry[]
  degradedReasons?: string[]
  fallbackUsed?: boolean
  templateSpecPassed?: boolean
  instanceGenerated?: boolean
  technicalCheckPassed?: boolean
  renderStatus?: string
  runtimeVerified?: boolean
  verificationState?: string
  requiresRuntimeVerification?: boolean
  artisticQualityStatus?: string
  commercialUsabilityStatus?: string
  objectBindingReport?: MotionObjectBindingReport
  runReport?: MotionResult['runReport']
  modelCalls: number
}

export async function listMotionTemplatesApi(): Promise<{
  templates: MotionTemplateSpec[]
  count: number
  staticCompatibilityDefaultKept: boolean
}> {
  return apiJson('/api/v1/motion/templates')
}

export interface MotionTemplateValidationIssue {
  code: string
  field?: string
  severity: 'error' | 'warning'
  message: string
  action: string
}

export interface MotionTemplateLockedConstraints {
  sceneCount: number
  sceneIds: string[]
  lockedLayout: boolean
  strictCsp: boolean
  sandbox: string
  externalNetworkForbidden: boolean
  supportedAspectRatios: string[]
  defaultFps: number
  defaultDurationSec: number
}

export interface MotionTemplateAudioBindings {
  bgmAssetId?: string
  bgmSha256?: string
  sfxAssets?: Record<string, string>
  sfxSha256s?: Record<string, string>
}

export interface MotionTemplateSelectionRequest {
  prompt?: string
  preferredTemplateId?: string
  templateVersion?: string
  aspectRatio?: string
  palette?: string
  seed?: number
  fieldValues?: Record<string, string>
  keywords?: string[]
  assetBindings?: Record<string, string>
  audioBindings?: MotionTemplateAudioBindings
  mockProposalJson?: string
  strictMode?: boolean
}

export interface MotionTemplateSelectionResponse {
  accepted: boolean
  templateId: string
  templateVersion: string
  confidence: number
  reason: string
  aspectRatio: string
  palette: string
  fieldValues: Record<string, string>
  keywords?: string[]
  assetBindings: Record<string, string>
  audioBindings?: MotionTemplateAudioBindings | null
  fallbackUsed: boolean
  validationIssues: MotionTemplateValidationIssue[]
  lockedConstraints: MotionTemplateLockedConstraints
  selectorMode: string
  modelCalls: number
  renderParams?: {
    aspectRatio?: string
    seed?: number
    palette?: string
    textSlots?: Record<string, string>
    keywords?: string[]
    assetSlots?: Record<string, string>
  }
}

export interface MotionTemplateAIFieldState {
  mode: 'unset' | 'user_input' | 'user_cleared' | 'allow_ai_override'
  value?: string
  listValue?: string[]
  locked?: boolean
}

export interface MotionTemplateAIParamRequest {
  requestId?: string
  enableAiParameterization: boolean
  confirmModelCall: boolean
  templateId: string
  templateVersion?: string
  prompt: string
  language?: 'zh' | 'en'
  aspectRatio?: '16:9' | '9:16'
  aspectRatioLocked?: boolean
  palette?: string
  paletteLocked?: boolean
  seed?: number
  fieldStates?: Record<string, MotionTemplateAIFieldState>
  authorizedAssetBindings?: Record<string, string>
  routeMode?: 'manual'
  providerId: string
  channelId?: string
  model: string
  maxOutputTokens?: number
  maxTotalTokens?: number
  maxCostUsd?: number
  timeoutSeconds?: number
  strictModelMatch?: boolean
}

export interface MotionTemplateAIParamLedger {
  executionMode: string
  simulatedProviderRequests: number
  realTextCalls: number
  realImageCalls: number
  realVideoCalls: number
  realAudioCalls: number
  providerId?: string
  channelId?: string
  protocolType?: string
  requestedModel?: string
  resolvedModel?: string
  returnedModel?: string
  modelMismatch?: boolean
  maxOutputTokens: number
  maxTotalTokens: number
  promptTokens?: number
  completionTokens?: number
  totalTokens?: number
  estimatedCostUsd: number | null
  actualCostUsd: number | null
  costStatus: string
  durationMs: number
}

export interface MotionTemplateAIParamResponse {
  accepted: boolean
  requiresUserConfirmation: boolean
  requestId?: string
  templateId: string
  templateVersion: string
  aspectRatio: '16:9' | '9:16'
  palette: string
  assetMode: 'single_image' | 'layered_hardware'
  fieldValues: Record<string, string>
  features: string[]
  assetBindings: Record<string, string>
  fieldProvenance: Record<string, string>
  blockedClaims?: string[]
  missingInfo?: string[]
  unsupportedRequests?: string[]
  notes?: string
  fallbackUsed: boolean
  fallbackReason?: string
  validationIssues: Array<{ code: string; field?: string; severity: string; message: string; action: string }>
  runtimeVerified: boolean
  artisticQualityStatus: string
  commercialUsabilityStatus: string
  ledger: MotionTemplateAIParamLedger
}

export async function parameterizeMotionTemplateApi(
  params: MotionTemplateAIParamRequest,
  signal?: AbortSignal,
): Promise<MotionTemplateAIParamResponse> {
  return apiJson<MotionTemplateAIParamResponse>('/api/v1/motion/templates/parameterize', {
    method: 'POST',
    body: JSON.stringify(params),
    signal,
  })
}

export async function selectMotionTemplateApi(
  params: MotionTemplateSelectionRequest,
): Promise<MotionTemplateSelectionResponse> {
  return apiJson<MotionTemplateSelectionResponse>('/api/v1/motion/templates/select', {
    method: 'POST',
    body: JSON.stringify(params),
  })
}

export async function instantiateMotionTemplateApi(params: {
  templateId: string
  aspectRatio?: string
  seed?: number
  palette?: string
  textSlots?: Record<string, string>
  keywords?: string[]
  assetSlots?: Record<string, string>
  strictAssetGovernance?: boolean
}): Promise<MotionTemplateInstantiateResponse> {
  return apiJson<MotionTemplateInstantiateResponse>('/api/v1/motion/templates/instantiate', {
    method: 'POST',
    body: JSON.stringify(params),
  })
}

export async function exportMotionMp4Api(params: {
  frames: string[]
  fps: number
  audioAssetId?: string
  audioPlan?: Record<string, unknown>
  allowSyntheticAudioFixture?: boolean
  requireAudio?: boolean
  templateId?: string
  exportMode?: 'template_strict' | 'legacy_single_audio'
  title?: string
}): Promise<AssetItem> {
  return apiJson<AssetItem>('/api/v1/motion/export-mp4', {
    method: 'POST',
    body: JSON.stringify(params),
  })
}

export interface MotionCritiqueResult {
  status?: 'passed' | 'needs_repair' | 'repaired' | 'needs_review' | 'not_reviewed'
  passed: boolean
  technicalPass?: boolean
  score?: number
  dimensions?: MotionCritiqueDimensions
  summary: string
  issues: string[]
  structuredIssues?: MotionCritiqueIssue[]
  reviewLimitations?: string[]
  technicalReport?: MotionTechReport
  fixedHtml?: string
  model?: string
  routeMode?: string
}

export async function critiqueMotionApi(params: {
  currentHtml: string
  keyframes: string[]
  timestamps?: number[]
  prompt?: string
  spec?: MotionSpec | null
  aspectRatio?: string
  durationSec?: number
  language?: 'zh' | 'en'
  routeMode?: RouteMode
  providerId?: string
  channelId?: string
  model?: string
}): Promise<MotionCritiqueResult> {
  return apiJson<MotionCritiqueResult>('/api/v1/motion/critique', {
    method: 'POST',
    body: JSON.stringify(params),
  })
}

export interface MotionManualAuditCreateResponse {
  runId: string
  source: 'manual_audit'
  revisionId: string
  htmlSha256: string
  technicalReport: MotionTechReport
  samplingPlan: MotionSamplingPlan
  qualityLoop: MotionQualityLoopInfo
}

export async function createManualAuditRunApi(
  params: {
    currentHtml: string
    prompt?: string
    spec?: MotionSpec | null
    aspectRatio?: string
    durationSec?: number
    language?: 'zh' | 'en'
    mode?: MotionMode
    routeMode?: RouteMode
    providerId?: string
    channelId?: string
    model?: string
    visionEnabled?: boolean
  },
  signal?: AbortSignal,
): Promise<MotionManualAuditCreateResponse> {
  return apiJson<MotionManualAuditCreateResponse>('/api/v1/motion/runs/audit', {
    method: 'POST',
    body: JSON.stringify(params),
    signal,
  })
}

export async function critiqueMotionRunApi(
  runId: string,
  params: {
    revisionId: string
    htmlSha256?: string
    idempotencyKey?: string
    capture: MotionRenderCapturePayload
    critiqueRoute?: {
      routeMode?: RouteMode
      providerId?: string
      channelId?: string
      model?: string
      visionEnabled?: boolean
    }
  },
  signal?: AbortSignal,
): Promise<MotionRunCritiqueResponse> {
  return apiJson<MotionRunCritiqueResponse>(
    `/api/v1/motion/runs/${encodeURIComponent(runId)}/critique`,
    {
      method: 'POST',
      body: JSON.stringify(params),
      signal,
    },
  )
}

export async function repairMotionRunApi(
  runId: string,
  params: {
    parentRevisionId: string
    idempotencyKey?: string
  },
  signal?: AbortSignal,
): Promise<MotionRunRepairResponse> {
  return apiJson<MotionRunRepairResponse>(
    `/api/v1/motion/runs/${encodeURIComponent(runId)}/repair`,
    {
      method: 'POST',
      body: JSON.stringify(params),
      signal,
    },
  )
}

export async function finalizeMotionRunApi(
  runId: string,
  action: 'finalize' | 'accept_draft' | 'cancel' = 'finalize',
): Promise<MotionRunFinalizeResponse> {
  return apiJson<MotionRunFinalizeResponse>(
    `/api/v1/motion/runs/${encodeURIComponent(runId)}/finalize`,
    {
      method: 'POST',
      body: JSON.stringify({ action }),
    },
  )
}

export interface MotionCreativeConcept {
  candidateId: string
  title: string
  objective: string
  visualMetaphor: string
  differentiator: string
  subjectDesign: string
  composition?: string
  motionLanguage: string
  requiredEngines: string[]
  feasibility: {
    meetsUserConstraints: boolean
    respectsNegations: boolean
    enginesSupported: boolean
    budgetCompatible: boolean
    status: string
    notes?: string[]
  }
}

export interface MotionCreativeExploration {
  schemaVersion: string
  version: number
  status: string
  selectionMode: string
  candidates?: MotionCreativeConcept[]
  selectedCandidateId?: string
  selectionRationale?: string
}

export interface MotionCreativeBrief {
  schemaVersion: string
  version: number
  candidateId: string
  userOriginalPrompt: string
  userHardConstraints?: string[]
  objective: string
  coreConcept: string
  visualMetaphor?: string
  artDirection?: {
    visualGoal: string
    palette?: Array<{ role: string; hex: string; note?: string }>
    materials?: string
  }
  assetPlan?: {
    hasUserAssets: boolean
    hasUnmetNeeds: boolean
    pureTextViable: boolean
    items: Array<{
      id: string
      name: string
      category: string
      role: string
      feasibility: string
      fallbackStrategy: string
    }>
  }
  avoid?: string[]
}

export interface MotionStyleframeArtifact {
  spec: {
    styleframeId: string
    candidateId: string
    sceneId: string
    targetTimeSec: number
    aspectRatio: string
    width: number
    height: number
    visualSubject: string
    composition: string
    renderMethod: string
    usage: string
    feasibility: string
  }
  version: number
  htmlSha256: string
  renderStatus: string
  assetId?: string
  assetUrl?: string
  imageSha256?: string
  reviewStatus: string
  critique?: {
    evaluationStatus: string
    passed: boolean
    hasBlockingDefects?: boolean
    summary: string
  }
}

export interface MotionFrozenArtDirection {
  version: number
  frozenAt: string
  hash: string
  sourceCandidateId: string
  visualGoal: string
  palette?: Array<{ role: string; hex: string }>
  materials?: string
  degradedWithoutVisual?: boolean
  degradationReason?: string
}

export interface MotionDesignRunResponse {
  runId: string
  status: string
  designPhase: string
  nextAction: 'select_concept' | 'render_styleframes' | 'implement'
  exploration?: MotionCreativeExploration
  creativeBrief?: MotionCreativeBrief
  spec?: MotionSpec | null
  styleframes?: MotionStyleframeArtifact[]
  styleframePayloads?: Array<{
    styleframeId: string
    version: number
    htmlSha256: string
    renderStatus: string
    html?: string
    spec: MotionStyleframeArtifact['spec']
  }>
  frozenArtDirection?: MotionFrozenArtDirection
  designEvidenceAssetId?: string
  runReport?: Record<string, unknown>
}

export interface MotionStyleframeRenderResponse {
  runId: string
  styleframe: MotionStyleframeArtifact
  needsRevision: boolean
  revisedHtml?: string
  nextAction: 'render_styleframes' | 'implement'
  designPhase: string
  runReport?: Record<string, unknown>
}

export interface MotionImplementResponse {
  status: string
  runId: string
  revisionId: string
  htmlSha256: string
  specSha256?: string
  html: string
  spec?: MotionSpec | null
  skillRefs?: string[]
  technicalReport?: MotionTechReport
  mode: MotionMode
  durationSec: number
  aspectRatio: string
  model?: string
  routeMode?: string
  samplingPlan?: MotionSamplingPlan
  frozenArtDirection?: MotionFrozenArtDirection
  styleframeImagesAttached?: number
  designEvidenceAssetId?: string
  recipeId?: string
  modePolicy?: MotionModePolicy | null
  q7Report?: MotionResult['q7Report']
  assetManifest?: MotionAssetManifestEntry[] | null
  qualityLoop?: MotionQualityLoopInfo
  runReport?: MotionResult['runReport']
}

export async function createMotionDesignRunApi(
  params: {
    prompt: string
    stylePreset?: string
    aspectRatio?: string
    durationSec?: number
    logoUrl?: string
    language?: 'zh' | 'en'
    mode?: MotionMode
    entryMode?: MotionEntryMode
    recipeId?: string
    routeMode?: RouteMode
    providerId?: string
    channelId?: string
    model?: string
    enableCreativeDesign: boolean
    enableVisualReferences?: boolean
    enableQ5Primitives?: boolean
    enableNarrativeDirector?: boolean
    enableMotionSpecV2?: boolean
    enableLocalPatchEdit?: boolean
    enableQualityLoopV2?: boolean
    narrativeOverride?: MotionNarrativeOverride
    referenceIds?: string[]
    enableNativeStyleframe?: boolean
    enableMultimodalAssets?: boolean
    enableThreeHybrid?: boolean
    authorizeImageGeneration?: boolean
    maxImageCalls?: number
    imageRouteMode?: RouteMode
    imageProviderId?: string
    imageChannelId?: string
    imageModel?: string
    styleframeAssetId?: string
    strictStyleframeReuse?: boolean
    authorizedAssetIds?: string[]
    interactiveConceptSelect?: boolean
    idempotencyKey?: string
  },
  signal?: AbortSignal,
): Promise<MotionDesignRunResponse> {
  return apiJson<MotionDesignRunResponse>('/api/v1/motion/runs/design', {
    method: 'POST',
    body: JSON.stringify(params),
    signal,
  })
}

export async function selectMotionConceptApi(
  runId: string,
  params: { candidateId: string; idempotencyKey?: string },
  signal?: AbortSignal,
): Promise<MotionDesignRunResponse> {
  return apiJson<MotionDesignRunResponse>(
    `/api/v1/motion/runs/${encodeURIComponent(runId)}/select-concept`,
    {
      method: 'POST',
      body: JSON.stringify(params),
      signal,
    },
  )
}

export async function submitStyleframeRenderApi(
  runId: string,
  styleframeId: string,
  params: {
    version: number
    htmlSha256: string
    renderStatus: 'rendered' | 'blank_rejected' | 'render_failed'
    dataUrl?: string
    clientIsBlank?: boolean
    failureReason?: string
    idempotencyKey?: string
  },
  signal?: AbortSignal,
): Promise<MotionStyleframeRenderResponse> {
  return apiJson<MotionStyleframeRenderResponse>(
    `/api/v1/motion/runs/${encodeURIComponent(runId)}/styleframes/${encodeURIComponent(styleframeId)}/render`,
    {
      method: 'POST',
      body: JSON.stringify(params),
      signal,
    },
  )
}

export async function implementMotionRunApi(
  runId: string,
  params: { idempotencyKey?: string } = {},
  signal?: AbortSignal,
): Promise<MotionImplementResponse> {
  return apiJson<MotionImplementResponse>(
    `/api/v1/motion/runs/${encodeURIComponent(runId)}/implement`,
    {
      method: 'POST',
      body: JSON.stringify(params),
      signal,
    },
  )
}

export interface MotionIntegrityIssue {
  code: string
  severity: 'invalid_render' | 'blocking' | 'warning'
  timeRange?: number[]
  detail: string
  suggestion?: string
}

export interface MotionIntegrityReport {
  status: 'PASSED' | 'WARNING' | 'PIECE_INTEGRITY_FAILED' | 'INVALID_RENDER' | 'INSUFFICIENT_EVIDENCE'
  failureCategory: 'none' | 'render_environment' | 'runtime_defect' | 'piece_code_defect' | 'insufficient_evidence'
  passed: boolean
  invalidRender: boolean
  insufficientEvidence?: boolean
  issues?: MotionIntegrityIssue[]
  blankFrameCount: number
  maxConsecutiveBlankSec: number
  distinctVisualFrames: number
  totalSampledFrames: number
  actualTimelineDuration?: number
  declaredDurationSec: number
  summary: string
  technicalOnlyDisclaimer: string
}

export interface MotionIntegrityCheckResponse {
  status: MotionIntegrityReport['status']
  failureCategory: MotionIntegrityReport['failureCategory']
  passed: boolean
  invalidRender: boolean
  modelCalls: number
  integrityReport: MotionIntegrityReport
}

export function checkMotionIntegrityApi(
  req: {
    runId?: string
    revisionId?: string
    capture?: MotionRenderCapturePayload | null
    probeSnapshots?: Array<Record<string, unknown>>
    spec?: MotionSpec | null
    declaredDurationSec?: number
    runtimeLoaded?: boolean
    gsapLoaded?: boolean
    actualTimelineDuration?: number
    jsErrors?: string[]
  },
  signal?: AbortSignal,
) {
  return apiJson<MotionIntegrityCheckResponse>('/api/v1/motion/integrity-check', {
    method: 'POST',
    body: JSON.stringify(req),
    signal,
  })
}

export interface BlenderInstallProgress {
  status: 'idle' | 'downloading' | 'verifying' | 'extracting' | 'installed' | 'failed' | 'canceled' | string
  progressPct: number
  downloadedBytes: number
  totalBytes: number
  officialSha256?: string
  error?: string
}

export interface BlenderDeploymentInfo {
  mode: 'local_windows' | 'local_darwin' | 'local_linux' | 'docker_container' | 'remote_server' | string
  onlineInstallSupported: boolean
  adminGuidance: string
}

export interface BlenderOfficialInstallSpec {
  recommendedVersion: string
  license: string
  officialDownloadUrl: string
  officialReleaseBaseUrl: string
  expectedDownloadMb: number
  expectedDiskMb: number
  sha256VerificationRequired: boolean
  installScope: string
  autoDownloadAllowed: boolean
}

export interface BlenderExtensionStatus {
  id: string
  name: string
  installed: boolean
  available: boolean
  enabled: boolean
  hostAdminAuthorized: boolean
  executablePath?: string
  executableSha256?: string
  version?: string
  compatible: boolean
  managedInstall: boolean
  source: string
  reason?: string
  trustBoundary: string
  deployment: BlenderDeploymentInfo
  installProgress: BlenderInstallProgress
  officialInstallSpec: BlenderOfficialInstallSpec
}

export async function getBlenderExtensionApi(): Promise<BlenderExtensionStatus> {
  return apiJson<BlenderExtensionStatus>('/api/v1/extensions/blender')
}

export async function detectBlenderExtensionApi(
  executablePath?: string,
): Promise<BlenderExtensionStatus> {
  return apiJson<BlenderExtensionStatus>('/api/v1/extensions/blender/detect', {
    method: 'POST',
    body: JSON.stringify(executablePath ? { executablePath } : {}),
  })
}

export async function configureBlenderExtensionApi(params: {
  enabled?: boolean
  executablePath?: string
}): Promise<BlenderExtensionStatus> {
  return apiJson<BlenderExtensionStatus>('/api/v1/extensions/blender/config', {
    method: 'PUT',
    body: JSON.stringify(params),
  })
}

export async function startBlenderInstallApi(
  confirmed: boolean,
): Promise<{ installProgress: BlenderInstallProgress; status: BlenderExtensionStatus }> {
  return apiJson('/api/v1/extensions/blender/install', {
    method: 'POST',
    body: JSON.stringify({ confirmed }),
  })
}

export async function cancelBlenderInstallApi(): Promise<{
  installProgress: BlenderInstallProgress
}> {
  return apiJson('/api/v1/extensions/blender/install/cancel', {
    method: 'POST',
  })
}

export async function uninstallManagedBlenderApi(): Promise<BlenderExtensionStatus> {
  return apiJson<BlenderExtensionStatus>('/api/v1/extensions/blender/install', {
    method: 'DELETE',
  })
}

export function previewEndpointUrl(
  baseUrl: string,
  mode: URLMode,
  protocolType: string = 'openai.chat',
): string {
  const trimmed = baseUrl.trim()
  if (!trimmed) return ''
  try {
    const u = new URL(trimmed)
    if (mode === 'custom') return u.toString()
    const basePath = u.pathname.replace(/\/+$/, '')
    let full = '/v1/chat/completions'
    let rel = '/chat/completions'
    if (protocolType === 'openai.responses') {
      full = '/v1/responses'
      rel = '/responses'
    } else if (protocolType === 'openai.images.generate') {
      full = '/v1/images/generations'
      rel = '/images/generations'
    } else if (protocolType === 'openai.audio.speech') {
      full = '/v1/audio/speech'
      rel = '/audio/speech'
    } else if (protocolType === 'openai.videos') {
      full = '/v1/videos'
      rel = '/videos'
    } else if (protocolType === 'anthropic.messages') {
      full = '/v1/messages'
      rel = '/messages'
    } else if (protocolType === 'gemini.generate') {
      full = '/v1beta/models/{model}:streamGenerateContent?alt=sse'
      rel = '/models/{model}:streamGenerateContent?alt=sse'
    } else if (protocolType === 'fal.queue') {
      full = '/{model}'
      rel = '/{model}'
    }
    const suffix = mode === 'prefix' ? rel : full
    const [pathPart, queryPart] = suffix.split('?')
    u.pathname = basePath ? `${basePath}${pathPart}` : pathPart
    if (queryPart) u.search = `?${queryPart}`
    return u.toString()
  } catch {
    return 'Invalid URL'
  }
}
