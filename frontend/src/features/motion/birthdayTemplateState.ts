export interface BirthdayPhotoItem {
  id: string
  url: string
  fileName: string
}

export interface BirthdayTemplateFormState {
  openingTitle: string
  recipient: string
  postcardNote: string
  closingTitle: string
  message: string
  aspectRatio: '16:9' | '9:16'
  dateText: string
  locationText: string
  signoff: string
  palette: 'azure_breeze' | 'warm_sunset'
  photoAsset: BirthdayPhotoItem | null
  extraPhotos?: BirthdayPhotoItem[]
  licensedAudioBound: boolean
  templateActive: boolean
  exportStatus: 'idle' | 'ready' | 'exporting' | 'exported' | 'failed'
}

export interface NewYearTemplateFormState {
  title: string
  reviewYear: string
  year: string
  keywordsText: string
  commandsText: string
  greeting: string
  dateText: string
  aspectRatio: '16:9' | '9:16'
  palette: 'midnight_cyber' | 'warm_gold_gala'
  templateActive: boolean
  exportStatus: 'idle' | 'ready' | 'exporting' | 'exported' | 'failed'
}

export interface BirthdayTemplateStatusSummary {
  usingBirthdayTemplate: boolean
  photoBound: boolean
  usingFallbackIllustration: boolean
  audioBound: boolean
  audioMode: 'licensed_audio' | 'synthetic_placeholder_only'
  missingAssets: string[]
  hasDegradation: boolean
  degradedReasons: string[]
  exportStatus: 'idle' | 'ready' | 'exporting' | 'exported' | 'failed'
}

export interface BirthdaySelectRequestPayload {
  prompt: string
  preferredTemplateId: 'tpl-seaside-birthday-postcard'
  aspectRatio: '16:9' | '9:16'
  palette: 'azure_breeze' | 'warm_sunset'
  fieldValues: Record<string, string>
  assetBindings?: Record<string, string>
}

export function createDefaultBirthdayTemplateForm(): BirthdayTemplateFormState {
  return {
    openingTitle: '今天的海，想寄给你',
    recipient: 'Dear 林夏',
    postcardNote: '下一次看海，我们一起',
    closingTitle: '今天的海，寄给过生日的你',
    message: '愿你新的一岁如海风自由，所行皆坦途，生日快乐！',
    aspectRatio: '16:9',
    dateText: '2027.06.18',
    locationText: 'SANYA BAY',
    signoff: 'With Warmth · 挚友留',
    palette: 'azure_breeze',
    photoAsset: null,
    licensedAudioBound: false,
    templateActive: false,
    exportStatus: 'idle',
  }
}

export function buildBirthdaySelectRequest(
  form: BirthdayTemplateFormState,
): BirthdaySelectRequestPayload {
  const bindings: Record<string, string> = {}
  const p1 = (form.photoAsset?.url ?? '').trim()
  if (p1) bindings.photoUrl = p1
  const extras = Array.isArray(form.extraPhotos) ? form.extraPhotos : []
  extras.slice(0, 5).forEach((item, idx) => {
    const u = (item?.url ?? '').trim()
    if (u) bindings[`photoUrl${idx + 2}`] = u
  })
  return {
    prompt: `${form.openingTitle} ${form.recipient} ${form.postcardNote}`,
    preferredTemplateId: 'tpl-seaside-birthday-postcard',
    aspectRatio: form.aspectRatio,
    palette: form.palette,
    fieldValues: {
      openingTitle: form.openingTitle,
      recipient: form.recipient,
      postcardNote: form.postcardNote,
      closingTitle: form.closingTitle,
      message: form.message,
      dateText: form.dateText,
      locationText: form.locationText,
      signoff: form.signoff,
    },
    assetBindings: Object.keys(bindings).length > 0 ? bindings : undefined,
  }
}

export function createDefaultNewYearTemplateForm(): NewYearTemplateFormState {
  return {
    title: '2026 年度数字记忆',
    reviewYear: '2026',
    year: '2027',
    keywordsText: '米兰冬奥会|春晚机器人|AI 智能体|美加墨世界杯|名古屋亚运会|你我在线|记忆打包',
    commandsText: '旧年存档|烦恼清零|热爱常驻|好运载入',
    greeting: '新年快乐',
    dateText: '2027.01.01',
    aspectRatio: '16:9',
    palette: 'midnight_cyber',
    templateActive: false,
    exportStatus: 'idle',
  }
}

export function buildNewYearSelectRequest(form: NewYearTemplateFormState) {
  const keywords = form.keywordsText
    .split(/[|｜,，\n]+/)
    .map((s) => s.trim())
    .filter(Boolean)
    .slice(0, 7)
  return {
    prompt: `${form.reviewYear} ${form.year} ${form.greeting} 代码雨 烟花`,
    preferredTemplateId: 'tpl-newyear-code-rain-fireworks',
    aspectRatio: form.aspectRatio,
    palette: form.palette,
    keywords,
    fieldValues: {
      title: form.title,
      reviewYear: form.reviewYear,
      year: form.year,
      commands: form.commandsText,
      greeting: form.greeting,
      dateText: form.dateText,
    },
  }
}

export function computeBirthdayStatusSummary(
  form: BirthdayTemplateFormState,
  extraDegradedReasons?: string[],
): BirthdayTemplateStatusSummary {
  const photoBound = Boolean(form.photoAsset && form.photoAsset.url.trim())
  const usingFallbackIllustration = !photoBound
  const audioBound = Boolean(form.licensedAudioBound)
  const missingAssets: string[] = []
  if (!photoBound) missingAssets.push('photoUrl')
  if (!audioBound) missingAssets.push('licensedAudio')
  const degradedReasons = Array.isArray(extraDegradedReasons)
    ? extraDegradedReasons.filter(Boolean)
    : []
  const hasDegradation = usingFallbackIllustration || !audioBound || degradedReasons.length > 0
  return {
    usingBirthdayTemplate: form.templateActive,
    photoBound,
    usingFallbackIllustration,
    audioBound,
    audioMode: audioBound ? 'licensed_audio' : 'synthetic_placeholder_only',
    missingAssets,
    hasDegradation,
    degradedReasons,
    exportStatus: form.exportStatus,
  }
}

export function resetBirthdayTemplateOnSwitch(): BirthdayTemplateFormState {
  return createDefaultBirthdayTemplateForm()
}
