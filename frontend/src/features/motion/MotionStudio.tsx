import { useMemo, useRef, useState } from 'react'
import {
  Clock,
  ImageUp,
  Layers,
  Loader2,
  Palette,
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
  MOTION_ASPECT_RATIOS,
  MOTION_DURATION_PRESETS,
  MOTION_PRESETS,
  type MotionAspectRatio,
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

  const initialPreset =
    MOTION_PRESETS.find((p) => p.id === '3d-product-explainer') ??
    MOTION_PRESETS[0]

  const [selectedPresetId, setSelectedPresetId] = useState<string>(
    initialPreset.id,
  )
  const [category, setCategory] = useState<MotionCategory>('all')
  const [prompt, setPrompt] = useState('')
  const [logoAsset, setLogoAsset] = useState<AssetItem | null>(null)
  const [uploadingLogo, setUploadingLogo] = useState(false)

  // Always-live stage scene — opens directly into a running 60fps workbench
  const [scene, setScene] = useState<{
    presetId: string
    title: string
    subtitle: string
    accent: string
    durationSec: number
    aspectRatio: MotionAspectRatio
  }>({
    presetId: initialPreset.id,
    title: locale === 'zh' ? initialPreset.nameZh : initialPreset.nameEn,
    subtitle: locale === 'zh' ? initialPreset.descZh : initialPreset.descEn,
    accent: initialPreset.accent,
    durationSec: initialPreset.defaultDuration,
    aspectRatio: initialPreset.defaultRatio,
  })

  const activePreset =
    MOTION_PRESETS.find((p) => p.id === selectedPresetId) ?? MOTION_PRESETS[0]

  const visiblePresets =
    category === 'all'
      ? MOTION_PRESETS
      : MOTION_PRESETS.filter((p) => p.category === category)

  const activeHtml = useMemo(
    () =>
      buildDemoMotionHtml({
        presetId: scene.presetId,
        title: scene.title,
        subtitle: scene.subtitle,
        accent: scene.accent,
        durationSec: scene.durationSec,
        logoUrl: logoAsset?.url ?? null,
      }),
    [scene, logoAsset],
  )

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

  const selectPreset = (preset: MotionPreset) => {
    setSelectedPresetId(preset.id)
    setScene({
      presetId: preset.id,
      title: prompt.trim()
        ? prompt.trim().slice(0, 26)
        : locale === 'zh'
          ? preset.nameZh
          : preset.nameEn,
      subtitle:
        prompt.trim().length > 26
          ? prompt.trim()
          : locale === 'zh'
            ? preset.descZh
            : preset.descEn,
      accent: preset.accent,
      durationSec: preset.defaultDuration,
      aspectRatio: preset.defaultRatio,
    })
  }

  const handleApplyPrompt = () => {
    const trimmed = prompt.trim()
    setScene((prev) => ({
      ...prev,
      presetId: activePreset.id,
      title: trimmed
        ? trimmed.slice(0, 26)
        : locale === 'zh'
          ? activePreset.nameZh
          : activePreset.nameEn,
      subtitle:
        trimmed.length > 26
          ? trimmed
          : prev.subtitle ||
            (locale === 'zh' ? activePreset.descZh : activePreset.descEn),
    }))
  }

  const categories: { key: MotionCategory; label: string }[] = [
    { key: 'all', label: t('motion.catAll') },
    { key: 'brand', label: t('motion.catBrand') },
    { key: 'knowledge', label: t('motion.catKnowledge') },
    { key: 'vfx', label: t('motion.catVfx') },
    { key: 'story', label: t('motion.catStory') },
  ]

  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-hidden bg-[var(--cv-bg)] lg:flex-row">
      {/* Left: Canvloom Motion Director & Inspector Rail */}
      <aside className="flex w-full shrink-0 flex-col border-b border-[var(--cv-border)] bg-[var(--cv-card)] lg:w-[348px] lg:border-b-0 lg:border-r">
        {/* Rail Brand Header */}
        <div className="flex h-11 shrink-0 items-center justify-between border-b border-[var(--cv-border)] px-4">
          <div className="flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-[var(--cv-accent)]" />
            <span className="text-xs font-bold tracking-tight text-[var(--cv-text)]">
              Canvloom Motion
            </span>
          </div>
          <span className="rounded-md bg-[var(--cv-accent-soft)] px-2 py-0.5 font-mono text-[10px] font-semibold text-[var(--cv-accent-text)]">
            Beta
          </span>
        </div>

        {/* Scrollable Inspector Controls */}
        <div className="min-h-0 flex-1 space-y-4 overflow-y-auto p-4">
          {/* 1. Director Prompt + Logo Slot */}
          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <label className="text-[11px] font-semibold text-[var(--cv-text)]">
                {t('motion.directorPrompt')}
              </label>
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
              {logoAsset ? (
                <div className="inline-flex items-center gap-1.5 rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-1.5 py-0.5 text-[10px] text-[var(--cv-accent-text)]">
                  <img
                    src={logoAsset.url}
                    alt="Logo"
                    className="h-3.5 w-3.5 rounded object-contain"
                  />
                  <span>Logo</span>
                  <button
                    type="button"
                    onClick={() => setLogoAsset(null)}
                    className="hover:opacity-75"
                  >
                    <X className="h-3 w-3" />
                  </button>
                </div>
              ) : (
                <button
                  type="button"
                  onClick={() => logoInputRef.current?.click()}
                  className="inline-flex items-center gap-1 rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-0.5 text-[10px] font-medium text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
                >
                  {uploadingLogo ? (
                    <Loader2 className="h-3 w-3 animate-spin" />
                  ) : (
                    <ImageUp className="h-3 w-3" />
                  )}
                  <span>{t('motion.uploadLogo')}</span>
                </button>
              )}
            </div>

            <textarea
              rows={3}
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
                  e.preventDefault()
                  handleApplyPrompt()
                }
              }}
              placeholder={
                locale === 'zh' ? activePreset.promptZh : activePreset.promptEn
              }
              className="w-full resize-none rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5 text-xs leading-relaxed text-[var(--cv-text)] placeholder:text-[var(--cv-text-muted)] outline-none focus:border-[var(--cv-accent)]"
            />
          </div>

          {/* 2. Stage Specs (7 Aspect Ratios + 3s~60s Flexible Duration) */}
          <div className="space-y-3">
            <div className="space-y-1.5">
              <div className="flex items-center justify-between">
                <span className="flex items-center gap-1 text-[10px] font-medium text-[var(--cv-text-muted)]">
                  <Ratio className="h-3 w-3" />
                  <span>{t('studio.ratioMenuTitle')}</span>
                </span>
                <span className="font-mono text-[10px] text-[var(--cv-text-muted)]">
                  {
                    MOTION_ASPECT_RATIOS.find((r) => r.value === scene.aspectRatio)
                      ?.resolution
                  }
                </span>
              </div>
              <div className="grid grid-cols-4 gap-1">
                {MOTION_ASPECT_RATIOS.map((r) => (
                  <button
                    key={r.value}
                    type="button"
                    onClick={() =>
                      setScene((prev) => ({ ...prev, aspectRatio: r.value }))
                    }
                    className={`rounded-lg border py-1 font-mono text-[10px] font-medium transition ${
                      scene.aspectRatio === r.value
                        ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                        : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:text-[var(--cv-text)]'
                    }`}
                  >
                    {r.value}
                  </button>
                ))}
              </div>
            </div>

            <div className="space-y-1.5">
              <div className="flex items-center justify-between">
                <span className="flex items-center gap-1 text-[10px] font-medium text-[var(--cv-text-muted)]">
                  <Clock className="h-3 w-3" />
                  <span>{t('inspector.duration')}</span>
                </span>
                <span className="rounded bg-[var(--cv-accent-soft)] px-1.5 py-0.2 font-mono text-[10px] font-semibold text-[var(--cv-accent-text)]">
                  {scene.durationSec}s
                </span>
              </div>
              <div className="grid grid-cols-7 gap-1">
                {MOTION_DURATION_PRESETS.map((d) => (
                  <button
                    key={d}
                    type="button"
                    onClick={() =>
                      setScene((prev) => ({ ...prev, durationSec: d }))
                    }
                    className={`rounded-md border py-1 font-mono text-[10px] font-medium transition ${
                      scene.durationSec === d
                        ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                        : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:text-[var(--cv-text)]'
                    }`}
                  >
                    {d}s
                  </button>
                ))}
              </div>
              <input
                type="range"
                min={3}
                max={60}
                step={1}
                value={scene.durationSec}
                onChange={(e) =>
                  setScene((prev) => ({
                    ...prev,
                    durationSec: Number(e.target.value),
                  }))
                }
                aria-label="Motion duration seconds"
                className="h-1.5 w-full cursor-pointer accent-[var(--cv-accent)]"
              />
            </div>
          </div>

          {/* 3. Style Presets (Compact 2-Col Studio Swatches) */}
          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <span className="flex items-center gap-1 text-[11px] font-semibold text-[var(--cv-text)]">
                <Layers className="h-3.5 w-3.5 text-[var(--cv-accent)]" />
                <span>{t('motion.stylePresets')}</span>
              </span>
              <span className="font-mono text-[10px] text-[var(--cv-text-muted)]">
                {visiblePresets.length}
              </span>
            </div>

            <div className="flex flex-wrap gap-1">
              {categories.map((cat) => (
                <button
                  key={cat.key}
                  type="button"
                  onClick={() => setCategory(cat.key)}
                  className={`rounded-md px-2 py-0.5 text-[10px] font-medium transition ${
                    category === cat.key
                      ? 'bg-[var(--cv-accent)] text-[var(--cv-accent-fg)]'
                      : 'bg-[var(--cv-well)] text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
                  }`}
                >
                  {cat.label}
                </button>
              ))}
            </div>

            <div className="grid grid-cols-2 gap-1.5">
              {visiblePresets.map((preset) => {
                const selected = selectedPresetId === preset.id
                return (
                  <button
                    key={preset.id}
                    type="button"
                    onClick={() => selectPreset(preset)}
                    className={`group flex flex-col overflow-hidden rounded-xl border text-left transition ${
                      selected
                        ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)]'
                        : 'border-[var(--cv-border)] bg-[var(--cv-well)] hover:border-[var(--cv-text-muted)]'
                    }`}
                  >
                    <div
                      style={{ background: preset.bgPreview }}
                      className="h-9 w-full border-b border-black/10"
                    />
                    <div className="px-2 py-1.5">
                      <div className="truncate text-[11px] font-semibold text-[var(--cv-text)]">
                        {locale === 'zh' ? preset.nameZh : preset.nameEn}
                      </div>
                      <div className="mt-0.5 truncate text-[9px] text-[var(--cv-text-muted)]">
                        {preset.defaultDuration}s · {preset.defaultRatio}
                      </div>
                    </div>
                  </button>
                )
              })}
            </div>
          </div>

          {/* 4. Live Stage Properties (Instant Edit without Regenerating) */}
          <div className="space-y-2.5 border-t border-[var(--cv-border)] pt-3">
            <span className="text-[11px] font-semibold text-[var(--cv-text)]">
              {t('motion.liveProps')}
            </span>

            <div>
              <label className="mb-1 block text-[10px] font-medium text-[var(--cv-text-muted)]">
                {t('motion.editHeadline')}
              </label>
              <input
                type="text"
                value={scene.title}
                onChange={(e) =>
                  setScene((prev) => ({ ...prev, title: e.target.value }))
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
                value={scene.subtitle}
                onChange={(e) =>
                  setScene((prev) => ({ ...prev, subtitle: e.target.value }))
                }
                className="h-8 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 text-xs text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
              />
            </div>

            <div>
              <label className="mb-1.5 flex items-center gap-1 text-[10px] font-medium text-[var(--cv-text-muted)]">
                <Palette className="h-3 w-3" />
                <span>{t('motion.editAccent')}</span>
              </label>
              <div className="flex items-center gap-2">
                {ACCENT_SWATCHES.map((hex) => (
                  <button
                    key={hex}
                    type="button"
                    onClick={() =>
                      setScene((prev) => ({ ...prev, accent: hex }))
                    }
                    style={{ backgroundColor: hex }}
                    className={`h-5 w-5 rounded-full transition ${
                      scene.accent === hex
                        ? 'scale-110 ring-2 ring-[var(--cv-text)] ring-offset-2 ring-offset-[var(--cv-card)]'
                        : 'opacity-80 hover:opacity-100'
                    }`}
                  />
                ))}
              </div>
            </div>
          </div>
        </div>

        {/* Sticky Bottom CTA */}
        <div className="shrink-0 border-t border-[var(--cv-border)] p-3">
          <button
            type="button"
            onClick={handleApplyPrompt}
            className="inline-flex h-9 w-full items-center justify-center gap-1.5 rounded-xl bg-[var(--cv-accent)] text-xs font-semibold text-[var(--cv-accent-fg)] shadow-sm transition hover:bg-[var(--cv-accent-hover)]"
          >
            <Wand2 className="h-3.5 w-3.5" />
            <span>{t('motion.generate')}</span>
          </button>
        </div>
      </aside>

      {/* Right: Live 60fps Dot-Grid Stage + Precision Timeline Dock */}
      <MotionPlayer
        html={activeHtml}
        durationSec={scene.durationSec}
        aspectRatio={scene.aspectRatio}
        title={scene.title}
        presetLabel={locale === 'zh' ? activePreset.nameZh : activePreset.nameEn}
      />
    </div>
  )
}
