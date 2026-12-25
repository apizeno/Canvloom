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

// 1. Initial v1 (rev-000) with manifestA
let st = mod.createInitialVersionState({
  version: 1,
  revisionId: 'rev-000',
  label: 'v1 · standard',
  html: '<html>v1</html>',
  spec: { title: 'v1' },
  model: 'mock-text',
  assetManifest: manifestA,
})
assert.equal(st.activeVersion, 1)
assert.equal(mod.getActiveAssetManifest(st.history, st.activeVersion)[0].assetId, 'ast_A')

// 2. Append v2 (rev-001) with distinct manifestB
let step2 = mod.appendEditedVersion(st, {
  baseVersion: st.activeVersion,
  baseRevisionId: 'rev-000',
  revisionId: 'rev-001',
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
  revisionId: 'rev-002',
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

// 4. M4 QualityLoop repair explicitly targeting baseRevisionId='rev-000' inherits rev-000's manifestA (not array tail!)
let step4 = mod.appendEditedVersion(st, {
  baseVersion: 2,
  baseRevisionId: 'rev-000',
  revisionId: 'rev-003',
  labelSuffix: 'q2-rev-003',
  html: '<html>v4-repaired</html>',
  spec: { title: 'v4' },
  model: 'mock-text',
})
st = step4.state
assert.equal(step4.entry.version, 4)
assert.equal(mod.getActiveAssetManifest(st.history, st.activeVersion)[0].assetId, 'ast_A')

// 5. M4 Server Rollback Undo to targetRevisionId='rev-001' MUST sync activeVersion -> 2 & manifestB accurately!
let srvUndo = mod.syncServerUndo(st, {
  targetRevisionId: 'rev-001',
  html: '<html>v2-server</html>',
  spec: { title: 'v2' },
  assetManifest: manifestB,
})
st = srvUndo.state
assert.equal(st.activeVersion, 2, 'M4 syncServerUndo must activate exact version mapped to rev-001')
assert.equal(srvUndo.restored.html, '<html>v2-server</html>')
assert.equal(mod.getActiveAssetManifest(st.history, st.activeVersion)[0].assetId, 'ast_B')

// 5b. P0-09 Reject / Verification-Failed path: dropCandidateRevisionId prunes failed candidate rev-003
// and restores exact parent targetRevisionId='rev-000' with manifestA and activeVersion=1!
let srvVerifyFail = mod.syncServerUndo(st, {
  targetRevisionId: 'rev-000',
  dropCandidateRevisionId: 'rev-003',
  html: '<html>v1-restored</html>',
  spec: { title: 'v1' },
  assetManifest: manifestA,
})
st = srvVerifyFail.state
assert.equal(st.activeVersion, 1, 'P0-09 verify-fail/reject must sync activeVersion to 1 (rev-000)')
assert.equal(st.history.some((v) => v.revisionId === 'rev-003'), false, 'P0-09 must prune explicitly discarded candidate rev-003')
assert.equal(mod.getActiveAssetManifest(st.history, st.activeVersion)[0].assetId, 'ast_A')

// 6. Local-only undo pops tail and synchronizes activeVersion
let undone = mod.undoLatestVersion(st)
st = undone.state
assert.equal(st.activeVersion, 2, 'P1-11: local undo must synchronize activeVersion to 2')

// 7. Non-existent activeVersion MUST return [] (never silently fall back to last version)
assert.deepEqual(mod.getActiveAssetManifest(st.history, 999), [])

console.log('P1-11 & M4 MotionStudio motionVersionState tests: PASS')
