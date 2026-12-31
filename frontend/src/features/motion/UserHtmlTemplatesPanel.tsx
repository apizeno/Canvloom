import type { FC } from 'react'
import { useState } from 'react'
import type { MotionTemplateInstantiateResponse } from '../../api/client'
import {
  instantiateMotionTemplateApi,
  selectMotionTemplateApi,
} from '../../api/client'
import { buildInstantiatePayloadFromSelection } from './templateSlotMapping'
import {
  buildChristmasSelectRequest,
  buildStarRainSelectRequest,
  CHRISTMAS_CARD_META,
  computeUserTemplateStatus,
  createDefaultChristmasForm,
  createDefaultStarRainForm,
  resetForeignUserTemplateState,
  STAR_RAIN_CARD_META,
  type ChristmasLetterTemplateFormState,
  type StarRainTemplateFormState,
  type UserHtmlTemplateId,
} from './userHtmlTemplatesState'

export interface UserTemplateUndoSnapshot {
  templateId: UserHtmlTemplateId
  starRain: StarRainTemplateFormState
  christmas: ChristmasLetterTemplateFormState
  html: string
  spec: Record<string, unknown>
  durationSec: number
  aspectRatio: '16:9' | '9:16'
  fps: number
  title: string
  audioPlan: Record<string, unknown> | null
  revisionId?: string
  runId?: string
  htmlSha256?: string
  specSha256?: string
}

interface UserHtmlTemplatesPanelProps {
  locale: 'zh' | 'en'
  activeTemplateId: string | null
  onSelectTemplate: (templateId: UserHtmlTemplateId) => void
  onInstantiated: (res: {
    templateId: UserHtmlTemplateId
    inst: MotionTemplateInstantiateResponse
    label: string
    durationSec: number
    aspectRatio: '16:9' | '9:16'
    fps: number
    title: string
  }) => void
  onRestoreUndo: (snap: UserTemplateUndoSnapshot) => void
  onError: (msg: string | null) => void
  currentHtml: string | null
  currentSpec: Record<string, unknown> | null
  currentDurationSec: number
  currentAspectRatio: '16:9' | '9:16'
  currentFps: number
  currentTitle: string
  currentAudioPlan: Record<string, unknown> | null
  currentRunMeta: {
    runId?: string
    revisionId?: string
    htmlSha256?: string
    specSha256?: string
  } | null
}

export const UserHtmlTemplatesPanel: FC<UserHtmlTemplatesPanelProps> = ({
  locale,
  activeTemplateId,
  onSelectTemplate,
  onInstantiated,
  onRestoreUndo,
  onError,
  currentHtml,
  currentSpec,
  currentDurationSec,
  currentAspectRatio,
  currentFps,
  currentTitle,
  currentAudioPlan,
  currentRunMeta,
}) => {
  const [selectedCard, setSelectedCard] = useState<UserHtmlTemplateId | null>(null)
  const [starRain, setStarRain] = useState<StarRainTemplateFormState>(() => createDefaultStarRainForm())
  const [christmas, setChristmas] = useState<ChristmasLetterTemplateFormState>(() => createDefaultChristmasForm())
  const [committedStarRain, setCommittedStarRain] = useState<StarRainTemplateFormState>(() => createDefaultStarRainForm())
  const [committedChristmas, setCommittedChristmas] = useState<ChristmasLetterTemplateFormState>(() => createDefaultChristmasForm())
  const [busyId, setBusyId] = useState<UserHtmlTemplateId | null>(null)
  const [undoStack, setUndoStack] = useState<UserTemplateUndoSnapshot[]>([])
  const [lastPatchedLabel, setLastPatchedLabel] = useState<string | null>(null)

  const handleSelectCard = (tplId: UserHtmlTemplateId) => {
    if (selectedCard && selectedCard !== tplId) {
      const cleaned = resetForeignUserTemplateState(tplId, starRain, christmas)
      setStarRain(cleaned.starRain)
      setChristmas(cleaned.christmas)
      setCommittedStarRain(cleaned.starRain)
      setCommittedChristmas(cleaned.christmas)
      setUndoStack([])
      setLastPatchedLabel(null)
    }
    setSelectedCard(tplId)
    onSelectTemplate(tplId)
    onError(null)
  }

  const runInstantiateOrPatch = async (tplId: UserHtmlTemplateId, isLocalPatch: boolean) => {
    setBusyId(tplId)
    onError(null)

    // Clean foreign template state if switching directly via button
    let effStar = starRain
    let effXmas = christmas
    if (selectedCard && selectedCard !== tplId) {
      const cleaned = resetForeignUserTemplateState(tplId, starRain, christmas)
      effStar = cleaned.starRain
      effXmas = cleaned.christmas
      setStarRain(effStar)
      setChristmas(effXmas)
      setUndoStack([])
    }
    setSelectedCard(tplId)
    onSelectTemplate(tplId)

    // Push undo snapshot of the PREVIOUS committed form before Local Patch
    if (isLocalPatch && currentHtml && currentSpec) {
      setUndoStack((prev) => [
        ...prev.slice(-9),
        {
          templateId: tplId,
          starRain: { ...committedStarRain },
          christmas: { ...committedChristmas },
          html: currentHtml,
          spec: currentSpec,
          durationSec: currentDurationSec,
          aspectRatio: currentAspectRatio,
          fps: currentFps,
          title: currentTitle,
          audioPlan: currentAudioPlan,
          runId: currentRunMeta?.runId,
          revisionId: currentRunMeta?.revisionId,
          htmlSha256: currentRunMeta?.htmlSha256,
          specSha256: currentRunMeta?.specSha256,
        },
      ])
    }

    try {
      const selReq =
        tplId === 'tpl-star-rain-newyear'
          ? buildStarRainSelectRequest(effStar)
          : buildChristmasSelectRequest(effXmas)

      // Strictly route through /templates/select -> /templates/instantiate (never mutate HTML client-side)
      const sel = await selectMotionTemplateApi(selReq)
      if (!sel.accepted) {
        const msg = sel.validationIssues?.[0]?.message ?? sel.reason ?? 'Template selection rejected'
        onError(msg)
        return
      }
      const payload = buildInstantiatePayloadFromSelection(sel)
      const inst = await instantiateMotionTemplateApi(payload)

      if (tplId === 'tpl-star-rain-newyear') {
        const dur = Number(effStar.duration) || 16.05
        const fps = Number(effStar.fps) || 60
        const nextCommitted: StarRainTemplateFormState = {
          ...effStar,
          templateActive: true,
          templateVersion: inst.templateVersion,
          exportStatus: 'ready',
        }
        setStarRain(nextCommitted)
        setCommittedStarRain(nextCommitted)
        setLastPatchedLabel(isLocalPatch ? `Local Patch · ${effStar.year}` : `Instantiated · ${effStar.year}`)
        onInstantiated({
          templateId: tplId,
          inst,
          label: `星雨迎新 ${effStar.year} (${inst.templateVersion})`,
          durationSec: dur,
          aspectRatio: effStar.aspectRatio,
          fps,
          title: inst.spec?.title || `星雨迎新 ${effStar.year}`,
        })
      } else {
        const nextCommitted: ChristmasLetterTemplateFormState = {
          ...effXmas,
          templateActive: true,
          templateVersion: inst.templateVersion,
          exportStatus: 'ready',
        }
        setChristmas(nextCommitted)
        setCommittedChristmas(nextCommitted)
        setLastPatchedLabel(isLocalPatch ? `Local Patch · ${effXmas.recipient}` : `Instantiated · ${effXmas.recipient}`)
        onInstantiated({
          templateId: tplId,
          inst,
          label: `代码信笺圣诞贺卡 · ${effXmas.recipient} (${inst.templateVersion})`,
          durationSec: 22,
          aspectRatio: effXmas.aspectRatio,
          fps: 24,
          title: inst.spec?.title || `${effXmas.recipient} · Merry Christmas`,
        })
      }
    } catch (err) {
      onError(err instanceof Error ? err.message : String(err))
    } finally {
      setBusyId(null)
    }
  }

  const handleUndo = () => {
    if (undoStack.length === 0) return
    const last = undoStack[undoStack.length - 1]
    setUndoStack((prev) => prev.slice(0, -1))
    setStarRain(last.starRain)
    setChristmas(last.christmas)
    setCommittedStarRain(last.starRain)
    setCommittedChristmas(last.christmas)
    setSelectedCard(last.templateId)
    setLastPatchedLabel(locale === 'en' ? 'Undo restored previous version' : '已撤销并恢复上一版本')
    onRestoreUndo(last)
  }

  const activeUserTplId: UserHtmlTemplateId | null =
    activeTemplateId === 'tpl-star-rain-newyear' || activeTemplateId === 'tpl-christmas-code-letter'
      ? activeTemplateId
      : selectedCard

  const statusSummary = activeUserTplId
    ? computeUserTemplateStatus(activeUserTplId, starRain, christmas)
    : null

  const cards = [STAR_RAIN_CARD_META, CHRISTMAS_CARD_META]

  return (
    <div
      data-testid="motion-user-html-templates-section"
      className="space-y-2 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-2.5"
    >
      <div className="flex items-center justify-between gap-2">
        <span className="text-[11px] font-semibold text-[var(--cv-text)]">
          {locale === 'en'
            ? 'User HTML Templates (Faithful Independent Adapters)'
            : '用户模板（独立忠实适配 · 实验性入口）'}
        </span>
        <span
          data-testid="motion-user-tpl-experimental-badge"
          className="rounded-full border border-amber-500/40 bg-amber-500/10 px-2 py-0.5 text-[9px] font-semibold text-amber-500"
        >
          {locale === 'en' ? 'User Template · Experimental' : '用户模板 · 实验性入口'}
        </span>
      </div>

      {/* Two Independent Template Cards */}
      <div className="grid grid-cols-1 gap-2">
        {cards.map((meta) => {
          const isSelected = selectedCard === meta.templateId
          const isBusy = busyId === meta.templateId
          return (
            <div
              key={meta.templateId}
              data-testid={`motion-user-tpl-card-${meta.templateId}`}
              className={`space-y-1.5 rounded-lg border p-2 transition ${
                isSelected
                  ? 'border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)]/25'
                  : 'border-[var(--cv-border)] bg-[var(--cv-well)]'
              }`}
            >
              <div className="flex items-start justify-between gap-2">
                <div className="min-w-0">
                  <div className="text-[11px] font-semibold text-[var(--cv-text)]">
                    {locale === 'en' ? meta.nameEn : meta.nameZh}
                  </div>
                  <div className="text-[9px] text-[var(--cv-text-muted)]">
                    {locale === 'en' ? meta.categoryEn : meta.categoryZh} ·{' '}
                    {locale === 'en' ? meta.durationLabelEn : meta.durationLabelZh} · {meta.defaultAspectRatio} ·{' '}
                    {meta.defaultFps}fps
                  </div>
                </div>
                <div className="flex shrink-0 items-center gap-1">
                  <button
                    type="button"
                    data-testid={`motion-user-tpl-select-${meta.templateId}`}
                    onClick={() => handleSelectCard(meta.templateId)}
                    className="rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 py-0.5 text-[9px] font-medium text-[var(--cv-text)] hover:border-[var(--cv-accent-border)]"
                  >
                    {isSelected
                      ? locale === 'en'
                        ? 'Editing'
                        : '编辑中'
                      : locale === 'en'
                        ? 'Configure'
                        : '填写字段'}
                  </button>
                  <button
                    type="button"
                    disabled={isBusy}
                    data-testid={`motion-user-tpl-instantiate-${meta.templateId}`}
                    onClick={() => void runInstantiateOrPatch(meta.templateId, false)}
                    className="rounded-md bg-[var(--cv-accent)] px-2.5 py-0.5 text-[9px] font-semibold text-[var(--cv-accent-fg)] hover:opacity-90 disabled:opacity-50"
                  >
                    {isBusy ? '...' : locale === 'en' ? 'Use Template' : '使用此模板'}
                  </button>
                </div>
              </div>

              <div className="flex flex-wrap gap-1">
                <span className="rounded bg-[var(--cv-accent-soft)] px-1.5 py-0.5 text-[8.5px] font-medium text-[var(--cv-accent-text)]">
                  {locale === 'en' ? 'User Template' : '用户模板'}
                </span>
                <span className="rounded bg-[var(--cv-card)] px-1.5 py-0.5 text-[8.5px] text-[var(--cv-text-muted)]">
                  {locale === 'en' ? 'Params: Full · Objects: Partial' : '参数编辑: 支持 · 对象编辑: 部分'}
                </span>
                <span className="rounded border border-amber-500/30 bg-amber-500/10 px-1.5 py-0.5 text-[8.5px] font-medium text-amber-500">
                  {locale === 'en' ? 'Audio: ENGINEERING_ONLY' : '音频: 仅工程验证(非商业配乐)'}
                </span>
                {(locale === 'en' ? meta.tagsEn : meta.tagsZh).map((tag) => (
                  <span
                    key={tag}
                    className="rounded bg-[var(--cv-card)] px-1.5 py-0.5 text-[8.5px] text-[var(--cv-text-muted)]"
                  >
                    {tag}
                  </span>
                ))}
              </div>

              {meta.hasLicenseLimitation && (
                <div
                  data-testid="motion-user-tpl-christmas-license-notice"
                  className="rounded border border-amber-500/40 bg-amber-500/10 px-2 py-1 text-[9px] text-amber-300"
                >
                  {locale === 'en' ? meta.licenseLimitationNoteEn : meta.licenseLimitationNoteZh}
                </div>
              )}
            </div>
          )
        })}
      </div>

      {/* Star Rain New Year Editable Form (Strictly Isolated) */}
      {selectedCard === 'tpl-star-rain-newyear' && (
        <div
          data-testid="motion-user-tpl-form-tpl-star-rain-newyear"
          className="space-y-1.5 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] p-2 text-[10px]"
        >
          <div className="font-semibold text-[var(--cv-text)]">
            {locale === 'en' ? 'Star Rain New Year Parameters' : '星雨迎新 2027 · 可编辑字段'}
          </div>
          <div className="grid grid-cols-2 gap-1.5">
            <label className="space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">年份 (year)</span>
              <input
                type="text"
                data-testid="sr-input-year"
                value={starRain.year}
                onChange={(e) => setStarRain((p) => ({ ...p, year: e.target.value }))}
                className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
              />
            </label>
            <label className="space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">画幅 (aspectRatio)</span>
              <select
                data-testid="sr-input-aspect"
                value={starRain.aspectRatio}
                onChange={(e) => setStarRain((p) => ({ ...p, aspectRatio: e.target.value as '16:9' | '9:16' }))}
                className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
              >
                <option value="16:9">16:9</option>
                <option value="9:16">9:16</option>
              </select>
            </label>
            <label className="space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">祝福语 1</span>
              <input
                type="text"
                data-testid="sr-input-greeting1"
                value={starRain.greeting1}
                onChange={(e) => setStarRain((p) => ({ ...p, greeting1: e.target.value }))}
                className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
              />
            </label>
            <label className="space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">祝福语 2</span>
              <input
                type="text"
                data-testid="sr-input-greeting2"
                value={starRain.greeting2}
                onChange={(e) => setStarRain((p) => ({ ...p, greeting2: e.target.value }))}
                className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
              />
            </label>
            <label className="space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">祝福语 3</span>
              <input
                type="text"
                data-testid="sr-input-greeting3"
                value={starRain.greeting3}
                onChange={(e) => setStarRain((p) => ({ ...p, greeting3: e.target.value }))}
                className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
              />
            </label>
            <label className="space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">时长 (秒) / 帧率</span>
              <div className="flex gap-1">
                <input
                  type="text"
                  data-testid="sr-input-duration"
                  value={starRain.duration}
                  onChange={(e) => setStarRain((p) => ({ ...p, duration: e.target.value }))}
                  className="w-1/2 rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
                />
                <input
                  type="text"
                  data-testid="sr-input-fps"
                  value={starRain.fps}
                  onChange={(e) => setStarRain((p) => ({ ...p, fps: e.target.value }))}
                  className="w-1/2 rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
                />
              </div>
            </label>
            <label className="space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">代码雨颜色</span>
              <input
                type="color"
                data-testid="sr-input-rainColor"
                value={starRain.rainColor}
                onChange={(e) => setStarRain((p) => ({ ...p, rainColor: e.target.value }))}
                className="h-7 w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] p-0.5"
              />
            </label>
            <label className="space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">文字颜色</span>
              <input
                type="color"
                data-testid="sr-input-textColor"
                value={starRain.textColor}
                onChange={(e) => setStarRain((p) => ({ ...p, textColor: e.target.value }))}
                className="h-7 w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] p-0.5"
              />
            </label>
            <label className="col-span-2 space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">
                受治理音频资产（留空则用工程测试音轨 · 非正式商业配乐）
              </span>
              <input
                type="text"
                data-testid="sr-input-audioAsset"
                placeholder="/motion/audio/user_templates/star_rain_newyear/bgm.wav"
                value={starRain.audioAsset}
                onChange={(e) => setStarRain((p) => ({ ...p, audioAsset: e.target.value }))}
                className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
              />
            </label>
          </div>
          <div className="flex items-center gap-1.5 pt-1">
            <button
              type="button"
              disabled={busyId !== null}
              data-testid="motion-user-tpl-apply-patch"
              onClick={() => void runInstantiateOrPatch('tpl-star-rain-newyear', true)}
              className="flex-1 rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] py-1 text-[10px] font-semibold text-[var(--cv-accent-text)] hover:opacity-90 disabled:opacity-50"
            >
              {busyId ? '...' : locale === 'en' ? 'Apply Local Patch' : '应用字段修改 (Local Patch)'}
            </button>
            <button
              type="button"
              disabled={undoStack.length === 0}
              data-testid="motion-user-tpl-undo"
              onClick={handleUndo}
              className="rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 py-1 text-[10px] text-[var(--cv-text)] disabled:opacity-40"
            >
              {locale === 'en' ? 'Undo' : '撤销 Undo'} ({undoStack.length})
            </button>
          </div>
        </div>
      )}

      {/* Christmas Code Letter Editable Form (Strictly Isolated) */}
      {selectedCard === 'tpl-christmas-code-letter' && (
        <div
          data-testid="motion-user-tpl-form-tpl-christmas-code-letter"
          className="space-y-1.5 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] p-2 text-[10px]"
        >
          <div className="font-semibold text-[var(--cv-text)]">
            {locale === 'en' ? 'Christmas Code Letter Parameters' : '代码信笺圣诞贺卡 · 可编辑字段'}
          </div>
          <div className="grid grid-cols-2 gap-1.5">
            <label className="space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">收件人 (recipient)</span>
              <input
                type="text"
                data-testid="xm-input-recipient"
                value={christmas.recipient}
                onChange={(e) => setChristmas((p) => ({ ...p, recipient: e.target.value }))}
                className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
              />
            </label>
            <label className="space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">画幅 (aspectRatio)</span>
              <select
                data-testid="xm-input-aspect"
                value={christmas.aspectRatio}
                onChange={(e) => setChristmas((p) => ({ ...p, aspectRatio: e.target.value as '16:9' | '9:16' }))}
                className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
              >
                <option value="16:9">16:9</option>
                <option value="9:16">9:16</option>
              </select>
            </label>
            <label className="col-span-2 space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">代码行（每行一条）</span>
              <textarea
                rows={3}
                data-testid="xm-input-codeLines"
                value={christmas.codeLinesText}
                onChange={(e) => setChristmas((p) => ({ ...p, codeLinesText: e.target.value }))}
                className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 font-mono text-[9px] text-[var(--cv-text)]"
              />
            </label>
            <label className="col-span-2 space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">祝福信内容（每行一句）</span>
              <textarea
                rows={3}
                data-testid="xm-input-greetingLines"
                value={christmas.greetingLinesText}
                onChange={(e) => setChristmas((p) => ({ ...p, greetingLinesText: e.target.value }))}
                className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
              />
            </label>
            <label className="space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">粒子颜色</span>
              <input
                type="color"
                data-testid="xm-input-particleColor"
                value={christmas.particleColor}
                onChange={(e) => setChristmas((p) => ({ ...p, particleColor: e.target.value }))}
                className="h-7 w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] p-0.5"
              />
            </label>
            <label className="space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">背景颜色 / 爱心颜色</span>
              <div className="flex gap-1">
                <input
                  type="color"
                  data-testid="xm-input-backgroundColor"
                  value={christmas.backgroundColor}
                  onChange={(e) => setChristmas((p) => ({ ...p, backgroundColor: e.target.value }))}
                  className="h-7 w-1/2 rounded border border-[var(--cv-border)] bg-[var(--cv-card)] p-0.5"
                />
                <input
                  type="color"
                  data-testid="xm-input-heartColor"
                  value={christmas.heartColor}
                  onChange={(e) => setChristmas((p) => ({ ...p, heartColor: e.target.value }))}
                  className="h-7 w-1/2 rounded border border-[var(--cv-border)] bg-[var(--cv-card)] p-0.5"
                />
              </div>
            </label>
            <label className="col-span-2 flex items-center gap-2">
              <input
                type="checkbox"
                data-testid="xm-input-replayEnabled"
                checked={christmas.replayEnabled}
                onChange={(e) => setChristmas((p) => ({ ...p, replayEnabled: e.target.checked }))}
              />
              <span className="text-[9.5px] text-[var(--cv-text)]">允许重播按钮 (replayEnabled)</span>
            </label>
            <label className="col-span-2 space-y-0.5">
              <span className="text-[9px] text-[var(--cv-text-muted)]">
                受治理音频资产（留空则用工程测试音轨 · 非正式商业配乐）
              </span>
              <input
                type="text"
                data-testid="xm-input-audioAsset"
                placeholder="/motion/audio/user_templates/christmas_code_letter/bgm.wav"
                value={christmas.audioAsset}
                onChange={(e) => setChristmas((p) => ({ ...p, audioAsset: e.target.value }))}
                className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-card)] px-1.5 py-1 text-[10px] text-[var(--cv-text)]"
              />
            </label>
          </div>
          <div className="flex items-center gap-1.5 pt-1">
            <button
              type="button"
              disabled={busyId !== null}
              data-testid="motion-user-tpl-apply-patch"
              onClick={() => void runInstantiateOrPatch('tpl-christmas-code-letter', true)}
              className="flex-1 rounded-md border border-[var(--cv-accent-border)] bg-[var(--cv-accent-soft)] py-1 text-[10px] font-semibold text-[var(--cv-accent-text)] hover:opacity-90 disabled:opacity-50"
            >
              {busyId ? '...' : locale === 'en' ? 'Apply Local Patch' : '应用字段修改 (Local Patch)'}
            </button>
            <button
              type="button"
              disabled={undoStack.length === 0}
              data-testid="motion-user-tpl-undo"
              onClick={handleUndo}
              className="rounded-md border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 py-1 text-[10px] text-[var(--cv-text)] disabled:opacity-40"
            >
              {locale === 'en' ? 'Undo' : '撤销 Undo'} ({undoStack.length})
            </button>
          </div>
        </div>
      )}

      {/* Explicit Honest Status Banner */}
      {statusSummary && (
        <div
          data-testid="motion-user-tpl-status"
          className="space-y-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-[9px] text-[var(--cv-text-muted)]"
        >
          <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5 font-mono">
            <span className="font-semibold text-[var(--cv-text)]" data-testid="status-tpl-id">
              {statusSummary.templateId}
            </span>
            <span data-testid="status-tpl-ver">v{statusSummary.templateVersion}</span>
            <span data-testid="status-tpl-ar">{statusSummary.aspectRatio}</span>
            <span data-testid="status-tpl-dur">{statusSummary.durationSec}s · {statusSummary.fps}fps</span>
            <span data-testid="status-tpl-exp" className="text-amber-400">
              {locale === 'en' ? 'Experimental' : '实验性入口'}
            </span>
          </div>
          <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5">
            <span
              data-testid="status-tpl-audio"
              className={`font-semibold ${
                statusSummary.audioStatus === 'governed_audio_bound'
                  ? 'text-emerald-500'
                  : 'text-amber-500'
              }`}
            >
              {statusSummary.audioStatus === 'governed_audio_bound'
                ? locale === 'en'
                  ? 'Audio: Governed Asset Bound (governed_audio_bound)'
                  : '音频状态：已绑定受治理音频 (governed_audio_bound)'
                : locale === 'en'
                  ? 'Audio: AUDIO_QUALITY_FAIL / ENGINEERING_ONLY (Not Commercial Music)'
                  : '音频状态：AUDIO_QUALITY_FAIL / ENGINEERING_ONLY（非正式商业配乐）'}
            </span>
            <span>·</span>
            <span data-testid="status-tpl-license">
              {statusSummary.hasLicenseLimitation
                ? locale === 'en'
                  ? 'License Limitation: YES (original OTF/MP3 license_unknown excluded)'
                  : '许可证限制：存在（原始 OTF/MP3 为 license_unknown 已排除）'
                : locale === 'en'
                  ? 'License Limitation: None (MIT adapter)'
                  : '许可证限制：无（MIT 适配）'}
            </span>
            <span>·</span>
            <span data-testid="status-tpl-font">
              {statusSummary.usesFallbackFont
                ? locale === 'en'
                  ? 'Font: Fallback Font'
                  : '字体：使用回退字体'
                : locale === 'en'
                  ? 'Font: System Font'
                  : '字体：系统字体'}
            </span>
          </div>
          {lastPatchedLabel && (
            <div data-testid="status-tpl-last-action" className="text-[var(--cv-accent-text)]">
              {lastPatchedLabel}
            </div>
          )}
        </div>
      )}
    </div>
  )
}
