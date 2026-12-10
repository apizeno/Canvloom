import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  Check,
  Copy,
  FolderKanban,
  Loader2,
  Pencil,
  Plus,
  Trash2,
  X,
} from 'lucide-react'
import {
  createProject,
  deleteProject,
  getProject,
  renameProject,
  type Project,
} from '../../api/client'
import { useT } from '../../i18n'

interface ProjectSwitcherModalProps {
  open: boolean
  projects: Project[]
  activeProjectId: string | null
  onSwitch: (project: Project) => void
  onClose: () => void
}

export function ProjectSwitcherModal({
  open,
  projects,
  activeProjectId,
  onSwitch,
  onClose,
}: ProjectSwitcherModalProps) {
  const t = useT()
  const queryClient = useQueryClient()
  const [newName, setNewName] = useState('')
  const [renamingId, setRenamingId] = useState<string | null>(null)
  const [renameText, setRenameText] = useState('')
  const [errMsg, setErrMsg] = useState('')

  const createMut = useMutation({
    mutationFn: (name: string) => createProject(name),
    onSuccess: (created) => {
      setNewName('')
      setErrMsg('')
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
      onSwitch(created)
      onClose()
    },
    onError: (err: Error) => setErrMsg(err.message),
  })

  const duplicateMut = useMutation({
    mutationFn: async (src: Project) => {
      const full = await getProject(src.id)
      return createProject(`${src.name} (${t('projects.copySuffix')})`, full.canvas)
    },
    onSuccess: (created) => {
      setErrMsg('')
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
      onSwitch(created)
      onClose()
    },
    onError: (err: Error) => setErrMsg(err.message),
  })

  const renameMut = useMutation({
    mutationFn: ({ id, name }: { id: string; name: string }) =>
      renameProject(id, name),
    onSuccess: (updated) => {
      setRenamingId(null)
      setRenameText('')
      setErrMsg('')
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
      if (updated.id === activeProjectId) {
        onSwitch(updated)
      }
    },
    onError: (err: Error) => setErrMsg(err.message),
  })

  const deleteMut = useMutation({
    mutationFn: (id: string) => deleteProject(id),
    onSuccess: async (_, deletedId) => {
      setErrMsg('')
      const nextList = projects.filter((p) => p.id !== deletedId)
      void queryClient.invalidateQueries({ queryKey: ['projects'] })
      if (deletedId === activeProjectId && nextList.length > 0) {
        try {
          const full = await getProject(nextList[0].id)
          onSwitch(full)
        } catch {
          onSwitch(nextList[0])
        }
      }
    },
    onError: (err: Error) => setErrMsg(err.message),
  })

  if (!open) return null

  const busy =
    createMut.isPending ||
    duplicateMut.isPending ||
    renameMut.isPending ||
    deleteMut.isPending

  const handleCreate = (e: React.FormEvent) => {
    e.preventDefault()
    const trimmed = newName.trim() || t('projects.defaultName')
    createMut.mutate(trimmed)
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/55 p-4 backdrop-blur-xs"
      onClick={onClose}
    >
      <div
        className="flex max-h-[82vh] w-full max-w-lg flex-col overflow-hidden rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-surface)] shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-5 py-3.5">
          <div className="flex items-center gap-2">
            <FolderKanban className="h-4 w-4 text-[var(--cv-accent)]" />
            <h2 className="text-sm font-semibold text-[var(--cv-text)]">
              {t('projects.title')} ({projects.length})
            </h2>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded-md p-1 text-[var(--cv-text-muted)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {/* Create New Project Form */}
        <form
          onSubmit={handleCreate}
          className="flex items-center gap-2 border-b border-[var(--cv-border)] bg-[var(--cv-well)] px-5 py-3"
        >
          <input
            type="text"
            value={newName}
            onChange={(e) => setNewName(e.target.value)}
            placeholder={t('projects.newPlaceholder')}
            className="h-9 min-w-0 flex-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-3 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
          />
          <button
            type="submit"
            disabled={busy}
            className="inline-flex h-9 shrink-0 items-center gap-1.5 rounded-lg bg-[var(--cv-accent)] px-3.5 text-xs font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)] disabled:opacity-60"
          >
            {createMut.isPending ? (
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
            ) : (
              <Plus className="h-3.5 w-3.5" />
            )}
            <span>{t('projects.create')}</span>
          </button>
        </form>

        {errMsg && (
          <div className="mx-5 mt-3 rounded-lg bg-rose-500/10 px-3 py-2 text-xs text-rose-500">
            {errMsg}
          </div>
        )}

        {/* Project List */}
        <div className="flex-1 space-y-2 overflow-y-auto p-5">
          {projects.map((p) => {
            const isActive = p.id === activeProjectId
            const isRenaming = renamingId === p.id
            const nodeCount = Array.isArray(p.canvas?.nodes)
              ? p.canvas.nodes.length
              : 0

            return (
              <div
                key={p.id}
                className={`group flex items-center justify-between gap-3 rounded-xl border px-3.5 py-2.5 transition ${
                  isActive
                    ? 'border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)]'
                    : 'border-[var(--cv-border)] bg-[var(--cv-card)] hover:border-[var(--cv-text-muted)]'
                }`}
              >
                {isRenaming ? (
                  <form
                    className="flex min-w-0 flex-1 items-center gap-1.5"
                    onSubmit={(e) => {
                      e.preventDefault()
                      if (!renameText.trim()) return
                      renameMut.mutate({ id: p.id, name: renameText.trim() })
                    }}
                  >
                    <input
                      type="text"
                      autoFocus
                      value={renameText}
                      onChange={(e) => setRenameText(e.target.value)}
                      onKeyDown={(e) => {
                        if (e.key === 'Escape') {
                          setRenamingId(null)
                          setRenameText('')
                        }
                      }}
                      className="h-7 min-w-0 flex-1 rounded-md border border-[var(--cv-accent)] bg-[var(--cv-well)] px-2 text-xs text-[var(--cv-text)] outline-none"
                    />
                    <button
                      type="submit"
                      disabled={renameMut.isPending}
                      className="inline-flex h-7 w-7 items-center justify-center rounded-md bg-[var(--cv-accent)] text-[var(--cv-accent-fg)]"
                    >
                      <Check className="h-3.5 w-3.5" />
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        setRenamingId(null)
                        setRenameText('')
                      }}
                      className="inline-flex h-7 w-7 items-center justify-center rounded-md bg-[var(--cv-hover)] text-[var(--cv-text-muted)]"
                    >
                      <X className="h-3.5 w-3.5" />
                    </button>
                  </form>
                ) : (
                  <button
                    type="button"
                    onClick={async () => {
                      if (isActive) {
                        onClose()
                        return
                      }
                      try {
                        const full = await getProject(p.id)
                        onSwitch(full)
                      } catch {
                        onSwitch(p)
                      }
                      onClose()
                    }}
                    className="min-w-0 flex-1 text-left"
                  >
                    <div className="flex items-center gap-2">
                      <span className="truncate text-xs font-semibold text-[var(--cv-text)]">
                        {p.name}
                      </span>
                      {isActive && (
                        <span className="shrink-0 rounded bg-[var(--cv-accent)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--cv-accent-fg)]">
                          {t('projects.active')}
                        </span>
                      )}
                    </div>
                    <div className="mt-0.5 flex items-center gap-2 text-[10px] text-[var(--cv-text-muted)]">
                      <span>
                        {nodeCount} {t('projects.nodesCount')}
                      </span>
                      <span>·</span>
                      <span>v{p.canvasVersion}</span>
                      <span>·</span>
                      <span>{new Date(p.updatedAt).toLocaleString()}</span>
                    </div>
                  </button>
                )}

                {!isRenaming && (
                  <div className="flex shrink-0 items-center gap-1">
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => {
                        setRenamingId(p.id)
                        setRenameText(p.name)
                      }}
                      title={t('projects.rename')}
                      className="inline-flex h-7 w-7 items-center justify-center rounded-md text-[var(--cv-text-muted)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
                    >
                      <Pencil className="h-3.5 w-3.5" />
                    </button>
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => duplicateMut.mutate(p)}
                      title={t('projects.duplicate')}
                      className="inline-flex h-7 w-7 items-center justify-center rounded-md text-[var(--cv-text-muted)] transition hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
                    >
                      <Copy className="h-3.5 w-3.5" />
                    </button>
                    <button
                      type="button"
                      disabled={busy || projects.length <= 1}
                      onClick={() => deleteMut.mutate(p.id)}
                      title={t('projects.delete')}
                      className="inline-flex h-7 w-7 items-center justify-center rounded-md text-[var(--cv-text-muted)] transition hover:bg-rose-500/10 hover:text-rose-500 disabled:opacity-35"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                )}
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}
