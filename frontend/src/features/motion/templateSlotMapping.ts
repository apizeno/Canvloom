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

export interface PromptSelectionAssetInput {
  logoUrl?: string | null
  photoUrl?: string | null
}

/**
 * Collects currently uploaded user assets (Logo and/or dedicated Birthday Photo)
 * to pass into `POST /api/v1/motion/templates/select` during prompt-based selection.
 * The backend selector retains only the slot applicable to the matched template and
 * records structured warnings for any stripped cross-template slot.
 */
export function buildPromptSelectionAssetBindings(
  opts: PromptSelectionAssetInput,
): Record<string, string> | undefined {
  const bindings: Record<string, string> = {}
  const logo = (opts.logoUrl ?? '').trim()
  const photo = (opts.photoUrl ?? '').trim()
  if (logo) bindings.logoUrl = logo
  if (photo) bindings.photoUrl = photo
  return Object.keys(bindings).length > 0 ? bindings : undefined
}

/**
 * Strictly maps user assets to template-specific slots without cross-contamination:
 * - `tpl-newyear-code-rain-fireworks` accepts ONLY `logoUrl` (never `photoUrl`).
 * - `tpl-seaside-birthday-postcard` accepts ONLY dedicated `photoUrl` (never repurposes brand `logoUrl`).
 * - When no matching asset is provided, omits `assetSlots` so the template renders its built-in fallback graphic.
 */
export function buildTemplateAssetSlots(
  templateId: string,
  opts: { logoUrl?: string | null; photoUrl?: string | null; productImageUrl?: string | null },
): TemplateAssetSlotResult {
  const logo = (opts.logoUrl ?? '').trim()
  const photo = (opts.photoUrl ?? '').trim()
  const prodImg = (opts.productImageUrl ?? '').trim()

  if (templateId === 'tpl-product-launch-showcase') {
    const slots: Record<string, string> = {}
    if (prodImg) slots.productImageUrl = prodImg
    if (logo) slots.brandLogoUrl = logo
    return {
      assetSlots: Object.keys(slots).length > 0 ? slots : undefined,
      usesFallbackIllustration: !prodImg,
    }
  }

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
  'tpl-star-rain-newyear',
  'tpl-christmas-code-letter',
  'tpl-product-launch-showcase',
])

const SUPPORTED_ASPECT_RATIOS = new Set(['16:9', '9:16'])

export interface TemplateClientParamInput {
  templateId: string
  aspectRatio?: string
  assetSlots?: Record<string, string>
}

export interface TemplateSelectionContractResult {
  accepted: boolean
  templateId: string
  templateVersion: string
  aspectRatio: string
  palette?: string
  fieldValues?: Record<string, string>
  keywords?: string[]
  assetBindings?: Record<string, string>
  audioBindings?: TemplateAudioBindingState | null
  fallbackUsed?: boolean
  validationIssues?: Array<{ code: string; field?: string; severity: string; message: string; action: string }>
  lockedConstraints?: { strictCsp: boolean; lockedLayout: boolean }
  selectorMode?: string
  modelCalls?: number
  renderParams?: { seed?: number }
}

export interface TemplateInstantiateContractPayload {
  templateId: string
  aspectRatio: string
  seed?: number
  palette?: string
  textSlots?: Record<string, string>
  keywords?: string[]
  assetSlots?: Record<string, string>
}

export interface TemplateFallbackInput {
  fallbackUsed?: boolean
  degradedReasons?: string[]
  validationIssues?: Array<{ code: string; message: string }>
  templateId?: string
  templateVersion?: string
  selectorMode?: string
  modelCalls?: number
}

export interface TemplateFallbackStatus {
  isFallback: boolean
  badge: 'fallback' | 'verified'
  templateId: string
  templateVersion: string
  selectorMode: string
  modelCalls: number
  validationIssues: Array<{ code: string; message: string }>
  reasons: string[]
}

/**
 * Builds the authoritative `/api/v1/motion/templates/instantiate` payload STRICTLY from
 * a validated `/api/v1/motion/templates/select` result. Unaccepted selections are rejected.
 */
export function buildInstantiatePayloadFromSelection(
  sel: TemplateSelectionContractResult,
): TemplateInstantiateContractPayload {
  if (!sel || !sel.accepted) {
    const firstIssue = sel?.validationIssues?.[0]?.message ?? 'Template selection was rejected by contract'
    throw new Error(firstIssue)
  }
  const hasAssets = sel.assetBindings && Object.keys(sel.assetBindings).length > 0
  return {
    templateId: sel.templateId,
    aspectRatio: sel.aspectRatio || '16:9',
    seed: sel.renderParams?.seed,
    palette: sel.palette || undefined,
    textSlots: sel.fieldValues && Object.keys(sel.fieldValues).length > 0 ? sel.fieldValues : undefined,
    keywords: sel.keywords && sel.keywords.length > 0 ? sel.keywords : undefined,
    assetSlots: hasAssets ? sel.assetBindings : undefined,
  }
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
 * Produces an explicit non-deceptive status summary when template selection or instantiation
 * falls back or degrades (never disguising fallback/degradation as clean success).
 */
export function buildTemplateFallbackStatus(
  resp: TemplateFallbackInput,
): TemplateFallbackStatus {
  const reasons = Array.isArray(resp.degradedReasons) ? resp.degradedReasons.filter(Boolean) : []
  const validationIssues = Array.isArray(resp.validationIssues) ? resp.validationIssues : []
  const isFallback = Boolean(resp.fallbackUsed) || reasons.length > 0 || validationIssues.length > 0
  return {
    isFallback,
    badge: isFallback ? 'fallback' : 'verified',
    templateId: resp.templateId ?? '',
    templateVersion: resp.templateVersion ?? '',
    selectorMode: resp.selectorMode ?? 'deterministic',
    modelCalls: typeof resp.modelCalls === 'number' ? resp.modelCalls : 0,
    validationIssues,
    reasons,
  }
}
