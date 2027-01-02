import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Check,
  ChevronDown,
  ChevronUp,
  Clapperboard,
  Clock,
  Cpu,
  ImageUp,
  Link2,
  Loader2,
  Palette,
  PanelLeftClose,
  PanelLeftOpen,
  Ratio,
  RefreshCw,
  RotateCcw,
  Send,
  ShieldAlert,
  ShieldCheck,
  Sparkles,
  Wand2,
  X,
} from 'lucide-react'
import {
  createManualAuditRunApi,
  createMotionDesignRunApi,
  fetchProviderModels,
  finalizeMotionRunApi,
  generateMotionApi,
  implementMotionRunApi,
  importAsset,
  listAssets,
  listMotionResourcesApi,
  patchMotionRunApi,
  refineMotionApi,
  rollbackMotionRunApi,
  selectMotionConceptApi,
  submitStyleframeRenderApi,
  uploadAsset,
  uploadMotionStyleframeApi,
  verifyMotionPatchRunApi,
  type AssetItem,
  type MotionCreativeBrief,
  type MotionCreativeExploration,
  type MotionCritiqueResult,
  type MotionDesignRunResponse,
  instantiateMotionTemplateApi,
  listMotionTemplatesApi,
  selectMotionTemplateApi,
  type MotionTemplateSelectionResponse,
  type MotionEntryMode,
  type MotionFrozenArtDirection,
  type MotionMode,
  type MotionModePolicy,
  type MotionNarrativeOverride,
  type MotionObjectBindingReport,
  type MotionPatchOp,
  type MotionRecipeSummary,
  type MotionResult,
  type MotionSamplingPlan,
  type MotionSceneObject,
  type MotionSpec,
  type MotionStageTrace,
  type MotionStyleframeArtifact,
  type MotionTemplateSpec,
  type MotionVisualReference,
  type Provider,
  type RegisteredModel,
  type RouteMode,
} from '../../api/client'
import { useI18nStore, useT } from '../../i18n'
import { useThemeStore } from '../../theme'
import {
  appendEditedVersion,
  getActiveAssetManifest,
  getActiveTemplateId,
  syncServerUndo,
  undoLatestVersion,
  type MotionVersionEntry,
} from './motionVersionState'
import { filterModelsByModality } from '../models/modalityFilter'
import {
  exportMotionVideo,
  renderStyleframeInSandbox,
  type MotionExportOutcome,
  type MotionExportProfile,
} from './motionExporter'
import { runMotionQualityLoop, runZeroPaidIntegrityCheck } from './qualityLoop'
import { MotionPlayer } from './MotionPlayer'
import { Q6DirectorPanel } from './Q6DirectorPanel'
import { BlenderExtensionPanel } from './BlenderExtensionPanel'
import { UserHtmlTemplatesPanel } from './UserHtmlTemplatesPanel'
import {
  computeWorkflowStage,
  getFriendlyTemplateName,
  getSidebarVisibility,
  useMotionStudioStore,
} from './motionStudioStore'
import { MotionModeTabs } from './ia/MotionModeTabs'
import { ProjectHeader } from './ia/ProjectHeader'
import { AssetSection } from './ia/AssetSection'
import { AudioStatusSection } from './ia/AudioStatusSection'
import { AdvancedSettingsDrawer } from './ia/AdvancedSettingsDrawer'
import { StyleSection } from './ia/StyleSection'
import { ProfessionalSidebar } from './ia/ProfessionalSidebar'
import { TemplateCategoryTabs } from './ia/TemplateCategoryTabs'
import { ProductLaunchTemplatePanel, type ProductLaunchFormValues } from './ProductLaunchTemplatePanel'
import {
  buildMotionPatchVerifyRequest,
  verifyTemplateInstanceRuntime,
  type RuntimeProbeResult,
} from './runtimeProbe'
import { loadBundledMotionExample } from './motionExamples'
import {
  buildBirthdaySelectRequest,
  buildNewYearSelectRequest,
  computeBirthdayStatusSummary,
  createDefaultBirthdayTemplateForm,
  createDefaultNewYearTemplateForm,
  resetBirthdayTemplateOnSwitch,
  type BirthdayTemplateFormState,
  type NewYearTemplateFormState,
} from './birthdayTemplateState'
import {
  buildInstantiatePayloadFromSelection,
  buildPromptSelectionAssetBindings,
  buildTemplateAssetSlots,
  buildTemplateFallbackStatus,
  validateTemplateClientParams,
  type TemplateFallbackStatus,
} from './templateSlotMapping'
import {
  buildDemoMotionHtml,
  MOTION_ASPECT_RATIOS,
  MOTION_PRESETS,
  type MotionAspectRatio,
  type MotionCategory,
  type MotionPreset,
} from './motionPresets'

const ACCENT_SWATCHES = [
  '#10b981',
  '#3b82f6',
  '#6366f1',
  '#f59e0b',
  '#ef4444',
  '#a855f7',
  '#06b6d4',
]

interface MotionStudioProps {
  providers: Provider[]
  models: RegisteredModel[]
  onOpenProviders: () => void
  onOpenModels: () => void
  onSendToCanvas: (payload: {
    label: string
    html: string
    aspectRatio: string
    durationSec: number
    exportedAssetId?: string
    exportedUrl?: string
  }) => void
}

export function MotionStudio({
  providers,
  models,
  onOpenProviders,
  onOpenModels,
  onSendToCanvas,
}: MotionStudioProps) {
  const t = useT()
  const locale = useI18nStore((s) => s.locale)
  const queryClient = useQueryClient()
  const logoInputRef = useRef<HTMLInputElement>(null)
  const birthdayPhotoInputRef = useRef<HTMLInputElement>(null)
  const audioInputRef = useRef<HTMLInputElement>(null)
  const railRef = useRef<HTMLElement>(null)
  const workspaceRef = useRef<HTMLDivElement>(null)
  const [workspaceWidth, setWorkspaceWidth] = useState(1440)
  const {
    entryMode,
    sidebarWidth,
    sidebarCollapsed,
    narrowDrawerOpen,
    advancedDrawerOpen,
    assetSectionOpen,
    stylePickerExpanded,
    templateCategory,
    lastSavedAt,
    hasUnsavedChanges,
    setEntryMode,
    setSidebarWidth,
    setSidebarCollapsed,
    setNarrowDrawerOpen,
    setAdvancedDrawerOpen,
    toggleAdvancedDrawer,
    setAssetSectionOpen,
    toggleAssetSection,
    setStylePickerExpanded,
    setTemplateCategory,
    markSaved,
    markDirty,
  } = useMotionStudioStore()
  const resizingRef = useRef(false)

  useEffect(() => {
    const el = workspaceRef.current
    if (!el) return
    const update = () => {
      const w = el.getBoundingClientRect().width
      if (w > 0) setWorkspaceWidth(Math.round(w))
    }
    update()
    if (typeof ResizeObserver !== 'undefined') {
      const ro = new ResizeObserver(update)
      ro.observe(el)
      return () => ro.disconnect()
    }
    window.addEventListener('resize', update)
    return () => window.removeEventListener('resize', update)
  }, [])

  const workspaceTier: 'wide' | 'medium' | 'narrow' =
    workspaceWidth >= 1200 ? 'wide' : workspaceWidth >= 900 ? 'medium' : 'narrow'

  useEffect(() => {
    if (workspaceTier !== 'narrow' && narrowDrawerOpen) {
      setNarrowDrawerOpen(false)
    }
    if (workspaceTier === 'narrow' && advancedDrawerOpen) {
      setAdvancedDrawerOpen(false)
    }
  }, [workspaceTier, narrowDrawerOpen, advancedDrawerOpen, setNarrowDrawerOpen, setAdvancedDrawerOpen])

  useEffect(() => {
    const onMove = (e: MouseEvent) => {
      if (!resizingRef.current) return
      const rect = workspaceRef.current?.getBoundingClientRect()
      const leftOffset = rect ? rect.left : 0
      setSidebarWidth(e.clientX - leftOffset)
    }
    const onUp = () => {
      resizingRef.current = false
    }
    window.addEventListener('mousemove', onMove)
    window.addEventListener('mouseup', onUp)
    return () => {
      window.removeEventListener('mousemove', onMove)
      window.removeEventListener('mouseup', onUp)
    }
  }, [setSidebarWidth])

  useEffect(() => {
    if (!narrowDrawerOpen) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setNarrowDrawerOpen(false)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [narrowDrawerOpen])

  const assetsQuery = useQuery({
    queryKey: ['assets'],
    queryFn: listAssets,
  })
  const theme = useThemeStore((s) => s.theme)
  const audioAssets = (assetsQuery.data ?? []).filter((a) =>
    a.mimeType.startsWith('audio/'),
  )
  const imageAssets = (assetsQuery.data ?? []).filter((a) =>
    a.mimeType.startsWith('image/'),
  )
  const verifiedStyleframeAssets = imageAssets.filter(
    (a) => a.usageClass === 'reference_only' && a.verified === true,
  )
  const eligibleProductionAssets = imageAssets.filter(
    (a) => a.usageClass !== 'reference_only',
  )
  const q7StyleframeFileRef = useRef<HTMLInputElement>(null)
  const q7ProdAssetFileRef = useRef<HTMLInputElement>(null)
  const [selectedAudioId, setSelectedAudioId] = useState('')
  const [uploadingAudio, setUploadingAudio] = useState(false)
  const [exporting, setExporting] = useState(false)
  const [exportProgress, setExportProgress] = useState(0)
  const [exportProfile, setExportProfile] =
    useState<MotionExportProfile>('540p24')
  const [exportedResult, setExportedResult] =
    useState<MotionExportOutcome | null>(null)
  const genAbortRef = useRef<AbortController | null>(null)
  const [exportErr, setExportErr] = useState<string | null>(null)
  const [critiquing, setCritiquing] = useState(false)
  const [lastAudit, setLastAudit] = useState<MotionCritiqueResult | null>(null)
  const [auditExpanded, setAuditExpanded] = useState(true)
  const [critiqueBanner, setCritiqueBanner] = useState<{
    status: 'passed' | 'repaired' | 'needs_review' | 'failed'
    message: string
  } | null>(null)

  const initialPreset =
    MOTION_PRESETS.find((p) => p.id === '3d-product-explainer') ??
    MOTION_PRESETS[0]

  const [selectedPresetId, setSelectedPresetId] = useState<string>(
    initialPreset.id,
  )
  const [category, setCategory] = useState<MotionCategory>('all')
  const [prompt, setPrompt] = useState('')
  const [logoAsset, setLogoAsset] = useState<AssetItem | null>(null)
  const [uploadingLogo, setUploadingLogo] = useState(false)
  const [logoSourceInput, setLogoSourceInput] = useState('')
  const [logoErr, setLogoErr] = useState<string | null>(null)

  const [smartRatio, setSmartRatio] = useState(true)
  const [smartDuration, setSmartDuration] = useState(true)
  const [openPopover, setOpenPopover] = useState<
    'ratio' | 'duration' | 'logo' | 'model' | null
  >(null)

  // AI Code LLM selection state
  const enabledProviders = providers.filter((p) => p.enabled)
  const textRegisteredModels = models
    .filter((m) => m.enabled && m.modality === 'text')
    .sort((a, b) => a.priority - b.priority)
  const imageRegisteredModels = models
    .filter((m) => m.enabled && m.modality === 'image')
    .sort((a, b) => a.priority - b.priority)
  const imageCapableProviders = enabledProviders.filter((p) =>
    p.channels.some(
      (ch) =>
        ch.enabled &&
        (ch.protocolType === 'openai.images.generate' ||
          ch.protocolType === 'fal.queue' ||
          ch.protocolType === 'gemini.generate'),
    ),
  )

  const [routeMode, setRouteMode] = useState<RouteMode>(() =>
    textRegisteredModels.length > 0 ? 'auto' : 'manual',
  )
  const [providerId, setProviderId] = useState('')
  const [modelId, setModelId] = useState('')
  const [fetchedByProv, setFetchedByProv] = useState<Record<string, string[]>>(
    {},
  )
  const [fetchingProv, setFetchingProv] = useState<string | null>(null)
  const [showAllUpstream, setShowAllUpstream] = useState(false)

  const activeProvider =
    enabledProviders.find((p) => p.id === providerId) ?? enabledProviders[0]

  useEffect(() => {
    if (!activeProvider) return
    setProviderId((current) => current || activeProvider.id)
    setModelId((current) => current || 'gpt-6.2-sol')
  }, [activeProvider])

  // AI generated / refined HTML state
  const [motionMode, setMotionMode] = useState<MotionMode>('standard')
  const [autoStyle, setAutoStyle] = useState(true)
  const [motionRecipes, setMotionRecipes] = useState<MotionRecipeSummary[]>([])
  const [t2Templates, setT2Templates] = useState<MotionTemplateSpec[]>([])
  const [loadingT2TemplateId, setLoadingT2TemplateId] = useState<string | null>(null)
  const [activeT2TemplateId, setActiveT2TemplateId] = useState<string | null>(null)
  const [birthdayPhotoAsset, setBirthdayPhotoAsset] = useState<AssetItem | null>(null)
  const [uploadingBirthdayPhoto, setUploadingBirthdayPhoto] = useState(false)
  const [t2TemplateNotice, setT2TemplateNotice] = useState<string | null>(null)
  const [t2FallbackActive, setT2FallbackActive] = useState(false)
  const [t3SelectionSummary, setT3SelectionSummary] = useState<TemplateFallbackStatus | null>(null)
  const [t3LastSelection, setT3LastSelection] = useState<MotionTemplateSelectionResponse | null>(null)
  const [birthdayFormOpen, setBirthdayFormOpen] = useState(false)
  const [birthdayAdvancedOpen, setBirthdayAdvancedOpen] = useState(false)
  const [birthdayForm, setBirthdayForm] = useState<BirthdayTemplateFormState>(() =>
    createDefaultBirthdayTemplateForm(),
  )
  const [birthdayExtraPhotos, setBirthdayExtraPhotos] = useState<AssetItem[]>([])
  const [birthdayDegradedReasons, setBirthdayDegradedReasons] = useState<string[]>([])
  const birthdayFeaturedPhotoRef = useRef<HTMLInputElement>(null)
  const [newYearFormOpen, setNewYearFormOpen] = useState(false)
  const [newYearAdvancedOpen, setNewYearAdvancedOpen] = useState(false)
  const [newYearForm, setNewYearForm] = useState<NewYearTemplateFormState>(() =>
    createDefaultNewYearTemplateForm(),
  )
  // P0-03: Authoritative active audioPlan & fps synced on every template instantiation
  const [activeAudioPlan, setActiveAudioPlan] = useState<Record<string, unknown> | null>(null)
  const [activeFps, setActiveFps] = useState<number>(24)
  const [selectedRecipeId, setSelectedRecipeId] = useState<string | null>(null)
  const [autoFilledRecipePrompt, setAutoFilledRecipePrompt] = useState<string | null>(null)
  const [lastModePolicy, setLastModePolicy] = useState<MotionModePolicy | null>(null)
  const [lastRunReport, setLastRunReport] = useState<MotionResult['runReport']>(null)
  const [lastQ7Report, setLastQ7Report] = useState<MotionResult['q7Report']>(null)
  const [aiHtml, setAiHtml] = useState<string | null>(null)
  const [aiSpec, setAiSpec] = useState<MotionSpec | null>(null)
  const [aiSkillRefs, setAiSkillRefs] = useState<string[]>([])
  const [aiResources, setAiResources] = useState<{
    styleProfileId?: string
    recipeId?: string
    knowledgeRefs: string[]
    caseRefs: string[]
    primitiveRefs: string[]
  }>({ knowledgeRefs: [], caseRefs: [], primitiveRefs: [] })
  const [aiStages, setAiStages] = useState<MotionStageTrace[]>([])
  const [specExpanded, setSpecExpanded] = useState(true)
  const [aiVersion, setAiVersion] = useState(0)
  const [aiModelUsed, setAiModelUsed] = useState<string | null>(null)
  const [bundledHtml, setBundledHtml] = useState<string | null>(null)
  const [versionHistory, setVersionHistory] = useState<MotionVersionEntry[]>([])
  const [targetScene, setTargetScene] = useState<{
    id: string
    start: number
    end: number
  } | null>(null)
  const [generating, setGenerating] = useState(false)
  const [refining, setRefining] = useState(false)
  const [refineInput, setRefineInput] = useState('')
  const [motionErr, setMotionErr] = useState<string | null>(null)
  // Q4 Creative Design & Styleframe experimental opt-in state (default false -> Static Compatibility)
  const [enableCreativeDesign, setEnableCreativeDesign] = useState(false)
  // Q5 Reference Library 2.0 & Composable Primitives dual independent switches (both default false)
  const [enableVisualReferences, setEnableVisualReferences] = useState(false)
  const [enableQ5Primitives, setEnableQ5Primitives] = useState(false)
  // Q6 experimental opt-in flags (all default false -> Static Compatibility)
  const [enableNarrativeDirector, setEnableNarrativeDirector] = useState(false)
  const [enableMotionSpecV2, setEnableMotionSpecV2] = useState(false)
  const [enableLocalPatchEdit, setEnableLocalPatchEdit] = useState(false)
  const [enableQualityLoopV2, setEnableQualityLoopV2] = useState(false)
  // Q7 progressive experimental opt-in flags (all default false -> Static Compatibility)
  const [q7PanelOpen, setQ7PanelOpen] = useState(false)
  const [enableNativeStyleframe, setEnableNativeStyleframe] = useState(false)
  const [enableMultimodalAssets, setEnableMultimodalAssets] = useState(false)
  const [enableThreeHybrid, setEnableThreeHybrid] = useState(false)
  const [selectedStyleframeAssetId, setSelectedStyleframeAssetId] = useState('')
  const [selectedProductionAssetIds, setSelectedProductionAssetIds] = useState<string[]>([])
  const [authorizeImageGeneration, setAuthorizeImageGeneration] = useState(false)
  const [maxImageCalls, setMaxImageCalls] = useState(1)
  const [imageRouteMode, setImageRouteMode] = useState<RouteMode>(() =>
    imageRegisteredModels.length > 0 ? 'auto' : 'manual',
  )
  const [imageProviderId, setImageProviderId] = useState('')
  const [imageChannelId, setImageChannelId] = useState('')
  const [imageModel, setImageModel] = useState('')
  const [uploadingQ7Asset, setUploadingQ7Asset] = useState(false)

  const revokeImageAuth = useCallback(() => {
    setAuthorizeImageGeneration(false)
    setMaxImageCalls(1)
  }, [])

  const activeImageProvider =
    imageCapableProviders.find((p) => p.id === imageProviderId) ??
    imageCapableProviders[0]

  const activeImageChannels = useMemo(
    () =>
      (activeImageProvider?.channels ?? []).filter(
        (ch) =>
          ch.enabled &&
          (ch.protocolType === 'openai.images.generate' ||
            ch.protocolType === 'fal.queue' ||
            ch.protocolType === 'gemini.generate'),
      ),
    [activeImageProvider],
  )

  const activeImageChannel =
    activeImageChannels.find((ch) => ch.id === imageChannelId) ??
    activeImageChannels[0]

  useEffect(() => {
    if (!activeImageProvider) return
    setImageProviderId((cur) => cur || activeImageProvider.id)
  }, [activeImageProvider])

  useEffect(() => {
    if (!activeImageChannel) {
      setImageChannelId('')
      return
    }
    setImageChannelId((cur) =>
      activeImageChannels.some((ch) => ch.id === cur) ? cur : activeImageChannel.id,
    )
  }, [activeImageChannel, activeImageChannels])

  useEffect(() => {
    if (imageRouteMode !== 'manual' || !activeImageProvider) return
    const matchingRegistered = imageRegisteredModels.find(
      (m) =>
        m.providerId === activeImageProvider.id &&
        (!activeImageChannel || m.channelId === activeImageChannel.id),
    )
    if (matchingRegistered) {
      setImageModel((cur) => cur || matchingRegistered.providerModelId)
    }
  }, [imageRouteMode, activeImageProvider, activeImageChannel, imageRegisteredModels])

  const resolveImageChannelId = () => activeImageChannel?.id

  const hasImageRouteConfigured =
    (imageRouteMode === 'auto' && imageRegisteredModels.length > 0) ||
    (imageRouteMode === 'manual' &&
      Boolean(activeImageProvider) &&
      Boolean(activeImageChannel) &&
      Boolean(imageModel.trim()))
  const [q6BindingReport, setQ6BindingReport] =
    useState<MotionObjectBindingReport | null>(null)
  const [q6ActiveRun, setQ6ActiveRun] = useState<{
    runId: string
    revisionId: string
    htmlSha256: string
    specSha256?: string
  } | null>(null)
  const [q6SelectedObjectId, setQ6SelectedObjectId] = useState<string | null>(null)
  const [q6ExternalSeekSec, setQ6ExternalSeekSec] = useState<number | null>(null)
  const [q6Patching, setQ6Patching] = useState(false)
  const [q6Verifying, setQ6Verifying] = useState(false)
  const [q6VerificationState, setQ6VerificationState] = useState<string | null>(null)
  const templateVerifyAbortRef = useRef<AbortController | null>(null)
  const templateVerifySeqRef = useRef(0)

  const cancelPendingTemplateVerification = useCallback(() => {
    templateVerifySeqRef.current += 1
    if (templateVerifyAbortRef.current) {
      templateVerifyAbortRef.current.abort()
      templateVerifyAbortRef.current = null
    }
  }, [])

  const triggerTemplateRuntimeVerification = useCallback(
    async (inst: {
      runId: string
      revisionId: string
      html: string
      htmlSha256: string
      specSha256: string
      width?: number
      height?: number
      spec?: { canvas?: { duration?: number } } | null
      authorizedAssets?: NonNullable<Awaited<ReturnType<typeof instantiateMotionTemplateApi>>['authorizedAssets']>
      verificationState?: string
    }) => {
      cancelPendingTemplateVerification()
      const seq = templateVerifySeqRef.current
      const controller = new AbortController()
      templateVerifyAbortRef.current = controller
      setQ6VerificationState(inst.verificationState || 'pending_runtime_verification')
      setQ6Verifying(true)
      try {
        const vRes = await verifyTemplateInstanceRuntime({
          runId: inst.runId,
          revisionId: inst.revisionId,
          html: inst.html,
          htmlSha256: inst.htmlSha256,
          specSha256: inst.specSha256,
          width: inst.width,
          height: inst.height,
          durationSec: Number(inst.spec?.canvas?.duration) || 10,
          assetManifest: inst.authorizedAssets ?? [],
          signal: controller.signal,
        })
        if (controller.signal.aborted || templateVerifySeqRef.current !== seq) return
        setQ6VerificationState(vRes.verificationState || (vRes.runtimeVerified ? 'runtime_verified' : 'runtime_verification_failed'))
      } catch (err) {
        if (controller.signal.aborted || templateVerifySeqRef.current !== seq) return
        if (err instanceof DOMException && err.name === 'AbortError') return
        setQ6VerificationState('runtime_verification_failed')
      } finally {
        if (templateVerifySeqRef.current === seq) {
          setQ6Verifying(false)
          if (templateVerifyAbortRef.current === controller) {
            templateVerifyAbortRef.current = null
          }
        }
      }
    },
    [cancelPendingTemplateVerification],
  )

  useEffect(() => {
    return () => {
      cancelPendingTemplateVerification()
    }
  }, [cancelPendingTemplateVerification])
  const [q6VerificationReport, setQ6VerificationReport] = useState<{
    technicalExecutionPassed?: boolean
    visualSafetyPassed?: boolean
    visualEffectObserved?: string
    visualEffectNote?: string
    distinctTimestampsVerified?: number
    elapsedMs?: number
    conflictDetails?: Array<{
      kind: string
      objectId: string
      conflictObjectId?: string
      timeSec: number
      detail: string
    }>
  } | null>(null)
  const [q6PatchError, setQ6PatchError] = useState<string | null>(null)
  const q6PlayerProbeRef = useRef<{
    probeAt: (
      timeSec: number,
      runSessionId: string,
    ) => Promise<{
      probe: RuntimeProbeResult
      jsErrors: string[]
      blankFrameCount: number
    }>
  } | null>(null)
  const q6BeforeProbeRef = useRef<{
    targetObjectId: string
    times: number[]
    probes: RuntimeProbeResult[]
    runSessionId: string
  } | null>(null)
  const registerQ6ProbeApi = useCallback(
    (
      api: {
        probeAt: (
          timeSec: number,
          runSessionId: string,
        ) => Promise<{
          probe: RuntimeProbeResult
          jsErrors: string[]
          blankFrameCount: number
        }>
      } | null,
    ) => {
      q6PlayerProbeRef.current = api
    },
    [],
  )
  const [q6ComparingBefore, setQ6ComparingBefore] = useState(false)
  const [q6PendingNarrativeOverride, setQ6PendingNarrativeOverride] =
    useState<MotionNarrativeOverride | null>(null)
  const [q5VisualRefs, setQ5VisualRefs] = useState<MotionVisualReference[]>([])
  const [selectedReferenceIds, setSelectedReferenceIds] = useState<string[]>([])
  const [q5DrawerOpen, setQ5DrawerOpen] = useState(false)
  const [q5PreviewRef, setQ5PreviewRef] = useState<MotionVisualReference | null>(null)
  const [q5TraceInfo, setQ5TraceInfo] = useState<{
    mode?: string
    attachedIds?: string[]
    codePrimitives?: string[]
  } | null>(null)

  useEffect(() => {
    let active = true
    listMotionResourcesApi()
      .then((data) => {
        if (active) {
          setQ5VisualRefs(data.visualReferences ?? [])
          setMotionRecipes(data.recipes ?? [])
        }
      })
      .catch(() => {})
    void listMotionTemplatesApi()
      .then((res) => {
        if (active) {
          setT2Templates(res.templates ?? [])
        }
      })
      .catch(() => {})
    return () => {
      active = false
    }
  }, [])
  const [interactiveConceptSelect, setInteractiveConceptSelect] = useState(false)
  const [q4RunId, setQ4RunId] = useState<string | null>(null)
  const [q4Phase, setQ4Phase] = useState<string>('')
  const [q4Exploration, setQ4Exploration] = useState<MotionCreativeExploration | null>(null)
  const [q4Brief, setQ4Brief] = useState<MotionCreativeBrief | null>(null)
  const [q4Styleframes, setQ4Styleframes] = useState<MotionStyleframeArtifact[]>([])
  const [q4FrozenArt, setQ4FrozenArt] = useState<MotionFrozenArtDirection | null>(null)
  const [q4Expanded, setQ4Expanded] = useState(true)
  const qualityLoopAbortRef = useRef<AbortController | null>(null)
  const qualityRunTokenRef = useRef<number>(0)
  const qualityStopIntentRef = useRef<'accept_draft' | 'cancel' | null>(null)
  const activeQualityRunRef = useRef<{
    runId: string
    revisionId: string
    html: string
    htmlSha256?: string
    samplingPlan?: MotionSamplingPlan | null
    maxRepairRounds: number
    mode: MotionMode
    durationSec: number
    aspectRatio: MotionAspectRatio
    spec?: MotionSpec | null
  } | null>(null)

  // Always-live stage scene — opens directly into a running 60fps workbench
  const [scene, setScene] = useState<{
    presetId: string
    title: string
    subtitle: string
    accent: string
    durationSec: number
    aspectRatio: MotionAspectRatio
  }>({
    presetId: initialPreset.id,
    title: locale === 'zh' ? initialPreset.nameZh : initialPreset.nameEn,
    subtitle: locale === 'zh' ? initialPreset.descZh : initialPreset.descEn,
    accent: initialPreset.accent,
    durationSec: initialPreset.defaultDuration,
    aspectRatio: initialPreset.defaultRatio,
  })

  // Close popovers on outside click / Escape
  useEffect(() => {
    if (!openPopover) return
    const onDown = (e: MouseEvent) => {
      if (railRef.current && !railRef.current.contains(e.target as Node)) {
        setOpenPopover(null)
      }
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpenPopover(null)
    }
    window.addEventListener('mousedown', onDown)
    window.addEventListener('keydown', onKey)
    return () => {
      window.removeEventListener('mousedown', onDown)
      window.removeEventListener('keydown', onKey)
    }
  }, [openPopover])

  // Global Ctrl+V clipboard image paste for Logo
  useEffect(() => {
    const onPaste = (e: ClipboardEvent) => {
      const items = e.clipboardData?.items
      if (!items) return
      for (const item of Array.from(items)) {
        if (item.type.startsWith('image/')) {
          const file = item.getAsFile()
          if (!file) continue
          e.preventDefault()
          void handleUploadLogo(file)
          break
        }
      }
    }
    window.addEventListener('paste', onPaste)
    return () => window.removeEventListener('paste', onPaste)
  }, [])

  const activePreset =
    MOTION_PRESETS.find((p) => p.id === selectedPresetId) ?? MOTION_PRESETS[0]

  useEffect(() => {
    let cancelled = false
    setBundledHtml(null)
    void loadBundledMotionExample(selectedPresetId).then((html) => {
      if (!cancelled) setBundledHtml(html)
    })
    return () => {
      cancelled = true
    }
  }, [selectedPresetId])

  const visiblePresets =
    category === 'all'
      ? MOTION_PRESETS
      : MOTION_PRESETS.filter((p) => p.category === category)

  const presetHtml = useMemo(
    () =>
      buildDemoMotionHtml({
        presetId: scene.presetId,
        title: scene.title,
        subtitle: scene.subtitle,
        accent: scene.accent,
        durationSec: scene.durationSec,
        logoUrl: logoAsset?.url ?? null,
      }),
    [scene, logoAsset],
  )

  const activeHtml = aiHtml ?? bundledHtml ?? presetHtml

  const canUseRealAI =
    (routeMode === 'auto' && textRegisteredModels.length > 0) ||
    (routeMode === 'manual' &&
      Boolean(activeProvider) &&
      Boolean(modelId.trim()))

  const handleUploadLogo = async (file: File | undefined) => {
    if (!file) return
    setUploadingLogo(true)
    setLogoErr(null)
    try {
      const uploaded = await uploadAsset(file)
      setLogoAsset(uploaded)
      setOpenPopover(null)
    } catch (err) {
      setLogoErr((err as Error).message)
    } finally {
      setUploadingLogo(false)
    }
  }

  const handleImportLogoSource = async () => {
    const src = logoSourceInput.trim()
    if (!src) return
    setUploadingLogo(true)
    setLogoErr(null)
    try {
      const imported = await importAsset(src, 'motion-logo')
      setLogoAsset(imported)
      setLogoSourceInput('')
      setOpenPopover(null)
    } catch (err) {
      setLogoErr((err as Error).message)
    } finally {
      setUploadingLogo(false)
    }
  }

  const handleFetchModels = async (pid?: string) => {
    const targetId = pid || activeProvider?.id
    if (!targetId) return
    setFetchingProv(targetId)
    try {
      const res = await fetchProviderModels(targetId)
      setFetchedByProv((prev) => ({ ...prev, [targetId]: res.models ?? [] }))
    } catch {
      // ignore fetch error silently
    } finally {
      setFetchingProv(null)
    }
  }

  const handleUploadQ7Image = async (
    file: File | undefined,
    target: 'styleframe' | 'production',
  ) => {
    if (!file) return
    setUploadingQ7Asset(true)
    setMotionErr(null)
    try {
      const uploaded =
        target === 'styleframe'
          ? await uploadMotionStyleframeApi(file)
          : await uploadAsset(file)
      void queryClient.invalidateQueries({ queryKey: ['assets'] })
      revokeImageAuth()
      if (target === 'styleframe') {
        setSelectedStyleframeAssetId(uploaded.id)
      } else {
        setSelectedProductionAssetIds((prev) =>
          prev.includes(uploaded.id) ? prev : [...prev, uploaded.id],
        )
      }
    } catch (err) {
      setMotionErr((err as Error).message)
    } finally {
      setUploadingQ7Asset(false)
    }
  }

  const selectPreset = (preset: MotionPreset) => {
    setAutoStyle(false)
    setSelectedPresetId(preset.id)
    setAiHtml(null)
    setBundledHtml(null)
    setAiSpec(null)
    setAiSkillRefs([])
    setAiResources({ knowledgeRefs: [], caseRefs: [], primitiveRefs: [] })
    setAiStages([])
    setLastAudit(null)
    setCritiqueBanner(null)
    setVersionHistory([])
    setTargetScene(null)
    setAiVersion(0)
    setAiModelUsed(null)
    setMotionErr(null)
    setScene({
      presetId: preset.id,
      title: prompt.trim()
        ? prompt.trim().slice(0, 26)
        : locale === 'zh'
          ? preset.nameZh
          : preset.nameEn,
      subtitle:
        prompt.trim().length > 26
          ? prompt.trim()
          : locale === 'zh'
            ? preset.descZh
            : preset.descEn,
      accent: preset.accent,
      durationSec: smartDuration ? preset.defaultDuration : scene.durationSec,
      aspectRatio: smartRatio ? preset.defaultRatio : scene.aspectRatio,
    })
  }

  const resolveTextChannelId = () =>
    activeProvider?.channels.find(
      (ch) =>
        (ch.protocolType === 'openai.chat' ||
          ch.protocolType === 'openai.responses' ||
          ch.protocolType === 'anthropic.messages' ||
          ch.protocolType === 'gemini.generate') &&
        ch.enabled,
    )?.id

  const handleGenerate = async () => {
    const trimmed = prompt.trim()
    setMotionErr(null)

    if (!canUseRealAI) {
      // Zero-key / instant local GSAP preset application
      setAiHtml(null)
      setAiVersion(0)
      setAiModelUsed(null)
      setScene((prev) => ({
        ...prev,
        presetId: activePreset.id,
        title: trimmed
          ? trimmed.slice(0, 26)
          : locale === 'zh'
            ? activePreset.nameZh
            : activePreset.nameEn,
        subtitle:
          trimmed.length > 26
            ? trimmed
            : prev.subtitle ||
              (locale === 'zh' ? activePreset.descZh : activePreset.descEn),
      }))
      return
    }

    const effectivePrompt =
      trimmed ||
      (locale === 'zh' ? activePreset.promptZh : activePreset.promptEn)
    genAbortRef.current?.abort()
    qualityRunTokenRef.current += 1
    qualityLoopAbortRef.current?.abort()
    qualityLoopAbortRef.current = null
    activeQualityRunRef.current = null
    setCritiquing(false)
    const controller = new AbortController()
    genAbortRef.current = controller
    setGenerating(true)

    const finishQ4AfterDesign = async (designRes: MotionDesignRunResponse) => {
      setQ4RunId(designRes.runId)
      setQ4Phase(designRes.designPhase)
      setQ4Exploration(designRes.exploration ?? null)
      setQ4Brief(designRes.creativeBrief ?? null)
      setQ4Styleframes(designRes.styleframes ?? [])
      setQ4FrozenArt(designRes.frozenArtDirection ?? null)
      if (designRes.runReport) {
        const rr = designRes.runReport as Record<string, unknown>
        setLastRunReport(rr)
        if (rr.modePolicy) {
          setLastModePolicy(rr.modePolicy as MotionModePolicy)
        }
        if (rr.q7Report) {
          setLastQ7Report(rr.q7Report as Record<string, unknown>)
        }
      }
      if (designRes.spec) setAiSpec(designRes.spec)

      if (designRes.nextAction === 'select_concept') {
        setCritiqueBanner({
          status: 'needs_review',
          message:
            locale === 'zh'
              ? '已生成多个差异化创意概念，请在左侧选择方案后继续生成样稿与动效。'
              : 'Multiple creative concepts ready; pick one in the left panel to continue.',
        })
        return
      }

      // Render any pending static Styleframes inside the strict null-origin sandbox.
      let pending = (designRes.styleframePayloads ?? []).filter(
        (p) => p.renderStatus === 'pending' && p.html,
      )
      let safetyLoop = 0
      while (pending.length > 0 && safetyLoop < 4) {
        safetyLoop++
        const nextPending: typeof pending = []
        for (const sf of pending) {
          setQ4Phase(`rendering:${sf.styleframeId}`)
          const rendered = await renderStyleframeInSandbox({
            html: sf.html!,
            width: sf.spec.width || 960,
            height: sf.spec.height || 540,
            signal: controller.signal,
          })
          const subRes = await submitStyleframeRenderApi(
            designRes.runId,
            sf.styleframeId,
            {
              version: sf.version,
              htmlSha256: sf.htmlSha256,
              renderStatus: rendered.renderStatus,
              dataUrl: rendered.dataUrl,
              clientIsBlank: rendered.clientIsBlank,
              failureReason: rendered.failureReason,
              idempotencyKey: `${sf.styleframeId}-v${sf.version}`,
            },
            controller.signal,
          )
          setQ4Styleframes((prev) => {
            const others = prev.filter((x) => x.spec.styleframeId !== subRes.styleframe.spec.styleframeId)
            return [...others, subRes.styleframe]
          })
          if (subRes.needsRevision && subRes.revisedHtml) {
            nextPending.push({
              ...sf,
              version: subRes.styleframe.version,
              htmlSha256: subRes.styleframe.htmlSha256,
              html: subRes.revisedHtml,
              renderStatus: 'pending',
            })
          }
        }
        pending = nextPending
      }

      setQ4Phase('implementing')
      const implRes = await implementMotionRunApi(
        designRes.runId,
        { idempotencyKey: 'impl-1' },
        controller.signal,
      )
      setQ4Phase('implemented')
      setQ4FrozenArt(implRes.frozenArtDirection ?? null)
      setLastModePolicy(implRes.modePolicy ?? null)
      setLastRunReport(implRes.runReport ?? null)
      setLastQ7Report(implRes.q7Report ?? null)
      setAiHtml(implRes.html)
      setAiSpec(implRes.spec ?? null)
      setAiSkillRefs(implRes.skillRefs ?? [])
      setAiVersion(1)
      setAiModelUsed(implRes.model || null)
      setTargetScene(null)
      setVersionHistory([
        {
          version: 1,
          revisionId: implRes.revisionId || 'rev-000',
          label: `v1 · q4-${motionMode}`,
          html: implRes.html,
          spec: implRes.spec ?? null,
          model: implRes.model || null,
          assetManifest: implRes.assetManifest ?? [],
        },
      ])
      if (implRes.runId && implRes.qualityLoop?.enabled) {
        startUnifiedQualityLoop(
          {
            runId: implRes.runId,
            revisionId: implRes.revisionId || 'rev-000',
            html: implRes.html,
            htmlSha256: implRes.htmlSha256,
            samplingPlan: implRes.samplingPlan ?? null,
            maxRepairRounds: implRes.qualityLoop.maxRepairRounds,
            mode: motionMode,
            durationSec: implRes.durationSec || scene.durationSec,
            aspectRatio: (implRes.aspectRatio as MotionAspectRatio) || scene.aspectRatio,
            spec: implRes.spec ?? null,
          },
          implRes.spec ?? null,
          implRes.model || null,
        )
      } else {
        setCritiqueBanner({
          status: 'needs_review',
          message:
            locale === 'zh'
              ? '创意简报初稿已生成（快速模式或未启用自动审片）'
              : 'Creative brief draft ready (fast mode or auto review off)',
        })
      }
    }

    setLastModePolicy(null)
    setLastRunReport(null)
    setLastQ7Report(null)
    setAiStages([])
    setCritiqueBanner(null)

    try {
      const isFastMode = motionMode === 'fast'
      const effectiveAuthorizeImageGen =
        !isFastMode &&
        q7PanelOpen &&
        (enableNativeStyleframe || enableMultimodalAssets) &&
        authorizeImageGeneration &&
        hasImageRouteConfigured

      if (enableCreativeDesign && !isFastMode) {
        setQ4Phase('designing')
        const designRes = await createMotionDesignRunApi(
          {
            prompt: effectivePrompt,
            stylePreset: autoStyle ? '' : activePreset.id,
            aspectRatio: scene.aspectRatio,
            durationSec: scene.durationSec,
            logoUrl: logoAsset?.url,
            language: locale,
            mode: motionMode,
            entryMode,
            recipeId:
              entryMode === 'template' && selectedRecipeId
                ? selectedRecipeId
                : undefined,
            routeMode,
            providerId: routeMode === 'manual' ? activeProvider?.id : undefined,
            channelId: routeMode === 'manual' ? resolveTextChannelId() : undefined,
            model: routeMode === 'manual' ? modelId.trim() : undefined,
            enableCreativeDesign: true,
            enableVisualReferences: enableVisualReferences || selectedReferenceIds.length > 0,
            enableQ5Primitives,
            enableNarrativeDirector,
            enableMotionSpecV2: enableMotionSpecV2 || enableThreeHybrid,
            enableLocalPatchEdit: enableLocalPatchEdit || enableThreeHybrid,
            enableQualityLoopV2,
            enableNativeStyleframe,
            enableMultimodalAssets,
            enableThreeHybrid,
            authorizeImageGeneration: effectiveAuthorizeImageGen,
            maxImageCalls: effectiveAuthorizeImageGen ? maxImageCalls : undefined,
            imageRouteMode: effectiveAuthorizeImageGen ? imageRouteMode : undefined,
            imageProviderId:
              effectiveAuthorizeImageGen && imageRouteMode === 'manual'
                ? activeImageProvider?.id
                : undefined,
            imageChannelId:
              effectiveAuthorizeImageGen && imageRouteMode === 'manual'
                ? resolveImageChannelId()
                : undefined,
            imageModel:
              effectiveAuthorizeImageGen && imageRouteMode === 'manual'
                ? imageModel.trim() || undefined
                : undefined,
            styleframeAssetId:
              enableNativeStyleframe && selectedStyleframeAssetId
                ? selectedStyleframeAssetId
                : undefined,
            strictStyleframeReuse:
              enableNativeStyleframe && Boolean(selectedStyleframeAssetId)
                ? true
                : undefined,
            authorizedAssetIds:
              enableMultimodalAssets && selectedProductionAssetIds.length > 0
                ? selectedProductionAssetIds
                : undefined,
            narrativeOverride: q6PendingNarrativeOverride ?? undefined,
            referenceIds: selectedReferenceIds.length > 0 ? selectedReferenceIds : undefined,
            interactiveConceptSelect: motionMode === 'pro' && interactiveConceptSelect,
          },
          controller.signal,
        )
        await finishQ4AfterDesign(designRes)
        return
      }

      const res = await generateMotionApi(
        {
          prompt: effectivePrompt,
          stylePreset: autoStyle ? '' : activePreset.id,
          aspectRatio: scene.aspectRatio,
          durationSec: scene.durationSec,
          logoUrl: logoAsset?.url,
          language: locale,
          mode: motionMode,
          entryMode,
          recipeId:
            entryMode === 'template' && selectedRecipeId
              ? selectedRecipeId
              : undefined,
          routeMode,
          providerId: routeMode === 'manual' ? activeProvider?.id : undefined,
          channelId: routeMode === 'manual' ? resolveTextChannelId() : undefined,
          model: routeMode === 'manual' ? modelId.trim() : undefined,
          enableVisualReferences: enableVisualReferences || selectedReferenceIds.length > 0,
          enableQ5Primitives,
          enableNarrativeDirector,
          enableMotionSpecV2: !isFastMode && (enableMotionSpecV2 || enableThreeHybrid),
          enableLocalPatchEdit: !isFastMode && (enableLocalPatchEdit || enableThreeHybrid),
          enableQualityLoopV2: !isFastMode && enableQualityLoopV2,
          enableNativeStyleframe: !isFastMode && enableNativeStyleframe,
          enableMultimodalAssets: !isFastMode && enableMultimodalAssets,
          enableThreeHybrid: !isFastMode && enableThreeHybrid,
          authorizeImageGeneration: effectiveAuthorizeImageGen,
          maxImageCalls: effectiveAuthorizeImageGen ? maxImageCalls : undefined,
          imageRouteMode: effectiveAuthorizeImageGen ? imageRouteMode : undefined,
          imageProviderId:
            effectiveAuthorizeImageGen && imageRouteMode === 'manual'
              ? activeImageProvider?.id
              : undefined,
          imageChannelId:
            effectiveAuthorizeImageGen && imageRouteMode === 'manual'
              ? resolveImageChannelId()
              : undefined,
          imageModel:
            effectiveAuthorizeImageGen && imageRouteMode === 'manual'
              ? imageModel.trim() || undefined
              : undefined,
          styleframeAssetId:
            !isFastMode && enableNativeStyleframe && selectedStyleframeAssetId
              ? selectedStyleframeAssetId
              : undefined,
          strictStyleframeReuse:
            !isFastMode && enableNativeStyleframe && Boolean(selectedStyleframeAssetId)
              ? true
              : undefined,
          authorizedAssetIds:
            !isFastMode && enableMultimodalAssets && selectedProductionAssetIds.length > 0
              ? selectedProductionAssetIds
              : undefined,
          narrativeOverride: q6PendingNarrativeOverride ?? undefined,
          referenceIds: selectedReferenceIds.length > 0 ? selectedReferenceIds : undefined,
        },
        controller.signal,
      )
      setQ6PendingNarrativeOverride(null)
      setLastModePolicy(res.modePolicy ?? null)
      setLastRunReport(res.runReport ?? null)
      setLastQ7Report(res.q7Report ?? null)
      setAiHtml(res.html)
      setAiSpec(res.spec ?? null)
      setQ6BindingReport(res.objectBindingReport ?? null)
      setQ6SelectedObjectId(null)
      setQ6PatchError(null)
      setQ6VerificationState(null)
      setQ6ComparingBefore(false)
      if (res.runId && res.revisionId && res.htmlSha256) {
        setQ6ActiveRun({
          runId: res.runId,
          revisionId: res.revisionId,
          htmlSha256: res.htmlSha256,
          specSha256: res.specSha256,
        })
      } else {
        setQ6ActiveRun(null)
      }
      try {
        localStorage.setItem(
          'canvloom.motion.lastSavedWork',
          JSON.stringify({
            html: res.html,
            spec: res.spec ?? null,
            durationSec: res.durationSec || scene.durationSec,
            aspectRatio: res.aspectRatio || scene.aspectRatio,
            savedAt: Date.now(),
          }),
        )
      } catch {
        // ignore storage quota errors
      }
      setAiSkillRefs(res.skillRefs ?? [])
      const rt = (res as unknown as {
        retrievalTrace?: {
          visualReferenceMode?: string
          attachedVisualReferences?: Array<{ referenceId: string }>
          referencedPrimitivesInCode?: string[]
        }
      }).retrievalTrace
      if (rt) {
        setQ5TraceInfo({
          mode: rt.visualReferenceMode,
          attachedIds: Array.from(
            new Set((rt.attachedVisualReferences ?? []).map((x) => x.referenceId)),
          ),
          codePrimitives: rt.referencedPrimitivesInCode ?? [],
        })
      } else {
        setQ5TraceInfo(null)
      }
      setAiResources({
        styleProfileId: res.styleProfileId,
        recipeId: res.recipeId,
        knowledgeRefs: res.knowledgeRefs ?? [],
        caseRefs: res.caseRefs ?? [],
        primitiveRefs: res.primitiveRefs ?? [],
      })
      setAiStages(res.stages ?? [])
      setAiVersion(1)
      setAiModelUsed(res.model || null)
      setTargetScene(null)
      setVersionHistory([
        {
          version: 1,
          revisionId: res.revisionId || 'rev-000',
          label: `v1 · ${motionMode}`,
          html: res.html,
          spec: res.spec ?? null,
          model: res.model || null,
          assetManifest: res.assetManifest ?? [],
        },
      ])
      if (
        (res.technicalReport && !res.technicalReport.passed) ||
        res.finishReason === 'length'
      ) {
        setCritiqueBanner({
          status: 'needs_review',
          message:
            locale === 'zh'
              ? '生成代码未通过第一层技术门禁（可能输出截断或缺少时间轴），建议点击「VLM 审片」或对话微调修复。'
              : 'Generated HTML failed Layer 1 technical gate (truncated or missing timeline). Run VLM Audit or refine.',
        })
      } else if (res.runId && res.qualityLoop?.enabled) {
        const runMeta = {
          runId: res.runId,
          revisionId: res.revisionId || 'rev-000',
          html: res.html,
          htmlSha256: res.htmlSha256,
          samplingPlan: res.samplingPlan ?? null,
          maxRepairRounds: res.qualityLoop.maxRepairRounds,
          mode: motionMode,
          durationSec: res.durationSec || scene.durationSec,
          aspectRatio: (res.aspectRatio as MotionAspectRatio) || scene.aspectRatio,
          spec: res.spec ?? null,
        }
        startUnifiedQualityLoop(runMeta, res.spec ?? null, res.model || null)
      } else {
        setCritiqueBanner({
          status: 'needs_review',
          message:
            locale === 'zh'
              ? '初稿已生成 · 正在执行零付费成片完整性检查（未开启艺术审片）…'
              : 'Draft ready · Running zero-paid piece integrity check (artistic critique off)…',
        })
        const integrityToken = ++qualityRunTokenRef.current
        void runZeroPaidIntegrityCheck({
          html: res.html,
          durationSec: res.durationSec || scene.durationSec,
          aspectRatio: (res.aspectRatio as MotionAspectRatio) || scene.aspectRatio,
          spec: res.spec ?? null,
          runId: res.runId,
          revisionId: res.revisionId || 'rev-000',
          samplingPlan: res.samplingPlan ?? null,
        })
          .then((intRes) => {
            if (qualityRunTokenRef.current !== integrityToken) return
            if (intRes.status === 'PIECE_INTEGRITY_FAILED') {
              setCritiqueBanner({
                status: 'failed',
                message:
                  locale === 'zh'
                    ? `成片完整性检测未通过 [${intRes.failureCategory}]：${intRes.integrityReport.summary}（保留预览/手动编辑与知情导出，未自动发起付费重生成）`
                    : `Piece integrity failed [${intRes.failureCategory}]: ${intRes.integrityReport.summary} (preview, manual edit & informed export preserved; no paid regeneration triggered)`,
              })
            } else if (intRes.status === 'INVALID_RENDER') {
              setCritiqueBanner({
                status: 'failed',
                message:
                  locale === 'zh'
                    ? `渲染环境异常 [INVALID_RENDER]：${intRes.integrityReport.summary}（非模型作品故障）`
                    : `Render environment issue [INVALID_RENDER]: ${intRes.integrityReport.summary}`,
              })
            } else if (intRes.status === 'INSUFFICIENT_EVIDENCE') {
              setCritiqueBanner({
                status: 'needs_review',
                message:
                  locale === 'zh'
                    ? '成片完整性证据不足（未完成视觉评估），建议预览确认后再导出。'
                    : 'Insufficient integrity evidence (not evaluated); preview before exporting.',
              })
            } else {
              setCritiqueBanner({
                status: 'needs_review',
                message:
                  locale === 'zh'
                    ? '初稿已通过零付费基础完整性技术检查（快速模式或已关闭自动审片，尚未完成艺术质量评估）'
                    : 'Draft passed zero-paid technical integrity check (fast mode or quality loop off; artistic quality not evaluated)',
              })
            }
          })
          .catch(() => {
            if (qualityRunTokenRef.current !== integrityToken) return
            setCritiqueBanner({
              status: 'needs_review',
              message:
                locale === 'zh'
                  ? '初稿已生成（完整性检查未完成，尚未完成艺术审片）'
                  : 'Draft ready (integrity check incomplete; artistic critique not run)',
            })
          })
      }
    } catch (err) {
      setQ4Phase((prev) =>
        prev === 'designing' || prev === 'implementing' || prev.startsWith('rendering:')
          ? ''
          : prev,
      )
      if ((err as Error).name !== 'AbortError') {
        setMotionErr((err as Error).message)
      }
    } finally {
      if (genAbortRef.current === controller) {
        genAbortRef.current = null
      }
      // Q8-P0-01: Per-run paid authorization MUST expire on completion, cancel, or failure.
      revokeImageAuth()
      setGenerating(false)
    }
  }

  const startUnifiedQualityLoop = (
    runMeta: {
      runId: string
      revisionId: string
      html: string
      htmlSha256?: string
      samplingPlan?: MotionSamplingPlan | null
      maxRepairRounds: number
      mode: MotionMode
      durationSec: number
      aspectRatio: MotionAspectRatio
      spec?: MotionSpec | null
    },
    specForHistory: MotionSpec | null,
    modelForHistory: string | null,
  ) => {
    const token = ++qualityRunTokenRef.current
    qualityStopIntentRef.current = 'cancel'
    qualityLoopAbortRef.current?.abort()
    qualityStopIntentRef.current = null
    const qlAbort = new AbortController()
    qualityLoopAbortRef.current = qlAbort
    activeQualityRunRef.current = runMeta
    setCritiquing(true)
    setCritiqueBanner({
      status: 'needs_review',
      message:
        locale === 'zh'
          ? '初稿尚未完成艺术审片 · 正在启动 Q2 后端权威视觉审片…'
          : 'Draft pending artistic critique · Starting authoritative visual audit…',
    })

    void runMotionQualityLoop({
      runId: runMeta.runId,
      initialRevisionId: runMeta.revisionId,
      initialHtml: runMeta.html,
      initialHtmlSha256: runMeta.htmlSha256,
      durationSec: runMeta.durationSec,
      aspectRatio: runMeta.aspectRatio,
      spec: runMeta.spec,
      samplingPlan: runMeta.samplingPlan,
      mode: runMeta.mode,
      maxRepairRounds: runMeta.maxRepairRounds,
      locale,
      critiqueRoute: {
        routeMode,
        providerId: routeMode === 'manual' ? activeProvider?.id : undefined,
        channelId: routeMode === 'manual' ? resolveTextChannelId() : undefined,
        model: routeMode === 'manual' ? modelId.trim() : undefined,
      },
      signal: qlAbort.signal,
      getStopIntent: () => qualityStopIntentRef.current,
      onProgress: (p) => {
        if (qualityRunTokenRef.current !== token) return
        setCritiqueBanner({ status: 'needs_review', message: p.message })
      },
    })
      .then((finalRes) => {
        if (qualityRunTokenRef.current !== token || !finalRes) return
        activeQualityRunRef.current = null
        if (finalRes.critique) {
          setLastAudit({
            status: finalRes.critique.passed ? 'passed' : 'needs_review',
            passed: finalRes.critique.passed,
            technicalPass: finalRes.critique.technical?.passed,
            score: finalRes.critique.artisticScore ?? undefined,
            summary: finalRes.critique.summary,
            issues: finalRes.critique.defects.map((d) => d.evidence),
            reviewLimitations: finalRes.critique.reviewLimitations,
            model: finalRes.critique.model,
            routeMode: finalRes.critique.routeMode,
          })
        }
        const scoreText =
          typeof finalRes.critique?.artisticScore === 'number'
            ? ` (${finalRes.critique.artisticScore.toFixed(1)})`
            : ''

        if (finalRes.status === 'failed') {
          setCritiqueBanner({
            status: 'failed',
            message:
              locale === 'zh'
                ? `视觉质量闭环失败（无合格可交付候选）：${finalRes.stopReason || '浏览器渲染或技术门禁失败'}`
                : `Quality loop failed (no eligible deliverable): ${finalRes.stopReason || 'render or technical hard-gate failed'}`,
          })
          return
        }

        if (finalRes.html && finalRes.html !== runMeta.html) {
          setAiHtml(finalRes.html)
          setVersionHistory((prev) => {
            const resVer = appendEditedVersion(
              { history: prev, activeVersion: aiVersion },
              {
                baseVersion: aiVersion,
                baseRevisionId: q6ActiveRun?.revisionId || 'rev-000',
                revisionId: finalRes.selectedRevisionId || undefined,
                labelSuffix: `q2-${finalRes.selectedRevisionId || 'repaired'}`,
                html: finalRes.html!,
                spec: specForHistory,
                model: modelForHistory,
              },
            )
            setAiVersion(resVer.entry.version)
            return resVer.state.history
          })
          setCritiqueBanner({
            status: finalRes.status === 'succeeded' ? 'repaired' : 'needs_review',
            message:
              locale === 'zh'
                ? `Q2 定向修复完成${scoreText}：${finalRes.critique?.summary || finalRes.selectionReason || ''}`
                : `Q2 targeted repair completed${scoreText}: ${finalRes.critique?.summary || finalRes.selectionReason || ''}`,
          })
        } else if (finalRes.rolledBack) {
          setCritiqueBanner({
            status: 'needs_review',
            message:
              locale === 'zh'
                ? `修复候选未优于初稿，已回退保留最佳版本${scoreText}（${finalRes.selectionReason || finalRes.stopReason || ''}）`
                : `Repair did not improve over draft; rolled back to best revision${scoreText} (${finalRes.selectionReason || finalRes.stopReason || ''})`,
          })
        } else if (finalRes.status === 'succeeded' && finalRes.critique?.passed) {
          setCritiqueBanner({
            status: 'passed',
            message: `${finalRes.critique.summary || t('motion.vlmPassed')}${scoreText}`,
          })
        } else if (finalRes.critique?.evaluationStatus === 'not_evaluated') {
          setCritiqueBanner({
            status: 'needs_review',
            message:
              locale === 'zh'
                ? `艺术质量未评估（not_evaluated · degraded_no_vision）：${finalRes.stopReason || finalRes.critique.summary}`
                : `Artistic quality not_evaluated (degraded_no_vision): ${finalRes.stopReason || finalRes.critique.summary}`,
          })
        } else {
          setCritiqueBanner({
            status: 'needs_review',
            message:
              locale === 'zh'
                ? `交付为技术合格草稿（状态：${finalRes.status}）${scoreText}：${finalRes.stopReason || finalRes.critique?.summary || '艺术审片未完全达标'}`
                : `Delivered technically valid draft (status: ${finalRes.status})${scoreText}: ${finalRes.stopReason || finalRes.critique?.summary || 'artistic target not fully met'}`,
          })
        }
      })
      .catch((qlErr) => {
        if (qualityRunTokenRef.current !== token) return
        activeQualityRunRef.current = null
        if ((qlErr as Error).name !== 'AbortError') {
          setCritiqueBanner({
            status: 'failed',
            message:
              locale === 'zh'
                ? `视觉审片异常中断：${(qlErr as Error).message}`
                : `Visual critique failed: ${(qlErr as Error).message}`,
          })
        }
      })
      .finally(() => {
        if (qualityRunTokenRef.current !== token) return
        if (qualityLoopAbortRef.current === qlAbort) {
          qualityLoopAbortRef.current = null
        }
        setCritiquing(false)
      })
  }

  const handleStopQualityLoop = (action: 'cancel' | 'accept_draft') => {
    const active = activeQualityRunRef.current
    const token = ++qualityRunTokenRef.current
    // Set single authoritative stop intent BEFORE aborting so qualityLoop.ts never fires a competing cancel!
    qualityStopIntentRef.current = action
    qualityLoopAbortRef.current?.abort()
    qualityLoopAbortRef.current = null
    activeQualityRunRef.current = null
    setCritiquing(false)
    if (active) {
      void finalizeMotionRunApi(active.runId, action)
        .then((res) => {
          if (qualityRunTokenRef.current !== token) return
          if (res.status === 'failed') {
            setCritiqueBanner({
              status: 'failed',
              message:
                locale === 'zh'
                  ? `无法交付候选（状态：failed）：${res.stopReason || '无通过技术/安全硬门槛的候选版本'}`
                  : `Cannot deliver candidate (status: failed): ${res.stopReason || 'no eligible revision exists'}`,
            })
            return
          }
          if (res.html && res.html !== active.html) {
            setAiHtml(res.html)
          }
          const qlState = res.qualityLoopStatus || res.status
          setCritiqueBanner({
            status: res.status === 'succeeded' ? 'passed' : 'needs_review',
            message:
              locale === 'zh'
                ? `后端已确认终态（${qlState} · 选定 ${res.selectedRevisionId || 'rev-000'}）：${res.stopReason || ''}`
                : `Finalized by backend (${qlState} · selected ${res.selectedRevisionId || 'rev-000'}): ${res.stopReason || ''}`,
          })
        })
        .catch((err) => {
          if (qualityRunTokenRef.current !== token) return
          setCritiqueBanner({
            status: 'failed',
            message:
              locale === 'zh'
                ? `终止审片失败（未交付不合格候选）：${(err as Error).message}`
                : `Failed to finalize run: ${(err as Error).message}`,
          })
        })
    }
  }

  const handleRefine = async () => {
    const instruction = refineInput.trim()
    if (!instruction || refining) return
    setMotionErr(null)

    if (!canUseRealAI) {
      setMotionErr(
        locale === 'zh'
          ? '请先配置并选择代码模型（文本 LLM），即可使用对话式二次微调。'
          : 'Configure & select a Code LLM first to use conversational refinement.',
      )
      return
    }

    setRefining(true)
    try {
      const res = await refineMotionApi({
        currentHtml: activeHtml,
        instruction,
        sceneId: targetScene?.id,
        timeRange: targetScene ? [targetScene.start, targetScene.end] : undefined,
        spec: aiSpec,
        aspectRatio: scene.aspectRatio,
        durationSec: scene.durationSec,
        logoUrl: logoAsset?.url,
        language: locale,
        routeMode,
        providerId: routeMode === 'manual' ? activeProvider?.id : undefined,
        channelId: routeMode === 'manual' ? resolveTextChannelId() : undefined,
        model: routeMode === 'manual' ? modelId.trim() : undefined,
      })
      const refined = appendEditedVersion(
        { history: versionHistory, activeVersion: aiVersion },
        {
          baseVersion: aiVersion,
          labelSuffix: targetScene ? targetScene.id : 'refine',
          html: res.html,
          spec: aiSpec,
          model: res.model || aiModelUsed,
        },
      )
      setAiHtml(res.html)
      setAiVersion(refined.entry.version)
      setAiModelUsed(res.model || null)
      setVersionHistory(refined.state.history)
      setRefineInput('')
    } catch (err) {
      setMotionErr((err as Error).message)
    } finally {
      setRefining(false)
    }
  }

  const categories: { key: MotionCategory; label: string }[] = [
    { key: 'all', label: t('motion.catAll') },
    { key: 'brand', label: t('motion.catBrand') },
    { key: 'knowledge', label: t('motion.catKnowledge') },
    { key: 'vfx', label: t('motion.catVfx') },
    { key: 'story', label: t('motion.catStory') },
  ]

  const modelButtonLabel =
    routeMode === 'auto'
      ? textRegisteredModels.length > 0
        ? `AUTO · ${textRegisteredModels[0].providerModelId}`
        : 'AUTO'
      : modelId.trim() || t('motion.modelBtn')

  const isNarrowWorkspace = workspaceTier === 'narrow'
  const showSidebarPanel = isNarrowWorkspace ? narrowDrawerOpen : !sidebarCollapsed

  // Restore lightweight project snapshot on mount so refresh preserves state
  const snapshotRestoredRef = useRef(false)
  useEffect(() => {
    if (snapshotRestoredRef.current) return
    snapshotRestoredRef.current = true
    try {
      const raw = window.localStorage.getItem('canvloom.motion.projectSnapshot.v1')
      if (!raw) return
      const snap = JSON.parse(raw) as {
        entryMode?: MotionEntryMode
        activeT2TemplateId?: string | null
        title?: string
        subtitle?: string
        aspectRatio?: MotionAspectRatio
        durationSec?: number
        aiVersion?: number
        lastSavedAt?: string | null
      }
      if (snap.entryMode === 'free' || snap.entryMode === 'template' || snap.entryMode === 'pro') {
        setEntryMode(snap.entryMode)
      }
      if (typeof snap.activeT2TemplateId === 'string') {
        setActiveT2TemplateId(snap.activeT2TemplateId)
      }
      if (snap.title || snap.aspectRatio || snap.durationSec) {
        setScene((prev) => ({
          ...prev,
          title: snap.title || prev.title,
          subtitle: snap.subtitle ?? prev.subtitle,
          aspectRatio: snap.aspectRatio || prev.aspectRatio,
          durationSec: snap.durationSec || prev.durationSec,
        }))
      }
      if (typeof snap.aiVersion === 'number' && snap.aiVersion > 0) {
        setAiVersion(snap.aiVersion)
      }
      if (snap.lastSavedAt) {
        markSaved(snap.lastSavedAt)
      }
    } catch {
      // Ignore malformed storage
    }
  }, [setEntryMode, markSaved])

  const persistProjectSnapshot = useCallback(
    (overrides?: { savedAt?: string; version?: number; templateId?: string | null; mode?: MotionEntryMode }) => {
      try {
        const savedAt = overrides?.savedAt ?? lastSavedAt ?? new Date().toISOString()
        window.localStorage.setItem(
          'canvloom.motion.projectSnapshot.v1',
          JSON.stringify({
            entryMode: overrides?.mode ?? entryMode,
            activeT2TemplateId: overrides?.templateId !== undefined ? overrides.templateId : activeT2TemplateId,
            title: scene.title,
            subtitle: scene.subtitle,
            aspectRatio: scene.aspectRatio,
            durationSec: scene.durationSec,
            aiVersion: overrides?.version ?? aiVersion,
            lastSavedAt: savedAt,
          }),
        )
      } catch {
        // Ignore quota errors
      }
    },
    [entryMode, activeT2TemplateId, scene.title, scene.subtitle, scene.aspectRatio, scene.durationSec, aiVersion, lastSavedAt],
  )

  useEffect(() => {
    persistProjectSnapshot()
  }, [persistProjectSnapshot])

  const handleUploadAudio = useCallback(
    async (file: File | undefined) => {
      if (!file) return
      setUploadingAudio(true)
      setMotionErr(null)
      try {
        const uploaded = await uploadAsset(file)
        await queryClient.invalidateQueries({ queryKey: ['assets'] })
        setSelectedAudioId(uploaded.id)
        markDirty()
      } catch (err) {
        setMotionErr((err as Error).message)
      } finally {
        setUploadingAudio(false)
      }
    },
    [queryClient, markDirty],
  )

  const handleSaveVersion = useCallback(() => {
    const nowIso = new Date().toISOString()
    const nextVer = versionHistory.reduce((m, item) => Math.max(m, item.version), 0) + 1
    const label =
      activeT2TemplateId
        ? `${activeT2TemplateId} · ${locale === 'zh' ? '手动保存' : 'Saved'} v${nextVer}`
        : `${scene.title || 'Motion'} · v${nextVer}`
    setVersionHistory((prev) => [
      ...prev,
      {
        version: nextVer,
        label,
        html: activeHtml,
        spec: aiSpec,
        model: aiModelUsed,
        templateId: getActiveTemplateId(prev, aiVersion, aiSpec),
        assetManifest: getActiveAssetManifest(prev, aiVersion),
      },
    ])
    setAiVersion(nextVer)
    markSaved(nowIso)
    persistProjectSnapshot({ savedAt: nowIso, version: nextVer })
  }, [versionHistory, activeT2TemplateId, locale, scene.title, activeHtml, aiSpec, aiModelUsed, aiVersion, markSaved, persistProjectSnapshot])

  const handleUndoVersion = useCallback(() => {
    if (versionHistory.length <= 1) return
    const nextHistory = versionHistory.slice(0, -1)
    const prevItem = nextHistory[nextHistory.length - 1]
    setVersionHistory(nextHistory)
    if (prevItem) {
      setAiHtml(prevItem.html)
      setAiSpec(prevItem.spec)
      setAiVersion(prevItem.version)
      setAiModelUsed(prevItem.model)
      markDirty()
    }
  }, [versionHistory, markDirty])

  const handleExportMp4 = useCallback(() => {
    if (exporting) return
    setExporting(true)
    setExportProgress(2)
    setExportErr(null)
    setExportedResult(null)
    const resolvedTemplateId = aiHtml
      ? getActiveTemplateId(versionHistory, aiVersion, aiSpec)
      : null
    void exportMotionVideo({
      html: activeHtml,
      durationSec: scene.durationSec,
      aspectRatio: scene.aspectRatio,
      title: scene.title,
      fps: activeFps,
      audioAssetId: selectedAudioId || undefined,
      audioPlan: !selectedAudioId && activeAudioPlan ? activeAudioPlan : undefined,
      templateId: resolvedTemplateId || undefined,
      profile: exportProfile,
      assetManifest: !aiHtml
        ? []
        : getActiveAssetManifest(versionHistory, aiVersion),
      legacyLogoUrl: logoAsset?.url ?? null,
      onProgress: (pct) => setExportProgress(pct),
    })
      .then((res) => {
        setExportedResult(res)
        if (res.asset) {
          void queryClient.invalidateQueries({ queryKey: ['assets'] })
        }
      })
      .catch((err) => {
        setExportErr((err as Error).message)
      })
      .finally(() => {
        setExporting(false)
      })
  }, [
    exporting,
    activeHtml,
    scene.durationSec,
    scene.aspectRatio,
    scene.title,
    activeFps,
    selectedAudioId,
    activeAudioPlan,
    exportProfile,
    aiHtml,
    aiSpec,
    versionHistory,
    aiVersion,
    logoAsset,
    queryClient,
  ])

  const handleProApplyLocalEdit = useCallback(
    (instruction: string, targetObjectId: string | null) => {
      if (instruction && aiHtml && canUseRealAI) {
        setRefineInput(instruction)
        void handleRefine()
        return
      }
      const nextVer = versionHistory.reduce((m, item) => Math.max(m, item.version), 0) + 1
      const patchLabel = instruction
        ? `Local Patch (${targetObjectId || 'scene'}): ${instruction.slice(0, 28)}`
        : locale === 'zh'
          ? `局部属性修改 (${targetObjectId || 'scene'})`
          : `Local Property Edit (${targetObjectId || 'scene'})`
      const updatedTitle = instruction && !aiHtml ? instruction : scene.title
      if (instruction && !aiHtml) {
        setScene((prev) => ({ ...prev, title: updatedTitle }))
      }
      setVersionHistory((prev) => [
        ...prev,
        {
          version: nextVer,
          label: patchLabel,
          html: activeHtml,
          spec: aiSpec,
          model: aiModelUsed,
          assetManifest: getActiveAssetManifest(prev, aiVersion),
        },
      ])
      setAiVersion(nextVer)
      markDirty()
    },
    [aiHtml, canUseRealAI, versionHistory, locale, scene.title, activeHtml, aiSpec, aiModelUsed, aiVersion, markDirty],
  )

  const sidebarVisibility = getSidebarVisibility(entryMode, advancedDrawerOpen)
  const workflowStage = computeWorkflowStage({
    entryMode,
    hasContentInput: Boolean(prompt.trim() || activeT2TemplateId),
    hasGeneratedOrInstantiated: Boolean(aiHtml || aiVersion > 0),
    isExportingOrExported: Boolean(exporting || exportedResult),
  })
  const projectSourceLabel = activeT2TemplateId
    ? getFriendlyTemplateName(activeT2TemplateId, locale === 'en' ? 'en' : 'zh') || activeT2TemplateId
    : entryMode === 'template'
      ? locale === 'zh'
        ? '模板创作'
        : 'Template'
      : aiHtml
        ? locale === 'zh'
          ? '自由创作 (AI)'
          : 'Free Create (AI)'
        : locale === 'zh'
          ? `视觉风格 · ${activePreset.nameZh}`
          : `Style · ${activePreset.nameEn}`

  return (
    <div
      ref={workspaceRef}
      data-testid="motion-workspace"
      data-workspace-tier={workspaceTier}
      className="relative flex min-h-0 min-w-0 flex-1 flex-row overflow-hidden bg-[var(--cv-bg)]"
    >
      {/* Backdrop for narrow overlay drawer */}
      {isNarrowWorkspace && narrowDrawerOpen && (
        <div
          data-testid="motion-drawer-backdrop"
          onClick={() => setNarrowDrawerOpen(false)}
          className="absolute inset-0 z-20 bg-black/55 backdrop-blur-[1px] transition-opacity"
        />
      )}

      {/* Left: Canvloom Motion Director & Inspector Rail (stays mounted so collapse/expand never loses state) */}
      <aside
        ref={railRef}
        data-testid="motion-settings-panel"
        data-panel-open={showSidebarPanel ? 'true' : 'false'}
        aria-hidden={!showSidebarPanel}
        style={
          !isNarrowWorkspace && showSidebarPanel
            ? { width: `${sidebarWidth}px` }
            : undefined
        }
        className={
          isNarrowWorkspace
            ? `absolute inset-y-0 left-0 z-30 flex h-full w-[min(340px,88vw)] flex-col border-r border-[var(--cv-border)] bg-[var(--cv-card)] shadow-2xl transition-transform duration-200 ${
                narrowDrawerOpen
                  ? 'translate-x-0'
                  : '-translate-x-full pointer-events-none'
              }`
            : showSidebarPanel
              ? 'relative flex h-full min-h-0 shrink-0 flex-col border-r border-[var(--cv-border)] bg-[var(--cv-card)]'
              : 'hidden'
        }
      >
        {/* Rail Brand Header */}
        <div className="flex h-11 shrink-0 items-center justify-between gap-2 border-b border-[var(--cv-border)] px-3.5">
          <div className="flex min-w-0 items-center gap-2">
            <img
              src={
                theme === 'dark'
                  ? '/brand/canvloom-icon-dark.svg'
                  : '/brand/canvloom-icon-light.svg'
              }
              alt="Canvloom"
              className="h-5 w-5 shrink-0"
            />
            <span className="truncate text-xs font-bold tracking-tight text-[var(--cv-text)]">
              Canvloom Motion
            </span>
          </div>
          <div className="flex shrink-0 items-center gap-1.5">
            {aiVersion > 0 ? (
              <div className="flex items-center gap-1.5">
                <span className="whitespace-nowrap rounded-md bg-[var(--cv-accent-soft)] px-2 py-0.5 font-mono text-[10px] font-semibold text-[var(--cv-accent-text)]">
                  {t('motion.aiBadge')} v{aiVersion}
                </span>
                <button
                  type="button"
                  onClick={() => {
                    setAiHtml(null)
                    setAiSpec(null)
                    setAiSkillRefs([])
                    setAiResources({ knowledgeRefs: [], caseRefs: [], primitiveRefs: [] })
                    setAiStages([])
                    setLastAudit(null)
                    setCritiqueBanner(null)
                    setVersionHistory([])
                    setTargetScene(null)
                    setAiVersion(0)
                    setAiModelUsed(null)
                  }}
                  title={t('motion.resetPreset')}
                  className="rounded p-0.5 text-[var(--cv-text-muted)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
                >
                  <RotateCcw className="h-3 w-3" />
                </button>
              </div>
            ) : (
              <span className="rounded-md bg-[var(--cv-accent-soft)] px-2 py-0.5 font-mono text-[10px] font-semibold text-[var(--cv-accent-text)]">
                Beta
              </span>
            )}
            <button
              type="button"
              data-testid="motion-settings-collapse-btn"
              title={t('motion.collapsePanel')}
              aria-label={t('motion.collapsePanel')}
              onClick={() =>
                isNarrowWorkspace
                  ? setNarrowDrawerOpen(false)
                  : setSidebarCollapsed(true)
              }
              className="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
            >
              {isNarrowWorkspace ? (
                <X className="h-3.5 w-3.5 shrink-0" />
              ) : (
                <PanelLeftClose className="h-3.5 w-3.5 shrink-0" />
              )}
            </button>
          </div>
        </div>

        {/* Scrollable Inspector Controls */}
        <div
          data-testid="motion-settings-scroll"
          className="min-h-0 flex-1 space-y-2.5 overflow-y-auto px-3 py-2.5"
        >
          {/* 0. Unified Three Creation Workflow Tabs: Free / Template / Pro */}
          <MotionModeTabs
            entryMode={entryMode}
            locale={locale === 'en' ? 'en' : 'zh'}
            onSwitchMode={(nextMode) => {
              if (nextMode !== entryMode) {
                // Q8-P0-01: Switching entrypoint invalidates prior paid image authorization.
                revokeImageAuth()
              }
              setEntryMode(nextMode)
            }}
          />

          {/* 4.1 Current Project Area + Workflow Stage Indicator */}
          <ProjectHeader
            locale={locale === 'en' ? 'en' : 'zh'}
            projectTitle={scene.title}
            sourceLabel={projectSourceLabel}
            sourceId={activeT2TemplateId}
            versionNumber={aiVersion}
            hasUnsavedChanges={hasUnsavedChanges}
            lastSavedAt={lastSavedAt}
            workflowStage={workflowStage}
          />

          {/* Template Entry: Category Filter Tabs & Featured Empty State */}
          {entryMode === 'template' && (
            <div className="space-y-2">
              <TemplateCategoryTabs
                locale={locale === 'en' ? 'en' : 'zh'}
                value={templateCategory}
                onChange={setTemplateCategory}
              />
              {templateCategory === 'official' && (
                <div
                  data-testid="motion-official-templates-empty"
                  className="rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-3 text-[12px] leading-relaxed text-[var(--cv-text-secondary)]"
                >
                  {locale === 'zh'
                    ? '精选模板正在持续扩充中，您可先在「用户模板」或「更多模板」中选择并自定义模板。'
                    : 'Featured templates are coming soon. Browse User Templates or More below to start creating.'}
                </div>
              )}
            </div>
          )}

          {/* Pro Entry: Edit-first Workspace Sidebar */}
          {entryMode === 'pro' && (
            <ProfessionalSidebar
              locale={locale === 'en' ? 'en' : 'zh'}
              spec={aiSpec}
              hasAiOrTemplateHtml={Boolean(aiHtml)}
              activeTemplateId={activeT2TemplateId}
              sceneTitle={scene.title}
              sceneSubtitle={scene.subtitle}
              sceneAccent={scene.accent}
              accentSwatches={ACCENT_SWATCHES}
              selectedObjectId={q6SelectedObjectId}
              versionHistory={versionHistory}
              activeVersion={aiVersion}
              exporting={exporting}
              onReturnToCreate={() => {
                setEntryMode(activeT2TemplateId ? 'template' : 'free')
              }}
              onSelectObjectId={(id) => setQ6SelectedObjectId(id)}
              onSeekToSec={(sec) => setQ6ExternalSeekSec(sec)}
              onUpdateSceneProps={(patch) => {
                setScene((prev) => ({
                  ...prev,
                  ...(patch.title !== undefined ? { title: patch.title } : {}),
                  ...(patch.subtitle !== undefined ? { subtitle: patch.subtitle } : {}),
                  ...(patch.accent !== undefined ? { accent: patch.accent } : {}),
                }))
                markDirty()
              }}
              onApplyLocalEdit={handleProApplyLocalEdit}
              onUndoVersion={handleUndoVersion}
              onSelectVersion={(ver) => {
                setAiHtml(ver.html)
                setAiSpec(ver.spec)
                setAiVersion(ver.version)
                setAiModelUsed(ver.model)
              }}
              onSaveVersion={handleSaveVersion}
              onExportMp4={handleExportMp4}
            />
          )}

          {/* Legacy Compatible Recipes (Template mode -> Legacy tab; also reachable in All below User Templates) */}
          {entryMode === 'template' && templateCategory === 'legacy' && (
            <div
              data-testid="motion-recipes-panel"
              className="space-y-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5 text-[10px]"
            >
              <div className="flex items-center justify-between">
                <span className="font-semibold text-[var(--cv-text)]">
                  {t('motion.recipesTitle')}
                </span>
                <span className="font-mono text-[9px] text-[var(--cv-text-muted)]">
                  {motionRecipes.length}
                </span>
              </div>
              {motionRecipes.length === 0 ? (
                <div className="text-[9px] text-[var(--cv-text-muted)]">
                  {t('motion.recipesEmpty')}
                </div>
              ) : (
                <div className="max-h-36 space-y-1 overflow-y-auto pr-0.5">
                  {motionRecipes.map((rec) => {
                    const active = selectedRecipeId === rec.id
                    return (
                      <button
                        key={rec.id}
                        type="button"
                        data-testid={`motion-recipe-${rec.id}`}
                        onClick={() => {
                          setSelectedRecipeId(rec.id)
                          const scaffold = `${rec.title}: ${rec.summary}`
                          if (!prompt.trim() || (autoFilledRecipePrompt !== null && prompt === autoFilledRecipePrompt)) {
                            setPrompt(scaffold)
                            setAutoFilledRecipePrompt(scaffold)
                          }
                        }}
                        className={`w-full rounded-lg border px-2 py-1.5 text-left transition ${
                          active
                            ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)]'
                            : 'border-[var(--cv-border)] bg-[var(--cv-card)] hover:border-[var(--cv-text-muted)]'
                        }`}
                      >
                        <div className="truncate font-semibold text-[var(--cv-text)]">
                          {rec.title}
                        </div>
                        <div className="line-clamp-2 text-[9px] text-[var(--cv-text-muted)]">
                          {rec.summary}
                        </div>
                      </button>
                    )
                  })}
                </div>
              )}
              {motionRecipes.length > 0 && (
                <div className="space-y-1.5 border-t border-[var(--cv-border)] pt-2">
                  <input
                    type="text"
                    data-testid="motion-legacy-recipe-prompt-input"
                    value={prompt}
                    onChange={(e) => setPrompt(e.target.value)}
                    placeholder={
                      locale === 'zh'
                        ? '可选：历史配方补充说明（不覆盖已有内容）'
                        : 'Optional legacy recipe brief (never overwrites custom text)'
                    }
                    className="h-7 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 text-[10px] text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                  />
                  <button
                    type="button"
                    data-testid="motion-legacy-recipe-generate-btn"
                    disabled={generating || !selectedRecipeId}
                    onClick={() => void handleGenerate()}
                    className="inline-flex h-7 w-full items-center justify-center gap-1 rounded-lg bg-[var(--cv-accent)] text-[10px] font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)] disabled:opacity-50"
                  >
                    <Wand2 className="h-3 w-3" />
                    <span>{locale === 'zh' ? '按历史配方生成' : 'Generate with Legacy Recipe'}</span>
                  </button>
                </div>
              )}
            </div>
          )}

          {/* Opt-In Experimental T2/T3 Deterministic Templates (shown only under Experimental filter) */}
          {entryMode === 'template' && activeT2TemplateId && q6ActiveRun && q6VerificationState && (
            <div
              data-testid="motion-template-runtime-status"
              data-verification-state={q6VerificationState}
              data-runtime-verified={q6VerificationState === 'runtime_verified' ? 'true' : 'false'}
              data-run-id={q6ActiveRun.runId}
              data-revision-id={q6ActiveRun.revisionId}
              className="flex items-center justify-between rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-[12px] text-[var(--cv-text-secondary)]"
            >
              <span>
                {q6VerificationState === 'runtime_verified'
                  ? locale === 'zh'
                    ? '模板预览已校验就绪'
                    : 'Template preview verified'
                  : q6VerificationState === 'pending_runtime_verification'
                    ? locale === 'zh'
                      ? '正在校验模板预览…'
                      : 'Verifying template preview…'
                    : locale === 'zh'
                      ? '模板预览校验未通过'
                      : 'Template preview check failed'}
              </span>
            </div>
          )}
          {entryMode === 'template' && templateCategory === 'experimental' && t2Templates.length > 0 && (
            <div
              data-testid="motion-t2-templates-panel"
              className="space-y-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5 text-[10px]"
            >
              <div className="flex items-center justify-between gap-2">
                <span className="font-semibold text-[var(--cv-text)]">
                  {t('motion.t2TemplatesTitle')}
                </span>
                <span className="font-mono text-[9px] text-[var(--cv-text-muted)]">
                  {t2Templates.length}
                </span>
              </div>
              <button
                type="button"
                disabled={loadingT2TemplateId !== null}
                data-testid="motion-t3-select-by-prompt"
                onClick={async () => {
                  setLoadingT2TemplateId('__prompt_match__')
                  setMotionErr(null)
                  setT2TemplateNotice(null)
                  setT2FallbackActive(false)
                  try {
                    const targetAR = scene.aspectRatio === '9:16' ? '9:16' : '16:9'
                    const promptAssetBindings = buildPromptSelectionAssetBindings({
                      logoUrl: logoAsset?.url ?? null,
                      photoUrl: birthdayPhotoAsset?.url ?? null,
                    })
                    const sel = await selectMotionTemplateApi({
                      prompt: prompt,
                      aspectRatio: targetAR,
                      assetBindings: promptAssetBindings,
                    })
                    setT3LastSelection(sel)
                    if (!sel.accepted) {
                      const msg = sel.validationIssues?.[0]?.message ?? sel.reason ?? 'Template selection rejected'
                      setMotionErr(msg)
                      setT2FallbackActive(true)
                      setT3SelectionSummary(
                        buildTemplateFallbackStatus({
                          fallbackUsed: true,
                          validationIssues: sel.validationIssues,
                          templateId: sel.templateId,
                          templateVersion: sel.templateVersion,
                          selectorMode: sel.selectorMode,
                          modelCalls: sel.modelCalls,
                        }),
                      )
                      return
                    }
                    if (activeT2TemplateId && activeT2TemplateId !== sel.templateId && sel.templateId !== 'tpl-seaside-birthday-postcard') {
                      setBirthdayPhotoAsset(null)
                    }
                    setActiveT2TemplateId(sel.templateId)
                    const payload = buildInstantiatePayloadFromSelection(sel)
                    const inst = await instantiateMotionTemplateApi(payload)
                    const mapped = buildTemplateAssetSlots(sel.templateId, {
                      logoUrl: sel.assetBindings?.logoUrl ?? null,
                      photoUrl: sel.assetBindings?.photoUrl ?? null,
                    })
                    const fbStatus = buildTemplateFallbackStatus({
                      fallbackUsed: Boolean(sel.fallbackUsed || inst.fallbackUsed || mapped.usesFallbackIllustration),
                      degradedReasons: inst.degradedReasons,
                      validationIssues: sel.validationIssues,
                      templateId: inst.templateId,
                      templateVersion: inst.templateVersion,
                      selectorMode: sel.selectorMode,
                      modelCalls: sel.modelCalls,
                    })
                    setT3SelectionSummary(fbStatus)
                    setT2FallbackActive(fbStatus.isFallback)
                    const noticeParts: string[] = []
                    if (mapped.fallbackNoticeKey) {
                      noticeParts.push(t(mapped.fallbackNoticeKey))
                    }
                    if (fbStatus.reasons.length > 0) {
                      noticeParts.push(fbStatus.reasons.join('; '))
                    }
                    if (fbStatus.validationIssues.length > 0) {
                      noticeParts.push(fbStatus.validationIssues.map((i) => `${i.code}: ${i.message}`).join('; '))
                    }
                    if (noticeParts.length > 0) {
                      setT2TemplateNotice(noticeParts.join(' | '))
                    }
                    const nextVer = versionHistory.reduce((m, item) => Math.max(m, item.version), 0) + 1
                    setAiHtml(inst.html)
                    setAiSpec(inst.spec)
                    setAiVersion(nextVer)
                    setLastRunReport(inst.runReport ?? null)
                    setVersionHistory((prev) => [
                      ...prev,
                      {
                        version: nextVer,
                        revisionId: inst.revisionId,
                        templateId: inst.templateId,
                        label: `${inst.templateId} (${inst.templateVersion})`,
                        html: inst.html,
                        spec: inst.spec,
                        model: null,
                        assetManifest: inst.authorizedAssets ?? [],
                      },
                    ])
                    setQ6ActiveRun({
                      runId: inst.runId,
                      revisionId: inst.revisionId,
                      htmlSha256: inst.htmlSha256,
                      specSha256: inst.specSha256,
                    })
                    void triggerTemplateRuntimeVerification(inst)
                  } catch (err) {
                    setMotionErr(err instanceof Error ? err.message : String(err))
                  } finally {
                    setLoadingT2TemplateId(null)
                  }
                }}
                className="w-full rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-2 py-1 text-[9px] font-semibold text-[var(--cv-accent-text)] transition hover:opacity-90 disabled:opacity-50"
              >
                {loadingT2TemplateId === '__prompt_match__' ? '...' : t('motion.t3SelectByPrompt')}
              </button>
              <div className="space-y-1">
                {t2Templates.map((tpl) => {
                  const busy = loadingT2TemplateId === tpl.templateId
                  const isSeaside = tpl.templateId === 'tpl-seaside-birthday-postcard'
                  return (
                    <div
                      key={tpl.templateId}
                      className="space-y-1.5 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 py-1.5"
                    >
                      <div className="flex items-center justify-between gap-2">
                        <div className="min-w-0">
                          <div className="truncate font-semibold text-[var(--cv-text)]">
                            {locale === 'en' ? tpl.title.en : tpl.title.zh}
                          </div>
                          <div className="truncate font-mono text-[9px] text-[var(--cv-text-muted)]">
                            {tpl.templateId} · v{tpl.version}
                          </div>
                        </div>
                        <button
                          type="button"
                          disabled={busy}
                          data-testid={`motion-t2-load-${tpl.templateId}`}
                          onClick={async () => {
                            // Clear stale bindings when switching between templates
                            if (activeT2TemplateId && activeT2TemplateId !== tpl.templateId) {
                              if (!isSeaside) {
                                setBirthdayPhotoAsset(null)
                                setBirthdayForm(resetBirthdayTemplateOnSwitch())
                                setBirthdayDegradedReasons([])
                              }
                              setT2TemplateNotice(null)
                              setT2FallbackActive(false)
                            }
                            setActiveT2TemplateId(tpl.templateId)
                            setLoadingT2TemplateId(tpl.templateId)
                            setMotionErr(null)
                            setT2TemplateNotice(null)
                            setT2FallbackActive(false)
                            try {
                              const targetAR = scene.aspectRatio === '9:16' ? '9:16' : '16:9'
                              const mapped = buildTemplateAssetSlots(tpl.templateId, {
                                logoUrl: isSeaside ? null : (logoAsset?.url ?? null),
                                photoUrl: isSeaside ? (birthdayPhotoAsset?.url ?? null) : null,
                              })
                              const paramCheck = validateTemplateClientParams({
                                templateId: tpl.templateId,
                                aspectRatio: targetAR,
                                assetSlots: mapped.assetSlots,
                              })
                              if (!paramCheck.valid) {
                                setMotionErr(paramCheck.message ?? 'Invalid template parameters')
                                return
                              }
                              // Unified T3 chain: ALWAYS select & validate via /templates/select BEFORE /templates/instantiate
                              const sel = await selectMotionTemplateApi({
                                prompt: prompt,
                                preferredTemplateId: tpl.templateId,
                                aspectRatio: targetAR,
                                assetBindings: mapped.assetSlots,
                              })
                              setT3LastSelection(sel)
                              if (!sel.accepted) {
                                const msg = sel.validationIssues?.[0]?.message ?? sel.reason ?? 'Template selection rejected'
                                setMotionErr(msg)
                                setT2FallbackActive(true)
                                setT3SelectionSummary(
                                  buildTemplateFallbackStatus({
                                    fallbackUsed: true,
                                    validationIssues: sel.validationIssues,
                                    templateId: sel.templateId,
                                    templateVersion: sel.templateVersion,
                                    selectorMode: sel.selectorMode,
                                    modelCalls: sel.modelCalls,
                                  }),
                                )
                                return
                              }
                              const payload = buildInstantiatePayloadFromSelection(sel)
                              const inst = await instantiateMotionTemplateApi(payload)
                              const fbStatus = buildTemplateFallbackStatus({
                                fallbackUsed: Boolean(sel.fallbackUsed || inst.fallbackUsed || mapped.usesFallbackIllustration),
                                degradedReasons: inst.degradedReasons,
                                validationIssues: sel.validationIssues,
                                templateId: inst.templateId,
                                templateVersion: inst.templateVersion,
                                selectorMode: sel.selectorMode,
                                modelCalls: sel.modelCalls,
                              })
                              setT3SelectionSummary(fbStatus)
                              setT2FallbackActive(fbStatus.isFallback)
                              if (mapped.fallbackNoticeKey) {
                                setT2TemplateNotice(t(mapped.fallbackNoticeKey))
                              } else if (fbStatus.reasons.length > 0) {
                                setT2TemplateNotice(fbStatus.reasons.join('; '))
                              } else if (fbStatus.validationIssues.length > 0) {
                                setT2TemplateNotice(fbStatus.validationIssues.map((i) => `${i.code}: ${i.message}`).join('; '))
                              }
                              const nextVer = versionHistory.reduce((m, item) => Math.max(m, item.version), 0) + 1
                              setScene((prev) => ({
                                ...prev,
                                durationSec: Number(inst.spec?.canvas?.duration) || prev.durationSec,
                                aspectRatio: (inst.aspectRatio === '9:16' ? '9:16' : '16:9') as MotionAspectRatio,
                                title: inst.spec?.title || prev.title,
                              }))
                              setActiveAudioPlan((inst.audioPlan as Record<string, unknown>) ?? null)
                              setActiveFps(Number(inst.spec?.canvas?.fps) || 24)
                              setAiHtml(inst.html)
                              setAiSpec(inst.spec)
                              setAiVersion(nextVer)
                              setLastRunReport(inst.runReport ?? null)
                              setVersionHistory((prev) => [
                                ...prev,
                                {
                                  version: nextVer,
                                  revisionId: inst.revisionId,
                                  templateId: inst.templateId,
                                  label: `${inst.templateId} (${inst.templateVersion})`,
                                  html: inst.html,
                                  spec: inst.spec,
                                  model: null,
                                  assetManifest: inst.authorizedAssets ?? [],
                                },
                              ])
                              setQ6ActiveRun({
                                runId: inst.runId,
                                revisionId: inst.revisionId,
                                htmlSha256: inst.htmlSha256,
                                specSha256: inst.specSha256,
                              })
                              void triggerTemplateRuntimeVerification(inst)
                            } catch (err) {
                              setMotionErr(err instanceof Error ? err.message : String(err))
                            } finally {
                              setLoadingT2TemplateId(null)
                            }
                          }}
                          className="shrink-0 rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-2 py-1 text-[9px] font-semibold text-[var(--cv-accent-text)] transition hover:opacity-90 disabled:opacity-50"
                        >
                          {busy ? '...' : t('motion.t2TemplatesLoad')}
                        </button>
                      </div>

                      {/* Independent Birthday Photo Slot for tpl-seaside-birthday-postcard (never reuses brand logo) */}
                      {isSeaside && (
                        <div
                          data-testid="motion-t3-birthday-photo-slot"
                          className="flex items-center justify-between gap-2 rounded-md border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-1 text-[9px]"
                        >
                          <input
                            ref={birthdayPhotoInputRef}
                            type="file"
                            accept="image/png,image/jpeg,image/webp"
                            data-testid="motion-t3-birthday-photo-input"
                            className="hidden"
                            onChange={async (e) => {
                              const file = e.target.files?.[0]
                              e.target.value = ''
                              if (!file) return
                              setUploadingBirthdayPhoto(true)
                              setMotionErr(null)
                              setT2TemplateNotice(null)
                              setT2FallbackActive(false)
                              try {
                                const uploaded = await uploadAsset(file)
                                setBirthdayPhotoAsset(uploaded)
                              } catch (err) {
                                setMotionErr(err instanceof Error ? err.message : String(err))
                              } finally {
                                setUploadingBirthdayPhoto(false)
                              }
                            }}
                          />
                          <div className="min-w-0 truncate text-[var(--cv-text-muted)]">
                            {birthdayPhotoAsset
                              ? birthdayPhotoAsset.fileName
                              : t('motion.t3BirthdayPhotoLabel')}
                          </div>
                          <div className="flex shrink-0 items-center gap-1">
                            <button
                              type="button"
                              disabled={uploadingBirthdayPhoto}
                              data-testid="motion-t3-birthday-photo-upload"
                              onClick={() => birthdayPhotoInputRef.current?.click()}
                              className="rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px] text-[var(--cv-text)] hover:border-[var(--cv-accent-border)] disabled:opacity-50"
                            >
                              {birthdayPhotoAsset
                                ? t('motion.t3BirthdayPhotoReplace')
                                : t('motion.t3BirthdayPhotoUpload')}
                            </button>
                            {birthdayPhotoAsset && (
                              <button
                                type="button"
                                data-testid="motion-t3-birthday-photo-clear"
                                onClick={() => {
                                  setBirthdayPhotoAsset(null)
                                  setT2TemplateNotice(t('motion.t2PhotoFallbackNotice'))
                                  setT2FallbackActive(true)
                                }}
                                className="rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px] text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]"
                              >
                                {t('motion.t3BirthdayPhotoClear')}
                              </button>
                            )}
                          </div>
                        </div>
                      )}
                    </div>
                  )
                })}
              </div>
              {(t3SelectionSummary || t2TemplateNotice || t2FallbackActive) && (
                <div
                  data-testid="motion-t2-slot-notice"
                  className="space-y-0.5 rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 py-1 text-[9px] text-[var(--cv-text-muted)]"
                >
                  {t3SelectionSummary && (
                    <div
                      data-testid="motion-t3-selection-status"
                      className="font-mono text-[8.5px] text-[var(--cv-text)]"
                    >
                      {t3SelectionSummary.templateId} · v{t3SelectionSummary.templateVersion} ·{' '}
                      {t3SelectionSummary.selectorMode} · calls={t3SelectionSummary.modelCalls}
                      {t3LastSelection?.lockedConstraints?.strictCsp ? ' · StrictCSP' : ''}
                    </div>
                  )}
                  {t2FallbackActive && (
                    <div
                      data-testid="motion-t3-fallback-badge"
                      className="font-semibold text-amber-500"
                    >
                      {t('motion.t3FallbackActiveBadge')}
                    </div>
                  )}
                  {t2TemplateNotice && <div>{t2TemplateNotice}</div>}
                </div>
              )}
            </div>
          )}

          {/* 1. Free Create Task Area (Prompt-first: ONLY in Free mode) */}
          {sidebarVisibility.showPromptEditor && (
            <div data-testid="motion-free-create-sidebar" className="space-y-2.5">
              {/* Director Prompt + Logo Slot (Local / HTTPS / Base64 / Ctrl+V) */}
              <div className="relative space-y-2">
            <div className="flex items-center justify-between">
              <label className="text-[11px] font-semibold text-[var(--cv-text)]">
                {t('motion.directorPrompt')}
              </label>
              <input
                ref={logoInputRef}
                type="file"
                accept="image/*"
                className="hidden"
                onChange={(e) => {
                  void handleUploadLogo(e.target.files?.[0])
                  e.target.value = ''
                }}
              />
              {logoAsset ? (
                <div className="inline-flex items-center gap-1.5 rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-1.5 py-0.5 text-[10px] text-[var(--cv-accent-text)]">
                  <img
                    src={logoAsset.url}
                    alt="Logo"
                    className="h-3.5 w-3.5 rounded object-contain"
                  />
                  <span>Logo</span>
                  <button
                    type="button"
                    onClick={() => setLogoAsset(null)}
                    className="hover:opacity-75"
                  >
                    <X className="h-3 w-3" />
                  </button>
                </div>
              ) : (
                <button
                  type="button"
                  onClick={() => {
                    setLogoErr(null)
                    setOpenPopover((p) => (p === 'logo' ? null : 'logo'))
                  }}
                  className={`inline-flex items-center gap-1 rounded-md border px-2 py-0.5 text-[10px] font-medium transition ${
                    openPopover === 'logo'
                      ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                      : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]'
                  }`}
                >
                  {uploadingLogo ? (
                    <Loader2 className="h-3 w-3 animate-spin" />
                  ) : (
                    <ImageUp className="h-3 w-3" />
                  )}
                  <span>{t('motion.uploadLogo')}</span>
                </button>
              )}
            </div>

            {/* Logo Popover: Local Upload + HTTPS / Base64 Import */}
            {openPopover === 'logo' && (
              <div className="absolute left-0 right-0 top-7 z-30 space-y-2.5 rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-3 shadow-2xl">
                <button
                  type="button"
                  onClick={() => logoInputRef.current?.click()}
                  className="flex h-8 w-full items-center justify-center gap-1.5 rounded-lg border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] text-xs font-medium text-[var(--cv-text)] transition hover:border-[var(--cv-accent)]"
                >
                  <ImageUp className="h-3.5 w-3.5 text-[var(--cv-accent)]" />
                  <span>{t('motion.logoLocalBtn')}</span>
                </button>

                <div className="flex items-center gap-1.5">
                  <div className="relative flex-1">
                    <Link2 className="pointer-events-none absolute left-2 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[var(--cv-text-muted)]" />
                    <input
                      type="text"
                      value={logoSourceInput}
                      onChange={(e) => setLogoSourceInput(e.target.value)}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') {
                          e.preventDefault()
                          void handleImportLogoSource()
                        }
                      }}
                      placeholder={t('motion.logoImportPlaceholder')}
                      className="h-8 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] pl-7 pr-2 font-mono text-[11px] text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                    />
                  </div>
                  <button
                    type="button"
                    disabled={uploadingLogo || !logoSourceInput.trim()}
                    onClick={() => void handleImportLogoSource()}
                    className="h-8 shrink-0 rounded-lg bg-[var(--cv-accent)] px-2.5 text-[11px] font-semibold text-[var(--cv-accent-fg)] disabled:opacity-50"
                  >
                    {t('motion.logoImportBtn')}
                  </button>
                </div>

                {logoErr && (
                  <p className="rounded-md bg-rose-500/10 px-2 py-1 text-[10px] text-rose-500">
                    {logoErr}
                  </p>
                )}

                <p className="text-[10px] text-[var(--cv-text-muted)]">
                  {t('motion.logoPasteHint')}
                </p>
              </div>
            )}

            <textarea
              rows={3}
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
                  e.preventDefault()
                  void handleGenerate()
                }
              }}
              placeholder={
                locale === 'zh' ? activePreset.promptZh : activePreset.promptEn
              }
              className="w-full resize-none rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5 text-xs leading-relaxed text-[var(--cv-text)] placeholder:text-[var(--cv-text-muted)] outline-none focus:border-[var(--cv-accent)]"
            />
          </div>

          {/* 2. Compact Popover Triggers: Aspect Ratio + Duration + Code LLM */}
          <div className="relative grid grid-cols-3 gap-1.5">
            {/* Ratio Trigger Button */}
            <button
              type="button"
              onClick={() =>
                setOpenPopover((p) => (p === 'ratio' ? null : 'ratio'))
              }
              className={`inline-flex h-8 items-center justify-center gap-1 rounded-xl border px-2 text-[11px] font-medium transition ${
                openPopover === 'ratio'
                  ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                  : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:border-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
              }`}
            >
              <Ratio className="h-3.5 w-3.5 shrink-0" />
              <span className="truncate">
                {smartRatio ? t('motion.smartRatio') : scene.aspectRatio}
              </span>
            </button>

            {/* Duration Trigger Button */}
            <button
              type="button"
              onClick={() =>
                setOpenPopover((p) => (p === 'duration' ? null : 'duration'))
              }
              className={`inline-flex h-8 items-center justify-center gap-1 rounded-xl border px-2 text-[11px] font-medium transition ${
                openPopover === 'duration'
                  ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                  : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:border-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
              }`}
            >
              <Clock className="h-3.5 w-3.5 shrink-0" />
              <span className="truncate">
                {smartDuration
                  ? t('motion.smartDuration')
                  : `${scene.durationSec}s`}
              </span>
            </button>

            {/* Code LLM Model Trigger Button */}
            <button
              type="button"
              onClick={() =>
                setOpenPopover((p) => (p === 'model' ? null : 'model'))
              }
              className={`inline-flex h-8 items-center justify-center gap-1 rounded-xl border px-2 text-[11px] font-medium transition ${
                openPopover === 'model' || canUseRealAI
                  ? 'border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                  : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:border-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
              }`}
            >
              <Cpu className="h-3.5 w-3.5 shrink-0" />
              <span className="truncate font-mono text-[10px]">
                {modelButtonLabel}
              </span>
            </button>

            {/* Ratio Popover */}
            {openPopover === 'ratio' && (
              <div className="absolute left-0 right-0 top-full z-30 mt-1.5 rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-3 shadow-2xl">
                <div className="mb-2 flex items-center justify-between text-[11px] font-medium text-[var(--cv-text-muted)]">
                  <span>{t('studio.ratioMenuTitle')}</span>
                  <span className="font-mono text-[10px]">
                    {
                      MOTION_ASPECT_RATIOS.find((r) => r.value === scene.aspectRatio)
                        ?.resolution
                    }
                  </span>
                </div>
                <div className="grid grid-cols-4 gap-1.5">
                  <button
                    type="button"
                    onClick={() => {
                      setSmartRatio(true)
                      setScene((prev) => ({
                        ...prev,
                        aspectRatio: activePreset.defaultRatio,
                      }))
                      setOpenPopover(null)
                    }}
                    className={`flex flex-col items-center justify-center gap-1 rounded-xl border py-2 text-[10px] font-medium transition ${
                      smartRatio
                        ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                        : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
                    }`}
                  >
                    <Sparkles className="h-3.5 w-3.5" />
                    <span>{t('studio.ratioSmart')}</span>
                  </button>

                  {MOTION_ASPECT_RATIOS.map((r) => {
                    const active = !smartRatio && scene.aspectRatio === r.value
                    return (
                      <button
                        key={r.value}
                        type="button"
                        onClick={() => {
                          setSmartRatio(false)
                          setScene((prev) => ({ ...prev, aspectRatio: r.value }))
                          setOpenPopover(null)
                        }}
                        className={`flex flex-col items-center justify-center gap-1 rounded-xl border py-2 text-[10px] font-medium transition ${
                          active
                            ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                            : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
                        }`}
                      >
                        <span
                          className={`border ${r.boxClass} ${
                            active
                              ? 'border-[var(--cv-accent)]'
                              : 'border-[var(--cv-text-muted)]'
                          }`}
                        />
                        <span className="font-mono">{r.value}</span>
                      </button>
                    )
                  })}
                </div>
              </div>
            )}

            {/* Duration Popover */}
            {openPopover === 'duration' && (
              <div className="absolute left-0 right-0 top-full z-30 mt-1.5 rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-3.5 shadow-2xl">
                <div className="mb-3 flex items-center justify-between">
                  <span className="text-xs font-semibold text-[var(--cv-text)]">
                    {t('inspector.duration')}
                  </span>
                  <button
                    type="button"
                    onClick={() => {
                      setSmartDuration((prev) => {
                        const next = !prev
                        if (next) {
                          setScene((s) => ({
                            ...s,
                            durationSec: activePreset.defaultDuration,
                          }))
                        }
                        return next
                      })
                    }}
                    className="inline-flex items-center gap-1.5 text-[11px] text-[var(--cv-text-muted)]"
                  >
                    <span>{t('motion.smartDuration')}</span>
                    <span
                      className={`relative inline-flex h-4 w-7 items-center rounded-full transition-colors ${
                        smartDuration
                          ? 'bg-[var(--cv-accent)]'
                          : 'bg-[var(--cv-border)]'
                      }`}
                    >
                      <span
                        className={`inline-block h-3 w-3 transform rounded-full bg-[var(--cv-card)] shadow transition-transform ${
                          smartDuration ? 'translate-x-3.5' : 'translate-x-0.5'
                        }`}
                      />
                    </span>
                  </button>
                </div>

                <div className="flex items-center gap-3">
                  <div className="min-w-0 flex-1">
                    <input
                      type="range"
                      min={3}
                      max={360}
                      step={1}
                      value={scene.durationSec}
                      onChange={(e) => {
                        setSmartDuration(false)
                        setScene((prev) => ({
                          ...prev,
                          durationSec: Number(e.target.value),
                        }))
                      }}
                      aria-label="Motion duration seconds"
                      className="h-1.5 w-full cursor-pointer accent-[var(--cv-accent)]"
                    />
                    <div className="mt-1 flex justify-between font-mono text-[9px] text-[var(--cv-text-muted)]">
                      {[0, 60, 120, 180, 240, 300, 360].map((tick) => (
                        <span key={tick}>{tick}</span>
                      ))}
                    </div>
                  </div>

                  <div className="flex h-8 w-16 shrink-0 items-center justify-between rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2">
                    <input
                      type="number"
                      min={3}
                      max={360}
                      value={scene.durationSec}
                      onChange={(e) => {
                        const v = Math.max(
                          3,
                          Math.min(360, Number(e.target.value) || 3),
                        )
                        setSmartDuration(false)
                        setScene((prev) => ({ ...prev, durationSec: v }))
                      }}
                      className="w-9 bg-transparent font-mono text-xs text-[var(--cv-text)] outline-none"
                    />
                    <span className="font-mono text-[10px] text-[var(--cv-text-muted)]">
                      s
                    </span>
                  </div>
                </div>
              </div>
            )}

            {/* Code LLM Selector Popover */}
            {openPopover === 'model' && (
              <div className="absolute left-0 right-0 top-full z-30 mt-1.5 space-y-2 rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-3 shadow-2xl">
                <div className="flex items-center justify-between">
                  <span className="text-[11px] font-semibold text-[var(--cv-text)]">
                    {t('motion.modelBtn')}
                  </span>
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      onClick={() => {
                        setOpenPopover(null)
                        onOpenModels()
                      }}
                      className="text-[10px] font-medium text-[var(--cv-text-muted)] hover:text-[var(--cv-accent-text)]"
                    >
                      {t('nav.models')}
                    </button>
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
                </div>

                <div className="grid grid-cols-2 gap-1 rounded-lg bg-[var(--cv-well)] p-0.5">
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

                {routeMode === 'auto' ? (
                  <div className="space-y-1">
                    {textRegisteredModels.length > 0 ? (
                      textRegisteredModels.slice(0, 5).map((m) => (
                        <div
                          key={m.id}
                          className="flex items-center justify-between rounded-lg bg-[var(--cv-well)] px-2.5 py-1.5 text-[11px]"
                        >
                          <span className="truncate font-mono text-[var(--cv-text)]">
                            {m.displayName || m.providerModelId}
                          </span>
                          <span className="rounded bg-[var(--cv-accent-soft)] px-1 font-mono text-[10px] text-[var(--cv-accent-text)]">
                            P{m.priority}
                          </span>
                        </div>
                      ))
                    ) : (
                      <p className="text-[10px] text-[var(--cv-text-muted)]">
                        {t('route.autoEmpty')}
                      </p>
                    )}
                  </div>
                ) : enabledProviders.length === 0 ? (
                  <div className="rounded-lg border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5 text-center">
                    <p className="text-[10px] text-[var(--cv-text-muted)]">
                      {t('studio.modelEmptyNoProvider')}
                    </p>
                    <button
                      type="button"
                      onClick={() => {
                        setOpenPopover(null)
                        onOpenProviders()
                      }}
                      className="mt-2 inline-flex h-7 items-center rounded-md bg-[var(--cv-accent)] px-2.5 text-[10px] font-semibold text-[var(--cv-accent-fg)]"
                    >
                      {t('studio.setupProvider')}
                    </button>
                  </div>
                ) : (
                  <div className="space-y-2">
                    <div className="flex flex-wrap items-center gap-1">
                      {enabledProviders.map((p) => (
                        <button
                          key={p.id}
                          type="button"
                          onClick={() => setProviderId(p.id)}
                          className={`rounded-md border px-2 py-0.5 text-[10px] transition ${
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
                        disabled={fetchingProv !== null}
                        onClick={() => void handleFetchModels(activeProvider?.id)}
                        className="ml-auto inline-flex items-center gap-1 rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-0.5 text-[10px] font-medium text-[var(--cv-accent-text)]"
                      >
                        <RefreshCw
                          className={`h-2.5 w-2.5 ${fetchingProv ? 'animate-spin' : ''}`}
                        />
                        <span>{t('studio.modelFetchBtn')}</span>
                      </button>
                    </div>

                    <input
                      type="text"
                      value={modelId}
                      onChange={(e) => setModelId(e.target.value)}
                      placeholder={t('studio.modelSearchPlaceholder')}
                      className="h-8 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 font-mono text-[11px] text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                    />

                    {(() => {
                      const raw = activeProvider
                        ? fetchedByProv[activeProvider.id] ?? []
                        : []
                      const { matched, total } = filterModelsByModality(
                        raw,
                        'text',
                      )
                      const pool = showAllUpstream ? raw : matched
                      const q = modelId.trim().toLowerCase()
                      const list = q
                        ? pool.filter((m) => m.toLowerCase().includes(q))
                        : pool
                      if (total === 0) return null
                      return (
                        <div className="space-y-1">
                          <div className="flex items-center justify-between text-[10px]">
                            <span className="text-[var(--cv-text-muted)]">
                              {t('studio.modelUpstreamTitle')} ({list.length}/
                              {total})
                            </span>
                            <button
                              type="button"
                              onClick={() => setShowAllUpstream((v) => !v)}
                              className="text-[var(--cv-accent-text)] hover:underline"
                            >
                              {showAllUpstream
                                ? t('studio.modelOnlyCurrent')
                                : `${t('studio.modelShowAll')} (${total})`}
                            </button>
                          </div>
                          <div className="max-h-36 space-y-1 overflow-y-auto">
                            {list.slice(0, 25).map((mid) => (
                              <button
                                key={mid}
                                type="button"
                                onClick={() => {
                                  setModelId(mid)
                                  setOpenPopover(null)
                                }}
                                className={`flex w-full items-center justify-between rounded-lg border px-2 py-1 text-left font-mono text-[10px] ${
                                  modelId.trim() === mid
                                    ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                    : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text)] hover:bg-[var(--cv-hover)]'
                                }`}
                              >
                                <span className="truncate">{mid}</span>
                                {modelId.trim() === mid && (
                                  <Check className="h-3 w-3 shrink-0" />
                                )}
                              </button>
                            ))}
                          </div>
                        </div>
                      )
                    })()}
                  </div>
                )}
              </div>
            )}
          </div>

          {motionErr && (
            <div className="rounded-xl bg-rose-500/10 px-2.5 py-2 text-[11px] text-rose-500">
              {motionErr}
            </div>
          )}

          {/* 2.5 Execution Tier Toggle (Fast / Standard / Pro) */}
          <div className="flex items-center justify-between gap-2 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5">
            <span className="text-[10px] font-semibold text-[var(--cv-text-secondary)]">
              {t('motion.tierLabel')}
            </span>
            <div className="grid grid-cols-3 gap-1 rounded-lg bg-[var(--cv-card)] p-0.5">
              {(
                [
                  { id: 'fast', label: t('motion.tierFast') },
                  { id: 'standard', label: t('motion.tierStandard') },
                  { id: 'pro', label: t('motion.tierPro') },
                ] as { id: MotionMode; label: string }[]
              ).map((tier) => (
                <button
                  key={tier.id}
                  type="button"
                  onClick={() => {
                    if (tier.id === 'fast') {
                      revokeImageAuth()
                    }
                    setMotionMode(tier.id)
                  }}
                  className={`rounded-md px-2 py-0.5 text-[10px] font-medium transition ${
                    motionMode === tier.id
                      ? 'bg-[var(--cv-accent)] text-[var(--cv-accent-fg)] shadow-xs'
                      : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                  }`}
                >
                  {tier.label}
                </button>
              ))}
            </div>
          </div>

              {/* Primary CTA right below Free Create form (no long scrolling!) */}
              <div className="flex items-center gap-1.5 pt-0.5">
                <button
                  type="button"
                  data-testid="motion-primary-generate-btn"
                  disabled={generating}
                  onClick={() => void handleGenerate()}
                  className="inline-flex h-9 min-w-0 flex-1 items-center justify-center gap-1.5 rounded-xl bg-[var(--cv-accent)] text-xs font-semibold text-[var(--cv-accent-fg)] shadow-sm transition hover:bg-[var(--cv-accent-hover)] disabled:opacity-60"
                >
                  {generating ? (
                    <>
                      <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      <span>{t('motion.generating')}</span>
                    </>
                  ) : (
                    <>
                      <Wand2 className="h-3.5 w-3.5" />
                      <span>{locale === 'zh' ? '生成动效' : 'Generate Motion'}</span>
                    </>
                  )}
                </button>
                {generating && (
                  <button
                    type="button"
                    onClick={() => genAbortRef.current?.abort()}
                    className="inline-flex h-9 shrink-0 items-center justify-center rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] px-3 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:border-rose-500/50 hover:text-rose-500"
                  >
                    {t('motion.cancelGenerate')}
                  </button>
                )}
              </div>

              {/* Compact Visual Style Section (current + 3 recommended, with View All) */}
              <StyleSection
                locale={locale === 'en' ? 'en' : 'zh'}
                presets={visiblePresets}
                selectedPresetId={selectedPresetId}
                category={category}
                categories={categories}
                autoStyle={autoStyle}
                expanded={stylePickerExpanded}
                onToggleAutoStyle={() => setAutoStyle((v) => !v)}
                onSelectCategory={(cat) => setCategory(cat)}
                onSelectPreset={(preset) => {
                  selectPreset(preset)
                  markDirty()
                }}
                onToggleExpanded={() => setStylePickerExpanded(!stylePickerExpanded)}
                autoStyleLabel={t('motion.autoStyleLabel')}
                autoStyleHint={t('motion.autoStyleHint')}
                sectionTitle={locale === 'zh' ? '推荐风格（视觉基因）' : 'Recommended Styles'}
              />

              {/* Subtle secondary shortcut to Templates (never duplicates full template cards in Free mode) */}
              <button
                type="button"
                data-testid="motion-free-goto-templates-btn"
                onClick={() => {
                  revokeImageAuth()
                  setEntryMode('template')
                }}
                className="flex w-full items-center justify-between rounded-xl border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)]/60 px-2.5 py-1.5 text-[10px] font-medium text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-accent-text)]"
              >
                <span>
                  {locale === 'zh' ? '想套用现成镜头结构？从模板开始' : 'Start from a structured template'}
                </span>
                <span>→</span>
              </button>
            </div>
          )}


          {/* 4.45 More Templates: Product Launch & Feature Showcase (opt-in experimental candidate) */}
          {entryMode === 'template' && templateCategory === 'experimental' && (
            <div className="space-y-2 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-2.5">
              <button
                type="button"
                data-testid="motion-t2-card-tpl-product-launch-showcase"
                onClick={() => {
                  setBirthdayPhotoAsset(null)
                  setBirthdayForm(resetBirthdayTemplateOnSwitch())
                  setBirthdayDegradedReasons([])
                  setNewYearForm(createDefaultNewYearTemplateForm())
                  setActiveAudioPlan(null)
                  setT2TemplateNotice(null)
                  setT2FallbackActive(false)
                  setActiveT2TemplateId((cur) => (cur === 'tpl-product-launch-showcase' ? null : 'tpl-product-launch-showcase'))
                }}
                className={`flex w-full items-center justify-between gap-2 rounded-md border px-2.5 py-2 text-left transition ${
                  activeT2TemplateId === 'tpl-product-launch-showcase'
                    ? 'border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                    : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text)] hover:border-[var(--cv-accent-border)]'
                }`}
              >
                <div className="min-w-0">
                  <div className="text-xs font-semibold">
                    {locale === 'en' ? 'Product Launch & Feature Showcase' : '产品发布与卖点展示'}
                  </div>
                  <div className="text-[11px] text-[var(--cv-text-muted)]">
                    {locale === 'en'
                      ? '13s · 16:9 / 9:16 · Single-image or layered demo · Preview'
                      : '13s · 16:9 / 9:16 · 单图产品展示 / 分层硬件演示 · 预览版'}
                  </div>
                </div>
                <span className="shrink-0 text-xs font-medium">
                  {activeT2TemplateId === 'tpl-product-launch-showcase'
                    ? (locale === 'en' ? 'Selected' : '已选中')
                    : (locale === 'en' ? 'Select' : '选择')}
                </span>
              </button>
              {activeT2TemplateId === 'tpl-product-launch-showcase' && (
                <ProductLaunchTemplatePanel
              locale={locale === 'en' ? 'en' : 'zh'}
              busy={loadingT2TemplateId === 'tpl-product-launch-showcase'}
              initialAspectRatio={scene.aspectRatio === '9:16' ? '9:16' : '16:9'}
              availableTextModels={textRegisteredModels.map((m) => ({
                key: `${m.providerId}::${m.channelId ?? ''}::${m.providerModelId}`,
                label: `${m.displayName || m.providerModelId} (${m.providerModelId})`,
                providerId: m.providerId,
                channelId: m.channelId || undefined,
                model: m.providerModelId,
              }))}
              onApply={async (vals: ProductLaunchFormValues) => {
                setLoadingT2TemplateId('tpl-product-launch-showcase')
                setMotionErr(null)
                setT2TemplateNotice(null)
                setT2FallbackActive(false)
                try {
                  const keywords = vals.featuresText
                    .split(/[,，]/)
                    .map((s) => s.trim())
                    .filter(Boolean)
                  const assetSlots: Record<string, string> = {}
                  if (vals.assetMode === 'single_image' && vals.productImageUrl) {
                    assetSlots.productImageUrl = vals.productImageUrl
                  }
                  if (vals.brandLogoUrl) {
                    assetSlots.brandLogoUrl = vals.brandLogoUrl
                  }
                  const inst = await instantiateMotionTemplateApi({
                    templateId: 'tpl-product-launch-showcase',
                    aspectRatio: vals.aspectRatio,
                    seed: 20270801,
                    palette: 'daylight_studio',
                    strictAssetGovernance: true,
                    textSlots: {
                      assetMode: vals.assetMode,
                      productName: vals.productName,
                      launchHeadline: vals.launchHeadline,
                      subtitle: vals.subtitle,
                      ctaText: vals.ctaText,
                    },
                    keywords,
                    assetSlots: Object.keys(assetSlots).length > 0 ? assetSlots : undefined,
                  })
                  const nextVer = versionHistory.reduce((m, item) => Math.max(m, item.version), 0) + 1
                  setScene((prev) => ({
                    ...prev,
                    durationSec: Number(inst.spec?.canvas?.duration) || 13,
                    aspectRatio: (inst.aspectRatio === '9:16' ? '9:16' : '16:9') as MotionAspectRatio,
                    title: inst.spec?.title || prev.title,
                  }))
                  setActiveAudioPlan((inst.audioPlan as Record<string, unknown>) ?? null)
                  setActiveFps(Number(inst.spec?.canvas?.fps) || 30)
                  setAiHtml(inst.html)
                  setAiSpec(inst.spec)
                  setAiVersion(nextVer)
                  setLastRunReport(inst.runReport ?? null)
                  setVersionHistory((prev) => [
                    ...prev,
                    {
                      version: nextVer,
                      revisionId: inst.revisionId,
                      templateId: inst.templateId,
                      label: `${inst.templateId} (${inst.templateVersion})`,
                      html: inst.html,
                      spec: inst.spec,
                      model: null,
                      assetManifest: inst.authorizedAssets ?? [],
                    },
                  ])
                  setQ6ActiveRun({
                    runId: inst.runId,
                    revisionId: inst.revisionId,
                    htmlSha256: inst.htmlSha256,
                    specSha256: inst.specSha256,
                  })
                  void triggerTemplateRuntimeVerification(inst)
                } catch (err) {
                  setMotionErr(err instanceof Error ? err.message : String(err))
                } finally {
                  setLoadingT2TemplateId(null)
                }
              }}
            />
              )}
            </div>
          )}
          {/* 4.5 More Templates: Birthday Postcard (shown under More Templates tab) */}
          {entryMode === 'template' && templateCategory === 'experimental' && (() => {
            const bStatus = computeBirthdayStatusSummary(
              {
                ...birthdayForm,
                photoAsset: birthdayPhotoAsset
                  ? {
                      id: birthdayPhotoAsset.id,
                      url: birthdayPhotoAsset.url,
                      fileName: birthdayPhotoAsset.fileName,
                    }
                  : null,
              },
              birthdayDegradedReasons,
            )
            const bBusy = loadingT2TemplateId === 'tpl-seaside-birthday-postcard'
            const applyBirthdayTemplate = async (nextForm?: BirthdayTemplateFormState) => {
              const effectiveForm = nextForm ?? {
                ...birthdayForm,
                photoAsset: birthdayPhotoAsset
                  ? {
                      id: birthdayPhotoAsset.id,
                      url: birthdayPhotoAsset.url,
                      fileName: birthdayPhotoAsset.fileName,
                    }
                  : null,
                extraPhotos: birthdayExtraPhotos.map((item) => ({
                  id: item.id,
                  url: item.url,
                  fileName: item.fileName,
                })),
              }
              setActiveT2TemplateId('tpl-seaside-birthday-postcard')
              setLoadingT2TemplateId('tpl-seaside-birthday-postcard')
              setMotionErr(null)
              setT2TemplateNotice(null)
              setT2FallbackActive(false)
              try {
                const req = buildBirthdaySelectRequest(effectiveForm)
                const sel = await selectMotionTemplateApi(req)
                setT3LastSelection(sel)
                if (!sel.accepted) {
                  setMotionErr(sel.validationIssues?.[0]?.message ?? sel.reason ?? 'Birthday template selection rejected')
                  return
                }
                const payload = buildInstantiatePayloadFromSelection(sel)
                const inst = await instantiateMotionTemplateApi(payload)
                setBirthdayForm((prev) => ({
                  ...prev,
                  templateActive: true,
                  licensedAudioBound: Boolean(
                    (inst.audioPlan as { bgmSlot?: { placeholderKind?: string } } | undefined)?.bgmSlot?.placeholderKind === 'licensed_asset',
                  ),
                  exportStatus: 'ready',
                }))
                // P0-03: Sync authoritative scene durationSec, aspectRatio, title, fps & audioPlan
                setScene((prev) => ({
                  ...prev,
                  durationSec: Number(inst.spec?.canvas?.duration) || 20,
                  aspectRatio: (inst.aspectRatio === '9:16' ? '9:16' : '16:9') as MotionAspectRatio,
                  title: inst.spec?.title || effectiveForm.openingTitle || prev.title,
                }))
                setActiveAudioPlan((inst.audioPlan as Record<string, unknown>) ?? null)
                setActiveFps(Number(inst.spec?.canvas?.fps) || 24)
                setBirthdayDegradedReasons(inst.degradedReasons ?? [])
                const fbStatus = buildTemplateFallbackStatus({
                  fallbackUsed: Boolean(sel.fallbackUsed || inst.fallbackUsed || !effectiveForm.photoAsset),
                  degradedReasons: inst.degradedReasons,
                  validationIssues: sel.validationIssues,
                  templateId: inst.templateId,
                  templateVersion: inst.templateVersion,
                  selectorMode: sel.selectorMode,
                  modelCalls: sel.modelCalls,
                })
                setT3SelectionSummary(fbStatus)
                setT2FallbackActive(fbStatus.isFallback)
                const nextVer = versionHistory.reduce((m, item) => Math.max(m, item.version), 0) + 1
                setAiHtml(inst.html)
                setAiSpec(inst.spec)
                setAiVersion(nextVer)
                setLastRunReport(inst.runReport ?? null)
                setVersionHistory((prev) => [
                  ...prev,
                  {
                    version: nextVer,
                    revisionId: inst.revisionId,
                    templateId: inst.templateId,
                    label: `${t('motion.t5BirthdayCardTitle')} (${inst.templateVersion})`,
                    html: inst.html,
                    spec: inst.spec,
                    model: null,
                    assetManifest: inst.authorizedAssets ?? [],
                  },
                ])
                setQ6ActiveRun({
                  runId: inst.runId,
                  revisionId: inst.revisionId,
                  htmlSha256: inst.htmlSha256,
                  specSha256: inst.specSha256,
                })
                void triggerTemplateRuntimeVerification(inst)
              } catch (err) {
                setMotionErr(err instanceof Error ? err.message : String(err))
              } finally {
                setLoadingT2TemplateId(null)
              }
            }

            return (
              <div
                data-testid="motion-t5-birthday-card"
                className="space-y-2 rounded-xl border border-[var(--cv-accent-border)] bg-[var(--cv-card)] p-2.5 text-[10px] shadow-xs"
              >
                <div className="flex items-start gap-2.5">
                  <div
                    data-testid="motion-t5-birthday-preview"
                    className="h-14 w-24 shrink-0 overflow-hidden rounded-lg border border-[var(--cv-border)] bg-sky-100"
                  >
                    <svg viewBox="0 0 160 90" width="100%" height="100%" xmlns="http://www.w3.org/2000/svg" aria-label="Seaside Birthday Preview">
                      <defs>
                        <linearGradient id="t5CardSky" x1="0" y1="0" x2="0" y2="1">
                          <stop offset="0%" stopColor="#0284C7" />
                          <stop offset="65%" stopColor="#BAE6FD" />
                          <stop offset="100%" stopColor="#0369A1" />
                        </linearGradient>
                      </defs>
                      <rect width="160" height="90" fill="url(#t5CardSky)" />
                      <path d="M80 34 C72 28 60 22 60 14 C60 8 65 5 70 5 C75 5 78 8 80 12 C82 8 85 5 90 5 C95 5 100 8 100 14 C100 22 88 28 80 34 Z" fill="#FFFFFF" opacity="0.92" />
                      <path d="M0 64 Q40 58 80 64 T160 64 L160 90 L0 90 Z" fill="#0369A1" />
                      <rect x="44" y="38" width="72" height="40" rx="6" fill="#FFFDF8" stroke="#FDA4AF" strokeWidth="1.5" />
                      <circle cx="80" cy="56" r="6" fill="#E11D48" />
                      <rect x="66" y="60" width="28" height="12" rx="3" fill="#FB7185" />
                    </svg>
                  </div>
                  <div className="min-w-0 flex-1 space-y-1">
                    <div className="flex items-center justify-between gap-1">
                      <span className="truncate text-[11px] font-bold text-[var(--cv-text)]">
                        {t('motion.t5BirthdayCardTitle')}
                      </span>
                      <span className="shrink-0 font-mono text-[9px] text-[var(--cv-text-muted)]">
                        20s · 24fps
                      </span>
                    </div>
                    <div className="flex flex-wrap gap-1">
                      <span className="rounded-full bg-rose-500/15 px-1.5 py-0.5 text-[9px] font-semibold text-rose-400">
                        {t('motion.t5BirthdayTagHappy')}
                      </span>
                      <span className="rounded-full bg-sky-500/15 px-1.5 py-0.5 text-[9px] font-semibold text-sky-400">
                        {t('motion.t5BirthdayTagPostcard')}
                      </span>
                    </div>
                    <div className="text-[9px] text-[var(--cv-text-muted)]">
                      {bStatus.audioBound
                        ? t('motion.t5BirthdayAudioLicensed')
                        : t('motion.t5BirthdayAudioPlaceholder')}
                    </div>
                  </div>
                </div>

                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-1">
                    {(['16:9', '9:16'] as const).map((ar) => (
                      <button
                        key={ar}
                        type="button"
                        data-testid={`motion-t5-birthday-ar-${ar}`}
                        onClick={() => setBirthdayForm((prev) => ({ ...prev, aspectRatio: ar }))}
                        className={`rounded border px-1.5 py-0.5 font-mono text-[9px] ${
                          birthdayForm.aspectRatio === ar
                            ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)] font-semibold'
                            : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-muted)]'
                        }`}
                      >
                        {ar}
                      </button>
                    ))}
                  </div>
                  <button
                    type="button"
                    disabled={bBusy}
                    data-testid="motion-t5-birthday-use"
                    onClick={() => {
                      setBirthdayFormOpen(true)
                      void applyBirthdayTemplate()
                    }}
                    className="rounded-md bg-[var(--cv-accent)] px-2.5 py-1 text-[10px] font-semibold text-[var(--cv-accent-fg)] transition hover:opacity-90 disabled:opacity-50"
                  >
                    {bBusy ? '...' : t('motion.t5BirthdayUseBtn')}
                  </button>
                </div>

                {birthdayFormOpen && (
                  <div
                    data-testid="motion-t5-birthday-form"
                    className="space-y-1.5 border-t border-[var(--cv-border)] pt-2"
                  >
                    <div className="grid grid-cols-2 gap-1.5">
                      <label className="space-y-0.5">
                        <span className="text-[9px] text-[var(--cv-text-muted)]">{t('motion.t5BirthdayFieldOpening')}</span>
                        <input
                          type="text"
                          value={birthdayForm.openingTitle}
                          onChange={(e) => setBirthdayForm((p) => ({ ...p, openingTitle: e.target.value }))}
                          className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
                        />
                      </label>
                      <label className="space-y-0.5">
                        <span className="text-[9px] text-[var(--cv-text-muted)]">{t('motion.t5BirthdayFieldRecipient')}</span>
                        <input
                          type="text"
                          value={birthdayForm.recipient}
                          onChange={(e) => setBirthdayForm((p) => ({ ...p, recipient: e.target.value }))}
                          className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
                        />
                      </label>
                    </div>
                    <div className="grid grid-cols-2 gap-1.5">
                      <label className="space-y-0.5">
                        <span className="text-[9px] text-[var(--cv-text-muted)]">{t('motion.t5BirthdayFieldNote')}</span>
                        <input
                          type="text"
                          value={birthdayForm.postcardNote}
                          onChange={(e) => setBirthdayForm((p) => ({ ...p, postcardNote: e.target.value }))}
                          className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
                        />
                      </label>
                      <label className="space-y-0.5">
                        <span className="text-[9px] text-[var(--cv-text-muted)]">{t('motion.t5BirthdayFieldClosing')}</span>
                        <input
                          type="text"
                          value={birthdayForm.closingTitle}
                          onChange={(e) => setBirthdayForm((p) => ({ ...p, closingTitle: e.target.value }))}
                          className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
                        />
                      </label>
                    </div>
                    <label className="block space-y-0.5">
                      <span className="text-[9px] text-[var(--cv-text-muted)]">{t('motion.t5BirthdayFieldMessage')}</span>
                      <input
                        type="text"
                        value={birthdayForm.message}
                        onChange={(e) => setBirthdayForm((p) => ({ ...p, message: e.target.value }))}
                        className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
                      />
                    </label>

                    <div className="flex items-center justify-between gap-2 rounded-md border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-1 text-[9px]">
                      <input
                        ref={birthdayFeaturedPhotoRef}
                        type="file"
                        multiple
                        accept="image/png,image/jpeg,image/webp"
                        data-testid="motion-t5-birthday-photo-input"
                        className="hidden"
                        onChange={async (e) => {
                          const files = Array.from(e.target.files ?? []).slice(0, 6)
                          e.target.value = ''
                          if (files.length === 0) return
                          setUploadingBirthdayPhoto(true)
                          setMotionErr(null)
                          try {
                            const uploadedAll: AssetItem[] = []
                            for (const f of files) {
                              uploadedAll.push(await uploadAsset(f))
                            }
                            setBirthdayPhotoAsset(uploadedAll[0] ?? null)
                            setBirthdayExtraPhotos(uploadedAll.slice(1, 6))
                          } catch (err) {
                            setMotionErr(err instanceof Error ? err.message : String(err))
                          } finally {
                            setUploadingBirthdayPhoto(false)
                          }
                        }}
                      />
                      <span className="truncate text-[var(--cv-text-muted)]">
                        {birthdayPhotoAsset ? birthdayPhotoAsset.fileName : t('motion.t3BirthdayPhotoLabel')}
                      </span>
                      <div className="flex shrink-0 items-center gap-1">
                        <button
                          type="button"
                          disabled={uploadingBirthdayPhoto}
                          data-testid="motion-t5-birthday-photo-upload"
                          onClick={() => birthdayFeaturedPhotoRef.current?.click()}
                          className="rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px] text-[var(--cv-text)]"
                        >
                          {birthdayPhotoAsset ? t('motion.t3BirthdayPhotoReplace') : t('motion.t3BirthdayPhotoUpload')}
                        </button>
                        {birthdayPhotoAsset && (
                          <button
                            type="button"
                            data-testid="motion-t5-birthday-photo-clear"
                            onClick={() => {
                              setBirthdayPhotoAsset(null)
                              setBirthdayExtraPhotos([])
                            }}
                            className="rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px] text-[var(--cv-text-muted)]"
                          >
                            {t('motion.t3BirthdayPhotoClear')}
                          </button>
                        )}
                      </div>
                    </div>

                    <button
                      type="button"
                      data-testid="motion-t5-birthday-advanced-toggle"
                      onClick={() => setBirthdayAdvancedOpen((v) => !v)}
                      className="text-[9px] text-[var(--cv-text-muted)] underline"
                    >
                      {t('motion.t5BirthdayAdvancedToggle')}
                    </button>
                    {birthdayAdvancedOpen && (
                      <div className="grid grid-cols-2 gap-1.5 rounded-md bg-[var(--cv-well)] p-1.5">
                        <input
                          type="text"
                          value={birthdayForm.dateText}
                          onChange={(e) => setBirthdayForm((p) => ({ ...p, dateText: e.target.value }))}
                          placeholder="2027.06.18"
                          className="rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px]"
                        />
                        <input
                          type="text"
                          value={birthdayForm.locationText}
                          onChange={(e) => setBirthdayForm((p) => ({ ...p, locationText: e.target.value }))}
                          placeholder="SANYA BAY"
                          className="rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px]"
                        />
                        <input
                          type="text"
                          value={birthdayForm.signoff}
                          onChange={(e) => setBirthdayForm((p) => ({ ...p, signoff: e.target.value }))}
                          placeholder="With Warmth"
                          className="rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px]"
                        />
                        <select
                          value={birthdayForm.palette}
                          onChange={(e) =>
                            setBirthdayForm((p) => ({
                              ...p,
                              palette: e.target.value === 'warm_sunset' ? 'warm_sunset' : 'azure_breeze',
                            }))
                          }
                          className="rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1 py-0.5 text-[9px]"
                        >
                          <option value="azure_breeze">azure_breeze</option>
                          <option value="warm_sunset">warm_sunset</option>
                        </select>
                      </div>
                    )}

                    <button
                      type="button"
                      disabled={bBusy}
                      data-testid="motion-t5-birthday-apply"
                      onClick={() => void applyBirthdayTemplate()}
                      className="w-full rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] py-1 text-[10px] font-semibold text-[var(--cv-accent-text)] hover:opacity-90 disabled:opacity-50"
                    >
                      {bBusy ? '...' : t('motion.t5BirthdayApplyBtn')}
                    </button>
                  </div>
                )}

                {bStatus.usingBirthdayTemplate && (
                  <div
                    data-testid="motion-t5-birthday-status"
                    className="space-y-0.5 rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-1 text-[9px] text-[var(--cv-text-muted)]"
                  >
                    <div className="flex flex-wrap items-center gap-1.5">
                      <span className="font-semibold text-[var(--cv-text)]">{t('motion.t5BirthdayStatusActive')}</span>
                      <span>·</span>
                      <span>
                        {bStatus.photoBound
                          ? t('motion.t5BirthdayStatusPhotoOk')
                          : t('motion.t5BirthdayStatusPhotoFallback')}
                      </span>
                      <span>·</span>
                      <span>{scene.durationSec}s · {scene.aspectRatio} · {activeFps}fps</span>
                    </div>
                    {bStatus.hasDegradation && (
                      <div data-testid="motion-t5-birthday-degraded" className="font-semibold text-amber-500">
                        {t('motion.t5BirthdayStatusDegraded')} ({bStatus.missingAssets.join(', ')})
                      </div>
                    )}
                  </div>
                )}
              </div>
            )
          })()}

          {/* 4.6 More Templates: New Year Code-Rain & Fireworks (shown under More Templates tab) */}
          {entryMode === 'template' && templateCategory === 'experimental' && (() => {
            const nyBusy = loadingT2TemplateId === 'tpl-newyear-code-rain-fireworks'
            const applyNewYearTemplate = async (nextForm?: NewYearTemplateFormState) => {
              const eff = nextForm ?? newYearForm
              setActiveT2TemplateId('tpl-newyear-code-rain-fireworks')
              setLoadingT2TemplateId('tpl-newyear-code-rain-fireworks')
              setMotionErr(null)
              setT2TemplateNotice(null)
              setT2FallbackActive(false)
              try {
                const req = buildNewYearSelectRequest(eff)
                const sel = await selectMotionTemplateApi(req)
                setT3LastSelection(sel)
                if (!sel.accepted) {
                  setMotionErr(sel.validationIssues?.[0]?.message ?? sel.reason ?? 'New Year template selection rejected')
                  return
                }
                const payload = buildInstantiatePayloadFromSelection(sel)
                const inst = await instantiateMotionTemplateApi(payload)
                setNewYearForm((prev) => ({ ...prev, templateActive: true, exportStatus: 'ready' }))
                setScene((prev) => ({
                  ...prev,
                  durationSec: Number(inst.spec?.canvas?.duration) || 20,
                  aspectRatio: (inst.aspectRatio === '9:16' ? '9:16' : '16:9') as MotionAspectRatio,
                  title: inst.spec?.title || `${eff.year} · ${eff.greeting}`,
                }))
                setActiveAudioPlan((inst.audioPlan as Record<string, unknown>) ?? null)
                setActiveFps(Number(inst.spec?.canvas?.fps) || 24)
                const nextVer = versionHistory.reduce((m, item) => Math.max(m, item.version), 0) + 1
                setAiHtml(inst.html)
                setAiSpec(inst.spec)
                setAiVersion(nextVer)
                setLastRunReport(inst.runReport ?? null)
                setVersionHistory((prev) => [
                  ...prev,
                  {
                    version: nextVer,
                    revisionId: inst.revisionId,
                    templateId: inst.templateId,
                    label: `代码雨与烟花跨年 (${inst.templateVersion})`,
                    html: inst.html,
                    spec: inst.spec,
                    model: null,
                    assetManifest: inst.authorizedAssets ?? [],
                  },
                ])
                setQ6ActiveRun({
                  runId: inst.runId,
                  revisionId: inst.revisionId,
                  htmlSha256: inst.htmlSha256,
                  specSha256: inst.specSha256,
                })
                void triggerTemplateRuntimeVerification(inst)
              } catch (err) {
                setMotionErr(err instanceof Error ? err.message : String(err))
              } finally {
                setLoadingT2TemplateId(null)
              }
            }
            return (
              <div
                data-testid="motion-t5-newyear-card"
                className="space-y-2 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-2.5 text-[10px] shadow-xs"
              >
                <div className="flex items-start gap-2.5">
                  <div
                    data-testid="motion-t5-newyear-preview"
                    className="h-14 w-24 shrink-0 overflow-hidden rounded-lg border border-[var(--cv-border)] bg-[#040A1C]"
                  >
                    <svg viewBox="0 0 160 90" width="100%" height="100%" xmlns="http://www.w3.org/2000/svg" aria-label="New Year Code Rain Preview">
                      <rect width="160" height="90" fill="#040A1C" />
                      <circle cx="80" cy="34" r="22" fill="none" stroke="#5EEAD4" strokeWidth="1.5" strokeDasharray="3 3" />
                      <circle cx="122" cy="28" r="14" fill="none" stroke="#FBCFE8" strokeWidth="1.5" strokeDasharray="2 3" />
                      <text x="80" y="42" textAnchor="middle" fontSize="16" fontWeight="900" fill="#EEF4FF">2027</text>
                      <rect x="0" y="72" width="160" height="18" fill="#0B1836" />
                    </svg>
                  </div>
                  <div className="min-w-0 flex-1 space-y-1">
                    <div className="flex items-center justify-between gap-1">
                      <span className="truncate text-[11px] font-bold text-[var(--cv-text)]">
                        {locale === 'zh' ? '代码雨与烟花跨年' : 'Code Rain & Fireworks'}
                      </span>
                      <span className="shrink-0 font-mono text-[9px] text-[var(--cv-text-muted)]">
                        20s · 24fps
                      </span>
                    </div>
                    <div className="flex flex-wrap gap-1">
                      <span className="rounded-full bg-teal-500/15 px-1.5 py-0.5 text-[9px] font-semibold text-teal-400">
                        {locale === 'zh' ? '跨年烟花' : 'New Year'}
                      </span>
                      <span className="rounded-full bg-purple-500/15 px-1.5 py-0.5 text-[9px] font-semibold text-purple-300">
                        {locale === 'zh' ? '代码雨' : 'Code Rain'}
                      </span>
                    </div>
                    <div className="text-[9px] text-[var(--cv-text-muted)]">
                      {locale === 'zh' ? '原创 MIT 电子编曲 + 7 项音效' : 'Original MIT Electronic Score + 7 SFX'}
                    </div>
                  </div>
                </div>
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-1">
                    {(['16:9', '9:16'] as const).map((ar) => (
                      <button
                        key={ar}
                        type="button"
                        data-testid={`motion-t5-newyear-ar-${ar}`}
                        onClick={() => setNewYearForm((prev) => ({ ...prev, aspectRatio: ar }))}
                        className={`rounded border px-1.5 py-0.5 font-mono text-[9px] ${
                          newYearForm.aspectRatio === ar
                            ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)] font-semibold'
                            : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-muted)]'
                        }`}
                      >
                        {ar}
                      </button>
                    ))}
                  </div>
                  <button
                    type="button"
                    disabled={nyBusy}
                    data-testid="motion-t5-newyear-use"
                    onClick={() => {
                      setNewYearFormOpen(true)
                      void applyNewYearTemplate()
                    }}
                    className="rounded-md bg-[var(--cv-accent)] px-2.5 py-1 text-[10px] font-semibold text-[var(--cv-accent-fg)] transition hover:opacity-90 disabled:opacity-50"
                  >
                    {nyBusy ? '...' : t('motion.t5BirthdayUseBtn')}
                  </button>
                </div>
                {newYearFormOpen && (
                  <div data-testid="motion-t5-newyear-form" className="space-y-1.5 border-t border-[var(--cv-border)] pt-2">
                    <div className="grid grid-cols-2 gap-1.5">
                      <input
                        type="text"
                        value={newYearForm.year}
                        onChange={(e) => setNewYearForm((p) => ({ ...p, year: e.target.value }))}
                        placeholder="2027"
                        className="rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
                      />
                      <input
                        type="text"
                        value={newYearForm.greeting}
                        onChange={(e) => setNewYearForm((p) => ({ ...p, greeting: e.target.value }))}
                        placeholder="新年快乐"
                        className="rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
                      />
                    </div>
                    <input
                      type="text"
                      value={newYearForm.keywordsText}
                      onChange={(e) => setNewYearForm((p) => ({ ...p, keywordsText: e.target.value }))}
                      placeholder="年度关键词（以 | 分隔）"
                      className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
                    />
                    <button
                      type="button"
                      onClick={() => setNewYearAdvancedOpen((v) => !v)}
                      className="text-[9px] text-[var(--cv-text-muted)] underline"
                    >
                      {t('motion.t5BirthdayAdvancedToggle')}
                    </button>
                    {newYearAdvancedOpen && (
                      <div className="grid grid-cols-2 gap-1.5 rounded-md bg-[var(--cv-well)] p-1.5">
                        <input
                          type="text"
                          value={newYearForm.reviewYear}
                          onChange={(e) => setNewYearForm((p) => ({ ...p, reviewYear: e.target.value }))}
                          placeholder="2026"
                          className="rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px]"
                        />
                        <input
                          type="text"
                          value={newYearForm.dateText}
                          onChange={(e) => setNewYearForm((p) => ({ ...p, dateText: e.target.value }))}
                          placeholder="2027.01.01"
                          className="rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px]"
                        />
                        <input
                          type="text"
                          value={newYearForm.commandsText}
                          onChange={(e) => setNewYearForm((p) => ({ ...p, commandsText: e.target.value }))}
                          placeholder="旧年存档|烦恼清零|热爱常驻|好运载入"
                          className="col-span-2 rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px]"
                        />
                      </div>
                    )}
                    <button
                      type="button"
                      disabled={nyBusy}
                      data-testid="motion-t5-newyear-apply"
                      onClick={() => void applyNewYearTemplate()}
                      className="w-full rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] py-1 text-[10px] font-semibold text-[var(--cv-accent-text)] hover:opacity-90 disabled:opacity-50"
                    >
                      {nyBusy ? '...' : t('motion.t5BirthdayApplyBtn')}
                    </button>
                  </div>
                )}
              </div>
            )
          })()}

          {/* 4.7 Experimental User HTML Templates Entry: tpl-star-rain-newyear & tpl-christmas-code-letter */}
          {entryMode === 'template' && (templateCategory === 'all' || templateCategory === 'user') && (
            <UserHtmlTemplatesPanel
              locale={locale === 'en' ? 'en' : 'zh'}
              activeTemplateId={activeT2TemplateId}
              onSelectTemplate={(tplId) => {
                // Strictly clear foreign template fields, old audio bindings & asset authorizations on switch
                setBirthdayPhotoAsset(null)
                setBirthdayForm(resetBirthdayTemplateOnSwitch())
                setBirthdayDegradedReasons([])
                setNewYearForm(createDefaultNewYearTemplateForm())
                setActiveAudioPlan(null)
                setT2TemplateNotice(null)
                setT2FallbackActive(false)
                setActiveT2TemplateId(tplId)
              }}
              onInstantiated={({ templateId, inst, label, durationSec, aspectRatio, fps, title }) => {
                setActiveT2TemplateId(templateId)
                setScene((prev) => ({
                  ...prev,
                  durationSec,
                  aspectRatio: aspectRatio as MotionAspectRatio,
                  title,
                }))
                setActiveAudioPlan((inst.audioPlan as Record<string, unknown>) ?? null)
                setActiveFps(fps)
                const nextVer = versionHistory.reduce((m, item) => Math.max(m, item.version), 0) + 1
                setAiHtml(inst.html)
                setAiSpec(inst.spec)
                setAiVersion(nextVer)
                setLastRunReport(inst.runReport ?? null)
                setVersionHistory((prev) => [
                  ...prev,
                  {
                    version: nextVer,
                    revisionId: inst.revisionId,
                    templateId: inst.templateId,
                    label,
                    html: inst.html,
                    spec: inst.spec,
                    model: null,
                    assetManifest: inst.authorizedAssets ?? [],
                  },
                ])
                setQ6ActiveRun({
                  runId: inst.runId,
                  revisionId: inst.revisionId,
                  htmlSha256: inst.htmlSha256,
                  specSha256: inst.specSha256,
                })
                void triggerTemplateRuntimeVerification(inst)
              }}
              onRestoreUndo={(snap) => {
                cancelPendingTemplateVerification()
                setQ6VerificationState(null)
                setActiveT2TemplateId(snap.templateId)
                setScene((prev) => ({
                  ...prev,
                  durationSec: snap.durationSec,
                  aspectRatio: snap.aspectRatio as MotionAspectRatio,
                  title: snap.title,
                }))
                setActiveAudioPlan(snap.audioPlan)
                setActiveFps(snap.fps)
                setAiHtml(snap.html)
                setAiSpec(snap.spec as unknown as MotionSpec)
                const nextVer = versionHistory.reduce((m, item) => Math.max(m, item.version), 0) + 1
                setAiVersion(nextVer)
                setVersionHistory((prev) => [
                  ...prev,
                  {
                    version: nextVer,
                    revisionId: snap.revisionId,
                    label: `Undo (${snap.templateId})`,
                    html: snap.html,
                    spec: snap.spec as unknown as MotionSpec,
                    model: null,
                    templateId: snap.templateId,
                    assetManifest: [],
                  },
                ])
                if (snap.runId) {
                  setQ6ActiveRun({
                    runId: snap.runId,
                    revisionId: snap.revisionId ?? '',
                    htmlSha256: snap.htmlSha256 ?? '',
                    specSha256: snap.specSha256 ?? '',
                  })
                }
              }}
              onError={(msg) => setMotionErr(msg)}
              currentHtml={aiHtml}
              currentSpec={(aiSpec as unknown as Record<string, unknown>) ?? null}
              currentDurationSec={scene.durationSec}
              currentAspectRatio={scene.aspectRatio === '9:16' ? '9:16' : '16:9'}
              currentFps={activeFps}
              currentTitle={scene.title}
              currentAudioPlan={activeAudioPlan}
              currentRunMeta={q6ActiveRun}
            />
          )}

          {/* Hidden audio file input for one-click music upload */}
          <input
            ref={audioInputRef}
            type="file"
            accept="audio/*,.mp3,.wav,.m4a,.ogg,.aac,.flac"
            data-testid="motion-audio-upload-input"
            className="hidden"
            onChange={(e) => {
              void handleUploadAudio(e.target.files?.[0])
              e.target.value = ''
            }}
          />

          {/* 4.3 Unified Asset Section (default collapsed) */}
          <AssetSection
            locale={locale === 'en' ? 'en' : 'zh'}
            open={assetSectionOpen}
            onToggle={toggleAssetSection}
            activeTemplateId={activeT2TemplateId}
            logoAsset={logoAsset}
            onClearLogo={() => setLogoAsset(null)}
            onUploadLogoClick={() => logoInputRef.current?.click()}
            birthdayPhotoAsset={birthdayPhotoAsset}
            onClearBirthdayPhoto={() => setBirthdayPhotoAsset(null)}
            onUploadBirthdayPhotoClick={() => birthdayPhotoInputRef.current?.click()}
            audioAssets={audioAssets}
            selectedAudioId={selectedAudioId}
            uploadingAudio={uploadingAudio}
            onUploadAudioClick={() => audioInputRef.current?.click()}
            onSelectAudioId={(id) => {
              setSelectedAudioId(id)
              markDirty()
            }}
          />

          {/* 4.5 Unified Background Music Section */}
          <AudioStatusSection
            locale={locale === 'en' ? 'en' : 'zh'}
            selectedAudioId={selectedAudioId}
            activeAudioPlan={activeAudioPlan}
            activeTemplateId={activeT2TemplateId}
            durationSec={scene.durationSec}
            audioAssets={audioAssets}
            uploadingAudio={uploadingAudio}
            onUploadAudioClick={() => audioInputRef.current?.click()}
            onSelectAudioId={(id) => {
              setSelectedAudioId(id)
              markDirty()
            }}
            onOpenAssetAudio={() => setAssetSectionOpen(true)}
          />

          {/* 4.6 Advanced Settings Drawer (default COLLAPSED: Q6/Q7/Three.js/Blender/CSP/Protocol) */}
          <AdvancedSettingsDrawer
            locale={locale === 'en' ? 'en' : 'zh'}
            open={advancedDrawerOpen}
            onToggle={toggleAdvancedDrawer}
            providerCount={enabledProviders.length}
            activeModelLabel={modelButtonLabel}
          >
            <div data-testid="motion-advanced-experimental-blocks" className="space-y-2.5">
          {/* 2.52 Real Stage, ModePolicy & Budget Status Card (Q8-03, Q8-04) */}
          {(generating || critiquing || lastModePolicy || aiStages.length > 0) && (
            <div
              data-testid="motion-run-status-card"
              className="space-y-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-2 text-[10px]"
            >
              <div className="flex items-center justify-between gap-2">
                <span className="font-semibold text-[var(--cv-text)]">
                  {t('motion.statusRunCardTitle')}
                </span>
                <div className="flex items-center gap-1">
                  {lastModePolicy && (
                    <span className="rounded bg-[var(--cv-card)] px-1.5 py-0.5 font-mono text-[9px] text-[var(--cv-text-secondary)]">
                      {lastModePolicy.entryMode}/{lastModePolicy.mode}
                    </span>
                  )}
                  {lastModePolicy?.degraded && (
                    <span
                      data-testid="motion-status-degraded-badge"
                      className="rounded bg-amber-500/15 px-1.5 py-0.5 font-mono text-[9px] text-amber-500"
                    >
                      {t('motion.statusDegradedBadge')}
                    </span>
                  )}
                </div>
              </div>

              {aiStages.length > 0 && (
                <div className="flex flex-wrap items-center gap-1 font-mono text-[9px] text-[var(--cv-text-muted)]">
                  {aiStages.map((st, idx) => (
                    <span
                      key={`${st.stage}-${idx}`}
                      className="rounded bg-[var(--cv-card)] px-1.5 py-0.5"
                    >
                      {st.stage}:{st.status} ({st.durationMs}ms)
                    </span>
                  ))}
                </div>
              )}

              {(lastModePolicy || lastRunReport) && (
                <div className="grid grid-cols-4 gap-1 font-mono text-[9px] text-[var(--cv-text-secondary)]">
                  <div className="rounded bg-[var(--cv-card)] px-1.5 py-1">
                    <div className="text-[8px] text-[var(--cv-text-muted)]">
                      {t('motion.statusTextCallsLabel')}
                    </div>
                    <div data-testid="motion-status-text-calls">
                      {typeof lastRunReport?.textCalls === 'number'
                        ? `${lastRunReport.textCalls}/${lastModePolicy?.maxCalls ?? '-'}`
                        : typeof lastRunReport?.totalCalls === 'number'
                          ? `${lastRunReport.totalCalls}/${lastModePolicy?.maxCalls ?? '-'}`
                          : 'unknown'}
                    </div>
                  </div>
                  <div className="rounded bg-[var(--cv-card)] px-1.5 py-1">
                    <div className="text-[8px] text-[var(--cv-text-muted)]">
                      {t('motion.statusImageCallsLabel')}
                    </div>
                    <div data-testid="motion-status-image-calls">
                      {typeof lastRunReport?.imageCalls === 'number'
                        ? `${lastRunReport.imageCalls}/${lastRunReport?.imageCallsCap ?? 0}`
                        : `0/${lastRunReport?.imageCallsCap ?? 0}`}
                    </div>
                  </div>
                  <div className="rounded bg-[var(--cv-card)] px-1.5 py-1">
                    <div className="text-[8px] text-[var(--cv-text-muted)]">
                      {t('motion.statusTokensLabel')}
                    </div>
                    <div>
                      {typeof lastRunReport?.totalTokens === 'number'
                        ? lastRunReport.totalTokens.toLocaleString()
                        : 'unknown'}
                    </div>
                  </div>
                  <div className="rounded bg-[var(--cv-card)] px-1.5 py-1">
                    <div className="text-[8px] text-[var(--cv-text-muted)]">
                      {t('motion.statusCostLabel')}
                    </div>
                    <div data-testid="motion-status-cost-value">
                      {typeof lastRunReport?.estimatedCostUsd === 'number'
                        ? `$${lastRunReport.estimatedCostUsd.toFixed(4)}`
                        : t('motion.statusCostUnknown')}
                    </div>
                  </div>
                </div>
              )}

              {lastQ7Report?.styleframeEvidence?.degradedReason && (
                <div
                  data-testid="motion-status-q7-degraded"
                  className="rounded bg-amber-500/10 px-1.5 py-1 text-[9px] text-amber-500"
                >
                  Q7-A: {lastQ7Report.styleframeEvidence.degradedReason}
                </div>
              )}

              {critiquing && (
                <div className="flex items-center gap-1.5 pt-0.5">
                  <button
                    type="button"
                    data-testid="motion-cancel-critique-btn"
                    onClick={() => handleStopQualityLoop('cancel')}
                    className="flex-1 rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] py-1 text-[9px] font-medium text-[var(--cv-text-secondary)] hover:border-rose-500/50 hover:text-rose-500"
                  >
                    {t('motion.cancelCritiqueBtn')}
                  </button>
                  <button
                    type="button"
                    data-testid="motion-accept-draft-btn"
                    onClick={() => handleStopQualityLoop('accept_draft')}
                    className="flex-1 rounded-md bg-[var(--cv-accent)] py-1 text-[9px] font-semibold text-[var(--cv-accent-fg)]"
                  >
                    {t('motion.acceptDraftBtn')}
                  </button>
                </div>
              )}
            </div>
          )}

          {/* 2.55 Optional Q4 Creative Brief & Styleframe opt-in toggle (default off) */}
          <div className="space-y-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-2 text-[10px]">
            <label className="flex cursor-pointer items-center justify-between gap-2 text-[var(--cv-text-secondary)]">
              <div className="min-w-0">
                <div className="truncate font-medium">{t('motion.q4DesignToggle')}</div>
                <div className="text-[9px] text-[var(--cv-text-muted)]">
                  {locale === 'zh'
                    ? '定义主题、结构和视觉方向'
                    : 'Define theme, structure, and visual direction'}
                </div>
              </div>
              <input
                type="checkbox"
                data-testid="q4-creative-design-toggle"
                checked={enableCreativeDesign}
                onChange={(e) => setEnableCreativeDesign(e.target.checked)}
                className="h-3.5 w-3.5 shrink-0 accent-[var(--cv-accent)]"
              />
            </label>
            {enableCreativeDesign && motionMode === 'pro' && (
              <label className="flex cursor-pointer items-center justify-between gap-2 text-[var(--cv-text-muted)]">
                <span className="truncate">{t('motion.q4InteractiveToggle')}</span>
                <input
                  type="checkbox"
                  checked={interactiveConceptSelect}
                  onChange={(e) => setInteractiveConceptSelect(e.target.checked)}
                  className="h-3.5 w-3.5 accent-[var(--cv-accent)]"
                />
              </label>
            )}
            {q4Phase && generating && (
              <div className="font-mono text-[9px] text-[var(--cv-accent-text)]">
                {locale === 'zh' ? '创意阶段' : 'Brief stage'}: {q4Phase}
              </div>
            )}
          </div>

          {/* 2.56 Optional Q5 Reference Library 2.0 & Composable Primitives (dual independent switches, default off) */}
          <div
            data-testid="q5-reference-panel"
            className="space-y-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-2 text-[10px]"
          >
            <div className="flex items-center justify-between gap-2">
              <div className="min-w-0">
                <div className="truncate font-medium text-[var(--cv-text-secondary)]">
                  {t('motion.q5RefLibTitle')}
                </div>
                <div className="text-[9px] text-[var(--cv-text-muted)]">
                  {locale === 'zh'
                    ? '添加参考图片、风格样稿和视觉素材'
                    : 'Add reference images, styleframes, and visual assets'}
                </div>
              </div>
              <button
                type="button"
                data-testid="q5-browse-refs-btn"
                onClick={() => setQ5DrawerOpen((v) => !v)}
                className="shrink-0 rounded-md border border-[var(--cv-border)] bg-[var(--cv-surface)] px-1.5 py-0.5 text-[9px] font-medium text-[var(--cv-accent-text)] hover:opacity-90"
              >
                {t('motion.q5BrowseRefs')} ({q5VisualRefs.length})
              </button>
            </div>
            <label className="flex cursor-pointer items-center justify-between gap-2 text-[var(--cv-text-muted)]">
              <span className="truncate">{t('motion.q5VisualRefToggle')}</span>
              <input
                type="checkbox"
                data-testid="q5-visual-refs-toggle"
                checked={enableVisualReferences}
                onChange={(e) => {
                  const next = e.target.checked
                  setEnableVisualReferences(next)
                  if (!next) setSelectedReferenceIds([])
                }}
                className="h-3.5 w-3.5 accent-[var(--cv-accent)]"
              />
            </label>
            <label className="flex cursor-pointer items-center justify-between gap-2 text-[var(--cv-text-muted)]">
              <span className="truncate">{t('motion.q5PrimitivesToggle')}</span>
              <input
                type="checkbox"
                data-testid="q5-primitives-toggle"
                checked={enableQ5Primitives}
                onChange={(e) => setEnableQ5Primitives(e.target.checked)}
                className="h-3.5 w-3.5 accent-[var(--cv-accent)]"
              />
            </label>
            {selectedReferenceIds.length > 0 && (
              <div className="flex items-center justify-between gap-1 rounded-md bg-[var(--cv-surface)] px-2 py-1 text-[9px]">
                <span className="truncate text-[var(--cv-text-secondary)]">
                  {selectedReferenceIds.join(', ')}
                </span>
                <button
                  type="button"
                  data-testid="q5-clear-refs-btn"
                  onClick={() => {
                    setSelectedReferenceIds([])
                    setEnableVisualReferences(false)
                  }}
                  className="shrink-0 text-[var(--cv-accent-text)] hover:underline"
                >
                  {t('motion.q5ClearRefs')}
                </button>
              </div>
            )}
            {q5DrawerOpen && (
              <div
                data-testid="q5-reference-grid"
                className="mt-1.5 max-h-56 space-y-1.5 overflow-y-auto pr-0.5"
              >
                {q5VisualRefs.length === 0 ? (
                  <div className="py-2 text-center text-[9px] text-[var(--cv-text-muted)]">
                    {t('motion.q5NoAdmittedRefs')}
                  </div>
                ) : (
                  q5VisualRefs.map((ref) => {
                    const checked = selectedReferenceIds.includes(ref.id)
                    const thumbUrl = ref.preview?.thumbnailPath
                      ? `/motion/references/${ref.preview.thumbnailPath}`
                      : ''
                    return (
                      <div
                        key={ref.id}
                        data-testid={`q5-ref-card-${ref.id}`}
                        className={`flex items-center gap-2 rounded-lg border p-1.5 transition ${
                          checked
                            ? 'border-[var(--cv-accent)] bg-[var(--cv-surface)]'
                            : 'border-[var(--cv-border)] bg-[var(--cv-surface)]/60'
                        }`}
                      >
                        {thumbUrl && (
                          <img
                            src={thumbUrl}
                            alt={ref.titleZh || ref.title}
                            className="h-10 w-16 shrink-0 rounded object-cover"
                          />
                        )}
                        <div className="min-w-0 flex-1">
                          <div className="truncate font-medium text-[var(--cv-text)]">
                            {locale === 'zh' ? ref.titleZh || ref.title : ref.title}
                          </div>
                          <div className="truncate text-[9px] text-[var(--cv-text-muted)]">
                            {ref.category} · {ref.license}
                          </div>
                        </div>
                        <div className="flex shrink-0 items-center gap-1">
                          {ref.preview?.videoPath && (
                            <button
                              type="button"
                              onClick={() =>
                                setQ5PreviewRef(q5PreviewRef?.id === ref.id ? null : ref)
                              }
                              className="rounded border border-[var(--cv-border)] px-1.5 py-0.5 text-[9px] text-[var(--cv-text-secondary)] hover:text-[var(--cv-text)]"
                            >
                              {t('motion.q5PreviewBtn')}
                            </button>
                          )}
                          <input
                            type="checkbox"
                            checked={checked}
                            onChange={(e) => {
                              if (e.target.checked) {
                                const next = [...selectedReferenceIds, ref.id].slice(-2)
                                setSelectedReferenceIds(next)
                                setEnableVisualReferences(true)
                              } else {
                                const next = selectedReferenceIds.filter((x) => x !== ref.id)
                                setSelectedReferenceIds(next)
                              }
                            }}
                            className="h-3.5 w-3.5 accent-[var(--cv-accent)]"
                          />
                        </div>
                      </div>
                    )
                  })
                )}
                {q5PreviewRef?.preview?.videoPath && (
                  <div className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-surface)] p-1.5">
                    <div className="mb-1 flex items-center justify-between text-[9px] text-[var(--cv-text-secondary)]">
                      <span className="truncate font-medium">
                        {locale === 'zh'
                          ? q5PreviewRef.titleZh || q5PreviewRef.title
                          : q5PreviewRef.title}
                      </span>
                      <button
                        type="button"
                        onClick={() => setQ5PreviewRef(null)}
                        className="text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]"
                      >
                        ×
                      </button>
                    </div>
                    <video
                      controls
                      autoPlay
                      loop
                      muted
                      className="w-full rounded"
                      src={`/motion/references/${q5PreviewRef.preview.videoPath}`}
                    />
                  </div>
                )}
              </div>
            )}
            {q5TraceInfo && (q5TraceInfo.mode || (q5TraceInfo.codePrimitives?.length ?? 0) > 0) && (
              <div className="rounded-md bg-[var(--cv-surface)] px-2 py-1 font-mono text-[9px] text-[var(--cv-text-muted)]">
                {t('motion.q5RefModeLabel')}: {q5TraceInfo.mode || 'disabled'}
                {q5TraceInfo.attachedIds && q5TraceInfo.attachedIds.length > 0
                  ? ` · refs=[${q5TraceInfo.attachedIds.join(', ')}]`
                  : ''}
                {q5TraceInfo.codePrimitives && q5TraceInfo.codePrimitives.length > 0
                  ? ` · codePrims=[${q5TraceInfo.codePrimitives.join(', ')}]`
                  : ''}
              </div>
            )}
          </div>

          {/* 2.58 Collapsible Q4 Creative Brief & Styleframe Inspector */}
          {(q4Brief || q4Styleframes.length > 0 || q4Exploration?.status === 'awaiting_user_selection') && (
            <div
              data-testid="q4-design-inspector"
              className="overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)]"
            >
              <button
                type="button"
                onClick={() => setQ4Expanded((v) => !v)}
                className="flex w-full items-center justify-between px-2.5 py-2 text-left transition hover:bg-[var(--cv-hover)]"
              >
                <span className="flex items-center gap-1.5 text-[11px] font-semibold text-[var(--cv-text)]">
                  <Palette className="h-3.5 w-3.5 text-[var(--cv-accent)]" />
                  <span>{t('motion.q4InspectorTitle')}</span>
                </span>
                <span className="flex items-center gap-1 text-[10px] text-[var(--cv-text-muted)]">
                  {q4FrozenArt?.hash && (
                    <span className="font-mono">#{q4FrozenArt.hash.slice(0, 6)}</span>
                  )}
                  {q4Expanded ? <ChevronUp className="h-3.5 w-3.5" /> : <ChevronDown className="h-3.5 w-3.5" />}
                </span>
              </button>
              {q4Expanded && (
                <div className="space-y-2 border-t border-[var(--cv-border)] px-2.5 py-2 text-[10px]">
                  {q4Exploration?.status === 'awaiting_user_selection' && q4RunId && (
                    <div className="space-y-1.5">
                      <div className="font-semibold text-[var(--cv-text)]">{t('motion.q4PickConcept')}</div>
                      {(q4Exploration.candidates ?? []).map((cand) => (
                        <div
                          key={cand.candidateId}
                          className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-2 space-y-1"
                        >
                          <div className="flex items-center justify-between gap-1">
                            <span className="font-semibold text-[var(--cv-text)]">{cand.title}</span>
                            <span className="font-mono text-[9px] text-[var(--cv-text-muted)]">
                              {cand.feasibility.status}
                            </span>
                          </div>
                          <p className="text-[var(--cv-text-secondary)]">{cand.visualMetaphor}</p>
                          <button
                            type="button"
                            disabled={generating || cand.feasibility.status === 'infeasible'}
                            onClick={async () => {
                              setGenerating(true)
                              setMotionErr(null)
                              try {
                                const nextRes = await selectMotionConceptApi(q4RunId, {
                                  candidateId: cand.candidateId,
                                })
                                setQ4Exploration(nextRes.exploration ?? null)
                                setQ4Brief(nextRes.creativeBrief ?? null)
                                setQ4Styleframes(nextRes.styleframes ?? [])
                                setQ4Phase(nextRes.designPhase)
                                const pending = (nextRes.styleframePayloads ?? []).filter(
                                  (p) => p.renderStatus === 'pending' && p.html,
                                )
                                for (const sf of pending) {
                                  const rendered = await renderStyleframeInSandbox({
                                    html: sf.html!,
                                    width: sf.spec.width || 960,
                                    height: sf.spec.height || 540,
                                  })
                                  const subRes = await submitStyleframeRenderApi(q4RunId, sf.styleframeId, {
                                    version: sf.version,
                                    htmlSha256: sf.htmlSha256,
                                    renderStatus: rendered.renderStatus,
                                    dataUrl: rendered.dataUrl,
                                    clientIsBlank: rendered.clientIsBlank,
                                    failureReason: rendered.failureReason,
                                  })
                                  setQ4Styleframes((prev) => [
                                    ...prev.filter((x) => x.spec.styleframeId !== subRes.styleframe.spec.styleframeId),
                                    subRes.styleframe,
                                  ])
                                }
                                const implRes = await implementMotionRunApi(q4RunId)
                                setQ4FrozenArt(implRes.frozenArtDirection ?? null)
                                setQ4Phase('implemented')
                                setAiHtml(implRes.html)
                                setAiSpec(implRes.spec ?? null)
                                setAiVersion(1)
                                setAiModelUsed(implRes.model || null)
                              } catch (err) {
                                setMotionErr((err as Error).message)
                              } finally {
                                setGenerating(false)
                              }
                            }}
                            className="rounded-md bg-[var(--cv-accent)] px-2 py-1 text-[10px] font-medium text-[var(--cv-accent-fg)] disabled:opacity-40"
                          >
                            {t('motion.q4ConfirmConcept')}
                          </button>
                        </div>
                      ))}
                    </div>
                  )}

                  {q4Brief && (
                    <div className="space-y-1">
                      <p className="font-medium text-[var(--cv-text)]">{q4Brief.coreConcept}</p>
                      {q4Brief.artDirection?.palette && q4Brief.artDirection.palette.length > 0 && (
                        <div className="flex flex-wrap gap-1">
                          {q4Brief.artDirection.palette.map((p, idx) => (
                            <span
                              key={`${p.role}-${idx}`}
                              className="inline-flex items-center gap-1 rounded bg-[var(--cv-card)] px-1.5 py-0.5 font-mono text-[9px] text-[var(--cv-text-secondary)]"
                            >
                              <span className="h-2.5 w-2.5 rounded-full border border-black/20" style={{ backgroundColor: p.hex }} />
                              {p.role}
                            </span>
                          ))}
                        </div>
                      )}
                      {q4Brief.assetPlan && q4Brief.assetPlan.items.length > 0 && (
                        <div className="flex flex-wrap gap-1">
                          {q4Brief.assetPlan.items.map((it) => (
                            <span
                              key={it.id}
                              className="rounded bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px] text-[var(--cv-text-muted)]"
                            >
                              {it.name} · {it.category}
                            </span>
                          ))}
                        </div>
                      )}
                    </div>
                  )}

                  {q4Styleframes.length > 0 && (
                    <div className="grid grid-cols-1 gap-1.5">
                      {q4Styleframes.map((sf) => (
                        <div
                          key={sf.spec.styleframeId}
                          className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-1.5 space-y-1"
                        >
                          <div className="flex items-center justify-between font-mono text-[9px] text-[var(--cv-text-muted)]">
                            <span>
                              {sf.spec.styleframeId} · {sf.spec.sceneId}@{sf.spec.targetTimeSec}s
                            </span>
                            <span>
                              {sf.renderStatus} / {sf.reviewStatus}
                            </span>
                          </div>
                          {sf.assetUrl && sf.renderStatus === 'rendered' && (
                            <img
                              src={sf.assetUrl}
                              alt={sf.spec.visualSubject}
                              className="w-full rounded border border-[var(--cv-border)] object-contain"
                            />
                          )}
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              )}
            </div>
          )}

          {/* 2.6 Collapsible MotionSpec & Injected Skills Inspector */}
          {(aiSpec || aiSkillRefs.length > 0) && (
            <div className="overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)]">
              <button
                type="button"
                onClick={() => setSpecExpanded((v) => !v)}
                className="flex w-full items-center justify-between px-2.5 py-2 text-left transition hover:bg-[var(--cv-hover)]"
              >
                <span className="flex items-center gap-1.5 text-[11px] font-semibold text-[var(--cv-text)]">
                  <Clapperboard className="h-3.5 w-3.5 text-[var(--cv-accent)]" />
                  <span>{t('motion.specTitle')}</span>
                </span>
                <span className="flex items-center gap-1.5 text-[10px] text-[var(--cv-text-muted)]">
                  {aiSpec && (
                    <span className="font-mono">
                      {aiSpec.scenes.length} {t('motion.scenesCount')}
                    </span>
                  )}
                  {specExpanded ? (
                    <ChevronUp className="h-3.5 w-3.5" />
                  ) : (
                    <ChevronDown className="h-3.5 w-3.5" />
                  )}
                </span>
              </button>

              {specExpanded && (
                <div className="space-y-2 border-t border-[var(--cv-border)] px-2.5 py-2 text-[10px]">
                  {aiSpec?.artDirection?.concept && (
                    <p className="leading-relaxed text-[var(--cv-text-secondary)]">
                      {aiSpec.artDirection.concept}
                    </p>
                  )}

                  {aiSpec?.artDirection?.palette &&
                    aiSpec.artDirection.palette.length > 0 && (
                      <div className="flex items-center gap-1.5">
                        <span className="text-[var(--cv-text-muted)]">
                          {t('motion.paletteLabel')}:
                        </span>
                        <div className="flex items-center gap-1">
                          {aiSpec.artDirection.palette.slice(0, 5).map((hex) => (
                            <span
                              key={hex}
                              title={hex}
                              style={{ backgroundColor: hex }}
                              className="h-3.5 w-3.5 rounded-full border border-black/15"
                            />
                          ))}
                        </div>
                      </div>
                    )}

                  {aiSpec && aiSpec.scenes.length > 0 && (
                    <div className="space-y-1">
                      <div className="text-[9px] text-[var(--cv-text-muted)]">
                        {t('motion.clickSceneToRefine')}
                      </div>
                      {aiSpec.scenes.map((sc) => {
                        const isTargeted = targetScene?.id === sc.id
                        return (
                          <button
                            key={sc.id}
                            type="button"
                            onClick={() =>
                              setTargetScene(
                                isTargeted
                                  ? null
                                  : { id: sc.id, start: sc.start, end: sc.end },
                              )
                            }
                            className={`block w-full rounded-lg border px-2 py-1 text-left transition ${
                              isTargeted
                                ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)]'
                                : 'border-[var(--cv-border)] bg-[var(--cv-card)] hover:border-[var(--cv-accent)]'
                            }`}
                          >
                            <div className="flex items-center justify-between gap-1 font-mono text-[9px] text-[var(--cv-text-muted)]">
                              <span className="font-semibold text-[var(--cv-accent-text)]">
                                {sc.id}
                              </span>
                              <span>
                                {sc.start.toFixed(1)}s–{sc.end.toFixed(1)}s
                                {sc.engine ? ` · ${sc.engine}` : ''}
                              </span>
                            </div>
                            <div className="mt-0.5 line-clamp-2 text-[10px] text-[var(--cv-text)]">
                              {sc.purpose || sc.visual}
                            </div>
                          </button>
                        )
                      })}
                    </div>
                  )}

                  {aiSpec && (
                    <Q6DirectorPanel
                      spec={aiSpec}
                      assetManifest={
                        versionHistory.find((v) => v.version === aiVersion)?.assetManifest ?? []
                      }
                      bindingReport={q6BindingReport}
                      canPatch={Boolean(q6ActiveRun && q6ActiveRun.specSha256)}
                      patching={q6Patching}
                      patchError={q6PatchError}
                      verificationState={q6VerificationState}
                      verificationReport={q6VerificationReport}
                      verifying={q6Verifying}
                      onVerifyPatch={async () => {
                        if (!q6ActiveRun || !q6ActiveRun.specSha256) return
                        setQ6Verifying(true)
                        setQ6PatchError(null)
                        const startedAt = performance.now()
                        try {
                          if (!q6PlayerProbeRef.current) {
                            throw new Error(
                              locale === 'zh'
                                ? '沙盒预览尚未就绪，无法采集真实运行时探针证据'
                                : 'Sandbox preview not ready; cannot collect real runtime probe evidence',
                            )
                          }
                          const beforeCapture = q6BeforeProbeRef.current
                          if (
                            !beforeCapture ||
                            beforeCapture.times.length < 3 ||
                            beforeCapture.probes.length !== beforeCapture.times.length
                          ) {
                            throw new Error(
                              locale === 'zh'
                                ? '缺少完整的修改前多时间点探针证据（需至少 3 个生命周期锚点），拒绝虚假验证通过'
                                : 'Missing complete pre-patch multi-timestamp probe evidence (at least 3 lifecycle anchors required)',
                            )
                          }
                          const runSessionId = beforeCapture.runSessionId || q6ActiveRun.runId
                          const afterProbes: RuntimeProbeResult[] = []
                          const jsErrors: string[] = []
                          let blankFrameCount = 0
                          for (const sampleTimeSec of beforeCapture.times) {
                            const ev = await q6PlayerProbeRef.current.probeAt(
                              sampleTimeSec,
                              runSessionId,
                            )
                            afterProbes.push(ev.probe)
                            if (ev.jsErrors?.length) {
                              jsErrors.push(...ev.jsErrors)
                            }
                            blankFrameCount += ev.blankFrameCount || 0
                          }
                          const verifyPayload = buildMotionPatchVerifyRequest({
                            revisionId: q6ActiveRun.revisionId,
                            htmlSha256: q6ActiveRun.htmlSha256,
                            specSha256: q6ActiveRun.specSha256,
                            runSessionId,
                            jsErrors,
                            blankFrameCount,
                            beforeProbes: beforeCapture.probes,
                            afterProbes,
                          })
                          const vRes = await verifyMotionPatchRunApi(
                            q6ActiveRun.runId,
                            verifyPayload,
                          )
                          const elapsedMs = Math.round(performance.now() - startedAt)
                          setQ6VerificationState(vRes.verificationState)
                          setQ6VerificationReport({
                            technicalExecutionPassed: vRes.technicalExecutionPassed,
                            visualSafetyPassed: vRes.visualSafetyPassed,
                            visualEffectObserved: vRes.visualEffectObserved,
                            visualEffectNote: vRes.visualEffectNote,
                            distinctTimestampsVerified:
                              vRes.distinctTimestampsVerified ?? afterProbes.length,
                            elapsedMs,
                            conflictDetails: vRes.conflictDetails,
                          })
                          if (vRes.objectBindingReport) {
                            setQ6BindingReport(vRes.objectBindingReport)
                          }
                          if (vRes.rolledBack && vRes.html) {
                            q6BeforeProbeRef.current = null
                            const synced = syncServerUndo(
                              { history: versionHistory, activeVersion: aiVersion },
                              {
                                targetRevisionId: vRes.revisionId,
                                dropCandidateRevisionId:
                                  vRes.candidateRevisionId || q6ActiveRun.revisionId,
                                html: vRes.html,
                                spec: vRes.spec ?? undefined,
                                assetManifest: vRes.assetManifest,
                                model: aiModelUsed,
                              },
                            )
                            setAiHtml(synced.restored.html)
                            setAiSpec(synced.restored.spec)
                            setAiVersion(synced.restored.version)
                            setAiModelUsed(synced.restored.model)
                            setVersionHistory(synced.state.history)
                            setQ6ActiveRun({
                              runId: q6ActiveRun.runId,
                              revisionId: vRes.revisionId,
                              htmlSha256: vRes.htmlSha256 || q6ActiveRun.htmlSha256,
                              specSha256: vRes.specSha256 || q6ActiveRun.specSha256,
                            })
                            setQ6PatchError(
                              (vRes.reasons && vRes.reasons.join('; ')) ||
                                'Runtime verification failed; rolled back',
                            )
                          } else if (vRes.verified && aiHtml) {
                            q6BeforeProbeRef.current = null
                            try {
                              localStorage.setItem(
                                'canvloom.motion.lastSavedWork',
                                JSON.stringify({
                                  html: aiHtml,
                                  spec: aiSpec,
                                  durationSec: scene.durationSec,
                                  aspectRatio: scene.aspectRatio,
                                  savedAt: Date.now(),
                                }),
                              )
                            } catch {
                              // ignore storage quota
                            }
                          }
                        } catch (err) {
                          setQ6PatchError(
                            err instanceof Error ? err.message : 'Patch verification failed',
                          )
                        } finally {
                          setQ6Verifying(false)
                        }
                      }}
                      onRejectPatch={async () => {
                        if (!q6ActiveRun || !q6ActiveRun.specSha256) return
                        setQ6Verifying(true)
                        setQ6PatchError(null)
                        try {
                          const vRes = await verifyMotionPatchRunApi(q6ActiveRun.runId, {
                            revisionId: q6ActiveRun.revisionId,
                            htmlSha256: q6ActiveRun.htmlSha256,
                            specSha256: q6ActiveRun.specSha256,
                            action: 'reject',
                          })
                          q6BeforeProbeRef.current = null
                          setQ6VerificationState(null)
                          if (vRes.objectBindingReport) {
                            setQ6BindingReport(vRes.objectBindingReport)
                          }
                          if (vRes.html) {
                            const synced = syncServerUndo(
                              { history: versionHistory, activeVersion: aiVersion },
                              {
                                targetRevisionId: vRes.revisionId,
                                dropCandidateRevisionId:
                                  vRes.candidateRevisionId || q6ActiveRun.revisionId,
                                html: vRes.html,
                                spec: vRes.spec ?? undefined,
                                assetManifest: vRes.assetManifest,
                                model: aiModelUsed,
                              },
                            )
                            setAiHtml(synced.restored.html)
                            setAiSpec(synced.restored.spec)
                            setAiVersion(synced.restored.version)
                            setAiModelUsed(synced.restored.model)
                            setVersionHistory(synced.state.history)
                          }
                          setQ6ActiveRun({
                            runId: q6ActiveRun.runId,
                            revisionId: vRes.revisionId,
                            htmlSha256: vRes.htmlSha256 || q6ActiveRun.htmlSha256,
                            specSha256: vRes.specSha256 || q6ActiveRun.specSha256,
                          })
                        } catch (err) {
                          setQ6PatchError(
                            err instanceof Error ? err.message : 'Reject rollback failed',
                          )
                        } finally {
                          setQ6Verifying(false)
                        }
                      }}
                      canUndo={versionHistory.length > 1}
                      comparingBefore={q6ComparingBefore}
                      onToggleCompareBefore={setQ6ComparingBefore}
                      selectedObjectId={q6SelectedObjectId}
                      onSelectObject={(obj: MotionSceneObject | null, seekSec?: number) => {
                        setQ6SelectedObjectId(obj?.id ?? null)
                        setQ6PatchError(null)
                        if (typeof seekSec === 'number') {
                          setQ6ExternalSeekSec(seekSec)
                        }
                      }}
                      onApplyPatchOps={async (targetObjectId: string, ops: MotionPatchOp[]) => {
                        if (!q6ActiveRun) return
                        setQ6Patching(true)
                        setQ6PatchError(null)
                        try {
                          // Capture real before-patch sandbox probes across >=3 anchors within target object's lifecycle
                          const dur = Math.max(1.0, Number(scene.durationSec) || 8.0)
                          let tStart = 0
                          let tEnd = dur
                          if (aiSpec?.scenes) {
                            for (const sc of aiSpec.scenes) {
                              const found = sc.objects?.find((o) => o.id === targetObjectId)
                              if (found) {
                                if (found.lifecycle && found.lifecycle.length === 2 && found.lifecycle[1] > found.lifecycle[0]) {
                                  tStart = Math.max(0, Math.min(dur, found.lifecycle[0]))
                                  tEnd = Math.max(tStart, Math.min(dur, found.lifecycle[1]))
                                } else if (
                                  typeof sc.start === 'number' &&
                                  typeof sc.end === 'number' &&
                                  sc.end > sc.start
                                ) {
                                  tStart = Math.max(0, Math.min(dur, sc.start))
                                  tEnd = Math.max(tStart, Math.min(dur, sc.end))
                                }
                                break
                              }
                            }
                          }
                          const span = Math.max(0.4, tEnd - tStart)
                          const rawTimes = [
                            tStart + span * 0.25,
                            tStart + span * 0.55,
                            tStart + span * 0.85,
                          ].map((t) => Number(Math.max(0, Math.min(dur - 0.05, t)).toFixed(2)))
                          // Ensure 3 distinct anchors (>= 0.16s apart)
                          const probeTimes: number[] = []
                          for (const rt of rawTimes) {
                            if (probeTimes.every((ex) => Math.abs(ex - rt) >= 0.16)) {
                              probeTimes.push(rt)
                            }
                          }
                          if (probeTimes.length < 3) {
                            const fallback = [0.25, 0.5, 0.8].map((r) =>
                              Number((dur * r).toFixed(2)),
                            )
                            for (const ft of fallback) {
                              if (
                                probeTimes.length < 3 &&
                                probeTimes.every((ex) => Math.abs(ex - ft) >= 0.16)
                              ) {
                                probeTimes.push(ft)
                              }
                            }
                          }
                          probeTimes.sort((a, b) => a - b)

                          q6BeforeProbeRef.current = null
                          setQ6VerificationReport(null)
                          if (q6PlayerProbeRef.current && probeTimes.length >= 3) {
                            try {
                              const beforeProbes: RuntimeProbeResult[] = []
                              for (const pt of probeTimes) {
                                const beforeEv = await q6PlayerProbeRef.current.probeAt(
                                  pt,
                                  q6ActiveRun.runId,
                                )
                                beforeProbes.push(beforeEv.probe)
                              }
                              q6BeforeProbeRef.current = {
                                targetObjectId,
                                times: probeTimes,
                                probes: beforeProbes,
                                runSessionId: q6ActiveRun.runId,
                              }
                            } catch {
                              q6BeforeProbeRef.current = null
                            }
                          }
                          const pRes = await patchMotionRunApi(q6ActiveRun.runId, {
                            baseRevisionId: q6ActiveRun.revisionId,
                            baseHtmlSha256: q6ActiveRun.htmlSha256,
                            baseSpecSha256: q6ActiveRun.specSha256 || '',
                            source: 'user_direct',
                            targetObjectIds: [targetObjectId],
                            ops,
                            idempotencyKey: `ui-patch-${Date.now()}`,
                          })
                          if (!pRes.applied || !pRes.html) {
                            setQ6PatchError(
                              pRes.error || pRes.fallbackReason || 'Local patch rejected',
                            )
                            return
                          }
                          setAiHtml(pRes.html)
                          if (pRes.spec) setAiSpec(pRes.spec)
                          if (pRes.objectBindingReport) {
                            setQ6BindingReport(pRes.objectBindingReport)
                          }
                          setQ6VerificationState(
                            pRes.verificationState || 'pending_runtime_verification',
                          )
                          if (pRes.revisionId && pRes.htmlSha256) {
                            setQ6ActiveRun({
                              runId: q6ActiveRun.runId,
                              revisionId: pRes.revisionId,
                              htmlSha256: pRes.htmlSha256,
                              specSha256: pRes.specSha256,
                            })
                          }
                          const patched = appendEditedVersion(
                            { history: versionHistory, activeVersion: aiVersion },
                            {
                              baseVersion: aiVersion,
                              baseRevisionId: q6ActiveRun.revisionId,
                              revisionId: pRes.revisionId,
                              labelSuffix: `patch:${targetObjectId}`,
                              html: pRes.html!,
                              spec: pRes.spec ?? aiSpec,
                              model: aiModelUsed,
                              assetManifestOverride: pRes.assetManifest,
                            },
                          )
                          setAiVersion(patched.entry.version)
                          setVersionHistory(patched.state.history)
                        } catch (err) {
                          setQ6PatchError(
                            err instanceof Error ? err.message : 'Local patch failed',
                          )
                        } finally {
                          setQ6Patching(false)
                        }
                      }}
                      onUndo={() => {
                        const applyLocalUndo = () => {
                          const undone = undoLatestVersion({
                            history: versionHistory,
                            activeVersion: aiVersion,
                          })
                          if (undone.restored) {
                            setAiHtml(undone.restored.html)
                            setAiSpec(undone.restored.spec)
                            setAiVersion(undone.restored.version)
                            setAiModelUsed(undone.restored.model)
                          }
                          setVersionHistory(undone.state.history)
                        }
                        if (q6ActiveRun) {
                          void rollbackMotionRunApi(q6ActiveRun.runId, { action: 'undo' })
                            .then((rb) => {
                              if (rb.objectBindingReport) {
                                setQ6BindingReport(rb.objectBindingReport)
                              }
                              setQ6ActiveRun({
                                runId: q6ActiveRun.runId,
                                revisionId: rb.revisionId,
                                htmlSha256: rb.htmlSha256,
                                specSha256: rb.specSha256,
                              })
                              setQ6VerificationState(null)
                              const synced = syncServerUndo(
                                { history: versionHistory, activeVersion: aiVersion },
                                {
                                  targetRevisionId: rb.revisionId,
                                  html: rb.html,
                                  spec: rb.spec ?? undefined,
                                  assetManifest: rb.assetManifest,
                                  model: aiModelUsed,
                                },
                              )
                              setAiHtml(synced.restored.html)
                              setAiSpec(synced.restored.spec)
                              setAiVersion(synced.restored.version)
                              setAiModelUsed(synced.restored.model)
                              setVersionHistory(synced.state.history)
                            })
                            .catch(() => {
                              // P0-09: Explicitly decouple server run before local-only fallback
                              // so local version never diverges from an attached server runId.
                              setQ6ActiveRun(null)
                              setQ6VerificationState(null)
                              applyLocalUndo()
                            })
                        } else if (versionHistory.length > 1) {
                          applyLocalUndo()
                        }
                      }}
                      onReplanWithNarrativeOverride={(ov) => {
                        setQ6PendingNarrativeOverride(ov)
                        setEnableNarrativeDirector(true)
                        void handleGenerate()
                      }}
                      onFallbackFullRefine={(label) => {
                        setRefineInput(
                          locale === 'zh'
                            ? `请微调对象「${label}」：`
                            : `Please refine object "${label}": `,
                        )
                      }}
                    />
                  )}

                  {aiSkillRefs.length > 0 && (
                    <div className="space-y-1">
                      <span className="text-[var(--cv-text-muted)]">
                        {t('motion.skillsUsed')}
                      </span>
                      <div className="flex flex-wrap gap-1">
                        {aiSkillRefs.map((ref) => (
                          <span
                            key={ref}
                            className="rounded-md bg-[var(--cv-accent-soft)] px-1.5 py-0.5 font-mono text-[9px] font-medium text-[var(--cv-accent-text)]"
                          >
                            {ref}
                          </span>
                        ))}
                      </div>
                    </div>
                  )}

                  {(aiResources.styleProfileId ||
                    aiResources.recipeId ||
                    aiResources.knowledgeRefs.length > 0 ||
                    aiResources.caseRefs.length > 0 ||
                    aiResources.primitiveRefs.length > 0) && (
                    <div className="space-y-1">
                      <span className="text-[var(--cv-text-muted)]">
                        {t('motion.resourcesUsed')}
                      </span>
                      <div className="flex flex-wrap gap-1">
                        {aiResources.styleProfileId && (
                          <span className="rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-card)] px-1.5 py-0.5 font-mono text-[9px] text-[var(--cv-text)]">
                            profile:{aiResources.styleProfileId}
                          </span>
                        )}
                        {aiResources.recipeId && (
                          <span className="rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-1.5 py-0.5 font-mono text-[9px] text-[var(--cv-accent-text)]">
                            recipe:{aiResources.recipeId}
                          </span>
                        )}
                        {aiResources.knowledgeRefs.map((ref) => (
                          <span
                            key={ref}
                            className="rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 font-mono text-[9px] text-[var(--cv-text-secondary)]"
                          >
                            {ref}
                          </span>
                        ))}
                        {aiResources.caseRefs.map((ref) => (
                          <span
                            key={ref}
                            className="rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 font-mono text-[9px] text-[var(--cv-text-secondary)]"
                          >
                            {ref}
                          </span>
                        ))}
                        {aiResources.primitiveRefs.map((ref) => (
                          <span
                            key={ref}
                            className="rounded-md bg-[var(--cv-hover)] px-1.5 py-0.5 font-mono text-[9px] text-[var(--cv-text)]"
                          >
                            {ref}()
                          </span>
                        ))}
                      </div>
                    </div>
                  )}

                  {aiStages.length > 0 && (
                    <div className="flex flex-wrap items-center gap-1.5 border-t border-[var(--cv-border)] pt-1.5 font-mono text-[9px] text-[var(--cv-text-muted)]">
                      {aiStages.map((st, idx) => (
                        <span key={`${st.stage}-${idx}`}>
                          {st.stage} {(st.durationMs / 1000).toFixed(1)}s
                          {idx < aiStages.length - 1 ? ' →' : ''}
                        </span>
                      ))}
                    </div>
                  )}
                </div>
              )}
            </div>
          )}

          {/* 2.7 Collapsible M5 Structured VLM Audit Scorecard */}
          {lastAudit && (
            <div className="overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)]">
              <button
                type="button"
                onClick={() => setAuditExpanded((v) => !v)}
                className="flex w-full items-center justify-between px-2.5 py-2 text-left transition hover:bg-[var(--cv-hover)]"
              >
                <span className="flex items-center gap-1.5 text-[11px] font-semibold text-[var(--cv-text)]">
                  {lastAudit.passed ? (
                    <ShieldCheck className="h-3.5 w-3.5 text-emerald-500" />
                  ) : (
                    <ShieldAlert className="h-3.5 w-3.5 text-amber-500" />
                  )}
                  <span>{t('motion.auditScoreCard')}</span>
                </span>
                <span className="flex items-center gap-1.5 text-[10px]">
                  {typeof lastAudit.score === 'number' && (
                    <span
                      className={`rounded px-1.5 py-0.5 font-mono font-semibold ${
                        lastAudit.passed
                          ? 'bg-emerald-500/15 text-emerald-600'
                          : 'bg-amber-500/15 text-amber-600'
                      }`}
                    >
                      {lastAudit.score.toFixed(1)}
                    </span>
                  )}
                  {auditExpanded ? (
                    <ChevronUp className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
                  ) : (
                    <ChevronDown className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
                  )}
                </span>
              </button>

              {auditExpanded && (
                <div className="space-y-2 border-t border-[var(--cv-border)] px-2.5 py-2 text-[10px]">
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-[var(--cv-text-secondary)]">
                      {lastAudit.summary}
                    </span>
                    <span
                      className={`shrink-0 rounded px-1.5 py-0.5 font-mono text-[9px] font-medium ${
                        lastAudit.technicalPass !== false
                          ? 'bg-emerald-500/10 text-emerald-600'
                          : 'bg-rose-500/15 text-rose-500'
                      }`}
                    >
                      {lastAudit.technicalPass !== false
                        ? t('motion.auditTechPass')
                        : t('motion.auditTechFail')}
                    </span>
                  </div>

                  {lastAudit.dimensions && (
                    <div className="grid grid-cols-2 gap-x-2.5 gap-y-1">
                      {(
                        [
                          ['visual', t('motion.dimVisual'), lastAudit.dimensions.visual],
                          ['motion', t('motion.dimMotion'), lastAudit.dimensions.motion],
                          ['rhythm', t('motion.dimRhythm'), lastAudit.dimensions.rhythm],
                          ['creativity', t('motion.dimCreativity'), lastAudit.dimensions.creativity],
                          ['intent', t('motion.dimIntent'), lastAudit.dimensions.intent],
                          ['layout', t('motion.dimLayout'), lastAudit.dimensions.layout],
                          ['technical', t('motion.dimTechnical'), lastAudit.dimensions.technical],
                        ] as const
                      ).map(([key, label, val]) => (
                        <div key={key} className="space-y-0.5">
                          <div className="flex items-center justify-between text-[9px]">
                            <span className="text-[var(--cv-text-muted)]">
                              {label}
                            </span>
                            <span className="font-mono text-[var(--cv-text)]">
                              {Math.round(val)}
                            </span>
                          </div>
                          <div className="h-1 w-full overflow-hidden rounded-full bg-[var(--cv-card)]">
                            <div
                              style={{ width: `${Math.max(0, Math.min(100, val))}%` }}
                              className={`h-full rounded-full ${
                                val >= 85
                                  ? 'bg-emerald-500'
                                  : val >= 65
                                    ? 'bg-amber-500'
                                    : 'bg-rose-500'
                              }`}
                            />
                          </div>
                        </div>
                      ))}
                    </div>
                  )}

                  {lastAudit.structuredIssues &&
                    lastAudit.structuredIssues.length > 0 && (
                      <div className="space-y-1">
                        {lastAudit.structuredIssues.slice(0, 4).map((iss) => (
                          <div
                            key={iss.id}
                            className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 py-1"
                          >
                            <div className="flex items-center justify-between gap-1 font-mono text-[9px]">
                              <span
                                className={
                                  iss.severity === 'critical'
                                    ? 'font-semibold text-rose-500'
                                    : iss.severity === 'major'
                                      ? 'font-semibold text-amber-600'
                                      : 'text-[var(--cv-text-muted)]'
                                }
                              >
                                {iss.severity.toUpperCase()} · {iss.sceneId || 'global'}
                              </span>
                              {iss.timeRange && iss.timeRange[1] > 0 && (
                                <span className="text-[var(--cv-text-muted)]">
                                  {iss.timeRange[0].toFixed(1)}s–{iss.timeRange[1].toFixed(1)}s
                                </span>
                              )}
                            </div>
                            <p className="mt-0.5 text-[10px] text-[var(--cv-text)]">
                              {iss.evidence}
                            </p>
                          </div>
                        ))}
                      </div>
                    )}

                  {lastAudit.reviewLimitations &&
                    lastAudit.reviewLimitations.length > 0 && (
                      <p className="border-t border-[var(--cv-border)] pt-1 text-[9px] text-[var(--cv-text-muted)]">
                        {lastAudit.reviewLimitations[0]}
                      </p>
                    )}
                </div>
              )}
            </div>
          )}

          {/* 3. Conversational Iterative Refine + Version History Rollback */}
          <div className="space-y-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5">
            <div className="flex items-center justify-between">
              <span className="text-[11px] font-semibold text-[var(--cv-text)]">
                {t('motion.refineTitle')}
              </span>
              {aiModelUsed && (
                <span className="max-w-[140px] truncate font-mono text-[9px] text-[var(--cv-text-muted)]">
                  {aiModelUsed}
                </span>
              )}
            </div>
            {versionHistory.length > 1 && (
              <div className="flex flex-wrap items-center gap-1">
                <span className="text-[9px] text-[var(--cv-text-muted)]">
                  {t('motion.versionHistory')}:
                </span>
                {versionHistory.map((item) => {
                  const isCurrent = aiVersion === item.version
                  return (
                    <button
                      key={item.version}
                      type="button"
                      onClick={() => {
                        setAiHtml(item.html)
                        setAiSpec(item.spec)
                        setAiVersion(item.version)
                        setAiModelUsed(item.model)
                      }}
                      className={`rounded-md border px-1.5 py-0.5 font-mono text-[9px] transition ${
                        isCurrent
                          ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] font-semibold text-[var(--cv-accent-text)]'
                          : 'border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                      }`}
                    >
                      {item.label}
                    </button>
                  )
                })}
              </div>
            )}
            {targetScene && (
              <div className="inline-flex items-center gap-1.5 rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-2 py-0.5 font-mono text-[10px] text-[var(--cv-accent-text)]">
                <span>
                  {t('motion.targetScenePrefix')} {targetScene.id} (
                  {targetScene.start.toFixed(1)}s–{targetScene.end.toFixed(1)}s)
                </span>
                <button
                  type="button"
                  onClick={() => setTargetScene(null)}
                  className="hover:opacity-75"
                >
                  <X className="h-3 w-3" />
                </button>
              </div>
            )}
            <div className="flex items-center gap-1.5">
              <input
                type="text"
                value={refineInput}
                onChange={(e) => setRefineInput(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault()
                    void handleRefine()
                  }
                }}
                placeholder={t('motion.refinePlaceholder')}
                className="h-8 min-w-0 flex-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 text-[11px] text-[var(--cv-text)] placeholder:text-[var(--cv-text-muted)] outline-none focus:border-[var(--cv-accent)]"
              />
              <button
                type="button"
                disabled={refining || !refineInput.trim()}
                onClick={() => void handleRefine()}
                className="inline-flex h-8 shrink-0 items-center gap-1 rounded-lg bg-[var(--cv-accent)] px-2.5 text-[11px] font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)] disabled:opacity-50"
              >
                {refining ? (
                  <Loader2 className="h-3 w-3 animate-spin" />
                ) : (
                  <Send className="h-3 w-3" />
                )}
                <span>
                  {refining ? t('motion.refining') : t('motion.refineBtn')}
                </span>
              </button>
            </div>
          </div>

          {/* End of Q4/Q5/Q6-Director/Audit/Refine advanced blocks */}
            </div>

          {/* Optional Q6 Narrative Director & MotionSpec 2.0 Experimental Switches */}
          <details
            data-testid="q6-experimental-panel"
            className="rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-[10px]"
          >
            <summary className="cursor-pointer select-none font-medium text-[var(--cv-text-secondary)]">
              {locale === 'zh'
                ? '叙事与对象控制（默认关闭）'
                : 'Narrative & Object Control (Off by default)'}
            </summary>
            <div className="mt-1.5 space-y-1 text-[var(--cv-text-muted)]">
              <div className="text-[9px] text-[var(--cv-text-muted)]">
                {locale === 'zh'
                  ? '调整镜头顺序、对象动作和内容层级'
                  : 'Adjust shot order, object motion, and content hierarchy'}
              </div>
              <label className="flex cursor-pointer items-center justify-between gap-2">
                <span>{locale === 'zh' ? '智能叙事导演' : 'Narrative Director'}</span>
                <input
                  type="checkbox"
                  data-testid="q6-narrative-toggle"
                  checked={enableNarrativeDirector}
                  onChange={(e) => setEnableNarrativeDirector(e.target.checked)}
                  className="h-3.5 w-3.5 accent-[var(--cv-accent)]"
                />
              </label>
              <label className="flex cursor-pointer items-center justify-between gap-2">
                <span>{locale === 'zh' ? '对象结构绑定' : 'Object Binding'}</span>
                <input
                  type="checkbox"
                  data-testid="q6-specv2-toggle"
                  checked={enableMotionSpecV2}
                  onChange={(e) => setEnableMotionSpecV2(e.target.checked)}
                  className="h-3.5 w-3.5 accent-[var(--cv-accent)]"
                />
              </label>
              <label className="flex cursor-pointer items-center justify-between gap-2">
                <span>{locale === 'zh' ? '对象局部编辑' : 'Local Patch Edit'}</span>
                <input
                  type="checkbox"
                  data-testid="q6-patch-toggle"
                  checked={enableLocalPatchEdit}
                  onChange={(e) => setEnableLocalPatchEdit(e.target.checked)}
                  className="h-3.5 w-3.5 accent-[var(--cv-accent)]"
                />
              </label>
              <label className="flex cursor-pointer items-center justify-between gap-2">
                <span>{locale === 'zh' ? '按需审片复核' : 'On-Demand Review'}</span>
                <input
                  type="checkbox"
                  data-testid="q6-ql2-toggle"
                  checked={enableQualityLoopV2}
                  onChange={(e) => setEnableQualityLoopV2(e.target.checked)}
                  className="h-3.5 w-3.5 accent-[var(--cv-accent)]"
                />
              </label>
            </div>
          </details>

          {/* Progressive Q7 Multimodal & Optional 3D Switches + Blender Extension Management (all OFF by default -> Static Compatibility) */}
          <details
            data-testid="q7-experimental-panel"
            open={q7PanelOpen}
            onToggle={(e) => {
              const isOpen = (e.currentTarget as HTMLDetailsElement).open
              setQ7PanelOpen(isOpen)
              if (!isOpen) revokeImageAuth()
            }}
            className="rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-[10px]"
          >
            <summary className="cursor-pointer select-none font-medium text-[var(--cv-text-secondary)]">
              {locale === 'zh'
                ? '高级制作（默认关闭）'
                : 'Advanced Production (Off by default)'}
            </summary>
            <div className="mt-1.5 space-y-1.5 text-[var(--cv-text-muted)]">
              <div className="text-[9px] text-[var(--cv-text-muted)]">
                {locale === 'zh'
                  ? '使用局部修改、版本管理和扩展工具；默认保持标准二维动效体验。'
                  : 'Use local edits, version management, and extensions while keeping standard 2D motion by default.'}
              </div>
              <div
                data-testid="q7-auth-boundary-notice"
                className="rounded-lg border border-amber-500/30 bg-amber-500/10 px-2 py-1 text-[9px] leading-relaxed text-[var(--cv-text-secondary)]"
              >
                {locale === 'zh'
                  ? '安全与费用边界：复用本地已有图片资产不产生生图费用；仅在你显式勾选下方「本次任务显式授权付费图像生成」时，后端才允许调用图像模型，且切换入口/关闭能力/完成后自动失效。'
                  : 'Safety & cost boundary: reusing local image assets incurs zero image-gen calls; backend invokes an image model only when you explicitly check "Explicitly authorize paid image gen (this run)", auto-revoked on entry switch, disable, or completion.'}
              </div>
              <input
                ref={q7StyleframeFileRef}
                type="file"
                accept="image/png,image/jpeg"
                className="hidden"
                onChange={(e) => {
                  void handleUploadQ7Image(e.target.files?.[0], 'styleframe')
                  e.target.value = ''
                }}
              />
              <input
                ref={q7ProdAssetFileRef}
                type="file"
                accept="image/png,image/jpeg,image/webp"
                className="hidden"
                onChange={(e) => {
                  void handleUploadQ7Image(e.target.files?.[0], 'production')
                  e.target.value = ''
                }}
              />
              <label className="flex cursor-pointer items-center justify-between gap-2">
                <span>
                  {locale === 'zh'
                    ? '原生视觉样稿引导'
                    : 'Native Styleframe Guide'}
                </span>
                <input
                  type="checkbox"
                  data-testid="q7-styleframe-toggle"
                  checked={enableNativeStyleframe}
                  onChange={(e) => {
                    setEnableNativeStyleframe(e.target.checked)
                    revokeImageAuth()
                  }}
                  className="h-3.5 w-3.5 accent-[var(--cv-accent)]"
                />
              </label>

              {enableNativeStyleframe && (
                <div className="space-y-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-2">
                  <div className="flex items-center justify-between gap-1">
                    <span className="text-[9px] font-medium text-[var(--cv-text-secondary)]">
                      {t('motion.q7StyleframeAssetLabel')}
                    </span>
                    <button
                      type="button"
                      data-testid="q7-styleframe-upload-btn"
                      disabled={uploadingQ7Asset}
                      onClick={() => q7StyleframeFileRef.current?.click()}
                      className="rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-0.5 text-[9px] text-[var(--cv-accent-text)] hover:border-[var(--cv-accent)] disabled:opacity-50"
                    >
                      {t('motion.q7UploadStyleframeBtn')}
                    </button>
                  </div>
                  <select
                    data-testid="q7-styleframe-asset-select"
                    value={selectedStyleframeAssetId}
                    onChange={(e) => {
                      setSelectedStyleframeAssetId(e.target.value)
                      revokeImageAuth()
                    }}
                    className="h-7 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 font-mono text-[9px] text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                  >
                    <option value="">{t('motion.q7StyleframeAssetNone')}</option>
                    {verifiedStyleframeAssets.map((a) => (
                      <option key={a.id} value={a.id}>
                        {a.id} ({a.mimeType} · reference_only)
                      </option>
                    ))}
                  </select>
                  {verifiedStyleframeAssets.length === 0 && (
                    <div className="text-[9px] text-[var(--cv-text-muted)]">
                      {t('motion.q7NoVerifiedStyleframes')}
                    </div>
                  )}
                </div>
              )}

              <label className="flex cursor-pointer items-center justify-between gap-2">
                <span>
                  {locale === 'zh'
                    ? '多模态生产素材融合'
                    : 'Multimodal Production Assets'}
                </span>
                <input
                  type="checkbox"
                  data-testid="q7-assets-toggle"
                  checked={enableMultimodalAssets}
                  onChange={(e) => {
                    setEnableMultimodalAssets(e.target.checked)
                    revokeImageAuth()
                  }}
                  className="h-3.5 w-3.5 accent-[var(--cv-accent)]"
                />
              </label>

              {enableMultimodalAssets && (
                <div
                  data-testid="q7-production-assets-list"
                  className="space-y-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-2"
                >
                  <div className="flex items-center justify-between gap-1">
                    <span className="text-[9px] font-medium text-[var(--cv-text-secondary)]">
                      {t('motion.q7ProductionAssetsLabel')}
                    </span>
                    <button
                      type="button"
                      data-testid="q7-prod-asset-upload-btn"
                      disabled={uploadingQ7Asset}
                      onClick={() => q7ProdAssetFileRef.current?.click()}
                      className="rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-0.5 text-[9px] text-[var(--cv-accent-text)] hover:border-[var(--cv-accent)] disabled:opacity-50"
                    >
                      {t('motion.q7UploadImageBtn')}
                    </button>
                  </div>
                  {eligibleProductionAssets.length === 0 ? (
                    <div className="text-[9px] text-[var(--cv-text-muted)]">
                      {t('motion.q7NoImageAssets')}
                    </div>
                  ) : (
                    <div className="max-h-28 space-y-1 overflow-y-auto">
                      {eligibleProductionAssets.map((a) => {
                        const checked = selectedProductionAssetIds.includes(a.id)
                        return (
                          <label
                            key={a.id}
                            className="flex cursor-pointer items-center justify-between gap-1.5 rounded bg-[var(--cv-well)] px-1.5 py-1 text-[9px]"
                          >
                            <span className="flex min-w-0 items-center gap-1.5">
                              <img
                                src={a.url}
                                alt={a.id}
                                className="h-5 w-7 shrink-0 rounded object-cover"
                              />
                              <span className="truncate font-mono text-[var(--cv-text)]">
                                {a.id}
                              </span>
                            </span>
                            <input
                              type="checkbox"
                              data-testid={`q7-prod-asset-${a.id}`}
                              checked={checked}
                              onChange={(e) => {
                                revokeImageAuth()
                                if (e.target.checked) {
                                  setSelectedProductionAssetIds((prev) =>
                                    prev.includes(a.id) ? prev : [...prev, a.id],
                                  )
                                } else {
                                  setSelectedProductionAssetIds((prev) =>
                                    prev.filter((id) => id !== a.id),
                                  )
                                }
                              }}
                              className="h-3.5 w-3.5 shrink-0 accent-[var(--cv-accent)]"
                            />
                          </label>
                        )
                      })}
                    </div>
                  )}
                </div>
              )}

              {(enableNativeStyleframe || enableMultimodalAssets) && (
                <div
                  data-testid="q7-image-auth-box"
                  className="space-y-1.5 rounded-lg border border-amber-500/30 bg-amber-500/5 p-2"
                >
                  {motionMode === 'fast' ? (
                    <div
                      data-testid="q7-image-fast-cap-notice"
                      className="text-[9px] text-amber-500"
                    >
                      {t('motion.q7ImageFastCapHint')}
                    </div>
                  ) : (
                    <>
                      <label className="flex cursor-pointer items-center justify-between gap-2 text-[var(--cv-text)]">
                        <span className="font-medium">
                          {t('motion.q7AuthorizeImageGenToggle')}
                        </span>
                        <input
                          type="checkbox"
                          data-testid="q7-authorize-image-gen-toggle"
                          checked={authorizeImageGeneration}
                          disabled={!hasImageRouteConfigured}
                          onChange={(e) => setAuthorizeImageGeneration(e.target.checked)}
                          className="h-3.5 w-3.5 accent-[var(--cv-accent)] disabled:opacity-40"
                        />
                      </label>

                      <div className="space-y-1 border-t border-[var(--cv-border)] pt-1">
                        <div className="flex items-center justify-between gap-2">
                          <span className="text-[9px] text-[var(--cv-text-secondary)]">
                            {t('motion.q7ImageRouteLabel')}
                          </span>
                          <select
                            data-testid="q7-image-route-mode-select"
                            value={imageRouteMode}
                            onChange={(e) => {
                              setImageRouteMode(e.target.value as RouteMode)
                              revokeImageAuth()
                            }}
                            className="h-6 rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 font-mono text-[9px] text-[var(--cv-text)]"
                          >
                            <option value="auto">
                              auto ({imageRegisteredModels.length})
                            </option>
                            <option value="manual">
                              manual ({imageCapableProviders.length})
                            </option>
                          </select>
                        </div>

                        {imageRouteMode === 'manual' && imageCapableProviders.length > 0 && (
                          <div className="space-y-1">
                            <div className="grid grid-cols-2 gap-1">
                              <select
                                data-testid="q7-image-provider-select"
                                value={activeImageProvider?.id ?? ''}
                                onChange={(e) => {
                                  setImageProviderId(e.target.value)
                                  setImageChannelId('')
                                  setImageModel('')
                                  revokeImageAuth()
                                }}
                                className="h-6 rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1 font-mono text-[9px] text-[var(--cv-text)]"
                              >
                                {imageCapableProviders.map((p) => (
                                  <option key={p.id} value={p.id}>
                                    {p.name}
                                  </option>
                                ))}
                              </select>
                              <input
                                type="text"
                                data-testid="q7-image-model-input"
                                value={imageModel}
                                onChange={(e) => {
                                  setImageModel(e.target.value)
                                  revokeImageAuth()
                                }}
                                placeholder={locale === 'zh' ? '输入图像模型 ID' : 'Image model ID'}
                                className="h-6 rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 font-mono text-[9px] text-[var(--cv-text)]"
                              />
                            </div>
                            {activeImageChannels.length > 1 && (
                              <select
                                data-testid="q7-image-channel-select"
                                value={activeImageChannel?.id ?? ''}
                                onChange={(e) => {
                                  setImageChannelId(e.target.value)
                                  revokeImageAuth()
                                }}
                                className="h-6 w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 font-mono text-[9px] text-[var(--cv-text)]"
                              >
                                {activeImageChannels.map((ch) => (
                                  <option key={ch.id} value={ch.id}>
                                    {ch.protocolType} ({ch.id.slice(0, 8)})
                                  </option>
                                ))}
                              </select>
                            )}
                          </div>
                        )}

                        {!hasImageRouteConfigured && (
                          <div
                            data-testid="q7-image-no-route-notice"
                            className="text-[9px] text-amber-500"
                          >
                            {t('motion.q7ImageModelNone')}
                          </div>
                        )}
                      </div>

                      {authorizeImageGeneration && (
                        <div className="flex items-center justify-between gap-2">
                          <span className="text-[9px] text-[var(--cv-text-secondary)]">
                            {t('motion.q7MaxImageCallsLabel')}
                          </span>
                          <select
                            data-testid="q7-max-image-calls-select"
                            value={maxImageCalls}
                            onChange={(e) => setMaxImageCalls(Number(e.target.value) || 1)}
                            className="h-6 rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 font-mono text-[9px] text-[var(--cv-text)]"
                          >
                            <option value={1}>1</option>
                            <option value={2}>2</option>
                          </select>
                        </div>
                      )}
                    </>
                  )}
                  <div className="text-[9px] leading-relaxed text-[var(--cv-text-muted)]">
                    {t('motion.q7AuthCostHint')}
                  </div>
                </div>
              )}

              <label className="flex cursor-pointer items-center justify-between gap-2">
                <span>{locale === 'zh' ? '实验性真三维混合动效 (Three.js)' : 'Experimental True 3D Hybrid (Three.js)'}</span>
                <input
                  type="checkbox"
                  data-testid="q7-three-toggle"
                  checked={enableThreeHybrid}
                  onChange={(e) => setEnableThreeHybrid(e.target.checked)}
                  className="h-3.5 w-3.5 accent-[var(--cv-accent)]"
                />
              </label>
              {q7PanelOpen && <BlenderExtensionPanel />}
            </div>
          </details>
          </AdvancedSettingsDrawer>
        </div>

        {/* Desktop Sidebar Drag Resizer */}
        {!isNarrowWorkspace && showSidebarPanel && (
          <div
            role="separator"
            aria-orientation="vertical"
            aria-label={locale === 'zh' ? '调整左侧边栏宽度' : 'Resize left sidebar'}
            data-testid="motion-sidebar-resizer"
            onMouseDown={(e) => {
              e.preventDefault()
              resizingRef.current = true
            }}
            className="absolute inset-y-0 right-0 z-20 w-1 cursor-col-resize bg-transparent transition hover:bg-[var(--cv-accent)]/40"
          />
        )}
      </aside>

      {/* Right: Live 60fps Dot-Grid Stage + Precision Timeline Dock */}
      <MotionPlayer
        html={
          q6ComparingBefore && versionHistory.length > 1
            ? versionHistory[versionHistory.length - 2].html
            : activeHtml
        }
        assetManifest={
          !aiHtml
            ? []
            : q6ComparingBefore && versionHistory.length > 1
              ? (versionHistory[versionHistory.length - 2].assetManifest ?? [])
              : getActiveAssetManifest(versionHistory, aiVersion)
        }
        legacyLogoUrl={logoAsset?.url ?? null}
        durationSec={scene.durationSec}
        externalSeekSec={q6ExternalSeekSec}
        highlightObjectId={q6ComparingBefore ? null : q6SelectedObjectId}
        onRegisterProbeApi={registerQ6ProbeApi}
        leadingSlot={
          !showSidebarPanel ? (
            <button
              type="button"
              data-testid="motion-settings-expand-btn"
              title={t('motion.expandPanel')}
              aria-label={t('motion.expandPanel')}
              onClick={() =>
                isNarrowWorkspace
                  ? setNarrowDrawerOpen(true)
                  : setSidebarCollapsed(false)
              }
              className="inline-flex h-7 shrink-0 items-center justify-center gap-1 whitespace-nowrap rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 text-[11px] font-medium text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
            >
              <PanelLeftOpen className="h-3.5 w-3.5 shrink-0 text-[var(--cv-accent)]" />
              <span className="hidden sm:inline">{t('motion.settingsPanel')}</span>
            </button>
          ) : undefined
        }
        aspectRatio={scene.aspectRatio}
        title={scene.title}
        sourceKind={aiHtml ? 'ai' : 'preset'}
        saveStatusLabel={
          hasUnsavedChanges
            ? locale === 'zh'
              ? '未保存'
              : 'Unsaved'
            : locale === 'zh'
              ? '已同步'
              : 'Synced'
        }
        canUndo={versionHistory.length > 1}
        onUndo={handleUndoVersion}
        presetLabel={
          scene.title ||
          (locale === 'zh' ? activePreset.nameZh : activePreset.nameEn)
        }
        audioAssets={audioAssets}
        selectedAudioId={selectedAudioId}
        onSelectAudioId={setSelectedAudioId}
        exporting={exporting}
        exportProgress={exportProgress}
        exportProfile={exportProfile}
        onChangeExportProfile={setExportProfile}
        exportedResult={exportedResult}
        exportError={exportErr}
        critiquing={critiquing}
        critiqueBanner={critiqueBanner}
        onCancelCritique={() => handleStopQualityLoop('cancel')}
        onAcceptDraft={() => handleStopQualityLoop('accept_draft')}
        onRunCritique={() => {
          if (critiquing) return
          setExportErr(null)
          setCritiqueBanner(null)
          if (!canUseRealAI) {
            setExportErr(
              locale === 'zh'
                ? '请先配置并选择模型后再运行 VLM 审片。'
                : 'Configure and select a model before running VLM Audit.',
            )
            return
          }
          const token = ++qualityRunTokenRef.current
          setCritiquing(true)
          void createManualAuditRunApi({
            currentHtml: activeHtml,
            prompt: prompt.trim() || undefined,
            spec: aiSpec,
            aspectRatio: scene.aspectRatio,
            durationSec: scene.durationSec,
            language: locale,
            mode: motionMode,
            routeMode,
            providerId: routeMode === 'manual' ? activeProvider?.id : undefined,
            channelId: routeMode === 'manual' ? resolveTextChannelId() : undefined,
            model: routeMode === 'manual' ? modelId.trim() : undefined,
          })
            .then((auditRun) => {
              if (qualityRunTokenRef.current !== token) return
              startUnifiedQualityLoop(
                {
                  runId: auditRun.runId,
                  revisionId: auditRun.revisionId,
                  html: activeHtml,
                  htmlSha256: auditRun.htmlSha256,
                  samplingPlan: auditRun.samplingPlan,
                  maxRepairRounds: auditRun.qualityLoop.maxRepairRounds,
                  mode: motionMode,
                  durationSec: scene.durationSec,
                  aspectRatio: scene.aspectRatio,
                  spec: aiSpec,
                },
                aiSpec,
                aiModelUsed,
              )
            })
            .catch((err) => {
              if (qualityRunTokenRef.current !== token) return
              setCritiquing(false)
              setExportErr((err as Error).message)
            })
        }}
        onExportMp4={handleExportMp4}
        onSendToCanvas={() =>
          onSendToCanvas({
            label: scene.title || (locale === 'zh' ? activePreset.nameZh : activePreset.nameEn),
            html: activeHtml,
            aspectRatio: scene.aspectRatio,
            durationSec: scene.durationSec,
            exportedAssetId: exportedResult?.asset?.id,
            exportedUrl: exportedResult?.downloadUrl,
          })
        }
      />
    </div>
  )
}
