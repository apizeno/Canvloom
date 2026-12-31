import { AlertTriangle, Volume2, VolumeX } from 'lucide-react'
import { resolveHonestAudioStatus } from '../motionStudioStore'

interface AudioStatusSectionProps {
  locale: 'zh' | 'en'
  selectedAudioId: string
  activeAudioPlan: Record<string, unknown> | null
  activeTemplateId: string | null
  durationSec: number
}

export function AudioStatusSection({
  locale,
  selectedAudioId,
  activeAudioPlan,
  activeTemplateId,
  durationSec,
}: AudioStatusSectionProps) {
  const status = resolveHonestAudioStatus({
    selectedAudioId,
    activeAudioPlan,
    activeTemplateId,
  })

  const badgeToneClass =
    status.tone === 'emerald'
      ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-500'
      : status.tone === 'amber'
        ? 'border-amber-500/40 bg-amber-500/10 text-amber-500'
        : 'border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-muted)]'

  return (
    <section
      data-testid="motion-audio-status-section"
      data-audio-status={status.code}
      className="space-y-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5 text-[10px]"
    >
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1.5 font-semibold text-[var(--cv-text)]">
          {status.isSilencePlaceholder ? (
            <VolumeX className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
          ) : status.tone === 'amber' ? (
            <AlertTriangle className="h-3.5 w-3.5 text-amber-500" />
          ) : (
            <Volume2 className="h-3.5 w-3.5 text-emerald-500" />
          )}
          <span>{locale === 'zh' ? '音频区' : 'Audio'}</span>
        </span>
        <span className="font-mono text-[9px] text-[var(--cv-text-muted)]">
          {durationSec}s
        </span>
      </div>

      <div
        data-testid="motion-audio-status-badge"
        className={`rounded-md border px-2 py-1 text-[9.5px] font-semibold ${badgeToneClass}`}
      >
        {locale === 'zh' ? status.labelZh : status.labelEn}
      </div>

      <div className="flex flex-wrap gap-1 text-[8.5px] text-[var(--cv-text-muted)]">
        <span className="rounded bg-[var(--cv-card)] px-1.5 py-0.5">
          {locale === 'zh'
            ? `静音占位: ${status.isSilencePlaceholder ? '是' : '否'}`
            : `Silence: ${status.isSilencePlaceholder ? 'Yes' : 'No'}`}
        </span>
        <span className="rounded bg-[var(--cv-card)] px-1.5 py-0.5">
          {locale === 'zh'
            ? `测试/工程音: ${status.isTestTone ? '是' : '否'}`
            : `Test/Eng: ${status.isTestTone ? 'Yes' : 'No'}`}
        </span>
        <span className="rounded bg-[var(--cv-card)] px-1.5 py-0.5">
          {locale === 'zh'
            ? `受治理音频: ${status.isGovernedAudio ? '是' : '否'}`
            : `Governed: ${status.isGovernedAudio ? 'Yes' : 'No'}`}
        </span>
      </div>

      <p
        data-testid="motion-audio-status-detail"
        className="text-[9px] leading-relaxed text-[var(--cv-text-muted)]"
      >
        {locale === 'zh' ? status.detailZh : status.detailEn}
      </p>
    </section>
  )
}
