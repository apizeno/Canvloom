import type { TemplateCategoryKey } from '../motionStudioStore'

interface TemplateCategoryTabsProps {
  locale: 'zh' | 'en'
  value: TemplateCategoryKey
  onChange: (next: TemplateCategoryKey) => void
}

const CATEGORIES: { key: TemplateCategoryKey; zh: string; en: string }[] = [
  { key: 'all', zh: '全部', en: 'All' },
  { key: 'official', zh: '精选模板', en: 'Featured' },
  { key: 'user', zh: '用户模板', en: 'User Templates' },
  { key: 'experimental', zh: '更多模板', en: 'More' },
  { key: 'legacy', zh: '经典配方', en: 'Classic Recipes' },
]

export function TemplateCategoryTabs({
  locale,
  value,
  onChange,
}: TemplateCategoryTabsProps) {
  return (
    <div
      data-testid="motion-template-category-tabs"
      className="flex flex-wrap gap-1.5"
    >
      {CATEGORIES.map((cat) => {
        const active = value === cat.key
        return (
          <button
            key={cat.key}
            type="button"
            data-testid={`motion-tpl-cat-${cat.key}`}
            data-active={active ? 'true' : 'false'}
            onClick={() => onChange(cat.key)}
            className={`rounded-lg border px-2.5 py-1 text-[12px] font-medium transition focus-visible:ring-2 focus-visible:ring-[var(--cv-accent)] ${
              active
                ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)] hover:text-[var(--cv-text)]'
            }`}
          >
            {locale === 'zh' ? cat.zh : cat.en}
          </button>
        )
      })}
    </div>
  )
}
