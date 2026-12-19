/**
 * P1-11 Real MotionStudio Version State Unit & Regression Test
 * Imports the actual frontend/src/features/motion/motionVersionState.ts module used by MotionStudio.tsx
 * via esbuild (already installed with Vite) and verifies:
 *   v1 -> v2 -> select v1 -> edit (v3, no v2 collision, inherits v1 AssetManifest) ->
 *   QualityLoop (v4, inherits v3 AssetManifest) -> undo (restores v3 & activeVersion=3) ->
 *   missing activeVersion returns [] (never silently falls back to last version).
 */
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const repoRoot = path.resolve(__dirname, '..')
const require = createRequire(path.join(repoRoot, 'frontend', 'package.json'))
const esbuild = require('esbuild')

const tsEntry = path.join(repoRoot, 'frontend', 'src', 'features', 'motion', 'motionVersionState.ts')
const built = esbuild.buildSync({
  entryPoints: [tsEntry],
  bundle: true,
  write: false,
  format: 'esm',
  platform: 'node',
})
const code = built.outputFiles[0].text
const mod = await import(`data:text/javascript;base64,${Buffer.from(code).toString('base64')}`)

const manifestA = [{ assetId: 'ast_A', url: '/api/v1/assets/ast_A/content', usageClass: 'production_asset', authorizedForProduction: true }]
const manifestB = [{ assetId: 'ast_B', url: '/api/v1/assets/ast_B/content', usageClass: 'production_asset', authorizedForProduction: true }]

// 1. Initial v1 with manifestA
let st = mod.createInitialVersionState({
  version: 1,
  label: 'v1 · standard',
  html: '<html>v1</html>',
  spec: { title: 'v1' },
  model: 'mock-text',
  assetManifest: manifestA,
})
assert.equal(st.activeVersion, 1)
assert.equal(mod.getActiveAssetManifest(st.history, st.activeVersion)[0].assetId, 'ast_A')

// 2. Append v2 with distinct manifestB
let step2 = mod.appendEditedVersion(st, {
  baseVersion: st.activeVersion,
  labelSuffix: 'refine',
  html: '<html>v2</html>',
  spec: { title: 'v2' },
  model: 'mock-text',
  assetManifestOverride: manifestB,
})
st = step2.state
assert.equal(step2.entry.version, 2)
assert.equal(st.activeVersion, 2)
assert.equal(mod.getActiveAssetManifest(st.history, st.activeVersion)[0].assetId, 'ast_B')

// 3. Select historical v1, then edit -> MUST produce unique v3 (NO duplicate v2!) and inherit v1's manifestA!
let sel1 = mod.selectVersion(st, 1)
st = sel1.state
assert.equal(st.activeVersion, 1)
assert.equal(mod.getActiveAssetManifest(st.history, st.activeVersion)[0].assetId, 'ast_A')

let step3 = mod.appendEditedVersion(st, {
  baseVersion: st.activeVersion,
  labelSuffix: 'patch:obj-1',
  html: '<html>v3-from-v1</html>',
  spec: { title: 'v3' },
  model: 'mock-text',
})
st = step3.state
assert.equal(step3.entry.version, 3, 'P1-11: editing after selecting v1 must allocate unique version 3, not duplicate 2')
assert.equal(st.activeVersion, 3)
assert.deepEqual(
  st.history.map((v) => v.version),
  [1, 2, 3],
  'P1-11: version IDs must be strictly unique',
)
assert.equal(
  mod.getActiveAssetManifest(st.history, st.activeVersion)[0].assetId,
  'ast_A',
  'P1-11: editing v1 must inherit v1 AssetManifest (ast_A), not last version (ast_B)',
)

// 4. QualityLoop repair appends v4 inheriting v3's manifestA
let step4 = mod.appendEditedVersion(st, {
  baseVersion: st.activeVersion,
  labelSuffix: 'q2-rev-2',
  html: '<html>v4-repaired</html>',
  spec: { title: 'v4' },
  model: 'mock-text',
})
st = step4.state
assert.equal(step4.entry.version, 4)
assert.equal(mod.getActiveAssetManifest(st.history, st.activeVersion)[0].assetId, 'ast_A')

// 5. Undo pops v4 and MUST synchronize activeVersion -> 3, html, spec, and manifest
let undone = mod.undoLatestVersion(st)
st = undone.state
assert.equal(st.activeVersion, 3, 'P1-11: undo must synchronize activeVersion to 3')
assert.equal(undone.restored.html, '<html>v3-from-v1</html>')
assert.equal(mod.getActiveAssetManifest(st.history, st.activeVersion)[0].assetId, 'ast_A')

// 6. Non-existent activeVersion MUST return [] (never silently fall back to last version)
assert.deepEqual(mod.getActiveAssetManifest(st.history, 999), [])

console.log('P1-11 MotionStudio motionVersionState tests: PASS')
