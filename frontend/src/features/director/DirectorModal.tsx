import { useEffect, useRef, useState } from 'react'
import {
  Check,
  Loader2,
  MessageSquareText,
  Sparkles,
  Wand2,
  X,
} from 'lucide-react'
import {
  directorClarifyApi,
  directorRefineStreamApi,
  type DirectorQuestion,
  type Provider,
  type RegisteredModel,
  type RouteMode,
} from '../../api/client'
import { Select } from '../../components/Select'
import { useI18nStore, useT } from '../../i18n'

const DIRECTOR_PREF_KEY = 'canvloom.director.llm'

interface DirectorPref {
  routeMode: RouteMode
  providerId: string
  model: string
}

function loadDirectorPref(): DirectorPref {
  try {
    const raw = window.localStorage.getItem(DIRECTOR_PREF_KEY)
    if (raw) return JSON.parse(raw) as DirectorPref
  } catch {
    // ignore
  }
  return { routeMode: 'manual', providerId: '', model: '' }
}

interface DirectorModalProps {
  open: boolean
  initialTab: 'clarify' | 'refine'
  modality: 'video' | 'image'
  initialPrompt: string
  providers: Provider[]
  models: RegisteredModel[]
  onApply: (refinedPrompt: string) => void
  onApplyAndGenerate?: (refinedPrompt: string) => void
  onClose: () => void
}

export function DirectorModal({
  open,
  initialTab,
  modality,
  initialPrompt,
  providers,
  models,
  onApply,
  onApplyAndGenerate,
  onClose,
}: DirectorModalProps) {
  const t = useT()
  const locale = useI18nStore((s) => s.locale)
  const abortRef = useRef<AbortController | null>(null)

  const hasAutoText = models.some((m) => m.enabled && m.modality === 'text')
  const [pref, setPref] = useState<DirectorPref>(() => {
    const loaded = loadDirectorPref()
    if (!loaded.providerId && hasAutoText) {
      return { ...loaded, routeMode: 'auto' }
    }
    return loaded
  })

  const [tab, setTab] = useState<'clarify' | 'refine'>(initialTab)
  const [idea, setIdea] = useState(initialPrompt)
  const [summary, setSummary] = useState('')
  const [questions, setQuestions] = useState<DirectorQuestion[]>([])
  const [selectedAnswers, setSelectedAnswers] = useState<Record<string, string>>({})
  const [extraNote, setExtraNote] = useState('')
  const [refinedPrompt, setRefinedPrompt] = useState('')
  const [loadingClarify, setLoadingClarify] = useState(false)
  const [streamingRefine, setStreamingRefine] = useState(false)
  const [errorMsg, setErrorMsg] = useState('')

  useEffect(() => {
    if (open) {
      setTab(initialTab)
      setIdea(initialPrompt)
      setSummary('')
      setQuestions([])
      setSelectedAnswers({})
      setExtraNote('')
      setRefinedPrompt('')
      setErrorMsg('')
    }
    return () => {
      abortRef.current?.abort()
    }
  }, [open, initialTab, initialPrompt])

  const updatePref = (patch: Partial<DirectorPref>) => {
    setPref((prev) => {
      const next = { ...prev, ...patch }
      try {
        window.localStorage.setItem(DIRECTOR_PREF_KEY, JSON.stringify(next))
      } catch {
        // ignore
      }
      return next
    })
  }

  if (!open) return null

  const effectiveProviderId = pref.providerId || providers[0]?.id || ''
  const activeProvider = providers.find((p) => p.id === effectiveProviderId)
  const textChannel =
    activeProvider?.channels.find(
      (ch) =>
        ch.enabled &&
        (ch.protocolType === 'openai.chat' ||
          ch.protocolType === 'openai.responses' ||
          ch.protocolType === 'anthropic.messages' ||
          ch.protocolType === 'gemini.generate'),
    ) ?? activeProvider?.channels[0]

  const validateDirectorConfig = (): boolean => {
    if (!idea.trim()) {
      setErrorMsg(t('director.needPrompt'))
      return false
    }
    if (pref.routeMode === 'manual' && (!effectiveProviderId || !pref.model.trim())) {
      setErrorMsg(t('director.needModel'))
      return false
    }
    setErrorMsg('')
    return true
  }

  const handleClarify = async () => {
    if (!idea.trim()) {
      setErrorMsg(t('director.needPrompt'))
      return
    }
    // Zero-key local preview fallback when no provider is configured yet
    if (providers.length === 0) {
      setErrorMsg('')
      const isZh = locale === 'zh'
      const mockQs: DirectorQuestion[] =
        modality === 'video'
          ? isZh
            ? [
                { id: 'q1', question: '希望画面采用什么视觉风格？', options: ['写实电影质感', '商业广告棚拍', '二次元国风动画', '赛博霓虹夜景'] },
                { id: 'q2', question: '镜头运动节奏偏向哪种？', options: ['缓慢推近特写', '360° 环绕主体', '固定机位微动', '航拍大景拉远'] },
                { id: 'q3', question: '整体光线与氛围如何设定？', options: ['清晨柔和自然光', '黄金日落逆光', '高对比暗调棚光', '梦幻雾气丁达尔光'] },
              ]
            : [
                { id: 'q1', question: 'What visual style fits best?', options: ['Cinematic Realism', 'Commercial Studio', 'Stylized 3D', 'Cyberpunk Neon'] },
                { id: 'q2', question: 'Preferred camera movement?', options: ['Slow Dolly Push-In', '360° Orbit', 'Locked Tripod', 'Aerial Pull-Back'] },
                { id: 'q3', question: 'Lighting & mood?', options: ['Soft Morning Light', 'Golden Hour Backlight', 'Moody High-Contrast', 'Volumetric Mist'] },
              ]
          : isZh
            ? [
                { id: 'q1', question: '这张图的主要用途与风格是？', options: ['电商高级商品详情图', '电影感宣传海报', '极简杂志摄影风', '精致插画/概念艺术'] },
                { id: 'q2', question: '主体构图与景别偏好？', options: ['居中主体特写', '三分法留白构图（方便加文案）', '微距细节质感', '广角宏大场景'] },
                { id: 'q3', question: '光线与色调氛围？', options: ['干净自然日光', '温暖黄金时刻', '高级冷暖轮廓光', '柔和莫兰迪棚拍光'] },
              ]
            : [
                { id: 'q1', question: 'What style and purpose fits best?', options: ['Commercial Product Shot', 'Cinematic Poster', 'Editorial Photography', 'Concept Illustration'] },
                { id: 'q2', question: 'Preferred framing & composition?', options: ['Centered Hero Shot', 'Rule-of-Thirds Copy Space', 'Macro Detail', 'Wide Establishing'] },
                { id: 'q3', question: 'Lighting & color mood?', options: ['Clean Natural Daylight', 'Warm Golden Hour', 'Dramatic Rim Light', 'Soft Studio Pastel'] },
              ]
      setSummary(
        isZh
          ? `已根据「${idea.trim().slice(0, 28)}」为你整理了 3 个关键确认点（免 Key 演示模式）：`
          : `3 quick questions to lock in "${idea.trim().slice(0, 28)}" (Zero-Key Demo):`,
      )
      setQuestions(mockQs)
      const defaults: Record<string, string> = {}
      for (const q of mockQs) {
        if (q.options[0]) defaults[q.id] = q.options[0]
      }
      setSelectedAnswers(defaults)
      return
    }
    if (!validateDirectorConfig()) return
    setLoadingClarify(true)
    setErrorMsg('')
    setSummary('')
    setQuestions([])
    setSelectedAnswers({})
    try {
      const res = await directorClarifyApi({
        modality,
        prompt: idea.trim(),
        language: locale,
        routeMode: pref.routeMode,
        providerId: effectiveProviderId,
        channelId: textChannel?.id,
        model: pref.model.trim(),
      })
      setSummary(res.summary)
      setQuestions(res.questions ?? [])
      const defaults: Record<string, string> = {}
      for (const q of res.questions ?? []) {
        if (q.options?.[0]) defaults[q.id] = q.options[0]
      }
      setSelectedAnswers(defaults)
    } catch (err) {
      setErrorMsg((err as Error).message)
    } finally {
      setLoadingClarify(false)
    }
  }

  const handleRefine = async (includeAnswers: boolean) => {
    if (!idea.trim()) {
      setErrorMsg(t('director.needPrompt'))
      return
    }
    if (providers.length === 0) {
      setErrorMsg('')
      const chosen = includeAnswers
        ? questions
            .map((q) => selectedAnswers[q.id])
            .filter(Boolean)
            .join('，')
        : ''
      const extra = extraNote.trim()
      const parts = [idea.trim(), chosen, extra].filter(Boolean)
      const suffix =
        locale === 'zh'
          ? '，85mm 定焦镜头，细腻材质与真实光影层次，超清商业级画质'
          : ', 85mm prime lens, refined textures and realistic lighting depth, ultra-high commercial quality'
      setRefinedPrompt(parts.join('，') + suffix)
      return
    }
    if (!validateDirectorConfig()) return
    abortRef.current?.abort()
    const controller = new AbortController()
    abortRef.current = controller

    setStreamingRefine(true)
    setErrorMsg('')
    setRefinedPrompt('')

    const answers = includeAnswers
      ? questions
          .map((q) => ({
            question: q.question,
            answer: selectedAnswers[q.id] ?? '',
          }))
          .filter((a) => a.answer)
      : []

    let acc = ''
    try {
      await directorRefineStreamApi({
        modality,
        prompt: idea.trim(),
        language: locale,
        answers,
        extraNote: extraNote.trim(),
        routeMode: pref.routeMode,
        providerId: effectiveProviderId,
        channelId: textChannel?.id,
        model: pref.model.trim(),
        signal: controller.signal,
        onDelta: (delta) => {
          acc += delta
          setRefinedPrompt(acc)
        },
        onDone: (payload) => {
          if (payload.text) setRefinedPrompt(payload.text)
        },
        onError: (msg) => setErrorMsg(msg),
      })
    } catch (err) {
      if ((err as Error).name !== 'AbortError') {
        setErrorMsg((err as Error).message)
      }
    } finally {
      setStreamingRefine(false)
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4 backdrop-blur-sm"
      style={{ backgroundColor: 'var(--cv-overlay)' }}
    >
      <div className="flex max-h-[88vh] w-full max-w-2xl flex-col overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-surface)] shadow-2xl">
        {/* Header */}
        <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-5 py-3.5">
          <div className="flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-[var(--cv-accent)]" />
            <div>
              <h2 className="text-sm font-semibold text-[var(--cv-text)]">
                {t('director.title')}
              </h2>
              <p className="text-[11px] text-[var(--cv-text-muted)]">
                {t('director.subtitle')}
              </p>
            </div>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded p-1 text-[var(--cv-text-muted)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="flex-1 space-y-4 overflow-y-auto p-5">
          {/* Transparent BYOK Director LLM Config */}
          <div className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-3">
            <div className="mb-2 flex items-center justify-between gap-2">
              <span className="text-[11px] font-medium text-[var(--cv-text-muted)]">
                {t('director.llmLabel')}
              </span>
              <div className="flex items-center gap-1 rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] p-0.5 text-[11px]">
                {(['manual', 'auto'] as RouteMode[]).map((m) => (
                  <button
                    key={m}
                    type="button"
                    onClick={() => updatePref({ routeMode: m })}
                    className={`rounded px-2 py-0.5 font-medium transition ${
                      pref.routeMode === m
                        ? 'bg-[var(--cv-card)] text-[var(--cv-text)]'
                        : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                    }`}
                  >
                    {m === 'manual' ? t('route.manual') : t('route.auto')}
                  </button>
                ))}
              </div>
            </div>

            {pref.routeMode === 'manual' ? (
              <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                <Select
                  value={effectiveProviderId}
                  placeholder={t('inspector.provider')}
                  options={providers.map((p) => ({
                    value: p.id,
                    label: p.name,
                    description: p.hasCredential
                      ? p.credentialHint
                      : t('inspector.noKey'),
                  }))}
                  onChange={(providerId) => updatePref({ providerId })}
                />
                <input
                  type="text"
                  value={pref.model}
                  onChange={(e) => updatePref({ model: e.target.value })}
                  placeholder={t('inspector.modelPlaceholder')}
                  className="h-9 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                />
              </div>
            ) : (
              <div className="text-[11px] text-[var(--cv-text-muted)]">
                {hasAutoText
                  ? t('route.autoHint')
                  : t('director.needModel')}
              </div>
            )}
          </div>

          {/* Mode Tabs */}
          <div className="grid grid-cols-2 gap-1.5 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] p-1">
            <button
              type="button"
              onClick={() => setTab('clarify')}
              className={`inline-flex items-center justify-center gap-1.5 rounded-md py-1.5 text-xs font-medium transition ${
                tab === 'clarify'
                  ? 'bg-[var(--cv-card)] text-[var(--cv-text)] shadow-xs'
                  : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
              }`}
            >
              <MessageSquareText className="h-3.5 w-3.5" />
              <span>{t('director.tabClarify')}</span>
            </button>
            <button
              type="button"
              onClick={() => setTab('refine')}
              className={`inline-flex items-center justify-center gap-1.5 rounded-md py-1.5 text-xs font-medium transition ${
                tab === 'refine'
                  ? 'bg-[var(--cv-card)] text-[var(--cv-text)] shadow-xs'
                  : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
              }`}
            >
              <Wand2 className="h-3.5 w-3.5" />
              <span>{t('director.tabRefine')}</span>
            </button>
          </div>

          {/* Original Idea */}
          <div>
            <label className="mb-1 block text-[11px] font-medium text-[var(--cv-text-muted)]">
              {t('director.originalPrompt')}
            </label>
            <textarea
              rows={3}
              value={idea}
              onChange={(e) => setIdea(e.target.value)}
              placeholder={t('director.originalPlaceholder')}
              className="w-full resize-y rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-2 text-xs leading-relaxed text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
            />
          </div>

          {errorMsg && (
            <div className="rounded-md border border-rose-500/35 bg-rose-500/10 px-3 py-2 text-xs text-rose-500">
              {errorMsg}
            </div>
          )}

          {/* Clarify Flow */}
          {tab === 'clarify' && (
            <div className="space-y-3">
              <button
                type="button"
                disabled={loadingClarify}
                onClick={() => void handleClarify()}
                className="inline-flex items-center gap-1.5 rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-3 py-1.5 text-xs font-medium text-[var(--cv-accent-text)] transition hover:opacity-85 disabled:opacity-60"
              >
                {loadingClarify ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                ) : (
                  <MessageSquareText className="h-3.5 w-3.5" />
                )}
                <span>
                  {loadingClarify
                    ? t('director.clarifying')
                    : t('director.startClarify')}
                </span>
              </button>

              {questions.length > 0 && (
                <div className="space-y-3 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-4">
                  {summary && (
                    <p className="text-xs font-medium text-[var(--cv-text-secondary)]">
                      {summary}
                    </p>
                  )}

                  {questions.map((q) => (
                    <div key={q.id} className="space-y-1.5">
                      <div className="text-xs font-medium text-[var(--cv-text)]">
                        {q.question}
                      </div>
                      <div className="flex flex-wrap gap-1.5">
                        {q.options.map((opt) => {
                          const active = selectedAnswers[q.id] === opt
                          return (
                            <button
                              key={opt}
                              type="button"
                              onClick={() =>
                                setSelectedAnswers((prev) => ({
                                  ...prev,
                                  [q.id]: opt,
                                }))
                              }
                              className={`rounded-full border px-2.5 py-1 text-[11px] font-medium transition ${
                                active
                                  ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                                  : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:text-[var(--cv-text)]'
                              }`}
                            >
                              {opt}
                            </button>
                          )
                        })}
                      </div>
                    </div>
                  ))}

                  <div>
                    <label className="mb-1 block text-[11px] text-[var(--cv-text-muted)]">
                      {t('director.extraNote')}
                    </label>
                    <input
                      type="text"
                      value={extraNote}
                      onChange={(e) => setExtraNote(e.target.value)}
                      placeholder={t('director.extraNotePlaceholder')}
                      className="h-8 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                    />
                  </div>

                  <button
                    type="button"
                    disabled={streamingRefine}
                    onClick={() => void handleRefine(true)}
                    className="inline-flex items-center gap-1.5 rounded-md bg-[var(--cv-accent)] px-3 py-1.5 text-xs font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)] disabled:opacity-60"
                  >
                    {streamingRefine ? (
                      <Loader2 className="h-3.5 w-3.5 animate-spin" />
                    ) : (
                      <Sparkles className="h-3.5 w-3.5" />
                    )}
                    <span>
                      {streamingRefine
                        ? t('director.refining')
                        : t('director.synthesize')}
                    </span>
                  </button>
                </div>
              )}
            </div>
          )}

          {/* Quick Refine Flow */}
          {tab === 'refine' && (
            <div>
              <button
                type="button"
                disabled={streamingRefine}
                onClick={() => void handleRefine(false)}
                className="inline-flex items-center gap-1.5 rounded-md bg-[var(--cv-accent)] px-3 py-1.5 text-xs font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)] disabled:opacity-60"
              >
                {streamingRefine ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                ) : (
                  <Wand2 className="h-3.5 w-3.5" />
                )}
                <span>
                  {streamingRefine
                    ? t('director.refining')
                    : t('director.startRefine')}
                </span>
              </button>
            </div>
          )}

          {/* Refined Prompt Output */}
          {(refinedPrompt || streamingRefine) && (
            <div className="space-y-2 rounded-lg border border-[var(--cv-accent-border)] bg-[var(--cv-card)] p-3.5">
              <div className="flex items-center justify-between">
                <span className="text-[11px] font-semibold text-[var(--cv-accent-text)]">
                  {t('director.refinedResult')}
                </span>
                {streamingRefine && (
                  <Loader2 className="h-3.5 w-3.5 animate-spin text-[var(--cv-accent)]" />
                )}
              </div>
              <textarea
                rows={4}
                value={refinedPrompt}
                onChange={(e) => setRefinedPrompt(e.target.value)}
                className="w-full resize-y rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-2 text-xs leading-relaxed text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
              />
              <div className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  disabled={!refinedPrompt.trim() || streamingRefine}
                  onClick={() => {
                    onApply(refinedPrompt.trim())
                    onClose()
                  }}
                  className="inline-flex items-center gap-1.5 rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-3 py-1.5 text-xs font-medium text-[var(--cv-text)] transition hover:bg-[var(--cv-hover)] disabled:opacity-60"
                >
                  <Check className="h-3.5 w-3.5" />
                  <span>{t('director.apply')}</span>
                </button>
                {onApplyAndGenerate && (
                  <button
                    type="button"
                    disabled={!refinedPrompt.trim() || streamingRefine}
                    onClick={() => {
                      const finalText = refinedPrompt.trim()
                      onApplyAndGenerate(finalText)
                      onClose()
                    }}
                    className="inline-flex items-center gap-1.5 rounded-md bg-[var(--cv-accent)] px-3.5 py-1.5 text-xs font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)] disabled:opacity-60"
                  >
                    <Sparkles className="h-3.5 w-3.5" />
                    <span>{t('director.applyAndRun')}</span>
                  </button>
                )}
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
