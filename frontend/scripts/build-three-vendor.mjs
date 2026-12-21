import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { build } from 'esbuild'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const frontendDir = path.resolve(__dirname, '..')
const outDir = path.join(frontendDir, 'public', 'motion', 'vendor', 'three')
const outFile = path.join(outDir, 'three.min.js')
const licenseSrc = path.join(frontendDir, 'node_modules', 'three', 'LICENSE')
const licenseDst = path.join(outDir, 'LICENSE')

fs.mkdirSync(outDir, { recursive: true })

await build({
  stdin: {
    contents: "import * as THREE from 'three'; window.THREE = THREE;",
    resolveDir: frontendDir,
    loader: 'js',
  },
  bundle: true,
  minify: true,
  format: 'iife',
  target: ['es2020'],
  outfile: outFile,
  legalComments: 'none',
})

// Ensure strict sandbox materializer safety invariant: never emit literal "</script" inside the bundle.
let code = fs.readFileSync(outFile, 'utf8')
if (/<\/script/i.test(code)) {
  code = code.replace(/<\/script/gi, '<\\/script')
  fs.writeFileSync(outFile, code, 'utf8')
}

if (fs.existsSync(licenseSrc)) {
  fs.copyFileSync(licenseSrc, licenseDst)
}

const stat = fs.statSync(outFile)
console.log(`[build-three-vendor] Built ${path.relative(frontendDir, outFile)} (${stat.size} bytes)`)

// M4.5-C2: Build separate on-demand GLTFLoader bundle referencing window.THREE (0 duplicate core,
// 0 new npm dependencies — reuses approved three@0.187.0 MIT examples/jsm/loaders/GLTFLoader.js).
const gltfOutFile = path.join(outDir, 'gltf-loader.min.js')
await build({
  stdin: {
    contents: "import { GLTFLoader } from 'three/examples/jsm/loaders/GLTFLoader.js'; window.CanvloomGLTFLoader = GLTFLoader;",
    resolveDir: frontendDir,
    loader: 'js',
  },
  plugins: [
    {
      name: 'three-global',
      setup(b) {
        b.onResolve({ filter: /^three$/ }, () => ({ path: 'three', namespace: 'three-global' }))
        b.onLoad({ filter: /.*/, namespace: 'three-global' }, () => ({
          contents: 'module.exports = window.THREE;',
          loader: 'js',
        }))
      },
    },
  ],
  bundle: true,
  minify: true,
  format: 'iife',
  target: ['es2020'],
  outfile: gltfOutFile,
  legalComments: 'none',
})

let gltfCode = fs.readFileSync(gltfOutFile, 'utf8')
if (/<\/script/i.test(gltfCode)) {
  gltfCode = gltfCode.replace(/<\/script/gi, '<\\/script')
  fs.writeFileSync(gltfOutFile, gltfCode, 'utf8')
}
const gltfStat = fs.statSync(gltfOutFile)
console.log(`[build-three-vendor] Built ${path.relative(frontendDir, gltfOutFile)} (${gltfStat.size} bytes)`)
