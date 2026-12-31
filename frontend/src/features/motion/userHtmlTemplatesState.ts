export type UserHtmlTemplateId = 'tpl-star-rain-newyear' | 'tpl-christmas-code-letter'

export interface StarRainTemplateFormState {
  year: string
  greeting1: string
  greeting2: string
  greeting3: string
  rainColor: string
  textColor: string
  duration: string
  fps: string
  aspectRatio: '16:9' | '9:16'
  audioAsset: string
  templateActive: boolean
  templateVersion: string
  exportStatus: 'idle' | 'ready' | 'exporting' | 'exported' | 'failed'
}

export interface ChristmasLetterTemplateFormState {
  recipient: string
  codeLinesText: string
  greetingLinesText: string
  particleColor: string
  backgroundColor: string
  heartColor: string
  replayEnabled: boolean
  aspectRatio: '16:9' | '9:16'
  audioAsset: string
  templateActive: boolean
  templateVersion: string
  exportStatus: 'idle' | 'ready' | 'exporting' | 'exported' | 'failed'
}

export interface UserTemplateCardMeta {
  templateId: UserHtmlTemplateId
  nameZh: string
  nameEn: string
  categoryZh: string
  categoryEn: string
  durationLabelZh: string
  durationLabelEn: string
  defaultAspectRatio: '16:9'
  defaultFps: number
  tagsZh: string[]
  tagsEn: string[]
  hasLicenseLimitation: boolean
  usesFallbackFont: boolean
  licenseLimitationNoteZh: string | null
  licenseLimitationNoteEn: string | null
}

export interface UserTemplateStatusSummary {
  templateId: UserHtmlTemplateId
  templateVersion: string
  aspectRatio: '16:9' | '9:16'
  durationSec: number
  fps: number
  audioStatus: 'audio_quality_fail_engineering_only' | 'governed_audio_bound'
  usesSilencePlaceholder: false
  isCommercialMusic: false
  hasLicenseLimitation: boolean
  usesFallbackFont: boolean
  isExperimentalEntry: true
  licenseNoticeZh: string | null
  licenseNoticeEn: string | null
}

export const STAR_RAIN_CARD_META: UserTemplateCardMeta = {
  templateId: 'tpl-star-rain-newyear',
  nameZh: '星雨迎新 2027',
  nameEn: 'Star Rain New Year 2027',
  categoryZh: '跨年祝福',
  categoryEn: 'New Year Greeting',
  durationLabelZh: '16.05 秒',
  durationLabelEn: '16.05s',
  defaultAspectRatio: '16:9',
  defaultFps: 60,
  tagsZh: ['代码雨', '粒子文字', '跨年', '可编辑'],
  tagsEn: ['Code Rain', 'Particle Text', 'New Year', 'Editable'],
  hasLicenseLimitation: false,
  usesFallbackFont: false,
  licenseLimitationNoteZh: null,
  licenseLimitationNoteEn: null,
}

export const CHRISTMAS_CARD_META: UserTemplateCardMeta = {
  templateId: 'tpl-christmas-code-letter',
  nameZh: '代码信笺圣诞贺卡',
  nameEn: 'Christmas Code Letter Card',
  categoryZh: '节日贺卡',
  categoryEn: 'Holiday Card',
  durationLabelZh: '22 秒',
  durationLabelEn: '22s',
  defaultAspectRatio: '16:9',
  defaultFps: 24,
  tagsZh: ['代码信笺', '粒子圣诞树', '互动贺卡', '可编辑'],
  tagsEn: ['Code Letter', 'Particle Tree', 'Interactive Card', 'Editable'],
  hasLicenseLimitation: true,
  usesFallbackFont: true,
  licenseLimitationNoteZh:
    '字体许可证提示：原始内嵌 OTF 字体为 license_unknown 已排除（当前使用回退字体）；原未授权 MP3 已排除，当前内置 MIT 程序化音频状态为 AUDIO_QUALITY_FAIL / ENGINEERING_ONLY（非正式商业配乐）。',
  licenseLimitationNoteEn:
    'Font license notice: original embedded OTF font is license_unknown and excluded (fallback font used); original unverified MP3 excluded; built-in programmatic MIT audio is AUDIO_QUALITY_FAIL / ENGINEERING_ONLY (NOT formal commercial music).',
}

export const DEFAULT_CHRISTMAS_CODE_LINES = [
  'const to = "my dear";',
  'let star = sky.drop();',
  'water.ripple(star);',
  '// No tree bought this year.',
  'let tree = grow(star,',
  '  ["pink", "white"]);',
  'tree.lightUp("♡");',
  'wish("Happy holidays!");',
  'meet("old friends", more);',
  'reply(',
  '  "work emails", less);',
  'gift.open();',
].join('\n')

export const DEFAULT_CHRISTMAS_GREETING_LINES = [
  '今年没买圣诞树，',
  '给你写了一棵。',
  '祝你假期愉快，',
  '多见几个老朋友，',
  '少回几封',
  '工作邮件。',
].join('\n')

export function createDefaultStarRainForm(): StarRainTemplateFormState {
  return {
    year: '2027',
    greeting1: '新年快乐',
    greeting2: '岁岁安康',
    greeting3: '事事顺意',
    rainColor: '#d83d91',
    textColor: '#f8d8a5',
    duration: '16.05',
    fps: '60',
    aspectRatio: '16:9',
    audioAsset: '',
    templateActive: false,
    templateVersion: '1.0.0-adapter',
    exportStatus: 'idle',
  }
}

export function createDefaultChristmasForm(): ChristmasLetterTemplateFormState {
  return {
    recipient: 'my dear',
    codeLinesText: DEFAULT_CHRISTMAS_CODE_LINES,
    greetingLinesText: DEFAULT_CHRISTMAS_GREETING_LINES,
    particleColor: '#ff93bf',
    backgroundColor: '#100d20',
    heartColor: '#ff488f',
    replayEnabled: true,
    aspectRatio: '16:9',
    audioAsset: '',
    templateActive: false,
    templateVersion: '1.0.0-adapter',
    exportStatus: 'idle',
  }
}

/**
 * Builds the authoritative `/api/v1/motion/templates/select` request strictly for `tpl-star-rain-newyear`.
 * Never includes any Christmas template fields.
 */
export function buildStarRainSelectRequest(form: StarRainTemplateFormState) {
  const fieldValues: Record<string, string> = {
    year: form.year.trim() || '2027',
    greeting1: form.greeting1.trim() || '新年快乐',
    greeting2: form.greeting2.trim() || '岁岁安康',
    greeting3: form.greeting3.trim() || '事事顺意',
    rainColor: form.rainColor.trim() || '#d83d91',
    textColor: form.textColor.trim() || '#f8d8a5',
    duration: form.duration.trim() || '16.05',
    fps: form.fps.trim() || '60',
  }
  const cleanAudio = form.audioAsset.trim()
  if (cleanAudio) {
    fieldValues.audioAsset = cleanAudio
  }
  return {
    prompt: `星雨迎新 ${fieldValues.year} ${fieldValues.greeting1} ${fieldValues.greeting2} ${fieldValues.greeting3}`,
    preferredTemplateId: 'tpl-star-rain-newyear' as const,
    aspectRatio: form.aspectRatio,
    palette: 'star_rain_pink_gold',
    fieldValues,
  }
}

/**
 * Builds the authoritative `/api/v1/motion/templates/select` request strictly for `tpl-christmas-code-letter`.
 * Never includes any Star Rain template fields.
 */
export function buildChristmasSelectRequest(form: ChristmasLetterTemplateFormState) {
  const codeLines = form.codeLinesText
    .split(/\r?\n/)
    .map((s) => s.replace(/\|/g, ''))
    .filter((s) => s.trim().length > 0)
    .slice(0, 14)
  const greetingLines = form.greetingLinesText
    .split(/\r?\n/)
    .map((s) => s.replace(/\|/g, ''))
    .filter((s) => s.trim().length > 0)
    .slice(0, 8)
  const fieldValues: Record<string, string> = {
    recipient: form.recipient.trim() || 'my dear',
    codeLines: codeLines.join('|'),
    greetingLines: greetingLines.join('|'),
    particleColor: form.particleColor.trim() || '#ff93bf',
    backgroundColor: form.backgroundColor.trim() || '#100d20',
    heartColor: form.heartColor.trim() || '#ff488f',
    replayEnabled: form.replayEnabled ? 'true' : 'false',
  }
  const cleanAudio = form.audioAsset.trim()
  if (cleanAudio) {
    fieldValues.audioAsset = cleanAudio
  }
  return {
    prompt: `圣诞代码贺卡 Merry Christmas ${fieldValues.recipient}`,
    preferredTemplateId: 'tpl-christmas-code-letter' as const,
    aspectRatio: form.aspectRatio,
    palette: 'christmas_pink_night',
    fieldValues,
  }
}

/**
 * Enforces strict state cleanup when switching between templates:
 * clears foreign template fields, old audio bindings, and old asset authorizations.
 */
export function resetForeignUserTemplateState(
  nextTemplateId: string,
  prevStarRain: StarRainTemplateFormState,
  prevChristmas: ChristmasLetterTemplateFormState,
): {
  starRain: StarRainTemplateFormState
  christmas: ChristmasLetterTemplateFormState
  clearedForeignAudioAndAssets: boolean
} {
  if (nextTemplateId === 'tpl-star-rain-newyear') {
    return {
      starRain: prevStarRain,
      christmas: createDefaultChristmasForm(),
      clearedForeignAudioAndAssets: true,
    }
  }
  if (nextTemplateId === 'tpl-christmas-code-letter') {
    return {
      starRain: createDefaultStarRainForm(),
      christmas: prevChristmas,
      clearedForeignAudioAndAssets: true,
    }
  }
  return {
    starRain: createDefaultStarRainForm(),
    christmas: createDefaultChristmasForm(),
    clearedForeignAudioAndAssets: true,
  }
}

/**
 * Computes honest status badges for the active user HTML template.
 * Never reports a silence placeholder as formal commercial audio.
 */
export function computeUserTemplateStatus(
  activeId: UserHtmlTemplateId,
  starRain: StarRainTemplateFormState,
  christmas: ChristmasLetterTemplateFormState,
): UserTemplateStatusSummary {
  if (activeId === 'tpl-star-rain-newyear') {
    const hasCustomAudio = Boolean(starRain.audioAsset.trim())
    return {
      templateId: 'tpl-star-rain-newyear',
      templateVersion: starRain.templateVersion || '1.0.0-adapter',
      aspectRatio: starRain.aspectRatio,
      durationSec: Number(starRain.duration) || 16.05,
      fps: Number(starRain.fps) || 60,
      audioStatus: hasCustomAudio ? 'governed_audio_bound' : 'audio_quality_fail_engineering_only',
      usesSilencePlaceholder: false,
      isCommercialMusic: false,
      hasLicenseLimitation: false,
      usesFallbackFont: false,
      isExperimentalEntry: true,
      licenseNoticeZh: null,
      licenseNoticeEn: null,
    }
  }

  const hasCustomAudio = Boolean(christmas.audioAsset.trim())
  return {
    templateId: 'tpl-christmas-code-letter',
    templateVersion: christmas.templateVersion || '1.0.0-adapter',
    aspectRatio: christmas.aspectRatio,
    durationSec: 22,
    fps: 24,
    audioStatus: hasCustomAudio ? 'governed_audio_bound' : 'audio_quality_fail_engineering_only',
    usesSilencePlaceholder: false,
    isCommercialMusic: false,
    hasLicenseLimitation: true,
    usesFallbackFont: true,
    isExperimentalEntry: true,
    licenseNoticeZh: CHRISTMAS_CARD_META.licenseLimitationNoteZh,
    licenseNoticeEn: CHRISTMAS_CARD_META.licenseLimitationNoteEn,
  }
}
