import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

// Transpile minimal TS syntax inline so Node can test the exact production module without extra deps.
const tsPath = resolve('frontend/src/features/motion/templateSlotMapping.ts')
const src = readFileSync(tsPath, 'utf8')
  .replace(/export interface [\s\S]*?\n\}\n/g, '')
  .replace(/:\s*TemplateAssetSlotResult/g, '')
  .replace(/:\s*TemplateSlotSessionState/g, '')
  .replace(/:\s*TemplateParamValidationResult/g, '')
  .replace(/:\s*TemplateClientParamInput/g, '')
  .replace(/:\s*PromptSelectionAssetInput/g, '')
  .replace(/:\s*TemplateSelectionContractResult/g, '')
  .replace(/:\s*TemplateInstantiateContractPayload/g, '')
  .replace(/:\s*TemplateFallbackInput/g, '')
  .replace(/:\s*TemplateFallbackStatus/g, '')
  .replace(/:\s*TemplatePhotoBinding\s*\|\s*null/g, '')
  .replace(/:\s*Record<string,\s*string>\s*\|\s*undefined/g, '')
  .replace(/:\s*Record<string,\s*string>/g, '')
  .replace(/:\s*\{\s*logoUrl\?:\s*string\s*\|\s*null;\s*photoUrl\?:\s*string\s*\|\s*null\s*\}/g, '')
  .replace(/:\s*string/g, '')

const mod = await import(`data:text/javascript;base64,${Buffer.from(src).toString('base64')}`)
const {
  buildInstantiatePayloadFromSelection,
  buildPromptSelectionAssetBindings,
  buildTemplateAssetSlots,
  createInitialTemplateSlotState,
  replaceBirthdayPhotoState,
  switchTemplateSlotState,
  validateTemplateClientParams,
  buildTemplateFallbackStatus,
} = mod

// 1. New Year template gets ONLY logoUrl, NEVER photoUrl
const nyWithLogo = buildTemplateAssetSlots('tpl-newyear-code-rain-fireworks', {
  logoUrl: '/api/v1/assets/logo-1/content',
  photoUrl: '/api/v1/assets/photo-1/content',
})
assert.deepEqual(nyWithLogo.assetSlots, { logoUrl: '/api/v1/assets/logo-1/content' })
assert.equal(nyWithLogo.usesFallbackIllustration, false)

// 2. Seaside birthday template MUST NOT reuse brand logoUrl as photoUrl; shows fallback notice
const seaWithLogoOnly = buildTemplateAssetSlots('tpl-seaside-birthday-postcard', {
  logoUrl: '/api/v1/assets/logo-1/content',
  photoUrl: null,
})
assert.equal(seaWithLogoOnly.assetSlots, undefined)
assert.equal(seaWithLogoOnly.usesFallbackIllustration, true)
assert.equal(seaWithLogoOnly.fallbackNoticeKey, 'motion.t2PhotoFallbackNotice')

// 3. Seaside birthday template gets ONLY dedicated photoUrl when explicitly provided
const seaWithPhoto = buildTemplateAssetSlots('tpl-seaside-birthday-postcard', {
  logoUrl: '/api/v1/assets/logo-1/content',
  photoUrl: '/api/v1/assets/photo-1/content',
})
assert.deepEqual(seaWithPhoto.assetSlots, { photoUrl: '/api/v1/assets/photo-1/content' })
assert.equal(seaWithPhoto.usesFallbackIllustration, false)
assert.equal(seaWithPhoto.fallbackNoticeKey, undefined)

// 4. Birthday photo replacement clears stale photoUrl authorization & binding state
let st = createInitialTemplateSlotState()
st = {
  ...st,
  activeTemplateId: 'tpl-seaside-birthday-postcard',
  birthdayPhoto: { id: 'p1', url: '/api/v1/assets/p1/content', fileName: 'old.png' },
  authorizedSlotIds: ['photoUrl'],
}
const replaced = replaceBirthdayPhotoState(st, { id: 'p2', url: '/api/v1/assets/p2/content', fileName: 'new.png' })
assert.equal(replaced.birthdayPhoto.id, 'p2')
assert.equal(replaced.authorizedSlotIds.includes('photoUrl'), false)
assert.equal(replaced.fallbackUsed, false)

// 5. Switching templates clears stale birthday photo, logo, audio bindings, and authorizations
const withAudio = {
  ...replaced,
  logoUrl: '/api/v1/assets/logo-old/content',
  audioBindings: { bgmAssetId: 'bgm-1' },
  authorizedSlotIds: ['logoUrl', 'photoUrl'],
  fallbackUsed: true,
}
const switched = switchTemplateSlotState(withAudio, 'tpl-newyear-code-rain-fireworks')
assert.equal(switched.activeTemplateId, 'tpl-newyear-code-rain-fireworks')
assert.equal(switched.birthdayPhoto, null)
assert.equal(switched.logoUrl, null)
assert.equal(switched.audioBindings, null)
assert.deepEqual(switched.authorizedSlotIds, [])
assert.equal(switched.fallbackUsed, false)

// 6. Client-side validation produces structured errors for invalid template/aspectRatio/slot reuse/external URL
assert.equal(validateTemplateClientParams({ templateId: 'tpl-unknown' }).code, 'unknown_template_id')
assert.equal(validateTemplateClientParams({ templateId: 'tpl-seaside-birthday-postcard', aspectRatio: '4:3' }).code, 'invalid_aspect_ratio')
assert.equal(
  validateTemplateClientParams({
    templateId: 'tpl-seaside-birthday-postcard',
    assetSlots: { logoUrl: '/api/v1/assets/logo-1/content' },
  }).code,
  'invalid_asset_slot_reuse',
)
assert.equal(
  validateTemplateClientParams({
    templateId: 'tpl-seaside-birthday-postcard',
    assetSlots: { photoUrl: 'https://evil.example/photo.png' },
  }).code,
  'external_asset_forbidden',
)

// 7. Fallback status is explicit and never disguises fallback/degradation as clean verified success
const fb = buildTemplateFallbackStatus({
  fallbackUsed: true,
  degradedReasons: ['asset_governance_rejected:photoUrl'],
  validationIssues: [{ code: 'ambiguous_template_intent', message: 'fell back to default' }],
  templateId: 'tpl-newyear-code-rain-fireworks',
  templateVersion: '1.0.0-t1',
  selectorMode: 'fallback_default',
  modelCalls: 0,
})
assert.equal(fb.isFallback, true)
assert.equal(fb.badge, 'fallback')
assert.equal(fb.reasons.length, 1)
assert.equal(fb.validationIssues.length, 1)
assert.equal(fb.templateId, 'tpl-newyear-code-rain-fireworks')
assert.equal(fb.modelCalls, 0)
const ok = buildTemplateFallbackStatus({ fallbackUsed: false, degradedReasons: [], validationIssues: [] })
assert.equal(ok.isFallback, false)
assert.equal(ok.badge, 'verified')

// 8. buildInstantiatePayloadFromSelection enforces /templates/select -> /templates/instantiate contract
const nyPayload = buildInstantiatePayloadFromSelection({
  accepted: true,
  templateId: 'tpl-newyear-code-rain-fireworks',
  templateVersion: '1.0.0-t1',
  aspectRatio: '16:9',
  palette: 'midnight_cyber',
  fieldValues: { title: '2027 跨年' },
  assetBindings: { logoUrl: '/api/v1/assets/logo-1/content' },
  modelCalls: 0,
})
assert.equal(nyPayload.templateId, 'tpl-newyear-code-rain-fireworks')
assert.deepEqual(nyPayload.textSlots, { title: '2027 跨年' })
assert.deepEqual(nyPayload.assetSlots, { logoUrl: '/api/v1/assets/logo-1/content' })

const seaPayload = buildInstantiatePayloadFromSelection({
  accepted: true,
  templateId: 'tpl-seaside-birthday-postcard',
  templateVersion: '1.0.0-t1',
  aspectRatio: '9:16',
  fieldValues: { recipient: '致好友', openingTitle: '生日快乐' },
  assetBindings: { photoUrl: '/api/v1/assets/photo-9/content' },
  modelCalls: 0,
})
assert.equal(seaPayload.templateId, 'tpl-seaside-birthday-postcard')
assert.deepEqual(seaPayload.assetSlots, { photoUrl: '/api/v1/assets/photo-9/content' })

assert.throws(() => {
  buildInstantiatePayloadFromSelection({
    accepted: false,
    templateId: 'tpl-unknown',
    templateVersion: '',
    aspectRatio: '16:9',
    validationIssues: [{ code: 'unknown_template_id', severity: 'error', message: 'rejected', action: 'rejected' }],
  })
}, /rejected/)

// 9. Prompt-based selection asset binding collection (retains uploaded photo, logo, or both for selector filtering)
assert.equal(buildPromptSelectionAssetBindings({ logoUrl: null, photoUrl: null }), undefined)
assert.deepEqual(
  buildPromptSelectionAssetBindings({ logoUrl: null, photoUrl: '/api/v1/assets/photo-1/content' }),
  { photoUrl: '/api/v1/assets/photo-1/content' },
)
assert.deepEqual(
  buildPromptSelectionAssetBindings({ logoUrl: '/api/v1/assets/logo-1/content', photoUrl: null }),
  { logoUrl: '/api/v1/assets/logo-1/content' },
)
assert.deepEqual(
  buildPromptSelectionAssetBindings({
    logoUrl: '/api/v1/assets/logo-1/content',
    photoUrl: '/api/v1/assets/photo-1/content',
  }),
  {
    logoUrl: '/api/v1/assets/logo-1/content',
    photoUrl: '/api/v1/assets/photo-1/content',
  },
)

// Cross-slot warning from selector surfaces visibly in fallback status
const crossWarn = buildTemplateFallbackStatus({
  fallbackUsed: true,
  validationIssues: [{ code: 'invalid_asset_slot_reuse', message: 'cross-slot reuse forbidden: logoUrl stripped' }],
  templateId: 'tpl-seaside-birthday-postcard',
  templateVersion: '1.0.0-t1',
  selectorMode: 'deterministic_keyword_matcher',
  modelCalls: 0,
})
assert.equal(crossWarn.isFallback, true)
assert.equal(crossWarn.badge, 'fallback')
assert.equal(crossWarn.validationIssues[0].code, 'invalid_asset_slot_reuse')

console.log('PASS: T3 templateSlotMapping, prompt asset retention & select->instantiate contract tests verified')
