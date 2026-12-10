import { useRef, useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  ImageUp,
  Layers,
  Loader2,
  Plus,
  Sparkles,
  Trash2,
  UserRound,
  X,
} from 'lucide-react'
import {
  createSubject,
  deleteSubject,
  uploadAsset,
  type AssetItem,
  type SubjectItem,
} from '../../api/client'
import { Select } from '../../components/Select'
import { useT } from '../../i18n'
import { useCanvasStore } from '../canvas/store'

interface SubjectLibraryModalProps {
  open: boolean
  subjects: SubjectItem[]
  onInsertToCanvas?: (subject: SubjectItem) => void
  onClose: () => void
}

export function SubjectLibraryModal({
  open,
  subjects,
  onInsertToCanvas,
  onClose,
}: SubjectLibraryModalProps) {
  const t = useT()
  const queryClient = useQueryClient()
  const openLightbox = useCanvasStore((s) => s.openLightbox)
  const fileRef = useRef<HTMLInputElement>(null)

  const [name, setName] = useState('')
  const [kind, setKind] = useState<'character' | 'product' | 'style'>('character')
  const [description, setDescription] = useState('')
  const [uploadedAsset, setUploadedAsset] = useState<AssetItem | null>(null)
  const [uploading, setUploading] = useState(false)
  const [errMsg, setErrMsg] = useState('')

  const createMut = useMutation({
    mutationFn: () =>
      createSubject({
        name: name.trim(),
        kind,
        description: description.trim(),
        assetId: uploadedAsset?.id,
      }),
    onSuccess: () => {
      setName('')
      setDescription('')
      setUploadedAsset(null)
      setErrMsg('')
      void queryClient.invalidateQueries({ queryKey: ['subjects'] })
    },
    onError: (err: Error) => setErrMsg(err.message),
  })

  const deleteMut = useMutation({
    mutationFn: (id: string) => deleteSubject(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['subjects'] })
    },
  })

  if (!open) return null

  const kindLabel = (k: SubjectItem['kind']) =>
    k === 'product'
      ? t('subjects.kindProduct')
      : k === 'style'
        ? t('subjects.kindStyle')
        : t('subjects.kindCharacter')

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-xs"
      onClick={onClose}
    >
      <div
        className="flex max-h-[86vh] w-full max-w-2xl flex-col overflow-hidden rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-surface)] shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-5 py-3.5">
          <div className="flex items-center gap-2">
            <UserRound className="h-4 w-4 text-teal-500" />
            <div>
              <h2 className="text-sm font-semibold text-[var(--cv-text)]">
                {t('subjects.title')} ({subjects.length})
              </h2>
              <p className="text-[11px] text-[var(--cv-text-muted)]">
                {t('subjects.subtitle')}
              </p>
            </div>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded-md p-1 text-[var(--cv-text-muted)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {/* Create New Subject Form */}
        <div className="border-b border-[var(--cv-border)] bg-[var(--cv-well)] p-4">
          <input
            ref={fileRef}
            type="file"
            accept="image/*"
            className="hidden"
            onChange={async (e) => {
              const f = e.target.files?.[0]
              e.target.value = ''
              if (!f || !f.type.startsWith('image/')) return
              setUploading(true)
              try {
                const asset = await uploadAsset(f)
                setUploadedAsset(asset)
                void queryClient.invalidateQueries({ queryKey: ['assets'] })
              } catch (err) {
                setErrMsg((err as Error).message)
              } finally {
                setUploading(false)
              }
            }}
          />

          <div className="flex items-start gap-3">
            <button
              type="button"
              disabled={uploading}
              onClick={() => fileRef.current?.click()}
              className="relative flex h-20 w-20 shrink-0 flex-col items-center justify-center gap-1 overflow-hidden rounded-xl border border-dashed border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-muted)] transition hover:border-teal-500 hover:text-[var(--cv-text)]"
            >
              {uploadedAsset ? (
                <img
                  src={uploadedAsset.url}
                  alt={uploadedAsset.fileName}
                  className="h-full w-full object-cover"
                />
              ) : uploading ? (
                <Loader2 className="h-4 w-4 animate-spin text-teal-500" />
              ) : (
                <>
                  <ImageUp className="h-4 w-4 opacity-70" />
                  <span className="text-[10px]">{t('subjects.uploadPhoto')}</span>
                </>
              )}
            </button>

            <div className="min-w-0 flex-1 space-y-2">
              <div className="grid grid-cols-3 gap-2">
                <input
                  type="text"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder={t('subjects.namePlaceholder')}
                  className="col-span-2 h-9 rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-teal-500"
                />
                <Select
                  value={kind}
                  options={[
                    { value: 'character', label: t('subjects.kindCharacter') },
                    { value: 'product', label: t('subjects.kindProduct') },
                    { value: 'style', label: t('subjects.kindStyle') },
                  ]}
                  onChange={(v) => setKind(v as 'character' | 'product' | 'style')}
                />
              </div>
              <div className="flex gap-2">
                <input
                  type="text"
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  placeholder={t('subjects.descPlaceholder')}
                  className="h-9 min-w-0 flex-1 rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-teal-500"
                />
                <button
                  type="button"
                  disabled={createMut.isPending || !name.trim()}
                  onClick={() => createMut.mutate()}
                  className="inline-flex h-9 shrink-0 items-center gap-1 rounded-md bg-teal-600 px-3.5 text-xs font-semibold text-white transition hover:bg-teal-500 disabled:opacity-50"
                >
                  {createMut.isPending ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  ) : (
                    <Plus className="h-3.5 w-3.5" />
                  )}
                  <span>{t('subjects.add')}</span>
                </button>
              </div>
            </div>
          </div>

          {errMsg && (
            <p className="mt-2 text-xs text-rose-500">{errMsg}</p>
          )}
        </div>

        {/* Saved Subject Cards */}
        <div className="flex-1 overflow-y-auto p-5">
          {subjects.length === 0 ? (
            <div className="rounded-xl border border-dashed border-[var(--cv-border)] py-10 text-center text-xs text-[var(--cv-text-muted)]">
              {t('subjects.empty')}
            </div>
          ) : (
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              {subjects.map((sub) => (
                <div
                  key={sub.id}
                  className="flex gap-3 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-3"
                >
                  <div className="h-16 w-16 shrink-0 overflow-hidden rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)]">
                    {sub.assetUrl ? (
                      <img
                        src={sub.assetUrl}
                        alt={sub.name}
                        onClick={() =>
                          openLightbox({
                            type: 'image',
                            url: sub.assetUrl!,
                            title: `@${sub.name}`,
                          })
                        }
                        className="h-full w-full cursor-zoom-in object-cover"
                      />
                    ) : (
                      <div className="flex h-full items-center justify-center text-[var(--cv-text-muted)]">
                        <Sparkles className="h-5 w-5 opacity-40" />
                      </div>
                    )}
                  </div>

                  <div className="flex min-w-0 flex-1 flex-col justify-between">
                    <div>
                      <div className="flex items-center justify-between gap-2">
                        <span className="truncate font-mono text-xs font-semibold text-teal-600 dark:text-teal-400">
                          @{sub.name}
                        </span>
                        <span className="shrink-0 rounded bg-[var(--cv-well)] px-1.5 py-0.5 text-[10px] text-[var(--cv-text-muted)]">
                          {kindLabel(sub.kind)}
                        </span>
                      </div>
                      <p className="mt-1 line-clamp-2 text-[11px] text-[var(--cv-text-secondary)]">
                        {sub.description || t('subjects.noDesc')}
                      </p>
                    </div>

                    <div className="mt-2 flex items-center justify-end gap-1.5">
                      {sub.assetUrl && onInsertToCanvas && (
                        <button
                          type="button"
                          onClick={() => {
                            onInsertToCanvas(sub)
                            onClose()
                          }}
                          className="inline-flex items-center gap-1 rounded-md border border-[var(--cv-border)] bg-[var(--cv-surface)] px-2 py-0.5 text-[10px] font-medium text-[var(--cv-text)] hover:bg-[var(--cv-hover)]"
                        >
                          <Layers className="h-3 w-3 text-teal-500" />
                          <span>{t('subjects.addToCanvas')}</span>
                        </button>
                      )}
                      <button
                        type="button"
                        onClick={() => deleteMut.mutate(sub.id)}
                        className="rounded p-1 text-[var(--cv-text-muted)] hover:bg-rose-500/10 hover:text-rose-500"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
