import { create } from 'zustand'
import type { MotionEntryMode } from '../../api/client'

export type WorkflowStageId = 'source' | 'content' | 'preview' | 'edit' | 'export'

export type TemplateCategoryKey =
  | 'all'
  | 'official'
  | 'user'
  | 'experimental'
  | 'legacy'

export interface AudioStatusPresentation {
  code:
    | 'AUDIO_QUALITY_FAIL_ENGINEERING_ONLY'
    | 'SILENCE_PLACEHOLDER'
    | 'SYNTHETIC_TEST_TONE'
    | 'GOVERNED_AUDIO_BOUND'
  labelZh: string
  labelEn: string
  detailZh: string
  detailEn: string
  isCommercialMusic: false
  isSilencePlaceholder: boolean
  isTestTone: boolean
  isGovernedAudio: boolean
  tone: 'amber' | 'neutral' | 'emerald'
}

export interface SidebarVisibilityMatrix {
  showPromptEditor: boolean
  showRecommendedStyles: boolean
  showFullTemplateLibrary: boolean
  showTemplateForm: boolean
  showShotAndObjectEditor: boolean
  showLocalPatchEditor: boolean
  showPrimaryGenerateButton: boolean
  showUseTemplateButton: boolean
  showApplyEditButton: boolean
  showExperimentalControls: boolean
}

export interface MotionStudioIAState {
  entryMode: MotionEntryMode
  sidebarWidth: number
  sidebarCollapsed: boolean
  narrowDrawerOpen: boolean
  advancedDrawerOpen: boolean
  assetSectionOpen: boolean
  stylePickerExpanded: boolean
  templateCategory: TemplateCategoryKey
  lastSavedAt: string | null
  hasUnsavedChanges: boolean

  setEntryMode: (mode: MotionEntryMode) => void
  setSidebarWidth: (width: number) => void
  setSidebarCollapsed: (collapsed: boolean) => void
  setNarrowDrawerOpen: (open: boolean) => void
  setAdvancedDrawerOpen: (open: boolean) => void
  toggleAdvancedDrawer: () => void
  setAssetSectionOpen: (open: boolean) => void
  toggleAssetSection: () => void
  setStylePickerExpanded: (expanded: boolean) => void
  setTemplateCategory: (cat: TemplateCategoryKey) => void
  markSaved: (isoTimestamp?: string) => void
  markDirty: () => void
}

export const SIDEBAR_MIN_WIDTH = 280
export const SIDEBAR_MAX_WIDTH = 460
export const SIDEBAR_DEFAULT_WIDTH = 340

export function clampSidebarWidth(width: number): number {
  if (!Number.isFinite(width)) return SIDEBAR_DEFAULT_WIDTH
  return Math.max(SIDEBAR_MIN_WIDTH, Math.min(SIDEBAR_MAX_WIDTH, Math.round(width)))
}

/**
 * Pure visibility matrix for the three Motion Studio creation modes.
 * Enforces strict separation between Free (Prompt-first), Template (Template-first),
 * and Pro (Edit-first), while keeping all Q4-Q7/Three.js/Blender/protocol settings
 * collapsed inside the Advanced Settings drawer by default.
 */
export function getSidebarVisibility(
  entryMode: MotionEntryMode,
  advancedDrawerOpen: boolean,
): SidebarVisibilityMatrix {
  return {
    showPromptEditor: entryMode === 'free',
    showRecommendedStyles: entryMode === 'free',
    showFullTemplateLibrary: entryMode === 'template',
    showTemplateForm: entryMode === 'template',
    showShotAndObjectEditor: entryMode === 'pro',
    showLocalPatchEditor: entryMode === 'pro',
    showPrimaryGenerateButton: entryMode === 'free',
    showUseTemplateButton: entryMode === 'template',
    showApplyEditButton: entryMode === 'pro',
    showExperimentalControls: advancedDrawerOpen,
  }
}

/**
 * Computes the current workflow stage for the top progress indicator:
 * 选择来源 → 填写内容 → 预览 → 编辑 → 导出
 */
export function computeWorkflowStage(params: {
  entryMode: MotionEntryMode
  hasContentInput: boolean
  hasGeneratedOrInstantiated: boolean
  isExportingOrExported: boolean
}): WorkflowStageId {
  if (params.isExportingOrExported) return 'export'
  if (params.entryMode === 'pro') return 'edit'
  if (params.hasGeneratedOrInstantiated) return 'preview'
  if (params.hasContentInput) return 'content'
  return 'source'
}

/**
 * Maps internal template IDs to friendly user-facing product names.
 * Internal IDs remain in data-* attributes, API payloads, and logs only.
 */
export function getFriendlyTemplateName(
  templateId: string | null,
  locale: 'zh' | 'en',
): string | null {
  if (!templateId) return null
  if (templateId === 'tpl-star-rain-newyear') {
    return locale === 'en' ? 'Star Rain New Year 2027' : '星雨迎新 2027'
  }
  if (templateId === 'tpl-christmas-code-letter') {
    return locale === 'en' ? 'Christmas Code Letter Card' : '代码信笺圣诞贺卡'
  }
  if (templateId === 'tpl-seaside-birthday-postcard') {
    return locale === 'en' ? 'Seaside Birthday Postcard' : '海边生日明信片'
  }
  if (templateId === 'tpl-newyear-code-rain-fireworks') {
    return locale === 'en' ? 'New Year Code Rain & Fireworks' : '代码雨与烟花跨年'
  }
  return locale === 'en' ? 'Custom Template' : '自定义模板'
}

/**
 * Honest audio status resolver with user-facing product copy mapping.
 * Internal state codes (e.g. AUDIO_QUALITY_FAIL_ENGINEERING_ONLY) and
 * isCommercialMusic=false are preserved in structured state & data-* attributes,
 * while user-visible labels use clear product language without internal enums.
 */
export function resolveHonestAudioStatus(params: {
  selectedAudioId: string
  activeAudioPlan: Record<string, unknown> | null
  activeTemplateId: string | null
}): AudioStatusPresentation {
  if (params.selectedAudioId && params.selectedAudioId.trim().length > 0) {
    return {
      code: 'GOVERNED_AUDIO_BOUND',
      labelZh: '已添加配乐',
      labelEn: 'Music Added',
      detailZh: '已使用您选择的配乐文件，支持预览与视频导出。',
      detailEn: 'Using your selected audio track for preview and video export.',
      isCommercialMusic: false,
      isSilencePlaceholder: false,
      isTestTone: false,
      isGovernedAudio: true,
      tone: 'emerald',
    }
  }

  const isUserHtmlTemplate =
    params.activeTemplateId === 'tpl-star-rain-newyear' ||
    params.activeTemplateId === 'tpl-christmas-code-letter'

  const bgm = (params.activeAudioPlan?.bgm ?? null) as Record<string, unknown> | null
  const bgmAssetId = typeof bgm?.assetId === 'string' ? bgm.assetId : ''
  const bgmPlaceholder = typeof bgm?.placeholderKind === 'string' ? bgm.placeholderKind : ''

  if (
    isUserHtmlTemplate ||
    bgmAssetId.startsWith('builtin:user_templates/')
  ) {
    return {
      code: 'AUDIO_QUALITY_FAIL_ENGINEERING_ONLY',
      labelZh: '示例配乐 · 可替换',
      labelEn: 'Sample Music · Replaceable',
      detailZh:
        '当前使用模板内置示例配乐，可在素材区随时更换为您自己的配乐文件。',
      detailEn:
        'Using built-in sample music. Replace it anytime with your own audio in Assets.',
      isCommercialMusic: false,
      isSilencePlaceholder: false,
      isTestTone: true,
      isGovernedAudio: false,
      tone: 'amber',
    }
  }

  if (bgmPlaceholder === 'synthetic_test_tone') {
    return {
      code: 'SYNTHETIC_TEST_TONE',
      labelZh: '示例配乐 · 可替换',
      labelEn: 'Sample Music · Replaceable',
      detailZh: '当前为示例音轨，可在素材区更换为您的配乐文件。',
      detailEn: 'Sample audio active; replace with your own audio file in Assets.',
      isCommercialMusic: false,
      isSilencePlaceholder: false,
      isTestTone: true,
      isGovernedAudio: false,
      tone: 'amber',
    }
  }

  return {
    code: 'SILENCE_PLACEHOLDER',
    labelZh: '暂无配乐',
    labelEn: 'No Music',
    detailZh: '当前未添加背景音乐，点击下方可从素材库选择配乐。',
    detailEn: 'No background music selected yet. Choose an audio file below.',
    isCommercialMusic: false,
    isSilencePlaceholder: true,
    isTestTone: false,
    isGovernedAudio: false,
    tone: 'neutral',
  }
}

export const useMotionStudioStore = create<MotionStudioIAState>((set) => ({
  entryMode: 'free',
  sidebarWidth: SIDEBAR_DEFAULT_WIDTH,
  sidebarCollapsed: false,
  narrowDrawerOpen: false,
  advancedDrawerOpen: false,
  assetSectionOpen: false,
  stylePickerExpanded: false,
  templateCategory: 'all',
  lastSavedAt: null,
  hasUnsavedChanges: false,

  setEntryMode: (entryMode) => set({ entryMode }),
  setSidebarWidth: (width) => set({ sidebarWidth: clampSidebarWidth(width) }),
  setSidebarCollapsed: (sidebarCollapsed) => set({ sidebarCollapsed }),
  setNarrowDrawerOpen: (narrowDrawerOpen) => set({ narrowDrawerOpen }),
  setAdvancedDrawerOpen: (advancedDrawerOpen) => set({ advancedDrawerOpen }),
  toggleAdvancedDrawer: () =>
    set((s) => ({ advancedDrawerOpen: !s.advancedDrawerOpen })),
  setAssetSectionOpen: (assetSectionOpen) => set({ assetSectionOpen }),
  toggleAssetSection: () =>
    set((s) => ({ assetSectionOpen: !s.assetSectionOpen })),
  setStylePickerExpanded: (stylePickerExpanded) => set({ stylePickerExpanded }),
  setTemplateCategory: (templateCategory) => set({ templateCategory }),
  markSaved: (isoTimestamp) =>
    set({
      lastSavedAt: isoTimestamp ?? new Date().toISOString(),
      hasUnsavedChanges: false,
    }),
  markDirty: () => set({ hasUnsavedChanges: true }),
}))
