import type { Edge } from '@xyflow/react'
import type { AgentWorkflowPlan, AssetItem } from '../../api/client'
import type { CanvloomNode } from '../canvas/store'

/**
 * Converts an AgentWorkflowPlan into React Flow nodes and edges (ready for Auto Layout).
 * If a reference image asset is attached, prepends a MediaInputNode wired into every imageGen shot.
 */
export function agentPlanToCanvasGraph(
  plan: AgentWorkflowPlan,
  refAsset?: AssetItem | null,
): { nodes: CanvloomNode[]; edges: Edge[] } {
  const ts = Date.now()
  const idMap = new Map<string, string>()
  const nodes: CanvloomNode[] = []
  const edges: Edge[] = []

  let refNodeId: string | null = null
  if (refAsset) {
    refNodeId = `agent-ref-${ts}`
    nodes.push({
      id: refNodeId,
      type: 'mediaInput',
      position: { x: 40, y: 80 },
      data: {
        label: refAsset.fileName,
        modality: 'mediaInput',
        assetId: refAsset.id,
        assetUrl: refAsset.url,
        fileName: refAsset.fileName,
        mimeType: refAsset.mimeType,
      },
    })
  }

  plan.nodes.forEach((n, idx) => {
    const newId = `agent-${n.id}-${ts}-${idx}`
    idMap.set(n.id, newId)
    const pos = { x: 100 + idx * 120, y: 100 + (idx % 3) * 140 }

    if (n.type === 'textGen') {
      nodes.push({
        id: newId,
        type: 'textGen',
        position: pos,
        data: {
          label: n.label,
          modality: 'text',
          model: '',
          systemPrompt: n.systemPrompt ?? '',
          prompt: n.prompt,
          temperatureEnabled: false,
          temperature: 0.7,
          output: '',
          status: 'idle',
        },
      })
    } else if (n.type === 'imageGen') {
      nodes.push({
        id: newId,
        type: 'imageGen',
        position: pos,
        data: {
          label: n.label,
          modality: 'image',
          model: '',
          prompt: n.prompt,
          size:
            n.aspectRatio === '9:16'
              ? '1024x1792'
              : n.aspectRatio === '1:1'
                ? '1024x1024'
                : '1792x1024',
          assetId: '',
          assetUrl: '',
          status: 'idle',
        },
      })
      if (refNodeId) {
        edges.push({
          id: `e-${refNodeId}-${newId}`,
          source: refNodeId,
          target: newId,
          animated: true,
        })
      }
    } else if (n.type === 'videoGen') {
      nodes.push({
        id: newId,
        type: 'videoGen',
        position: pos,
        data: {
          label: n.label,
          modality: 'video',
          model: '',
          prompt: n.prompt,
          aspectRatio: n.aspectRatio || '16:9',
          durationSec: n.durationSec || 5,
          resolution: '1080p',
          fps: 24,
          assetId: '',
          assetUrl: '',
          status: 'idle',
        },
      })
    } else {
      nodes.push({
        id: newId,
        type: 'audioGen',
        position: pos,
        data: {
          label: n.label,
          modality: 'audio',
          model: '',
          input: n.prompt,
          voice: n.voice || 'nova',
          responseFormat: 'mp3',
          assetId: '',
          assetUrl: '',
          status: 'idle',
        },
      })
    }
  })

  plan.edges.forEach((e, idx) => {
    const src = idMap.get(e.source)
    const dst = idMap.get(e.target)
    if (!src || !dst || src === dst) return
    edges.push({
      id: `e-agent-${idx}-${ts}`,
      source: src,
      target: dst,
      animated: true,
    })
  })

  return { nodes, edges }
}

/**
 * Generates a tailored, multi-shot AgentWorkflowPlan locally when no API key is configured yet.
 */
export function buildDemoAgentPlan(params: {
  goal: string
  language: 'zh' | 'en'
  shotCount: number
  includeVideo: boolean
  includeAudio: boolean
  aspectRatio: string
}): AgentWorkflowPlan {
  const isZh = params.language === 'zh'
  const topic = params.goal.trim().slice(0, 48) || (isZh ? '极简手冲咖啡宣传片' : 'Minimalist Pour-Over Coffee Promo')
  const count = Math.max(2, Math.min(4, params.shotCount))

  const shotTemplatesZh = [
    {
      label: '分镜 1 · 开场氛围建立',
      img: `【${topic}】清晨柔和斜射阳光洒在温润天然石台上，广角构图建立品牌高级氛围感，细腻光影与空气微尘，85mm 商业电影摄影质感`,
      vid: `缓慢推近镜头，晨光微粒在画面中自然流动，浅景深呼吸感，24fps 电影级运镜`,
    },
    {
      label: '分镜 2 · 主体细节特写',
      img: `【${topic}】居中微距特写主体核心材质与纹理，冷暖轮廓光勾勒精致边缘，柔和莫兰迪背景留白，超清广告级质感`,
      vid: `镜头微微环绕主体 30 度，高光沿表面缓缓滑过，丝滑慢动作呈现细节`,
    },
    {
      label: '分镜 3 · 动态交互瞬间',
      img: `【${topic}】捕捉富有张力的使用瞬间与动态光影层次，三分法构图，温暖黄金时刻色调，自然真实生活感`,
      vid: `平滑跟随主体动作，背景虚化柔和过渡，自然光斑轻微闪烁，高级商业片节奏`,
    },
    {
      label: '分镜 4 · 品牌定格收尾',
      img: `【${topic}】极简留白英雄定格画面，干净棚拍柔光，底部与上方预留标题与 Logo 排版空间，极具记忆点的收尾海报`,
      vid: `镜头缓慢拉远定格，光线渐亮收束，稳重克制的品牌落版收尾`,
    },
  ]

  const shotTemplatesEn = [
    {
      label: 'Shot 1 · Establishing Atmosphere',
      img: `[${topic}] Warm morning sunlight streaming across a natural travertine surface, wide establishing composition, refined shadows and subtle dust motes, 85mm commercial film look`,
      vid: `Slow dolly push-in as soft morning light glides across the scene, gentle shallow depth-of-field breathing, 24fps`,
    },
    {
      label: 'Shot 2 · Hero Macro Detail',
      img: `[${topic}] Centered macro close-up highlighting refined surface texture and craftsmanship, clean rim lighting, soft minimal backdrop, commercial studio clarity`,
      vid: `Gentle 30-degree orbital camera move as specular highlights travel smoothly across the surface in crisp slow motion`,
    },
    {
      label: 'Shot 3 · Dynamic Lifestyle Moment',
      img: `[${topic}] Expressive in-use hero moment framed with rule-of-thirds composition, warm golden-hour color grading, authentic tactile realism`,
      vid: `Smooth tracking shot following the motion with creamy bokeh transitions and subtle natural lens flare`,
    },
    {
      label: 'Shot 4 · Brand Packshot Finale',
      img: `[${topic}] Clean minimalist hero packshot with balanced negative space for headline and logo typography, soft editorial studio lighting`,
      vid: `Slow pull-back to a poised static hero frame with gentle light swell for a memorable closing beat`,
    },
  ]

  const templates = isZh ? shotTemplatesZh : shotTemplatesEn
  const nodes: AgentWorkflowPlan['nodes'] = [
    {
      id: 'script',
      type: 'textGen',
      label: isZh ? '创意总纲与分镜脚本' : 'Creative Brief & Script',
      prompt: isZh
        ? `请围绕「${topic}」撰写一份 ${count} 个分镜的短视频脚本总纲，明确核心卖点、视觉色调与旁白节奏。`
        : `Write a concise ${count}-shot commercial storyboard brief for "${topic}", defining the visual palette, hook, and narration pacing.`,
    },
  ]
  const edges: AgentWorkflowPlan['edges'] = []

  for (let i = 0; i < count; i++) {
    const tpl = templates[i % templates.length]
    const imgId = `shot${i + 1}_img`
    nodes.push({
      id: imgId,
      type: 'imageGen',
      label: tpl.label,
      prompt: tpl.img,
      aspectRatio: params.aspectRatio,
    })
    edges.push({ source: 'script', target: imgId })

    if (params.includeVideo) {
      const vidId = `shot${i + 1}_vid`
      nodes.push({
        id: vidId,
        type: 'videoGen',
        label: isZh ? `视频 ${i + 1} · 动态运镜` : `Video ${i + 1} · Motion`,
        prompt: tpl.vid,
        aspectRatio: params.aspectRatio,
        durationSec: 5,
      })
      edges.push({ source: imgId, target: vidId })
    }
  }

  if (params.includeAudio) {
    nodes.push({
      id: 'voiceover',
      type: 'audioGen',
      label: isZh ? '全片旁白配音' : 'Master Voiceover',
      prompt: isZh
        ? `当第一缕晨光落下，${topic} 用克制而细腻的质感，让每一次驻足都成为值得回味的瞬间。`
        : `When the first morning light arrives, ${topic} brings quiet craft and unforgettable presence to every single frame.`,
      voice: 'nova',
    })
    edges.push({ source: 'script', target: 'voiceover' })
  }

  return {
    title: topic,
    summary: isZh
      ? `已为你自动拆解「${topic}」：包含 1 个总纲脚本、${count} 个分镜生图${params.includeVideo ? `、${count} 个首帧视频` : ''}${params.includeAudio ? '、1 个旁白配音' : ''}（免 Key 演示方案）。`
      : `Decomposed "${topic}" into 1 brief, ${count} storyboard images${params.includeVideo ? `, ${count} first-frame videos` : ''}${params.includeAudio ? ', and 1 voiceover' : ''} (Zero-Key Demo Plan).`,
    styleGuide: isZh
      ? '统一暖调清晨自然光 + 85mm 商业电影浅景深 + 克制高级留白构图'
      : 'Cohesive warm morning daylight + 85mm commercial shallow DOF + refined editorial framing',
    nodes,
    edges,
    model: 'demo-agent',
  }
}
