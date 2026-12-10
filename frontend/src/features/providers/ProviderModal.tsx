import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  CheckCircle2,
  KeyRound,
  Loader2,
  PlugZap,
  Plus,
  Trash2,
  X,
  XCircle,
} from 'lucide-react'
import {
  createProvider,
  deleteProvider,
  previewEndpointUrl,
  testProviderChannel,
  type Provider,
  type TestConnectionResult,
  type URLMode,
} from '../../api/client'
import { useT } from '../../i18n'

interface ProviderModalProps {
  open: boolean
  providers: Provider[]
  onClose: () => void
}

export function ProviderModal({ open, providers, onClose }: ProviderModalProps) {
  const t = useT()
  const queryClient = useQueryClient()
  const [name, setName] = useState('')
  const [baseUrl, setBaseUrl] = useState('')
  const [baseUrlPlaceholder, setBaseUrlPlaceholder] = useState('https://api.openai.com')
  const [apiKey, setApiKey] = useState('')
  const [baseUrlMode, setBaseUrlMode] = useState<URLMode>('root')
  const [enabledProtos, setEnabledProtos] = useState<string[]>([
    'openai.chat',
    'openai.images.generate',
    'openai.audio.speech',
    'openai.videos',
  ])
  const [formError, setFormError] = useState('')
  const [testResults, setTestResults] = useState<
    Record<string, TestConnectionResult>
  >({})
  const [testingChannelId, setTestingChannelId] = useState<string | null>(null)

  const createMut = useMutation({
    mutationFn: createProvider,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['providers'] })
      setName('')
      setBaseUrl('')
      setApiKey('')
      setFormError('')
    },
    onError: (err) => setFormError((err as Error).message),
  })

  const deleteMut = useMutation({
    mutationFn: deleteProvider,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['providers'] })
    },
  })

  if (!open) return null

  const toggleProtocol = (proto: string) => {
    setEnabledProtos((prev) => {
      if (prev.includes(proto)) {
        if (prev.length === 1) return prev
        return prev.filter((p) => p !== proto)
      }
      return [...prev, proto]
    })
  }

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (!name.trim() || !baseUrl.trim()) {
      setFormError(t('provider.requiredErr'))
      return
    }
    setFormError('')
    createMut.mutate({
      name: name.trim(),
      baseUrl: baseUrl.trim(),
      apiKey: apiKey.trim() || undefined,
      channels: enabledProtos.map((protocolType) => ({
        protocolType,
        baseUrlMode,
        enabled: true,
      })),
    })
  }

  const handleTest = async (providerId: string, channelId: string) => {
    setTestingChannelId(channelId)
    try {
      const res = await testProviderChannel(providerId, channelId)
      setTestResults((prev) => ({ ...prev, [channelId]: res }))
    } catch (err) {
      setTestResults((prev) => ({
        ...prev,
        [channelId]: {
          ok: false,
          finalUrl: '',
          status: 0,
          latencyMs: 0,
          message: (err as Error).message,
        },
      }))
    } finally {
      setTestingChannelId(null)
    }
  }

  const hasBaseUrl = baseUrl.trim().length > 0

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4 backdrop-blur-sm"
      style={{ backgroundColor: 'var(--cv-overlay)' }}
    >
      <div className="flex max-h-[85vh] w-full max-w-2xl flex-col overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-surface)] shadow-2xl">
        <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-5 py-3.5">
          <div className="flex items-center gap-2">
            <KeyRound className="h-4 w-4 text-[var(--cv-accent)]" />
            <h2 className="text-sm font-semibold text-[var(--cv-text)]">
              {t('provider.modalTitle')}
            </h2>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded p-1 text-[var(--cv-text-muted)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="flex-1 space-y-5 overflow-y-auto p-5">
          {/* Add Provider Form */}
          <form
            onSubmit={handleSubmit}
            className="space-y-3 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-4"
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="text-xs font-semibold text-[var(--cv-text)]">
                {t('provider.addTitle')}
              </div>
              <div className="flex items-center gap-1.5 text-[11px]">
                <span className="text-[var(--cv-text-muted)]">{t('provider.presets')}</span>
                {(
                  [
                    {
                      label: 'OpenAI',
                      placeholder: 'https://api.openai.com',
                      protos: ['openai.chat', 'openai.responses', 'openai.images.generate', 'openai.audio.speech', 'openai.videos'],
                    },
                    {
                      label: 'Anthropic',
                      placeholder: 'https://api.anthropic.com',
                      protos: ['anthropic.messages'],
                    },
                    {
                      label: 'Gemini',
                      placeholder: 'https://generativelanguage.googleapis.com',
                      protos: ['gemini.generate'],
                    },
                    {
                      label: 'fal.ai',
                      placeholder: 'https://queue.fal.run',
                      protos: ['fal.queue'],
                    },
                  ] as const
                ).map((preset) => (
                  <button
                    key={preset.label}
                    type="button"
                    onClick={() => {
                      setBaseUrlPlaceholder(preset.placeholder)
                      setBaseUrlMode('root')
                      setEnabledProtos([...preset.protos])
                    }}
                    className="rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-0.5 text-[10px] font-medium text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
                  >
                    {preset.label}
                  </button>
                ))}
              </div>
            </div>

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label className="mb-1 block text-[11px] text-[var(--cv-text-muted)]">
                  {t('provider.name')}
                </label>
                <input
                  type="text"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder={t('provider.namePlaceholder')}
                  className="h-9 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[11px] text-[var(--cv-text-muted)]">
                  {t('provider.apiKey')}
                </label>
                <input
                  type="password"
                  value={apiKey}
                  onChange={(e) => setApiKey(e.target.value)}
                  placeholder={t('provider.apiKeyPlaceholder')}
                  className="h-9 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                />
              </div>
            </div>

            <div>
              <label className="mb-1 block text-[11px] text-[var(--cv-text-muted)]">
                {t('provider.baseUrl')}
              </label>
              <input
                type="text"
                value={baseUrl}
                onChange={(e) => setBaseUrl(e.target.value)}
                placeholder={baseUrlPlaceholder}
                className="h-9 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
              />
            </div>

            <div>
              <label className="mb-1.5 block text-[11px] text-[var(--cv-text-muted)]">
                {t('provider.urlMode')}
              </label>
              <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
                {(
                  [
                    {
                      value: 'root' as URLMode,
                      title: t('provider.modeRootTitle'),
                      desc: t('provider.modeRootDesc'),
                    },
                    {
                      value: 'prefix' as URLMode,
                      title: t('provider.modePrefixTitle'),
                      desc: t('provider.modePrefixDesc'),
                    },
                    {
                      value: 'custom' as URLMode,
                      title: t('provider.modeCustomTitle'),
                      desc: t('provider.modeCustomDesc'),
                    },
                  ] as const
                ).map((item) => {
                  const active = baseUrlMode === item.value
                  return (
                    <button
                      key={item.value}
                      type="button"
                      onClick={() => setBaseUrlMode(item.value)}
                      className={`flex flex-col items-start rounded-md border px-3 py-2 text-left transition ${
                        active
                          ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-text)]'
                          : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:border-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                      }`}
                    >
                      <span className="text-xs font-medium">{item.title}</span>
                      <span
                        className={`mt-0.5 truncate font-mono text-[10px] ${
                          active
                            ? 'text-[var(--cv-accent-text)]'
                            : 'text-[var(--cv-text-muted)]'
                        }`}
                      >
                        {item.desc}
                      </span>
                    </button>
                  )
                })}
              </div>
            </div>

            <div>
              <label className="mb-1.5 block text-[11px] text-[var(--cv-text-muted)]">
                {t('provider.protocols')}
              </label>
              <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
                {(
                  [
                    { id: 'openai.chat', label: t('provider.protoChat') },
                    { id: 'openai.responses', label: t('provider.protoResponses') },
                    { id: 'anthropic.messages', label: t('provider.protoAnthropic') },
                    { id: 'gemini.generate', label: t('provider.protoGemini') },
                    { id: 'openai.images.generate', label: t('provider.protoImage') },
                    { id: 'openai.audio.speech', label: t('provider.protoAudio') },
                    { id: 'openai.videos', label: t('provider.protoVideo') },
                    { id: 'fal.queue', label: t('provider.protoFal') },
                  ] as const
                ).map((item) => {
                  const active = enabledProtos.includes(item.id)
                  return (
                    <button
                      key={item.id}
                      type="button"
                      onClick={() => toggleProtocol(item.id)}
                      className={`rounded-md border px-2.5 py-1.5 text-left text-xs font-medium transition ${
                        active
                          ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                          : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                      }`}
                    >
                      {item.label}
                    </button>
                  )
                })}
              </div>
            </div>

            <div className="space-y-1 break-all rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 font-mono text-[11px] text-[var(--cv-text-muted)]">
              {enabledProtos.map((proto) => (
                <div key={proto}>
                  <span>{t('provider.finalUrl')}</span>
                  <span
                    className={
                      hasBaseUrl
                        ? 'text-[var(--cv-accent-text)]'
                        : 'text-[var(--cv-text-muted)] opacity-75'
                    }
                  >
                    {previewEndpointUrl(
                      hasBaseUrl ? baseUrl : baseUrlPlaceholder,
                      baseUrlMode,
                      proto,
                    ) || '—'}
                  </span>
                </div>
              ))}
            </div>

            {formError && <p className="text-xs text-rose-500">{formError}</p>}

            <button
              type="submit"
              disabled={createMut.isPending}
              className="inline-flex items-center gap-1.5 rounded-md bg-[var(--cv-accent)] px-3 py-1.5 text-xs font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)] disabled:opacity-60"
            >
              {createMut.isPending ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Plus className="h-3.5 w-3.5" />
              )}
              <span>{t('provider.save')}</span>
            </button>
          </form>

          {/* Existing Providers */}
          <div className="space-y-2.5">
            <div className="text-xs font-semibold text-[var(--cv-text-secondary)]">
              {t('provider.configured')} ({providers.length})
            </div>
            {providers.length === 0 && (
              <div className="rounded-lg border border-dashed border-[var(--cv-border)] bg-[var(--cv-card)] p-6 text-center text-xs text-[var(--cv-text-muted)]">
                {t('provider.empty')}
              </div>
            )}
            {providers.map((p) => (
              <div
                key={p.id}
                className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-3.5"
              >
                <div className="flex items-start justify-between gap-3">
                  <div>
                    <div className="flex items-center gap-2">
                      <span className="text-xs font-semibold text-[var(--cv-text)]">
                        {p.name}
                      </span>
                      <span className="rounded bg-[var(--cv-hover)] px-1.5 py-0.5 font-mono text-[10px] text-[var(--cv-text-muted)]">
                        {p.hasCredential
                          ? p.credentialHint
                          : t('provider.noApiKey')}
                      </span>
                    </div>
                    <div className="mt-0.5 font-mono text-[11px] text-[var(--cv-text-muted)]">
                      {p.baseUrl}
                    </div>
                  </div>
                  <button
                    type="button"
                    onClick={() => deleteMut.mutate(p.id)}
                    className="rounded p-1.5 text-[var(--cv-text-muted)] transition hover:bg-rose-500/10 hover:text-rose-500"
                    title={t('provider.delete')}
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </button>
                </div>

                <div className="mt-3 space-y-2">
                  {p.channels.map((ch) => {
                    const test = testResults[ch.id]
                    const isTesting = testingChannelId === ch.id
                    return (
                      <div
                        key={ch.id}
                        className="rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5"
                      >
                        <div className="flex items-center justify-between gap-2">
                          <div className="min-w-0">
                            <div className="flex items-center gap-1.5 text-[11px]">
                              <span className="font-medium text-[var(--cv-accent-text)]">
                                {ch.protocolType}
                              </span>
                              <span className="rounded bg-[var(--cv-hover)] px-1 text-[10px] text-[var(--cv-text-muted)]">
                                {ch.baseUrlMode}
                              </span>
                            </div>
                            <div className="truncate font-mono text-[10px] text-[var(--cv-text-muted)]">
                              {ch.finalUrl}
                            </div>
                          </div>
                          <button
                            type="button"
                            disabled={isTesting}
                            onClick={() => void handleTest(p.id, ch.id)}
                            className="inline-flex shrink-0 items-center gap-1 rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 py-1 text-[11px] text-[var(--cv-text)] transition hover:bg-[var(--cv-hover)]"
                          >
                            {isTesting ? (
                              <Loader2 className="h-3 w-3 animate-spin" />
                            ) : (
                              <PlugZap className="h-3 w-3" />
                            )}
                            <span>{t('provider.test')}</span>
                          </button>
                        </div>

                        {test && (
                          <div
                            className={`mt-2 flex items-center gap-1.5 text-[11px] ${
                              test.ok
                                ? 'text-[var(--cv-accent-text)]'
                                : 'text-rose-500'
                            }`}
                          >
                            {test.ok ? (
                              <CheckCircle2 className="h-3.5 w-3.5 shrink-0" />
                            ) : (
                              <XCircle className="h-3.5 w-3.5 shrink-0" />
                            )}
                            <span className="truncate">
                              {test.message}
                              {test.latencyMs > 0 ? ` (${test.latencyMs}ms)` : ''}
                            </span>
                          </div>
                        )}
                      </div>
                    )
                  })}
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}
