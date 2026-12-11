import { useMemo, useRef, useState } from 'react'
import {
  Clock,
  ImageUp,
  Loader2,
  Palette,
  Play,
  Ratio,
  Sparkles,
  Wand2,
  X,
} from 'lucide-react'
import { uploadAsset, type AssetItem } from '../../api/client'
import { useI18nStore, useT } from '../../i18n'
import { MotionPlayer } from './MotionPlayer'
import {
  buildDemoMotionHtml,
  MOTION_PRESETS,
  type MotionCategory,
  type MotionPreset,
} from './motionPresets'

const ACCENT_SWATCHES = [
  '#10b981',
  '#3b82f6',
  '#6366f1',
  '#f59e0b',
  '#ef4444',
  '#a855f7',
  '#06b6d4',
]

export function MotionStudio() {
  const t = useT()
  const locale = useI18nStore((s) => s.locale)
  const logoInputRef = useRef<HTMLInputElement>(null)

  const [selectedPresetId, setSelectedPresetId] = useState<string>(
    MOTION_PRESETS[0].id,
  )
  const [category, setCategory] = useState<MotionCategory>('all')
  const [prompt, setPrompt] = useState('')
  const [aspectRatio, setAspectRatio] = useState<'16:9' | '9:16' | '1:1'>('16:9')
  const [durationSec, setDurationSec] = useState<number>(8)
  const [logoAsset, setLogoAsset] = useState<AssetItem | null>(null)
  const [uploadingLogo, setUploadingLogo] = useState(false)

  // Active generated motion scene state (supports instant live text/color edits)
  const [activeScene, setActiveScene] = useState<{
    presetId: string
    title: string
    subtitle: string
    accent: string
    durationSec: number
    aspectRatio: '16:9' | '9:16' | '1:1'
  } | null>(null)

  const activePreset =
    MOTION_PRESETS.find((p) => p.id === selectedPresetId) ?? MOTION_PRESETS[0]

  const visiblePresets =
    category === 'all'
      ? MOTION_PRESETS
      : MOTION_PRESETS.filter((p) => p.category === category)

  const activeHtml = useMemo(() => {
    if (!activeScene) return ''
    return buildDemoMotionHtml({
      presetId: activeScene.presetId,
      title: activeScene.title,
      subtitle: activeScene.subtitle,
      accent: activeScene.accent,
      durationSec: activeScene.durationSec,
      logoUrl: logoAsset?.url ?? null,
    })
  }, [activeScene, logoAsset])

  const handleUploadLogo = async (file: File | undefined) => {
    if (!file) return
    setUploadingLogo(true)
    try {
      const uploaded = await uploadAsset(file)
      setLogoAsset(uploaded)
    } catch {
      // ignore upload error in demo mode
    } finally {
      setUploadingLogo(false)
    }
  }

  const launchPreset = (preset: MotionPreset, customPrompt?: string) => {
    setSelectedPresetId(preset.id)
    setAspectRatio(preset.defaultRatio)
    setDurationSec(preset.defaultDuration)
    const pText = (customPrompt ?? prompt).trim()
    const headline =
      pText.length > 0
        ? pText.slice(0, 24)
        : locale === 'zh'
          ? preset.nameZh
          : preset.nameEn
    const sub =
      pText.length > 24
        ? pText
        : locale === 'zh'
          ? preset.descZh
          : preset.descEn
    setActiveScene({
      presetId: preset.id,
      title: headline,
      subtitle: sub,
      accent: preset.accent,
      durationSec: preset.defaultDuration,
      aspectRatio: preset.defaultRatio,
    })
  }

  const handleGenerate = () => {
    const trimmed = prompt.trim()
    const headline = trimmed
      ? trimmed.slice(0, 26)
      : locale === 'zh'
        ? activePreset.nameZh
        : activePreset.nameEn
    const sub = trimmed.length > 26
      ? trimmed
      : locale === 'zh'
        ? activePreset.descZh
        : activePreset.descEn

    setActiveScene({
      presetId: activePreset.id,
      title: headline,
      subtitle: sub,
      accent: activePreset.accent,
      durationSec,
      aspectRatio,
    })
  }

  const categories: { key: MotionCategory; label: string }[] = [
    { key: 'all', label: t('motion.catAll') },
    { key: 'brand', label: t('motion.catBrand') },
    { key: 'knowledge', label: t('motion.catKnowledge') },
    { key: 'vfx', label: t('motion.catVfx') },
    { key: 'story', label: t('motion.catStory') },
  ]

  const quickChips = [
    MOTION_PRESETS.find((p) => p.id === '3d-product-explainer')!,
    MOTION_PRESETS.find((p) => p.id === 'minimal-brand')!,
    MOTION_PRESETS.find((p) => p.id === 'logo-sweep-intro')!,
    MOTION_PRESETS.find((p) => p.id === 'card-product-show')!,
  ]

  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-y-auto bg-[var(--cv-bg)]">
      <div className="mx-auto w-full max-w-5xl px-4 pb-16 pt-8">
        {/* Hero Heading */}
        <div className="mb-6 text-center">
          <div className="mb-2 inline-flex items-center gap-1.5 rounded-full border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-3 py-0.5 text-[11px] font-semibold text-[var(--cv-accent-text)]">
            <Sparkles className="h-3 w-3" />
            <span>Canvloom Motion · Beta · GSAP 60fps</span>
          </div>
          <h1 className="cv-hero-title text-2xl font-bold tracking-tight sm:text-4xl">
            {t('motion.heroTitle')}
          </h1>
        </div>

        {/* Main Motion Composer */}
        <div className="rounded-3xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-3.5 shadow-xl">
          <div className="flex flex-col gap-3 sm:flex-row">
            {/* Left Logo / Ref Upload Box */}
            <input
              ref={logoInputRef}
              type="file"
              accept="image/*"
              className="hidden"
              onChange={(e) => {
                void handleUploadLogo(e.target.files?.[0])
                e.target.value = ''
              }}
            />
            <button
              type="button"
              onClick={() => logoInputRef.current?.click()}
              className="relative flex h-24 w-full shrink-0 flex-col items-center justify-center gap-1.5 overflow-hidden rounded-2xl border border-dashed border-[var(--cv-border)] bg-[var(--cv-well)] text-[11px] text-[var(--cv-text-muted)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)] sm:w-24"
            >
              {uploadingLogo ? (
                <Loader2 className="h-5 w-5 animate-spin text-[var(--cv-accent)]" />
              ) : logoAsset ? (
                <>
                  <img
                    src={logoAsset.url}
                    alt="Logo"
                    className="h-full w-full object-contain p-2"
                  />
                  <span
                    onClick={(e) => {
                      e.stopPropagation()
                      setLogoAsset(null)
                    }}
                    className="absolute right-1 top-1 inline-flex h-5 w-5 items-center justify-center rounded-full bg-black/65 text-white hover:bg-black"
                  >
                    <X className="h-3 w-3" />
                  </span>
                </>
              ) : (
                <>
                  <ImageUp className="h-5 w-5 opacity-75" />
                  <span>{t('motion.uploadLogo')}</span>
                </>
              )}
            </button>

            {/* Center Prompt Box */}
            <div className="flex min-w-0 flex-1 flex-col">
              <textarea
                rows={3}
                value={prompt}
                onChange={(e) => setPrompt(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
                    e.preventDefault()
                    handleGenerate()
                  }
                }}
                placeholder={
                  locale === 'zh' ? activePreset.promptZh : activePreset.promptEn
                }
                className="w-full resize-none bg-transparent text-sm leading-relaxed text-[var(--cv-text)] placeholder:text-[var(--cv-text-muted)] outline-none"
              />
            </div>

            {/* Right Generate Button */}
            <button
              type="button"
              onClick={handleGenerate}
              className="inline-flex h-11 shrink-0 items-center justify-center gap-1.5 rounded-2xl bg-[var(--cv-accent)] px-5 text-sm font-semibold text-[var(--cv-accent-fg)] shadow-sm transition hover:bg-[var(--cv-accent-hover)] sm:h-24 sm:w-28 sm:flex-col"
            >
              <Wand2 className="h-4 w-4" />
              <span>{t('motion.generate')}</span>
            </button>
          </div>

          {/* Bottom Controls Row */}
          <div className="mt-3 flex flex-wrap items-center gap-2 border-t border-[var(--cv-border)] pt-2.5 text-xs">
            {/* Aspect Ratio Pills */}
            <div className="inline-flex items-center gap-1 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-0.5">
              <Ratio className="ml-1.5 h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
              {(['16:9', '9:16', '1:1'] as const).map((r) => (
                <button
                  key={r}
                  type="button"
                  onClick={() => {
                    setAspectRatio(r)
                    if (activeScene) setActiveScene({ ...activeScene, aspectRatio: r })
                  }}
                  className={`rounded-lg px-2 py-1 text-[11px] font-medium transition ${
                    aspectRatio === r
                      ? 'bg-[var(--cv-card)] text-[var(--cv-text)] shadow-xs'
                      : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                  }`}
                >
                  {r}
                </button>
              ))}
            </div>

            {/* Duration Pills */}
            <div className="inline-flex items-center gap-1 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-0.5">
              <Clock className="ml-1.5 h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
              {[5, 8, 12].map((d) => (
                <button
                  key={d}
                  type="button"
                  onClick={() => {
                    setDurationSec(d)
                    if (activeScene) setActiveScene({ ...activeScene, durationSec: d })
                  }}
                  className={`rounded-lg px-2 py-1 text-[11px] font-medium transition ${
                    durationSec === d
                      ? 'bg-[var(--cv-card)] text-[var(--cv-text)] shadow-xs'
                      : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                  }`}
                >
                  {d}s
                </button>
              ))}
            </div>

            <div className="ml-auto inline-flex items-center gap-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1 text-[11px] text-[var(--cv-text-secondary)]">
              <Sparkles className="h-3 w-3 text-[var(--cv-accent)]" />
              <span>
                {locale === 'zh' ? activePreset.nameZh : activePreset.nameEn}
              </span>
            </div>
          </div>
        </div>

        {/* Quick Inspiration Pills */}
        <div className="mt-3.5 flex flex-wrap items-center justify-center gap-2">
          {quickChips.map((chip) => (
            <button
              key={chip.id}
              type="button"
              onClick={() => {
                const text = locale === 'zh' ? chip.promptZh : chip.promptEn
                setPrompt(text)
                launchPreset(chip, text)
              }}
              className="inline-flex items-center gap-1.5 rounded-full border border-[var(--cv-border)] bg-[var(--cv-card)] px-3 py-1.5 text-xs text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
            >
              <span>{locale === 'zh' ? chip.nameZh : chip.nameEn}</span>
              {chip.badgeZh && (
                <span className="rounded bg-[var(--cv-accent-soft)] px-1 py-0.2 text-[9px] font-bold text-[var(--cv-accent-text)]">
                  {locale === 'zh' ? chip.badgeZh : chip.badgeEn}
                </span>
              )}
            </button>
          ))}
        </div>

        {/* Live 60fps Motion Player & Quick Text/Color Editor */}
        {activeScene && (
          <div className="mt-7 space-y-3">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <span className="text-sm font-semibold text-[var(--cv-text)]">
                  {t('motion.previewTitle')}
                </span>
                <span className="rounded-md bg-[var(--cv-accent-soft)] px-2 py-0.5 text-[10px] font-semibold text-[var(--cv-accent-text)]">
                  GSAP 3 · 60fps
                </span>
              </div>
              <button
                type="button"
                onClick={() => setActiveScene(null)}
                className="text-xs text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]"
              >
                {t('motion.closePreview')}
              </button>
            </div>

            <MotionPlayer
              html={activeHtml}
              durationSec={activeScene.durationSec}
              aspectRatio={activeScene.aspectRatio}
              title={activeScene.title}
            />

            {/* Instant Quick-Edit Bar (Edit Headline / Subtitle / Accent without regenerating) */}
            <div className="grid grid-cols-1 gap-2.5 rounded-2xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-3 sm:grid-cols-3">
              <div>
                <label className="mb-1 block text-[10px] font-medium text-[var(--cv-text-muted)]">
                  {t('motion.editHeadline')}
                </label>
                <input
                  type="text"
                  value={activeScene.title}
                  onChange={(e) =>
                    setActiveScene({ ...activeScene, title: e.target.value })
                  }
                  className="h-8 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[10px] font-medium text-[var(--cv-text-muted)]">
                  {t('motion.editSubtitle')}
                </label>
                <input
                  type="text"
                  value={activeScene.subtitle}
                  onChange={(e) =>
                    setActiveScene({ ...activeScene, subtitle: e.target.value })
                  }
                  className="h-8 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                />
              </div>
              <div>
                <label className="mb-1 flex items-center gap-1 text-[10px] font-medium text-[var(--cv-text-muted)]">
                  <Palette className="h-3 w-3" />
                  <span>{t('motion.editAccent')}</span>
                </label>
                <div className="flex h-8 items-center gap-1.5">
                  {ACCENT_SWATCHES.map((hex) => (
                    <button
                      key={hex}
                      type="button"
                      onClick={() =>
                        setActiveScene({ ...activeScene, accent: hex })
                      }
                      style={{ backgroundColor: hex }}
                      className={`h-5 w-5 rounded-full transition ${
                        activeScene.accent === hex
                          ? 'scale-110 ring-2 ring-[var(--cv-text)] ring-offset-2 ring-offset-[var(--cv-card)]'
                          : 'opacity-80 hover:opacity-100'
                      }`}
                    />
                  ))}
                </div>
              </div>
            </div>
          </div>
        )}

        {/* Style Preset Gallery */}
        <div className="mt-9">
          <div className="mb-4 flex flex-wrap items-center gap-2">
            {categories.map((cat) => (
              <button
                key={cat.key}
                type="button"
                onClick={() => setCategory(cat.key)}
                className={`rounded-full px-3.5 py-1.5 text-xs font-medium transition ${
                  category === cat.key
                    ? 'bg-[var(--cv-accent)] text-[var(--cv-accent-fg)]'
                    : 'bg-[var(--cv-card)] text-[var(--cv-text-secondary)] hover:bg-[var(--cv-hover)]'
                }`}
              >
                {cat.label}
              </button>
            ))}
          </div>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {visiblePresets.map((preset) => {
              const isSelected = selectedPresetId === preset.id
              return (
                <div
                  key={preset.id}
                  onClick={() => launchPreset(preset)}
                  className={`group cursor-pointer overflow-hidden rounded-2xl border bg-[var(--cv-card)] transition hover:-translate-y-0.5 hover:shadow-lg ${
                    isSelected
                      ? 'border-[var(--cv-accent)] ring-1 ring-[var(--cv-accent)]'
                      : 'border-[var(--cv-border)]'
                  }`}
                >
                  <div
                    style={{ background: preset.bgPreview }}
                    className="relative flex aspect-video items-center justify-center overflow-hidden p-4"
                  >
                    <div className="rounded-xl bg-black/35 px-3.5 py-2 text-center text-white backdrop-blur-md transition group-hover:scale-105">
                      <div className="text-sm font-bold tracking-wide">
                        {locale === 'zh' ? preset.nameZh : preset.nameEn}
                      </div>
                      <div className="mt-0.5 text-[10px] text-white/80">
                        {preset.defaultDuration}s · {preset.defaultRatio} · 60fps
                      </div>
                    </div>

                    <div className="absolute bottom-2.5 right-2.5 inline-flex h-8 items-center gap-1 rounded-full bg-black/70 px-3 text-[11px] font-semibold text-white opacity-0 backdrop-blur-sm transition group-hover:opacity-100">
                      <Play className="h-3 w-3 fill-current" />
                      <span>{t('motion.tryPreset')}</span>
                    </div>
                  </div>
                  <div className="p-3">
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-xs font-semibold text-[var(--cv-text)]">
                        {locale === 'zh' ? preset.nameZh : preset.nameEn}
                      </span>
                      {preset.badgeZh && (
                        <span className="rounded bg-[var(--cv-accent-soft)] px-1.5 py-0.5 text-[10px] font-semibold text-[var(--cv-accent-text)]">
                          {locale === 'zh' ? preset.badgeZh : preset.badgeEn}
                        </span>
                      )}
                    </div>
                    <p className="mt-1 line-clamp-1 text-[11px] text-[var(--cv-text-muted)]">
                      {locale === 'zh' ? preset.descZh : preset.descEn}
                    </p>
                  </div>
                </div>
              )
            })}
          </div>
        </div>
      </div>
    </div>
  )
}
