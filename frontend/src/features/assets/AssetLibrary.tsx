import { useRef } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Download,
  FolderOpen,
  Loader2,
  Mic,
  Plus,
  Trash2,
  Upload,
  X,
} from 'lucide-react'
import {
  deleteAsset,
  listAssets,
  uploadAsset,
  type AssetItem,
} from '../../api/client'
import { useT } from '../../i18n'
import { useCanvasStore } from '../canvas/store'

interface AssetLibraryProps {
  open: boolean
  onClose: () => void
}

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

export function AssetLibrary({ open, onClose }: AssetLibraryProps) {
  const t = useT()
  const fileInputRef = useRef<HTMLInputElement>(null)
  const queryClient = useQueryClient()
  const addAssetNode = useCanvasStore((s) => s.addAssetNode)

  const assetsQuery = useQuery({
    queryKey: ['assets'],
    queryFn: listAssets,
    enabled: open,
  })

  const uploadMut = useMutation({
    mutationFn: uploadAsset,
    onSuccess: (created) => {
      void queryClient.invalidateQueries({ queryKey: ['assets'] })
      addAssetNode(created)
    },
  })

  const deleteMut = useMutation({
    mutationFn: deleteAsset,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['assets'] })
    },
  })

  if (!open) return null

  const items: AssetItem[] = assetsQuery.data ?? []

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (file) {
      uploadMut.mutate(file)
      e.target.value = ''
    }
  }

  return (
    <aside className="flex h-full w-[270px] shrink-0 flex-col border-r border-[var(--cv-border)] bg-[var(--cv-surface)]">
      <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-3.5 py-3">
        <div className="flex items-center gap-2">
          <FolderOpen className="h-4 w-4 text-[var(--cv-accent)]" />
          <h2 className="text-xs font-semibold text-[var(--cv-text)]">
            {t('assets.title')} ({items.length})
          </h2>
        </div>
        <button
          type="button"
          onClick={onClose}
          className="rounded p-1 text-[var(--cv-text-muted)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
        >
          <X className="h-4 w-4" />
        </button>
      </div>

      <div className="border-b border-[var(--cv-border)] p-3">
        <input
          ref={fileInputRef}
          type="file"
          accept="image/*,audio/*"
          onChange={handleFileChange}
          className="hidden"
        />
        <button
          type="button"
          disabled={uploadMut.isPending}
          onClick={() => fileInputRef.current?.click()}
          className="flex w-full items-center justify-center gap-1.5 rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-3 py-2 text-xs font-medium text-[var(--cv-text)] transition hover:bg-[var(--cv-hover)] disabled:opacity-60"
        >
          {uploadMut.isPending ? (
            <Loader2 className="h-3.5 w-3.5 animate-spin text-[var(--cv-accent)]" />
          ) : (
            <Upload className="h-3.5 w-3.5 text-[var(--cv-accent)]" />
          )}
          <span>
            {uploadMut.isPending ? t('assets.uploading') : t('assets.upload')}
          </span>
        </button>
      </div>

      <div className="flex-1 space-y-2.5 overflow-y-auto p-3">
        {items.length === 0 && !assetsQuery.isLoading && (
          <div className="rounded-lg border border-dashed border-[var(--cv-border)] bg-[var(--cv-card)] p-4 text-center text-[11px] leading-relaxed text-[var(--cv-text-muted)]">
            {t('assets.empty')}
          </div>
        )}

        {items.map((item) => {
          const isImage = item.mimeType.startsWith('image/')
          const isAudio = item.mimeType.startsWith('audio/')
          return (
            <div
              key={item.id}
              className="overflow-hidden rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)]"
            >
              {isImage ? (
                <div className="h-28 w-full bg-[var(--cv-well)]">
                  <img
                    src={item.url}
                    alt={item.fileName}
                    className="h-full w-full object-cover"
                    loading="lazy"
                  />
                </div>
              ) : isAudio ? (
                <div className="flex items-center gap-2 bg-[var(--cv-well)] px-2.5 py-2">
                  <Mic className="h-4 w-4 shrink-0 text-amber-500" />
                  <audio controls src={item.url} className="h-7 w-full" />
                </div>
              ) : null}

              <div className="flex items-center justify-between gap-2 px-2.5 py-2">
                <div className="min-w-0">
                  <div className="truncate text-[11px] font-medium text-[var(--cv-text)]">
                    {item.fileName}
                  </div>
                  <div className="text-[10px] text-[var(--cv-text-muted)]">
                    {formatBytes(item.sizeBytes)} · {item.source}
                  </div>
                </div>

                <div className="flex shrink-0 items-center gap-0.5">
                  <button
                    type="button"
                    onClick={() => addAssetNode(item)}
                    title={t('assets.addToCanvas')}
                    className="rounded p-1 text-[var(--cv-accent-text)] transition hover:bg-[var(--cv-accent-soft)]"
                  >
                    <Plus className="h-3.5 w-3.5" />
                  </button>
                  <a
                    href={item.url}
                    download={item.fileName}
                    title={t('node.download')}
                    className="rounded p-1 text-[var(--cv-text-muted)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
                  >
                    <Download className="h-3.5 w-3.5" />
                  </a>
                  <button
                    type="button"
                    onClick={() => deleteMut.mutate(item.id)}
                    title={t('assets.delete')}
                    className="rounded p-1 text-[var(--cv-text-muted)] transition hover:bg-rose-500/10 hover:text-rose-500"
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>
            </div>
          )
        })}
      </div>
    </aside>
  )
}
