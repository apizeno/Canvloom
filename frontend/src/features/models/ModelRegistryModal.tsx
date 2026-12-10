import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Cpu, Loader2, Plus, Trash2, X } from 'lucide-react'
import {
  createModel,
  deleteModel,
  type Provider,
  type RegisteredModel,
} from '../../api/client'
import { Select } from '../../components/Select'
import { useT } from '../../i18n'

interface ModelRegistryModalProps {
  open: boolean
  providers: Provider[]
  models: RegisteredModel[]
  onClose: () => void
  onOpenProviders: () => void
}

export function ModelRegistryModal({
  open,
  providers,
  models,
  onClose,
  onOpenProviders,
}: ModelRegistryModalProps) {
  const t = useT()
  const queryClient = useQueryClient()

  const [providerId, setProviderId] = useState('')
  const [modality, setModality] = useState<'text' | 'image' | 'audio' | 'video'>('text')
  const [providerModelId, setProviderModelId] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [priority, setPriority] = useState('10')
  const [priceIn, setPriceIn] = useState('')
  const [priceOut, setPriceOut] = useState('')
  const [formErr, setFormErr] = useState('')

  const createMut = useMutation({
    mutationFn: createModel,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['models'] })
      setProviderModelId('')
      setDisplayName('')
      setPriceIn('')
      setPriceOut('')
      setFormErr('')
    },
    onError: (err) => setFormErr((err as Error).message),
  })

  const deleteMut = useMutation({
    mutationFn: deleteModel,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['models'] })
    },
  })

  if (!open) return null

  const effectiveProviderId = providerId || providers[0]?.id || ''

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (!effectiveProviderId || !providerModelId.trim()) {
      setFormErr(t('models.requiredErr'))
      return
    }
    setFormErr('')
    createMut.mutate({
      providerId: effectiveProviderId,
      modality,
      providerModelId: providerModelId.trim(),
      displayName: displayName.trim() || undefined,
      priority: Number(priority) || 100,
      priceInputPer1M: Number(priceIn) || 0,
      priceOutputPer1M: Number(priceOut) || 0,
    })
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4 backdrop-blur-sm"
      style={{ backgroundColor: 'var(--cv-overlay)' }}
    >
      <div className="flex max-h-[85vh] w-full max-w-2xl flex-col overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-surface)] shadow-2xl">
        <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-5 py-3.5">
          <div className="flex items-center gap-2">
            <Cpu className="h-4 w-4 text-[var(--cv-accent)]" />
            <h2 className="text-sm font-semibold text-[var(--cv-text)]">
              {t('models.title')}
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
          <form
            onSubmit={handleSubmit}
            className="space-y-3 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-4"
          >
            <div className="text-xs font-semibold text-[var(--cv-text)]">
              {t('models.addTitle')}
            </div>

            {providers.length === 0 ? (
              <button
                type="button"
                onClick={() => {
                  onClose()
                  onOpenProviders()
                }}
                className="w-full rounded-md border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] px-3 py-2.5 text-left text-xs text-[var(--cv-text-muted)] hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
              >
                {t('inspector.addFirstProvider')}
              </button>
            ) : (
              <>
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <div>
                    <label className="mb-1 block text-[11px] text-[var(--cv-text-muted)]">
                      {t('inspector.provider')}
                    </label>
                    <Select
                      value={effectiveProviderId}
                      options={providers.map((p) => ({
                        value: p.id,
                        label: p.name,
                        description: p.hasCredential
                          ? p.credentialHint
                          : t('inspector.noKey'),
                      }))}
                      onChange={setProviderId}
                    />
                  </div>
                  <div>
                    <label className="mb-1 block text-[11px] text-[var(--cv-text-muted)]">
                      {t('models.modality')}
                    </label>
                    <Select
                      value={modality}
                      options={[
                        { value: 'text', label: t('nav.text') },
                        { value: 'image', label: t('nav.image') },
                        { value: 'audio', label: t('nav.audio') },
                        { value: 'video', label: t('nav.video') },
                      ]}
                      onChange={(val) =>
                        setModality(val as 'text' | 'image' | 'audio' | 'video')
                      }
                    />
                  </div>
                </div>

                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <div>
                    <label className="mb-1 block text-[11px] text-[var(--cv-text-muted)]">
                      {t('inspector.modelId')}
                    </label>
                    <input
                      type="text"
                      value={providerModelId}
                      onChange={(e) => setProviderModelId(e.target.value)}
                      placeholder={t('inspector.modelPlaceholder')}
                      className="h-9 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                    />
                  </div>
                  <div>
                    <label className="mb-1 block text-[11px] text-[var(--cv-text-muted)]">
                      {t('models.displayName')}
                    </label>
                    <input
                      type="text"
                      value={displayName}
                      onChange={(e) => setDisplayName(e.target.value)}
                      placeholder={t('models.displayNamePlaceholder')}
                      className="h-9 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                    />
                  </div>
                </div>

                <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                  <div>
                    <label className="mb-1 block text-[11px] text-[var(--cv-text-muted)]">
                      {t('models.priority')}
                    </label>
                    <input
                      type="number"
                      min={1}
                      value={priority}
                      onChange={(e) => setPriority(e.target.value)}
                      className="h-9 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                    />
                  </div>
                  <div>
                    <label className="mb-1 block text-[11px] text-[var(--cv-text-muted)]">
                      {t('models.priceIn')}
                    </label>
                    <input
                      type="number"
                      step="0.01"
                      min={0}
                      value={priceIn}
                      onChange={(e) => setPriceIn(e.target.value)}
                      placeholder="0.00"
                      className="h-9 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                    />
                  </div>
                  <div>
                    <label className="mb-1 block text-[11px] text-[var(--cv-text-muted)]">
                      {t('models.priceOut')}
                    </label>
                    <input
                      type="number"
                      step="0.01"
                      min={0}
                      value={priceOut}
                      onChange={(e) => setPriceOut(e.target.value)}
                      placeholder="0.00"
                      className="h-9 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                    />
                  </div>
                </div>

                {formErr && <p className="text-xs text-rose-500">{formErr}</p>}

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
                  <span>{t('models.save')}</span>
                </button>
              </>
            )}
          </form>

          <div className="space-y-2">
            <div className="text-xs font-semibold text-[var(--cv-text-secondary)]">
              {t('models.registered')} ({models.length})
            </div>
            {models.length === 0 ? (
              <div className="rounded-lg border border-dashed border-[var(--cv-border)] bg-[var(--cv-card)] p-5 text-center text-xs text-[var(--cv-text-muted)]">
                {t('models.empty')}
              </div>
            ) : (
              models.map((m) => (
                <div
                  key={m.id}
                  className="flex items-center justify-between gap-3 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-3.5 py-2.5"
                >
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="rounded bg-[var(--cv-accent-soft)] px-1.5 py-0.5 font-mono text-[10px] font-semibold text-[var(--cv-accent-text)]">
                        P{m.priority}
                      </span>
                      <span className="rounded bg-[var(--cv-hover)] px-1.5 py-0.5 text-[10px] uppercase text-[var(--cv-text-muted)]">
                        {m.modality}
                      </span>
                      <span className="truncate text-xs font-semibold text-[var(--cv-text)]">
                        {m.displayName}
                      </span>
                    </div>
                    <div className="mt-0.5 flex items-center gap-2 font-mono text-[11px] text-[var(--cv-text-muted)]">
                      <span>{m.providerName || m.providerId}</span>
                      <span>·</span>
                      <span>{m.providerModelId}</span>
                      {(m.priceInputPer1M > 0 || m.priceOutputPer1M > 0) && (
                        <>
                          <span>·</span>
                          <span>
                            ${m.priceInputPer1M}/${m.priceOutputPer1M} per 1M
                          </span>
                        </>
                      )}
                    </div>
                  </div>
                  <button
                    type="button"
                    onClick={() => deleteMut.mutate(m.id)}
                    className="rounded p-1.5 text-[var(--cv-text-muted)] transition hover:bg-rose-500/10 hover:text-rose-500"
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </button>
                </div>
              ))
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
