import { useEffect, useRef, useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import {
  ArrowRight,
  ArrowUp,
  Check,
  ChevronDown,
  Cpu,
  Download,
  Film,
  Grid2x2,
  Image as ImageIcon,
  ImageUp,
  Layers,
  Loader2,
  Maximize2,
  MessageSquareText,
  Mic,
  Plus,
  Ratio,
  RefreshCw,
  Search,
  SlidersHorizontal,
  Sparkles,
  Trash2,
  Type,
  Wand2,
  X,
} from 'lucide-react'
import {
  agentPlanWorkflowApi,
  createProject,
  fetchProviderModels,
  getProject,
  listAssets,
  runAudioNodeApi,
  runImageNodeApi,
  streamTextNode,
  submitVideoNodeApi,
  uploadAsset,
  type AgentWorkflowPlan,
  type AssetItem,
  type Project,
  type Provider,
  type RegisteredModel,
  type RouteMode,
  type TaskItem,
} from '../../api/client'
import { useI18nStore, useT } from '../../i18n'
import { DirectorModal } from '../director/DirectorModal'
import { useCanvasStore } from '../canvas/store'
import {
  buildDemoAudioBlobUrl,
  buildDemoImageDataUrl,
  buildDemoTextOutput,
} from '../canvas/demo'
import {
  BUILTIN_AGENT_SKILLS,
  inferAgentAction,
  loadCustomSkills,
  saveCustomSkills,
  type AgentSkill,
} from '../agent/agentSkills'
import { buildDemoAgentPlan } from '../agent/planUtils'
import {
  filterModelsByModality,
  type ModelModality,
} from '../models/modalityFilter'

type StudioModality = 'agent' | 'image' | 'video' | 'text' | 'audio'
type PopoverKey =
  | 'mode'
  | 'model'
  | 'ratio'
  | 'count'
  | 'bg'
  | 'voice'
  | 'agentPrefs'
  | 'agentSkills'
  | null

interface StudioTurn {
  id: string
  modality: 'image' | 'video' | 'text' | 'audio' | 'plan'
  prompt: string
  agentNote?: string
  skillName?: string
  plan?: AgentWorkflowPlan
  model: string
  providerId?: string
  status: 'running' | 'streaming' | 'polling' | 'done' | 'error'
  progress?: number
  text?: string
  assetId?: string
  assetUrl?: string
  images?: { id?: string; url: string }[]
  taskId?: string
  error?: string
  missingModelModality?: 'image' | 'video'
  voice?: string
  refAssets?: AssetItem[]
}

interface QuickStudioProps {
  projectId: string | null
  projects: Project[]
  providers: Provider[]
  models: RegisteredModel[]
  tasks: TaskItem[]
  onOpenProviders: () => void
  onOpenModels: () => void
  onOpenAgent: (initialGoal: string, refAsset: AssetItem | null) => void
  onBuildPlanOnCanvas: (
    plan: AgentWorkflowPlan,
    refAsset: AssetItem | null,
    autoRun: boolean,
  ) => void
  onSwitchProjectAndOpenCanvas: (project: Project) => void
  onGoCanvas: () => void
}

const ASPECT_RATIOS: {
  value: string
  label: string
  sizeForImage: string
  boxClass: string
}[] = [
  { value: '', label: 'smart', sizeForImage: '', boxClass: 'h-3.5 w-3.5 rounded-full' },
  { value: '1:1', label: '1:1', sizeForImage: '1024x1024', boxClass: 'h-3.5 w-3.5 rounded-[2px]' },
  { value: '3:4', label: '3:4', sizeForImage: '1024x1536', boxClass: 'h-4 w-3 rounded-[2px]' },
  { value: '16:9', label: '16:9', sizeForImage: '1792x1024', boxClass: 'h-2.5 w-4 rounded-[2px]' },
  { value: '4:3', label: '4:3', sizeForImage: '1536x1024', boxClass: 'h-3 w-4 rounded-[2px]' },
  { value: '9:16', label: '9:16', sizeForImage: '1024x1792', boxClass: 'h-4 w-2.5 rounded-[2px]' },
  { value: '2:3', label: '2:3', sizeForImage: '1024x1536', boxClass: 'h-4 w-2.5 rounded-[2px]' },
  { value: '3:2', label: '3:2', sizeForImage: '1536x1024', boxClass: 'h-2.5 w-4 rounded-[2px]' },
  { value: '21:9', label: '21:9', sizeForImage: '1792x1024', boxClass: 'h-2 w-4.5 rounded-[2px]' },
]

const IMAGE_QUALITIES = [
  { value: '', label: '1K' },
  { value: 'high', label: '2K' },
  { value: 'hd', label: '4K' },
]

const VIDEO_RESOLUTIONS = ['720p', '1080p', '4k'] as const
const VIDEO_DURATIONS = [5, 10] as const

const AUDIO_VOICES = [
  { value: 'alloy', labelKey: 'voice.alloy' as const },
  { value: 'echo', labelKey: 'voice.echo' as const },
  { value: 'fable', labelKey: 'voice.fable' as const },
  { value: 'onyx', labelKey: 'voice.onyx' as const },
  { value: 'nova', labelKey: 'voice.nova' as const },
  { value: 'shimmer', labelKey: 'voice.shimmer' as const },
]

export function QuickStudio({
  projectId,
  projects,
  providers,
  models,
  tasks,
  onOpenProviders,
  onOpenModels,
  onBuildPlanOnCanvas,
  onSwitchProjectAndOpenCanvas,
  onGoCanvas,
}: QuickStudioProps) {
  const t = useT()
  const locale = useI18nStore((s) => s.locale)
  const queryClient = useQueryClient()
  const openLightbox = useCanvasStore((s) => s.openLightbox)
  const addAssetNode = useCanvasStore((s) => s.addAssetNode)
  const importStudioResultToCanvas = useCanvasStore(
    (s) => s.importStudioResultToCanvas,
  )

  const [modality, setModality] = useState<StudioModality>('image')
  const [prompt, setPrompt] = useState('')
  const [refAssets, setRefAssets] = useState<AssetItem[]>([])
  const [refUploading, setRefUploading] = useState(false)

  const [routeMode, setRouteMode] = useState<RouteMode>('manual')
  const [providerId, setProviderId] = useState('')
  const [modelId, setModelId] = useState('')
  const [aspectRatio, setAspectRatio] = useState('')
  const [imageQuality, setImageQuality] = useState('')
  const [imageCount, setImageCount] = useState(1)
  const [imageBg, setImageBg] = useState<'auto' | 'opaque' | 'transparent'>('auto')
  const [videoRes, setVideoRes] = useState<string>('720p')
  const [videoDuration, setVideoDuration] = useState<number>(5)
  const [audioVoice, setAudioVoice] = useState('nova')

  // Agent Mode Preferences & Skills state
  const [agentPrefsAuto, setAgentPrefsAuto] = useState(true)
  const [agentPrefsTab, setAgentPrefsTab] = useState<'image' | 'video'>('image')
  const [agentImageRegId, setAgentImageRegId] = useState('')
  const [agentVideoRegId, setAgentVideoRegId] = useState('')
  const [agentImageModel, setAgentImageModel] = useState('')
  const [agentVideoModel, setAgentVideoModel] = useState('')
  const [agentImageProviderId, setAgentImageProviderId] = useState('')
  const [agentVideoProviderId, setAgentVideoProviderId] = useState('')
  const [showCustomAgentModel, setShowCustomAgentModel] = useState(false)
  const [fetchedModelsByProvider, setFetchedModelsByProvider] = useState<
    Record<string, string[]>
  >({})
  const [fetchingModelsFor, setFetchingModelsFor] = useState<string | null>(null)
  const [fetchModelsErr, setFetchModelsErr] = useState<string | null>(null)
  const [showAllUpstreamModels, setShowAllUpstreamModels] = useState(false)
  const [selectedSkillId, setSelectedSkillId] = useState<string | null>(null)
  const [skillSearch, setSkillSearch] = useState('')
  const [customSkills, setCustomSkills] = useState<AgentSkill[]>(() => loadCustomSkills())
  const [creatingSkill, setCreatingSkill] = useState(false)
  const [newSkillName, setNewSkillName] = useState('')
  const [newSkillPrefix, setNewSkillPrefix] = useState('')

  const allSkills = [...BUILTIN_AGENT_SKILLS, ...customSkills]
  const activeSkill = allSkills.find((s) => s.id === selectedSkillId) ?? null
  const filteredSkills = skillSearch.trim()
    ? allSkills.filter((s) => {
        const q = skillSearch.trim().toLowerCase()
        return (
          s.nameZh.toLowerCase().includes(q) ||
          s.nameEn.toLowerCase().includes(q) ||
          s.descZh.toLowerCase().includes(q) ||
          s.descEn.toLowerCase().includes(q)
        )
      })
    : allSkills

  const [openPopover, setOpenPopover] = useState<PopoverKey>(null)
  const [feed, setFeed] = useState<StudioTurn[]>([])
  const [galleryTab, setGalleryTab] = useState<'examples' | 'creations' | 'canvases'>('examples')
  const [directorModal, setDirectorModal] = useState<{
    open: boolean
    tab: 'clarify' | 'refine'
  }>({ open: false, tab: 'clarify' })
  const [askFirst, setAskFirst] = useState<boolean>(() => {
    if (typeof window === 'undefined') return false
    return window.localStorage.getItem('canvloom.studio.askFirst') === '1'
  })
  const [creatingCanvas, setCreatingCanvas] = useState(false)

  const refInputRef = useRef<HTMLInputElement>(null)
  const composerRef = useRef<HTMLDivElement>(null)
  const feedEndRef = useRef<HTMLDivElement>(null)

  const assetsQuery = useQuery({
    queryKey: ['assets'],
    queryFn: listAssets,
  })

  const enabledProviders = providers.filter((p) => p.enabled)
  const activeProvider =
    enabledProviders.find((p) => p.id === providerId) ?? enabledProviders[0]

  const modalityModels = models
    .filter((m) => m.enabled && m.modality === (modality === 'agent' ? 'text' : modality))
    .sort((a, b) => a.priority - b.priority)

  const imageRegisteredModels = models
    .filter((m) => m.enabled && m.modality === 'image')
    .sort((a, b) => a.priority - b.priority)

  const videoRegisteredModels = models
    .filter((m) => m.enabled && m.modality === 'video')
    .sort((a, b) => a.priority - b.priority)

  const handleFetchUpstreamModels = async (targetProviderId?: string) => {
    const pid = targetProviderId || activeProvider?.id
    if (!pid) return
    setFetchingModelsFor(pid)
    setFetchModelsErr(null)
    try {
      const res = await fetchProviderModels(pid)
      setFetchedModelsByProvider((prev) => ({
        ...prev,
        [pid]: res.models ?? [],
      }))
    } catch (err) {
      setFetchModelsErr((err as Error).message)
    } finally {
      setFetchingModelsFor(null)
    }
  }

  const resolveAgentExecTarget = (targetModality: 'image' | 'video') => {
    const regList =
      targetModality === 'image' ? imageRegisteredModels : videoRegisteredModels
    const selectedRegId =
      targetModality === 'image' ? agentImageRegId : agentVideoRegId
    const customModel = (
      targetModality === 'image' ? agentImageModel : agentVideoModel
    ).trim()
    const customProvId =
      targetModality === 'image' ? agentImageProviderId : agentVideoProviderId

    if (!agentPrefsAuto) {
      if (selectedRegId) {
        const reg = regList.find((m) => m.id === selectedRegId)
        if (reg) {
          return {
            routeMode: 'manual' as RouteMode,
            providerId: reg.providerId,
            channelId: reg.channelId,
            model: reg.providerModelId,
            displayLabel: reg.displayName || reg.providerModelId,
            isConfigured: true,
          }
        }
      }
      if (customModel) {
        const protoSet =
          targetModality === 'image'
            ? ['openai.images.generate', 'fal.queue']
            : ['openai.videos', 'fal.queue']
        const chosenProvider =
          enabledProviders.find((p) => p.id === customProvId) ??
          enabledProviders.find((p) =>
            p.channels.some((ch) => protoSet.includes(ch.protocolType) && ch.enabled),
          ) ??
          activeProvider
        const chosenChannel = chosenProvider?.channels.find(
          (ch) => protoSet.includes(ch.protocolType) && ch.enabled,
        )
        return {
          routeMode: 'manual' as RouteMode,
          providerId: chosenProvider?.id,
          channelId: chosenChannel?.id,
          model: customModel,
          displayLabel: customModel,
          isConfigured: Boolean(chosenProvider),
        }
      }
    }

    if (regList.length > 0) {
      return {
        routeMode: 'auto' as RouteMode,
        providerId: undefined,
        channelId: undefined,
        model: '',
        displayLabel: `AUTO · ${regList[0].displayName || regList[0].providerModelId}`,
        isConfigured: true,
      }
    }

    return {
      routeMode: 'auto' as RouteMode,
      providerId: undefined,
      channelId: undefined,
      model: '',
      displayLabel: '',
      isConfigured: false,
    }
  }

  const toggleAskFirst = () => {
    setAskFirst((prev) => {
      const next = !prev
      window.localStorage.setItem('canvloom.studio.askFirst', next ? '1' : '0')
      return next
    })
  }

  // Close popovers on outside click or Escape
  useEffect(() => {
    if (!openPopover) return
    const handleDown = (e: MouseEvent) => {
      if (composerRef.current && !composerRef.current.contains(e.target as Node)) {
        setOpenPopover(null)
      }
    }
    const handleKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpenPopover(null)
    }
    window.addEventListener('mousedown', handleDown)
    window.addEventListener('keydown', handleKey)
    return () => {
      window.removeEventListener('mousedown', handleDown)
      window.removeEventListener('keydown', handleKey)
    }
  }, [openPopover])

  // Sync async video tasks into feed turns
  useEffect(() => {
    setFeed((prev) =>
      prev.map((turn) => {
        if (!turn.taskId) return turn
        const matched = tasks.find((tk) => tk.id === turn.taskId)
        if (!matched) return turn
        if (matched.status === 'succeeded') {
          return {
            ...turn,
            status: 'done',
            progress: 100,
            assetId: matched.outputAssetId,
            assetUrl: matched.outputAssetUrl,
          }
        }
        if (matched.status === 'failed' || matched.status === 'canceled') {
          return {
            ...turn,
            status: 'error',
            error: matched.errorMessage || matched.status,
          }
        }
        return {
          ...turn,
          status: 'polling',
          progress: matched.progress,
        }
      }),
    )
  }, [tasks])

  // Ctrl+V clipboard image paste into multi-reference tray
  useEffect(() => {
    const handlePaste = async (e: ClipboardEvent) => {
      if (modality === 'audio') return
      const items = e.clipboardData?.items
      if (!items) return
      for (const item of Array.from(items)) {
        if (item.type.startsWith('image/')) {
          const file = item.getAsFile()
          if (!file) continue
          e.preventDefault()
          await handleUploadRefs([file])
          break
        }
      }
    }
    window.addEventListener('paste', handlePaste)
    return () => window.removeEventListener('paste', handlePaste)
  }, [modality, refAssets.length])

  const handleUploadRefs = async (files: File[]) => {
    const remaining = 12 - refAssets.length
    if (remaining <= 0) return
    const allowed = files
      .filter((f) =>
        modality === 'video'
          ? f.type.startsWith('image/') ||
            f.type.startsWith('video/') ||
            f.type.startsWith('audio/')
          : f.type.startsWith('image/'),
      )
      .slice(0, remaining)
    if (allowed.length === 0) return

    setRefUploading(true)
    try {
      const uploaded: AssetItem[] = []
      for (const f of allowed) {
        const asset = await uploadAsset(f)
        uploaded.push(asset)
      }
      setRefAssets((prev) => [...prev, ...uploaded].slice(0, 12))
      void queryClient.invalidateQueries({ queryKey: ['assets'] })
    } finally {
      setRefUploading(false)
    }
  }

  // Compute human-readable @tag for each attached reference asset (@图片1, @视频1, @音频1)
  const taggedRefs = (() => {
    let imgIdx = 0
    let vidIdx = 0
    let audIdx = 0
    return refAssets.map((a) => {
      if (a.mimeType.startsWith('video/')) {
        vidIdx += 1
        return { asset: a, tag: `@${t('studio.refVidPrefix')}${vidIdx}`, kind: 'video' as const }
      }
      if (a.mimeType.startsWith('audio/')) {
        audIdx += 1
        return { asset: a, tag: `@${t('studio.refAudPrefix')}${audIdx}`, kind: 'audio' as const }
      }
      imgIdx += 1
      return { asset: a, tag: `@${t('studio.refImgPrefix')}${imgIdx}`, kind: 'image' as const }
    })
  })()

  const isBusy = feed.some(
    (turn) =>
      turn.status === 'running' ||
      turn.status === 'streaming' ||
      turn.status === 'polling',
  )

  const appendTurn = (turn: StudioTurn) => {
    setFeed((prev) => [...prev, turn])
    window.requestAnimationFrame(() => {
      feedEndRef.current?.scrollIntoView({ behavior: 'smooth' })
    })
  }

  const updateTurn = (id: string, patch: Partial<StudioTurn>) => {
    setFeed((prev) => prev.map((x) => (x.id === id ? { ...x, ...patch } : x)))
  }

  const runAgentInChat = async (trimmed: string, forceDemo = false) => {
    const action = inferAgentAction(trimmed, activeSkill, agentPrefsTab)
    const skillLabel = activeSkill
      ? locale === 'zh'
        ? activeSkill.nameZh
        : activeSkill.nameEn
      : undefined
    const prefix = activeSkill
      ? locale === 'zh'
        ? activeSkill.promptPrefixZh
        : activeSkill.promptPrefixEn
      : ''
    const enhancedPrompt = prefix ? `${prefix}${trimmed}` : trimmed
    const snapshotRefs = [...refAssets]
    const id = `studio-agent-${Date.now()}`

    // Multi-shot workflow plan rendered inline in chat
    if (action === 'workflow_plan') {
      appendTurn({
        id,
        modality: 'plan',
        prompt: trimmed,
        skillName: skillLabel,
        agentNote: t('studio.agentWorkflowNote'),
        model: modelId.trim() || 'demo-agent',
        status: 'running',
        refAssets: snapshotRefs,
      })
      if (forceDemo || (routeMode === 'manual' && !activeProvider)) {
        await new Promise((r) => window.setTimeout(r, 450))
        const demoPlan = buildDemoAgentPlan({
          goal: trimmed,
          language: locale,
          shotCount: activeSkill?.defaultShots ?? 3,
          includeVideo: activeSkill?.includeVideo ?? true,
          includeAudio: activeSkill?.includeAudio ?? true,
          aspectRatio: aspectRatio || '16:9',
        })
        updateTurn(id, { status: 'done', plan: demoPlan, model: 'demo-agent' })
        return
      }
      try {
        const channel = activeProvider?.channels.find(
          (ch) =>
            (ch.protocolType === 'openai.chat' ||
              ch.protocolType === 'openai.responses' ||
              ch.protocolType === 'anthropic.messages' ||
              ch.protocolType === 'gemini.generate') &&
            ch.enabled,
        )
        const plan = await agentPlanWorkflowApi({
          goal: trimmed,
          language: locale,
          shotCount: activeSkill?.defaultShots ?? 3,
          includeVideo: activeSkill?.includeVideo ?? true,
          includeAudio: activeSkill?.includeAudio ?? true,
          aspectRatio: aspectRatio || '16:9',
          routeMode,
          providerId: activeProvider?.id,
          channelId: channel?.id,
          model: modelId.trim(),
        })
        updateTurn(id, { status: 'done', plan, model: plan.model || modelId.trim() })
      } catch (err) {
        updateTurn(id, { status: 'error', error: (err as Error).message })
      }
      return
    }

    // Direct in-chat single-shot / batch creation (NO forced jump to Canvas!)
    const sleep = (ms: number) =>
      new Promise<void>((resolve) => window.setTimeout(resolve, ms))
    const useDemo = forceDemo || (routeMode === 'manual' && !activeProvider)
    const activeProjectId = projectId || projects[0]?.id

    if (action === 'vision_text') {
      if (useDemo || !activeProjectId) {
        const full = buildDemoTextOutput(skillLabel || t('studio.modeText'), enhancedPrompt)
        appendTurn({
          id,
          modality: 'text',
          prompt: trimmed,
          skillName: skillLabel,
          agentNote: t('studio.agentThinkingNote'),
          model: 'demo-llm',
          status: 'streaming',
          text: '',
          refAssets: snapshotRefs,
        })
        let acc = ''
        for (let i = 0; i < full.length; i += 6) {
          acc += full.slice(i, i + 6)
          updateTurn(id, { text: acc })
          await sleep(20)
        }
        updateTurn(id, { text: full, status: 'done' })
        return
      }
      const channel = activeProvider?.channels.find(
        (ch) =>
          (ch.protocolType === 'openai.chat' ||
            ch.protocolType === 'openai.responses' ||
            ch.protocolType === 'anthropic.messages' ||
            ch.protocolType === 'gemini.generate') &&
          ch.enabled,
      )
      appendTurn({
        id,
        modality: 'text',
        prompt: trimmed,
        skillName: skillLabel,
        agentNote: t('studio.agentThinkingNote'),
        model: modelId.trim() || modalityModels[0]?.providerModelId || '',
        providerId: activeProvider?.id,
        status: 'streaming',
        text: '',
        refAssets: snapshotRefs,
      })
      let acc = ''
      try {
        await streamTextNode({
          projectId: activeProjectId,
          nodeId: id,
          routeMode,
          providerId: activeProvider?.id,
          channelId: channel?.id,
          model: modelId.trim(),
          prompt: enhancedPrompt,
          inputAssetIds: snapshotRefs.filter((a) => a.mimeType.startsWith('image/')).map((a) => a.id),
          onDelta: (d) => {
            acc += d
            updateTurn(id, { text: acc, status: 'streaming' })
          },
          onDone: (p) => updateTurn(id, { text: p.text || acc, status: 'done' }),
          onError: (msg) => updateTurn(id, { status: 'error', error: msg }),
        })
      } catch (err) {
        updateTurn(id, { status: 'error', error: (err as Error).message })
      }
      return
    }

    if (action === 'single_video') {
      if (useDemo || !activeProjectId) {
        appendTurn({
          id,
          modality: 'video',
          prompt: trimmed,
          skillName: skillLabel,
          agentNote: t('studio.agentThinkingNote'),
          model: agentVideoModel || 'demo-video',
          status: 'polling',
          progress: 14,
          refAssets: snapshotRefs,
        })
        for (const pct of [42, 76, 100]) {
          await sleep(280)
          updateTurn(id, { progress: pct })
        }
        updateTurn(id, {
          status: 'done',
          assetUrl: buildDemoImageDataUrl(skillLabel || t('studio.modeVideo'), enhancedPrompt),
        })
        return
      }
      const execTarget = resolveAgentExecTarget('video')
      if (!execTarget.isConfigured) {
        appendTurn({
          id,
          modality: 'video',
          prompt: trimmed,
          skillName: skillLabel,
          model: '',
          status: 'error',
          error: t('studio.agentMissingVideoModel'),
          missingModelModality: 'video',
          refAssets: snapshotRefs,
        })
        return
      }
      const imgIds = snapshotRefs.filter((a) => a.mimeType.startsWith('image/')).map((a) => a.id)
      appendTurn({
        id,
        modality: 'video',
        prompt: trimmed,
        skillName: skillLabel,
        agentNote: t('studio.agentThinkingNote'),
        model: execTarget.displayLabel,
        providerId: execTarget.providerId,
        status: 'polling',
        progress: 5,
        refAssets: snapshotRefs,
      })
      try {
        const task = await submitVideoNodeApi({
          projectId: activeProjectId,
          nodeId: id,
          routeMode: execTarget.routeMode,
          providerId: execTarget.providerId,
          channelId: execTarget.channelId,
          model: execTarget.model,
          prompt: enhancedPrompt,
          aspectRatio: aspectRatio || undefined,
          durationSec: videoDuration,
          resolution: videoRes,
          inputAssetId: imgIds[0],
          referenceAssetIds: snapshotRefs.length > 0 ? snapshotRefs.map((a) => a.id) : undefined,
        })
        updateTurn(id, { taskId: task.id, progress: task.progress })
        void queryClient.invalidateQueries({ queryKey: ['tasks'] })
      } catch (err) {
        updateTurn(id, { status: 'error', error: (err as Error).message })
      }
      return
    }

    // single_image or batch_image (e.g. 海报设计 / 电商套图) — directly in chat!
    const count = action === 'batch_image' ? 4 : imageCount
    if (useDemo || !activeProjectId) {
      appendTurn({
        id,
        modality: 'image',
        prompt: trimmed,
        skillName: skillLabel,
        agentNote: t('studio.agentThinkingNote'),
        model: agentImageModel || 'demo-image',
        status: 'running',
        refAssets: snapshotRefs,
      })
      await sleep(650)
      const imgs = Array.from({ length: count }, (_, idx) => ({
        url: buildDemoImageDataUrl(
          count > 1 ? `${skillLabel || t('studio.modeImage')} #${idx + 1}` : (skillLabel || t('studio.modeImage')),
          enhancedPrompt,
        ),
      }))
      updateTurn(id, { status: 'done', assetUrl: imgs[0].url, images: imgs })
      return
    }

    const execTarget = resolveAgentExecTarget('image')
    if (!execTarget.isConfigured) {
      appendTurn({
        id,
        modality: 'image',
        prompt: trimmed,
        skillName: skillLabel,
        model: '',
        status: 'error',
        error: t('studio.agentMissingImageModel'),
        missingModelModality: 'image',
        refAssets: snapshotRefs,
      })
      return
    }
    const matchedSize = ASPECT_RATIOS.find((r) => r.value === aspectRatio)?.sizeForImage ?? ''
    appendTurn({
      id,
      modality: 'image',
      prompt: trimmed,
      skillName: skillLabel,
      agentNote: t('studio.agentThinkingNote'),
      model: execTarget.displayLabel,
      providerId: execTarget.providerId,
      status: 'running',
      refAssets: snapshotRefs,
    })
    try {
      const res = await runImageNodeApi({
        projectId: activeProjectId,
        nodeId: id,
        routeMode: execTarget.routeMode,
        providerId: execTarget.providerId,
        channelId: execTarget.channelId,
        model: execTarget.model,
        prompt: enhancedPrompt,
        size: matchedSize || undefined,
        count,
        inputAssetIds: snapshotRefs.filter((a) => a.mimeType.startsWith('image/')).map((a) => a.id),
      })
      const allAssets = res.assets && res.assets.length > 0 ? res.assets : [res.asset]
      updateTurn(id, {
        status: 'done',
        assetId: res.asset.id,
        assetUrl: res.asset.url,
        images: allAssets.map((a) => ({ id: a.id, url: a.url })),
      })
      void queryClient.invalidateQueries({ queryKey: ['assets'] })
    } catch (err) {
      updateTurn(id, { status: 'error', error: (err as Error).message })
    }
  }

  const handleDemoRun = async () => {
    if (isBusy) return
    setOpenPopover(null)
    if (modality === 'agent') {
      void runAgentInChat(prompt.trim() || t('studio.chipProductPrompt'), true)
      return
    }

    const sleep = (ms: number) =>
      new Promise<void>((resolve) => window.setTimeout(resolve, ms))
    const trimmed = prompt.trim() || t('studio.chipProductPrompt')
    const id = `studio-demo-${Date.now()}`
    const snapshotRefs = [...refAssets]

    if (modality === 'text') {
      const full = buildDemoTextOutput(t('studio.modeText'), trimmed)
      appendTurn({
        id,
        modality: 'text',
        prompt: trimmed,
        model: 'demo-llm',
        status: 'streaming',
        text: '',
        refAssets: snapshotRefs,
      })
      let acc = ''
      for (let i = 0; i < full.length; i += 6) {
        acc += full.slice(i, i + 6)
        updateTurn(id, { text: acc })
        await sleep(22)
      }
      updateTurn(id, { text: full, status: 'done' })
      return
    }

    if (modality === 'image') {
      appendTurn({
        id,
        modality: 'image',
        prompt: trimmed,
        model: 'demo-image',
        status: 'running',
        refAssets: snapshotRefs,
      })
      await sleep(700)
      const count = Math.max(1, Math.min(4, imageCount))
      const imgs = Array.from({ length: count }, (_, idx) => ({
        url: buildDemoImageDataUrl(
          count > 1 ? `${t('studio.modeImage')} #${idx + 1}` : t('studio.modeImage'),
          trimmed,
        ),
      }))
      updateTurn(id, {
        status: 'done',
        assetUrl: imgs[0].url,
        images: imgs,
      })
      return
    }

    if (modality === 'audio') {
      appendTurn({
        id,
        modality: 'audio',
        prompt: trimmed,
        model: 'demo-tts',
        voice: audioVoice,
        status: 'running',
      })
      await sleep(600)
      updateTurn(id, { status: 'done', assetUrl: buildDemoAudioBlobUrl() })
      return
    }

    // Video demo
    appendTurn({
      id,
      modality: 'video',
      prompt: trimmed,
      model: 'demo-video',
      status: 'polling',
      progress: 12,
      refAssets: snapshotRefs,
    })
    for (const pct of [38, 72, 95, 100]) {
      await sleep(300)
      updateTurn(id, { progress: pct })
    }
    updateTurn(id, {
      status: 'done',
      assetUrl: buildDemoImageDataUrl(t('studio.modeVideo'), trimmed),
    })
  }

  const handleGenerate = async (overridePrompt?: string, bypassAskFirst = false) => {
    if (isBusy) return
    setOpenPopover(null)
    const trimmed = (overridePrompt ?? prompt).trim()
    if (!trimmed) return

    if (modality === 'agent') {
      void runAgentInChat(trimmed, false)
      return
    }

    if (
      askFirst &&
      !bypassAskFirst &&
      (modality === 'image' || modality === 'video')
    ) {
      setDirectorModal({ open: true, tab: 'clarify' })
      return
    }

    if (routeMode === 'manual' && !activeProvider) {
      void handleDemoRun()
      return
    }

    const activeProjectId = projectId || projects[0]?.id
    if (!activeProjectId) return

    const id = `studio-${modality}-${Date.now()}`
    const snapshotRefs = [...refAssets]
    const imageRefIds = snapshotRefs
      .filter((a) => a.mimeType.startsWith('image/'))
      .map((a) => a.id)

    if (modality === 'text') {
      const channel = activeProvider?.channels.find(
        (ch) =>
          (ch.protocolType === 'openai.chat' ||
            ch.protocolType === 'openai.responses' ||
            ch.protocolType === 'anthropic.messages' ||
            ch.protocolType === 'gemini.generate') &&
          ch.enabled,
      )
      appendTurn({
        id,
        modality: 'text',
        prompt: trimmed,
        model: modelId.trim() || modalityModels[0]?.providerModelId || '',
        providerId: activeProvider?.id,
        status: 'streaming',
        text: '',
        refAssets: snapshotRefs,
      })
      let acc = ''
      try {
        await streamTextNode({
          projectId: activeProjectId,
          nodeId: id,
          routeMode,
          providerId: activeProvider?.id,
          channelId: channel?.id,
          model: modelId.trim(),
          prompt: trimmed,
          inputAssetIds: imageRefIds,
          onDelta: (delta) => {
            acc += delta
            updateTurn(id, { text: acc, status: 'streaming' })
          },
          onDone: (payload) => {
            updateTurn(id, { text: payload.text || acc, status: 'done' })
          },
          onError: (message) => {
            updateTurn(id, { status: 'error', error: message })
          },
        })
      } catch (err) {
        updateTurn(id, { status: 'error', error: (err as Error).message })
      }
      return
    }

    if (modality === 'image') {
      const channel = activeProvider?.channels.find(
        (ch) =>
          (ch.protocolType === 'openai.images.generate' ||
            ch.protocolType === 'fal.queue') &&
          ch.enabled,
      )
      const matchedSize =
        ASPECT_RATIOS.find((r) => r.value === aspectRatio)?.sizeForImage ?? ''
      appendTurn({
        id,
        modality: 'image',
        prompt: trimmed,
        model: modelId.trim() || modalityModels[0]?.providerModelId || '',
        providerId: activeProvider?.id,
        status: 'running',
        refAssets: snapshotRefs,
      })
      try {
        const res = await runImageNodeApi({
          projectId: activeProjectId,
          nodeId: id,
          routeMode,
          providerId: activeProvider?.id,
          channelId: channel?.id,
          model: modelId.trim(),
          prompt: trimmed,
          size: matchedSize || undefined,
          quality: imageQuality || undefined,
          count: imageCount,
          background: imageBg !== 'auto' ? imageBg : undefined,
          inputAssetIds: imageRefIds,
        })
        const allAssets = res.assets && res.assets.length > 0 ? res.assets : [res.asset]
        updateTurn(id, {
          status: 'done',
          assetId: res.asset.id,
          assetUrl: res.asset.url,
          images: allAssets.map((a) => ({ id: a.id, url: a.url })),
        })
        void queryClient.invalidateQueries({ queryKey: ['assets'] })
      } catch (err) {
        updateTurn(id, { status: 'error', error: (err as Error).message })
      }
      return
    }

    if (modality === 'audio') {
      const channel = activeProvider?.channels.find(
        (ch) => ch.protocolType === 'openai.audio.speech' && ch.enabled,
      )
      appendTurn({
        id,
        modality: 'audio',
        prompt: trimmed,
        model: modelId.trim() || modalityModels[0]?.providerModelId || '',
        providerId: activeProvider?.id,
        voice: audioVoice,
        status: 'running',
      })
      try {
        const res = await runAudioNodeApi({
          projectId: activeProjectId,
          nodeId: id,
          routeMode,
          providerId: activeProvider?.id,
          channelId: channel?.id,
          model: modelId.trim(),
          input: trimmed,
          voice: audioVoice || 'alloy',
          responseFormat: 'mp3',
        })
        updateTurn(id, {
          status: 'done',
          assetId: res.asset.id,
          assetUrl: res.asset.url,
        })
        void queryClient.invalidateQueries({ queryKey: ['assets'] })
      } catch (err) {
        updateTurn(id, { status: 'error', error: (err as Error).message })
      }
      return
    }

    // Video async submission with progressive multi-ref support (up to 12 assets)
    const channel = activeProvider?.channels.find(
      (ch) =>
        (ch.protocolType === 'openai.videos' ||
          ch.protocolType === 'fal.queue') &&
        ch.enabled,
    )
    appendTurn({
      id,
      modality: 'video',
      prompt: trimmed,
      model: modelId.trim() || modalityModels[0]?.providerModelId || '',
      providerId: activeProvider?.id,
      status: 'polling',
      progress: 5,
      refAssets: snapshotRefs,
    })
    try {
      const task = await submitVideoNodeApi({
        projectId: activeProjectId,
        nodeId: id,
        routeMode,
        providerId: activeProvider?.id,
        channelId: channel?.id,
        model: modelId.trim(),
        prompt: trimmed,
        aspectRatio: aspectRatio || undefined,
        durationSec: videoDuration || undefined,
        resolution: videoRes || undefined,
        inputAssetId: imageRefIds[0],
        lastFrameAssetId: imageRefIds.length === 2 ? imageRefIds[1] : undefined,
        referenceAssetIds: snapshotRefs.length > 0 ? snapshotRefs.map((a) => a.id) : undefined,
      })
      updateTurn(id, { taskId: task.id, progress: task.progress })
      void queryClient.invalidateQueries({ queryKey: ['tasks'] })
    } catch (err) {
      updateTurn(id, { status: 'error', error: (err as Error).message })
    }
  }

  const handleSendTurnToCanvas = (turn: StudioTurn) => {
    if (turn.modality === 'plan' && turn.plan) {
      onBuildPlanOnCanvas(turn.plan, turn.refAssets?.[0] ?? null, false)
      return
    }
    const firstRef = turn.refAssets?.find((a) => a.mimeType.startsWith('image/'))
    importStudioResultToCanvas({
      modality: turn.modality === 'plan' ? 'text' : turn.modality,
      prompt: turn.prompt,
      model: turn.model,
      providerId: turn.providerId,
      outputText: turn.text,
      assetId: turn.assetId,
      assetUrl: turn.assetUrl,
      voice: turn.voice,
      refAsset: firstRef
        ? {
            id: firstRef.id,
            url: firstRef.url,
            fileName: firstRef.fileName,
            mimeType: firstRef.mimeType,
          }
        : null,
    })
    onGoCanvas()
  }

  const modeMeta: Record<
    StudioModality,
    { label: string; icon: typeof ImageIcon; color: string }
  > = {
    agent: { label: t('studio.modeAgent'), icon: Wand2, color: 'text-[var(--cv-accent)]' },
    image: { label: t('studio.modeImage'), icon: ImageIcon, color: 'text-sky-500' },
    video: { label: t('studio.modeVideo'), icon: Film, color: 'text-violet-500' },
    text: { label: t('studio.modeText'), icon: Type, color: 'text-emerald-500' },
    audio: { label: t('studio.modeAudio'), icon: Mic, color: 'text-amber-500' },
  }

  const ActiveModeIcon = modeMeta[modality].icon
  const placeholderForModality =
    modality === 'agent'
      ? t('studio.placeholderAgent')
      : modality === 'image'
        ? t('studio.placeholderImage')
        : modality === 'video'
          ? t('studio.placeholderVideo')
          : modality === 'text'
            ? t('studio.placeholderText')
            : t('studio.placeholderAudio')

  const modelPillLabel =
    routeMode === 'auto'
      ? t('route.auto')
      : modelId.trim() ||
        modalityModels[0]?.providerModelId ||
        activeProvider?.name ||
        t('node.noModel')

  const ratioPillLabel =
    modality === 'image'
      ? `${aspectRatio || t('studio.ratioSmart')} · ${IMAGE_QUALITIES.find((q) => q.value === imageQuality)?.label ?? '1K'}`
      : `${aspectRatio || t('studio.ratioSmart')} · ${videoRes} · ${videoDuration}s`

  const bgPillLabel =
    imageBg === 'transparent'
      ? t('studio.bgTransparent')
      : imageBg === 'opaque'
        ? t('studio.bgOpaque')
        : t('studio.bgAuto')

  const recentAssets = (assetsQuery.data ?? []).slice(0, 12)

  const inspirationCards = [
    {
      id: 'perfume-studio',
      image: '/showcase/perfume-studio.jpg',
      badge: 'gpt-image-2',
      title: locale === 'zh' ? '质感商业产品摄影' : 'Luxury Product Photography',
      summary:
        locale === 'zh'
          ? '磨砂翡翠玻璃香水瓶与清晨湿润玄武岩，哈苏棚拍光影质感'
          : 'Frosted emerald glass bottle on wet basalt stone with golden rim light',
      prompt:
        locale === 'zh'
          ? '极简磨砂翡翠玻璃香水瓶静置在湿润的深色玄武岩上，清晨柔和金色轮廓光，细腻水珠与薄雾，哈苏 85mm 商业棚拍质感，浅景深超清细节'
          : 'Editorial commercial product photography of a minimalist frosted emerald glass perfume bottle resting on wet dark basalt stone, soft morning golden rim lighting, subtle mist and water droplets, 85mm Hasselblad studio aesthetic',
      modality: 'image' as StudioModality,
    },
    {
      id: 'film-portrait',
      image: '/showcase/film-portrait.jpg',
      badge: 'gpt-image-2',
      title: locale === 'zh' ? '棱镜光影胶片人像' : 'Prism Editorial Portrait',
      summary:
        locale === 'zh'
          ? '复古柯达胶片色彩与细腻棱镜彩虹折射，呈现自然生动人像'
          : 'Kodak Portra 400 fashion portrait with warm sunset prism refraction',
      prompt:
        locale === 'zh'
          ? '电影感柯达 Portra 400 时尚杂志封面人像，东亚女模特手持透明玻璃棱镜沐浴在日落窗光中，脸颊折射出细腻彩虹光斑，柔和胶片颗粒，高级静谧氛围'
          : 'Cinematic Kodak Portra 400 editorial portrait of an East Asian fashion model holding a translucent glass prism in warm sunset window light, delicate rainbow light refraction across cheekbones, soft film grain, magazine cover',
      modality: 'image' as StudioModality,
    },
    {
      id: 'mirror-museum',
      image: '/showcase/mirror-museum.jpg',
      badge: 'gpt-image-2',
      title: locale === 'zh' ? '镜湖极简未来建筑' : 'Twilight Mirror Museum',
      summary:
        locale === 'zh'
          ? '悬挑清水混凝土与玻璃美术馆倒映暮色镜湖，暖调室内展陈光'
          : 'Cantilevered concrete and glass museum floating over a twilight mirror lake',
      prompt:
        locale === 'zh'
          ? '极简未来主义清水混凝土与落地玻璃美术馆悬挑在平静暮色镜湖之上，暖金色室内展厅灯光通透映在水面，远处云雾松林雪山，建筑摄影大师级大片'
          : 'Minimalist futuristic concrete and glass museum floating over a calm twilight mirror lake, warm architectural interior lighting glowing through floor-to-ceiling windows, misty pine mountains in distance, Architectural Digest photography',
      modality: 'image' as StudioModality,
    },
    {
      id: 'design-poster',
      image: '/showcase/design-poster.jpg',
      badge: 'gpt-image-2',
      title: locale === 'zh' ? '设计感创意品牌海报' : 'Modernist Brand Poster',
      summary:
        locale === 'zh'
          ? '透明糖果色玻璃球、悬浮柑橘与现代主义几何色块排版海报'
          : 'Translucent pastel glass spheres, botanical citrus & modernist typography',
      prompt:
        locale === 'zh'
          ? '现代主义创意平面设计海报，晶莹透明糖果色玻璃球、悬浮新鲜柑橘切片与大胆几何色块在暖奶油色棚拍背景上构图，干净利落的投影与极简无衬线英文排版'
          : 'Playful contemporary graphic design poster featuring translucent pastel glass spheres, floating botanical citrus slices, and bold modernist geometric color blocks on warm cream studio backdrop, crisp studio shadows, Behance featured art direction',
      modality: 'image' as StudioModality,
    },
    {
      id: 'cyber-mech',
      image: '/showcase/cyber-mech.jpg',
      badge: 'gpt-image-2',
      title: locale === 'zh' ? '赛博机甲科幻光影' : 'Cyberpunk Ceramic Mecha',
      summary:
        locale === 'zh'
          ? '白色陶瓷与哑光钛金机甲矗立雨夜霓虹东京巷弄，宽银幕电影质感'
          : 'White ceramic & matte titanium mecha in a rain-slicked neon Tokyo alley',
      prompt:
        locale === 'zh'
          ? '科幻电影概念艺术，流线型白色陶瓷与哑光钛金属机甲矗立在雨夜霓虹闪烁的东京小巷，青蓝与琥珀色体积光倒映在湿润地面，变形宽银幕电影帧超清细节'
          : 'Cinematic sci-fi concept art of a sleek white ceramic and matte titanium mecha standing in a rain-slicked neon Tokyo alley at night, volumetric cyan and amber reflections, anamorphic film still, ultra detailed',
      modality: 'image' as StudioModality,
    },
    {
      id: 'ceramic-tea',
      image: '/showcase/ceramic-tea.jpg',
      badge: 'gpt-image-2',
      title: locale === 'zh' ? '东方侘寂手工茶器' : 'Wabi-Sabi Tea Ceremony',
      summary:
        locale === 'zh'
          ? '粗陶茶壶与手捏茶碗沐浴在障子纸晨光中，袅袅茶烟治愈静谧'
          : 'Handmade stoneware teapot & matcha bowl in soft morning shoji sunlight',
      prompt:
        locale === 'zh'
          ? '东方侘寂美学摄影，日本手工粗陶茶壶与抹茶碗摆放在陈年深胡桃木茶席上，清晨柔和阳光透过障子纸洒下，缕缕温热茶烟升起，Kinfolk 杂志级静物大片'
          : 'Wabi-sabi Japanese handmade stoneware ceramic teapot and matcha bowl on an aged dark walnut table, gentle morning sunlight filtering through shoji screen, delicate steam rising, Kinfolk magazine editorial photography',
      modality: 'image' as StudioModality,
    },
    {
      id: 'aurora-cabin',
      image: '/showcase/aurora-cabin.jpg',
      badge: 'gpt-image-2',
      title: locale === 'zh' ? '极光雪原玻璃木屋' : 'Aurora Glass Cabin',
      summary:
        locale === 'zh'
          ? '北欧玻璃屋顶木屋深藏纯净雪夜，翠绿与紫罗兰极光漫天舞动'
          : 'Scandinavian glass-roofed cabin in deep snow beneath emerald northern lights',
      prompt:
        locale === 'zh'
          ? '国家地理级夜景摄影，温馨北欧全景玻璃屋顶木屋坐落在纯净厚雪林间，夜空中翠绿与紫罗兰色极光绚烂舞动，室内温暖金色壁炉火光透出，治愈震撼氛围'
          : 'Cozy Scandinavian glass-roofed wooden cabin nestled in pristine deep snow under vivid emerald and violet aurora borealis northern lights, warm golden fireplace glow inside, National Geographic night photography',
      modality: 'image' as StudioModality,
    },
    {
      id: '3d-sneaker',
      image: '/showcase/3d-sneaker.jpg',
      badge: 'gpt-image-2',
      title: locale === 'zh' ? '悬浮潮品 3D 渲染' : '3D Iridescent Sneaker Ad',
      summary:
        locale === 'zh'
          ? '未来感虹彩半透明球鞋凌空悬浮，液态铬金属与玻璃水花环绕'
          : 'Futuristic iridescent sneaker floating with liquid chrome & glass splashes',
      prompt:
        locale === 'zh'
          ? '超精细 3D 商业广告级渲染，未来感半透明虹彩运动球鞋悬浮在半空中，周围环绕动感液态铬金属与糖果色玻璃水花，干净柔光棚拍渐变背景，Octane Render 质感'
          : 'Hyper-detailed 3D studio commercial render of a futuristic translucent iridescent sneaker floating mid-air surrounded by dynamic liquid chrome and pastel glass splashes, clean studio lighting, Octane Render',
      modality: 'image' as StudioModality,
    },
  ]

  return (
    <div className="flex min-h-0 flex-1 flex-col bg-[var(--cv-canvas)]">
      {/* Scrollable Upper Stage: Hero / Inspiration / Multi-Turn Creation Feed / Gallery */}
      <div className="min-h-0 flex-1 overflow-y-auto px-4 py-6 sm:px-8">
        <div className="mx-auto max-w-5xl">
          {feed.length === 0 ? (
            <>
              {/* Welcoming Hero */}
              <div className="mb-6 pt-3 text-center">
                <h1 className="cv-hero-title text-3xl font-normal sm:text-4xl">
                  {t('studio.greeting')}
                </h1>
              </div>

              {/* Examples (Default) | Recent Creations | My Canvases Tabs */}
              <div>
                <div className="mb-4 flex items-center gap-5 border-b border-[var(--cv-border)] pb-2">
                  <button
                    type="button"
                    onClick={() => setGalleryTab('examples')}
                    className={`pb-1 text-xs font-semibold transition ${
                      galleryTab === 'examples'
                        ? 'border-b-2 border-[var(--cv-accent)] text-[var(--cv-text)]'
                        : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                    }`}
                  >
                    {t('studio.tabExamples')} ({inspirationCards.length})
                  </button>
                  <button
                    type="button"
                    onClick={() => setGalleryTab('creations')}
                    className={`pb-1 text-xs font-semibold transition ${
                      galleryTab === 'creations'
                        ? 'border-b-2 border-[var(--cv-accent)] text-[var(--cv-text)]'
                        : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                    }`}
                  >
                    {t('studio.tabCreations')} ({recentAssets.length})
                  </button>
                  <button
                    type="button"
                    onClick={() => setGalleryTab('canvases')}
                    className={`pb-1 text-xs font-semibold transition ${
                      galleryTab === 'canvases'
                        ? 'border-b-2 border-[var(--cv-accent)] text-[var(--cv-text)]'
                        : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                    }`}
                  >
                    {t('studio.tabCanvases')} ({projects.length})
                  </button>
                </div>

                {galleryTab === 'examples' ? (
                  <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-4">
                    {inspirationCards.map((card) => (
                      <div
                        key={card.id}
                        className="group flex flex-col overflow-hidden rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-surface)] transition hover:-translate-y-0.5 hover:border-[var(--cv-accent)] hover:shadow-lg"
                      >
                        <div className="relative aspect-[4/3] overflow-hidden bg-[var(--cv-well)]">
                          <img
                            src={card.image}
                            alt={card.title}
                            onClick={() =>
                              openLightbox({
                                type: 'image',
                                url: card.image,
                                title: card.title,
                                fileName: `${card.id}.jpg`,
                              })
                            }
                            className="h-full w-full cursor-zoom-in object-cover transition duration-500 group-hover:scale-105"
                          />
                          <div className="pointer-events-none absolute inset-x-0 bottom-0 h-16 bg-gradient-to-t from-black/75 via-black/30 to-transparent" />
                          <span className="absolute left-2.5 top-2.5 rounded-md bg-black/55 px-1.5 py-0.5 font-mono text-[9px] font-medium text-white/90 backdrop-blur-sm">
                            {card.badge}
                          </span>
                          <div className="absolute inset-x-2.5 bottom-2 flex items-center justify-between gap-2">
                            <span className="truncate text-xs font-semibold text-white drop-shadow">
                              {card.title}
                            </span>
                            <button
                              type="button"
                              onClick={() => {
                                setModality(card.modality)
                                setPrompt(card.prompt)
                              }}
                              className="shrink-0 rounded-full bg-white/20 px-2.5 py-0.5 text-[10px] font-semibold text-white backdrop-blur-md transition hover:bg-[var(--cv-accent)] hover:text-[var(--cv-accent-fg)]"
                            >
                              {t('motion.tryPreset')}
                            </button>
                          </div>
                        </div>
                        <p
                          onClick={() => {
                            setModality(card.modality)
                            setPrompt(card.prompt)
                          }}
                          className="cursor-pointer px-3 py-2.5 line-clamp-2 text-[11px] leading-relaxed text-[var(--cv-text-secondary)] hover:text-[var(--cv-text)]"
                        >
                          {card.summary}
                        </p>
                      </div>
                    ))}
                  </div>
                ) : galleryTab === 'creations' ? (
                  recentAssets.length === 0 ? (
                    <div className="rounded-2xl border border-dashed border-[var(--cv-border)] bg-[var(--cv-surface)]/50 px-6 py-10 text-center text-xs text-[var(--cv-text-muted)]">
                      {t('studio.emptyCreations')}
                    </div>
                  ) : (
                    <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4">
                      {recentAssets.map((asset) => {
                        const isImg = asset.mimeType.startsWith('image/')
                        const isVid = asset.mimeType.startsWith('video/')
                        return (
                          <div
                            key={asset.id}
                            className="group overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-surface)] transition hover:border-[var(--cv-text-muted)]"
                          >
                            <div className="relative h-28 bg-[var(--cv-well)]">
                              {isImg ? (
                                <img
                                  src={asset.url}
                                  alt={asset.fileName}
                                  onClick={() =>
                                    openLightbox({
                                      type: 'image',
                                      url: asset.url,
                                      title: asset.fileName,
                                      fileName: asset.fileName,
                                    })
                                  }
                                  className="h-full w-full cursor-zoom-in object-cover"
                                  loading="lazy"
                                />
                              ) : isVid ? (
                                <video
                                  src={asset.url}
                                  className="h-full w-full object-cover"
                                  muted
                                />
                              ) : (
                                <div className="flex h-full items-center justify-center p-2">
                                  <audio controls src={asset.url} className="w-full" />
                                </div>
                              )}
                              <button
                                type="button"
                                onClick={() => {
                                  addAssetNode(asset)
                                  onGoCanvas()
                                }}
                                className="absolute bottom-1.5 right-1.5 rounded-lg bg-black/65 px-2 py-0.5 text-[10px] font-medium text-white opacity-0 backdrop-blur-sm transition hover:bg-black/85 group-hover:opacity-100"
                              >
                                {t('studio.openInCanvas')}
                              </button>
                            </div>
                            <div className="truncate px-2.5 py-1.5 text-[11px] text-[var(--cv-text-secondary)]">
                              {asset.fileName}
                            </div>
                          </div>
                        )
                      })}
                    </div>
                  )
                ) : (
                  <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 md:grid-cols-3">
                    <button
                      type="button"
                      disabled={creatingCanvas}
                      onClick={async () => {
                        setCreatingCanvas(true)
                        try {
                          const created = await createProject(t('projects.defaultName'))
                          void queryClient.invalidateQueries({ queryKey: ['projects'] })
                          onSwitchProjectAndOpenCanvas(created)
                        } finally {
                          setCreatingCanvas(false)
                        }
                      }}
                      className="flex h-24 flex-col items-center justify-center gap-1.5 rounded-xl border border-dashed border-[var(--cv-border)] bg-[var(--cv-surface)]/50 text-xs font-medium text-[var(--cv-text-muted)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
                    >
                      {creatingCanvas ? (
                        <Loader2 className="h-4 w-4 animate-spin" />
                      ) : (
                        <Plus className="h-4 w-4" />
                      )}
                      <span>{t('studio.newCanvas')}</span>
                    </button>

                    {projects.map((p) => (
                      <button
                        key={p.id}
                        type="button"
                        onClick={async () => {
                          try {
                            const full = await getProject(p.id)
                            onSwitchProjectAndOpenCanvas(full)
                          } catch {
                            onSwitchProjectAndOpenCanvas(p)
                          }
                        }}
                        className="flex h-24 flex-col justify-between rounded-xl border border-[var(--cv-border)] bg-[var(--cv-surface)] p-3.5 text-left transition hover:border-[var(--cv-accent)]"
                      >
                        <div className="flex items-center justify-between gap-2">
                          <span className="truncate text-xs font-semibold text-[var(--cv-text)]">
                            {p.name}
                          </span>
                          <Layers className="h-3.5 w-3.5 shrink-0 text-[var(--cv-accent)]" />
                        </div>
                        <div className="text-[10px] text-[var(--cv-text-muted)]">
                          {(Array.isArray(p.canvas?.nodes) ? p.canvas.nodes.length : 0)}{' '}
                          {t('projects.nodesCount')} · v{p.canvasVersion}
                        </div>
                      </button>
                    ))}
                  </div>
                )}
              </div>
            </>
          ) : (
            /* Multi-Turn Conversational Creation Feed */
            <div className="space-y-4 pb-4">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-[var(--cv-text-secondary)]">
                  {t('studio.latestResult')} ({feed.length})
                </span>
                <button
                  type="button"
                  onClick={() => setFeed([])}
                  className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-[11px] text-[var(--cv-text-muted)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
                >
                  <Trash2 className="h-3 w-3" />
                  <span>{t('studio.clearFeed')}</span>
                </button>
              </div>

              {feed.map((turn) => (
                <div
                  key={turn.id}
                  className="rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-surface)] p-4 shadow-sm"
                >
                  <div className="mb-3 flex items-start justify-between gap-3">
                    <div className="min-w-0">
                      <p className="text-xs font-medium leading-relaxed text-[var(--cv-text)]">
                        {turn.prompt}
                      </p>
                      <div className="mt-1 flex flex-wrap items-center gap-1.5">
                        <span className="rounded bg-[var(--cv-well)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--cv-text-secondary)]">
                          {turn.modality === 'plan'
                            ? t('studio.modeAgent')
                            : modeMeta[turn.modality].label}
                        </span>
                        {turn.skillName && (
                          <span className="rounded bg-[var(--cv-accent-soft)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--cv-accent-text)]">
                            ⚡ {turn.skillName}
                          </span>
                        )}
                        {turn.model && (
                          <span className="rounded bg-[var(--cv-well)] px-1.5 py-0.5 font-mono text-[10px] text-[var(--cv-text-muted)]">
                            {turn.model}
                          </span>
                        )}
                      </div>
                      {turn.agentNote && (
                        <p className="mt-1.5 text-[11px] text-[var(--cv-text-muted)]">
                          {turn.agentNote}
                        </p>
                      )}
                    </div>

                    {turn.modality !== 'plan' && (
                      <button
                        type="button"
                        onClick={() => handleSendTurnToCanvas(turn)}
                        className="inline-flex h-7 shrink-0 items-center gap-1.5 rounded-lg bg-[var(--cv-accent-soft)] px-2.5 text-xs font-medium text-[var(--cv-accent-text)] transition hover:opacity-85"
                      >
                        <Layers className="h-3.5 w-3.5" />
                        <span>{t('studio.sendToCanvas')}</span>
                        <ArrowRight className="h-3 w-3" />
                      </button>
                    )}
                  </div>

                  {turn.status === 'error' ? (
                    <div className="space-y-2 rounded-xl bg-rose-500/10 px-3 py-2.5 text-xs text-rose-500">
                      <p>{turn.error}</p>
                      {turn.missingModelModality && (
                        <div className="flex flex-wrap items-center gap-2 pt-0.5">
                          <button
                            type="button"
                            onClick={() => {
                              setAgentPrefsTab(turn.missingModelModality!)
                              setAgentPrefsAuto(false)
                              setOpenPopover('agentPrefs')
                            }}
                            className="inline-flex h-7 items-center gap-1 rounded-lg border border-rose-500/30 bg-[var(--cv-card)] px-2.5 text-[11px] font-medium text-[var(--cv-text)] hover:bg-[var(--cv-hover)]"
                          >
                            <SlidersHorizontal className="h-3 w-3 text-[var(--cv-accent)]" />
                            <span>{t('studio.agentOpenPrefs')}</span>
                          </button>
                          <button
                            type="button"
                            onClick={onOpenModels}
                            className="inline-flex h-7 items-center gap-1 rounded-lg bg-[var(--cv-accent)] px-2.5 text-[11px] font-semibold text-[var(--cv-accent-fg)] hover:bg-[var(--cv-accent-hover)]"
                          >
                            <Cpu className="h-3 w-3" />
                            <span>{t('studio.agentOpenRouting')}</span>
                          </button>
                        </div>
                      )}
                    </div>
                  ) : turn.modality === 'plan' ? (
                    turn.plan ? (
                      <div className="space-y-2.5 rounded-xl border border-[var(--cv-accent-border)] bg-[var(--cv-well)] p-3.5">
                        <div className="flex items-center justify-between gap-2">
                          <span className="text-xs font-semibold text-[var(--cv-text)]">
                            {turn.plan.title}
                          </span>
                          <span className="rounded bg-[var(--cv-accent-soft)] px-1.5 py-0.5 font-mono text-[10px] text-[var(--cv-accent-text)]">
                            {turn.plan.nodes.length} {t('projects.nodesCount')}
                          </span>
                        </div>
                        <p className="text-[11px] text-[var(--cv-text-secondary)]">
                          {turn.plan.summary}
                        </p>
                        <div className="grid grid-cols-1 gap-1.5 sm:grid-cols-2">
                          {turn.plan.nodes.map((n, i) => (
                            <div
                              key={n.id}
                              className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 py-1.5 text-[11px]"
                            >
                              <div className="font-medium text-[var(--cv-text)]">
                                {i + 1}. {n.label}
                              </div>
                              <div className="mt-0.5 line-clamp-1 text-[10px] text-[var(--cv-text-muted)]">
                                {n.prompt}
                              </div>
                            </div>
                          ))}
                        </div>
                        <div className="flex flex-wrap items-center justify-end gap-2 pt-1">
                          <button
                            type="button"
                            onClick={() =>
                              onBuildPlanOnCanvas(turn.plan!, turn.refAssets?.[0] ?? null, false)
                            }
                            className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-3 text-xs font-medium text-[var(--cv-text)] hover:bg-[var(--cv-hover)]"
                          >
                            <Layers className="h-3.5 w-3.5 text-[var(--cv-accent)]" />
                            <span>{t('agent.buildOnCanvas')}</span>
                          </button>
                          <button
                            type="button"
                            onClick={() =>
                              onBuildPlanOnCanvas(turn.plan!, turn.refAssets?.[0] ?? null, true)
                            }
                            className="inline-flex h-8 items-center gap-1.5 rounded-lg bg-[var(--cv-accent)] px-3.5 text-xs font-semibold text-[var(--cv-accent-fg)] hover:bg-[var(--cv-accent-hover)]"
                          >
                            <Sparkles className="h-3.5 w-3.5" />
                            <span>{t('agent.buildAndRun')}</span>
                          </button>
                        </div>
                      </div>
                    ) : (
                      <div className="flex h-24 items-center justify-center gap-2 rounded-xl bg-[var(--cv-well)] text-xs text-[var(--cv-text-muted)]">
                        <Loader2 className="h-4 w-4 animate-spin text-[var(--cv-accent)]" />
                        <span>{t('agent.planning')}</span>
                      </div>
                    )
                  ) : turn.modality === 'text' ? (
                    <div className="whitespace-pre-wrap rounded-xl bg-[var(--cv-well)] p-3.5 text-xs leading-relaxed text-[var(--cv-text)]">
                      {turn.text || t('node.streaming')}
                    </div>
                  ) : turn.modality === 'image' ? (
                    turn.images && turn.images.length > 0 ? (
                      <div
                        className={`grid gap-2.5 ${
                          turn.images.length === 1
                            ? 'grid-cols-1'
                            : 'grid-cols-2'
                        }`}
                      >
                        {turn.images.map((img, i) => (
                          <div
                            key={`${turn.id}-img-${i}`}
                            className="group relative overflow-hidden rounded-xl bg-[var(--cv-well)]"
                          >
                            <img
                              src={img.url}
                              alt={turn.prompt}
                              onClick={() =>
                                openLightbox({
                                  type: 'image',
                                  url: img.url,
                                  title: turn.prompt.slice(0, 48),
                                  fileName: `image-${i + 1}.png`,
                                })
                              }
                              className="max-h-[360px] w-full cursor-zoom-in object-contain"
                            />
                            <div className="absolute right-2 top-2 flex items-center gap-1 opacity-0 transition group-hover:opacity-100">
                              <button
                                type="button"
                                onClick={() =>
                                  openLightbox({
                                    type: 'image',
                                    url: img.url,
                                    title: turn.prompt.slice(0, 48),
                                  })
                                }
                                className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-black/60 text-white backdrop-blur-sm hover:bg-black/80"
                              >
                                <Maximize2 className="h-3.5 w-3.5" />
                              </button>
                              <a
                                href={img.url}
                                download={`image-${i + 1}.png`}
                                className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-black/60 text-white backdrop-blur-sm hover:bg-black/80"
                              >
                                <Download className="h-3.5 w-3.5" />
                              </a>
                            </div>
                          </div>
                        ))}
                      </div>
                    ) : (
                      <div className="flex h-36 items-center justify-center gap-2 rounded-xl bg-[var(--cv-well)] text-xs text-[var(--cv-text-muted)]">
                        <Loader2 className="h-4 w-4 animate-spin text-sky-500" />
                        <span>{t('studio.generating')}</span>
                      </div>
                    )
                  ) : turn.modality === 'audio' ? (
                    turn.assetUrl ? (
                      <div className="rounded-xl bg-[var(--cv-well)] p-3">
                        <audio controls src={turn.assetUrl} className="w-full" />
                      </div>
                    ) : (
                      <div className="flex h-16 items-center justify-center gap-2 rounded-xl bg-[var(--cv-well)] text-xs text-[var(--cv-text-muted)]">
                        <Loader2 className="h-4 w-4 animate-spin text-amber-500" />
                        <span>{t('studio.generating')}</span>
                      </div>
                    )
                  ) : turn.status === 'polling' ? (
                    <div className="flex h-32 flex-col items-center justify-center gap-2 rounded-xl bg-[var(--cv-well)] px-8">
                      <div className="flex items-center gap-2 text-xs text-violet-500">
                        <Loader2 className="h-4 w-4 animate-spin" />
                        <span>
                          {t('tasks.status.polling')} {turn.progress ?? 0}%
                        </span>
                      </div>
                      <div className="h-1.5 w-full max-w-sm overflow-hidden rounded-full bg-[var(--cv-border)]">
                        <div
                          className="h-full rounded-full bg-violet-500 transition-all"
                          style={{ width: `${Math.max(8, turn.progress ?? 8)}%` }}
                        />
                      </div>
                    </div>
                  ) : turn.assetUrl ? (
                    <div className="overflow-hidden rounded-xl bg-[var(--cv-well)]">
                      {turn.assetUrl.startsWith('data:image/') ? (
                        <img
                          src={turn.assetUrl}
                          alt={turn.prompt}
                          className="max-h-[360px] w-full object-contain"
                        />
                      ) : (
                        <video controls src={turn.assetUrl} className="max-h-[360px] w-full" />
                      )}
                    </div>
                  ) : null}
                </div>
              ))}
              <div ref={feedEndRef} />
            </div>
          )}
        </div>
      </div>

      {/* Sticky Bottom Unified Composer (Jimeng-grade with Upward Popovers + 12-Asset Multi-Ref Tray) */}
      <div className="shrink-0 border-t border-[var(--cv-border)]/70 bg-[var(--cv-canvas)]/95 px-4 pb-4 pt-3 backdrop-blur-md sm:px-8">
        <div
          ref={composerRef}
          className="mx-auto max-w-4xl rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-surface)] p-3.5 shadow-xl"
          onDragOver={(e) => {
            if (modality !== 'audio' && e.dataTransfer.types.includes('Files')) {
              e.preventDefault()
            }
          }}
          onDrop={(e) => {
            if (modality === 'audio') return
            const files = Array.from(e.dataTransfer.files)
            if (files.length > 0) {
              e.preventDefault()
              void handleUploadRefs(files)
            }
          }}
        >
          <input
            ref={refInputRef}
            type="file"
            multiple
            accept={modality === 'video' ? 'image/*,video/*,audio/*' : 'image/*'}
            className="hidden"
            onChange={(e) => {
              const files = Array.from(e.target.files ?? [])
              e.target.value = ''
              if (files.length > 0) void handleUploadRefs(files)
            }}
          />

          {/* Top Input Row: Multi-Reference Tray + Prompt Textarea */}
          <div className="flex items-start gap-3">
            {modality !== 'audio' && (
              <div className="flex max-w-[260px] shrink-0 items-center gap-1.5 overflow-x-auto pb-0.5">
                {taggedRefs.map(({ asset, tag, kind }) => (
                  <div
                    key={asset.id}
                    className="group relative h-16 w-16 shrink-0 overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)]"
                  >
                    {kind === 'image' ? (
                      <img
                        src={asset.url}
                        alt={tag}
                        className="h-full w-full object-cover"
                      />
                    ) : kind === 'video' ? (
                      <div className="flex h-full items-center justify-center text-violet-500">
                        <Film className="h-5 w-5" />
                      </div>
                    ) : (
                      <div className="flex h-full items-center justify-center text-amber-500">
                        <Mic className="h-5 w-5" />
                      </div>
                    )}
                    <button
                      type="button"
                      onClick={() =>
                        setPrompt((p) => (p ? `${p} ${tag}` : tag))
                      }
                      title={tag}
                      className="absolute inset-x-0 bottom-0 bg-black/70 px-1 py-0.5 text-center font-mono text-[9px] text-white hover:bg-teal-600"
                    >
                      {tag}
                    </button>
                    <button
                      type="button"
                      onClick={() =>
                        setRefAssets((prev) => prev.filter((x) => x.id !== asset.id))
                      }
                      className="absolute right-0.5 top-0.5 inline-flex h-4 w-4 items-center justify-center rounded-full bg-black/70 text-white opacity-0 transition group-hover:opacity-100"
                    >
                      <X className="h-2.5 w-2.5" />
                    </button>
                  </div>
                ))}

                {refAssets.length < 12 && (
                  <button
                    type="button"
                    disabled={refUploading}
                    onClick={() => refInputRef.current?.click()}
                    title={t('studio.refImageTip')}
                    className="flex h-16 w-16 shrink-0 flex-col items-center justify-center gap-0.5 rounded-xl border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-muted)] transition hover:border-teal-500 hover:text-[var(--cv-text)]"
                  >
                    {refUploading ? (
                      <Loader2 className="h-4 w-4 animate-spin text-teal-500" />
                    ) : (
                      <>
                        <ImageUp className="h-4 w-4 opacity-70" />
                        <span className="text-[9px] font-medium">
                          {refAssets.length > 0
                            ? `${refAssets.length}/12`
                            : t('studio.refImageAdd')}
                        </span>
                      </>
                    )}
                  </button>
                )}
              </div>
            )}

            <textarea
              rows={2}
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
              onKeyDown={(e) => {
                if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
                  e.preventDefault()
                  void handleGenerate()
                }
              }}
              placeholder={placeholderForModality}
              className="min-h-[64px] w-full resize-none bg-transparent text-sm leading-relaxed text-[var(--cv-text)] placeholder:text-[var(--cv-text-muted)] outline-none"
            />
          </div>

          {modality === 'video' && refAssets.length > 1 && (
            <p className="mt-1.5 text-[10px] text-teal-600 dark:text-teal-400">
              {t('studio.multiRefHint')}
            </p>
          )}

          {/* Bottom Pill Bar with Upward-Opening Popovers */}
          <div className="mt-2.5 flex flex-wrap items-center justify-between gap-2 border-t border-[var(--cv-border)] pt-2.5">
            <div className="flex flex-wrap items-center gap-1.5">
              {/* 1. Creation Type Popover */}
              <div className="relative">
                <button
                  type="button"
                  onClick={() =>
                    setOpenPopover((p) => (p === 'mode' ? null : 'mode'))
                  }
                  className="inline-flex h-8 items-center gap-1.5 rounded-xl border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-2.5 text-xs font-semibold text-[var(--cv-accent-text)] transition hover:opacity-90"
                >
                  <ActiveModeIcon className={`h-3.5 w-3.5 ${modeMeta[modality].color}`} />
                  <span>{modeMeta[modality].label}</span>
                  <ChevronDown className="h-3 w-3 opacity-75" />
                </button>

                {openPopover === 'mode' && (
                  <div className="absolute bottom-full left-0 z-40 mb-2 w-48 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-1.5 shadow-2xl">
                    <div className="px-2 py-1 text-[10px] font-semibold uppercase tracking-wider text-[var(--cv-text-muted)]">
                      {t('studio.modeMenuTitle')}
                    </div>
                    {(['agent', 'image', 'video', 'audio', 'text'] as StudioModality[]).map(
                      (m) => {
                        const Icon = modeMeta[m].icon
                        const active = modality === m
                        return (
                          <button
                            key={m}
                            type="button"
                            onClick={() => {
                              setModality(m)
                              setOpenPopover(null)
                            }}
                            className={`flex w-full items-center justify-between rounded-lg px-2.5 py-2 text-xs font-medium transition ${
                              active
                                ? 'bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                : 'text-[var(--cv-text)] hover:bg-[var(--cv-hover)]'
                            }`}
                          >
                            <span className="flex items-center gap-2">
                              <Icon className={`h-3.5 w-3.5 ${modeMeta[m].color}`} />
                              <span>{modeMeta[m].label}</span>
                            </span>
                            {active && <Check className="h-3.5 w-3.5" />}
                          </button>
                        )
                      },
                    )}
                  </div>
                )}
              </div>

              {/* Agent Mode: Custom Generation Preferences + Skills Popovers */}
              {modality === 'agent' && (
                <>
                  {/* 自定义（生成偏好）Popover */}
                  <div className="relative">
                    <button
                      type="button"
                      onClick={() =>
                        setOpenPopover((p) => (p === 'agentPrefs' ? null : 'agentPrefs'))
                      }
                      className="inline-flex h-8 items-center gap-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
                    >
                      <SlidersHorizontal className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
                      <span>{t('studio.agentCustomBtn')}</span>
                    </button>

                    {openPopover === 'agentPrefs' && (
                      <div className="absolute bottom-full left-0 z-40 mb-2 w-80 rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-4 shadow-2xl">
                        <div className="mb-3 flex items-center justify-between">
                          <span className="text-xs font-semibold text-[var(--cv-text)]">
                            {t('studio.agentPrefsTitle')}
                          </span>
                          <button
                            type="button"
                            onClick={() => setAgentPrefsAuto((v) => !v)}
                            className="inline-flex items-center gap-1.5 text-[11px] text-[var(--cv-text-muted)]"
                          >
                            <span>{t('studio.agentPrefsAuto')}</span>
                            <span
                              className={`relative inline-flex h-4 w-7 items-center rounded-full transition-colors ${
                                agentPrefsAuto ? 'bg-[var(--cv-accent)]' : 'bg-[var(--cv-border)]'
                              }`}
                            >
                              <span
                                className={`inline-block h-3 w-3 transform rounded-full bg-[var(--cv-card)] shadow transition-transform ${
                                  agentPrefsAuto ? 'translate-x-3.5' : 'translate-x-0.5'
                                }`}
                              />
                            </span>
                          </button>
                        </div>

                        {/* Image | Video Tabs */}
                        <div className="mb-3 grid grid-cols-2 gap-1 rounded-xl bg-[var(--cv-well)] p-1">
                          {(['image', 'video'] as const).map((tabKey) => (
                            <button
                              key={tabKey}
                              type="button"
                              onClick={() => setAgentPrefsTab(tabKey)}
                              className={`h-7 rounded-lg text-xs font-medium transition ${
                                agentPrefsTab === tabKey
                                  ? 'bg-[var(--cv-card)] text-[var(--cv-text)] shadow-xs'
                                  : 'text-[var(--cv-text-muted)]'
                              }`}
                            >
                              {tabKey === 'image' ? t('nav.image') : t('nav.video')}
                            </button>
                          ))}
                        </div>

                        <div className="mb-2 text-[11px] font-medium text-[var(--cv-text-muted)]">
                          {t('studio.ratioMenuTitle')}
                        </div>
                        <div className="grid grid-cols-5 gap-1.5">
                          {ASPECT_RATIOS.map((r) => {
                            const active = aspectRatio === r.value
                            return (
                              <button
                                key={r.value || 'smart'}
                                type="button"
                                onClick={() => setAspectRatio(r.value)}
                                className={`flex flex-col items-center justify-center gap-1 rounded-lg border py-1.5 text-[10px] font-medium transition ${
                                  active
                                    ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                    : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)]'
                                }`}
                              >
                                <span
                                  className={`border ${r.boxClass} ${
                                    active ? 'border-[var(--cv-accent)]' : 'border-[var(--cv-text-muted)]'
                                  }`}
                                />
                                <span>{r.value === '' ? t('studio.ratioSmart') : r.label}</span>
                              </button>
                            )
                          })}
                        </div>

                        <div className="mt-3 flex items-center justify-between gap-2">
                          <span className="text-[11px] font-medium text-[var(--cv-text-muted)]">
                            {agentPrefsTab === 'image'
                              ? t('studio.agentImageExecModel')
                              : t('studio.agentVideoExecModel')}
                          </span>
                          <div className="flex items-center gap-2">
                            {enabledProviders.length > 0 && (
                              <button
                                type="button"
                                disabled={fetchingModelsFor !== null}
                                onClick={() => {
                                  const pid =
                                    (agentPrefsTab === 'image'
                                      ? agentImageProviderId
                                      : agentVideoProviderId) || activeProvider?.id
                                  void handleFetchUpstreamModels(pid)
                                }}
                                className="inline-flex items-center gap-1 text-[10px] font-medium text-[var(--cv-accent-text)] hover:underline disabled:opacity-50"
                              >
                                <RefreshCw
                                  className={`h-2.5 w-2.5 ${fetchingModelsFor ? 'animate-spin' : ''}`}
                                />
                                <span>
                                  {fetchingModelsFor
                                    ? t('studio.modelFetching')
                                    : t('studio.modelFetchBtn')}
                                </span>
                              </button>
                            )}
                            <button
                              type="button"
                              onClick={() => {
                                setOpenPopover(null)
                                onOpenModels()
                              }}
                              className="text-[10px] font-medium text-[var(--cv-text-muted)] hover:text-[var(--cv-accent-text)] hover:underline"
                            >
                              {t('nav.models')}
                            </button>
                          </div>
                        </div>

                        {(() => {
                          const regList =
                            agentPrefsTab === 'image'
                              ? imageRegisteredModels
                              : videoRegisteredModels
                          const selectedRegId =
                            agentPrefsTab === 'image' ? agentImageRegId : agentVideoRegId
                          const customModelVal =
                            agentPrefsTab === 'image' ? agentImageModel : agentVideoModel
                          const customProvVal =
                            agentPrefsTab === 'image'
                              ? agentImageProviderId
                              : agentVideoProviderId
                          const effectiveProvId = customProvVal || activeProvider?.id || ''
                          const rawFetched = effectiveProvId
                            ? fetchedModelsByProvider[effectiveProvId] ?? []
                            : []
                          const { matched: modalityFetched, total: totalFetched } =
                            filterModelsByModality(rawFetched, agentPrefsTab)
                          const fetchedList = showAllUpstreamModels
                            ? rawFetched
                            : modalityFetched
                          const isAutoActive =
                            agentPrefsAuto || (!selectedRegId && !customModelVal.trim())

                          const selectModelChoice = (chosenId: string) => {
                            setAgentPrefsAuto(false)
                            if (agentPrefsTab === 'image') {
                              setAgentImageRegId('')
                              setAgentImageModel(chosenId)
                            } else {
                              setAgentVideoRegId('')
                              setAgentVideoModel(chosenId)
                            }
                          }

                          return (
                            <div className="mt-1.5 space-y-1.5">
                              {fetchModelsErr && (
                                <p className="rounded-md bg-rose-500/10 px-2 py-1 text-[10px] text-rose-500">
                                  {fetchModelsErr}
                                </p>
                              )}

                              <div className="max-h-48 space-y-1 overflow-y-auto pr-0.5">
                                <button
                                  type="button"
                                  onClick={() => {
                                    setAgentPrefsAuto(true)
                                    if (agentPrefsTab === 'image') {
                                      setAgentImageRegId('')
                                      setAgentImageModel('')
                                    } else {
                                      setAgentVideoRegId('')
                                      setAgentVideoModel('')
                                    }
                                  }}
                                  className={`flex w-full items-center justify-between rounded-lg border px-2.5 py-1.5 text-left text-[11px] transition ${
                                    isAutoActive
                                      ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                      : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
                                  }`}
                                >
                                  <div className="min-w-0">
                                    <div className="font-medium">
                                      {t('studio.agentAutoRoute')}
                                    </div>
                                    <div className="truncate font-mono text-[10px] opacity-75">
                                      {regList.length > 0
                                        ? `${regList[0].displayName || regList[0].providerModelId} (P${regList[0].priority})`
                                        : t('studio.agentAutoRouteEmpty')}
                                    </div>
                                  </div>
                                  {isAutoActive && <Check className="h-3.5 w-3.5 shrink-0" />}
                                </button>

                                {regList.map((m) => {
                                  const selected = !agentPrefsAuto && selectedRegId === m.id
                                  return (
                                    <button
                                      key={m.id}
                                      type="button"
                                      onClick={() => {
                                        setAgentPrefsAuto(false)
                                        if (agentPrefsTab === 'image') {
                                          setAgentImageRegId(m.id)
                                          setAgentImageModel('')
                                        } else {
                                          setAgentVideoRegId(m.id)
                                          setAgentVideoModel('')
                                        }
                                      }}
                                      className={`flex w-full items-center justify-between gap-2 rounded-lg border px-2.5 py-1.5 text-left text-[11px] transition ${
                                        selected
                                          ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                          : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text)] hover:bg-[var(--cv-hover)]'
                                      }`}
                                    >
                                      <div className="min-w-0">
                                        <div className="truncate font-mono text-[11px]">
                                          {m.displayName || m.providerModelId}
                                        </div>
                                        <div className="truncate text-[10px] text-[var(--cv-text-muted)]">
                                          {m.providerName || m.providerModelId} · P{m.priority}
                                        </div>
                                      </div>
                                      {selected && <Check className="h-3.5 w-3.5 shrink-0" />}
                                    </button>
                                  )
                                })}

                                {totalFetched > 0 && (
                                  <>
                                    <div className="flex items-center justify-between px-1 pt-1 text-[10px]">
                                      <span className="font-medium text-[var(--cv-text-muted)]">
                                        {t('studio.modelUpstreamTitle')} (
                                        {showAllUpstreamModels
                                          ? totalFetched
                                          : `${modalityFetched.length}/${totalFetched}`}
                                        )
                                      </span>
                                      <button
                                        type="button"
                                        onClick={() =>
                                          setShowAllUpstreamModels((prev) => !prev)
                                        }
                                        className="font-medium text-[var(--cv-accent-text)] hover:underline"
                                      >
                                        {showAllUpstreamModels
                                          ? t('studio.modelOnlyCurrent')
                                          : `${t('studio.modelShowAll')} (${totalFetched})`}
                                      </button>
                                    </div>
                                    {fetchedList.length > 0 ? (
                                      fetchedList.slice(0, 30).map((mid) => {
                                        const selected =
                                          !agentPrefsAuto &&
                                          !selectedRegId &&
                                          customModelVal.trim() === mid
                                        return (
                                          <button
                                            key={`up-${mid}`}
                                            type="button"
                                            onClick={() => selectModelChoice(mid)}
                                            className={`flex w-full items-center justify-between gap-2 rounded-lg border px-2.5 py-1.5 text-left text-[11px] transition ${
                                              selected
                                                ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                                : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text)] hover:bg-[var(--cv-hover)]'
                                            }`}
                                          >
                                            <span className="truncate font-mono text-[11px]">
                                              {mid}
                                            </span>
                                            {selected && <Check className="h-3.5 w-3.5 shrink-0" />}
                                          </button>
                                        )
                                      })
                                    ) : (
                                      <div className="rounded-lg border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-2 text-center text-[10px] text-[var(--cv-text-muted)]">
                                        {t('studio.modelFilteredEmpty')}
                                      </div>
                                    )}
                                  </>
                                )}

                                {regList.length === 0 && totalFetched === 0 && (
                                  <div className="rounded-lg border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5 text-center">
                                    <p className="text-[10px] leading-relaxed text-[var(--cv-text-muted)]">
                                      {enabledProviders.length === 0
                                        ? t('studio.modelEmptyNoProvider')
                                        : t('studio.modelEmptyFetchHint')}
                                    </p>
                                    <div className="mt-2 flex flex-wrap items-center justify-center gap-1.5">
                                      {enabledProviders.length === 0 ? (
                                        <button
                                          type="button"
                                          onClick={() => {
                                            setOpenPopover(null)
                                            onOpenProviders()
                                          }}
                                          className="inline-flex h-7 items-center gap-1 rounded-md bg-[var(--cv-accent)] px-2.5 text-[10px] font-semibold text-[var(--cv-accent-fg)] hover:bg-[var(--cv-accent-hover)]"
                                        >
                                          <span>{t('studio.setupProvider')}</span>
                                        </button>
                                      ) : (
                                        <button
                                          type="button"
                                          disabled={fetchingModelsFor !== null}
                                          onClick={() =>
                                            void handleFetchUpstreamModels(effectiveProvId)
                                          }
                                          className="inline-flex h-7 items-center gap-1 rounded-md bg-[var(--cv-accent)] px-2.5 text-[10px] font-semibold text-[var(--cv-accent-fg)] hover:bg-[var(--cv-accent-hover)] disabled:opacity-50"
                                        >
                                          <RefreshCw
                                            className={`h-3 w-3 ${fetchingModelsFor ? 'animate-spin' : ''}`}
                                          />
                                          <span>
                                            {fetchingModelsFor
                                              ? t('studio.modelFetching')
                                              : t('studio.modelFetchBtn')}
                                          </span>
                                        </button>
                                      )}
                                    </div>
                                  </div>
                                )}
                              </div>

                              {customModelVal.trim() && enabledProviders.length > 0 && (
                                <div className="flex flex-wrap gap-1 pt-0.5">
                                  {enabledProviders.map((p) => {
                                    const active =
                                      (customProvVal || activeProvider?.id) === p.id
                                    return (
                                      <button
                                        key={p.id}
                                        type="button"
                                        onClick={() =>
                                          agentPrefsTab === 'image'
                                            ? setAgentImageProviderId(p.id)
                                            : setAgentVideoProviderId(p.id)
                                        }
                                        className={`rounded-md border px-2 py-0.5 text-[10px] transition ${
                                          active
                                            ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                            : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)]'
                                        }`}
                                      >
                                        {p.name}
                                      </button>
                                    )
                                  })}
                                </div>
                              )}

                              <div className="pt-0.5">
                                {showCustomAgentModel ? (
                                  <input
                                    type="text"
                                    value={customModelVal}
                                    onChange={(e) => {
                                      const val = e.target.value
                                      if (val.trim()) setAgentPrefsAuto(false)
                                      if (agentPrefsTab === 'image') {
                                        setAgentImageModel(val)
                                        if (val.trim()) setAgentImageRegId('')
                                      } else {
                                        setAgentVideoModel(val)
                                        if (val.trim()) setAgentVideoRegId('')
                                      }
                                    }}
                                    placeholder={
                                      agentPrefsTab === 'image'
                                        ? t('studio.agentCustomModelPlaceholderImage')
                                        : t('studio.agentCustomModelPlaceholderVideo')
                                    }
                                    className="h-8 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 font-mono text-[11px] text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                                  />
                                ) : (
                                  <button
                                    type="button"
                                    onClick={() => setShowCustomAgentModel(true)}
                                    className="w-full rounded-lg border border-dashed border-[var(--cv-border)] py-1 text-center text-[10px] text-[var(--cv-text-muted)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
                                  >
                                    + {t('studio.modelCustomToggle')}
                                  </button>
                                )}
                              </div>
                            </div>
                          )
                        })()}
                      </div>
                    )}
                  </div>

                  {/* 技能（Skills）Popover */}
                  <div className="relative">
                    <button
                      type="button"
                      onClick={() =>
                        setOpenPopover((p) => (p === 'agentSkills' ? null : 'agentSkills'))
                      }
                      className={`inline-flex h-8 items-center gap-1.5 rounded-xl border px-2.5 text-xs font-medium transition ${
                        activeSkill
                          ? 'border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                          : 'border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]'
                      }`}
                    >
                      <Sparkles className="h-3.5 w-3.5" />
                      <span>
                        {activeSkill
                          ? locale === 'zh'
                            ? activeSkill.nameZh
                            : activeSkill.nameEn
                          : t('studio.agentSkillsBtn')}
                      </span>
                      {activeSkill && (
                        <X
                          className="h-3 w-3 opacity-75 hover:opacity-100"
                          onClick={(e) => {
                            e.stopPropagation()
                            setSelectedSkillId(null)
                          }}
                        />
                      )}
                    </button>

                    {openPopover === 'agentSkills' && (
                      <div className="absolute bottom-full left-0 z-40 mb-2 flex max-h-96 w-80 flex-col overflow-hidden rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-card)] shadow-2xl">
                        <div className="flex items-center gap-2 border-b border-[var(--cv-border)] px-3 py-2">
                          <Search className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
                          <input
                            type="text"
                            value={skillSearch}
                            onChange={(e) => setSkillSearch(e.target.value)}
                            placeholder={t('studio.agentSkillsSearch')}
                            className="w-full bg-transparent text-xs text-[var(--cv-text)] placeholder:text-[var(--cv-text-muted)] outline-none"
                          />
                        </div>

                        <div className="flex-1 space-y-1 overflow-y-auto p-2">
                          {filteredSkills.map((sk) => {
                            const active = selectedSkillId === sk.id
                            return (
                              <button
                                key={sk.id}
                                type="button"
                                onClick={() => {
                                  setSelectedSkillId(active ? null : sk.id)
                                  setOpenPopover(null)
                                }}
                                className={`w-full rounded-xl p-2.5 text-left transition ${
                                  active
                                    ? 'bg-[var(--cv-accent-soft)]'
                                    : 'hover:bg-[var(--cv-hover)]'
                                }`}
                              >
                                <div className="flex items-center gap-1.5">
                                  <Wand2 className="h-3.5 w-3.5 shrink-0 text-[var(--cv-accent)]" />
                                  <span className="text-xs font-semibold text-[var(--cv-text)]">
                                    {locale === 'zh' ? sk.nameZh : sk.nameEn}
                                  </span>
                                  <span className="rounded bg-[var(--cv-well)] px-1.5 py-0.5 text-[9px] text-[var(--cv-text-muted)]">
                                    {sk.official
                                      ? t('studio.agentSkillOfficial')
                                      : t('studio.agentSkillCustom')}
                                  </span>
                                </div>
                                <p className="mt-1 line-clamp-1 text-[11px] text-[var(--cv-text-muted)]">
                                  {locale === 'zh' ? sk.descZh : sk.descEn}
                                </p>
                              </button>
                            )
                          })}
                        </div>

                        <div className="border-t border-[var(--cv-border)] bg-[var(--cv-well)] p-2">
                          {creatingSkill ? (
                            <div className="space-y-1.5 p-1">
                              <input
                                type="text"
                                value={newSkillName}
                                onChange={(e) => setNewSkillName(e.target.value)}
                                placeholder={t('studio.agentSkillNamePlaceholder')}
                                className="h-8 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                              />
                              <input
                                type="text"
                                value={newSkillPrefix}
                                onChange={(e) => setNewSkillPrefix(e.target.value)}
                                placeholder={t('studio.agentSkillPromptPlaceholder')}
                                className="h-8 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                              />
                              <div className="flex justify-end gap-1.5">
                                <button
                                  type="button"
                                  onClick={() => setCreatingSkill(false)}
                                  className="h-7 rounded-md px-2 text-[11px] text-[var(--cv-text-muted)] hover:bg-[var(--cv-hover)]"
                                >
                                  {t('tasks.cancel')}
                                </button>
                                <button
                                  type="button"
                                  disabled={!newSkillName.trim()}
                                  onClick={() => {
                                    const created: AgentSkill = {
                                      id: `custom-${Date.now()}`,
                                      nameZh: newSkillName.trim(),
                                      nameEn: newSkillName.trim(),
                                      descZh: newSkillPrefix.trim() || newSkillName.trim(),
                                      descEn: newSkillPrefix.trim() || newSkillName.trim(),
                                      action: 'single_image',
                                      promptPrefixZh: newSkillPrefix.trim() ? `${newSkillPrefix.trim()}，` : '',
                                      promptPrefixEn: newSkillPrefix.trim() ? `${newSkillPrefix.trim()}, ` : '',
                                    }
                                    const next = [...customSkills, created]
                                    setCustomSkills(next)
                                    saveCustomSkills(next)
                                    setSelectedSkillId(created.id)
                                    setNewSkillName('')
                                    setNewSkillPrefix('')
                                    setCreatingSkill(false)
                                    setOpenPopover(null)
                                  }}
                                  className="h-7 rounded-md bg-[var(--cv-accent)] px-2.5 text-[11px] font-semibold text-[var(--cv-accent-fg)] disabled:opacity-50"
                                >
                                  {t('studio.agentSkillSave')}
                                </button>
                              </div>
                            </div>
                          ) : (
                            <button
                              type="button"
                              onClick={() => setCreatingSkill(true)}
                              className="flex w-full items-center justify-between rounded-lg px-2.5 py-1.5 text-xs font-medium text-[var(--cv-text)] transition hover:bg-[var(--cv-hover)]"
                            >
                              <span className="flex items-center gap-1.5">
                                <Plus className="h-3.5 w-3.5 text-[var(--cv-accent)]" />
                                <span>{t('studio.agentSkillNew')}</span>
                              </span>
                              <ArrowRight className="h-3.5 w-3.5 opacity-60" />
                            </button>
                          )}
                        </div>
                      </div>
                    )}
                  </div>
                </>
              )}

              {/* 2. Model / Route Selector Popover */}
              <div className="relative">
                  <button
                    type="button"
                    onClick={() =>
                      setOpenPopover((p) => (p === 'model' ? null : 'model'))
                    }
                    className="inline-flex h-8 max-w-[160px] items-center gap-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
                  >
                    <Cpu className="h-3.5 w-3.5 shrink-0 text-[var(--cv-text-muted)]" />
                    <span className="truncate font-mono text-[11px]">{modelPillLabel}</span>
                  </button>

                  {openPopover === 'model' && (
                    <div className="absolute bottom-full left-0 z-40 mb-2 w-72 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-3 shadow-2xl">
                      <div className="mb-2 flex items-center justify-between">
                        <span className="text-[11px] font-semibold text-[var(--cv-text)]">
                          {modality === 'agent'
                            ? t('studio.agentBrainMenuTitle')
                            : t('studio.modelMenuTitle')}
                        </span>
                        <button
                          type="button"
                          onClick={() => {
                            setOpenPopover(null)
                            onOpenProviders()
                          }}
                          className="text-[10px] font-medium text-[var(--cv-accent-text)] hover:underline"
                        >
                          {t('inspector.manage')}
                        </button>
                      </div>

                      <div className="mb-2 grid grid-cols-2 gap-1 rounded-lg bg-[var(--cv-well)] p-0.5">
                        {(['manual', 'auto'] as RouteMode[]).map((rm) => (
                          <button
                            key={rm}
                            type="button"
                            onClick={() => setRouteMode(rm)}
                            className={`rounded-md py-1 text-[11px] font-medium transition ${
                              routeMode === rm
                                ? 'bg-[var(--cv-card)] text-[var(--cv-text)] shadow-xs'
                                : 'text-[var(--cv-text-muted)]'
                            }`}
                          >
                            {rm === 'auto' ? t('route.auto') : t('route.manual')}
                          </button>
                        ))}
                      </div>

                      {routeMode === 'manual' ? (
                        <div className="space-y-2">
                          {enabledProviders.length > 0 && (
                            <div className="flex flex-wrap items-center gap-1">
                              {enabledProviders.map((p) => (
                                <button
                                  key={p.id}
                                  type="button"
                                  onClick={() => setProviderId(p.id)}
                                  className={`rounded-md border px-2 py-0.5 text-[11px] transition ${
                                    activeProvider?.id === p.id
                                      ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                      : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)]'
                                  }`}
                                >
                                  {p.name}
                                </button>
                              ))}
                              <button
                                type="button"
                                disabled={fetchingModelsFor !== null}
                                onClick={() => void handleFetchUpstreamModels(activeProvider?.id)}
                                className="ml-auto inline-flex items-center gap-1 rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-0.5 text-[10px] font-medium text-[var(--cv-accent-text)] transition hover:bg-[var(--cv-hover)] disabled:opacity-50"
                              >
                                <RefreshCw
                                  className={`h-2.5 w-2.5 ${fetchingModelsFor ? 'animate-spin' : ''}`}
                                />
                                <span>
                                  {fetchingModelsFor
                                    ? t('studio.modelFetching')
                                    : t('studio.modelFetchBtn')}
                                </span>
                              </button>
                            </div>
                          )}

                          <div className="relative">
                            <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[var(--cv-text-muted)]" />
                            <input
                              type="text"
                              value={modelId}
                              onChange={(e) => setModelId(e.target.value)}
                              placeholder={t('studio.modelSearchPlaceholder')}
                              className="h-8 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] pl-7 pr-2.5 font-mono text-[11px] text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                            />
                          </div>

                          {fetchModelsErr && (
                            <p className="rounded-md bg-rose-500/10 px-2 py-1 text-[10px] text-rose-500">
                              {fetchModelsErr}
                            </p>
                          )}

                          {(() => {
                            const targetMod: ModelModality =
                              modality === 'agent' ? 'text' : modality
                            const rawUpstream = activeProvider
                              ? fetchedModelsByProvider[activeProvider.id] ?? []
                              : []
                            const { matched: modalityUpstream, total: totalUpstream } =
                              filterModelsByModality(rawUpstream, targetMod)
                            const upstreamPool = showAllUpstreamModels
                              ? rawUpstream
                              : modalityUpstream
                            const q = modelId.trim().toLowerCase()
                            const filteredReg = q
                              ? modalityModels.filter(
                                  (m) =>
                                    m.providerModelId.toLowerCase().includes(q) ||
                                    (m.displayName || '').toLowerCase().includes(q),
                                )
                              : modalityModels
                            const filteredUpstream = q
                              ? upstreamPool.filter((m) => m.toLowerCase().includes(q))
                              : upstreamPool

                            return (
                              <div className="max-h-48 space-y-1 overflow-y-auto pr-0.5">
                                {filteredReg.length > 0 && (
                                  <>
                                    <div className="px-1 text-[10px] font-medium text-[var(--cv-text-muted)]">
                                      {t('studio.modelRegisteredTitle')} ({filteredReg.length})
                                    </div>
                                    {filteredReg.map((m) => {
                                      const selected = modelId.trim() === m.providerModelId
                                      return (
                                        <button
                                          key={`m-reg-${m.id}`}
                                          type="button"
                                          onClick={() => {
                                            setProviderId(m.providerId)
                                            setModelId(m.providerModelId)
                                            setOpenPopover(null)
                                          }}
                                          className={`flex w-full items-center justify-between gap-2 rounded-lg border px-2.5 py-1.5 text-left text-[11px] transition ${
                                            selected
                                              ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                              : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text)] hover:bg-[var(--cv-hover)]'
                                          }`}
                                        >
                                          <div className="min-w-0">
                                            <div className="truncate font-mono text-[11px]">
                                              {m.displayName || m.providerModelId}
                                            </div>
                                            <div className="truncate text-[10px] text-[var(--cv-text-muted)]">
                                              {m.providerName || m.providerModelId} · P{m.priority}
                                            </div>
                                          </div>
                                          {selected && <Check className="h-3.5 w-3.5 shrink-0" />}
                                        </button>
                                      )
                                    })}
                                  </>
                                )}

                                {totalUpstream > 0 && (
                                  <>
                                    <div className="flex items-center justify-between px-1 pt-0.5 text-[10px]">
                                      <span className="font-medium text-[var(--cv-text-muted)]">
                                        {t('studio.modelUpstreamTitle')} (
                                        {showAllUpstreamModels
                                          ? filteredUpstream.length
                                          : `${filteredUpstream.length}/${totalUpstream}`}
                                        )
                                      </span>
                                      <button
                                        type="button"
                                        onClick={() =>
                                          setShowAllUpstreamModels((prev) => !prev)
                                        }
                                        className="font-medium text-[var(--cv-accent-text)] hover:underline"
                                      >
                                        {showAllUpstreamModels
                                          ? t('studio.modelOnlyCurrent')
                                          : `${t('studio.modelShowAll')} (${totalUpstream})`}
                                      </button>
                                    </div>
                                    {filteredUpstream.length > 0 ? (
                                      filteredUpstream.slice(0, 30).map((mid) => {
                                        const selected = modelId.trim() === mid
                                        return (
                                          <button
                                            key={`m-up-${mid}`}
                                            type="button"
                                            onClick={() => {
                                              setModelId(mid)
                                              setOpenPopover(null)
                                            }}
                                            className={`flex w-full items-center justify-between gap-2 rounded-lg border px-2.5 py-1.5 text-left text-[11px] transition ${
                                              selected
                                                ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                                : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text)] hover:bg-[var(--cv-hover)]'
                                            }`}
                                          >
                                            <span className="truncate font-mono text-[11px]">
                                              {mid}
                                            </span>
                                            {selected && <Check className="h-3.5 w-3.5 shrink-0" />}
                                          </button>
                                        )
                                      })
                                    ) : (
                                      <div className="rounded-lg border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-2 text-center text-[10px] text-[var(--cv-text-muted)]">
                                        {t('studio.modelFilteredEmpty')}
                                      </div>
                                    )}
                                  </>
                                )}

                                {filteredReg.length === 0 && totalUpstream === 0 && (
                                  <div className="rounded-lg border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5 text-center">
                                    <p className="text-[10px] leading-relaxed text-[var(--cv-text-muted)]">
                                      {enabledProviders.length === 0
                                        ? t('studio.modelEmptyNoProvider')
                                        : t('studio.modelEmptyFetchHint')}
                                    </p>
                                    <div className="mt-2 flex items-center justify-center">
                                      {enabledProviders.length === 0 ? (
                                        <button
                                          type="button"
                                          onClick={() => {
                                            setOpenPopover(null)
                                            onOpenProviders()
                                          }}
                                          className="inline-flex h-7 items-center gap-1 rounded-md bg-[var(--cv-accent)] px-2.5 text-[10px] font-semibold text-[var(--cv-accent-fg)] hover:bg-[var(--cv-accent-hover)]"
                                        >
                                          <span>{t('studio.setupProvider')}</span>
                                        </button>
                                      ) : (
                                        <button
                                          type="button"
                                          disabled={fetchingModelsFor !== null}
                                          onClick={() =>
                                            void handleFetchUpstreamModels(activeProvider?.id)
                                          }
                                          className="inline-flex h-7 items-center gap-1 rounded-md bg-[var(--cv-accent)] px-2.5 text-[10px] font-semibold text-[var(--cv-accent-fg)] hover:bg-[var(--cv-accent-hover)] disabled:opacity-50"
                                        >
                                          <RefreshCw
                                            className={`h-3 w-3 ${fetchingModelsFor ? 'animate-spin' : ''}`}
                                          />
                                          <span>
                                            {fetchingModelsFor
                                              ? t('studio.modelFetching')
                                              : t('studio.modelFetchBtn')}
                                          </span>
                                        </button>
                                      )}
                                    </div>
                                  </div>
                                )}
                              </div>
                            )
                          })()}
                        </div>
                      ) : (
                        <div className="space-y-1">
                          {modalityModels.length > 0 ? (
                            modalityModels.slice(0, 5).map((m) => (
                              <div
                                key={m.id}
                                className="flex items-center justify-between rounded-lg bg-[var(--cv-well)] px-2.5 py-1.5 text-[11px]"
                              >
                                <span className="truncate font-mono text-[var(--cv-text)]">
                                  {m.providerModelId}
                                </span>
                                <span className="rounded bg-[var(--cv-accent-soft)] px-1 font-mono text-[10px] text-[var(--cv-accent-text)]">
                                  P{m.priority}
                                </span>
                              </div>
                            ))
                          ) : (
                            <p className="text-[11px] text-[var(--cv-text-muted)]">
                              {t('route.autoEmpty')}
                            </p>
                          )}
                        </div>
                      )}
                    </div>
                  )}
              </div>

              {/* 3. Visual Aspect Ratio & Resolution Popover (Image & Video) */}
              {(modality === 'image' || modality === 'video') && (
                <div className="relative">
                  <button
                    type="button"
                    onClick={() =>
                      setOpenPopover((p) => (p === 'ratio' ? null : 'ratio'))
                    }
                    className="inline-flex h-8 items-center gap-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
                  >
                    <Ratio className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
                    <span>{ratioPillLabel}</span>
                  </button>

                  {openPopover === 'ratio' && (
                    <div className="absolute bottom-full left-0 z-40 mb-2 w-80 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-3.5 shadow-2xl">
                      <div className="mb-2 text-[11px] font-semibold text-[var(--cv-text-muted)]">
                        {t('studio.ratioMenuTitle')}
                      </div>
                      <div className="grid grid-cols-5 gap-1.5">
                        {ASPECT_RATIOS.map((r) => {
                          const active = aspectRatio === r.value
                          return (
                            <button
                              key={r.value || 'smart'}
                              type="button"
                              onClick={() => setAspectRatio(r.value)}
                              className={`flex flex-col items-center justify-center gap-1 rounded-lg border py-2 text-[10px] font-medium transition ${
                                active
                                  ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                  : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:border-[var(--cv-text-muted)]'
                              }`}
                            >
                              <span
                                className={`border ${r.boxClass} ${
                                  active
                                    ? 'border-[var(--cv-accent)]'
                                    : 'border-[var(--cv-text-muted)]'
                                }`}
                              />
                              <span>
                                {r.value === '' ? t('studio.ratioSmart') : r.label}
                              </span>
                            </button>
                          )
                        })}
                      </div>

                      <div className="mt-3 text-[11px] font-semibold text-[var(--cv-text-muted)]">
                        {t('studio.resMenuTitle')}
                      </div>
                      {modality === 'image' ? (
                        <div className="mt-1.5 grid grid-cols-3 gap-1.5">
                          {IMAGE_QUALITIES.map((q) => (
                            <button
                              key={q.label}
                              type="button"
                              onClick={() => setImageQuality(q.value)}
                              className={`h-8 rounded-lg border text-xs font-medium transition ${
                                imageQuality === q.value
                                  ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                  : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)]'
                              }`}
                            >
                              {q.label}
                            </button>
                          ))}
                        </div>
                      ) : (
                        <div className="mt-1.5 space-y-2">
                          <div className="grid grid-cols-3 gap-1.5">
                            {VIDEO_RESOLUTIONS.map((res) => (
                              <button
                                key={res}
                                type="button"
                                onClick={() => setVideoRes(res)}
                                className={`h-8 rounded-lg border text-xs font-medium uppercase transition ${
                                  videoRes === res
                                    ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                    : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)]'
                                }`}
                              >
                                {res}
                              </button>
                            ))}
                          </div>
                          <div className="grid grid-cols-2 gap-1.5">
                            {VIDEO_DURATIONS.map((d) => (
                              <button
                                key={d}
                                type="button"
                                onClick={() => setVideoDuration(d)}
                                className={`h-8 rounded-lg border text-xs font-medium transition ${
                                  videoDuration === d
                                    ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                    : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)]'
                                }`}
                              >
                                {d}s
                              </button>
                            ))}
                          </div>
                        </div>
                      )}
                    </div>
                  )}
                </div>
              )}

              {/* 4. Batch Image Count Popover (1 / 2 / 4) */}
              {modality === 'image' && (
                <div className="relative">
                  <button
                    type="button"
                    onClick={() =>
                      setOpenPopover((p) => (p === 'count' ? null : 'count'))
                    }
                    className="inline-flex h-8 items-center gap-1 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
                  >
                    <Grid2x2 className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
                    <span>
                      {imageCount}
                      {t('studio.countUnit')}
                    </span>
                  </button>

                  {openPopover === 'count' && (
                    <div className="absolute bottom-full left-0 z-40 mb-2 w-44 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-2.5 shadow-2xl">
                      <div className="mb-1.5 text-[10px] font-semibold text-[var(--cv-text-muted)]">
                        {t('studio.countMenuTitle')}
                      </div>
                      <div className="grid grid-cols-3 gap-1">
                        {[1, 2, 4].map((n) => (
                          <button
                            key={n}
                            type="button"
                            onClick={() => {
                              setImageCount(n)
                              setOpenPopover(null)
                            }}
                            className={`h-8 rounded-lg text-xs font-semibold transition ${
                              imageCount === n
                                ? 'bg-[var(--cv-accent)] text-[var(--cv-accent-fg)]'
                                : 'bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
                            }`}
                          >
                            {n}
                          </button>
                        ))}
                      </div>
                    </div>
                  )}
                </div>
              )}

              {/* 5. Background Popover (Auto / Opaque / Transparent) */}
              {modality === 'image' && (
                <div className="relative">
                  <button
                    type="button"
                    onClick={() =>
                      setOpenPopover((p) => (p === 'bg' ? null : 'bg'))
                    }
                    className="inline-flex h-8 items-center gap-1 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
                  >
                    <span>{bgPillLabel}</span>
                  </button>

                  {openPopover === 'bg' && (
                    <div className="absolute bottom-full left-0 z-40 mb-2 w-60 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-2.5 shadow-2xl">
                      <div className="mb-1.5 text-[10px] font-semibold text-[var(--cv-text-muted)]">
                        {t('studio.bgMenuTitle')}
                      </div>
                      <div className="grid grid-cols-3 gap-1">
                        {(
                          [
                            { id: 'auto', label: t('studio.bgAuto') },
                            { id: 'opaque', label: t('studio.bgOpaque') },
                            { id: 'transparent', label: t('studio.bgTransparent') },
                          ] as const
                        ).map((opt) => (
                          <button
                            key={opt.id}
                            type="button"
                            onClick={() => {
                              setImageBg(opt.id)
                              setOpenPopover(null)
                            }}
                            className={`h-8 rounded-lg px-1.5 text-[11px] font-medium transition ${
                              imageBg === opt.id
                                ? 'bg-[var(--cv-accent)] text-[var(--cv-accent-fg)]'
                                : 'bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
                            }`}
                          >
                            {opt.label}
                          </button>
                        ))}
                      </div>
                    </div>
                  )}
                </div>
              )}

              {/* 6. Voice Popover (Audio) */}
              {modality === 'audio' && (
                <div className="relative">
                  <button
                    type="button"
                    onClick={() =>
                      setOpenPopover((p) => (p === 'voice' ? null : 'voice'))
                    }
                    className="inline-flex h-8 items-center gap-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)]"
                  >
                    <Mic className="h-3.5 w-3.5 text-amber-500" />
                    <span>
                      {AUDIO_VOICES.find((v) => v.value === audioVoice)
                        ? t(AUDIO_VOICES.find((v) => v.value === audioVoice)!.labelKey)
                        : audioVoice}
                    </span>
                  </button>

                  {openPopover === 'voice' && (
                    <div className="absolute bottom-full left-0 z-40 mb-2 w-56 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-2 shadow-2xl">
                      <div className="space-y-0.5">
                        {AUDIO_VOICES.map((v) => (
                          <button
                            key={v.value}
                            type="button"
                            onClick={() => {
                              setAudioVoice(v.value)
                              setOpenPopover(null)
                            }}
                            className={`flex w-full items-center justify-between rounded-lg px-2.5 py-1.5 text-xs transition ${
                              audioVoice === v.value
                                ? 'bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                : 'text-[var(--cv-text)] hover:bg-[var(--cv-hover)]'
                            }`}
                          >
                            <span>{t(v.labelKey)}</span>
                            <span className="font-mono text-[10px] opacity-60">
                              {v.value}
                            </span>
                          </button>
                        ))}
                      </div>
                    </div>
                  )}
                </div>
              )}
            </div>

            {/* Right Actions: Ask-First Toggle + Demo Try + Submit */}
            <div className="flex items-center gap-1.5">
              {(modality === 'image' || modality === 'video') && (
                <button
                  type="button"
                  onClick={toggleAskFirst}
                  title={t('studio.askFirstTitle')}
                  className={`inline-flex h-8 items-center gap-1.5 rounded-xl border px-2.5 text-xs font-medium transition ${
                    askFirst
                      ? 'border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                      : 'border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]'
                  }`}
                >
                  <MessageSquareText className="h-3.5 w-3.5" />
                  <span className="hidden sm:inline">{t('studio.askFirst')}</span>
                  <span
                    className={`inline-block h-2 w-2 rounded-full ${
                      askFirst ? 'bg-[var(--cv-accent)]' : 'bg-[var(--cv-border)]'
                    }`}
                  />
                </button>
              )}

              <button
                type="button"
                disabled={isBusy}
                onClick={() => void handleDemoRun()}
                className="inline-flex h-8 items-center gap-1 rounded-xl border border-teal-500/35 bg-teal-500/10 px-2.5 text-xs font-medium text-teal-600 transition hover:bg-teal-500/20 disabled:opacity-40 dark:text-teal-400"
              >
                <Sparkles className="h-3.5 w-3.5" />
                <span className="hidden sm:inline">{t('studio.demoTry')}</span>
              </button>

              <button
                type="button"
                disabled={isBusy || !prompt.trim()}
                onClick={() => void handleGenerate()}
                title={t('studio.generate')}
                className="inline-flex h-8 w-8 items-center justify-center rounded-xl bg-[var(--cv-accent)] text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)] disabled:opacity-40"
              >
                {isBusy ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <ArrowUp className="h-4 w-4" />
                )}
              </button>
            </div>
          </div>
        </div>
      </div>

      <DirectorModal
        open={directorModal.open}
        initialTab={directorModal.tab}
        modality={modality === 'video' ? 'video' : 'image'}
        initialPrompt={prompt}
        providers={providers}
        models={models}
        onApply={(refined) => setPrompt(refined)}
        onApplyAndGenerate={(refined) => {
          setPrompt(refined)
          void handleGenerate(refined, true)
        }}
        onClose={() => setDirectorModal((prev) => ({ ...prev, open: false }))}
      />
    </div>
  )
}
