import { useEffect, useState } from 'react'
import {
  ArrowRight,
  Film,
  Image as ImageIcon,
  Layers,
  Loader2,
  Mic,
  Play,
  Sparkles,
  Type,
  Wand2,
  X,
} from 'lucide-react'
import {
  agentPlanWorkflowApi,
  type AgentWorkflowPlan,
  type AssetItem,
  type Provider,
  type RegisteredModel,
  type RouteMode,
} from '../../api/client'
import { Select } from '../../components/Select'
import { useI18nStore, useT } from '../../i18n'
import { buildDemoAgentPlan } from './planUtils'

const AGENT_PREF_KEY = 'canvloom.agent.llm'

interface AgentPref {
  routeMode: RouteMode
  providerId: string
  model: string
}

function loadAgentPref(): AgentPref {
  try {
    const raw = window.localStorage.getItem(AGENT_PREF_KEY)
    if (raw) return JSON.parse(raw) as AgentPref
  } catch {
    // ignore
  }
  return { routeMode: 'manual', providerId: '', model: '' }
}

interface AgentPlanModalProps {
  open: boolean
  initialGoal?: string
  refAsset?: AssetItem | null
  providers: Provider[]
  models: RegisteredModel[]
  onBuildOnCanvas: (plan: AgentWorkflowPlan, autoRun: boolean) => void
  onClose: () => void
}

export function AgentPlanModal({
  open,
  initialGoal = '',
  refAsset = null,
  providers,
  models,
  onBuildOnCanvas,
  onClose,
}: AgentPlanModalProps) {
  const t = useT()
  const locale = useI18nStore((s) => s.locale)

  const hasAutoText = models.some((m) => m.enabled && m.modality === 'text')
  const [pref, setPref] = useState<AgentPref>(() => {
    const loaded = loadAgentPref()
    if (!loaded.providerId && hasAutoText) {
      return { ...loaded, routeMode: 'auto' }
    }
    return loaded
  })

  const [goal, setGoal] = useState(initialGoal)
  const [shotCount, setShotCount] = useState('3')
  const [aspectRatio, setAspectRatio] = useState('16:9')
  const [includeVideo, setIncludeVideo] = useState(true)
  const [includeAudio, setIncludeAudio] = useState(true)
  const [loading, setLoading] = useState(false)
  const [errorMsg, setErrorMsg] = useState('')
  const [plan, setPlan] = useState<AgentWorkflowPlan | null>(null)

  useEffect(() => {
    if (open) {
      if (initialGoal) setGoal(initialGoal)
      setErrorMsg('')
    }
  }, [open, initialGoal])

  if (!open) return null

  const updatePref = (patch: Partial<AgentPref>) => {
    setPref((prev) => {
      const next = { ...prev, ...patch }
      try {
        window.localStorage.setItem(AGENT_PREF_KEY, JSON.stringify(next))
      } catch {
        // ignore
      }
      return next
    })
  }

  const enabledProviders = providers.filter((p) => p.enabled)
  const effectiveProviderId = pref.providerId || enabledProviders[0]?.id || ''
  const activeProvider = enabledProviders.find((p) => p.id === effectiveProviderId)
  const textChannel =
    activeProvider?.channels.find(
      (ch) =>
        ch.enabled &&
        (ch.protocolType === 'openai.chat' ||
          ch.protocolType === 'openai.responses' ||
          ch.protocolType === 'anthropic.messages' ||
          ch.protocolType === 'gemini.generate'),
    ) ?? activeProvider?.channels[0]

  const handlePlan = async () => {
    if (!goal.trim()) {
      setErrorMsg(t('agent.needGoal'))
      return
    }
    setErrorMsg('')

    // Zero-key local fallback when no provider is configured yet
    if (enabledProviders.length === 0) {
      setLoading(true)
      await new Promise((r) => window.setTimeout(r, 420))
      const demo = buildDemoAgentPlan({
        goal: goal.trim(),
        language: locale,
        shotCount: Number(shotCount) || 3,
        includeVideo,
        includeAudio,
        aspectRatio,
      })
      setPlan(demo)
      setLoading(false)
      return
    }

    if (pref.routeMode === 'manual' && (!effectiveProviderId || !pref.model.trim())) {
      setErrorMsg(t('director.needModel'))
      return
    }

    setLoading(true)
    try {
      const res = await agentPlanWorkflowApi({
        goal: goal.trim(),
        language: locale,
        shotCount: Number(shotCount) || 3,
        includeVideo,
        includeAudio,
        aspectRatio,
        routeMode: pref.routeMode,
        providerId: effectiveProviderId,
        channelId: textChannel?.id,
        model: pref.model.trim(),
      })
      setPlan(res)
    } catch (err) {
      setErrorMsg((err as Error).message || 'Agent planning failed')
    } finally {
      setLoading(false)
    }
  }

  const iconForType = (type: AgentWorkflowPlan['nodes'][number]['type']) => {
    if (type === 'textGen') return <Type className="h-3.5 w-3.5 text-emerald-500" />
    if (type === 'imageGen') return <ImageIcon className="h-3.5 w-3.5 text-sky-500" />
    if (type === 'videoGen') return <Film className="h-3.5 w-3.5 text-violet-500" />
    return <Mic className="h-3.5 w-3.5 text-amber-500" />
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-xs"
      onClick={onClose}
    >
      <div
        className="flex max-h-[88vh] w-full max-w-2xl flex-col overflow-hidden rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-surface)] shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Header */}
        <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-5 py-3.5">
          <div className="flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-[var(--cv-accent)]" />
            <div>
              <h2 className="text-sm font-semibold text-[var(--cv-text)]">
                {t('agent.title')}
              </h2>
              <p className="text-[11px] text-[var(--cv-text-muted)]">
                {t('agent.subtitle')}
              </p>
            </div>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded-md p-1 text-[var(--cv-text-muted)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {/* Body */}
        <div className="flex-1 space-y-4 overflow-y-auto p-5">
          {/* Optional LLM config row when providers exist */}
          {enabledProviders.length > 0 && (
            <div className="grid grid-cols-3 gap-2 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5">
              <Select
                value={pref.routeMode}
                options={[
                  { value: 'manual', label: t('route.manual') },
                  { value: 'auto', label: t('route.auto') },
                ]}
                onChange={(v) => updatePref({ routeMode: v as RouteMode })}
              />
              {pref.routeMode === 'manual' ? (
                <>
                  <Select
                    value={effectiveProviderId}
                    options={enabledProviders.map((p) => ({
                      value: p.id,
                      label: p.name,
                    }))}
                    onChange={(v) => updatePref({ providerId: v })}
                  />
                  <input
                    type="text"
                    value={pref.model}
                    onChange={(e) => updatePref({ model: e.target.value })}
                    placeholder={t('inspector.modelPlaceholder')}
                    className="h-9 rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 font-mono text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                  />
                </>
              ) : (
                <div className="col-span-2 flex items-center text-[11px] text-[var(--cv-text-muted)]">
                  {t('route.autoHint')}
                </div>
              )}
            </div>
          )}

          {/* Goal Input */}
          <div>
            <label className="mb-1.5 block text-[11px] font-medium text-[var(--cv-text-muted)]">
              {t('agent.goalLabel')}
            </label>
            <textarea
              rows={3}
              value={goal}
              onChange={(e) => setGoal(e.target.value)}
              placeholder={t('agent.goalPlaceholder')}
              className="w-full resize-none rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] px-3 py-2 text-xs leading-relaxed text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
            />
          </div>

          {/* Options Row */}
          <div className="flex flex-wrap items-center justify-between gap-2.5">
            <div className="flex flex-wrap items-center gap-2">
              <div className="w-28">
                <Select
                  value={shotCount}
                  options={[
                    { value: '2', label: `2 ${t('agent.shotsUnit')}` },
                    { value: '3', label: `3 ${t('agent.shotsUnit')}` },
                    { value: '4', label: `4 ${t('agent.shotsUnit')}` },
                  ]}
                  onChange={setShotCount}
                />
              </div>
              <div className="w-28">
                <Select
                  value={aspectRatio}
                  options={[
                    { value: '16:9', label: t('aspect.16_9') },
                    { value: '9:16', label: t('aspect.9_16') },
                    { value: '1:1', label: t('aspect.1_1') },
                  ]}
                  onChange={setAspectRatio}
                />
              </div>
              <button
                type="button"
                onClick={() => setIncludeVideo((v) => !v)}
                className={`inline-flex h-9 items-center gap-1.5 rounded-lg border px-2.5 text-xs font-medium transition ${
                  includeVideo
                    ? 'border-violet-500/40 bg-violet-500/15 text-violet-600 dark:text-violet-400'
                    : 'border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-muted)]'
                }`}
              >
                <Film className="h-3.5 w-3.5" />
                <span>{t('agent.includeVideo')}</span>
              </button>
              <button
                type="button"
                onClick={() => setIncludeAudio((v) => !v)}
                className={`inline-flex h-9 items-center gap-1.5 rounded-lg border px-2.5 text-xs font-medium transition ${
                  includeAudio
                    ? 'border-amber-500/40 bg-amber-500/15 text-amber-600 dark:text-amber-400'
                    : 'border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-muted)]'
                }`}
              >
                <Mic className="h-3.5 w-3.5" />
                <span>{t('agent.includeAudio')}</span>
              </button>
            </div>

            <button
              type="button"
              disabled={loading || !goal.trim()}
              onClick={() => void handlePlan()}
              className="inline-flex h-9 items-center gap-1.5 rounded-xl bg-[var(--cv-accent)] px-4 text-xs font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)] disabled:opacity-50"
            >
              {loading ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Wand2 className="h-3.5 w-3.5" />
              )}
              <span>{loading ? t('agent.planning') : t('agent.generatePlan')}</span>
            </button>
          </div>

          {errorMsg && (
            <div className="rounded-xl bg-rose-500/10 px-3 py-2 text-xs text-rose-500">
              {errorMsg}
            </div>
          )}

          {/* Generated Plan Preview */}
          {plan && (
            <div className="space-y-3 rounded-2xl border border-[var(--cv-accent-border)] bg-[var(--cv-card)] p-4">
              <div className="flex items-start justify-between gap-3">
                <div>
                  <div className="flex items-center gap-2">
                    <h3 className="text-sm font-semibold text-[var(--cv-text)]">
                      {plan.title}
                    </h3>
                    <span className="rounded bg-[var(--cv-accent-soft)] px-1.5 py-0.5 font-mono text-[10px] font-medium text-[var(--cv-accent-text)]">
                      {plan.nodes.length + (refAsset ? 1 : 0)} {t('projects.nodesCount')}
                    </span>
                  </div>
                  <p className="mt-1 text-xs text-[var(--cv-text-secondary)]">
                    {plan.summary}
                  </p>
                  {plan.styleGuide && (
                    <p className="mt-1 text-[11px] text-[var(--cv-text-muted)]">
                      {t('agent.styleGuide')}: {plan.styleGuide}
                    </p>
                  )}
                </div>
              </div>

              <div className="max-h-56 space-y-1.5 overflow-y-auto pr-1">
                {plan.nodes.map((n, idx) => (
                  <div
                    key={n.id}
                    className="rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] px-3 py-2"
                  >
                    <div className="flex items-center gap-2 text-xs font-medium text-[var(--cv-text)]">
                      <span className="font-mono text-[10px] text-[var(--cv-text-muted)]">
                        {idx + 1}.
                      </span>
                      {iconForType(n.type)}
                      <span>{n.label}</span>
                    </div>
                    <p className="mt-1 line-clamp-2 text-[11px] leading-relaxed text-[var(--cv-text-muted)]">
                      {n.prompt}
                    </p>
                  </div>
                ))}
              </div>

              <div className="flex flex-wrap items-center justify-end gap-2 pt-1">
                <button
                  type="button"
                  onClick={() => {
                    onBuildOnCanvas(plan, false)
                    onClose()
                  }}
                  className="inline-flex h-9 items-center gap-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-surface)] px-3.5 text-xs font-medium text-[var(--cv-text)] transition hover:bg-[var(--cv-hover)]"
                >
                  <Layers className="h-3.5 w-3.5 text-[var(--cv-accent)]" />
                  <span>{t('agent.buildOnCanvas')}</span>
                  <ArrowRight className="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  onClick={() => {
                    onBuildOnCanvas(plan, true)
                    onClose()
                  }}
                  className="inline-flex h-9 items-center gap-1.5 rounded-xl bg-[var(--cv-accent)] px-4 text-xs font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)]"
                >
                  <Play className="h-3.5 w-3.5 fill-current" />
                  <span>{t('agent.buildAndRun')}</span>
                </button>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
