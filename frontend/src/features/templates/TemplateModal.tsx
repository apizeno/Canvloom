import type { Edge } from '@xyflow/react'
import { BookOpen, Film, GitCompare, Sparkles, X } from 'lucide-react'
import { useI18nStore, useT } from '../../i18n'
import type { CanvloomNode } from '../canvas/store'

interface WorkflowTemplate {
  id: string
  icon: typeof Film
  titleZh: string
  titleEn: string
  descZh: string
  descEn: string
  tags: string[]
  build: (lang: 'zh' | 'en') => { nodes: CanvloomNode[]; edges: Edge[] }
}

const TEMPLATES: WorkflowTemplate[] = [
  {
    id: 'short-film-pipeline',
    icon: Film,
    titleZh: 'AI 漫剧 / 短视频分镜流水线',
    titleEn: 'AI Short Film & Storyboard Pipeline',
    descZh: '从一句话创意自动生成剧本 → 画面分镜描述 → 并行生成分镜图与旁白配音 → 下游视频生成。',
    descEn: 'Idea → Script → Visual storyboard prompt → Parallel Image + Voiceover → Video generation.',
    tags: ['Text', 'Image', 'Audio', 'Video'],
    build: (lang) => {
      const ts = Date.now()
      const nScript = `tpl-script-${ts}`
      const nVisual = `tpl-visual-${ts}`
      const nImg = `tpl-img-${ts}`
      const nAud = `tpl-aud-${ts}`
      const nVid = `tpl-vid-${ts}`
      const nodes: CanvloomNode[] = [
        {
          id: nScript,
          type: 'textGen',
          position: { x: 60, y: 120 },
          data: {
            label: lang === 'zh' ? '1. 剧本构思' : '1. Story Script',
            modality: 'text',
            model: '',
            systemPrompt:
              lang === 'zh'
                ? '你是专业短视频编剧，用3句紧凑旁白写出一个有画面感的故事片段。'
                : 'You are a short-film writer. Write a vivid 3-sentence narration script.',
            prompt: '',
            temperatureEnabled: false,
            temperature: 0.7,
            output: '',
            status: 'idle',
          },
        },
        {
          id: nVisual,
          type: 'textGen',
          position: { x: 420, y: 60 },
          data: {
            label: lang === 'zh' ? '2. 画面导演提示词' : '2. Visual Director Prompt',
            modality: 'text',
            model: '',
            systemPrompt:
              lang === 'zh'
                ? '根据上游剧本，输出一段适合生图与视频模型的电影级画面提示词（含景别、运镜、光影）。'
                : 'Turn the upstream script into one cinematic visual prompt (shot size, camera move, lighting).',
            prompt: '{{upstream}}',
            temperatureEnabled: false,
            temperature: 0.7,
            output: '',
            status: 'idle',
          },
        },
        {
          id: nImg,
          type: 'imageGen',
          position: { x: 780, y: 40 },
          data: {
            label: lang === 'zh' ? '3. 分镜关键帧' : '3. Keyframe Image',
            modality: 'image',
            model: '',
            prompt: '{{upstream}}',
            size: '',
            assetId: '',
            assetUrl: '',
            status: 'idle',
          },
        },
        {
          id: nAud,
          type: 'audioGen',
          position: { x: 420, y: 240 },
          data: {
            label: lang === 'zh' ? '3. 旁白配音' : '3. Narration Audio',
            modality: 'audio',
            model: '',
            input: '{{upstream}}',
            voice: 'alloy',
            responseFormat: 'mp3',
            assetId: '',
            assetUrl: '',
            status: 'idle',
          },
        },
        {
          id: nVid,
          type: 'videoGen',
          position: { x: 780, y: 260 },
          data: {
            label: lang === 'zh' ? '4. 分镜视频' : '4. Scene Video',
            modality: 'video',
            model: '',
            prompt: '{{upstream}}',
            aspectRatio: '16:9',
            durationSec: 5,
            resolution: '1080p',
            fps: 24,
            assetId: '',
            assetUrl: '',
            status: 'idle',
          },
        },
      ]
      const edges: Edge[] = [
        { id: `e-${nScript}-${nVisual}`, source: nScript, target: nVisual, animated: true },
        { id: `e-${nScript}-${nAud}`, source: nScript, target: nAud, animated: true },
        { id: `e-${nVisual}-${nImg}`, source: nVisual, target: nImg, animated: true },
        { id: `e-${nVisual}-${nVid}`, source: nVisual, target: nVid, animated: true },
      ]
      return { nodes, edges }
    },
  },
  {
    id: 'multi-model-arena',
    icon: GitCompare,
    titleZh: '多模型效果对比画布',
    titleEn: 'Multi-Model Side-by-Side Comparison',
    descZh: '同一个原始创意节点并联输出到 3 个不同模型的文本节点，一键并行运行对比文风与质量。',
    descEn: 'Fan out one seed prompt to 3 parallel text nodes to compare different providers or models.',
    tags: ['Text', 'Parallel DAG'],
    build: (lang) => {
      const ts = Date.now()
      const nSeed = `tpl-seed-${ts}`
      const nA = `tpl-m1-${ts}`
      const nB = `tpl-m2-${ts}`
      const nC = `tpl-m3-${ts}`
      const nodes: CanvloomNode[] = [
        {
          id: nSeed,
          type: 'textGen',
          position: { x: 60, y: 160 },
          data: {
            label: lang === 'zh' ? '原始需求拆解' : 'Prompt Seed',
            modality: 'text',
            model: '',
            systemPrompt: '',
            prompt: '',
            temperatureEnabled: false,
            temperature: 0.7,
            output: '',
            status: 'idle',
          },
        },
        ...[
          { id: nA, label: lang === 'zh' ? '方案 A（OpenAI）' : 'Model A (OpenAI)', y: 40 },
          { id: nB, label: lang === 'zh' ? '方案 B（Claude）' : 'Model B (Claude)', y: 180 },
          { id: nC, label: lang === 'zh' ? '方案 C（Gemini）' : 'Model C (Gemini)', y: 320 },
        ].map(
          (item): CanvloomNode => ({
            id: item.id,
            type: 'textGen',
            position: { x: 440, y: item.y },
            data: {
              label: item.label,
              modality: 'text',
              model: '',
              systemPrompt: '',
              prompt: '{{upstream}}',
              temperatureEnabled: false,
              temperature: 0.7,
              output: '',
              status: 'idle',
            },
          }),
        ),
      ]
      const edges: Edge[] = [
        { id: `e-${nSeed}-${nA}`, source: nSeed, target: nA, animated: true },
        { id: `e-${nSeed}-${nB}`, source: nSeed, target: nB, animated: true },
        { id: `e-${nSeed}-${nC}`, source: nSeed, target: nC, animated: true },
      ]
      return { nodes, edges }
    },
  },
  {
    id: 'social-media-kit',
    icon: Sparkles,
    titleZh: '自媒体图文 + 口播配音流',
    titleEn: 'Social Post + Cover + Voiceover',
    descZh: '输入主题生成爆款文案，自动并行生成封面配图和口播音频，适合小红书/公众号/播客创作。',
    descEn: 'Generate social copy and automatically fan out to cover art + voiceover audio in parallel.',
    tags: ['Text', 'Image', 'Audio'],
    build: (lang) => {
      const ts = Date.now()
      const nCopy = `tpl-copy-${ts}`
      const nCover = `tpl-cover-${ts}`
      const nVoice = `tpl-voice-${ts}`
      const nodes: CanvloomNode[] = [
        {
          id: nCopy,
          type: 'textGen',
          position: { x: 60, y: 140 },
          data: {
            label: lang === 'zh' ? '自媒体文案' : 'Social Copy',
            modality: 'text',
            model: '',
            systemPrompt:
              lang === 'zh'
                ? '你是自媒体内容策划，写一段简洁有感染力的口播文案。'
                : 'Write a crisp, engaging short-form voiceover script.',
            prompt: '',
            temperatureEnabled: false,
            temperature: 0.7,
            output: '',
            status: 'idle',
          },
        },
        {
          id: nCover,
          type: 'imageGen',
          position: { x: 440, y: 60 },
          data: {
            label: lang === 'zh' ? '封面配图' : 'Cover Image',
            modality: 'image',
            model: '',
            prompt: '{{upstream}}',
            size: '1024x1024',
            assetId: '',
            assetUrl: '',
            status: 'idle',
          },
        },
        {
          id: nVoice,
          type: 'audioGen',
          position: { x: 440, y: 260 },
          data: {
            label: lang === 'zh' ? '口播配音' : 'Voiceover',
            modality: 'audio',
            model: '',
            input: '{{upstream}}',
            voice: 'nova',
            responseFormat: 'mp3',
            assetId: '',
            assetUrl: '',
            status: 'idle',
          },
        },
      ]
      const edges: Edge[] = [
        { id: `e-${nCopy}-${nCover}`, source: nCopy, target: nCover, animated: true },
        { id: `e-${nCopy}-${nVoice}`, source: nCopy, target: nVoice, animated: true },
      ]
      return { nodes, edges }
    },
  },
]

interface TemplateModalProps {
  open: boolean
  onSelect: (nodes: CanvloomNode[], edges: Edge[]) => void
  onClose: () => void
}

export function TemplateModal({ open, onSelect, onClose }: TemplateModalProps) {
  const t = useT()
  const locale = useI18nStore((s) => s.locale)

  if (!open) return null

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4 backdrop-blur-sm"
      style={{ backgroundColor: 'var(--cv-overlay)' }}
    >
      <div className="flex max-h-[85vh] w-full max-w-2xl flex-col overflow-hidden rounded-xl border border-[var(--cv-border)] bg-[var(--cv-surface)] shadow-2xl">
        <div className="flex items-center justify-between border-b border-[var(--cv-border)] px-5 py-3.5">
          <div className="flex items-center gap-2">
            <BookOpen className="h-4 w-4 text-[var(--cv-accent)]" />
            <div>
              <h2 className="text-sm font-semibold text-[var(--cv-text)]">
                {t('templates.title')}
              </h2>
              <p className="text-[11px] text-[var(--cv-text-muted)]">
                {t('templates.subtitle')}
              </p>
            </div>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded p-1 text-[var(--cv-text-muted)] hover:bg-[var(--cv-hover)] hover:text-[var(--cv-text)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="flex-1 space-y-3 overflow-y-auto p-5">
          {TEMPLATES.map((tpl) => {
            const Icon = tpl.icon
            return (
              <div
                key={tpl.id}
                className="flex items-start justify-between gap-4 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-4 transition hover:border-[var(--cv-text-muted)]"
              >
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2">
                    <Icon className="h-4 w-4 shrink-0 text-[var(--cv-accent)]" />
                    <h3 className="text-xs font-semibold text-[var(--cv-text)]">
                      {locale === 'zh' ? tpl.titleZh : tpl.titleEn}
                    </h3>
                  </div>
                  <p className="mt-1.5 text-xs leading-relaxed text-[var(--cv-text-muted)]">
                    {locale === 'zh' ? tpl.descZh : tpl.descEn}
                  </p>
                  <div className="mt-2.5 flex flex-wrap gap-1.5">
                    {tpl.tags.map((tag) => (
                      <span
                        key={tag}
                        className="rounded bg-[var(--cv-hover)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--cv-text-secondary)]"
                      >
                        {tag}
                      </span>
                    ))}
                  </div>
                </div>

                <button
                  type="button"
                  onClick={() => {
                    const built = tpl.build(locale)
                    onSelect(built.nodes, built.edges)
                    onClose()
                  }}
                  className="shrink-0 rounded-md bg-[var(--cv-accent)] px-3 py-1.5 text-xs font-semibold text-[var(--cv-accent-fg)] transition hover:bg-[var(--cv-accent-hover)]"
                >
                  {t('templates.apply')}
                </button>
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}
