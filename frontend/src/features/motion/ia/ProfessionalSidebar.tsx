import { useMemo, useState } from 'react'
import {
  ArrowLeft,
  Box,
  Check,
  Film,
  History,
  Palette,
  Save,
  Scissors,
  Undo2,
} from 'lucide-react'
import type { MotionSpec } from '../../../api/client'
import type { MotionVersionEntry } from '../motionVersionState'

interface ProfessionalSidebarProps {
  locale: 'zh' | 'en'
  spec: MotionSpec | null
  hasAiOrTemplateHtml: boolean
  activeTemplateId: string | null
  sceneTitle: string
  sceneSubtitle: string
  sceneAccent: string
  accentSwatches: string[]
  selectedObjectId: string | null
  versionHistory: MotionVersionEntry[]
  activeVersion: number
  exporting: boolean
  onReturnToCreate: () => void
  onSelectObjectId: (id: string | null) => void
  onSeekToSec: (sec: number) => void
  onUpdateSceneProps: (patch: { title?: string; subtitle?: string; accent?: string }) => void
  onApplyLocalEdit: (instruction: string, targetObjectId: string | null) => void
  onUndoVersion: () => void
  onSelectVersion: (v: MotionVersionEntry) => void
  onSaveVersion: () => void
  onExportMp4: () => void
}

export function ProfessionalSidebar({
  locale,
  spec,
  hasAiOrTemplateHtml,
  activeTemplateId,
  sceneTitle,
  sceneSubtitle,
  sceneAccent,
  accentSwatches,
  selectedObjectId,
  versionHistory,
  activeVersion,
  exporting,
  onReturnToCreate,
  onSelectObjectId,
  onSeekToSec,
  onUpdateSceneProps,
  onApplyLocalEdit,
  onUndoVersion,
  onSelectVersion,
  onSaveVersion,
  onExportMp4,
}: ProfessionalSidebarProps) {
  const [patchNote, setPatchNote] = useState('')
  const [savedFeedback, setSavedFeedback] = useState(false)

  const shots = useMemo(() => {
    if (spec?.scenes && spec.scenes.length > 0) {
      return spec.scenes.map((s, idx) => ({
        id: s.id || `shot-${idx + 1}`,
        title: s.purpose || s.visual || (locale === 'zh' ? `镜头 ${idx + 1}` : `Shot ${idx + 1}`),
        startSec: s.start ?? 0,
        endSec: s.end ?? 0,
      }))
    }
    return [
      { id: 'shot-1', title: locale === 'zh' ? '开场镜头 (Intro)' : 'Intro Shot', startSec: 0, endSec: 2 },
      { id: 'shot-2', title: locale === 'zh' ? '主体镜头 (Main)' : 'Main Shot', startSec: 2, endSec: 6 },
      { id: 'shot-3', title: locale === 'zh' ? '落版镜头 (Outro)' : 'Outro Shot', startSec: 6, endSec: 8 },
    ]
  }, [spec, locale])

  const objects = useMemo(() => {
    const raw = (spec as unknown as { objects?: Array<{ id: string; role?: string; type?: string; text?: string }> } | null)
      ?.objects
    if (Array.isArray(raw) && raw.length > 0) {
      return raw.map((o) => ({
        id: o.id,
        label: o.text || o.role || o.type || o.id,
        kind: o.type || o.role || 'object',
      }))
    }
    if (activeTemplateId === 'tpl-star-rain-newyear') {
      return [
        { id: 'obj-code-rain', label: '代码雨背景', kind: 'canvas-layer' },
        { id: 'obj-countdown', label: '午夜倒计时', kind: 'text' },
        { id: 'obj-year-particles', label: '年份粒子文字', kind: 'particle-text' },
        { id: 'obj-greeting-1', label: '祝福语 1', kind: 'particle-text' },
        { id: 'obj-greeting-2', label: '祝福语 2', kind: 'particle-text' },
        { id: 'obj-greeting-3', label: '祝福语 3', kind: 'particle-text' },
        { id: 'obj-starlight-horizon', label: '星光地平线', kind: 'canvas-layer' },
      ]
    }
    if (activeTemplateId === 'tpl-christmas-code-letter') {
      return [
        { id: 'obj-code-rain', label: '圣诞夜空背景', kind: 'canvas-layer' },
        { id: 'obj-code-letter', label: '代码信笺逐行打印', kind: 'text' },
        { id: 'obj-particle-tree', label: '粒子圣诞树', kind: 'particles' },
        { id: 'obj-heart-topper', label: '树顶爱心', kind: 'shape' },
        { id: 'obj-greeting-letter', label: '中文祝福信', kind: 'text' },
      ]
    }
    return [
      { id: 'obj-title', label: sceneTitle || (locale === 'zh' ? '主标题对象' : 'Headline'), kind: 'text' },
      { id: 'obj-subtitle', label: sceneSubtitle || (locale === 'zh' ? '副标题对象' : 'Subtitle'), kind: 'text' },
    ]
  }, [spec, activeTemplateId, sceneTitle, sceneSubtitle, locale])

  const activeObj = objects.find((o) => o.id === selectedObjectId) ?? objects[0] ?? null

  return (
    <div data-testid="motion-pro-editor-sidebar" className="space-y-2.5">
      {/* Secondary Return to Creation button */}
      <div className="flex items-center justify-between gap-2">
        <span className="text-[11px] font-semibold text-[var(--cv-text)]">
          {locale === 'zh' ? '专业编辑工作区' : 'Pro Edit Workspace'}
        </span>
        <button
          type="button"
          data-testid="motion-pro-return-create-btn"
          onClick={onReturnToCreate}
          className="inline-flex items-center gap-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-1 text-[10px] font-medium text-[var(--cv-text-secondary)] transition hover:border-[var(--cv-accent)] hover:text-[var(--cv-text)]"
        >
          <ArrowLeft className="h-3 w-3" />
          <span>{locale === 'zh' ? '返回创作' : 'Back to Create'}</span>
        </button>
      </div>

      {/* 1. Shot List */}
      <section
        data-testid="motion-pro-shots-section"
        className="space-y-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5"
      >
        <div className="flex items-center justify-between text-[10.5px] font-semibold text-[var(--cv-text)]">
          <span className="flex items-center gap-1">
            <Scissors className="h-3 w-3 text-[var(--cv-accent)]" />
            {locale === 'zh' ? '镜头列表' : 'Shots'}
          </span>
          <span className="font-mono text-[9px] text-[var(--cv-text-muted)]">
            {shots.length}
          </span>
        </div>
        <div className="max-h-28 space-y-1 overflow-y-auto pr-0.5">
          {shots.map((shot) => (
            <button
              key={shot.id}
              type="button"
              data-testid={`motion-pro-shot-${shot.id}`}
              onClick={() => onSeekToSec(shot.startSec)}
              className="flex w-full items-center justify-between rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 py-1 text-left text-[10px] transition hover:border-[var(--cv-accent)]"
            >
              <span className="truncate font-medium text-[var(--cv-text)]">
                {shot.title}
              </span>
              <span className="shrink-0 font-mono text-[9px] text-[var(--cv-text-muted)]">
                {shot.startSec.toFixed(1)}s–{shot.endSec.toFixed(1)}s
              </span>
            </button>
          ))}
        </div>
      </section>

      {/* 2. Object List + Selected Object Properties */}
      <section
        data-testid="motion-pro-objects-section"
        className="space-y-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5"
      >
        <div className="flex items-center justify-between text-[10.5px] font-semibold text-[var(--cv-text)]">
          <span className="flex items-center gap-1">
            <Box className="h-3 w-3 text-[var(--cv-accent)]" />
            {locale === 'zh' ? '对象列表与属性' : 'Objects & Properties'}
          </span>
          <span className="font-mono text-[9px] text-[var(--cv-text-muted)]">
            {objects.length}
          </span>
        </div>

        <div className="flex flex-wrap gap-1">
          {objects.map((obj) => {
            const active = activeObj?.id === obj.id
            return (
              <button
                key={obj.id}
                type="button"
                data-testid={`motion-pro-object-${obj.id}`}
                data-selected={active ? 'true' : 'false'}
                onClick={() => onSelectObjectId(obj.id)}
                className={`rounded-md border px-2 py-0.5 text-[9.5px] font-medium transition ${
                  active
                    ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                    : 'border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-secondary)] hover:text-[var(--cv-text)]'
                }`}
              >
                {obj.label}
              </button>
            )
          })}
        </div>

        {/* Selected Object Inspector */}
        {activeObj && (
          <div
            data-testid="motion-pro-object-inspector"
            className="space-y-2 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-2 text-[10px]"
          >
            <div className="flex items-center justify-between font-mono text-[9px] text-[var(--cv-text-muted)]">
              <span>ID: {activeObj.id}</span>
              <span>{activeObj.kind}</span>
            </div>

            {!hasAiOrTemplateHtml && (
              <div className="space-y-1.5">
                <label className="block space-y-0.5">
                  <span className="text-[9px] text-[var(--cv-text-muted)]">
                    {locale === 'zh' ? '主标题文本' : 'Headline'}
                  </span>
                  <input
                    type="text"
                    data-testid="motion-pro-prop-title"
                    value={sceneTitle}
                    onChange={(e) => onUpdateSceneProps({ title: e.target.value })}
                    className="h-7 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 text-[10.5px] text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                  />
                </label>
                <label className="block space-y-0.5">
                  <span className="text-[9px] text-[var(--cv-text-muted)]">
                    {locale === 'zh' ? '副标题文本' : 'Subtitle'}
                  </span>
                  <input
                    type="text"
                    data-testid="motion-pro-prop-subtitle"
                    value={sceneSubtitle}
                    onChange={(e) => onUpdateSceneProps({ subtitle: e.target.value })}
                    className="h-7 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 text-[10.5px] text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
                  />
                </label>
                <div className="flex items-center gap-1.5 pt-0.5">
                  <Palette className="h-3 w-3 text-[var(--cv-text-muted)]" />
                  {accentSwatches.map((hex) => (
                    <button
                      key={hex}
                      type="button"
                      onClick={() => onUpdateSceneProps({ accent: hex })}
                      style={{ backgroundColor: hex }}
                      className={`h-4 w-4 rounded-full transition ${
                        sceneAccent === hex
                          ? 'scale-110 ring-2 ring-[var(--cv-text)] ring-offset-1 ring-offset-[var(--cv-card)]'
                          : 'opacity-80 hover:opacity-100'
                      }`}
                    />
                  ))}
                </div>
              </div>
            )}

            {/* Local Patch Input */}
            <div className="space-y-1">
              <label className="block text-[9px] font-medium text-[var(--cv-text-muted)]">
                {locale === 'zh'
                  ? '局部修改说明 (Local Patch)'
                  : 'Local Edit Instruction (Local Patch)'}
              </label>
              <input
                type="text"
                data-testid="motion-pro-local-patch-input"
                value={patchNote}
                onChange={(e) => setPatchNote(e.target.value)}
                placeholder={
                  locale === 'zh'
                    ? '例如：修改主标题文字或调整高亮色'
                    : 'e.g. Update title copy or highlight color'
                }
                className="h-7 w-full rounded-md border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 text-[10.5px] text-[var(--cv-text)] outline-none focus:border-[var(--cv-accent)]"
              />
            </div>
          </div>
        )}
      </section>

      {/* 3. Primary & Secondary Pro Actions */}
      <div className="space-y-1.5">
        <button
          type="button"
          data-testid="motion-pro-apply-edit-btn"
          onClick={() => {
            onApplyLocalEdit(patchNote.trim(), activeObj?.id ?? null)
            setPatchNote('')
          }}
          className="inline-flex h-8 w-full items-center justify-center gap-1.5 rounded-xl bg-[var(--cv-accent)] text-[11px] font-semibold text-[var(--cv-accent-fg)] shadow-xs transition hover:bg-[var(--cv-accent-hover)]"
        >
          <Check className="h-3.5 w-3.5" />
          <span>{locale === 'zh' ? '应用修改' : 'Apply Changes'}</span>
        </button>

        <div className="grid grid-cols-3 gap-1.5">
          <button
            type="button"
            data-testid="motion-pro-save-version-btn"
            onClick={() => {
              onSaveVersion()
              setSavedFeedback(true)
              window.setTimeout(() => setSavedFeedback(false), 1500)
            }}
            className="inline-flex h-7 items-center justify-center gap-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 text-[10px] font-medium text-[var(--cv-text)] hover:border-[var(--cv-accent)]"
          >
            <Save className="h-3 w-3" />
            <span>
              {savedFeedback
                ? locale === 'zh'
                  ? '已保存'
                  : 'Saved'
                : locale === 'zh'
                  ? '保存版本'
                  : 'Save Ver'}
            </span>
          </button>

          <button
            type="button"
            data-testid="motion-pro-undo-btn"
            disabled={versionHistory.length <= 1}
            onClick={onUndoVersion}
            className="inline-flex h-7 items-center justify-center gap-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 text-[10px] font-medium text-[var(--cv-text)] hover:border-[var(--cv-accent)] disabled:opacity-40"
          >
            <Undo2 className="h-3 w-3" />
            <span>{locale === 'zh' ? '撤销' : 'Undo'}</span>
          </button>

          <button
            type="button"
            data-testid="motion-pro-export-mp4-btn"
            disabled={exporting}
            onClick={onExportMp4}
            className="inline-flex h-7 items-center justify-center gap-1 rounded-lg border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] px-2 text-[10px] font-semibold text-[var(--cv-accent-text)] hover:opacity-90 disabled:opacity-50"
          >
            <Film className="h-3 w-3" />
            <span>{locale === 'zh' ? '导出 MP4' : 'Export'}</span>
          </button>
        </div>
      </div>

      {/* 4. Version History */}
      <section
        data-testid="motion-pro-versions-section"
        className="space-y-1.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5"
      >
        <div className="flex items-center justify-between text-[10.5px] font-semibold text-[var(--cv-text)]">
          <span className="flex items-center gap-1">
            <History className="h-3 w-3 text-[var(--cv-accent)]" />
            {locale === 'zh' ? '版本历史' : 'Version History'}
          </span>
          <span className="font-mono text-[9px] text-[var(--cv-text-muted)]">
            {versionHistory.length}
          </span>
        </div>
        {versionHistory.length === 0 ? (
          <div className="text-[9.5px] text-[var(--cv-text-muted)]">
            {locale === 'zh'
              ? '尚无已保存版本，点击“保存版本”或实例化模板后将记录历史。'
              : 'No saved versions yet. Click Save Version or instantiate a template.'}
          </div>
        ) : (
          <div className="max-h-28 space-y-1 overflow-y-auto pr-0.5">
            {versionHistory
              .slice()
              .reverse()
              .map((ver) => {
                const isActive = ver.version === activeVersion
                return (
                  <button
                    key={`${ver.version}-${ver.revisionId ?? ''}`}
                    type="button"
                    data-testid={`motion-pro-version-v${ver.version}`}
                    onClick={() => onSelectVersion(ver)}
                    className={`flex w-full items-center justify-between gap-2 rounded-lg border px-2 py-1 text-left text-[9.5px] transition ${
                      isActive
                        ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                        : 'border-[var(--cv-border)] bg-[var(--cv-card)] text-[var(--cv-text-secondary)] hover:text-[var(--cv-text)]'
                    }`}
                  >
                    <span className="truncate font-medium">{ver.label}</span>
                    <span className="shrink-0 font-mono text-[9px]">v{ver.version}</span>
                  </button>
                )
              })}
          </div>
        )}
      </section>
    </div>
  )
}
