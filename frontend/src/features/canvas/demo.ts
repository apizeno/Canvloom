import { useI18nStore } from '../../i18n'

/**
 * Generates a crisp cinematic SVG storyboard artwork as a data URI for zero-key Demo Mode.
 */
export function buildDemoImageDataUrl(title: string, prompt: string): string {
  const safeTitle = escapeXml((title || 'Storyboard Frame').slice(0, 32))
  const safePrompt = escapeXml((prompt || 'Cinematic golden-hour scene').slice(0, 68))
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="960" height="540" viewBox="0 0 960 540">
  <defs>
    <linearGradient id="sky" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="#0f172a"/>
      <stop offset="48%" stop-color="#1e293b"/>
      <stop offset="100%" stop-color="#0f766e"/>
    </linearGradient>
    <radialGradient id="sun" cx="72%" cy="34%" r="36%">
      <stop offset="0%" stop-color="#fde68a" stop-opacity="0.95"/>
      <stop offset="45%" stop-color="#f59e0b" stop-opacity="0.45"/>
      <stop offset="100%" stop-color="#f59e0b" stop-opacity="0"/>
    </radialGradient>
  </defs>
  <rect width="960" height="540" fill="url(#sky)"/>
  <rect width="960" height="540" fill="url(#sun)"/>
  <path d="M0 390 Q240 310 480 370 T960 340 L960 540 L0 540 Z" fill="#0b1120" opacity="0.72"/>
  <path d="M0 440 Q300 385 600 430 T960 400 L960 540 L0 540 Z" fill="#020617" opacity="0.92"/>
  <circle cx="690" cy="184" r="42" fill="#fef3c7" opacity="0.9"/>
  <rect x="44" y="40" width="146" height="28" rx="14" fill="#14b8a6" fill-opacity="0.22" stroke="#2dd4bf" stroke-opacity="0.5"/>
  <text x="117" y="59" text-anchor="middle" font-family="system-ui,sans-serif" font-size="12" font-weight="600" fill="#99f6e4">CANVLOOM DEMO</text>
  <text x="48" y="458" font-family="system-ui,sans-serif" font-size="26" font-weight="700" fill="#f8fafc">${safeTitle}</text>
  <text x="48" y="492" font-family="system-ui,sans-serif" font-size="15" fill="#cbd5e1">${safePrompt}</text>
</svg>`
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`
}

/**
 * Generates a short, pleasant 1.4s harmonic chime WAV Blob URL so the Audio player plays real sound in Demo Mode.
 */
export function buildDemoAudioBlobUrl(): string {
  const sampleRate = 22050
  const durationSec = 1.4
  const numSamples = Math.floor(sampleRate * durationSec)
  const buffer = new ArrayBuffer(44 + numSamples * 2)
  const view = new DataView(buffer)

  const writeStr = (offset: number, s: string) => {
    for (let i = 0; i < s.length; i++) view.setUint8(offset + i, s.charCodeAt(i))
  }
  writeStr(0, 'RIFF')
  view.setUint32(4, 36 + numSamples * 2, true)
  writeStr(8, 'WAVE')
  writeStr(12, 'fmt ')
  view.setUint32(16, 16, true)
  view.setUint16(20, 1, true)
  view.setUint16(22, 1, true)
  view.setUint32(24, sampleRate, true)
  view.setUint32(28, sampleRate * 2, true)
  view.setUint16(32, 2, true)
  view.setUint16(34, 16, true)
  writeStr(36, 'data')
  view.setUint32(40, numSamples * 2, true)

  const freqs = [523.25, 659.25, 783.99] // C5-E5-G5 warm chord
  for (let i = 0; i < numSamples; i++) {
    const t = i / sampleRate
    const env = Math.min(1, t * 18) * Math.exp(-t * 2.6)
    let sample = 0
    for (const f of freqs) {
      sample += Math.sin(2 * Math.PI * f * t) / freqs.length
    }
    const clamped = Math.max(-1, Math.min(1, sample * env * 0.45))
    view.setInt16(44 + i * 2, Math.floor(clamped * 32767), true)
  }

  return URL.createObjectURL(new Blob([buffer], { type: 'audio/wav' }))
}

export function buildDemoTextOutput(label: string, prompt: string): string {
  const isZh = useI18nStore.getState().locale === 'zh'
  const topic = (prompt || label || (isZh ? '赛博雨夜城市' : 'Cyberpunk rainy city')).slice(0, 48)
  if (isZh) {
    return `【演示模式分镜脚本 · ${topic}】\n\n镜头 1（开场全景 · 3s）：黄金时刻低角度推进，霓虹光影倒映在微湿的石板路上，薄雾随微风缓慢流动。\n镜头 2（主体特写 · 4s）：浅景深 85mm 定焦特写，冷暖轮廓光勾勒细节质感，空气中悬浮细微光斑。\n旁白建议：用沉稳舒缓的节奏开场，留出 0.5 秒环境音效呼吸感。`
  }
  return `[Demo Storyboard · ${topic}]\n\nShot 1 (Wide Establishing · 3s): Low-angle golden-hour dolly push-in, warm reflections gliding across wet cobblestone streets.\nShot 2 (Hero Close-Up · 4s): 85mm shallow depth-of-field with rim lighting and subtle atmospheric particles.\nVoiceover Note: Calm cinematic pacing with a brief ambient pause before the hook.`
}

function escapeXml(s: string): string {
  return s
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&apos;')
}
