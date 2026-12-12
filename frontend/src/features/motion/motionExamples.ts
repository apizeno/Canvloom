import { MOTION_PRESETS } from './motionPresets'

export interface BundledMotionExample {
  id: string
  nameZh: string
  category: string
  durationSec: number
  html: string
  metadata: string
}

export async function loadBundledMotionExample(
  presetId: string,
): Promise<string | null> {
  const response = await fetch('/motion/examples/manifest.json')
  if (!response.ok) return null
  const manifest = (await response.json()) as {
    examples?: BundledMotionExample[]
  }
  const example = manifest.examples?.find((item) => item.id === presetId)
  if (!example) return null

  const preset = MOTION_PRESETS.find((item) => item.id === presetId)
  if (!preset) return null

  const exampleResponse = await fetch(`/motion/examples/${example.html}`)
  if (!exampleResponse.ok) return null
  const html = await exampleResponse.text()

  return html
    .replaceAll('{{TITLE}}', escapeHtml(preset.nameZh))
    .replaceAll('{{SUBTITLE}}', escapeHtml(preset.descZh))
    .replaceAll('{{ACCENT}}', preset.accent)
}

function escapeHtml(value: string): string {
  return value.replace(/[&<>"']/g, (character) => {
    const entities: Record<string, string> = {
      '&': '&amp;',
      '<': '&lt;',
      '>': '&gt;',
      '"': '&quot;',
      "'": '&#39;',
    }
    return entities[character]
  })
}
