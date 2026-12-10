import { useEffect, useMemo, useRef, useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import {
  ArrowLeft,
  ArrowRight,
  Clapperboard,
  Download,
  Film,
  Loader2,
  Mic,
  Play,
  Square,
  Trash2,
  X,
} from 'lucide-react'
import {
  composeStoryboardVideo,
  getComposeCapabilities,
  type AssetItem,
} from '../../api/client'
import { Select } from '../../components/Select'
import { useT } from '../../i18n'
import {
  useCanvasStore,
  type AudioGenNodeData,
  type ImageGenNodeData,
  type VideoGenNodeData,
} from '../canvas/store'

interface TimelineClip {
  id: string
  label: string
  kind: 'image' | 'video'
  assetId?: string
  assetUrl: string
  durationSec: number
}

interface StoryboardModalProps {
  open: boolean
  onClose: () => void
}

export function StoryboardModal({ open, onClose }: StoryboardModalProps) {
  const t = useT()
  const queryClient = useQueryClient()
  const nodes = useCanvasStore((s) => s.nodes)

  const capsQuery = useQuery({
    queryKey: ['composeCapabilities'],
    queryFn: getComposeCapabilities,
    enabled: open,
  })

  // Collect all ready image/video nodes & audio nodes from the canvas
  const audioTracks = useMemo(() => {
    return nodes
      .filter((n) => n.type === 'audioGen' && Boolean((n.data as AudioGenNodeData).assetUrl))
      .map((n) => {
        const d = n.data as AudioGenNodeData
        return {
          id: n.id,
          label: d.label || n.id,
          assetId: d.assetId || '',
          assetUrl: d.assetUrl || '',
        }
      })
  }, [nodes])

  const [clips, setClips] = useState<TimelineClip[]>([])
  const [selectedAudioId, setSelectedAudioId] = useState('')
  const [playing, setPlaying] = useState(false)
  const [activeIdx, setActiveIdx] = useState(0)
  const [exporting, setExporting] = useState(false)
  const [exportedAsset, setExportedAsset] = useState<AssetItem | null>(null)
  const [exportErr, setExportErr] = useState('')

  const audioRef = useRef<HTMLAudioElement>(null)
  const timerRef = useRef<number | null>(null)

  useEffect(() => {
    if (!open) {
      setPlaying(false)
      if (timerRef.current) window.clearTimeout(timerRef.current)
      audioRef.current?.pause()
      return
    }
    const sorted = [...nodes]
      .filter(
        (n) =>
          (n.type === 'videoGen' && Boolean((n.data as VideoGenNodeData).assetUrl)) ||
          (n.type === 'imageGen' && Boolean((n.data as ImageGenNodeData).assetUrl)),
      )
      .sort((a, b) => a.position.x - b.position.x || a.position.y - b.position.y)

    const initial: TimelineClip[] = sorted.map((n) => {
      if (n.type === 'videoGen') {
        const d = n.data as VideoGenNodeData
        return {
          id: n.id,
          label: d.label || n.id,
          kind: 'video',
          assetId: d.assetId,
          assetUrl: d.assetUrl!,
          durationSec: d.durationSec || 5,
        }
      }
      const d = n.data as ImageGenNodeData
      return {
        id: n.id,
        label: d.label || n.id,
        kind: 'image',
        assetId: d.assetId,
        assetUrl: d.assetUrl!,
        durationSec: 3,
      }
    })
    setClips(initial)
    setActiveIdx(0)
    setExportedAsset(null)
    setExportErr('')
    if (audioTracks.length > 0) {
      setSelectedAudioId(audioTracks[0].id)
    } else {
      setSelectedAudioId('')
    }
  }, [open, nodes, audioTracks])

  // Synchronized in-browser storyboard playback sequencer
  useEffect(() => {
    if (!playing || clips.length === 0) return
    const cur = clips[activeIdx]
    if (!cur) {
      setPlaying(false)
      audioRef.current?.pause()
      return
    }
    timerRef.current = window.setTimeout(() => {
      if (activeIdx + 1 < clips.length) {
        setActiveIdx((i) => i + 1)
      } else {
        setPlaying(false)
        audioRef.current?.pause()
      }
    }, cur.durationSec * 1000)

    return () => {
      if (timerRef.current) window.clearTimeout(timerRef.current)
    }
  }, [playing, activeIdx, clips])

  if (!open) return null

  const activeClip = clips[activeIdx]
  const activeAudio = audioTracks.find((a) => a.id === selectedAudioId)
  const totalSec = clips.reduce((acc, c) => acc + c.durationSec, 0)
  const exportableClips = clips.filter((c) => Boolean(c.assetId))

  const togglePlay = () => {
    if (playing) {
      setPlaying(false)
      audioRef.current?.pause()
      return
    }
    if (clips.length === 0) return
    setActiveIdx(0)
    setPlaying(true)
    if (audioRef.current && activeAudio?.assetUrl) {
      audioRef.current.currentTime = 0
      void audioRef.current.play().catch(() => {})
    }
  }

  const moveClip = (idx: number, dir: -1 | 1) => {
    const nextIdx = idx + dir
    if (nextIdx < 0 || nextIdx >= clips.length) return
    setClips((prev) => {
      const copy = [...prev]
      const [item] = copy.splice(idx, 1)
      copy.splice(nextIdx, 0, item)
      return copy
    })
  }

  const handleExportMP4 = async () => {
    if (exportableClips.length === 0) {
      setExportErr(t('storyboard.needRealAssets'))
      return
    }
    setExporting(true)
    setExportErr('')
    setExportedAsset(null)
    try {
      const saved = await composeStoryboardVideo({
        clips: exportableClips.map((c) => ({
          assetId: c.assetId!,
          durationSec: c.durationSec,
        })),
        audioAssetId: activeAudio?.assetId || undefined,
        width: 1280,
        height: 720,
        fps: 24,
      })
      setExportedAsset(saved)
      void queryClient.invalidateQueries({ queryKey: ['assets'] })
    } catch (err) {
      setExportErr((err as Error).message || 'Export failed')
    } finally {
      setExporting(false)
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4 backdrop-blur-xs"
      onClick={onClose}
    >
      <div
        className="flex max-h-[90vh] w-full max-w-4xl flex-col overflow-hidden rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-surface)] shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Header */}
        <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-5 py-3.5">
          <div className="flex items-center gap-2">
            <Clapperboard className="h-4 w-4 text-violet-500" />
            <div>
              <h2 className="text-sm font-semibold text-[var(--cv-text)]">
                {t('storyboard.title')}
              </h2>
              <p className="text-[11px] text-[var(--cv-text-muted)]">
                {clips.length} {t('storyboard.clipsCount')} · {totalSec}s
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

        {/* Hidden synchronized audio player */}
        {activeAudio?.assetUrl && (
          <audio ref={audioRef} src={activeAudio.assetUrl} className="hidden" />
        )}

        {/* Preview Stage */}
        <div className="flex flex-col items-center justify-center bg-neutral-950 p-4">
          {activeClip ? (
            <div className="relative flex h-64 w-full max-w-xl items-center justify-center overflow-hidden rounded-xl bg-black">
              {activeClip.kind === 'video' ? (
                <video
                  key={activeClip.id}
                  src={activeClip.assetUrl}
                  autoPlay={playing}
                  controls={!playing}
                  className="max-h-full max-w-full object-contain"
                />
              ) : (
                <img
                  src={activeClip.assetUrl}
                  alt={activeClip.label}
                  className="max-h-full max-w-full object-contain"
                />
              )}
              <div className="absolute bottom-2 left-2 rounded-md bg-black/70 px-2 py-0.5 text-[11px] text-white">
                #{activeIdx + 1} · {activeClip.label} ({activeClip.durationSec}s)
              </div>
            </div>
          ) : (
            <div className="flex h-52 w-full items-center justify-center text-xs text-neutral-400">
              {t('storyboard.empty')}
            </div>
          )}

          {/* Transport + Audio Selector + Export */}
          <div className="mt-3 flex w-full max-w-2xl flex-wrap items-center justify-between gap-2">
            <button
              type="button"
              disabled={clips.length === 0}
              onClick={togglePlay}
              className="inline-flex h-8 items-center gap-1.5 rounded-lg bg-[var(--cv-accent)] px-3.5 text-xs font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)] disabled:opacity-40"
            >
              {playing ? (
                <>
                  <Square className="h-3 w-3 fill-current" />
                  <span>{t('storyboard.stopPreview')}</span>
                </>
              ) : (
                <>
                  <Play className="h-3 w-3 fill-current" />
                  <span>{t('storyboard.playPreview')}</span>
                </>
              )}
            </button>

            <div className="flex items-center gap-2">
              <div className="flex items-center gap-1.5">
                <Mic className="h-3.5 w-3.5 text-amber-400" />
                <div className="w-40">
                  <Select
                    value={selectedAudioId}
                    options={[
                      { value: '', label: t('storyboard.noAudio') },
                      ...audioTracks.map((a) => ({
                        value: a.id,
                        label: a.label,
                      })),
                    ]}
                    onChange={setSelectedAudioId}
                  />
                </div>
              </div>

              <button
                type="button"
                disabled={exporting || clips.length === 0}
                onClick={() => void handleExportMP4()}
                className="inline-flex h-8 items-center gap-1.5 rounded-lg bg-violet-600 px-3.5 text-xs font-semibold text-white transition hover:bg-violet-500 disabled:opacity-50"
              >
                {exporting ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                ) : (
                  <Film className="h-3.5 w-3.5" />
                )}
                <span>
                  {exporting ? t('storyboard.exporting') : t('storyboard.exportMp4')}
                </span>
              </button>
            </div>
          </div>
        </div>

        {/* Export status or FFmpeg hint */}
        {(exportErr || exportedAsset || capsQuery.data?.ffmpegAvailable === false) && (
          <div className="border-t border-[var(--cv-border)] bg-[var(--cv-well)] px-5 py-2.5 text-xs">
            {exportedAsset ? (
              <div className="flex items-center justify-between gap-3">
                <span className="font-medium text-emerald-600 dark:text-emerald-400">
                  {t('storyboard.exportSuccess')}
                </span>
                <a
                  href={exportedAsset.url}
                  download={exportedAsset.fileName}
                  className="inline-flex items-center gap-1.5 rounded-md bg-[var(--cv-accent)] px-3 py-1 text-xs font-semibold text-[var(--cv-accent-fg)]"
                >
                  <Download className="h-3.5 w-3.5" />
                  <span>{t('storyboard.downloadMp4')}</span>
                </a>
              </div>
            ) : exportErr ? (
              <p className="text-rose-500">{exportErr}</p>
            ) : (
              <p className="text-[11px] text-[var(--cv-text-muted)]">
                {t('storyboard.ffmpegHint')}
              </p>
            )}
          </div>
        )}

        {/* Horizontal Timeline Strip */}
        <div className="flex-1 overflow-x-auto border-t border-[var(--cv-border)] p-4">
          <div className="flex gap-3">
            {clips.map((clip, idx) => (
              <div
                key={clip.id}
                onClick={() => setActiveIdx(idx)}
                className={`w-44 shrink-0 cursor-pointer overflow-hidden rounded-xl border bg-[var(--cv-card)] transition ${
                  idx === activeIdx
                    ? 'border-violet-500 ring-2 ring-violet-500/20'
                    : 'border-[var(--cv-border)] hover:border-[var(--cv-text-muted)]'
                }`}
              >
                <div className="relative h-24 bg-[var(--cv-well)]">
                  {clip.kind === 'video' ? (
                    <video
                      src={clip.assetUrl}
                      muted
                      className="h-full w-full object-cover"
                    />
                  ) : (
                    <img
                      src={clip.assetUrl}
                      alt={clip.label}
                      className="h-full w-full object-cover"
                    />
                  )}
                  <span className="absolute left-1.5 top-1.5 rounded bg-black/65 px-1.5 py-0.5 font-mono text-[10px] text-white">
                    #{idx + 1} · {clip.durationSec}s
                  </span>
                </div>
                <div className="p-2">
                  <div className="truncate text-[11px] font-medium text-[var(--cv-text)]">
                    {clip.label}
                  </div>
                  <div className="mt-1.5 flex items-center justify-between">
                    <div className="flex items-center gap-1">
                      <button
                        type="button"
                        disabled={idx === 0}
                        onClick={(e) => {
                          e.stopPropagation()
                          moveClip(idx, -1)
                        }}
                        className="rounded p-1 text-[var(--cv-text-muted)] hover:bg-[var(--cv-hover)] disabled:opacity-30"
                      >
                        <ArrowLeft className="h-3 w-3" />
                      </button>
                      <button
                        type="button"
                        disabled={idx === clips.length - 1}
                        onClick={(e) => {
                          e.stopPropagation()
                          moveClip(idx, 1)
                        }}
                        className="rounded p-1 text-[var(--cv-text-muted)] hover:bg-[var(--cv-hover)] disabled:opacity-30"
                      >
                        <ArrowRight className="h-3 w-3" />
                      </button>
                    </div>
                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation()
                        setClips((prev) => prev.filter((c) => c.id !== clip.id))
                      }}
                      className="rounded p-1 text-[var(--cv-text-muted)] hover:bg-rose-500/10 hover:text-rose-500"
                    >
                      <Trash2 className="h-3 w-3" />
                    </button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}
