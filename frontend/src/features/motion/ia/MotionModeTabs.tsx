import type { MotionEntryMode } from '../../../api/client'

interface MotionModeTabsProps {
  entryMode: MotionEntryMode
  locale: 'zh' | 'en'
  onSwitchMode: (next: MotionEntryMode) => void
}

const MODE_ITEMS: {
  id: MotionEntryMode
  labelZh: string
  labelEn: string
  hintZh: string
  hintEn: string
}[] = [
  {
    id: 'free',
    labelZh: '自由创作',
    labelEn: 'Free Create',
    hintZh: 'Prompt 驱动 · 快速生成',
    hintEn: 'Prompt-first · Fast generate',
  },
  {
    id: 'template',
    labelZh: '模板创作',
    labelEn: 'Templates',
    hintZh: '选择模板 · 填表实例化',
    hintEn: 'Template-first · Fill & render',
  },
  {
    id: 'pro',
    labelZh: '专业创作',
    labelEn: 'Pro Edit',
    hintZh: '镜头对象 · 精修导出',
    hintEn: 'Edit-first · Shots & patch',
  },
]

export function MotionModeTabs({
  entryMode,
  locale,
  onSwitchMode,
}: MotionModeTabsProps) {
  const activeItem = MODE_ITEMS.find((m) => m.id === entryMode) ?? MODE_ITEMS[0]

  return (
    <div className="space-y-1">
      <div
        data-testid="motion-entry-switcher"
        role="tablist"
        aria-label={locale === 'zh' ? '创作模式切换' : 'Creation workflow modes'}
        className="grid grid-cols-3 gap-1 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-0.5"
      >
        {MODE_ITEMS.map((item) => {
          const active = entryMode === item.id
          return (
            <button
              key={item.id}
              type="button"
              role="tab"
              aria-selected={active}
              data-testid={`motion-entry-${item.id}`}
              data-active={active ? 'true' : 'false'}
              onClick={() => onSwitchMode(item.id)}
              className={`rounded-lg py-1.5 text-[11px] font-semibold transition ${
                active
                  ? 'bg-[var(--cv-accent)] text-[var(--cv-accent-fg)] shadow-xs'
                  : 'text-[var(--cv-text-muted)] hover:text-[var(--cv-text)]'
              }`}
            >
              {locale === 'zh' ? item.labelZh : item.labelEn}
            </button>
          )
        })}
      </div>
      <div
        data-testid="motion-entry-mode-hint"
        className="px-1 text-[10px] text-[var(--cv-text-muted)]"
      >
        {locale === 'zh' ? activeItem.hintZh : activeItem.hintEn}
      </div>
    </div>
  )
}
