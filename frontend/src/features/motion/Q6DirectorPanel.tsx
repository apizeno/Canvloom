import { useEffect, useMemo, useState } from 'react'
import {
  Eye,
  EyeOff,
  Layers,
  Loader2,
  RotateCcw,
  Sparkles,
  Wand2,
} from 'lucide-react'
import type {
  MotionAssetManifestEntry,
  MotionNarrativeOverride,
  MotionObjectBindingAuditItem,
  MotionObjectBindingReport,
  MotionPatchOp,
  MotionSceneObject,
  MotionSpec,
} from '../../api/client'
import { useI18nStore } from '../../i18n'

interface Q6DirectorPanelProps {
  spec: MotionSpec | null
  assetManifest?: MotionAssetManifestEntry[]
  bindingReport: MotionObjectBindingReport | null
  canPatch: boolean
  patching: boolean
  patchError: string | null
  verificationState?: string | null
  verificationReport?: {
    technicalExecutionPassed?: boolean
    visualSafetyPassed?: boolean
    visualEffectObserved?: string
    visualEffectNote?: string
    distinctTimestampsVerified?: number
    elapsedMs?: number
    conflictDetails?: Array<{
      kind: string
      objectId: string
      conflictObjectId?: string
      timeSec: number
      detail: string
    }>
  } | null
  verifying?: boolean
  onVerifyPatch?: () => Promise<void>
  onRejectPatch?: () => Promise<void>
  canUndo: boolean
  comparingBefore: boolean
  onToggleCompareBefore: (comparing: boolean) => void
  onUndo: () => void
  onSelectObject: (obj: MotionSceneObject | null, seekSec?: number) => void
  selectedObjectId: string | null
  onApplyPatchOps: (targetObjectId: string, ops: MotionPatchOp[]) => Promise<void>
  onReplanWithNarrativeOverride: (override: MotionNarrativeOverride) => void
  onFallbackFullRefine: (objectLabel: string) => void
}

export function Q6DirectorPanel({
  spec,
  assetManifest,
  bindingReport,
  canPatch,
  patching,
  patchError,
  verificationState,
  verificationReport,
  verifying,
  onVerifyPatch,
  onRejectPatch,
  canUndo,
  comparingBefore,
  onToggleCompareBefore,
  onUndo,
  onSelectObject,
  selectedObjectId,
  onApplyPatchOps,
  onReplanWithNarrativeOverride,
  onFallbackFullRefine,
}: Q6DirectorPanelProps) {
  const locale = useI18nStore((s) => s.locale)
  const zh = locale === 'zh'

  const narrative = spec?.narrative ?? null
  const allObjects = useMemo(() => {
    const list: Array<{ sceneId: string; obj: MotionSceneObject }> = []
    for (const sc of spec?.scenes ?? []) {
      for (const obj of sc.objects ?? []) {
        list.push({ sceneId: sc.id, obj })
      }
    }
    return list
  }, [spec])

  const auditById = useMemo(() => {
    const map = new Map<string, MotionObjectBindingAuditItem>()
    for (const item of bindingReport?.items ?? []) {
      map.set(item.objectId, item)
    }
    return map
  }, [bindingReport])

  // Narrative override draft state (explicitly NOT applied to current video until user re-plans).
  const [thesisDraft, setThesisDraft] = useState(narrative?.coreThesis ?? '')
  const [audienceDraft, setAudienceDraft] = useState(narrative?.audience ?? '')
  const [outlineDirty, setOutlineDirty] = useState(false)

  useEffect(() => {
    setThesisDraft(narrative?.coreThesis ?? '')
    setAudienceDraft(narrative?.audience ?? '')
    setOutlineDirty(false)
  }, [narrative?.coreThesis, narrative?.audience])

  const selectedEntry =
    allObjects.find((x) => x.obj.id === selectedObjectId) ?? null
  const selectedAudit = selectedEntry
    ? auditById.get(selectedEntry.obj.id) ?? null
    : null

  // Direct property form state (only enabled for deterministically verified capabilities).
  const [textVal, setTextVal] = useState('')
  const [dxVal, setDxVal] = useState(0)
  const [dyVal, setDyVal] = useState(0)
  const [scaleVal, setScaleVal] = useState(1)
  const [colorVal, setColorVal] = useState('#182A34')
  const [visibleVal, setVisibleVal] = useState(true)
  const [zVal, setZVal] = useState(10)
  const [startVal, setStartVal] = useState(0)
  const [endVal, setEndVal] = useState(4)
  // M6 real 3D part controls (only rendered & submitted when set_three_part is deterministically verified).
  const [threeColorVal, setThreeColorVal] = useState('#38BDF8')
  const [threeScaleVal, setThreeScaleVal] = useState(1)
  const [threeRotYVal, setThreeRotYVal] = useState(0)
  const [threeExplodeVal, setThreeExplodeVal] = useState(1)
  const [threeVisibleVal, setThreeVisibleVal] = useState(true)

  useEffect(() => {
    if (!selectedEntry) return
    setTextVal(selectedEntry.obj.copyText ?? '')
    setDxVal(0)
    setDyVal(0)
    setScaleVal(1)
    setVisibleVal(true)
    setZVal(selectedEntry.obj.zIndex ?? 10)
    setStartVal(selectedEntry.obj.lifecycle?.[0] ?? 0)
    setEndVal(selectedEntry.obj.lifecycle?.[1] ?? 4)
    const tp = selectedEntry.obj.threeProps
    setThreeColorVal(tp?.color ?? '#38BDF8')
    setThreeScaleVal(tp?.scale ?? 1)
    setThreeRotYVal(tp?.rotationYDeg ?? 0)
    setThreeExplodeVal(tp?.explodeScale ?? 1)
    setThreeVisibleVal(tp?.visible ?? true)
  }, [
    selectedEntry?.obj.id,
    selectedEntry?.obj.copyText,
    selectedEntry?.obj.zIndex,
    selectedEntry?.obj.lifecycle?.[0],
    selectedEntry?.obj.lifecycle?.[1],
    selectedEntry?.obj.threeProps?.color,
    selectedEntry?.obj.threeProps?.scale,
    selectedEntry?.obj.threeProps?.rotationYDeg,
    selectedEntry?.obj.threeProps?.explodeScale,
    selectedEntry?.obj.threeProps?.visible,
  ])

  if (!narrative && allObjects.length === 0) {
    return null
  }

  const isPropVerified = (prop: string): boolean => {
    if (!selectedAudit?.verifiedCapabilities) return false
    return selectedAudit.verifiedCapabilities.some(
      (c) => c.property === prop && c.verified,
    )
  }

  const handleApplyDirectPatch = async () => {
    if (!selectedEntry) return
    const oid = selectedEntry.obj.id
    const ops: MotionPatchOp[] = []
    if (isPropVerified('set_three_part')) {
      ops.push({
        op: 'set_three_part',
        objectId: oid,
        color: threeColorVal,
        scale: threeScaleVal,
        rotationYDeg: threeRotYVal,
        explodeScale: threeExplodeVal,
        visible: threeVisibleVal,
      })
      await onApplyPatchOps(oid, ops)
      return
    }
    if (isPropVerified('text') && textVal.trim() !== (selectedEntry.obj.copyText ?? '')) {
      ops.push({ op: 'set_text', objectId: oid, text: textVal })
    }
    if (isPropVerified('position') || isPropVerified('scale')) {
      if (dxVal !== 0 || dyVal !== 0 || scaleVal !== 1) {
        ops.push({
          op: 'set_transform',
          objectId: oid,
          dx: dxVal,
          dy: dyVal,
          scale: scaleVal,
        })
      }
    }
    if (isPropVerified('color') && colorVal) {
      ops.push({ op: 'set_style', objectId: oid, color: colorVal })
    }
    if (isPropVerified('visibility')) {
      ops.push({ op: 'set_visibility', objectId: oid, visible: visibleVal })
    }
    if (isPropVerified('zIndex') && zVal !== (selectedEntry.obj.zIndex ?? 10)) {
      ops.push({ op: 'set_z_index', objectId: oid, zIndex: zVal })
    }
    if (
      isPropVerified('timing') &&
      (startVal !== (selectedEntry.obj.lifecycle?.[0] ?? 0) ||
        endVal !== (selectedEntry.obj.lifecycle?.[1] ?? 4))
    ) {
      ops.push({
        op: 'set_timing',
        objectId: oid,
        startSec: startVal,
        endSec: endVal,
      })
    }
    if (ops.length === 0) return
    await onApplyPatchOps(oid, ops)
  }

  const tierLabel = (tier?: string) => {
    switch (tier) {
      case 'html_dom':
        return 'HTML'
      case 'svg_vector':
        return 'SVG'
      case 'three_object':
        return zh ? '3D 零件 (Three.js)' : '3D Part (Three.js)'
      case 'image_layer':
        return zh ? '图像图层' : 'Image Layer'
      case 'canvas_custom':
        return zh ? 'Canvas 自定义(不可直调)' : 'Canvas (not DOM-editable)'
      case 'partial_bound':
        return zh ? '部分可编辑' : 'Partial'
      default:
        return zh ? '未绑定' : 'Unbound'
    }
  }

  return (
    <div
      data-testid="q6-director-panel"
      className="space-y-2 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5 text-[11px]"
    >
      {/* Narrative Director Progressive Preview & Override */}
      {narrative && (
        <div className="space-y-1.5">
          <div className="flex items-center justify-between gap-1">
            <span className="inline-flex items-center gap-1 font-semibold text-[var(--cv-text)]">
              <Sparkles className="h-3 w-3 text-[var(--cv-accent-text)]" />
              {zh ? '叙事导演大纲 (Q6)' : 'Narrative Director (Q6)'}
            </span>
            <span className="rounded bg-[var(--cv-card)] px-1.5 py-0.5 font-mono text-[9px] text-[var(--cv-text-muted)]">
              {narrative.contentCategory} · {narrative.narrativeMode}
            </span>
          </div>

          <div className="space-y-1 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-2">
            <label className="block text-[9px] text-[var(--cv-text-muted)]">
              {zh ? '核心主题（AI 推断，可覆盖）' : 'Core Thesis (AI-inferred, overridable)'}
            </label>
            <input
              type="text"
              value={thesisDraft}
              onChange={(e) => {
                setThesisDraft(e.target.value)
                setOutlineDirty(true)
              }}
              className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-1 text-[10px] text-[var(--cv-text)]"
            />
            <label className="block text-[9px] text-[var(--cv-text-muted)]">
              {zh ? '目标受众（AI 推断）' : 'Target Audience (AI-inferred)'}
              {narrative.audienceKnowledgeLevel
                ? ` · ${narrative.audienceKnowledgeLevel}`
                : ''}
            </label>
            <input
              type="text"
              value={audienceDraft}
              onChange={(e) => {
                setAudienceDraft(e.target.value)
                setOutlineDirty(true)
              }}
              className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-1 text-[10px] text-[var(--cv-text)]"
            />
            {outlineDirty && (
              <div className="flex flex-wrap items-center justify-between gap-1.5 pt-1">
                <span className="text-[9px] text-amber-500">
                  {zh
                    ? '大纲已修改，尚未更新当前成片'
                    : 'Outline edited; current video unchanged until re-planned'}
                </span>
                <button
                  type="button"
                  onClick={() =>
                    onReplanWithNarrativeOverride({
                      coreThesis: thesisDraft.trim() || undefined,
                      audience: audienceDraft.trim() || undefined,
                    })
                  }
                  className="inline-flex items-center gap-1 rounded bg-[var(--cv-accent)] px-2 py-0.5 text-[9px] font-semibold text-white hover:opacity-90"
                >
                  <Wand2 className="h-2.5 w-2.5" />
                  {zh ? '按新大纲重新规划' : 'Re-plan with Override'}
                </button>
              </div>
            )}
          </div>
        </div>
      )}

      {/* Scene & Object List + Verified Direct Controls */}
      {allObjects.length > 0 && (
        <div className="space-y-1.5">
          <div className="flex items-center justify-between gap-1">
            <span className="inline-flex items-center gap-1 font-semibold text-[var(--cv-text)]">
              <Layers className="h-3 w-3 text-[var(--cv-accent-text)]" />
              {zh
                ? `对象制作控制 (${allObjects.length})`
                : `Object Controls (${allObjects.length})`}
            </span>
            {bindingReport && (
              <span className="font-mono text-[9px] text-[var(--cv-text-muted)]">
                {zh ? '可编辑' : 'editable'} {bindingReport.editableObjectCount}/
                {bindingReport.declaredObjects}
              </span>
            )}
          </div>

          <div className="max-h-36 space-y-1 overflow-y-auto pr-0.5">
            {allObjects.map(({ sceneId, obj }) => {
              const audit = auditById.get(obj.id)
              const active = selectedObjectId === obj.id
              return (
                <button
                  key={obj.id}
                  type="button"
                  data-testid={`q6-obj-btn-${obj.id}`}
                  onClick={() =>
                    onSelectObject(
                      active ? null : obj,
                      active
                        ? undefined
                        : ((obj.lifecycle?.[0] ?? 0) + (obj.lifecycle?.[1] ?? 1)) /
                            2,
                    )
                  }
                  className={`flex w-full items-center justify-between gap-1 rounded-lg border px-2 py-1 text-left transition ${
                    active
                      ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)]'
                      : 'border-[var(--cv-border)] bg-[var(--cv-card)] hover:border-[var(--cv-accent)]'
                  }`}
                >
                  <div className="min-w-0">
                    <div className="truncate text-[10px] font-medium text-[var(--cv-text)]">
                      {obj.label || obj.id}
                    </div>
                    <div className="font-mono text-[9px] text-[var(--cv-text-muted)]">
                      {sceneId} · {obj.id} ·{' '}
                      {(obj.lifecycle?.[0] ?? 0).toFixed(1)}–
                      {(obj.lifecycle?.[1] ?? 0).toFixed(1)}s
                    </div>
                  </div>
                  <span className="shrink-0 rounded bg-[var(--cv-well)] px-1.5 py-0.5 font-mono text-[8px] text-[var(--cv-text-muted)]">
                    {tierLabel(audit?.capabilityTier ?? obj.capabilityTier)}
                  </span>
                </button>
              )
            })}
          </div>

          {selectedEntry && (
            <div className="space-y-1.5 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] p-2">
              <div className="flex items-center justify-between">
                <span className="font-mono text-[10px] font-semibold text-[var(--cv-accent-text)]">
                  {selectedEntry.obj.id}
                </span>
                <span className="text-[9px] text-[var(--cv-text-muted)]">
                  {tierLabel(
                    selectedAudit?.capabilityTier ??
                      selectedEntry.obj.capabilityTier,
                  )}
                </span>
              </div>

              {selectedAudit?.status === 'unsupported_canvas' ||
              selectedAudit?.status === 'missing' ||
              selectedAudit?.status === 'duplicate' ? (
                <div className="space-y-1 text-[9px] text-[var(--cv-text-muted)]">
                  <div>
                    {zh
                      ? `该对象当前状态为 ${selectedAudit.status}，不支持 0 调用局部直调。`
                      : `Object status is ${selectedAudit.status}; direct 0-call patching unavailable.`}
                  </div>
                  <button
                    type="button"
                    onClick={() =>
                      onFallbackFullRefine(
                        selectedEntry.obj.label || selectedEntry.obj.id,
                      )
                    }
                    className="rounded border border-[var(--cv-border)] px-2 py-0.5 text-[9px] text-[var(--cv-text)] hover:border-[var(--cv-accent)]"
                  >
                    {zh ? '改用整页对话微调（需确认）' : 'Use Full-Page Refine (Optional)'}
                  </button>
                </div>
              ) : (
                <div className="space-y-1.5">
                  {isPropVerified('set_three_part') && (
                    <div
                      data-testid="m6-three-part-controls"
                      className="space-y-1.5 rounded border border-sky-500/30 bg-sky-500/5 p-1.5"
                    >
                      <div className="text-[9px] font-medium text-sky-300">
                        {zh
                          ? '3D 零件实时参数（复用现有 GLB/场景 · 0 次模型调用 · 0 次重启 Blender）'
                          : '3D Part Controls (Reuses existing GLB · 0 LLM calls · 0 Blender restarts)'}
                      </div>
                      <div className="grid grid-cols-3 gap-1">
                        <label className="text-[9px] text-[var(--cv-text-muted)]">
                          {zh ? '缩放' : 'Scale'}
                          <input
                            type="number"
                            data-testid="m6-three-scale-input"
                            step="0.05"
                            min="0.25"
                            max="2.5"
                            value={threeScaleVal}
                            onChange={(e) => setThreeScaleVal(Number(e.target.value))}
                            className="mt-0.5 w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1 py-0.5 text-[10px] text-[var(--cv-text)]"
                          />
                        </label>
                        <label className="text-[9px] text-[var(--cv-text-muted)]">
                          {zh ? 'Y 旋转(°)' : 'Rot Y (°)'}
                          <input
                            type="number"
                            data-testid="m6-three-roty-input"
                            step="5"
                            min="-180"
                            max="180"
                            value={threeRotYVal}
                            onChange={(e) => setThreeRotYVal(Number(e.target.value))}
                            className="mt-0.5 w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1 py-0.5 text-[10px] text-[var(--cv-text)]"
                          />
                        </label>
                        <label className="text-[9px] text-[var(--cv-text-muted)]">
                          {zh ? '爆炸距离' : 'Explode'}
                          <input
                            type="number"
                            data-testid="m6-three-explode-input"
                            step="0.1"
                            min="0"
                            max="3"
                            value={threeExplodeVal}
                            onChange={(e) => setThreeExplodeVal(Number(e.target.value))}
                            className="mt-0.5 w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1 py-0.5 text-[10px] text-[var(--cv-text)]"
                          />
                        </label>
                      </div>
                      <div className="flex flex-wrap items-center gap-2">
                        <label className="inline-flex items-center gap-1 text-[9px] text-[var(--cv-text-muted)]">
                          {zh ? '材质颜色' : 'Material Color'}
                          <input
                            type="color"
                            data-testid="m6-three-color-input"
                            value={threeColorVal}
                            onChange={(e) => setThreeColorVal(e.target.value)}
                            className="h-5 w-6 cursor-pointer rounded border border-[var(--cv-border)] bg-transparent"
                          />
                        </label>
                        <button
                          type="button"
                          data-testid="m6-three-visible-btn"
                          onClick={() => setThreeVisibleVal((v) => !v)}
                          className="inline-flex items-center gap-1 rounded border border-[var(--cv-border)] px-1.5 py-0.5 text-[9px] text-[var(--cv-text)]"
                        >
                          {threeVisibleVal ? <Eye className="h-2.5 w-2.5" /> : <EyeOff className="h-2.5 w-2.5" />}
                          {threeVisibleVal ? (zh ? '显示零件' : 'Visible') : zh ? '隐藏零件' : 'Hidden'}
                        </button>
                      </div>
                    </div>
                  )}

                  {assetManifest &&
                    assetManifest.some((a) => a.mimeType === 'model/gltf-binary') && (
                      <div
                        data-testid="m6-glb-manifest-badge"
                        className="rounded border border-[var(--cv-border)] bg-[var(--cv-panel)] px-2 py-1 text-[9px] text-[var(--cv-text-muted)]"
                      >
                        {assetManifest
                          .filter((a) => a.mimeType === 'model/gltf-binary')
                          .map((g) => (
                            <div key={g.assetId}>
                              {zh ? '已绑定受治理 GLB 资产：' : 'Bound Governed GLB: '}
                              <code className="text-[var(--cv-text-secondary)]">
                                {g.label || g.assetId}
                              </code>
                              {g.sha256 ? ` · sha256:${g.sha256.slice(0, 10)}` : ''}
                            </div>
                          ))}
                      </div>
                    )}

                  {isPropVerified('text') && (
                    <div>
                      <label className="block text-[9px] text-[var(--cv-text-muted)]">
                        {zh ? '文案' : 'Copy Text'}
                      </label>
                      <input
                        type="text"
                        data-testid="q6-text-input"
                        value={textVal}
                        onChange={(e) => setTextVal(e.target.value)}
                        className="w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-2 py-0.5 text-[10px] text-[var(--cv-text)]"
                      />
                    </div>
                  )}

                  {(isPropVerified('position') || isPropVerified('scale')) && (
                    <div className="grid grid-cols-3 gap-1">
                      <label className="text-[9px] text-[var(--cv-text-muted)]">
                        dX
                        <input
                          type="number"
                          value={dxVal}
                          onChange={(e) => setDxVal(Number(e.target.value))}
                          className="mt-0.5 w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1 py-0.5 text-[10px] text-[var(--cv-text)]"
                        />
                      </label>
                      <label className="text-[9px] text-[var(--cv-text-muted)]">
                        dY
                        <input
                          type="number"
                          value={dyVal}
                          onChange={(e) => setDyVal(Number(e.target.value))}
                          className="mt-0.5 w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1 py-0.5 text-[10px] text-[var(--cv-text)]"
                        />
                      </label>
                      <label className="text-[9px] text-[var(--cv-text-muted)]">
                        {zh ? '缩放' : 'Scale'}
                        <input
                          type="number"
                          step="0.05"
                          min="0.2"
                          max="3"
                          value={scaleVal}
                          onChange={(e) => setScaleVal(Number(e.target.value))}
                          className="mt-0.5 w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1 py-0.5 text-[10px] text-[var(--cv-text)]"
                        />
                      </label>
                    </div>
                  )}

                  <div className="flex flex-wrap items-center gap-2">
                    {isPropVerified('color') && (
                      <label className="inline-flex items-center gap-1 text-[9px] text-[var(--cv-text-muted)]">
                        {zh ? '颜色' : 'Color'}
                        <input
                          type="color"
                          value={colorVal}
                          onChange={(e) => setColorVal(e.target.value)}
                          className="h-5 w-6 cursor-pointer rounded border border-[var(--cv-border)] bg-transparent"
                        />
                      </label>
                    )}
                    {isPropVerified('visibility') && (
                      <button
                        type="button"
                        onClick={() => setVisibleVal((v) => !v)}
                        className="inline-flex items-center gap-1 rounded border border-[var(--cv-border)] px-1.5 py-0.5 text-[9px] text-[var(--cv-text)]"
                      >
                        {visibleVal ? (
                          <Eye className="h-2.5 w-2.5" />
                        ) : (
                          <EyeOff className="h-2.5 w-2.5" />
                        )}
                        {visibleVal
                          ? zh
                            ? '显示'
                            : 'Visible'
                          : zh
                            ? '隐藏'
                            : 'Hidden'}
                      </button>
                    )}
                    {isPropVerified('zIndex') && (
                      <label className="inline-flex items-center gap-1 text-[9px] text-[var(--cv-text-muted)]">
                        Z
                        <input
                          type="number"
                          min={0}
                          max={999}
                          value={zVal}
                          onChange={(e) => setZVal(Number(e.target.value))}
                          className="w-12 rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1 py-0.5 text-[10px] text-[var(--cv-text)]"
                        />
                      </label>
                    )}
                  </div>

                  {isPropVerified('timing') && (
                    <div className="grid grid-cols-2 gap-1">
                      <label className="text-[9px] text-[var(--cv-text-muted)]">
                        {zh ? '入场(s)' : 'Start(s)'}
                        <input
                          type="number"
                          step="0.1"
                          min={0}
                          value={startVal}
                          onChange={(e) => setStartVal(Number(e.target.value))}
                          className="mt-0.5 w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1 py-0.5 text-[10px] text-[var(--cv-text)]"
                        />
                      </label>
                      <label className="text-[9px] text-[var(--cv-text-muted)]">
                        {zh ? '退场(s)' : 'End(s)'}
                        <input
                          type="number"
                          step="0.1"
                          min={0.1}
                          value={endVal}
                          onChange={(e) => setEndVal(Number(e.target.value))}
                          className="mt-0.5 w-full rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1 py-0.5 text-[10px] text-[var(--cv-text)]"
                        />
                      </label>
                    </div>
                  )}

                  <div className="flex flex-wrap items-center gap-1.5 pt-1">
                    <button
                      type="button"
                      data-testid="q6-apply-patch-btn"
                      disabled={!canPatch || patching}
                      onClick={() => void handleApplyDirectPatch()}
                      className="inline-flex items-center gap-1 rounded bg-[var(--cv-accent)] px-2 py-1 text-[10px] font-semibold text-white disabled:opacity-50"
                    >
                      {patching && <Loader2 className="h-3 w-3 animate-spin" />}
                      {zh ? '应用局部修改（0 调用）' : 'Apply Local Patch (0 calls)'}
                    </button>
                    {canUndo && (
                      <button
                        type="button"
                        data-testid="q6-undo-btn"
                        onClick={onUndo}
                        className="inline-flex items-center gap-1 rounded border border-[var(--cv-border)] px-2 py-1 text-[10px] text-[var(--cv-text)] hover:border-[var(--cv-accent)]"
                      >
                        <RotateCcw className="h-2.5 w-2.5" />
                        {zh ? '撤销' : 'Undo'}
                      </button>
                    )}
                    {canUndo && (
                      <button
                        type="button"
                        onPointerDown={() => onToggleCompareBefore(true)}
                        onPointerUp={() => onToggleCompareBefore(false)}
                        onPointerLeave={() => onToggleCompareBefore(false)}
                        className={`rounded border px-2 py-1 text-[10px] ${
                          comparingBefore
                            ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
                            : 'border-[var(--cv-border)] text-[var(--cv-text-muted)]'
                        }`}
                      >
                        {zh ? '按住对比修改前' : 'Hold to Compare'}
                      </button>
                    )}
                  </div>

                  {verificationState === 'pending_runtime_verification' && (
                    <div
                      data-testid="q6-patch-verify-banner"
                      className="space-y-1.5 rounded border border-amber-500/40 bg-amber-500/10 p-2 text-[10px] text-amber-300"
                    >
                      <div>
                        {zh
                          ? '当前为未验证的快速预览候选（原版本仍完整保留）。请完成沙盒运行时验证后再确认。'
                          : 'Unverified quick-preview candidate (prior version preserved). Run sandbox verification to promote.'}
                      </div>
                      <div className="flex flex-wrap gap-1.5">
                        {onVerifyPatch && (
                          <button
                            type="button"
                            data-testid="q6-patch-verify-btn"
                            disabled={verifying}
                            onClick={() => void onVerifyPatch()}
                            className="inline-flex items-center gap-1 rounded bg-emerald-600 px-2 py-0.5 text-[10px] font-semibold text-white hover:bg-emerald-500 disabled:opacity-50"
                          >
                            {verifying && <Loader2 className="h-2.5 w-2.5 animate-spin" />}
                            {zh ? '运行沙盒验证并确认' : 'Verify in Sandbox & Promote'}
                          </button>
                        )}
                        {onRejectPatch && (
                          <button
                            type="button"
                            data-testid="q6-patch-reject-btn"
                            disabled={verifying}
                            onClick={() => void onRejectPatch()}
                            className="rounded border border-amber-500/40 px-2 py-0.5 text-[10px] text-amber-200 hover:bg-amber-500/20 disabled:opacity-50"
                          >
                            {zh ? '放弃并回退' : 'Reject & Rollback'}
                          </button>
                        )}
                      </div>
                    </div>
                  )}

                  {verificationState === 'runtime_verified' && (
                    <div
                      data-testid="q6-patch-verified-badge"
                      className="space-y-1 rounded border border-emerald-500/30 bg-emerald-500/10 px-2 py-1.5 text-[9px] text-emerald-400"
                    >
                      <div>
                        {zh
                          ? `已通过沙盒多时间点验证（${verificationReport?.distinctTimestampsVerified ?? 3} 个锚点${typeof verificationReport?.elapsedMs === 'number' ? ` · 实测 ${verificationReport.elapsedMs}ms` : ''}）`
                          : `Sandbox multi-timestamp verified (${verificationReport?.distinctTimestampsVerified ?? 3} anchors${typeof verificationReport?.elapsedMs === 'number' ? ` · ${verificationReport.elapsedMs}ms` : ''})`}
                      </div>
                      {verificationReport?.visualEffectObserved === 'weak_or_imperceptible' && (
                        <div data-testid="q6-patch-weak-effect-note" className="text-amber-300">
                          {zh
                            ? `视觉效果提示（弱感知）：${verificationReport.visualEffectNote || '目标为装饰层，画面视觉变化微弱'}`
                            : `Visual effect note (weak/imperceptible): ${verificationReport.visualEffectNote || 'Decorative layer change has minimal visual impact'}`}
                        </div>
                      )}
                      {verificationReport?.visualEffectObserved === 'not_evaluated' && (
                        <div data-testid="q6-patch-not-evaluated-note" className="text-[var(--cv-text-muted)]">
                          {zh
                            ? '视觉像素差异：未评估（当前仅提交 DOM/几何探针，未提交前后渲染帧，不等同像素级效果确认）'
                            : 'Pixel visual effect: not_evaluated (DOM/geometry probes only; no rendered frame pair submitted)'}
                        </div>
                      )}
                    </div>
                  )}

                  {verificationReport?.conflictDetails &&
                    verificationReport.conflictDetails.length > 0 && (
                      <div
                        data-testid="q6-patch-conflict-list"
                        className="space-y-1 rounded border border-red-500/30 bg-red-500/10 p-1.5 text-[9px] text-red-300"
                      >
                        <div className="font-semibold">
                          {zh ? '检测到视觉安全冲突（已自动回退）：' : 'Visual safety conflicts (auto-rolled back):'}
                        </div>
                        {verificationReport.conflictDetails.slice(0, 4).map((cd, i) => (
                          <div key={`${cd.kind}-${cd.objectId}-${cd.timeSec}-${i}`} className="font-mono">
                            [{cd.kind}] {cd.objectId}
                            {cd.conflictObjectId ? ` ↔ ${cd.conflictObjectId}` : ''} @ t={cd.timeSec.toFixed(2)}s
                          </div>
                        ))}
                      </div>
                    )}

                  {patchError && (
                    <div
                      data-testid="q6-patch-error-banner"
                      className="rounded border border-red-500/30 bg-red-500/10 p-1.5 text-[9px] text-red-400"
                    >
                      {patchError}
                    </div>
                  )}
                </div>
              )}
            </div>
          )}

          {/* Honest scope & persistence notice */}
          <div className="space-y-0.5 text-[9px] leading-snug text-[var(--cv-text-muted)]">
            <div>
              {zh
                ? '版本历史保存在当前会话内存（QualityRun）；当前最新作品可通过本地快照或发送到画布持久恢复。'
                : 'Revision history is session-scoped (in-memory QualityRun); latest work persists via local snapshot or Send to Canvas.'}
            </div>
            <div>
              {zh
                ? '注：当前已接入 0 调用确定性属性局部修改与整页对话微调；自然语言局部子树重生成尚未接入模型调用链。'
                : 'Note: 0-call deterministic property edits & full-page refine are active; NL local subtree LLM regeneration is not yet wired.'}
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
