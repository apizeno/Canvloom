import type { TemplateCategoryKey } from '../motionStudioStore'

interface TemplateCategoryTabsProps {
  locale: 'zh' | 'en'
  value: TemplateCategoryKey
  onChange: (next: TemplateCategoryKey) => void
}

const CATEGORIES: { key: TemplateCategoryKey; zh: string; en: string }[] = [
  { key: 'all', zh: '全部', en: 'All' },
  { key: 'official', zh: '官方精品模板', en: 'Official' },
  { key: 'user', zh: '用户模板', en: 'User HTML' },
  { key: 'experimental', zh: '实验性模板', en: 'Experimental' },
  { key: 'legacy', zh: '历史兼容模板', en: 'Legacy Recipes' },
]

export function TemplateCategoryTabs({
  locale,
  value,
  onChange,
}: TemplateCategoryTabsProps) {
  return (
    <div
      data-testid="motion-template-category-tabs"
      className="flex flex-wrap gap-1"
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
            className={`rounded-md border px-2 py-0.5 text-[9.5px] font-medium transition ${
              active
                ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
            }`}
          >
            {locale === 'zh' ? cat.zh : cat.en}
          </button>
        )
      })}
    </div>
  )
}
