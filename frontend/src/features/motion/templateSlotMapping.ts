export interface TemplateAssetSlotResult {
  assetSlots?: Record<string, string>
  usesFallbackIllustration: boolean
  fallbackNoticeKey?: 'motion.t2PhotoFallbackNotice'
}

export interface TemplatePhotoBinding {
  id: string
  url: string
  fileName: string
  sha256?: string
}

export interface TemplateAudioBindingState {
  bgmAssetId?: string
  bgmSha256?: string
  sfxAssetIds?: Record<string, string>
}

export interface TemplateSlotSessionState {
  activeTemplateId: string | null
  logoUrl: string | null
  birthdayPhoto: TemplatePhotoBinding | null
  audioBindings: TemplateAudioBindingState | null
  authorizedSlotIds: string[]
  fallbackUsed: boolean
  fallbackMessage: string | null
  validationError: string | null
}

export function createInitialTemplateSlotState(): TemplateSlotSessionState {
  return {
    activeTemplateId: null,
    logoUrl: null,
    birthdayPhoto: null,
    audioBindings: null,
    authorizedSlotIds: [],
    fallbackUsed: false,
    fallbackMessage: null,
    validationError: null,
  }
}

/**
 * Strictly maps user assets to template-specific slots without cross-contamination:
 * - `tpl-newyear-code-rain-fireworks` accepts ONLY `logoUrl` (never `photoUrl`).
 * - `tpl-seaside-birthday-postcard` accepts ONLY dedicated `photoUrl` (never repurposes brand `logoUrl`).
 * - When no matching asset is provided, omits `assetSlots` so the template renders its built-in fallback graphic.
 */
export function buildTemplateAssetSlots(
  templateId: string,
  opts: { logoUrl?: string | null; photoUrl?: string | null },
): TemplateAssetSlotResult {
  const logo = (opts.logoUrl ?? '').trim()
  const photo = (opts.photoUrl ?? '').trim()

  if (templateId === 'tpl-newyear-code-rain-fireworks') {
    if (logo) {
      return {
        assetSlots: { logoUrl: logo },
        usesFallbackIllustration: false,
      }
    }
    return {
      assetSlots: undefined,
      usesFallbackIllustration: true,
    }
  }

  if (templateId === 'tpl-seaside-birthday-postcard') {
    if (photo) {
      return {
        assetSlots: { photoUrl: photo },
        usesFallbackIllustration: false,
      }
    }
    return {
      assetSlots: undefined,
      usesFallbackIllustration: true,
      fallbackNoticeKey: 'motion.t2PhotoFallbackNotice',
    }
  }

  return {
    assetSlots: undefined,
    usesFallbackIllustration: true,
  }
}

/**
 * Replaces the dedicated birthday photo for `tpl-seaside-birthday-postcard`,
 * clearing any previous authorization/binding state so stale bindings never persist.
 */
export function replaceBirthdayPhotoState(
  prev: TemplateSlotSessionState,
  nextPhoto: TemplatePhotoBinding | null,
): TemplateSlotSessionState {
  return {
    ...prev,
    birthdayPhoto: nextPhoto,
    authorizedSlotIds: prev.authorizedSlotIds.filter((s) => s !== 'photoUrl'),
    fallbackUsed: nextPhoto === null,
    fallbackMessage: null,
    validationError: null,
  }
}

/**
 * Switches the active template and clears stale photo, logo, audio bindings,
 * authorization state, and previous notices so no cross-template residue occurs.
 */
export function switchTemplateSlotState(
  prev: TemplateSlotSessionState,
  nextTemplateId: string,
): TemplateSlotSessionState {
  if (prev.activeTemplateId === nextTemplateId) {
    return prev
  }
  return {
    activeTemplateId: nextTemplateId,
    logoUrl: null,
    birthdayPhoto: null,
    audioBindings: null,
    authorizedSlotIds: [],
    fallbackUsed: false,
    fallbackMessage: null,
    validationError: null,
  }
}

export interface TemplateParamValidationResult {
  valid: boolean
  code?: string
  message?: string
}

const KNOWN_TEMPLATE_IDS = new Set([
  'tpl-newyear-code-rain-fireworks',
  'tpl-seaside-birthday-postcard',
])

const SUPPORTED_ASPECT_RATIOS = new Set(['16:9', '9:16'])

export interface TemplateClientParamInput {
  templateId: string
  aspectRatio?: string
  assetSlots?: Record<string, string>
}

export interface TemplateFallbackInput {
  fallbackUsed?: boolean
  degradedReasons?: string[]
}

export interface TemplateFallbackStatus {
  isFallback: boolean
  badge: 'fallback' | 'verified'
  reasons: string[]
}

/**
 * Validates client-side template selection & parameterization inputs before API submission,
 * returning structured errors instead of silently ignoring invalid parameters.
 */
export function validateTemplateClientParams(
  input: TemplateClientParamInput,
): TemplateParamValidationResult {
  if (!KNOWN_TEMPLATE_IDS.has(input.templateId)) {
    return {
      valid: false,
      code: 'unknown_template_id',
      message: `Unknown templateId: ${input.templateId}`,
    }
  }
  if (input.aspectRatio && !SUPPORTED_ASPECT_RATIOS.has(input.aspectRatio)) {
    return {
      valid: false,
      code: 'invalid_aspect_ratio',
      message: `Unsupported aspectRatio: ${input.aspectRatio}`,
    }
  }
  if (input.assetSlots) {
    for (const [slot, val] of Object.entries(input.assetSlots)) {
      const trimmed = (val ?? '').trim()
      if (!trimmed) continue
      if (
        (input.templateId === 'tpl-seaside-birthday-postcard' && slot === 'logoUrl') ||
        (input.templateId === 'tpl-newyear-code-rain-fireworks' && slot === 'photoUrl')
      ) {
        return {
          valid: false,
          code: 'invalid_asset_slot_reuse',
          message: `Slot ${slot} is not allowed on template ${input.templateId}`,
        }
      }
      const low = trimmed.toLowerCase()
      if (low.startsWith('http://') || low.startsWith('https://') || low.startsWith('//')) {
        return {
          valid: false,
          code: 'external_asset_forbidden',
          message: `External URL is forbidden in template slot ${slot}`,
        }
      }
    }
  }
  return { valid: true }
}

/**
 * Produces an explicit non-deceptive status summary when template instantiation falls back
 * or degrades (never disguising fallback/degradation as clean success).
 */
export function buildTemplateFallbackStatus(
  resp: TemplateFallbackInput,
): TemplateFallbackStatus {
  const reasons = Array.isArray(resp.degradedReasons) ? resp.degradedReasons.filter(Boolean) : []
  const isFallback = Boolean(resp.fallbackUsed) || reasons.length > 0
  return {
    isFallback,
    badge: isFallback ? 'fallback' : 'verified',
    reasons,
  }
}
