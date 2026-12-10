import { useEffect, useRef, useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import {
  ArrowRight,
  ArrowUp,
  Download,
  Film,
  Image as ImageIcon,
  ImageUp,
  Layers,
  Loader2,
  Maximize2,
  MessageSquareText,
  Mic,
  Plus,
  Sparkles,
  Type,
  X,
} from 'lucide-react'
import {
  createProject,
  getProject,
  listAssets,
  runAudioNodeApi,
  runImageNodeApi,
  streamTextNode,
  submitVideoNodeApi,
  uploadAsset,
  type AssetItem,
  type Project,
  type Provider,
  type RegisteredModel,
  type RouteMode,
  type TaskItem,
} from '../../api/client'
import { Select } from '../../components/Select'
import { useT } from '../../i18n'
import { DirectorModal } from '../director/DirectorModal'
import { useCanvasStore } from '../canvas/store'
import {
  buildDemoAudioBlobUrl,
  buildDemoImageDataUrl,
  buildDemoTextOutput,
} from '../canvas/demo'

type StudioModality = 'image' | 'video' | 'text' | 'audio'

interface StudioResult {
  id: string
  modality: StudioModality
  prompt: string
  model: string
  providerId?: string
  status: 'running' | 'streaming' | 'polling' | 'done' | 'error'
  progress?: number
  text?: string
  assetId?: string
  assetUrl?: string
  taskId?: string
  error?: string
  voice?: string
  refAsset?: AssetItem | null
}

interface QuickStudioProps {
  projectId: string | null
  projects: Project[]
  providers: Provider[]
  models: RegisteredModel[]
  tasks: TaskItem[]
  onOpenProviders: () => void
  onOpenAgent: (initialGoal: string, refAsset: AssetItem | null) => void
  onSwitchProjectAndOpenCanvas: (project: Project) => void
  onGoCanvas: () => void
}

const IMAGE_SIZES = [
  { value: '', labelKey: 'inspector.imageSizeDefault' as const },
  { value: '1024x1024', label: '1:1 (1024)' },
  { value: '1792x1024', label: '16:9' },
  { value: '1024x1792', label: '9:16' },
]

const VIDEO_RATIOS = [
  { value: '', labelKey: 'inspector.imageSizeDefault' as const },
  { value: '16:9', labelKey: 'aspect.16_9' as const },
  { value: '9:16', labelKey: 'aspect.9_16' as const },
  { value: '1:1', labelKey: 'aspect.1_1' as const },
]

const VIDEO_DURATIONS = [
  { value: '0', labelKey: 'inspector.imageSizeDefault' as const },
  { value: '5', label: '5s' },
  { value: '10', label: '10s' },
]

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
  onOpenAgent,
  onSwitchProjectAndOpenCanvas,
  onGoCanvas,
}: QuickStudioProps) {
  const t = useT()
  const queryClient = useQueryClient()
  const openLightbox = useCanvasStore((s) => s.openLightbox)
  const addAssetNode = useCanvasStore((s) => s.addAssetNode)
  const importStudioResultToCanvas = useCanvasStore(
    (s) => s.importStudioResultToCanvas,
  )

  const [modality, setModality] = useState<StudioModality>('image')
  const [prompt, setPrompt] = useState('')
  const [refAsset, setRefAsset] = useState<AssetItem | null>(null)
  const [refUploading, setRefUploading] = useState(false)

  const [routeMode, setRouteMode] = useState<RouteMode>('manual')
  const [providerId, setProviderId] = useState('')
  const [modelId, setModelId] = useState('')
  const [imageSize, setImageSize] = useState('')
  const [videoRatio, setVideoRatio] = useState('')
  const [videoDuration, setVideoDuration] = useState('0')
  const [audioVoice, setAudioVoice] = useState('nova')

  const [result, setResult] = useState<StudioResult | null>(null)
  const [galleryTab, setGalleryTab] = useState<'creations' | 'canvases'>('creations')
  const [directorModal, setDirectorModal] = useState<{
    open: boolean
    tab: 'clarify' | 'refine'
  }>({ open: false, tab: 'clarify' })
  const [askFirst, setAskFirst] = useState<boolean>(() => {
    if (typeof window === 'undefined') return false
    return window.localStorage.getItem('canvloom.studio.askFirst') === '1'
  })
  const toggleAskFirst = () => {
    setAskFirst((prev) => {
      const next = !prev
      window.localStorage.setItem('canvloom.studio.askFirst', next ? '1' : '0')
      return next
    })
  }
  const [creatingCanvas, setCreatingCanvas] = useState(false)

  const refInputRef = useRef<HTMLInputElement>(null)

  const assetsQuery = useQuery({
    queryKey: ['assets'],
    queryFn: listAssets,
  })

  const enabledProviders = providers.filter((p) => p.enabled)
  const activeProvider =
    enabledProviders.find((p) => p.id === providerId) ?? enabledProviders[0]

  const autoMatch = models
    .filter((m) => m.enabled && m.modality === modality)
    .sort((a, b) => a.priority - b.priority)[0]

  // Sync async video task status into the latest studio result card
  useEffect(() => {
    if (!result?.taskId) return
    const matched = tasks.find((tk) => tk.id === result.taskId)
    if (!matched) return
    if (matched.status === 'succeeded') {
      setResult((prev) =>
        prev && prev.taskId === matched.id
          ? {
              ...prev,
              status: 'done',
              progress: 100,
              assetId: matched.outputAssetId,
              assetUrl: matched.outputAssetUrl,
            }
          : prev,
      )
    } else if (matched.status === 'failed' || matched.status === 'canceled') {
      setResult((prev) =>
        prev && prev.taskId === matched.id
          ? {
              ...prev,
              status: 'error',
              error: matched.errorMessage || matched.status,
            }
          : prev,
      )
    } else {
      setResult((prev) =>
        prev && prev.taskId === matched.id
          ? {
              ...prev,
              status: 'polling',
              progress: matched.progress,
            }
          : prev,
      )
    }
  }, [tasks, result?.taskId])

  // Allow Ctrl+V pasting a screenshot directly as Reference Image in Quick Studio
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
          setRefUploading(true)
          try {
            const uploaded = await uploadAsset(file)
            setRefAsset(uploaded)
            void queryClient.invalidateQueries({ queryKey: ['assets'] })
          } finally {
            setRefUploading(false)
          }
          break
        }
      }
    }
    window.addEventListener('paste', handlePaste)
    return () => window.removeEventListener('paste', handlePaste)
  }, [modality, queryClient])

  const handleUploadRef = async (file: File) => {
    if (!file.type.startsWith('image/')) return
    setRefUploading(true)
    try {
      const uploaded = await uploadAsset(file)
      setRefAsset(uploaded)
      void queryClient.invalidateQueries({ queryKey: ['assets'] })
    } finally {
      setRefUploading(false)
    }
  }

  const isBusy =
    result?.status === 'running' ||
    result?.status === 'streaming' ||
    result?.status === 'polling'

  const handleDemoRun = async () => {
    if (isBusy) return
    const sleep = (ms: number) =>
      new Promise<void>((resolve) => window.setTimeout(resolve, ms))
    const trimmed = prompt.trim() || t('studio.chipProductPrompt')
    const id = `studio-demo-${Date.now()}`

    if (modality === 'text') {
      const full = buildDemoTextOutput(t('studio.modeText'), trimmed)
      setResult({
        id,
        modality: 'text',
        prompt: trimmed,
        model: 'demo-llm',
        status: 'streaming',
        text: '',
        refAsset,
      })
      let acc = ''
      for (let i = 0; i < full.length; i += 6) {
        acc += full.slice(i, i + 6)
        setResult((prev) => (prev?.id === id ? { ...prev, text: acc } : prev))
        await sleep(24)
      }
      setResult((prev) =>
        prev?.id === id ? { ...prev, text: full, status: 'done' } : prev,
      )
      return
    }

    if (modality === 'image') {
      setResult({
        id,
        modality: 'image',
        prompt: trimmed,
        model: 'demo-image',
        status: 'running',
        refAsset,
      })
      await sleep(750)
      const url = buildDemoImageDataUrl(t('studio.modeImage'), trimmed)
      setResult((prev) =>
        prev?.id === id ? { ...prev, status: 'done', assetUrl: url } : prev,
      )
      return
    }

    if (modality === 'audio') {
      setResult({
        id,
        modality: 'audio',
        prompt: trimmed,
        model: 'demo-tts',
        voice: audioVoice,
        status: 'running',
      })
      await sleep(600)
      const url = buildDemoAudioBlobUrl()
      setResult((prev) =>
        prev?.id === id ? { ...prev, status: 'done', assetUrl: url } : prev,
      )
      return
    }

    // Video demo simulation
    setResult({
      id,
      modality: 'video',
      prompt: trimmed,
      model: 'demo-video',
      status: 'polling',
      progress: 12,
      refAsset,
    })
    for (const pct of [36, 68, 92, 100]) {
      await sleep(320)
      setResult((prev) =>
        prev?.id === id ? { ...prev, progress: pct } : prev,
      )
    }
    const posterUrl = buildDemoImageDataUrl(t('studio.modeVideo'), trimmed)
    setResult((prev) =>
      prev?.id === id ? { ...prev, status: 'done', assetUrl: posterUrl } : prev,
    )
  }

  const handleGenerate = async (overridePrompt?: string, bypassAskFirst = false) => {
    if (isBusy) return
    const trimmed = (overridePrompt ?? prompt).trim()
    if (!trimmed) return

    if (
      askFirst &&
      !bypassAskFirst &&
      (modality === 'image' || modality === 'video')
    ) {
      setDirectorModal({ open: true, tab: 'clarify' })
      return
    }

    // If user hasn't configured any provider yet and isn't using AUTO with a registered model,
    // gracefully run the zero-key demo preview so they get instant feedback rather than a dead wall.
    if (routeMode === 'manual' && !activeProvider) {
      void handleDemoRun()
      return
    }

    const activeProjectId = projectId || projects[0]?.id
    if (!activeProjectId) return

    const id = `studio-${modality}-${Date.now()}`
    const inputAssetIds = refAsset ? [refAsset.id] : []

    if (modality === 'text') {
      const channel = activeProvider?.channels.find(
        (ch) =>
          (ch.protocolType === 'openai.chat' ||
            ch.protocolType === 'openai.responses' ||
            ch.protocolType === 'anthropic.messages' ||
            ch.protocolType === 'gemini.generate') &&
          ch.enabled,
      )
      setResult({
        id,
        modality: 'text',
        prompt: trimmed,
        model: modelId.trim() || autoMatch?.providerModelId || '',
        providerId: activeProvider?.id,
        status: 'streaming',
        text: '',
        refAsset,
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
          inputAssetIds,
          onDelta: (delta) => {
            acc += delta
            setResult((prev) =>
              prev?.id === id ? { ...prev, text: acc, status: 'streaming' } : prev,
            )
          },
          onDone: (payload) => {
            setResult((prev) =>
              prev?.id === id
                ? { ...prev, text: payload.text || acc, status: 'done' }
                : prev,
            )
          },
          onError: (message) => {
            setResult((prev) =>
              prev?.id === id ? { ...prev, status: 'error', error: message } : prev,
            )
          },
        })
      } catch (err) {
        setResult((prev) =>
          prev?.id === id
            ? { ...prev, status: 'error', error: (err as Error).message }
            : prev,
        )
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
      setResult({
        id,
        modality: 'image',
        prompt: trimmed,
        model: modelId.trim() || autoMatch?.providerModelId || '',
        providerId: activeProvider?.id,
        status: 'running',
        refAsset,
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
          size: imageSize || undefined,
          inputAssetIds,
        })
        setResult((prev) =>
          prev?.id === id
            ? {
                ...prev,
                status: 'done',
                assetId: res.asset.id,
                assetUrl: res.asset.url,
              }
            : prev,
        )
        void queryClient.invalidateQueries({ queryKey: ['assets'] })
      } catch (err) {
        setResult((prev) =>
          prev?.id === id
            ? { ...prev, status: 'error', error: (err as Error).message }
            : prev,
        )
      }
      return
    }

    if (modality === 'audio') {
      const channel = activeProvider?.channels.find(
        (ch) => ch.protocolType === 'openai.audio.speech' && ch.enabled,
      )
      setResult({
        id,
        modality: 'audio',
        prompt: trimmed,
        model: modelId.trim() || autoMatch?.providerModelId || '',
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
        setResult((prev) =>
          prev?.id === id
            ? {
                ...prev,
                status: 'done',
                assetId: res.asset.id,
                assetUrl: res.asset.url,
              }
            : prev,
        )
        void queryClient.invalidateQueries({ queryKey: ['assets'] })
      } catch (err) {
        setResult((prev) =>
          prev?.id === id
            ? { ...prev, status: 'error', error: (err as Error).message }
            : prev,
        )
      }
      return
    }

    // Video async submission
    const channel = activeProvider?.channels.find(
      (ch) =>
        (ch.protocolType === 'openai.videos' ||
          ch.protocolType === 'fal.queue') &&
        ch.enabled,
    )
    setResult({
      id,
      modality: 'video',
      prompt: trimmed,
      model: modelId.trim() || autoMatch?.providerModelId || '',
      providerId: activeProvider?.id,
      status: 'polling',
      progress: 5,
      refAsset,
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
        aspectRatio: videoRatio || undefined,
        durationSec: Number(videoDuration) || undefined,
        inputAssetId: refAsset?.id,
      })
      setResult((prev) =>
        prev?.id === id ? { ...prev, taskId: task.id, progress: task.progress } : prev,
      )
      void queryClient.invalidateQueries({ queryKey: ['tasks'] })
    } catch (err) {
      setResult((prev) =>
        prev?.id === id
          ? { ...prev, status: 'error', error: (err as Error).message }
          : prev,
      )
    }
  }

  const handleSendResultToCanvas = () => {
    if (!result) return
    importStudioResultToCanvas({
      modality: result.modality,
      prompt: result.prompt,
      model: result.model,
      providerId: result.providerId,
      outputText: result.text,
      assetId: result.assetId,
      assetUrl: result.assetUrl,
      voice: result.voice,
      refAsset: result.refAsset
        ? {
            id: result.refAsset.id,
            url: result.refAsset.url,
            fileName: result.refAsset.fileName,
            mimeType: result.refAsset.mimeType,
          }
        : null,
    })
    onGoCanvas()
  }

  const chips: {
    label: string
    modality: StudioModality
    prompt: string
  }[] = [
    {
      label: t('studio.chipProduct'),
      modality: 'image',
      prompt: t('studio.chipProductPrompt'),
    },
    {
      label: t('studio.chipImg2Video'),
      modality: 'video',
      prompt: t('studio.chipImg2VideoPrompt'),
    },
    {
      label: t('studio.chipPoster'),
      modality: 'image',
      prompt: t('studio.chipPosterPrompt'),
    },
    {
      label: t('studio.chipVoiceover'),
      modality: 'audio',
      prompt: t('studio.chipVoiceoverPrompt'),
    },
    {
      label: t('studio.chipVision'),
      modality: 'text',
      prompt: t('studio.chipVisionPrompt'),
    },
  ]

  const placeholderForModality =
    modality === 'image'
      ? t('studio.placeholderImage')
      : modality === 'video'
        ? t('studio.placeholderVideo')
        : modality === 'text'
          ? t('studio.placeholderText')
          : t('studio.placeholderAudio')

  const recentAssets = (assetsQuery.data ?? []).slice(0, 12)

  return (
    <div className="flex-1 overflow-y-auto bg-[var(--cv-canvas)] px-4 py-8 sm:px-8">
      <div className="mx-auto max-w-4xl">
        {/* Hero Greeting */}
        <div className="mb-6 text-center">
          <h1 className="text-2xl font-semibold tracking-tight text-[var(--cv-text)] sm:text-3xl">
            {t('studio.greeting')}
          </h1>
          <p className="mt-2 text-xs text-[var(--cv-text-muted)] sm:text-sm">
            {t('studio.subtitle')}
          </p>
        </div>

        {/* Unified Multimodal Composer Card */}
        <div
          className="rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-surface)] p-4 shadow-lg"
          onDragOver={(e) => {
            if (modality !== 'audio' && e.dataTransfer.types.includes('Files')) {
              e.preventDefault()
            }
          }}
          onDrop={(e) => {
            if (modality === 'audio') return
            const f = e.dataTransfer.files?.[0]
            if (f && f.type.startsWith('image/')) {
              e.preventDefault()
              void handleUploadRef(f)
            }
          }}
        >
          <input
            ref={refInputRef}
            type="file"
            accept="image/*"
            className="hidden"
            onChange={(e) => {
              const f = e.target.files?.[0]
              e.target.value = ''
              if (f) void handleUploadRef(f)
            }}
          />

          {/* Top Row: Optional Reference Image + Prompt Textarea */}
          <div className="flex items-start gap-3">
            {modality !== 'audio' && (
              <div className="shrink-0">
                {refAsset ? (
                  <div className="group relative h-20 w-20 overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)]">
                    <img
                      src={refAsset.url}
                      alt={refAsset.fileName}
                      onClick={() =>
                        openLightbox({
                          type: 'image',
                          url: refAsset.url,
                          title: refAsset.fileName,
                          fileName: refAsset.fileName,
                        })
                      }
                      className="h-full w-full cursor-zoom-in object-cover"
                    />
                    <button
                      type="button"
                      onClick={() => setRefAsset(null)}
                      className="absolute right-1 top-1 inline-flex h-5 w-5 items-center justify-center rounded-full bg-black/65 text-white opacity-0 transition group-hover:opacity-100"
                    >
                      <X className="h-3 w-3" />
                    </button>
                  </div>
                ) : (
                  <button
                    type="button"
                    disabled={refUploading}
                    onClick={() => refInputRef.current?.click()}
                    title={t('studio.refImageTip')}
                    className="flex h-20 w-20 flex-col items-center justify-center gap-1 rounded-xl border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-muted)] transition hover:border-teal-500 hover:text-[var(--cv-text)]"
                  >
                    {refUploading ? (
                      <Loader2 className="h-4 w-4 animate-spin text-teal-500" />
                    ) : (
                      <>
                        <ImageUp className="h-4 w-4 opacity-70" />
                        <span className="text-[10px] font-medium">
                          {t('studio.refImageAdd')}
                        </span>
                      </>
                    )}
                  </button>
                )}
              </div>
            )}

            <textarea
              rows={3}
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
              onKeyDown={(e) => {
                if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
                  e.preventDefault()
                  void handleGenerate()
                }
              }}
              placeholder={placeholderForModality}
              className="min-h-[80px] w-full resize-none bg-transparent text-sm leading-relaxed text-[var(--cv-text)] placeholder:text-[var(--cv-text-muted)] outline-none"
            />
          </div>

          {/* Bottom Controls Row */}
          <div className="mt-3 flex flex-wrap items-center justify-between gap-2 border-t border-[var(--cv-border)] pt-3">
            <div className="flex flex-wrap items-center gap-2">
              {/* Modality Switcher Pills */}
              <div className="inline-flex items-center rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-0.5">
                {(
                  [
                    { id: 'image', icon: ImageIcon, label: t('studio.modeImage'), color: 'text-sky-500' },
                    { id: 'video', icon: Film, label: t('studio.modeVideo'), color: 'text-violet-500' },
                    { id: 'text', icon: Type, label: t('studio.modeText'), color: 'text-emerald-500' },
                    { id: 'audio', icon: Mic, label: t('studio.modeAudio'), color: 'text-amber-500' },
                  ] as const
                ).map((item) => {
                  const Icon = item.icon
                  const active = modality === item.id
                  return (
                    <button
                      key={item.id}
                      type="button"
                      onClick={() => setModality(item.id)}
                      className={`inline-flex h-7 items-center gap-1.5 rounded-lg px-2.5 text-xs font-medium transition ${
                        active
                          ? 'bg-[var(--cv-card)] text-[var(--cv-text)] shadow-xs'
                          : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                      }`}
                    >
                      <Icon className={`h-3.5 w-3.5 ${active ? item.color : ''}`} />
                      <span>{item.label}</span>
                    </button>
                  )
                })}
              </div>

              {/* Modality-specific Quick Parameter */}
              {modality === 'image' && (
                <div className="w-28">
                  <Select
                    value={imageSize}
                    options={IMAGE_SIZES.map((s) => ({
                      value: s.value,
                      label: 'labelKey' in s && s.labelKey ? t(s.labelKey) : s.label,
                    }))}
                    onChange={setImageSize}
                  />
                </div>
              )}

              {modality === 'video' && (
                <>
                  <div className="w-28">
                    <Select
                      value={videoRatio}
                      options={VIDEO_RATIOS.map((r) => ({
                        value: r.value,
                        label: t(r.labelKey),
                      }))}
                      onChange={setVideoRatio}
                    />
                  </div>
                  <div className="w-24">
                    <Select
                      value={videoDuration}
                      options={VIDEO_DURATIONS.map((d) => ({
                        value: d.value,
                        label: 'labelKey' in d && d.labelKey ? t(d.labelKey) : d.label,
                      }))}
                      onChange={setVideoDuration}
                    />
                  </div>
                </>
              )}

              {modality === 'audio' && (
                <div className="w-32">
                  <Select
                    value={audioVoice}
                    options={AUDIO_VOICES.map((v) => ({
                      value: v.value,
                      label: t(v.labelKey),
                      description: v.value,
                    }))}
                    onChange={setAudioVoice}
                  />
                </div>
              )}

              {/* Provider & Model compact controls when providers exist */}
              {enabledProviders.length > 0 && (
                <>
                  <div className="w-32">
                    <Select
                      value={routeMode === 'auto' ? '__auto__' : (activeProvider?.id ?? '')}
                      options={[
                        { value: '__auto__', label: t('route.auto') },
                        ...enabledProviders.map((p) => ({
                          value: p.id,
                          label: p.name,
                        })),
                      ]}
                      onChange={(val) => {
                        if (val === '__auto__') {
                          setRouteMode('auto')
                        } else {
                          setRouteMode('manual')
                          setProviderId(val)
                        }
                      }}
                    />
                  </div>
                  {routeMode === 'manual' && (
                    <input
                      type="text"
                      value={modelId}
                      onChange={(e) => setModelId(e.target.value)}
                      placeholder={t('inspector.modelPlaceholder')}
                      className="h-9 w-36 rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 font-mono text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                    />
                  )}
                </>
              )}
            </div>

            {/* Right Actions: AI Clarify + Ask-First Toggle + Demo / Submit */}
            <div className="flex flex-wrap items-center gap-1.5">
              {(modality === 'image' || modality === 'video') && (
                <>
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
                    <span>{t('studio.askFirst')}</span>
                    <span
                      className={`inline-block h-2 w-2 rounded-full ${
                        askFirst ? 'bg-[var(--cv-accent)]' : 'bg-[var(--cv-border)]'
                      }`}
                    />
                  </button>
                  <button
                    type="button"
                    onClick={() => setDirectorModal({ open: true, tab: 'clarify' })}
                    className="inline-flex h-8 items-center gap-1 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
                  >
                    <Sparkles className="h-3.5 w-3.5 text-[var(--cv-accent)]" />
                    <span className="hidden sm:inline">{t('director.btnClarify')}</span>
                  </button>
                </>
              )}

              <button
                type="button"
                disabled={isBusy}
                onClick={() => void handleDemoRun()}
                className="inline-flex h-8 items-center gap-1 rounded-xl border border-teal-500/35 bg-teal-500/10 px-2.5 text-xs font-medium text-teal-600 transition hover:bg-teal-500/20 disabled:opacity-40 dark:text-teal-400"
              >
                <Sparkles className="h-3.5 w-3.5" />
                <span>{t('studio.demoTry')}</span>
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

          {/* Gentle hint when no API Key is configured yet */}
          {enabledProviders.length === 0 && (
            <div className="mt-2.5 flex flex-wrap items-center gap-1.5 text-[11px] text-[var(--cv-text-muted)]">
              <span>{t('studio.noProviderHint')}</span>
              <button
                type="button"
                onClick={onOpenProviders}
                className="font-medium text-[var(--cv-accent-text)] underline underline-offset-2 hover:opacity-80"
              >
                {t('studio.setupProvider')}
              </button>
              <span>{t('studio.or')}</span>
              <button
                type="button"
                onClick={() => void handleDemoRun()}
                className="font-medium text-teal-600 underline underline-offset-2 hover:opacity-80 dark:text-teal-400"
              >
                {t('studio.demoTry')}
              </button>
            </div>
          )}
        </div>

        {/* Quick Scene Chips + Prompt-to-Canvas Agent Entry */}
        <div className="mt-3.5 flex flex-wrap items-center justify-center gap-2">
          <button
            type="button"
            onClick={() => onOpenAgent(prompt.trim(), refAsset)}
            className="rounded-full border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-3.5 py-1 text-xs font-semibold text-[var(--cv-accent-text)] transition hover:opacity-85"
          >
            {t('agent.studioBannerBtn')}
          </button>
          {chips.map((chip) => (
            <button
              key={chip.label}
              type="button"
              onClick={() => {
                setModality(chip.modality)
                setPrompt(chip.prompt)
              }}
              className="rounded-full border border-[var(--cv-border)] bg-[var(--cv-surface)] px-3 py-1 text-xs text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
            >
              {chip.label}
            </button>
          ))}
        </div>

        {/* Live Generation Result Card */}
        {result && (
          <div className="mt-6 rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-surface)] p-4 shadow-sm">
            <div className="mb-3 flex items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <span className="text-xs font-semibold text-[var(--cv-text)]">
                  {t('studio.latestResult')}
                </span>
                {result.model && (
                  <span className="rounded bg-[var(--cv-well)] px-1.5 py-0.5 font-mono text-[10px] text-[var(--cv-text-muted)]">
                    {result.model}
                  </span>
                )}
              </div>

              <button
                type="button"
                onClick={handleSendResultToCanvas}
                className="inline-flex h-7 items-center gap-1.5 rounded-lg bg-[var(--cv-accent-soft)] px-2.5 text-xs font-medium text-[var(--cv-accent-text)] transition hover:opacity-85"
              >
                <Layers className="h-3.5 w-3.5" />
                <span>{t('studio.sendToCanvas')}</span>
                <ArrowRight className="h-3 w-3" />
              </button>
            </div>

            {result.status === 'error' ? (
              <p className="rounded-xl bg-rose-500/10 px-3 py-2.5 text-xs text-rose-500">
                {result.error}
              </p>
            ) : result.modality === 'text' ? (
              <div className="whitespace-pre-wrap rounded-xl bg-[var(--cv-well)] p-3.5 text-xs leading-relaxed text-[var(--cv-text)]">
                {result.text || t('node.streaming')}
              </div>
            ) : result.modality === 'image' ? (
              result.assetUrl ? (
                <div className="group relative overflow-hidden rounded-xl bg-[var(--cv-well)]">
                  <img
                    src={result.assetUrl}
                    alt={result.prompt}
                    onClick={() =>
                      openLightbox({
                        type: 'image',
                        url: result.assetUrl!,
                        title: result.prompt.slice(0, 48),
                        fileName: 'generated.png',
                      })
                    }
                    className="max-h-[420px] w-full cursor-zoom-in object-contain"
                  />
                  <div className="absolute right-3 top-3 flex items-center gap-1.5 opacity-0 transition group-hover:opacity-100">
                    <button
                      type="button"
                      onClick={() =>
                        openLightbox({
                          type: 'image',
                          url: result.assetUrl!,
                          title: result.prompt.slice(0, 48),
                          fileName: 'generated.png',
                        })
                      }
                      className="inline-flex h-8 w-8 items-center justify-center rounded-full bg-black/60 text-white backdrop-blur-sm hover:bg-black/80"
                    >
                      <Maximize2 className="h-3.5 w-3.5" />
                    </button>
                    <a
                      href={result.assetUrl}
                      download="generated.png"
                      className="inline-flex h-8 w-8 items-center justify-center rounded-full bg-black/60 text-white backdrop-blur-sm hover:bg-black/80"
                    >
                      <Download className="h-3.5 w-3.5" />
                    </a>
                  </div>
                </div>
              ) : (
                <div className="flex h-44 items-center justify-center gap-2 rounded-xl bg-[var(--cv-well)] text-xs text-[var(--cv-text-muted)]">
                  <Loader2 className="h-4 w-4 animate-spin text-sky-500" />
                  <span>{t('studio.generating')}</span>
                </div>
              )
            ) : result.modality === 'audio' ? (
              result.assetUrl ? (
                <div className="rounded-xl bg-[var(--cv-well)] p-3">
                  <audio controls src={result.assetUrl} className="w-full" />
                </div>
              ) : (
                <div className="flex h-20 items-center justify-center gap-2 rounded-xl bg-[var(--cv-well)] text-xs text-[var(--cv-text-muted)]">
                  <Loader2 className="h-4 w-4 animate-spin text-amber-500" />
                  <span>{t('studio.generating')}</span>
                </div>
              )
            ) : result.status === 'polling' ? (
              <div className="flex h-36 flex-col items-center justify-center gap-2.5 rounded-xl bg-[var(--cv-well)] px-8">
                <div className="flex items-center gap-2 text-xs text-violet-500">
                  <Loader2 className="h-4 w-4 animate-spin" />
                  <span>
                    {t('tasks.status.polling')} {result.progress ?? 0}%
                  </span>
                </div>
                <div className="h-1.5 w-full max-w-sm overflow-hidden rounded-full bg-[var(--cv-border)]">
                  <div
                    className="h-full rounded-full bg-violet-500 transition-all"
                    style={{ width: `${Math.max(8, result.progress ?? 8)}%` }}
                  />
                </div>
              </div>
            ) : result.assetUrl ? (
              <div className="overflow-hidden rounded-xl bg-[var(--cv-well)]">
                {result.assetUrl.startsWith('data:image/') ? (
                  <img
                    src={result.assetUrl}
                    alt={result.prompt}
                    onClick={() =>
                      openLightbox({
                        type: 'image',
                        url: result.assetUrl!,
                        title: result.prompt.slice(0, 48),
                      })
                    }
                    className="max-h-[420px] w-full cursor-zoom-in object-contain"
                  />
                ) : (
                  <video
                    controls
                    src={result.assetUrl}
                    className="max-h-[420px] w-full"
                  />
                )}
              </div>
            ) : null}
          </div>
        )}

        {/* Recent Creations & My Canvases Section */}
        <div className="mt-8">
          <div className="mb-3 flex items-center justify-between border-b border-[var(--cv-border)] pb-2">
            <div className="flex items-center gap-4">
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
          </div>

          {galleryTab === 'creations' ? (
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
                      <div className="relative h-32 bg-[var(--cv-well)]">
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
                          title={t('studio.openInCanvas')}
                          className="absolute bottom-2 right-2 rounded-lg bg-black/65 px-2 py-1 text-[10px] font-medium text-white opacity-0 backdrop-blur-sm transition hover:bg-black/85 group-hover:opacity-100"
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
