import { useState, type ReactNode } from 'react'
import { ChevronDown, ChevronRight, Code2, Shield, SlidersHorizontal } from 'lucide-react'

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
  // Developer Info sub-drawer is ALWAYS collapsed by default, even when Advanced Settings opens
  const [devInfoOpen, setDevInfoOpen] = useState(false)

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
        className="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2.5 text-left focus-visible:ring-2 focus-visible:ring-[var(--cv-accent)]"
      >
        <div className="min-w-0">
          <span className="flex items-center gap-1.5 text-[13px] font-semibold text-[var(--cv-text)]">
            {open ? (
              <ChevronDown className="h-4 w-4 shrink-0 text-[var(--cv-text-muted)]" />
            ) : (
              <ChevronRight className="h-4 w-4 shrink-0 text-[var(--cv-text-muted)]" />
            )}
            <SlidersHorizontal className="h-4 w-4 shrink-0 text-[var(--cv-text-muted)]" />
            <span>{locale === 'zh' ? '高级设置' : 'Advanced Settings'}</span>
          </span>
          <p className="mt-0.5 pl-5 text-[12px] text-[var(--cv-text-muted)]">
            {locale === 'zh'
              ? '配置渲染、创意简报和高级制作参数'
              : 'Configure rendering, creative brief, and advanced options'}
          </p>
        </div>
        <span className="shrink-0 rounded-full border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 py-0.5 text-[12px] font-medium text-[var(--cv-text-secondary)]">
          {open
            ? locale === 'zh'
              ? '已展开'
              : 'Open'
            : locale === 'zh'
              ? '收起'
              : 'Closed'}
        </span>
      </button>

      {open && (
        <div
          data-testid="motion-advanced-settings-panel"
          className="max-h-[440px] space-y-2.5 overflow-y-auto border-t border-[var(--cv-border)] px-3 py-3"
        >
          {/* Creation-focused advanced controls */}
          {children}

          {/* Collapsible Developer Info at the very bottom (default CLOSED) */}
          <div
            data-testid="motion-developer-info"
            data-open={devInfoOpen ? 'true' : 'false'}
            className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)]"
          >
            <button
              type="button"
              data-testid="motion-developer-info-toggle"
              aria-expanded={devInfoOpen}
              onClick={() => setDevInfoOpen((v) => !v)}
              className="flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left text-[12px] font-medium text-[var(--cv-text-secondary)] hover:text-[var(--cv-text)] focus-visible:ring-2 focus-visible:ring-[var(--cv-accent)]"
            >
              <span className="flex items-center gap-1.5">
                {devInfoOpen ? (
                  <ChevronDown className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
                ) : (
                  <ChevronRight className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
                )}
                <Code2 className="h-3.5 w-3.5 text-[var(--cv-text-muted)]" />
                <span>{locale === 'zh' ? '开发者信息' : 'Developer Info'}</span>
              </span>
              <span className="text-[12px] text-[var(--cv-text-muted)]">
                {devInfoOpen
                  ? locale === 'zh'
                    ? '隐藏'
                    : 'Hide'
                  : locale === 'zh'
                    ? '查看'
                    : 'Show'}
              </span>
            </button>

            {devInfoOpen && (
              <div
                data-testid="motion-developer-info-panel"
                className="space-y-1.5 border-t border-[var(--cv-border)] px-2.5 py-2 text-[12px] text-[var(--cv-text-muted)]"
              >
                <div
                  data-testid="motion-advanced-tech-summary"
                  className="space-y-1"
                >
                  <div className="flex items-center gap-1.5 font-semibold text-[var(--cv-text)]">
                    <Shield className="h-3.5 w-3.5" style={{ color: 'var(--cv-ok-text)' }} />
                    <span>
                      {locale === 'zh'
                        ? '运行环境与安全沙盒'
                        : 'Runtime & Security Sandbox'}
                    </span>
                  </div>
                  <div className="grid grid-cols-2 gap-1 font-mono text-[12px]">
                    <span>
                      {locale === 'zh' ? `供应商: ${providerCount}` : `Providers: ${providerCount}`}
                    </span>
                    <span className="truncate">
                      {locale === 'zh' ? `模型: ${activeModelLabel}` : `Model: ${activeModelLabel}`}
                    </span>
                    <span>CSP: Strict</span>
                    <span>Sandbox: allow-scripts</span>
                  </div>
                  <div className="text-[12px] text-[var(--cv-text-muted)]">
                    {locale === 'zh'
                      ? '默认策略：标准兼容模式（高级制作选项默认关闭）'
                      : 'Default policy: Standard compatibility (advanced options off by default)'}
                  </div>
                </div>
              </div>
            )}
          </div>
        </div>
      )}
    </section>
  )
}
