import { Layers } from 'lucide-react'
import type { MotionCategory, MotionPreset } from '../motionPresets'

interface StyleSectionProps {
  locale: 'zh' | 'en'
  presets: MotionPreset[]
  selectedPresetId: string
  category: MotionCategory
  categories: { key: MotionCategory; label: string }[]
  autoStyle: boolean
  expanded: boolean
  onToggleAutoStyle: () => void
  onSelectCategory: (cat: MotionCategory) => void
  onSelectPreset: (preset: MotionPreset) => void
  onToggleExpanded: () => void
  autoStyleLabel: string
  autoStyleHint: string
  sectionTitle: string
}

export function StyleSection({
  locale,
  presets,
  selectedPresetId,
  category,
  categories,
  autoStyle,
  expanded,
  onToggleAutoStyle,
  onSelectCategory,
  onSelectPreset,
  onToggleExpanded,
  autoStyleLabel,
  autoStyleHint,
  sectionTitle,
}: StyleSectionProps) {
  // Default compact view: show current selected preset + up to 3 recommended presets (max 4 total)
  const displayedPresets = expanded
    ? presets
    : (() => {
        const picked: MotionPreset[] = []
        const current = presets.find((p) => p.id === selectedPresetId)
        if (current) picked.push(current)
        for (const p of presets) {
          if (picked.length >= 4) break
          if (!picked.some((x) => x.id === p.id)) picked.push(p)
        }
        return picked
      })()

  return (
    <section
      data-testid="motion-style-presets-section"
      data-expanded={expanded ? 'true' : 'false'}
      className="space-y-2 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5"
    >
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1 text-[11px] font-semibold text-[var(--cv-text)]">
          <Layers className="h-3.5 w-3.5 text-[var(--cv-accent)]" />
          <span>{sectionTitle}</span>
        </span>
        <div className="flex items-center gap-1.5">
          <button
            type="button"
            data-testid="motion-auto-style-toggle"
            data-active={autoStyle ? 'true' : 'false'}
            title={autoStyleHint}
            onClick={onToggleAutoStyle}
            className={`rounded-md border px-1.5 py-0.5 text-[9px] font-medium transition ${
              autoStyle
                ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                : 'border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
            }`}
          >
            {autoStyleLabel}
          </button>
          <button
            type="button"
            data-testid="motion-style-view-all-btn"
            onClick={onToggleExpanded}
            className="rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px] font-medium text-[var(--cv-accent-text)] hover:border-[var(--cv-accent)]"
          >
            {expanded
              ? locale === 'zh'
                ? '收起风格'
                : 'Collapse'
              : locale === 'zh'
                ? `查看全部 (${presets.length})`
                : `View All (${presets.length})`}
          </button>
        </div>
      </div>

      <p className="text-[9px] text-[var(--cv-text-muted)]">
        {locale === 'zh'
          ? '风格仅影响视觉基因与色彩质感，不改变模板镜头结构。'
          : 'Styles adjust visual DNA & palette only without altering template shot structure.'}
      </p>

      {expanded && (
        <div className="flex flex-wrap gap-1">
          {categories.map((cat) => (
            <button
              key={cat.key}
              type="button"
              data-testid={`motion-style-cat-${cat.key}`}
              onClick={() => onSelectCategory(cat.key)}
              className={`rounded-md px-2 py-0.5 text-[10px] font-medium transition ${
                category === cat.key
                  ? 'bg-[var(--cv-accent)] text-[var(--cv-accent-fg)]'
                  : 'bg-[var(--cv-card)] text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
              }`}
            >
              {cat.label}
            </button>
          ))}
        </div>
      )}

      <div
        data-testid="motion-style-presets-grid"
        className="grid grid-cols-2 gap-1.5"
      >
        {displayedPresets.map((preset) => {
          const selected = selectedPresetId === preset.id
          return (
            <button
              key={preset.id}
              type="button"
              data-testid="motion-style-preset-card"
              data-preset-id={preset.id}
              data-selected={selected ? 'true' : 'false'}
              onClick={() => onSelectPreset(preset)}
              className={`group flex min-w-0 flex-col overflow-hidden rounded-xl border text-left transition ${
                selected
                  ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)]'
                  : 'border-[var(--cv-border)] bg-[var(--cv-card)] hover:border-[var(--cv-text-muted)]'
              }`}
            >
              {preset.thumbnailUrl ? (
                <div className="relative h-14 w-full overflow-hidden border-b border-black/10 bg-[#0d1020]">
                  <img
                    src={preset.thumbnailUrl}
                    alt={locale === 'zh' ? preset.nameZh : preset.nameEn}
                    className="h-full w-full object-cover"
                    loading="lazy"
                  />
                </div>
              ) : (
                <div
                  style={{ background: preset.bgPreview }}
                  className="h-7 w-full border-b border-black/10"
                />
              )}
              <div className="flex flex-1 flex-col justify-between px-2 py-1.5">
                <div>
                  <div className="truncate text-[11px] font-semibold text-[var(--cv-text)]">
                    {locale === 'zh' ? preset.nameZh : preset.nameEn}
                  </div>
                  <div className="mt-0.5 truncate text-[10px] text-[var(--cv-text-secondary)]">
                    {preset.defaultDuration}s · {preset.defaultRatio}
                  </div>
                  {(locale === 'zh' ? preset.tagsZh : preset.tagsEn)?.length ? (
                    <div className="mt-1 flex flex-wrap gap-1">
                      {(locale === 'zh' ? preset.tagsZh : preset.tagsEn)!.slice(0, 2).map((tag) => (
                        <span
                          key={tag}
                          className="rounded bg-[var(--cv-well)] px-1.5 py-0.5 text-[9.5px] font-medium text-[var(--cv-text-secondary)]"
                        >
                          {tag}
                        </span>
                      ))}
                    </div>
                  ) : null}
                </div>
                {preset.thumbnailUrl && (
                  <div className="mt-1.5 text-[10px] font-semibold text-[var(--cv-accent-text)]">
                    {selected
                      ? locale === 'zh'
                        ? '当前已选'
                        : 'Selected'
                      : locale === 'zh'
                        ? '使用此风格'
                        : 'Use Style'}
                  </div>
                )}
              </div>
            </button>
          )
        })}
      </div>
    </section>
  )
}
