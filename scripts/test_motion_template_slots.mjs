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
  .replace(/:\s*TemplateFallbackInput/g, '')
  .replace(/:\s*TemplateFallbackStatus/g, '')
  .replace(/:\s*TemplatePhotoBinding\s*\|\s*null/g, '')
  .replace(/:\s*\{\s*logoUrl\?:\s*string\s*\|\s*null;\s*photoUrl\?:\s*string\s*\|\s*null\s*\}/g, '')
  .replace(/:\s*string/g, '')

const mod = await import(`data:text/javascript;base64,${Buffer.from(src).toString('base64')}`)
const {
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
const fb = buildTemplateFallbackStatus({ fallbackUsed: true, degradedReasons: ['asset_governance_rejected:photoUrl'] })
assert.equal(fb.isFallback, true)
assert.equal(fb.badge, 'fallback')
assert.equal(fb.reasons.length, 1)
const ok = buildTemplateFallbackStatus({ fallbackUsed: false, degradedReasons: [] })
assert.equal(ok.isFallback, false)
assert.equal(ok.badge, 'verified')

console.log('PASS: T3 templateSlotMapping tests verified (both templates, photo upload/replace, switch cleanup, validation errors, explicit fallback status)')
