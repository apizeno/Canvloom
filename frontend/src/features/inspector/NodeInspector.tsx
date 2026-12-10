import { useEffect, useRef, useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Check,
  Clock,
  Download,
  ImageUp,
  Loader2,
  MessageSquareText,
  Paintbrush,
  Play,
  Plus,
  Sparkles,
  Square,
  Trash2,
  Upload,
  Video,
  X,
} from 'lucide-react'
import {
  fetchProviderModels,
  importAsset,
  listNodeRuns,
  uploadAsset,
  type Provider,
  type RegisteredModel,
  type RouteMode,
} from '../../api/client'
import { Select } from '../../components/Select'
import { DirectorModal } from '../director/DirectorModal'
import { MaskEditorModal } from '../inpaint/MaskEditorModal'
import { useT } from '../../i18n'
import {
  useCanvasStore,
  type AudioGenNodeData,
  type ImageGenNodeData,
  type MediaInputNodeData,
  type TextGenNodeData,
  type VideoGenNodeData,
} from '../canvas/store'
import { collectUpstreamInputs } from '../canvas/workflow'

interface NodeInspectorProps {
  providers: Provider[]
  models: RegisteredModel[]
  onOpenProviders: () => void
  onOpenModels: () => void
}

const IMAGE_SIZES = [
  { value: '', labelKey: 'inspector.imageSizeDefault' as const },
  { value: '1024x1024', label: '1024 × 1024' },
  { value: '1024x1792', label: '1024 × 1792 (9:16)' },
  { value: '1792x1024', label: '1792 × 1024 (16:9)' },
  { value: '512x512', label: '512 × 512' },
]

const AUDIO_VOICES = [
  { value: 'alloy', labelKey: 'voice.alloy' as const },
  { value: 'echo', labelKey: 'voice.echo' as const },
  { value: 'fable', labelKey: 'voice.fable' as const },
  { value: 'onyx', labelKey: 'voice.onyx' as const },
  { value: 'nova', labelKey: 'voice.nova' as const },
  { value: 'shimmer', labelKey: 'voice.shimmer' as const },
]

const AUDIO_FORMATS = [
  { value: 'mp3', label: 'MP3' },
  { value: 'wav', label: 'WAV' },
  { value: 'opus', label: 'OPUS' },
]

const VIDEO_ASPECT_RATIOS = [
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

const VIDEO_RESOLUTIONS = [
  { value: '', labelKey: 'inspector.imageSizeDefault' as const },
  { value: '480p', label: '480p' },
  { value: '720p', label: '720p (HD)' },
  { value: '1080p', label: '1080p (FHD)' },
  { value: '4k', label: '4K (UHD)' },
]

const VIDEO_FPS_OPTIONS = [
  { value: '0', labelKey: 'inspector.imageSizeDefault' as const },
  { value: '24', label: '24 fps' },
  { value: '30', label: '30 fps' },
  { value: '60', label: '60 fps' },
]

const VIDEO_CAMERA_PRESETS = [
  { value: '', labelKey: 'video.camDefault' as const },
  { value: 'dolly_in', labelKey: 'video.camDollyIn' as const },
  { value: 'dolly_out', labelKey: 'video.camDollyOut' as const },
  { value: 'orbit', labelKey: 'video.camOrbit' as const },
  { value: 'pan_right', labelKey: 'video.camPan' as const },
  { value: 'crane_up', labelKey: 'video.camCraneUp' as const },
  { value: 'static', labelKey: 'video.camStatic' as const },
]

export function NodeInspector({
  providers,
  models,
  onOpenProviders,
  onOpenModels,
}: NodeInspectorProps) {
  const t = useT()
  const queryClient = useQueryClient()
  const projectId = useCanvasStore((s) => s.projectId)
  const selectedNodeId = useCanvasStore((s) => s.selectedNodeId)
  const nodes = useCanvasStore((s) => s.nodes)
  const edges = useCanvasStore((s) => s.edges)
  const subjects = useCanvasStore((s) => s.subjects)
  const lastRunVersion = useCanvasStore((s) => s.lastRunVersion)
  const setSelectedNodeId = useCanvasStore((s) => s.setSelectedNodeId)
  const openLightbox = useCanvasStore((s) => s.openLightbox)
  const pushHistory = useCanvasStore((s) => s.pushHistory)
  const updateNodeData = useCanvasStore((s) => s.updateNodeData)
  const deleteNode = useCanvasStore((s) => s.deleteNode)
  const runTextNode = useCanvasStore((s) => s.runTextNode)
  const stopTextNode = useCanvasStore((s) => s.stopTextNode)
  const runImageNode = useCanvasStore((s) => s.runImageNode)
  const runAudioNode = useCanvasStore((s) => s.runAudioNode)
  const runVideoNode = useCanvasStore((s) => s.runVideoNode)

  const [fetchedModels, setFetchedModels] = useState<string[]>([])
  const [fetchingModels, setFetchingModels] = useState(false)
  const [fetchModelsErr, setFetchModelsErr] = useState('')
  const [modelsMenuOpen, setModelsMenuOpen] = useState(false)
  const [directorModal, setDirectorModal] = useState<{
    open: boolean
    tab: 'clarify' | 'refine'
    modality: 'video' | 'image'
  }>({ open: false, tab: 'clarify', modality: 'video' })
  const modelBoxRef = useRef<HTMLDivElement>(null)
  const refUploadInputRef = useRef<HTMLInputElement>(null)
  const lastFrameInputRef = useRef<HTMLInputElement>(null)
  const [refUploading, setRefUploading] = useState(false)
  const [lastFrameUploading, setLastFrameUploading] = useState(false)
  const [maskEditorOpen, setMaskEditorOpen] = useState(false)
  const [refImportInput, setRefImportInput] = useState('')
  const [refImportErr, setRefImportErr] = useState('')

  const node = nodes.find((n) => n.id === selectedNodeId)
  const isText = node?.type === 'textGen'
  const isImage = node?.type === 'imageGen'
  const isAudio = node?.type === 'audioGen'
  const isVideo = node?.type === 'videoGen'
  const isMediaInput = node?.type === 'mediaInput'
  const isRunnable = isText || isImage || isAudio || isVideo
  const upstreamInputs = node ? collectUpstreamInputs(node.id, nodes, edges) : []
  const upstreamImages = upstreamInputs.filter(
    (u) => u.modality === 'image' && u.assetUrl,
  )

  const runsQuery = useQuery({
    queryKey: ['nodeRuns', projectId, selectedNodeId, lastRunVersion],
    queryFn: () => listNodeRuns(projectId!, selectedNodeId!),
    enabled: Boolean(projectId && selectedNodeId && isRunnable),
  })

  useEffect(() => {
    if (!modelsMenuOpen) return
    const handleOutside = (e: MouseEvent) => {
      if (
        modelBoxRef.current &&
        !modelBoxRef.current.contains(e.target as Node)
      ) {
        setModelsMenuOpen(false)
      }
    }
    const handleEsc = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setModelsMenuOpen(false)
    }
    document.addEventListener('mousedown', handleOutside)
    document.addEventListener('keydown', handleEsc)
    return () => {
      document.removeEventListener('mousedown', handleOutside)
      document.removeEventListener('keydown', handleEsc)
    }
  }, [modelsMenuOpen])

  useEffect(() => {
    setRefImportErr('')
    setRefImportInput('')
  }, [selectedNodeId])

  useEffect(() => {
    if (!isMediaInput || !node) return
    const handlePaste = async (e: ClipboardEvent) => {
      const target = e.target as HTMLElement | null
      if (
        target &&
        (target.tagName === 'INPUT' ||
          target.tagName === 'TEXTAREA' ||
          target.isContentEditable)
      ) {
        return
      }
      const items = e.clipboardData?.items
      if (!items) return
      for (const item of Array.from(items)) {
        if (item.type.startsWith('image/')) {
          const file = item.getAsFile()
          if (!file) continue
          e.preventDefault()
          setRefImportErr('')
          setRefUploading(true)
          try {
            const asset = await uploadAsset(file)
            const cur = node.data as MediaInputNodeData
            updateNodeData(node.id, {
              assetId: asset.id,
              assetUrl: asset.url,
              fileName: asset.fileName,
              mimeType: asset.mimeType,
              label: cur.label || asset.fileName,
            })
            void queryClient.invalidateQueries({ queryKey: ['assets'] })
          } catch (err) {
            setRefImportErr((err as Error).message || 'Paste upload failed')
          } finally {
            setRefUploading(false)
          }
          break
        }
      }
    }
    window.addEventListener('paste', handlePaste)
    return () => window.removeEventListener('paste', handlePaste)
  }, [isMediaInput, node, queryClient, updateNodeData])

  if (!node) return null

  const textData = isText ? (node.data as TextGenNodeData) : null
  const imageData = isImage ? (node.data as ImageGenNodeData) : null
  const audioData = isAudio ? (node.data as AudioGenNodeData) : null
  const videoData = isVideo ? (node.data as VideoGenNodeData) : null
  const mediaInputData = isMediaInput ? (node.data as MediaInputNodeData) : null

  const currentProviderId =
    textData?.providerId ??
    imageData?.providerId ??
    audioData?.providerId ??
    videoData?.providerId
  const currentChannelId =
    textData?.channelId ??
    imageData?.channelId ??
    audioData?.channelId ??
    videoData?.channelId
  const currentModel =
    textData?.model ??
    imageData?.model ??
    audioData?.model ??
    videoData?.model ??
    ''

  const currentRouteMode: RouteMode =
    textData?.routeMode ??
    imageData?.routeMode ??
    audioData?.routeMode ??
    videoData?.routeMode ??
    'manual'

  const autoMatch = models
    .filter((m) => m.enabled && m.modality === node.data.modality)
    .sort((a, b) => a.priority - b.priority)[0]

  const activeProvider =
    providers.find((p) => p.id === currentProviderId) ??
    providers.find((p) => p.enabled)

  const handleFetchModels = async () => {
    if (!activeProvider) {
      setFetchModelsErr(t('inspector.fetchModelsNeedProvider'))
      return
    }
    setFetchingModels(true)
    setFetchModelsErr('')
    try {
      const channelId = currentChannelId || activeProvider.channels[0]?.id
      const res = await fetchProviderModels(activeProvider.id, channelId)
      const list = res.models ?? []
      setFetchedModels(list)
      if (list.length === 0) {
        setFetchModelsErr(t('inspector.fetchModelsEmpty'))
        setModelsMenuOpen(false)
      } else {
        setModelsMenuOpen(true)
      }
    } catch (err) {
      setFetchModelsErr((err as Error).message)
      setModelsMenuOpen(false)
    } finally {
      setFetchingModels(false)
    }
  }

  const filterTerm = currentModel.trim().toLowerCase()
  const filteredModels = filterTerm
    ? fetchedModels.filter((m) => m.toLowerCase().includes(filterTerm))
    : fetchedModels

  return (
    <aside className="flex h-full w-[340px] shrink-0 flex-col border-l border-[var(--cv-border)] bg-[var(--cv-surface)]">
      <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-4 py-3">
        <div>
          <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--cv-text)]">
            {t('inspector.title')}
          </h2>
          <p className="text-[11px] text-[var(--cv-text-muted)]">{node.id}</p>
        </div>
        <div className="flex items-center gap-1">
          <button
            type="button"
            onClick={() => deleteNode(node.id)}
            className="rounded p-1.5 text-[var(--cv-text-muted)] transition hover:bg-rose-500/10 hover:text-rose-500"
            title={t('inspector.deleteNode')}
          >
            <Trash2 className="h-3.5 w-3.5" />
          </button>
          <button
            type="button"
            onClick={() => setSelectedNodeId(null)}
            className="rounded p-1.5 text-[var(--cv-text-muted)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>
      </div>

      <div className="flex-1 space-y-4 overflow-y-auto p-4">
        <div>
          <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
            {t('inspector.label')}
          </label>
          <input
            type="text"
            value={String(node.data.label ?? '')}
            onChange={(e) => updateNodeData(node.id, { label: e.target.value })}
            placeholder={t('inspector.labelPlaceholder')}
            className="h-9 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
          />
        </div>

        {isRunnable ? (
          <>
            {/* Connected Upstream Inputs Banner */}
            {upstreamInputs.length > 0 && (
              <div className="rounded-lg border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] p-2.5 text-xs">
                <div className="mb-1.5 flex items-center justify-between gap-2">
                  <div className="flex items-center gap-1.5">
                    <span className="text-[11px] font-semibold text-[var(--cv-accent-text)]">
                      {t('workflow.upstreamTitle')} ({upstreamInputs.length})
                    </span>
                    {upstreamImages.length > 0 && !isAudio && (
                      <span className="rounded bg-teal-500/15 px-1.5 py-0.5 text-[10px] font-medium text-teal-600 dark:text-teal-400">
                        {isText
                          ? t('workflow.modeVision')
                          : isImage
                            ? t('workflow.modeImg2Img')
                            : t('workflow.modeImg2Video')}
                      </span>
                    )}
                  </div>
                  <button
                    type="button"
                    onClick={() => {
                      const field = isAudio ? 'input' : 'prompt'
                      const cur = isAudio
                        ? (audioData?.input ?? '')
                        : isImage
                          ? (imageData?.prompt ?? '')
                          : isVideo
                            ? (videoData?.prompt ?? '')
                            : (textData?.prompt ?? '')
                      const next = cur
                        ? `${cur}\n{{upstream}}`
                        : '{{upstream}}'
                      updateNodeData(node.id, { [field]: next })
                    }}
                    className="rounded bg-[var(--cv-card)] px-1.5 py-0.5 font-mono text-[10px] text-[var(--cv-accent-text)] transition hover:opacity-85"
                  >
                    {t('workflow.insertUpstream')}
                  </button>
                </div>
                {upstreamImages.length > 0 && !isAudio && (
                  <div className="mb-2 flex flex-wrap gap-1.5">
                    {upstreamImages.map((img) => (
                      <img
                        key={img.nodeId}
                        src={img.assetUrl}
                        alt={img.label}
                        title={img.label}
                        onClick={() =>
                          openLightbox({
                            type: 'image',
                            url: img.assetUrl!,
                            title: img.label,
                          })
                        }
                        className="h-10 w-10 cursor-zoom-in rounded-md border border-[var(--cv-border)] object-cover transition hover:opacity-85"
                      />
                    ))}
                  </div>
                )}
                <div className="space-y-1">
                  {upstreamInputs.map((up) => (
                    <div
                      key={up.nodeId}
                      className="flex items-center justify-between gap-2 text-[11px]"
                    >
                      <span className="truncate text-[var(--cv-text)]">
                        ← {up.label}
                      </span>
                      <span className="shrink-0 font-mono text-[10px] text-[var(--cv-text-muted)]">
                        {up.text || up.assetUrl
                          ? t('workflow.upstreamReady')
                          : t('workflow.upstreamEmpty')}
                      </span>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {/* Route Mode Switcher (Manual vs AUTO Priority) */}
            <div>
              <div className="mb-1.5 flex items-center justify-between">
                <label className="text-[11px] font-medium text-[var(--cv-text-muted)]">
                  {t('route.mode')}
                </label>
                <button
                  type="button"
                  onClick={onOpenModels}
                  className="inline-flex items-center gap-1 text-[11px] font-medium text-[var(--cv-accent-text)] hover:opacity-80"
                >
                  <Plus className="h-3 w-3" />
                  <span>{t('nav.models')}</span>
                </button>
              </div>
              <div className="grid grid-cols-2 gap-1.5 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] p-1">
                {(['manual', 'auto'] as RouteMode[]).map((mode) => {
                  const active = currentRouteMode === mode
                  return (
                    <button
                      key={mode}
                      type="button"
                      onClick={() => updateNodeData(node.id, { routeMode: mode })}
                      className={`rounded-md py-1 text-xs font-medium transition ${
                        active
                          ? 'bg-[var(--cv-card)] text-[var(--cv-text)] shadow-xs'
                          : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                      }`}
                    >
                      {mode === 'manual' ? t('route.manual') : t('route.auto')}
                    </button>
                  )
                })}
              </div>
            </div>

            {currentRouteMode === 'auto' ? (
              <div className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-3 text-xs">
                {autoMatch ? (
                  <>
                    <div className="text-[11px] text-[var(--cv-text-muted)]">
                      {t('route.autoHint')}
                    </div>
                    <div className="mt-1.5 flex items-center gap-1.5">
                      <span className="rounded bg-[var(--cv-accent-soft)] px-1.5 py-0.5 font-mono text-[10px] font-semibold text-[var(--cv-accent-text)]">
                        P{autoMatch.priority}
                      </span>
                      <span className="truncate font-mono text-xs font-semibold text-[var(--cv-text)]">
                        {autoMatch.providerModelId}
                      </span>
                    </div>
                    <div className="mt-0.5 text-[11px] text-[var(--cv-text-muted)]">
                      {autoMatch.providerName || autoMatch.providerId}
                    </div>
                  </>
                ) : (
                  <button
                    type="button"
                    onClick={onOpenModels}
                    className="w-full text-left text-[11px] leading-relaxed text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]"
                  >
                    {t('route.autoEmpty')}
                  </button>
                )}
              </div>
            ) : (
              <>
                {/* Shared Provider Selector */}
            <div>
              <div className="mb-1.5 flex items-center justify-between">
                <label className="text-[11px] font-medium text-[var(--cv-text-muted)]">
                  {t('inspector.provider')}
                </label>
                <button
                  type="button"
                  onClick={onOpenProviders}
                  className="inline-flex items-center gap-1 text-[11px] font-medium text-[var(--cv-accent-text)] hover:opacity-80"
                >
                  <Plus className="h-3 w-3" />
                  <span>{t('inspector.manage')}</span>
                </button>
              </div>
              {providers.length === 0 ? (
                <button
                  type="button"
                  onClick={onOpenProviders}
                  className="w-full rounded-md border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] px-3 py-2 text-left text-xs text-[var(--cv-text-muted)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
                >
                  {t('inspector.addFirstProvider')}
                </button>
              ) : (
                <Select
                  value={activeProvider?.id ?? ''}
                  options={providers.map((p) => ({
                    value: p.id,
                    label: p.name,
                    description: p.hasCredential
                      ? p.credentialHint
                      : t('inspector.noKey'),
                  }))}
                  onChange={(nextId) => {
                    const nextProv = providers.find((p) => p.id === nextId)
                    setFetchedModels([])
                    setFetchModelsErr('')
                    setModelsMenuOpen(false)
                    const wantedProto = isImage
                      ? 'openai.images.generate'
                      : isAudio
                        ? 'openai.audio.speech'
                        : isVideo
                          ? 'openai.videos'
                          : 'openai.chat'
                    const matchedChannel =
                      nextProv?.channels.find(
                        (ch) => ch.protocolType === wantedProto && ch.enabled,
                      ) ?? nextProv?.channels[0]
                    updateNodeData(node.id, {
                      providerId: nextId,
                      channelId: matchedChannel?.id ?? '',
                    })
                  }}
                />
              )}
            </div>

            {/* Shared Model ID + Fetch Upstream Models button */}
            <div ref={modelBoxRef} className="relative">
              <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                {t('inspector.modelId')}
              </label>
              <div className="flex items-center gap-1.5">
                <input
                  type="text"
                  value={currentModel}
                  onFocus={() => {
                    if (fetchedModels.length > 0) setModelsMenuOpen(true)
                  }}
                  onChange={(e) => {
                    updateNodeData(node.id, { model: e.target.value })
                    if (fetchedModels.length > 0) setModelsMenuOpen(true)
                  }}
                  placeholder={t('inspector.modelPlaceholder')}
                  className="h-9 min-w-0 flex-1 rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                />
                <button
                  type="button"
                  disabled={fetchingModels}
                  onClick={() => void handleFetchModels()}
                  title={t('inspector.fetchModels')}
                  aria-label={t('inspector.fetchModels')}
                  className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-text-muted)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)] disabled:opacity-60"
                >
                  {fetchingModels ? (
                    <Loader2 className="h-4 w-4 animate-spin text-[var(--cv-accent)]" />
                  ) : (
                    <Download className="h-4 w-4" />
                  )}
                </button>
              </div>

              {fetchModelsErr && (
                <p className="mt-1 text-[11px] text-rose-500">
                  {fetchModelsErr}
                </p>
              )}

              {modelsMenuOpen && fetchedModels.length > 0 && (
                <div className="absolute left-0 right-0 z-40 mt-1.5 max-h-56 overflow-y-auto rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-1 shadow-xl">
                  {filteredModels.length === 0 ? (
                    <div className="px-2.5 py-2 text-xs text-[var(--cv-text-muted)]">
                      {t('inspector.noMatchingModels')}
                    </div>
                  ) : (
                    filteredModels.map((modelId) => {
                      const isSelected = currentModel === modelId
                      return (
                        <button
                          key={modelId}
                          type="button"
                          onClick={() => {
                            updateNodeData(node.id, { model: modelId })
                            setModelsMenuOpen(false)
                          }}
                          className={`flex w-full items-center justify-between gap-2 rounded-md px-2.5 py-1.5 text-left font-mono text-[11px] transition ${
                            isSelected
                              ? 'bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                              : 'text-[var(--cv-text)] hover:bg-[var(--cv-hover)]'
                          }`}
                        >
                          <span className="truncate">{modelId}</span>
                          {isSelected && (
                            <Check className="h-3.5 w-3.5 shrink-0 text-[var(--cv-accent)]" />
                          )}
                        </button>
                      )
                    })
                  )}
                </div>
              )}
            </div>
              </>
            )}

            {/* Text-specific fields */}
            {isText && textData && (
              <>
                <div>
                  <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                    {t('inspector.systemPrompt')}
                  </label>
                  <textarea
                    rows={2}
                    value={textData.systemPrompt}
                    onChange={(e) =>
                      updateNodeData(node.id, { systemPrompt: e.target.value })
                    }
                    placeholder={t('inspector.systemPromptPlaceholder')}
                    className="w-full resize-y rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-xs leading-relaxed text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                  />
                </div>

                <div>
                  <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                    {t('inspector.prompt')}
                  </label>
                  <textarea
                    rows={5}
                    value={textData.prompt}
                    onChange={(e) =>
                      updateNodeData(node.id, { prompt: e.target.value })
                    }
                    placeholder={
                      upstreamInputs.length > 0
                        ? t('workflow.promptAutoUpstreamPlaceholder')
                        : t('inspector.promptInputPlaceholder')
                    }
                    className="w-full resize-y rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-xs leading-relaxed text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                  />
                </div>

                <div className="rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-3 py-2">
                  <div className="flex items-center justify-between gap-2 text-[11px]">
                    <span className="font-medium text-[var(--cv-text-muted)]">
                      {t('inspector.temperature')}
                    </span>
                    <div className="flex items-center gap-2">
                      {textData.temperatureEnabled && (
                        <span className="font-mono text-[10px] text-[var(--cv-text-secondary)]">
                          {textData.temperature.toFixed(1)}
                        </span>
                      )}
                      <button
                        type="button"
                        role="switch"
                        aria-checked={Boolean(textData.temperatureEnabled)}
                        onClick={() =>
                          updateNodeData(node.id, {
                            temperatureEnabled: !textData.temperatureEnabled,
                          })
                        }
                        className={`relative inline-flex h-4 w-7 shrink-0 items-center rounded-full transition-colors ${
                          textData.temperatureEnabled
                            ? 'bg-[var(--cv-accent)]'
                            : 'bg-[var(--cv-border)]'
                        }`}
                      >
                        <span
                          className={`inline-block h-3 w-3 transform rounded-full bg-[var(--cv-card)] shadow transition-transform ${
                            textData.temperatureEnabled
                              ? 'translate-x-3.5'
                              : 'translate-x-0.5'
                          }`}
                        />
                      </button>
                    </div>
                  </div>
                  {textData.temperatureEnabled && (
                    <input
                      type="range"
                      min={0}
                      max={2}
                      step={0.1}
                      value={textData.temperature}
                      onChange={(e) =>
                        updateNodeData(node.id, {
                          temperature: Number(e.target.value),
                        })
                      }
                      className="mt-2 w-full accent-[var(--cv-accent)]"
                    />
                  )}
                </div>

                <button
                  type="button"
                  onClick={() =>
                    textData.status === 'streaming'
                      ? stopTextNode(node.id)
                      : void runTextNode(node.id, providers)
                  }
                  className={`flex w-full items-center justify-center gap-2 rounded-lg px-3 py-2 text-xs font-semibold transition ${
                    textData.status === 'streaming'
                      ? 'bg-rose-500/20 text-rose-500 hover:bg-rose-500/30'
                      : 'bg-[var(--cv-accent)] text-[var(--cv-accent-fg)] hover:bg-[var(--cv-accent-hover)]'
                  }`}
                >
                  {textData.status === 'streaming' ? (
                    <>
                      <Square className="h-3.5 w-3.5 fill-current" />
                      <span>{t('inspector.stopStream')}</span>
                    </>
                  ) : (
                    <>
                      <Play className="h-3.5 w-3.5 fill-current" />
                      <span>{t('inspector.runStream')}</span>
                    </>
                  )}
                </button>
              </>
            )}

            {/* Image-specific fields */}
            {isImage && imageData && (
              <>
                <div>
                  <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                    {t('inspector.imageSize')}
                  </label>
                  <Select
                    value={imageData.size ?? ''}
                    options={IMAGE_SIZES.map((s) => ({
                      value: s.value,
                      label: s.labelKey ? t(s.labelKey) : s.label,
                    }))}
                    onChange={(size) => updateNodeData(node.id, { size })}
                  />
                </div>

                {/* Brush Inpainting Mask Control (available when upstream image or generated image exists) */}
                {(upstreamImages[0]?.assetUrl || imageData.assetUrl) && (
                  <div className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5">
                    {imageData.maskAssetId ? (
                      <div className="flex items-center justify-between gap-2">
                        <div className="flex min-w-0 items-center gap-1.5 text-[11px] font-medium text-rose-500">
                          <Paintbrush className="h-3.5 w-3.5 shrink-0" />
                          <span className="truncate">{t('inpaint.maskReady')}</span>
                        </div>
                        <div className="flex shrink-0 items-center gap-1">
                          <button
                            type="button"
                            onClick={() => setMaskEditorOpen(true)}
                            className="rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 py-0.5 text-[10px] font-medium text-[var(--cv-text)] hover:bg-[var(--cv-hover)]"
                          >
                            {t('inpaint.editMask')}
                          </button>
                          <button
                            type="button"
                            onClick={() =>
                              updateNodeData(node.id, {
                                maskAssetId: '',
                                maskAssetUrl: '',
                              })
                            }
                            className="rounded p-1 text-[var(--cv-text-muted)] hover:bg-rose-500/10 hover:text-rose-500"
                          >
                            <X className="h-3 w-3" />
                          </button>
                        </div>
                      </div>
                    ) : (
                      <button
                        type="button"
                        onClick={() => setMaskEditorOpen(true)}
                        className="flex w-full items-center justify-center gap-1.5 rounded-md border border-dashed border-rose-500/40 bg-rose-500/5 py-1.5 text-xs font-medium text-rose-500 transition hover:bg-rose-500/15"
                      >
                        <Paintbrush className="h-3.5 w-3.5" />
                        <span>{t('inpaint.btn')}</span>
                      </button>
                    )}
                  </div>
                )}

                <div>
                  <div className="mb-1.5 flex items-center justify-between gap-2">
                    <label className="text-[11px] font-medium text-[var(--cv-text-muted)]">
                      {t('inspector.prompt')}
                    </label>
                    <div className="flex items-center gap-1">
                      <button
                        type="button"
                        onClick={() =>
                          setDirectorModal({
                            open: true,
                            tab: 'clarify',
                            modality: 'image',
                          })
                        }
                        className="inline-flex items-center gap-1 rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
                      >
                        <MessageSquareText className="h-2.5 w-2.5 text-[var(--cv-accent)]" />
                        <span>{t('director.btnClarify')}</span>
                      </button>
                      <button
                        type="button"
                        onClick={() =>
                          setDirectorModal({
                            open: true,
                            tab: 'refine',
                            modality: 'image',
                          })
                        }
                        className="inline-flex items-center gap-1 rounded border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--cv-accent-text)] transition hover:opacity-85"
                      >
                        <Sparkles className="h-2.5 w-2.5" />
                        <span>{t('director.btnRefine')}</span>
                      </button>
                    </div>
                  </div>
                  <textarea
                    rows={5}
                    value={imageData.prompt}
                    onChange={(e) =>
                      updateNodeData(node.id, { prompt: e.target.value })
                    }
                    placeholder={
                      upstreamInputs.length > 0
                        ? t('workflow.promptAutoUpstreamPlaceholder')
                        : t('inspector.promptInputPlaceholder')
                    }
                    className="w-full resize-y rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-xs leading-relaxed text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                  />
                  {subjects.length > 0 && (
                    <div className="mt-1.5 flex flex-wrap gap-1" title={t('subjects.insertHint')}>
                      {subjects.map((sub) => (
                        <button
                          key={sub.id}
                          type="button"
                          onClick={() =>
                            updateNodeData(node.id, {
                              prompt: imageData.prompt
                                ? `${imageData.prompt} @${sub.name}`
                                : `@${sub.name}`,
                            })
                          }
                          className="rounded bg-teal-500/10 px-1.5 py-0.5 font-mono text-[10px] font-medium text-teal-600 transition hover:bg-teal-500/20 dark:text-teal-400"
                        >
                          @{sub.name}
                        </button>
                      ))}
                    </div>
                  )}
                </div>

                <button
                  type="button"
                  disabled={imageData.status === 'running'}
                  onClick={() =>
                    void runImageNode(node.id, providers, () => {
                      void queryClient.invalidateQueries({ queryKey: ['assets'] })
                    })
                  }
                  className="flex w-full items-center justify-center gap-2 rounded-lg bg-sky-500 px-3 py-2 text-xs font-semibold text-white transition hover:bg-sky-400 disabled:opacity-60"
                >
                  {imageData.status === 'running' ? (
                    <>
                      <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      <span>{t('node.generating')}</span>
                    </>
                  ) : (
                    <>
                      <Play className="h-3.5 w-3.5 fill-current" />
                      <span>{t('inspector.runImage')}</span>
                    </>
                  )}
                </button>
              </>
            )}

            {/* Audio-specific fields */}
            {isAudio && audioData && (() => {
              const isPresetVoice =
                audioData.voice === undefined ||
                AUDIO_VOICES.some((v) => v.value === audioData.voice)
              return (
              <>
                <div className="grid grid-cols-2 gap-2.5">
                  <div>
                    <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                      {t('inspector.audioVoice')}
                    </label>
                    <Select
                      value={isPresetVoice ? (audioData.voice ?? 'alloy') : '__custom__'}
                      options={[
                        ...AUDIO_VOICES.map((v) => ({
                          value: v.value,
                          label: t(v.labelKey),
                          description: v.value,
                        })),
                        {
                          value: '__custom__',
                          label: t('voice.custom'),
                        },
                      ]}
                      onChange={(val) => {
                        if (val === '__custom__') {
                          updateNodeData(node.id, {
                            voice: isPresetVoice ? '' : audioData.voice,
                          })
                        } else {
                          updateNodeData(node.id, { voice: val })
                        }
                      }}
                    />
                  </div>
                  <div>
                    <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                      {t('inspector.audioFormat')}
                    </label>
                    <Select
                      value={audioData.responseFormat || 'mp3'}
                      options={AUDIO_FORMATS}
                      onChange={(responseFormat) =>
                        updateNodeData(node.id, { responseFormat })
                      }
                    />
                  </div>
                </div>

                {!isPresetVoice && (
                  <div>
                    <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                      {t('voice.custom')}
                    </label>
                    <input
                      type="text"
                      value={audioData.voice}
                      onChange={(e) =>
                        updateNodeData(node.id, { voice: e.target.value })
                      }
                      placeholder={t('voice.customPlaceholder')}
                      className="h-9 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 font-mono text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                    />
                  </div>
                )}

                <div>
                  <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                    {t('inspector.audioInput')}
                  </label>
                  <textarea
                    rows={5}
                    value={audioData.input}
                    onChange={(e) =>
                      updateNodeData(node.id, { input: e.target.value })
                    }
                    placeholder={
                      upstreamInputs.length > 0
                        ? t('workflow.promptAutoUpstreamPlaceholder')
                        : t('inspector.audioInputPlaceholder')
                    }
                    className="w-full resize-y rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-xs leading-relaxed text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                  />
                </div>

                <button
                  type="button"
                  disabled={audioData.status === 'running'}
                  onClick={() =>
                    void runAudioNode(node.id, providers, () => {
                      void queryClient.invalidateQueries({ queryKey: ['assets'] })
                    })
                  }
                  className="flex w-full items-center justify-center gap-2 rounded-lg bg-amber-500 px-3 py-2 text-xs font-semibold text-neutral-950 transition hover:bg-amber-400 disabled:opacity-60"
                >
                  {audioData.status === 'running' ? (
                    <>
                      <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      <span>{t('node.generating')}</span>
                    </>
                  ) : (
                    <>
                      <Play className="h-3.5 w-3.5 fill-current" />
                      <span>{t('inspector.runAudio')}</span>
                    </>
                  )}
                </button>
              </>
              )
            })()}

            {/* Video-specific fields */}
            {isVideo && videoData && (
              <>
                <div className="grid grid-cols-2 gap-2.5">
                  <div>
                    <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                      {t('inspector.aspectRatio')}
                    </label>
                    <Select
                      value={videoData.aspectRatio ?? ''}
                      options={VIDEO_ASPECT_RATIOS.map((r) => ({
                        value: r.value,
                        label: t(r.labelKey),
                      }))}
                      onChange={(aspectRatio) =>
                        updateNodeData(node.id, { aspectRatio })
                      }
                    />
                  </div>
                  <div>
                    <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                      {t('inspector.duration')}
                    </label>
                    <Select
                      value={String(videoData.durationSec ?? 0)}
                      options={VIDEO_DURATIONS.map((d) => ({
                        value: d.value,
                        label: d.labelKey ? t(d.labelKey) : d.label,
                      }))}
                      onChange={(val) =>
                        updateNodeData(node.id, { durationSec: Number(val) })
                      }
                    />
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-2.5">
                  <div>
                    <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                      {t('inspector.videoResolution')}
                    </label>
                    <Select
                      value={videoData.resolution ?? ''}
                      options={VIDEO_RESOLUTIONS.map((r) => ({
                        value: r.value,
                        label: r.labelKey ? t(r.labelKey) : r.label,
                      }))}
                      onChange={(resolution) =>
                        updateNodeData(node.id, { resolution })
                      }
                    />
                  </div>
                  <div>
                    <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                      {t('inspector.videoFps')}
                    </label>
                    <Select
                      value={String(videoData.fps ?? 0)}
                      options={VIDEO_FPS_OPTIONS.map((f) => ({
                        value: f.value,
                        label: f.labelKey ? t(f.labelKey) : f.label,
                      }))}
                      onChange={(val) =>
                        updateNodeData(node.id, { fps: Number(val) })
                      }
                    />
                  </div>
                </div>

                {/* Camera Motion Presets */}
                <div>
                  <label className="mb-1.5 flex items-center gap-1.5 text-[11px] font-medium text-[var(--cv-text-muted)]">
                    <Video className="h-3 w-3 text-violet-500" />
                    <span>{t('video.cameraMotion')}</span>
                  </label>
                  <div className="flex flex-wrap gap-1.5">
                    {VIDEO_CAMERA_PRESETS.map((cam) => {
                      const active = (videoData.cameraMotion ?? '') === cam.value
                      return (
                        <button
                          key={cam.value || 'default'}
                          type="button"
                          onClick={() =>
                            updateNodeData(node.id, { cameraMotion: cam.value })
                          }
                          className={`rounded-md border px-2 py-1 text-[11px] font-medium transition ${
                            active
                              ? 'border-violet-500/50 bg-violet-500/15 text-violet-600 dark:text-violet-400'
                              : 'border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
                          }`}
                        >
                          {t(cam.labelKey)}
                        </button>
                      )
                    })}
                  </div>
                </div>

                {/* Optional Last Frame Reference (First + Last Frame Control) */}
                <div>
                  <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
                    {t('video.lastFrame')}
                  </label>
                  <input
                    ref={lastFrameInputRef}
                    type="file"
                    accept="image/*"
                    className="hidden"
                    onChange={async (e) => {
                      const f = e.target.files?.[0]
                      e.target.value = ''
                      if (!f || !f.type.startsWith('image/')) return
                      setLastFrameUploading(true)
                      try {
                        const uploaded = await uploadAsset(f)
                        updateNodeData(node.id, {
                          lastFrameAssetId: uploaded.id,
                          lastFrameAssetUrl: uploaded.url,
                        })
                        void queryClient.invalidateQueries({ queryKey: ['assets'] })
                      } finally {
                        setLastFrameUploading(false)
                      }
                    }}
                  />
                  {videoData.lastFrameAssetUrl ? (
                    <div className="flex items-center justify-between gap-2 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] p-2">
                      <div className="flex items-center gap-2">
                        <img
                          src={videoData.lastFrameAssetUrl}
                          alt="Last frame"
                          onClick={() =>
                            openLightbox({
                              type: 'image',
                              url: videoData.lastFrameAssetUrl!,
                              title: t('video.lastFrame'),
                            })
                          }
                          className="h-10 w-10 cursor-zoom-in rounded object-cover"
                        />
                        <span className="rounded bg-violet-500/15 px-1.5 py-0.5 text-[10px] font-medium text-violet-600 dark:text-violet-400">
                          {t('video.lastFrameBadge')}
                        </span>
                      </div>
                      <button
                        type="button"
                        onClick={() =>
                          updateNodeData(node.id, {
                            lastFrameAssetId: '',
                            lastFrameAssetUrl: '',
                          })
                        }
                        className="rounded p-1 text-[var(--cv-text-muted)] hover:bg-rose-500/10 hover:text-rose-500"
                      >
                        <X className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  ) : (
                    <button
                      type="button"
                      disabled={lastFrameUploading}
                      onClick={() => lastFrameInputRef.current?.click()}
                      className="flex w-full items-center justify-center gap-1.5 rounded-lg border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] py-2 text-[11px] font-medium text-[var(--cv-text-muted)] transition hover:border-violet-500 hover:text-[var(--cv-text)] disabled:opacity-50"
                    >
                      {lastFrameUploading ? (
                        <Loader2 className="h-3.5 w-3.5 animate-spin text-violet-500" />
                      ) : (
                        <Upload className="h-3.5 w-3.5" />
                      )}
                      <span>{t('video.uploadLastFrame')}</span>
                    </button>
                  )}
                </div>

                <div>
                  <div className="mb-1.5 flex items-center justify-between gap-2">
                    <label className="text-[11px] font-medium text-[var(--cv-text-muted)]">
                      {t('inspector.prompt')}
                    </label>
                    <div className="flex items-center gap-1">
                      <button
                        type="button"
                        onClick={() =>
                          setDirectorModal({
                            open: true,
                            tab: 'clarify',
                            modality: 'video',
                          })
                        }
                        className="inline-flex items-center gap-1 rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
                      >
                        <MessageSquareText className="h-2.5 w-2.5 text-[var(--cv-accent)]" />
                        <span>{t('director.btnClarify')}</span>
                      </button>
                      <button
                        type="button"
                        onClick={() =>
                          setDirectorModal({
                            open: true,
                            tab: 'refine',
                            modality: 'video',
                          })
                        }
                        className="inline-flex items-center gap-1 rounded border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--cv-accent-text)] transition hover:opacity-85"
                      >
                        <Sparkles className="h-2.5 w-2.5" />
                        <span>{t('director.btnRefine')}</span>
                      </button>
                    </div>
                  </div>
                  <textarea
                    rows={5}
                    value={videoData.prompt}
                    onChange={(e) =>
                      updateNodeData(node.id, { prompt: e.target.value })
                    }
                    placeholder={
                      upstreamInputs.length > 0
                        ? t('workflow.promptAutoUpstreamPlaceholder')
                        : t('inspector.promptInputPlaceholder')
                    }
                    className="w-full resize-y rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-xs leading-relaxed text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                  />
                </div>

                <button
                  type="button"
                  disabled={
                    videoData.status === 'queued' ||
                    videoData.status === 'submitting' ||
                    videoData.status === 'polling'
                  }
                  onClick={() =>
                    void runVideoNode(node.id, providers, () => {
                      void queryClient.invalidateQueries({ queryKey: ['tasks'] })
                    })
                  }
                  className="flex w-full items-center justify-center gap-2 rounded-lg bg-violet-500 px-3 py-2 text-xs font-semibold text-white transition hover:bg-violet-400 disabled:opacity-60"
                >
                  {videoData.status === 'queued' ||
                  videoData.status === 'submitting' ||
                  videoData.status === 'polling' ? (
                    <>
                      <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      <span>{t('node.generating')}</span>
                    </>
                  ) : (
                    <>
                      <Play className="h-3.5 w-3.5 fill-current" />
                      <span>{t('inspector.runVideo')}</span>
                    </>
                  )}
                </button>
              </>
            )}

            {/* Shared Run History with Version Switch */}
            <div className="border-t border-[var(--cv-border)] pt-3">
              <div className="mb-2 flex items-center gap-1.5 text-[11px] font-medium text-[var(--cv-text-muted)]">
                <Clock className="h-3.5 w-3.5" />
                <span>
                  {t('inspector.runHistory')} ({runsQuery.data?.length ?? 0})
                </span>
              </div>
              <div className="space-y-2">
                {(runsQuery.data ?? []).slice(0, 8).map((run, idx, arr) => {
                  const versionNum = (runsQuery.data?.length ?? arr.length) - idx
                  const isCurrentVersion =
                    run.status === 'succeeded' &&
                    ((isText && textData?.output === run.outputText && Boolean(run.outputText)) ||
                      (isImage && imageData?.assetId === run.outputText && Boolean(run.outputText)) ||
                      (isAudio && audioData?.assetId === run.outputText && Boolean(run.outputText)) ||
                      (isVideo && videoData?.assetId === run.outputText && Boolean(run.outputText)))

                  return (
                    <button
                      key={run.id}
                      type="button"
                      onClick={() => {
                        pushHistory()
                        if (isText) {
                          updateNodeData(node.id, {
                            output: run.outputText,
                            status: run.status === 'succeeded' ? 'done' : 'error',
                            error: run.errorMessage || undefined,
                          })
                        } else if (
                          (isImage || isAudio || isVideo) &&
                          run.status === 'succeeded' &&
                          run.outputText
                        ) {
                          updateNodeData(node.id, {
                            assetId: run.outputText,
                            assetUrl: `/api/v1/assets/${run.outputText}/content`,
                            status: 'done',
                            error: undefined,
                          })
                        }
                      }}
                      className={`w-full rounded-lg border p-2 text-left transition ${
                        isCurrentVersion
                          ? 'border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)]'
                          : 'border-[var(--cv-border)] bg-[var(--cv-card)] hover:border-[var(--cv-text-muted)]'
                      }`}
                    >
                      <div className="flex items-center justify-between gap-2 text-[10px]">
                        <div className="flex min-w-0 items-center gap-1.5">
                          <span className="rounded bg-[var(--cv-well)] px-1 py-0.5 font-mono font-semibold text-[var(--cv-text-secondary)]">
                            v{versionNum}
                          </span>
                          <span className="truncate font-medium text-[var(--cv-text)]">
                            {run.modelId}
                          </span>
                        </div>
                        <span
                          className={
                            isCurrentVersion
                              ? 'shrink-0 rounded bg-[var(--cv-accent)] px-1.5 py-0.5 font-medium text-[var(--cv-accent-fg)]'
                              : run.status === 'succeeded'
                                ? 'shrink-0 text-[var(--cv-accent-text)]'
                                : run.status === 'failed'
                                  ? 'shrink-0 text-rose-500'
                                  : 'shrink-0 text-amber-500'
                          }
                        >
                          {isCurrentVersion
                            ? t('inspector.versionActive')
                            : run.status === 'succeeded'
                              ? t('inspector.versionApply')
                              : run.status}
                        </span>
                      </div>
                      {isImage && run.status === 'succeeded' && run.outputText ? (
                        <div className="mt-1.5 flex items-center gap-2">
                          <img
                            src={`/api/v1/assets/${run.outputText}/content`}
                            alt={`v${versionNum}`}
                            className="h-9 w-9 shrink-0 rounded border border-[var(--cv-border)] object-cover"
                          />
                          <span className="truncate font-mono text-[10px] text-[var(--cv-text-muted)]">
                            {run.outputText}
                          </span>
                        </div>
                      ) : (
                        <p className="mt-1 line-clamp-2 font-mono text-[10px] text-[var(--cv-text-muted)]">
                          {run.outputText || run.errorMessage || t('inspector.empty')}
                        </p>
                      )}
                    </button>
                  )
                })}
                {runsQuery.data && runsQuery.data.length === 0 && (
                  <p className="text-[11px] text-[var(--cv-text-muted)]">
                    {t('inspector.noRuns')}
                  </p>
                )}
              </div>
            </div>
          </>
        ) : isMediaInput && mediaInputData ? (
          <div className="space-y-3">
            <input
              ref={refUploadInputRef}
              type="file"
              accept="image/*"
              className="hidden"
              onChange={async (e) => {
                const file = e.target.files?.[0]
                e.target.value = ''
                if (!file || !file.type.startsWith('image/')) return
                setRefUploading(true)
                try {
                  const asset = await uploadAsset(file)
                  updateNodeData(node.id, {
                    assetId: asset.id,
                    assetUrl: asset.url,
                    fileName: asset.fileName,
                    mimeType: asset.mimeType,
                    label: mediaInputData.label || asset.fileName,
                  })
                  void queryClient.invalidateQueries({ queryKey: ['assets'] })
                } finally {
                  setRefUploading(false)
                }
              }}
            />

            {mediaInputData.assetUrl ? (
              <div className="overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)]">
                <img
                  src={mediaInputData.assetUrl}
                  alt={mediaInputData.label || 'Reference image'}
                  onClick={() =>
                    openLightbox({
                      type: 'image',
                      url: mediaInputData.assetUrl!,
                      title: mediaInputData.label || t('node.mediaInputDefault'),
                      fileName: mediaInputData.fileName || mediaInputData.label || 'reference.png',
                    })
                  }
                  className="max-h-56 w-full cursor-zoom-in object-contain transition hover:opacity-90"
                />
              </div>
            ) : (
              <div className="flex h-32 flex-col items-center justify-center gap-1.5 rounded-xl border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-muted)]">
                <ImageUp className="h-5 w-5 opacity-60" />
                <span className="text-[11px]">{t('node.dropOrClickImage')}</span>
              </div>
            )}

            <button
              type="button"
              disabled={refUploading}
              onClick={() => refUploadInputRef.current?.click()}
              className="inline-flex h-9 w-full items-center justify-center gap-2 rounded-md bg-teal-600 text-xs font-medium text-white transition hover:bg-teal-500 disabled:opacity-60"
            >
              {refUploading ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Upload className="h-3.5 w-3.5" />
              )}
              <span>
                {mediaInputData.assetUrl
                  ? t('node.replaceRefImage')
                  : t('node.uploadRefImage')}
              </span>
            </button>

            <div className="space-y-1.5">
              <label className="block text-[11px] font-medium text-[var(--cv-text-muted)]">
                {t('node.importSourceLabel')}
              </label>
              <div className="flex gap-1.5">
                <input
                  type="text"
                  value={refImportInput}
                  onChange={(e) => setRefImportInput(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && refImportInput.trim() && !refUploading) {
                      e.preventDefault()
                      void (async () => {
                        setRefImportErr('')
                        setRefUploading(true)
                        try {
                          const asset = await importAsset(refImportInput.trim())
                          updateNodeData(node.id, {
                            assetId: asset.id,
                            assetUrl: asset.url,
                            fileName: asset.fileName,
                            mimeType: asset.mimeType,
                            label: mediaInputData.label || asset.fileName,
                          })
                          setRefImportInput('')
                          void queryClient.invalidateQueries({ queryKey: ['assets'] })
                        } catch (err) {
                          setRefImportErr((err as Error).message || 'Import failed')
                        } finally {
                          setRefUploading(false)
                        }
                      })()
                    }
                  }}
                  placeholder={t('node.importSourcePlaceholder')}
                  className="h-9 min-w-0 flex-1 rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-teal-500"
                />
                <button
                  type="button"
                  disabled={refUploading || !refImportInput.trim()}
                  onClick={async () => {
                    setRefImportErr('')
                    setRefUploading(true)
                    try {
                      const asset = await importAsset(refImportInput.trim())
                      updateNodeData(node.id, {
                        assetId: asset.id,
                        assetUrl: asset.url,
                        fileName: asset.fileName,
                        mimeType: asset.mimeType,
                        label: mediaInputData.label || asset.fileName,
                      })
                      setRefImportInput('')
                      void queryClient.invalidateQueries({ queryKey: ['assets'] })
                    } catch (err) {
                      setRefImportErr((err as Error).message || 'Import failed')
                    } finally {
                      setRefUploading(false)
                    }
                  }}
                  className="inline-flex h-9 shrink-0 items-center justify-center rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-3 text-xs font-medium text-[var(--cv-text)] transition hover:bg-[var(--cv-hover)] disabled:opacity-50"
                >
                  {t('node.importSourceBtn')}
                </button>
              </div>
              {refImportErr && (
                <p className="text-[11px] leading-snug text-rose-500">
                  {refImportErr}
                </p>
              )}
              <p className="text-[10px] text-[var(--cv-text-muted)]">
                {t('node.pasteTip')}
              </p>
            </div>

            <div className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-3 text-[11px] leading-relaxed text-[var(--cv-text-muted)]">
              {t('node.mediaInputHint')}
            </div>
          </div>
        ) : (
          <div className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-3 text-xs leading-relaxed text-[var(--cv-text-muted)]">
            {t('node.mediaComingSoon')}
          </div>
        )}
      </div>

      <DirectorModal
        open={directorModal.open}
        initialTab={directorModal.tab}
        modality={directorModal.modality}
        initialPrompt={
          directorModal.modality === 'video'
            ? (videoData?.prompt ?? '')
            : (imageData?.prompt ?? '')
        }
        providers={providers}
        models={models}
        onApply={(refined) => updateNodeData(node.id, { prompt: refined })}
        onClose={() => setDirectorModal((prev) => ({ ...prev, open: false }))}
      />

      {isImage && imageData && (upstreamImages[0]?.assetUrl || imageData.assetUrl) && (
        <MaskEditorModal
          open={maskEditorOpen}
          imageUrl={(upstreamImages[0]?.assetUrl || imageData.assetUrl)!}
          onSaved={(maskAsset) => {
            updateNodeData(node.id, {
              maskAssetId: maskAsset.id,
              maskAssetUrl: maskAsset.url,
              inpaintSourceAssetId:
                upstreamImages[0]?.assetId || imageData.assetId || '',
            })
            void queryClient.invalidateQueries({ queryKey: ['assets'] })
          }}
          onClose={() => setMaskEditorOpen(false)}
        />
      )}
    </aside>
  )
}
