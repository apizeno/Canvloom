import type { ReactNode } from 'react'
import { ChevronDown, ChevronRight, Shield, SlidersHorizontal } from 'lucide-react'

interface AdvancedSettingsDrawerProps {
  locale: 'zh' | 'en'
  open: boolean
  onToggle: () => void
  providerCount: number
  activeModelLabel: string
  children: ReactNode
}

export function AdvancedSettingsDrawer({
  locale,
  open,
  onToggle,
  providerCount,
  activeModelLabel,
  children,
}: AdvancedSettingsDrawerProps) {
  return (
    <section
      data-testid="motion-advanced-settings"
      data-open={open ? 'true' : 'false'}
      className="rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)]"
    >
      <button
        type="button"
        data-testid="motion-advanced-settings-toggle"
        aria-expanded={open}
        onClick={onToggle}
        className="flex w-full items-center justify-between gap-2 px-2.5 py-2 text-left"
      >
        <div className="min-w-0">
          <span className="flex items-center gap-1.5 text-[11px] font-semibold text-[var(--cv-text)]">
            {open ? (
              <ChevronDown className="h-3.5 w-3.5 shrink-0 text-[var(--cv-text-muted)]" />
            ) : (
              <ChevronRight className="h-3.5 w-3.5 shrink-0 text-[var(--cv-text-muted)]" />
            )}
            <SlidersHorizontal className="h-3.5 w-3.5 shrink-0 text-[var(--cv-text-muted)]" />
            <span>{locale === 'zh' ? '高级设置' : 'Advanced Settings'}</span>
          </span>
          <p className="mt-0.5 pl-5 text-[9px] text-[var(--cv-text-muted)]">
            {locale === 'zh'
              ? '配置渲染、沙盒和高级制作参数'
              : 'Configure rendering, sandbox, and advanced production options'}
          </p>
        </div>
        <span className="shrink-0 rounded-full bg-[var(--cv-card)] px-1.5 py-0.5 text-[9px] text-[var(--cv-text-muted)]">
          {open
            ? locale === 'zh'
              ? '已展开'
              : 'Open'
            : locale === 'zh'
              ? '已折叠'
              : 'Collapsed'}
        </span>
      </button>

      {open && (
        <div
          data-testid="motion-advanced-settings-panel"
          className="max-h-[420px] space-y-2.5 overflow-y-auto border-t border-[var(--cv-border)] px-2.5 py-2.5"
        >
          {/* Technical Environment Summary (moved out of primary toolbar) */}
          <div
            data-testid="motion-advanced-tech-summary"
            className="space-y-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-2 text-[9.5px] text-[var(--cv-text-muted)]"
          >
            <div className="flex items-center gap-1 font-semibold text-[var(--cv-text)]">
              <Shield className="h-3 w-3 text-emerald-500" />
              <span>
                {locale === 'zh'
                  ? '运行环境与安全沙盒'
                  : 'Runtime & Security Sandbox'}
              </span>
            </div>
            <div className="grid grid-cols-2 gap-1 font-mono text-[9px]">
              <span>
                {locale === 'zh' ? `供应商: ${providerCount}` : `Providers: ${providerCount}`}
              </span>
              <span className="truncate">
                {locale === 'zh' ? `模型: ${activeModelLabel}` : `Model: ${activeModelLabel}`}
              </span>
              <span>CSP: Strict</span>
              <span>Sandbox: allow-scripts</span>
            </div>
            <div className="text-[8.5px] text-[var(--cv-text-muted)]">
              {locale === 'zh'
                ? '默认策略：Static Compatibility（高级制作选项默认关闭）'
                : 'Default policy: Static Compatibility (advanced production options off by default)'}
            </div>
          </div>

          {children}
        </div>
      )}
    </section>
  )
}
