import { AlertTriangle, Loader2, Music, Upload, Volume2, VolumeX } from 'lucide-react'
import type { AssetItem } from '../../../api/client'
import { resolveHonestAudioStatus } from '../motionStudioStore'

interface AudioStatusSectionProps {
  locale: 'zh' | 'en'
  selectedAudioId: string
  activeAudioPlan: Record<string, unknown> | null
  activeTemplateId: string | null
  durationSec: number
  audioAssets: AssetItem[]
  uploadingAudio?: boolean
  onUploadAudioClick?: () => void
  onSelectAudioId: (id: string) => void
  onOpenAssetAudio?: () => void
}

export function AudioStatusSection({
  locale,
  selectedAudioId,
  activeAudioPlan,
  activeTemplateId,
  durationSec,
  audioAssets,
  uploadingAudio = false,
  onUploadAudioClick,
  onSelectAudioId,
  onOpenAssetAudio,
}: AudioStatusSectionProps) {
  const status = resolveHonestAudioStatus({
    selectedAudioId,
    activeAudioPlan,
    activeTemplateId,
  })

  const selectedAsset = audioAssets.find((a) => a.id === selectedAudioId) ?? null

  const badgeStyle =
    status.tone === 'emerald'
      ? {
          color: 'var(--cv-ok-text)',
          backgroundColor: 'var(--cv-ok-bg)',
          borderColor: 'var(--cv-ok-border)',
        }
      : status.tone === 'amber'
        ? {
            color: 'var(--cv-warn-text)',
            backgroundColor: 'var(--cv-warn-bg)',
            borderColor: 'var(--cv-warn-border)',
          }
        : {
            color: 'var(--cv-text-secondary)',
            backgroundColor: 'var(--cv-card)',
            borderColor: 'var(--cv-border)',
          }

  return (
    <section
      data-testid="motion-audio-status-section"
      data-audio-status={status.code}
      className="space-y-2 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-3"
    >
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1.5 text-[13px] font-semibold text-[var(--cv-text)]">
          {status.isSilencePlaceholder ? (
            <VolumeX className="h-4 w-4 text-[var(--cv-text-muted)]" />
          ) : status.tone === 'amber' ? (
            <AlertTriangle className="h-4 w-4" style={{ color: 'var(--cv-warn-text)' }} />
          ) : (
            <Volume2 className="h-4 w-4" style={{ color: 'var(--cv-ok-text)' }} />
          )}
          <span>{locale === 'zh' ? '背景配乐' : 'Background Music'}</span>
        </span>
        <span className="font-mono text-[12px] text-[var(--cv-text-muted)]">
          {durationSec}s
        </span>
      </div>

      <div
        data-testid="motion-audio-status-badge"
        style={badgeStyle}
        className="flex items-center justify-between gap-2 rounded-lg border px-2.5 py-1.5 text-[12px] font-semibold"
      >
        <span className="flex min-w-0 items-center gap-1.5 truncate">
          <Music className="h-3.5 w-3.5 shrink-0" />
          <span className="truncate">
            {selectedAsset
              ? `${locale === 'zh' ? '已添加配乐' : 'Music Added'} · ${selectedAsset.fileName}`
              : locale === 'zh'
                ? status.labelZh
                : status.labelEn}
          </span>
        </span>
      </div>

      <p
        data-testid="motion-audio-status-detail"
        className="text-[12px] leading-relaxed text-[var(--cv-text-muted)]"
      >
        {locale === 'zh' ? status.detailZh : status.detailEn}
      </p>

      {/* Real working audio actions: direct upload + select existing audio */}
      <div className="flex flex-wrap items-center gap-2 pt-0.5">
        {audioAssets.length > 0 && (
          <select
            data-testid="motion-audio-quick-select"
            aria-label={locale === 'zh' ? '选择配乐' : 'Select music'}
            value={selectedAudioId}
            onChange={(e) => onSelectAudioId(e.target.value)}
            className="h-8 min-w-[140px] flex-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 text-[12px] text-[var(--cv-text)] outline-none focus-visible:ring-2 focus-visible:ring-[var(--cv-accent)]"
          >
            <option value="">
              {locale === 'zh' ? '使用默认 / 暂无配乐' : 'Default / No music'}
            </option>
            {audioAssets.map((a) => (
              <option key={a.id} value={a.id}>
                {a.fileName}
              </option>
            ))}
          </select>
        )}

        <button
          type="button"
          data-testid="motion-audio-replace-btn"
          disabled={uploadingAudio}
          onClick={() => {
            if (onUploadAudioClick) {
              onUploadAudioClick()
            } else if (onOpenAssetAudio) {
              onOpenAssetAudio()
            }
          }}
          className="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 text-[12px] font-medium text-[var(--cv-text)] transition hover:border-[var(--cv-accent)] focus-visible:ring-2 focus-visible:ring-[var(--cv-accent)] disabled:opacity-50"
        >
          {uploadingAudio ? (
            <Loader2 className="h-3.5 w-3.5 animate-spin" />
          ) : (
            <Upload className="h-3.5 w-3.5" />
          )}
          <span>
            {uploadingAudio
              ? locale === 'zh'
                ? '上传中...'
                : 'Uploading...'
              : locale === 'zh'
                ? '更换配乐'
                : 'Upload Music'}
          </span>
        </button>

        {selectedAudioId && (
          <button
            type="button"
            data-testid="motion-audio-mute-btn"
            onClick={() => onSelectAudioId('')}
            className="inline-flex h-8 shrink-0 items-center gap-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 text-[12px] font-medium text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-accent)] focus-visible:ring-2 focus-visible:ring-[var(--cv-accent)]"
          >
            <VolumeX className="h-3.5 w-3.5" />
            <span>{locale === 'zh' ? '移除' : 'Mute'}</span>
          </button>
        )}
      </div>
    </section>
  )
}
