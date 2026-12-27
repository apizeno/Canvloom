import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const tsSource = readFileSync(
  path.resolve(__dirname, '../frontend/src/features/motion/templateSlotMapping.ts'),
  'utf8',
)

// Evaluate pure TypeScript helper cleanly via stripped types (zero external dependencies)
const jsSource = tsSource
  .replace(/export interface[\s\S]*?\n\}\n/, '')
  .replace(
    /export function buildTemplateAssetSlots\([\s\S]*?\): TemplateAssetSlotResult \{/,
    'function buildTemplateAssetSlots(templateId, opts) {',
  )
const buildTemplateAssetSlots = new Function(`${jsSource}\nreturn buildTemplateAssetSlots;`)()

// 1. New Year template receives ONLY logoUrl (never photoUrl)
const nyWithLogo = buildTemplateAssetSlots('tpl-newyear-code-rain-fireworks', {
  logoUrl: '/api/v1/assets/logo-1/content',
  photoUrl: '/api/v1/assets/photo-1/content',
})
assert.deepEqual(nyWithLogo.assetSlots, { logoUrl: '/api/v1/assets/logo-1/content' })
assert.equal('photoUrl' in (nyWithLogo.assetSlots ?? {}), false)
assert.equal(nyWithLogo.usesFallbackIllustration, false)

// 2. Seaside template receives ONLY dedicated photoUrl (NEVER reuses brand logoUrl as photoUrl!)
const seaWithLogoOnly = buildTemplateAssetSlots('tpl-seaside-birthday-postcard', {
  logoUrl: '/api/v1/assets/brand-logo/content',
  photoUrl: null,
})
assert.equal(seaWithLogoOnly.assetSlots, undefined)
assert.equal(seaWithLogoOnly.usesFallbackIllustration, true)
assert.equal(seaWithLogoOnly.fallbackNoticeKey, 'motion.t2PhotoFallbackNotice')

const seaWithPhoto = buildTemplateAssetSlots('tpl-seaside-birthday-postcard', {
  logoUrl: '/api/v1/assets/brand-logo/content',
  photoUrl: '/api/v1/assets/birthday-photo/content',
})
assert.deepEqual(seaWithPhoto.assetSlots, { photoUrl: '/api/v1/assets/birthday-photo/content' })
assert.equal('logoUrl' in (seaWithPhoto.assetSlots ?? {}), false)
assert.equal(seaWithPhoto.usesFallbackIllustration, false)

// 3. Unknown template never receives mismatched asset slots
const unk = buildTemplateAssetSlots('tpl-unknown', {
  logoUrl: '/api/v1/assets/logo-1/content',
  photoUrl: '/api/v1/assets/photo-1/content',
})
assert.equal(unk.assetSlots, undefined)
assert.equal(unk.usesFallbackIllustration, true)

console.log('PASS: templateSlotMapping tests verified (0 cross-contamination, fallback notice active)')
