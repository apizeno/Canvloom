import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

const tsPath = resolve('frontend/src/features/motion/birthdayTemplateState.ts')
const src = readFileSync(tsPath, 'utf8')
  .replace(/export interface [\s\S]*?\n\}\n/g, '')
  .replace(/:\s*Record<string,\s*string>/g, '')
  .replace(/:\s*NewYearTemplateFormState/g, '')
  .replace(/:\s*BirthdayTemplateFormState/g, '')
  .replace(/:\s*BirthdayTemplateStatusSummary/g, '')
  .replace(/:\s*BirthdaySelectRequestPayload/g, '')
  .replace(/extraDegradedReasons\?\s*:\s*string\[\]/g, 'extraDegradedReasons')
  .replace(/:\s*string\[\]/g, '')
  .replace(/:\s*string/g, '')

const mod = await import(`data:text/javascript;base64,${Buffer.from(src).toString('base64')}`)
const {
  createDefaultBirthdayTemplateForm,
  buildBirthdaySelectRequest,
  computeBirthdayStatusSummary,
  resetBirthdayTemplateOnSwitch,
} = mod

// 1. Default form has exact 13-beat Chinese titles & honest un-bound audio/photo state
const def = createDefaultBirthdayTemplateForm()
assert.equal(def.openingTitle, '今天的海，想寄给你')
assert.equal(def.postcardNote, '下一次看海，我们一起')
assert.equal(def.closingTitle, '今天的海，寄给过生日的你')
assert.equal(def.photoAsset, null)
assert.equal(def.licensedAudioBound, false)

// 2. Without photo -> select request omits assetBindings, status honestly marks fallback & degradation
const reqNoPhoto = buildBirthdaySelectRequest(def)
assert.equal(reqNoPhoto.preferredTemplateId, 'tpl-seaside-birthday-postcard')
assert.equal(reqNoPhoto.assetBindings, undefined)
const stNoPhoto = computeBirthdayStatusSummary({ ...def, templateActive: true })
assert.equal(stNoPhoto.usingBirthdayTemplate, true)
assert.equal(stNoPhoto.photoBound, false)
assert.equal(stNoPhoto.usingFallbackIllustration, true)
assert.equal(stNoPhoto.audioMode, 'synthetic_placeholder_only')
assert.equal(stNoPhoto.hasDegradation, true)
assert.deepEqual(stNoPhoto.missingAssets, ['photoUrl', 'licensedAudio'])

// 3. Uploading & replacing photo binds photoUrl without ever reusing logoUrl
const withPhoto = {
  ...def,
  templateActive: true,
  photoAsset: { id: 'p1', url: '/api/v1/assets/p1/content', fileName: 'sea1.png' },
}
const reqWithPhoto = buildBirthdaySelectRequest(withPhoto)
assert.deepEqual(reqWithPhoto.assetBindings, { photoUrl: '/api/v1/assets/p1/content' })
const stWithPhoto = computeBirthdayStatusSummary(withPhoto)
assert.equal(stWithPhoto.photoBound, true)
assert.equal(stWithPhoto.usingFallbackIllustration, false)
assert.deepEqual(stWithPhoto.missingAssets, ['licensedAudio'])
assert.equal(stWithPhoto.hasDegradation, true) // still degraded because licensedAudio is not bound!

// 4. Template switch resets photo & parameter state cleanly
const reset = resetBirthdayTemplateOnSwitch()
assert.equal(reset.photoAsset, null)
assert.equal(reset.templateActive, false)
assert.equal(reset.exportStatus, 'idle')

console.log('PASS: T5 birthday frontend form, photo slot, audio status & degradation tests verified')
