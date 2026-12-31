/**
 * Motion Studio Information Architecture (IA) Unit & Regression Tests
 * Zero paid calls. Imports actual frontend TypeScript modules via esbuild.
 */
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const repoRoot = path.resolve(__dirname, '..')
const require = createRequire(path.join(repoRoot, 'frontend', 'package.json'))
const esbuild = require('esbuild')

async function loadTsModule(relPath) {
  const tsEntry = path.join(repoRoot, relPath)
  const built = esbuild.buildSync({
    entryPoints: [tsEntry],
    bundle: true,
    write: false,
    format: 'esm',
    platform: 'node',
  })
  const code = built.outputFiles[0].text
  return import(`data:text/javascript;base64,${Buffer.from(code).toString('base64')}`)
}

const storeMod = await loadTsModule('frontend/src/features/motion/motionStudioStore.ts')
const userTplMod = await loadTsModule('frontend/src/features/motion/userHtmlTemplatesState.ts')

// 1. Default store state: Free mode, Advanced Settings COLLAPSED, Assets COLLAPSED
{
  const s = storeMod.useMotionStudioStore.getState()
  assert.equal(s.entryMode, 'free', 'default mode must be free')
  assert.equal(s.advancedDrawerOpen, false, 'advanced settings must default to collapsed')
  assert.equal(s.assetSectionOpen, false, 'asset section must default to collapsed')
  assert.equal(s.stylePickerExpanded, false, 'style picker must default to compact recommended view')
}

// 2. Three modes visibility matrix (strict separation, no experimental leakage)
{
  const freeVis = storeMod.getSidebarVisibility('free', false)
  assert.equal(freeVis.showPromptEditor, true)
  assert.equal(freeVis.showRecommendedStyles, true)
  assert.equal(freeVis.showPrimaryGenerateButton, true)
  assert.equal(freeVis.showFullTemplateLibrary, false, 'Free mode must NOT show full template library')
  assert.equal(freeVis.showShotAndObjectEditor, false)
  assert.equal(freeVis.showExperimentalControls, false, 'Experimental controls must be hidden by default')

  const tplVis = storeMod.getSidebarVisibility('template', false)
  assert.equal(tplVis.showFullTemplateLibrary, true)
  assert.equal(tplVis.showTemplateForm, true)
  assert.equal(tplVis.showUseTemplateButton, true)
  assert.equal(tplVis.showPromptEditor, false, 'Template mode must NOT show free prompt editor')
  assert.equal(tplVis.showRecommendedStyles, false, 'Template mode must NOT mix Style DNA cards')
  assert.equal(tplVis.showExperimentalControls, false)

  const proVis = storeMod.getSidebarVisibility('pro', false)
  assert.equal(proVis.showShotAndObjectEditor, true)
  assert.equal(proVis.showLocalPatchEditor, true)
  assert.equal(proVis.showApplyEditButton, true)
  assert.equal(proVis.showPromptEditor, false, 'Pro mode must NOT duplicate free prompt form')
  assert.equal(proVis.showFullTemplateLibrary, false, 'Pro mode must NOT show full template library')
  assert.equal(proVis.showPrimaryGenerateButton, false, 'Pro mode must NOT show giant AI Generate button')
  assert.equal(proVis.showExperimentalControls, false)

  const advOpenVis = storeMod.getSidebarVisibility('free', true)
  assert.equal(advOpenVis.showExperimentalControls, true, 'Opening Advanced Settings reveals experimental controls')
}

// 3. Mode switching preserves shared project state
{
  const st = storeMod.useMotionStudioStore.getState()
  st.markSaved('2026-12-31T06:00:00.000Z')
  st.setSidebarWidth(380)
  st.setEntryMode('template')
  st.setEntryMode('pro')
  st.setEntryMode('free')
  const after = storeMod.useMotionStudioStore.getState()
  assert.equal(after.lastSavedAt, '2026-12-31T06:00:00.000Z', 'mode switching must preserve saved timestamp')
  assert.equal(after.sidebarWidth, 380, 'mode switching must preserve sidebar width')
  assert.equal(storeMod.clampSidebarWidth(100), storeMod.SIDEBAR_MIN_WIDTH)
  assert.equal(storeMod.clampSidebarWidth(999), storeMod.SIDEBAR_MAX_WIDTH)
}

// 4. Workflow stage progression
{
  assert.equal(
    storeMod.computeWorkflowStage({
      entryMode: 'free',
      hasContentInput: false,
      hasGeneratedOrInstantiated: false,
      isExportingOrExported: false,
    }),
    'source',
  )
  assert.equal(
    storeMod.computeWorkflowStage({
      entryMode: 'free',
      hasContentInput: true,
      hasGeneratedOrInstantiated: false,
      isExportingOrExported: false,
    }),
    'content',
  )
  assert.equal(
    storeMod.computeWorkflowStage({
      entryMode: 'template',
      hasContentInput: true,
      hasGeneratedOrInstantiated: true,
      isExportingOrExported: false,
    }),
    'preview',
  )
  assert.equal(
    storeMod.computeWorkflowStage({
      entryMode: 'pro',
      hasContentInput: true,
      hasGeneratedOrInstantiated: true,
      isExportingOrExported: false,
    }),
    'edit',
  )
  assert.equal(
    storeMod.computeWorkflowStage({
      entryMode: 'pro',
      hasContentInput: true,
      hasGeneratedOrInstantiated: true,
      isExportingOrExported: true,
    }),
    'export',
  )
}

// 5. Template field mapping & strict cross-template reset
{
  const sr = userTplMod.createDefaultStarRainForm()
  sr.year = '2028'
  sr.greeting1 = '龙腾盛世'
  const srReq = userTplMod.buildStarRainSelectRequest(sr)
  assert.equal(srReq.preferredTemplateId, 'tpl-star-rain-newyear')
  assert.equal(srReq.fieldValues.year, '2028')
  assert.equal(srReq.fieldValues.greeting1, '龙腾盛世')
  assert.equal(srReq.fieldValues.recipient, undefined, 'Star Rain request must NOT contain Christmas fields')

  const xm = userTplMod.createDefaultChristmasForm()
  xm.recipient = 'Alice'
  const xmReq = userTplMod.buildChristmasSelectRequest(xm)
  assert.equal(xmReq.preferredTemplateId, 'tpl-christmas-code-letter')
  assert.equal(xmReq.fieldValues.recipient, 'Alice')
  assert.equal(xmReq.fieldValues.year, undefined, 'Christmas request must NOT contain Star Rain fields')

  const switched = userTplMod.resetForeignUserTemplateState('tpl-christmas-code-letter', sr, xm)
  assert.equal(switched.clearedForeignAudioAndAssets, true)
  assert.equal(switched.starRain.year, '2027', 'switching to Christmas must reset Star Rain fields')
  assert.equal(switched.christmas.recipient, 'Alice')
}

// 6. Honest internal audio/license state + clean user-facing product copy mapping
{
  const engAudio = storeMod.resolveHonestAudioStatus({
    selectedAudioId: '',
    activeAudioPlan: { bgm: { assetId: 'builtin:user_templates/star_rain_newyear/bgm.wav' } },
    activeTemplateId: 'tpl-star-rain-newyear',
  })
  assert.equal(engAudio.code, 'AUDIO_QUALITY_FAIL_ENGINEERING_ONLY')
  assert.equal(engAudio.isCommercialMusic, false)
  assert.equal(engAudio.labelZh, '示例配乐 · 可替换')
  assert.ok(!engAudio.labelZh.includes('AUDIO_QUALITY_FAIL'))
  assert.ok(!engAudio.labelZh.includes('正式商业音乐'))

  const silence = storeMod.resolveHonestAudioStatus({
    selectedAudioId: '',
    activeAudioPlan: null,
    activeTemplateId: null,
  })
  assert.equal(silence.code, 'SILENCE_PLACEHOLDER')
  assert.equal(silence.isSilencePlaceholder, true)
  assert.equal(silence.isCommercialMusic, false)
  assert.equal(silence.labelZh, '暂无配乐')

  const governed = storeMod.resolveHonestAudioStatus({
    selectedAudioId: 'ast_audio_001',
    activeAudioPlan: null,
    activeTemplateId: 'tpl-star-rain-newyear',
  })
  assert.equal(governed.code, 'GOVERNED_AUDIO_BOUND')
  assert.equal(governed.isGovernedAudio, true)
  assert.equal(governed.labelZh, '已添加配乐')

  const xmStatus = userTplMod.computeUserTemplateStatus(
    'tpl-christmas-code-letter',
    userTplMod.createDefaultStarRainForm(),
    userTplMod.createDefaultChristmasForm(),
  )
  assert.equal(xmStatus.audioStatus, 'audio_quality_fail_engineering_only')
  assert.equal(xmStatus.isCommercialMusic, false)
  assert.equal(xmStatus.hasLicenseLimitation, true)
  assert.equal(xmStatus.usesFallbackFont, true)
  assert.equal(xmStatus.licenseNoticeZh, '已使用替代字体')
  assert.equal(storeMod.getFriendlyTemplateName('tpl-star-rain-newyear', 'zh'), '星雨迎新 2027')
  assert.equal(storeMod.getFriendlyTemplateName('tpl-christmas-code-letter', 'zh'), '代码信笺圣诞贺卡')
}

console.log(
  JSON.stringify(
    {
      verdict: 'PASS',
      suite: 'MotionStudio IA Unit Tests',
      checks: 6,
      paidModelCalls: 0,
    },
    null,
    2,
  ),
)
