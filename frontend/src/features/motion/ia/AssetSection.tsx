import { ChevronDown, ChevronRight, FolderOpen, ImageUp, Loader2, Music, Upload, X } from 'lucide-react'
import type { AssetItem } from '../../../api/client'

interface AssetSectionProps {
  locale: 'zh' | 'en'
  open: boolean
  onToggle: () => void
  activeTemplateId: string | null
  logoAsset: { id: string; url: string } | null
  onClearLogo: () => void
  onUploadLogoClick: () => void
  birthdayPhotoAsset: { id: string; url: string; fileName?: string } | null
  onClearBirthdayPhoto: () => void
  onUploadBirthdayPhotoClick: () => void
  audioAssets: AssetItem[]
  selectedAudioId: string
  uploadingAudio?: boolean
  onUploadAudioClick?: () => void
  onSelectAudioId: (id: string) => void
}

export function AssetSection({
  locale,
  open,
  onToggle,
  activeTemplateId,
  logoAsset,
  onClearLogo,
  onUploadLogoClick,
  birthdayPhotoAsset,
  onClearBirthdayPhoto,
  onUploadBirthdayPhotoClick,
  audioAssets,
  selectedAudioId,
  uploadingAudio = false,
  onUploadAudioClick,
  onSelectAudioId,
}: AssetSectionProps) {
  const showBirthdaySlot = activeTemplateId === 'tpl-seaside-birthday-postcard'
  const showLogoSlot = activeTemplateId !== 'tpl-seaside-birthday-postcard' && activeTemplateId !== 'tpl-christmas-code-letter'

  const boundCount =
    (logoAsset ? 1 : 0) +
    (birthdayPhotoAsset && showBirthdaySlot ? 1 : 0) +
    (selectedAudioId ? 1 : 0)

  return (
    <section
      data-testid="motion-asset-section"
      data-open={open ? 'true' : 'false'}
      className="rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)]"
    >
      <button
        type="button"
        data-testid="motion-asset-section-toggle"
        aria-expanded={open}
        onClick={onToggle}
        className="flex w-full items-center justify-between gap-2 px-2.5 py-2 text-left"
      >
        <span className="flex items-center gap-1.5 text-[11px] font-semibold text-[var(--cv-text)]">
          {open ? (
            <ChevronDown className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
          ) : (
            <ChevronRight className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
          )}
          <FolderOpen className="h-3.5 w-3.5 text-[var(--cv-accent)]" />
          <span>{locale === 'zh' ? '素材区' : 'Assets'}</span>
        </span>
        <span className="rounded-full bg-[var(--cv-card)] px-1.5 py-0.5 font-mono text-[9px] text-[var(--cv-text-muted)]">
          {boundCount > 0
            ? locale === 'zh'
              ? `已绑定 ${boundCount}`
              : `${boundCount} bound`
            : locale === 'zh'
              ? '默认折叠'
              : 'Collapsed'}
        </span>
      </button>

      {open && (
        <div
          data-testid="motion-asset-section-body"
          className="space-y-2 border-t border-[var(--cv-border)] px-2.5 py-2 text-[10px]"
        >
          {/* Logo Slot (hidden on templates that forbid logo reuse) */}
          {showLogoSlot && (
            <div className="flex items-center justify-between gap-2 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 py-1.5">
              <div className="flex min-w-0 items-center gap-1.5">
                <ImageUp className="h-3.5 w-3.5 shrink-0 text-[var(--cv-accent)]" />
                <span className="truncate font-medium text-[var(--cv-text)]">
                  {locale === 'zh' ? 'Logo / 通用图像素材' : 'Logo / Image Asset'}
                </span>
              </div>
              {logoAsset ? (
                <div className="flex items-center gap-1">
                  <img
                    src={logoAsset.url}
                    alt="Logo"
                    className="h-4 w-4 rounded object-contain"
                  />
                  <button
                    type="button"
                    onClick={onClearLogo}
                    className="rounded p-0.5 text-[var(--cv-text-muted)] hover:text-rose-500"
                    title={locale === 'zh' ? '移除 Logo' : 'Remove Logo'}
                  >
                    <X className="h-3 w-3" />
                  </button>
                </div>
              ) : (
                <button
                  type="button"
                  onClick={onUploadLogoClick}
                  className="rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-0.5 text-[9.5px] font-medium text-[var(--cv-text)] hover:border-[var(--cv-accent)]"
                >
                  {locale === 'zh' ? '上传' : 'Upload'}
                </button>
              )}
            </div>
          )}

          {/* Template-Specific Slot: Seaside Birthday Photo */}
          {showBirthdaySlot && (
            <div className="flex items-center justify-between gap-2 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 py-1.5">
              <div className="flex min-w-0 items-center gap-1.5">
                <ImageUp className="h-3.5 w-3.5 shrink-0 text-amber-500" />
                <span className="truncate font-medium text-[var(--cv-text)]">
                  {locale === 'zh' ? '生日照片专属槽位' : 'Birthday Photo Slot'}
                </span>
              </div>
              {birthdayPhotoAsset ? (
                <div className="flex items-center gap-1">
                  <img
                    src={birthdayPhotoAsset.url}
                    alt="Birthday"
                    className="h-4 w-4 rounded object-cover"
                  />
                  <button
                    type="button"
                    onClick={onClearBirthdayPhoto}
                    className="rounded p-0.5 text-[var(--cv-text-muted)] hover:text-rose-500"
                  >
                    <X className="h-3 w-3" />
                  </button>
                </div>
              ) : (
                <button
                  type="button"
                  onClick={onUploadBirthdayPhotoClick}
                  className="rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-0.5 text-[9.5px] font-medium text-[var(--cv-text)] hover:border-[var(--cv-accent)]"
                >
                  {locale === 'zh' ? '上传照片' : 'Upload'}
                </button>
              )}
            </div>
          )}

          {/* Background Music Asset Binding + Direct Upload */}
          <div className="space-y-1.5 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 py-2">
            <div className="flex items-center justify-between gap-2">
              <div className="flex items-center gap-1.5 text-[12px] font-medium text-[var(--cv-text)]">
                <Music className="h-3.5 w-3.5 shrink-0 text-[var(--cv-accent)]" />
                <span>{locale === 'zh' ? '背景配乐素材' : 'Background Music'}</span>
              </div>
              {onUploadAudioClick && (
                <button
                  type="button"
                  data-testid="motion-asset-audio-upload-btn"
                  disabled={uploadingAudio}
                  onClick={onUploadAudioClick}
                  className="inline-flex items-center gap-1 rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-0.5 text-[12px] font-medium text-[var(--cv-text)] hover:border-[var(--cv-accent)] disabled:opacity-50"
                >
                  {uploadingAudio ? (
                    <Loader2 className="h-3 w-3 animate-spin" />
                  ) : (
                    <Upload className="h-3 w-3" />
                  )}
                  <span>{locale === 'zh' ? '上传音频' : 'Upload'}</span>
                </button>
              )}
            </div>
            <select
              data-testid="motion-asset-audio-select"
              value={selectedAudioId}
              onChange={(e) => onSelectAudioId(e.target.value)}
              className="h-8 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 text-[12px] text-[var(--cv-text)] outline-none focus-visible:ring-2 focus-visible:ring-[var(--cv-accent)]"
            >
              <option value="">
                {locale === 'zh' ? '使用默认 / 暂无配乐' : 'Default / No audio'}
              </option>
              {audioAssets.map((a) => (
                <option key={a.id} value={a.id}>
                  {a.fileName}
                </option>
              ))}
            </select>
          </div>
        </div>
      )}
    </section>
  )
}
