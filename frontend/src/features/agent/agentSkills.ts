export type AgentSkillAction =
  | 'single_image'
  | 'batch_image'
  | 'single_video'
  | 'vision_text'
  | 'workflow_plan'

export interface AgentSkill {
  id: string
  nameZh: string
  nameEn: string
  descZh: string
  descEn: string
  action: AgentSkillAction
  official?: boolean
  promptPrefixZh: string
  promptPrefixEn: string
  defaultShots?: number
  includeVideo?: boolean
  includeAudio?: boolean
}

export const BUILTIN_AGENT_SKILLS: AgentSkill[] = [
  {
    id: 'poster-design',
    nameZh: '海报设计',
    nameEn: 'Poster Design',
    descZh: '单张高质感商业海报与主图设计，自动补全构图与光影并在对话内直接出图',
    descEn: 'Commercial poster & hero visual with refined lighting, generated directly in chat',
    action: 'single_image',
    official: true,
    promptPrefixZh: '商业级海报视觉设计，干净高级构图，预留标题排版空间，细腻光影层次，',
    promptPrefixEn: 'Commercial editorial poster design, balanced copy space, studio lighting depth, ',
  },
  {
    id: 'ecommerce-set',
    nameZh: '电商套图',
    nameEn: 'E-Commerce Set',
    descZh: '根据商品卖点一次生成 4 张风格统一的商品详情图，方便直接挑图',
    descEn: 'Generate a cohesive 4-image product detail set in one shot for instant comparison',
    action: 'batch_image',
    official: true,
    promptPrefixZh: '高级感电商商品详情图，85mm 商业产品摄影，自然柔和棚拍光影，超清材质质感，',
    promptPrefixEn: 'High-end e-commerce product photography, 85mm prime lens, soft commercial lighting, ',
  },
  {
    id: 'storyboard-shots',
    nameZh: '创作分镜',
    nameEn: 'Storyboard Director',
    descZh: '专业级虚拟导演与提示词工程，将创意拆解为多镜头分镜工作流',
    descEn: 'Virtual film director decomposing ideas into a multi-shot storyboard workflow',
    action: 'workflow_plan',
    official: true,
    promptPrefixZh: '',
    promptPrefixEn: '',
    defaultShots: 3,
    includeVideo: true,
    includeAudio: false,
  },
  {
    id: 'marketing-video',
    nameZh: '一站式营销视频创作',
    nameEn: 'Marketing Video Suite',
    descZh: '根据商品信息或广告 Brief，快速生成分镜图 + 首帧视频 + 旁白全套流程',
    descEn: 'Turn a product brief into storyboard images, motion videos, and voiceover',
    action: 'workflow_plan',
    official: true,
    promptPrefixZh: '',
    promptPrefixEn: '',
    defaultShots: 3,
    includeVideo: true,
    includeAudio: true,
  },
  {
    id: 'narrative-short',
    nameZh: '剧情短片',
    nameEn: 'Narrative Short Film',
    descZh: '标准短片工作流，涵盖开场氛围、冲突推进、情绪高潮到收尾定格',
    descEn: 'Structured 4-beat short film workflow from opening atmosphere to closing frame',
    action: 'workflow_plan',
    official: true,
    promptPrefixZh: '',
    promptPrefixEn: '',
    defaultShots: 4,
    includeVideo: true,
    includeAudio: true,
  },
  {
    id: 'visual-breakdown',
    nameZh: '视频/画面反解',
    nameEn: 'Visual Breakdown',
    descZh: '拆解参考图的镜头语言、光影色调与材质细节，反推可直接复用的专业提示词',
    descEn: 'Analyze reference visuals for camera language, lighting & reusable prompts',
    action: 'vision_text',
    official: true,
    promptPrefixZh: '请专业拆解以下需求或参考图的镜头语言、构图比例、光影色调与核心材质，并输出可直接用于 AI 生图/生视频的提示词：',
    promptPrefixEn: 'Break down the camera language, framing, lighting, and textures, and output a production-ready AI prompt for: ',
  },
]

const CUSTOM_SKILLS_KEY = 'canvloom.agent.customSkills'

export function loadCustomSkills(): AgentSkill[] {
  if (typeof window === 'undefined') return []
  try {
    const raw = window.localStorage.getItem(CUSTOM_SKILLS_KEY)
    if (raw) return JSON.parse(raw) as AgentSkill[]
  } catch {
    // ignore
  }
  return []
}

export function saveCustomSkills(skills: AgentSkill[]): void {
  try {
    window.localStorage.setItem(CUSTOM_SKILLS_KEY, JSON.stringify(skills))
  } catch {
    // ignore
  }
}

/**
 * Infers whether a free-form Agent prompt is a multi-shot workflow or a direct single-shot creation.
 */
export function inferAgentAction(
  prompt: string,
  selectedSkill: AgentSkill | null,
  preferredTarget: 'image' | 'video',
): AgentSkillAction {
  if (selectedSkill) return selectedSkill.action
  const lower = prompt.toLowerCase()
  const workflowKeywords = [
    '分镜',
    '短片',
    '工作流',
    '宣传片',
    '带货视频',
    '故事板',
    '套图',
    'storyboard',
    'workflow',
    'short film',
    'multi-shot',
    'campaign',
  ]
  if (workflowKeywords.some((k) => lower.includes(k))) {
    return 'workflow_plan'
  }
  const videoKeywords = ['视频', '动态', '运镜', '动画', 'video', 'animate', 'motion']
  if (videoKeywords.some((k) => lower.includes(k))) {
    return 'single_video'
  }
  const textKeywords = ['反推', '反解', '分析', '脚本', '文案', 'analyze', 'breakdown', 'script']
  if (textKeywords.some((k) => lower.includes(k))) {
    return 'vision_text'
  }
  return preferredTarget === 'video' ? 'single_video' : 'single_image'
}
