import { useEffect, useMemo, useRef, useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Background,
  BackgroundVariant,
  Controls,
  MiniMap,
  ReactFlow,
  type ReactFlowInstance,
} from '@xyflow/react'
import {
  Activity,
  BarChart3,
  BookOpen,
  Check,
  ChevronDown,
  Clapperboard,
  Cpu,
  Download,
  Film,
  FolderOpen,
  Image as ImageIcon,
  ImageUp,
  KeyRound,
  Languages,
  LayoutGrid,
  Loader2,
  Mic,
  Moon,
  Play,
  Redo2,
  Sparkles,
  Square,
  Sun,
  Type,
  Undo2,
  Upload,
  UserRound,
  X,
} from 'lucide-react'
import { fetchHealth } from './api/health'
import {
  importProjectZip,
  listModels,
  listProjects,
  listProviders,
  listSubjects,
  listTasks,
  saveCanvas,
  uploadAsset,
  type TaskItem,
} from './api/client'
import { useI18nStore, useT, type TranslationKey } from './i18n'
import { useThemeStore } from './theme'
import { useCanvasStore, type CanvloomNode, type ModalityKind } from './features/canvas/store'
import { TextGenNode } from './features/nodes/TextGenNode'
import { ImageGenNode } from './features/nodes/ImageGenNode'
import { AudioGenNode } from './features/nodes/AudioGenNode'
import { VideoGenNode } from './features/nodes/VideoGenNode'
import { MediaInputNode } from './features/nodes/MediaInputNode'
import { MotionNode } from './features/nodes/MotionNode'
import { MediaPlaceholderNode } from './features/nodes/MediaPlaceholderNode'
import { NodeInspector } from './features/inspector/NodeInspector'
import { ProviderModal } from './features/providers/ProviderModal'
import { AssetLibrary } from './features/assets/AssetLibrary'
import { NodeContextMenu } from './features/canvas/NodeContextMenu'
import {
  ConnectNodeMenu,
  type ConnectMenuState,
} from './features/canvas/ConnectNodeMenu'
import { RemovableEdge } from './features/canvas/RemovableEdge'
import { MediaLightbox } from './components/MediaLightbox'
import { TaskCenter } from './features/tasks/TaskCenter'
import { ModelRegistryModal } from './features/models/ModelRegistryModal'
import { UsageModal } from './features/usage/UsageModal'
import { TemplateModal } from './features/templates/TemplateModal'
import { ProjectSwitcherModal } from './features/projects/ProjectSwitcherModal'
import { QuickStudio } from './features/studio/QuickStudio'
import { AgentPlanModal } from './features/agent/AgentPlanModal'
import { agentPlanToCanvasGraph } from './features/agent/planUtils'
import { SubjectLibraryModal } from './features/subjects/SubjectLibraryModal'
import { StoryboardModal } from './features/storyboard/StoryboardModal'
import { MotionStudio } from './features/motion/MotionStudio'
import type { AssetItem } from './api/client'

const NODE_ACTIONS: {
  modality: ModalityKind
  labelKey: TranslationKey
  icon: typeof Type
}[] = [
  { modality: 'mediaInput', labelKey: 'nav.refImage', icon: ImageUp },
  { modality: 'text', labelKey: 'nav.text', icon: Type },
  { modality: 'image', labelKey: 'nav.image', icon: ImageIcon },
  { modality: 'audio', labelKey: 'nav.audio', icon: Mic },
  { modality: 'video', labelKey: 'nav.video', icon: Film },
]

export default function App() {
  const t = useT()
  const locale = useI18nStore((s) => s.locale)
  const toggleLocale = useI18nStore((s) => s.toggleLocale)
  const theme = useThemeStore((s) => s.theme)
  const toggleTheme = useThemeStore((s) => s.toggleTheme)
  const queryClient = useQueryClient()

  const [workspaceView, setWorkspaceView] = useState<'studio' | 'motion' | 'canvas'>(() => {
    if (typeof window === 'undefined') return 'studio'
    const saved = window.localStorage.getItem('canvloom.view')
    if (saved === 'canvas' || saved === 'motion') return saved
    return 'studio'
  })
  const switchView = (next: 'studio' | 'motion' | 'canvas') => {
    setWorkspaceView(next)
    window.localStorage.setItem('canvloom.view', next)
  }

  const [providersOpen, setProvidersOpen] = useState(false)
  const [modelsOpen, setModelsOpen] = useState(false)
  const [usageOpen, setUsageOpen] = useState(false)
  const [templatesOpen, setTemplatesOpen] = useState(false)
  const [agentModal, setAgentModal] = useState<{
    open: boolean
    initialGoal: string
    refAsset: AssetItem | null
  }>({ open: false, initialGoal: '', refAsset: null })
  const [projectsOpen, setProjectsOpen] = useState(false)
  const [subjectsOpen, setSubjectsOpen] = useState(false)
  const [storyboardOpen, setStoryboardOpen] = useState(false)
  const [assetsOpen, setAssetsOpen] = useState(false)
  const [tasksOpen, setTasksOpen] = useState(false)
  const [isDraggingFile, setIsDraggingFile] = useState(false)
  const [contextMenu, setContextMenu] = useState<{
    nodeId: string
    x: number
    y: number
  } | null>(null)
  const [connectMenu, setConnectMenu] = useState<ConnectMenuState | null>(null)
  const hydratedRef = useRef(false)
  const importInputRef = useRef<HTMLInputElement>(null)
  const rfInstanceRef = useRef<ReactFlowInstance<CanvloomNode> | null>(null)
  const edgeReconnectSuccessfulRef = useRef(true)

  const {
    projectId,
    projectName,
    canvasVersion,
    saveStatus,
    nodes,
    edges,
    past,
    future,
    workflowRunning,
    workflowProgress,
    workflowError,
    hydrateProject,
    setSubjects,
    setProjectMeta,
    setSaveStatus,
    setSelectedNodeId,
    pushHistory,
    undo,
    redo,
    onNodesChange,
    onEdgesChange,
    onConnect,
    deleteEdge,
    reconnectEdgeById,
    addNode,
    addNodeAtPosition,
    addAssetNode,
    addMotionNode,
    duplicateNode,
    autoLayout,
    loadTemplate,
    clearWorkflowError,
    deleteNode,
    runTextNode,
    runImageNode,
    runAudioNode,
    runVideoNode,
    runWorkflow,
    runDemoWorkflow,
    stopWorkflow,
    applyTaskUpdate,
  } = useCanvasStore()

  const nodeTypes = useMemo(
    () => ({
      textGen: TextGenNode,
      imageGen: ImageGenNode,
      audioGen: AudioGenNode,
      videoGen: VideoGenNode,
      mediaInput: MediaInputNode,
      motionGen: MotionNode,
      mediaPlaceholder: MediaPlaceholderNode,
    }),
    [],
  )

  const edgeTypes = useMemo(
    () => ({
      default: RemovableEdge,
      removable: RemovableEdge,
    }),
    [],
  )

  const defaultEdgeOptions = useMemo(
    () => ({
      type: 'removable',
      animated: true,
    }),
    [],
  )

  const health = useQuery({
    queryKey: ['health'],
    queryFn: fetchHealth,
  })

  const projectsQuery = useQuery({
    queryKey: ['projects'],
    queryFn: listProjects,
  })

  const providersQuery = useQuery({
    queryKey: ['providers'],
    queryFn: listProviders,
  })

  const modelsQuery = useQuery({
    queryKey: ['models'],
    queryFn: () => listModels(),
  })

  const tasksQuery = useQuery({
    queryKey: ['tasks', projectId],
    queryFn: () => listTasks(projectId ?? undefined),
    enabled: Boolean(projectId),
  })

  const subjectsQuery = useQuery({
    queryKey: ['subjects'],
    queryFn: listSubjects,
  })

  useEffect(() => {
    if (subjectsQuery.data) {
      setSubjects(subjectsQuery.data)
    }
  }, [subjectsQuery.data, setSubjects])

  // Subscribe to persistent task updates over SSE (/api/v1/events).
  useEffect(() => {
    const es = new EventSource('/api/v1/events')
    const handleTaskUpdated = (e: MessageEvent) => {
      try {
        const payload = JSON.parse(String(e.data)) as { task?: TaskItem }
        if (!payload.task) return
        applyTaskUpdate(payload.task)
        void queryClient.invalidateQueries({ queryKey: ['tasks'] })
        if (payload.task.status === 'succeeded') {
          void queryClient.invalidateQueries({ queryKey: ['assets'] })
        }
      } catch {
        // ignore malformed frame
      }
    }
    es.addEventListener('task.updated', handleTaskUpdated as EventListener)
    return () => {
      es.removeEventListener('task.updated', handleTaskUpdated as EventListener)
      es.close()
    }
  }, [applyTaskUpdate, queryClient])

  useEffect(() => {
    if (!hydratedRef.current && projectsQuery.data && projectsQuery.data.length > 0) {
      hydratedRef.current = true
      const savedId = window.localStorage.getItem('canvloom.activeProjectId')
      const matched =
        (savedId && projectsQuery.data.find((p) => p.id === savedId)) ||
        projectsQuery.data[0]
      hydrateProject(matched)
    }
  }, [projectsQuery.data, hydrateProject])

  useEffect(() => {
    if (saveStatus !== 'dirty' || !projectId) return

    const timer = window.setTimeout(() => {
      setSaveStatus('saving')
      void saveCanvas(projectId, canvasVersion, {
        schemaVersion: '0.1',
        nodes,
        edges,
        viewport: { x: 0, y: 0, zoom: 1 },
      })
        .then((updated) => {
          setProjectMeta(updated.name, updated.canvasVersion)
          setSaveStatus('saved')
        })
        .catch(() => {
          setSaveStatus('error')
        })
    }, 800)

    return () => window.clearTimeout(timer)
  }, [saveStatus, projectId, canvasVersion, nodes, edges, setSaveStatus, setProjectMeta])

  // Keyboard shortcuts for Undo (Ctrl/Cmd+Z) and Redo (Ctrl/Cmd+Y or Ctrl/Cmd+Shift+Z).
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null
      if (
        target &&
        (target.tagName === 'INPUT' ||
          target.tagName === 'TEXTAREA' ||
          target.isContentEditable)
      ) {
        return
      }
      if (!(e.ctrlKey || e.metaKey)) return
      const key = e.key.toLowerCase()
      if (key === 'z' && !e.shiftKey) {
        e.preventDefault()
        undo()
      } else if (key === 'y' || (key === 'z' && e.shiftKey)) {
        e.preventDefault()
        redo()
      }
    }
    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [undo, redo])

  const handleCanvasDragOver = (e: React.DragEvent) => {
    if (e.dataTransfer.types.includes('Files')) {
      e.preventDefault()
      setIsDraggingFile(true)
    }
  }

  const handleCanvasDragLeave = () => {
    setIsDraggingFile(false)
  }

  const handleCanvasDrop = async (e: React.DragEvent) => {
    e.preventDefault()
    setIsDraggingFile(false)
    const files = Array.from(e.dataTransfer.files).filter(
      (f) => f.type.startsWith('image/') || f.type.startsWith('audio/'),
    )
    if (files.length === 0) return

    for (const file of files) {
      try {
        const saved = await uploadAsset(file)
        addAssetNode(saved)
        void queryClient.invalidateQueries({ queryKey: ['assets'] })
      } catch {
        // ignore failed drop
      }
    }
  }

  const providers = providersQuery.data ?? []
  const models = modelsQuery.data ?? []
  const tasks = tasksQuery.data ?? []
  const activeTaskCount = tasks.filter(
    (item) =>
      item.status === 'queued' ||
      item.status === 'submitting' ||
      item.status === 'polling' ||
      item.status === 'cancel_requested',
  ).length

  return (
    <div className="flex h-screen w-screen flex-col bg-[var(--cv-canvas)] text-[var(--cv-text)]">
      <header className="flex h-12 shrink-0 items-center justify-between gap-2 border-b border-[var(--cv-border)] bg-[var(--cv-surface)] px-3">
        {/* Left: Brand, Studio/Canvas View Switcher, Canvas Workspace Controls */}
        <div className="flex min-w-0 items-center gap-1.5 overflow-hidden whitespace-nowrap">
          <div
            className="flex shrink-0 items-center pr-1"
            data-testid="canvloom-brand-logo"
          >
            <img
              src={
                theme === 'dark'
                  ? '/brand/canvloom-icon-dark.svg'
                  : '/brand/canvloom-icon-light.svg'
              }
              alt="Canvloom"
              className="h-6 w-6 shrink-0 lg:hidden"
            />
            <img
              src={
                theme === 'dark'
                  ? '/brand/canvloom-horizontal-dark.svg'
                  : '/brand/canvloom-horizontal-light.svg'
              }
              alt="Canvloom"
              className="hidden h-7 w-auto shrink-0 lg:block"
            />
          </div>

          {/* Studio / Canvas Mode Switcher */}
          <div className="inline-flex shrink-0 items-center rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] p-0.5">
            <button
              type="button"
              onClick={() => switchView('studio')}
              className={`inline-flex h-6 items-center gap-1 rounded-md px-2 text-xs font-medium transition ${
                workspaceView === 'studio'
                  ? 'bg-[var(--cv-card)] text-[var(--cv-text)] shadow-xs'
                  : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
              }`}
            >
              <Sparkles className="h-3 w-3 text-[var(--cv-accent)]" />
              <span>{t('nav.viewStudio')}</span>
            </button>
            <button
              type="button"
              onClick={() => switchView('motion')}
              className={`inline-flex h-6 items-center gap-1 rounded-md px-2 text-xs font-medium transition ${
                workspaceView === 'motion'
                  ? 'bg-[var(--cv-card)] text-[var(--cv-text)] shadow-xs'
                  : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
              }`}
            >
              <Sparkles className="h-3 w-3 text-amber-500" />
              <span>{t('nav.viewMotion')}</span>
            </button>
            <button
              type="button"
              onClick={() => switchView('canvas')}
              className={`inline-flex h-6 items-center gap-1 rounded-md px-2 text-xs font-medium transition ${
                workspaceView === 'canvas'
                  ? 'bg-[var(--cv-card)] text-[var(--cv-text)] shadow-xs'
                  : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
              }`}
            >
              <LayoutGrid className="h-3 w-3 text-[var(--cv-accent)]" />
              <span>{t('nav.viewCanvas')}</span>
            </button>
          </div>

          {workspaceView === 'canvas' && (
            <>
              <div className="mx-0.5 h-4 w-px shrink-0 bg-[var(--cv-border)]" />

              <button
                type="button"
                onClick={() => setAssetsOpen((prev) => !prev)}
                title={t('nav.assets')}
                className={`inline-flex h-7 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-md border px-2 text-xs font-medium transition ${
                  assetsOpen
                    ? 'border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                    : 'border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]'
                }`}
              >
                <FolderOpen className="h-3.5 w-3.5 shrink-0" />
                <span className="hidden 2xl:inline">{t('nav.assets')}</span>
              </button>

              <button
                type="button"
                onClick={() => setSubjectsOpen(true)}
                title={t('subjects.title')}
                className="inline-flex h-7 shrink-0 items-center gap-1 whitespace-nowrap rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
              >
                <UserRound className="h-3.5 w-3.5 shrink-0 text-teal-500" />
                <span className="hidden 2xl:inline">{t('nav.subjects')}</span>
              </button>

              <button
                type="button"
                onClick={() => setTasksOpen((prev) => !prev)}
                title={t('nav.tasks')}
                className={`inline-flex h-7 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-md border px-2 text-xs font-medium transition ${
                  tasksOpen
                    ? 'border-violet-500/40 bg-violet-500/15 text-violet-500'
                    : 'border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]'
                }`}
              >
                <Activity className="h-3.5 w-3.5 shrink-0" />
                <span className="hidden 2xl:inline">{t('nav.tasks')}</span>
                {activeTaskCount > 0 && (
                  <span className="rounded-full bg-violet-500 px-1.5 py-0.2 text-[10px] font-semibold text-white">
                    {activeTaskCount}
                  </span>
                )}
              </button>

              <button
                type="button"
                onClick={() => setProjectsOpen(true)}
                title={t('projects.switchTip')}
                className="inline-flex h-7 min-w-0 max-w-[132px] shrink items-center gap-1 rounded-md border border-transparent px-1.5 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-border)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
              >
                <span className="truncate">{projectName}</span>
                <ChevronDown className="h-3 w-3 shrink-0 opacity-70" />
              </button>
              <span className="hidden shrink-0 items-center gap-1 whitespace-nowrap rounded bg-[var(--cv-hover)] px-1.5 py-0.5 text-[10px] text-[var(--cv-text-muted)] 2xl:inline-flex">
                {saveStatus === 'saving' && (
                  <>
                    <Loader2 className="h-2.5 w-2.5 animate-spin" />
                    <span>{t('nav.saving')}</span>
                  </>
                )}
                {saveStatus === 'saved' && (
                  <>
                    <Check className="h-2.5 w-2.5 text-[var(--cv-accent)]" />
                    <span>
                      {t('nav.saved')} v{canvasVersion}
                    </span>
                  </>
                )}
                {saveStatus === 'dirty' && <span>{t('nav.unsaved')}</span>}
                {saveStatus === 'error' && (
                  <span className="text-rose-500">{t('nav.saveFailed')}</span>
                )}
                {saveStatus === 'idle' && <span>v{canvasVersion}</span>}
              </span>

              <div className="hidden shrink-0 items-center gap-1 2xl:flex">
                {projectId && (
                  <a
                    href={`/api/v1/projects/${projectId}/export`}
                    download
                    title={t('nav.exportProject')}
                    aria-label={t('nav.exportProject')}
                    className="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded border border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-muted)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
                  >
                    <Download className="h-3 w-3" />
                  </a>
                )}
                <input
                  ref={importInputRef}
                  type="file"
                  accept=".zip"
                  className="hidden"
                  onChange={(e) => {
                    const file = e.target.files?.[0]
                    if (!file) return
                    e.target.value = ''
                    void importProjectZip(file).then((imported) => {
                      hydrateProject(imported)
                      void queryClient.invalidateQueries({ queryKey: ['projects'] })
                      void queryClient.invalidateQueries({ queryKey: ['assets'] })
                    })
                  }}
                />
                <button
                  type="button"
                  onClick={() => importInputRef.current?.click()}
                  title={t('nav.importProject')}
                  aria-label={t('nav.importProject')}
                  className="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded border border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-muted)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
                >
                  <Upload className="h-3 w-3" />
                </button>
              </div>
            </>
          )}
        </div>

        {/* Right: Canvas Run Controls (in Canvas view) + Global Settings */}
        <div className="flex shrink-0 items-center gap-1.5 whitespace-nowrap">
          {workspaceView === 'canvas' && (
            <>
              <button
                type="button"
                onClick={() => setAgentModal({ open: true, initialGoal: '', refAsset: null })}
                title={t('agent.title')}
                className="inline-flex h-7 shrink-0 items-center gap-1 whitespace-nowrap rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-2 text-xs font-medium text-[var(--cv-accent-text)] transition hover:opacity-85"
              >
                <Sparkles className="h-3.5 w-3.5 shrink-0" />
                <span className="hidden xl:inline">{t('agent.navBtn')}</span>
              </button>
              <button
                type="button"
                onClick={() => setTemplatesOpen(true)}
                title={t('nav.templates')}
                className="inline-flex h-7 shrink-0 items-center gap-1 whitespace-nowrap rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
              >
                <BookOpen className="h-3.5 w-3.5 shrink-0" />
                <span className="hidden 2xl:inline">{t('nav.templates')}</span>
              </button>
              <button
                type="button"
                disabled={workflowRunning}
                onClick={() => {
                  void runDemoWorkflow()
                  window.requestAnimationFrame(() => {
                    void rfInstanceRef.current?.fitView({
                      padding: 0.16,
                      duration: 320,
                    })
                  })
                }}
                title={t('nav.demoRunTitle')}
                className="inline-flex h-7 shrink-0 items-center gap-1 whitespace-nowrap rounded-md border border-teal-500/35 bg-teal-500/10 px-2 text-xs font-medium text-teal-600 transition hover:bg-teal-500/20 disabled:opacity-40 dark:text-teal-400"
              >
                <Sparkles className="h-3.5 w-3.5 shrink-0" />
                <span className="hidden 2xl:inline">{t('nav.demoRun')}</span>
              </button>
              <button
                type="button"
                disabled={nodes.length === 0}
                onClick={() => {
                  if (workflowRunning) {
                    stopWorkflow()
                  } else {
                    void runWorkflow(providers, {
                      onAssetCreated: () =>
                        void queryClient.invalidateQueries({ queryKey: ['assets'] }),
                      onTaskEnqueued: () =>
                        void queryClient.invalidateQueries({ queryKey: ['tasks'] }),
                    })
                  }
                }}
                title={workflowRunning ? t('nav.stopWorkflow') : t('nav.runWorkflow')}
                className={`inline-flex h-7 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-md px-2.5 text-xs font-semibold transition disabled:opacity-40 ${
                  workflowRunning
                    ? 'bg-rose-500/20 text-rose-500 hover:bg-rose-500/30'
                    : 'bg-[var(--cv-accent)] text-[var(--cv-accent-fg)] hover:bg-[var(--cv-accent-hover)]'
                }`}
              >
                {workflowRunning ? (
                  <>
                    <Square className="h-3 w-3 shrink-0 fill-current" />
                    <span>
                      {workflowProgress
                        ? `${workflowProgress.done}/${workflowProgress.total}`
                        : t('nav.stopWorkflow')}
                    </span>
                  </>
                ) : (
                  <>
                    <Play className="h-3 w-3 shrink-0 fill-current" />
                    <span className="hidden md:inline">{t('nav.runWorkflow')}</span>
                  </>
                )}
              </button>

              <button
                type="button"
                onClick={() => setStoryboardOpen(true)}
                title={t('storyboard.title')}
                className="inline-flex h-7 shrink-0 items-center gap-1 whitespace-nowrap rounded-md border border-violet-500/35 bg-violet-500/10 px-2 text-xs font-medium text-violet-600 transition hover:bg-violet-500/20 dark:text-violet-400"
              >
                <Clapperboard className="h-3.5 w-3.5 shrink-0" />
                <span className="hidden xl:inline">{t('nav.storyboard')}</span>
              </button>

              <div className="mx-0.5 h-4 w-px bg-[var(--cv-border)]" />
            </>
          )}

          <button
            type="button"
            onClick={toggleTheme}
            title={
              theme === 'dark'
                ? t('nav.switchToLight')
                : t('nav.switchToDark')
            }
            className="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            {theme === 'dark' ? (
              <Sun className="h-3.5 w-3.5" />
            ) : (
              <Moon className="h-3.5 w-3.5" />
            )}
          </button>

          <button
            type="button"
            onClick={toggleLocale}
            title={t('nav.switchLang')}
            className="inline-flex h-7 shrink-0 items-center gap-1 whitespace-nowrap rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            <Languages className="h-3.5 w-3.5 shrink-0 text-[var(--cv-text-muted)]" />
            <span className="hidden sm:inline">{locale === 'zh' ? '中文' : 'EN'}</span>
          </button>

          <button
            type="button"
            onClick={() => setUsageOpen(true)}
            title={t('nav.usage')}
            className="inline-flex h-7 shrink-0 items-center gap-1 whitespace-nowrap rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            <BarChart3 className="h-3.5 w-3.5 shrink-0 text-[var(--cv-text-muted)]" />
            <span className="hidden xl:inline">{t('nav.usage')}</span>
          </button>

          <button
            type="button"
            onClick={() => setModelsOpen(true)}
            title={t('nav.models')}
            className="inline-flex h-7 shrink-0 items-center gap-1 whitespace-nowrap rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            <Cpu className="h-3.5 w-3.5 shrink-0 text-[var(--cv-text-muted)]" />
            <span className="hidden xl:inline">{t('nav.models')}</span>
            <span className="text-[11px] opacity-80">({models.length})</span>
          </button>

          <button
            type="button"
            onClick={() => setProvidersOpen(true)}
            title={t('nav.providers')}
            className="inline-flex h-7 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-2.5 text-xs font-medium text-[var(--cv-accent-text)] transition hover:opacity-85"
          >
            <KeyRound className="h-3.5 w-3.5 shrink-0" />
            <span>
              {t('nav.providers')} ({providers.length})
            </span>
          </button>

          <div
            className="flex shrink-0 items-center gap-1.5 whitespace-nowrap pl-1 text-xs text-[var(--cv-text-muted)]"
            title={
              health.isSuccess
                ? `API ${health.data.version}`
                : health.isLoading
                  ? t('nav.connecting')
                  : t('nav.offline')
            }
          >
            <span
              className={`h-2 w-2 shrink-0 rounded-full ${
                health.isSuccess
                  ? 'bg-[var(--cv-accent)]'
                  : health.isLoading
                    ? 'bg-amber-400'
                    : 'bg-rose-500'
              }`}
            />
            <span className="hidden 2xl:inline">
              {health.isSuccess
                ? `API ${health.data.version}`
                : health.isLoading
                  ? t('nav.connecting')
                  : t('nav.offline')}
            </span>
          </div>
        </div>
      </header>

      {workspaceView === 'motion' ? (
        <MotionStudio
          providers={providers}
          models={models}
          onOpenProviders={() => setProvidersOpen(true)}
          onOpenModels={() => setModelsOpen(true)}
          onSendToCanvas={(payload) => {
            addMotionNode(payload)
            switchView('canvas')
            window.requestAnimationFrame(() => {
              void rfInstanceRef.current?.fitView({
                padding: 0.16,
                duration: 320,
              })
            })
          }}
        />
      ) : workspaceView === 'studio' ? (
        <QuickStudio
          projectId={projectId}
          projects={projectsQuery.data ?? []}
          providers={providers}
          models={models}
          tasks={tasks}
          onOpenProviders={() => setProvidersOpen(true)}
          onOpenModels={() => setModelsOpen(true)}
          onOpenAgent={(initialGoal, refAsset) =>
            setAgentModal({ open: true, initialGoal, refAsset })
          }
          onBuildPlanOnCanvas={(plan, refAsset, autoRun) => {
            const { nodes: planNodes, edges: planEdges } = agentPlanToCanvasGraph(
              plan,
              refAsset,
            )
            loadTemplate(planNodes, planEdges)
            switchView('canvas')
            window.requestAnimationFrame(() => {
              void rfInstanceRef.current?.fitView({
                padding: 0.16,
                duration: 320,
              })
              if (autoRun) {
                if (providers.some((p) => p.enabled)) {
                  void runWorkflow(providers, {
                    onAssetCreated: () =>
                      void queryClient.invalidateQueries({ queryKey: ['assets'] }),
                    onTaskEnqueued: () =>
                      void queryClient.invalidateQueries({ queryKey: ['tasks'] }),
                  })
                } else {
                  void runDemoWorkflow()
                }
              }
            })
          }}
          onSwitchProjectAndOpenCanvas={(proj) => {
            window.localStorage.setItem('canvloom.activeProjectId', proj.id)
            hydrateProject(proj)
            switchView('canvas')
            window.requestAnimationFrame(() => {
              void rfInstanceRef.current?.fitView({
                padding: 0.16,
                duration: 320,
              })
            })
          }}
          onGoCanvas={() => {
            switchView('canvas')
            window.requestAnimationFrame(() => {
              void rfInstanceRef.current?.fitView({
                padding: 0.16,
                duration: 320,
              })
            })
          }}
        />
      ) : (
      <div className="flex min-h-0 flex-1">
        <AssetLibrary open={assetsOpen} onClose={() => setAssetsOpen(false)} />

        <div className="flex min-w-0 flex-1 flex-col">
          <main
            className="relative min-h-0 flex-1"
            onDragOver={handleCanvasDragOver}
            onDragLeave={handleCanvasDragLeave}
            onDrop={(e) => void handleCanvasDrop(e)}
          >
            {workflowError && (
              <div className="absolute left-1/2 top-3 z-40 flex -translate-x-1/2 items-center gap-2 rounded-lg border border-rose-500/40 bg-[var(--cv-card)] px-3.5 py-2 text-xs text-rose-500 shadow-lg">
                <span>{workflowError}</span>
                <button
                  type="button"
                  onClick={clearWorkflowError}
                  className="rounded p-0.5 hover:bg-rose-500/10"
                >
                  <X className="h-3.5 w-3.5" />
                </button>
              </div>
            )}
            {isDraggingFile && (
              <div className="pointer-events-none absolute inset-3 z-40 flex flex-col items-center justify-center gap-2 rounded-xl border-2 border-dashed border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] backdrop-blur-xs">
                <Upload className="h-8 w-8 text-[var(--cv-accent)]" />
                <span className="text-sm font-semibold text-[var(--cv-text)]">
                  {t('assets.dropHint')}
                </span>
              </div>
            )}

            <ReactFlow
              nodes={nodes}
              edges={edges}
              nodeTypes={nodeTypes}
              edgeTypes={edgeTypes}
              defaultEdgeOptions={defaultEdgeOptions}
              onInit={(inst) => {
                rfInstanceRef.current = inst
              }}
              onNodesChange={onNodesChange}
              onEdgesChange={onEdgesChange}
              onConnect={onConnect}
              onReconnectStart={() => {
                edgeReconnectSuccessfulRef.current = false
              }}
              onReconnect={(oldEdge, newConnection) => {
                edgeReconnectSuccessfulRef.current = true
                reconnectEdgeById(oldEdge, newConnection)
              }}
              onReconnectEnd={(_, edge) => {
                if (!edgeReconnectSuccessfulRef.current) {
                  deleteEdge(edge.id)
                }
                edgeReconnectSuccessfulRef.current = true
              }}
              onEdgeContextMenu={(e, edge) => {
                e.preventDefault()
                deleteEdge(edge.id)
              }}
              onConnectEnd={(event, connectionState) => {
                if (connectionState.isValid || !connectionState.fromNode) return
                const clientPoint =
                  'changedTouches' in event && event.changedTouches.length > 0
                    ? event.changedTouches[0]
                    : (event as MouseEvent)
                const flowPos = rfInstanceRef.current?.screenToFlowPosition({
                  x: clientPoint.clientX,
                  y: clientPoint.clientY,
                })
                if (!flowPos) return
                const direction =
                  connectionState.fromHandle?.type === 'target'
                    ? 'upstream'
                    : 'downstream'
                const peerNode = nodes.find(
                  (n) => n.id === connectionState.fromNode?.id,
                )
                setContextMenu(null)
                setConnectMenu({
                  screenX: clientPoint.clientX,
                  screenY: clientPoint.clientY,
                  flowX: direction === 'upstream' ? flowPos.x - 264 : flowPos.x,
                  flowY: flowPos.y - 56,
                  peerNodeId: connectionState.fromNode.id,
                  peerModality: peerNode?.data.modality,
                  direction,
                })
              }}
              onNodeDragStart={() => pushHistory()}
              onNodeClick={(_, node) => {
                setSelectedNodeId(node.id)
                setContextMenu(null)
                setConnectMenu(null)
              }}
              onNodeContextMenu={(e, node) => {
                e.preventDefault()
                setSelectedNodeId(node.id)
                setConnectMenu(null)
                setContextMenu({ nodeId: node.id, x: e.clientX, y: e.clientY })
              }}
              onPaneContextMenu={(e) => {
                e.preventDefault()
                const flowPos = rfInstanceRef.current?.screenToFlowPosition({
                  x: e.clientX,
                  y: e.clientY,
                })
                if (!flowPos) return
                setContextMenu(null)
                setConnectMenu({
                  screenX: e.clientX,
                  screenY: e.clientY,
                  flowX: flowPos.x,
                  flowY: flowPos.y,
                  direction: 'free',
                })
              }}
              onPaneClick={() => {
                setSelectedNodeId(null)
                setContextMenu(null)
                setConnectMenu(null)
              }}
              fitView
              minZoom={0.2}
              colorMode={theme}
            >
              <Background
                variant={BackgroundVariant.Dots}
                gap={20}
                size={1}
                color={theme === 'light' ? '#C2C2C8' : '#2A2A30'}
              />
              <Controls />
              <MiniMap
                pannable
                zoomable
                maskColor={
                  theme === 'light'
                    ? 'rgba(209, 209, 214, 0.45)'
                    : 'rgba(10, 10, 12, 0.65)'
                }
              />
            </ReactFlow>

            {/* Floating Bottom-Center Canvas Creation & Layout Dock */}
            <div className="pointer-events-none absolute inset-x-0 bottom-4 z-30 flex justify-center px-3">
              <div className="pointer-events-auto flex max-w-full items-center gap-1 rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-surface)]/92 px-2 py-1.5 shadow-lg backdrop-blur-md">
                {NODE_ACTIONS.map(({ modality, labelKey, icon: Icon }) => (
                  <button
                    key={modality}
                    type="button"
                    onClick={() => addNode(modality)}
                    title={`+ ${t(labelKey)}`}
                    className="inline-flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-xl px-2.5 text-xs font-medium text-[var(--cv-text)] transition hover:bg-[var(--cv-hover)]"
                  >
                    <Icon className="h-3.5 w-3.5 shrink-0 text-[var(--cv-text-muted)]" />
                    <span className="hidden sm:inline">{t(labelKey)}</span>
                  </button>
                ))}

                <div className="mx-1 h-5 w-px bg-[var(--cv-border)]" />

                <button
                  type="button"
                  disabled={past.length === 0}
                  onClick={undo}
                  title={t('nav.undo')}
                  aria-label={t('nav.undo')}
                  className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-xl text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)] disabled:opacity-35"
                >
                  <Undo2 className="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  disabled={future.length === 0}
                  onClick={redo}
                  title={t('nav.redo')}
                  aria-label={t('nav.redo')}
                  className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-xl text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)] disabled:opacity-35"
                >
                  <Redo2 className="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  disabled={nodes.length === 0}
                  onClick={() => {
                    autoLayout()
                    window.requestAnimationFrame(() => {
                      void rfInstanceRef.current?.fitView({
                        padding: 0.16,
                        duration: 320,
                      })
                    })
                  }}
                  title={t('nav.autoLayout')}
                  className="inline-flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-xl px-2.5 text-xs font-medium text-[var(--cv-text-secondary)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)] disabled:opacity-35"
                >
                  <LayoutGrid className="h-3.5 w-3.5 shrink-0" />
                  <span className="hidden md:inline">{t('nav.autoLayout')}</span>
                </button>
              </div>
            </div>
          </main>

          <TaskCenter
            open={tasksOpen}
            tasks={tasks}
            onClose={() => setTasksOpen(false)}
            onSelectNode={(nodeId) => setSelectedNodeId(nodeId)}
          />
        </div>

        <NodeInspector
          providers={providers}
          models={models}
          onOpenProviders={() => setProvidersOpen(true)}
          onOpenModels={() => setModelsOpen(true)}
        />
      </div>
      )}

      <ProviderModal
        open={providersOpen}
        providers={providers}
        onClose={() => setProvidersOpen(false)}
      />

      <ModelRegistryModal
        open={modelsOpen}
        providers={providers}
        models={models}
        onClose={() => setModelsOpen(false)}
        onOpenProviders={() => setProvidersOpen(true)}
      />

      <UsageModal open={usageOpen} onClose={() => setUsageOpen(false)} />

      <TemplateModal
        open={templatesOpen}
        onSelect={(tplNodes, tplEdges) => {
          loadTemplate(tplNodes, tplEdges)
          window.requestAnimationFrame(() => {
            void rfInstanceRef.current?.fitView({
              padding: 0.16,
              duration: 320,
            })
          })
        }}
        onClose={() => setTemplatesOpen(false)}
      />

      <ProjectSwitcherModal
        open={projectsOpen}
        projects={projectsQuery.data ?? []}
        activeProjectId={projectId}
        onSwitch={(proj) => {
          window.localStorage.setItem('canvloom.activeProjectId', proj.id)
          hydrateProject(proj)
          window.requestAnimationFrame(() => {
            void rfInstanceRef.current?.fitView({
              padding: 0.16,
              duration: 320,
            })
          })
        }}
        onClose={() => setProjectsOpen(false)}
      />

      <AgentPlanModal
        open={agentModal.open}
        initialGoal={agentModal.initialGoal}
        refAsset={agentModal.refAsset}
        providers={providers}
        models={models}
        onBuildOnCanvas={(plan, autoRun) => {
          const { nodes: planNodes, edges: planEdges } = agentPlanToCanvasGraph(
            plan,
            agentModal.refAsset,
          )
          loadTemplate(planNodes, planEdges)
          switchView('canvas')
          window.requestAnimationFrame(() => {
            void rfInstanceRef.current?.fitView({
              padding: 0.16,
              duration: 320,
            })
            if (autoRun) {
              if (providers.some((p) => p.enabled)) {
                void runWorkflow(providers, {
                  onAssetCreated: () =>
                    void queryClient.invalidateQueries({ queryKey: ['assets'] }),
                  onTaskEnqueued: () =>
                    void queryClient.invalidateQueries({ queryKey: ['tasks'] }),
                })
              } else {
                void runDemoWorkflow()
              }
            }
          })
        }}
        onClose={() => setAgentModal((prev) => ({ ...prev, open: false }))}
      />

      {contextMenu && (() => {
        const targetNode = nodes.find((n) => n.id === contextMenu.nodeId)
        if (!targetNode) return null
        const canRun =
          targetNode.type === 'textGen' ||
          targetNode.type === 'imageGen' ||
          targetNode.type === 'audioGen' ||
          targetNode.type === 'videoGen'
        return (
          <NodeContextMenu
            x={contextMenu.x}
            y={contextMenu.y}
            canRun={canRun}
            onRun={() => {
              if (targetNode.type === 'textGen') {
                void runTextNode(targetNode.id, providers)
              } else if (targetNode.type === 'imageGen') {
                void runImageNode(targetNode.id, providers, () => {
                  void queryClient.invalidateQueries({ queryKey: ['assets'] })
                })
              } else if (targetNode.type === 'audioGen') {
                void runAudioNode(targetNode.id, providers, () => {
                  void queryClient.invalidateQueries({ queryKey: ['assets'] })
                })
              } else if (targetNode.type === 'videoGen') {
                void runVideoNode(targetNode.id, providers, () => {
                  void queryClient.invalidateQueries({ queryKey: ['tasks'] })
                })
              }
            }}
            onDuplicate={() => duplicateNode(targetNode.id)}
            onDelete={() => deleteNode(targetNode.id)}
            onClose={() => setContextMenu(null)}
          />
        )
      })()}
      {connectMenu && (
        <ConnectNodeMenu
          menu={connectMenu}
          onSelect={(modality) => {
            addNodeAtPosition(
              modality,
              { x: connectMenu.flowX, y: connectMenu.flowY },
              connectMenu.peerNodeId && connectMenu.direction !== 'free'
                ? {
                    peerNodeId: connectMenu.peerNodeId,
                    direction: connectMenu.direction,
                  }
                : undefined,
            )
            setConnectMenu(null)
          }}
          onClose={() => setConnectMenu(null)}
        />
      )}

      <SubjectLibraryModal
        open={subjectsOpen}
        subjects={subjectsQuery.data ?? []}
        onInsertToCanvas={(sub) => {
          if (!sub.assetId || !sub.assetUrl) return
          addAssetNode({
            id: sub.assetId,
            sha256: '',
            mimeType: 'image/png',
            fileName: `@${sub.name}`,
            sizeBytes: 0,
            source: 'subject',
            url: sub.assetUrl,
            createdAt: sub.createdAt,
          })
          switchView('canvas')
        }}
        onClose={() => setSubjectsOpen(false)}
      />

      <StoryboardModal
        open={storyboardOpen}
        onClose={() => setStoryboardOpen(false)}
      />

      <MediaLightbox />
    </div>
  )
}
