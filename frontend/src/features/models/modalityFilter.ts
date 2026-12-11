export type ModelModality = 'text' | 'image' | 'video' | 'audio'

const OTHER_PATTERNS = [
  /embedding/i,
  /\bbge-/i,
  /\be5-/i,
  /rerank/i,
  /moderation/i,
  /whisper/i,
  /transcribe/i,
  /\b(asr|stt)\b/i,
  /davinci-002/i,
  /babbage-002/i,
]

const VIDEO_PATTERNS = [
  /sora/i,
  /\bveo\b|veo[-_.]?\d/i,
  /kling/i,
  /seedance/i,
  /runway/i,
  /\bgen[-_]?[34]\b/i,
  /\bluma\b|ray[-_]?2/i,
  /\bvidu\b/i,
  /hailuo/i,
  /minimax.*video|video[-_]?01/i,
  /\bpika\b|pika[-_]?\d/i,
  /\bwan[-_.]?[23]/i,
  /wanx.*video/i,
  /cogvideo/i,
  /hunyuan[-_]?video/i,
  /ltx[-_]?video/i,
  /pixverse/i,
  /mochi[-_]?1/i,
  /text[-_]?to[-_]?video|image[-_]?to[-_]?video/i,
  /(^|[/_-])(t2v|i2v|video)([/_-]|$)/i,
]

const IMAGE_PATTERNS = [
  /gpt[-_]?image/i,
  /dall[-_]?e/i,
  /imagen/i,
  /nano[-_]?banana/i,
  /\bflux\b|flux[-_./]/i,
  /sdxl|sd[-_]?3(\.\d)?|stable[-_]?diffusion/i,
  /midjourney|(^|[/_-])mj([/_-]|$)/i,
  /seedream/i,
  /ideogram/i,
  /recraft/i,
  /kolors/i,
  /wanx/i,
  /qwen[-_]?image/i,
  /hunyuan[-_]?image/i,
  /jimeng/i,
  /cogview/i,
  /playground[-_]?v/i,
  /kandinsky/i,
  /hidream/i,
  /kontext/i,
  /inpaint/i,
  /text[-_]?to[-_]?image|image[-_]?to[-_]?image/i,
  /(^|[/_-])(t2i|i2i|image)([/_-]|$)/i,
]

const AUDIO_PATTERNS = [
  /\btts\b|[-_]tts($|[-_])|tts[-_]?\d/i,
  /speech/i,
  /cosyvoice/i,
  /fish[-_]?speech/i,
  /eleven/i,
  /\bsuno\b|\budio\b/i,
  /kokoro/i,
  /chattts/i,
  /seed[-_]?audio/i,
  /(^|[/_-])audio([/_-]|$)/i,
]

export function classifyModelModality(modelId: string): ModelModality | 'other' {
  const id = modelId.trim()
  if (!id) return 'other'
  if (OTHER_PATTERNS.some((re) => re.test(id))) return 'other'
  if (VIDEO_PATTERNS.some((re) => re.test(id))) return 'video'
  if (IMAGE_PATTERNS.some((re) => re.test(id))) return 'image'
  if (AUDIO_PATTERNS.some((re) => re.test(id))) return 'audio'
  return 'text'
}

export function filterModelsByModality(
  models: string[],
  target: ModelModality,
): { matched: string[]; total: number } {
  const matched = models.filter((m) => classifyModelModality(m) === target)
  return { matched, total: models.length }
}
