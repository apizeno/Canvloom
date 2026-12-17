import fs from 'node:fs'
import path from 'node:path'
import { execSync } from 'node:child_process'
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

function readAppVersion(): string {
  const rootVersionPath = path.resolve(__dirname, '..', 'VERSION')
  if (fs.existsSync(rootVersionPath)) {
    const v = fs.readFileSync(rootVersionPath, 'utf-8').trim()
    if (v) return v
  }
  const pkgPath = path.resolve(__dirname, 'package.json')
  const pkg = JSON.parse(fs.readFileSync(pkgPath, 'utf-8')) as { version?: string }
  return (pkg.version || '0.0.0').trim()
}

function readGitCommit(): string {
  const fromEnv = (process.env.CANVLOOM_GIT_COMMIT || process.env.GITHUB_SHA || '').trim()
  if (fromEnv) return fromEnv.slice(0, 12)
  try {
    return execSync('git rev-parse --short=12 HEAD', { stdio: ['ignore', 'pipe', 'ignore'] })
      .toString('utf-8')
      .trim()
  } catch {
    return 'unknown'
  }
}

const appVersion = readAppVersion()
const gitCommit = readGitCommit()
const buildChannel = (process.env.CANVLOOM_BUILD_CHANNEL || 'dev').trim()

export default defineConfig({
  plugins: [react(), tailwindcss()],
  define: {
    __CANVLOOM_VERSION__: JSON.stringify(appVersion),
    __CANVLOOM_COMMIT__: JSON.stringify(gitCommit),
    __CANVLOOM_BUILD_CHANNEL__: JSON.stringify(buildChannel),
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: process.env.CANVLOOM_VITE_API_TARGET ?? 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
    },
  },
})
