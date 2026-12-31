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
 * Honest audio status resolver.
 * NEVER labels programmatic MIT audio (AUDIO_QUALITY_FAIL / ENGINEERING_ONLY)
 * or silence placeholders as formal commercial music.
 */
export function resolveHonestAudioStatus(params: {
  selectedAudioId: string
  activeAudioPlan: Record<string, unknown> | null
  activeTemplateId: string | null
}): AudioStatusPresentation {
  if (params.selectedAudioId && params.selectedAudioId.trim().length > 0) {
    return {
      code: 'GOVERNED_AUDIO_BOUND',
      labelZh: '受治理音频已绑定',
      labelEn: 'Governed Audio Bound',
      detailZh: '已绑定用户受治理音频资产（导出时执行 FFprobe 校验）。',
      detailEn: 'User-governed audio asset bound (verified by FFprobe on export).',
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
      labelZh: 'AUDIO_QUALITY_FAIL / ENGINEERING_ONLY',
      labelEn: 'AUDIO_QUALITY_FAIL / ENGINEERING_ONLY',
      detailZh:
        '当前内置 MIT 程序化音轨人工听感未通过（2/5），仅供工程链路验证，非正式商业配乐。',
      detailEn:
        'Built-in programmatic MIT audio failed human audition (2/5); engineering verification only, NOT formal commercial music.',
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
      labelZh: '合成测试音（非正式配乐）',
      labelEn: 'Synthetic Test Tone (Non-Commercial)',
      detailZh: '仅用于工程混音验证的合成测试音，非正式商业音乐。',
      detailEn: 'Synthetic test tone for engineering verification only, not commercial music.',
      isCommercialMusic: false,
      isSilencePlaceholder: false,
      isTestTone: true,
      isGovernedAudio: false,
      tone: 'amber',
    }
  }

  return {
    code: 'SILENCE_PLACEHOLDER',
    labelZh: '静音占位（未配置商业音乐）',
    labelEn: 'Silence Placeholder (No Commercial Audio)',
    detailZh: '当前未挂载商业配乐，可在素材区绑定受治理音频文件。',
    detailEn: 'No commercial music configured; bind a governed audio asset in Assets.',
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
