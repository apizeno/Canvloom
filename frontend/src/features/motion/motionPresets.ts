export type MotionCategory = 'all' | 'brand' | 'knowledge' | 'vfx' | 'story'

export type MotionAspectRatio =
  | '16:9'
  | '9:16'
  | '1:1'
  | '4:3'
  | '3:4'
  | '21:9'
  | '2:3'

export const MOTION_ASPECT_RATIOS: {
  value: MotionAspectRatio
  resolution: string
  stageClass: string
  boxClass: string
}[] = [
  { value: '21:9', resolution: '2560×1080', stageClass: 'w-full max-w-[920px] aspect-[21/9]', boxClass: 'h-2 w-4.5 rounded-[2px]' },
  { value: '16:9', resolution: '1920×1080', stageClass: 'w-full max-w-[880px] aspect-video', boxClass: 'h-2.5 w-4 rounded-[2px]' },
  { value: '4:3', resolution: '1440×1080', stageClass: 'h-full max-h-[520px] aspect-[4/3]', boxClass: 'h-3 w-4 rounded-[2px]' },
  { value: '1:1', resolution: '1080×1080', stageClass: 'h-full max-h-[500px] aspect-square', boxClass: 'h-3.5 w-3.5 rounded-[2px]' },
  { value: '3:4', resolution: '1080×1440', stageClass: 'h-full max-h-[540px] aspect-[3/4]', boxClass: 'h-4 w-3 rounded-[2px]' },
  { value: '9:16', resolution: '1080×1920', stageClass: 'h-full max-h-[540px] aspect-[9/16]', boxClass: 'h-4 w-2.5 rounded-[2px]' },
  { value: '2:3', resolution: '1080×1620', stageClass: 'h-full max-h-[540px] aspect-[2/3]', boxClass: 'h-4 w-2.5 rounded-[2px]' },
]

export const MOTION_DURATION_PRESETS = [3, 5, 8, 10, 15, 30, 60] as const

export interface MotionPreset {
  id: string
  category: Exclude<MotionCategory, 'all'>
  nameZh: string
  nameEn: string
  descZh: string
  descEn: string
  promptZh: string
  promptEn: string
  accent: string
  bgPreview: string
  thumbnailUrl?: string
  tagsZh?: string[]
  tagsEn?: string[]
  source?: 'bundled_m8' | 'user_provided_html'
  isFrozenHistoricalExample?: boolean
  badgeZh?: string
  badgeEn?: string
  defaultDuration: number
  defaultRatio: MotionAspectRatio
}

export const MOTION_PRESETS: MotionPreset[] = [
  {
    id: 'style-canvloom-product-workflow',
    category: 'brand',
    nameZh: 'Canvloom 产品工作流',
    nameEn: 'Canvloom Product Workflow',
    descZh: '漂浮卡片聚成创作画布，演示从一句需求到短片成片的完整工作流',
    descEn: 'Floating cards assemble into a live canvas workflow from idea to final video',
    promptZh: '用工作流节点画布动效展示我的产品如何从一句需求自动拆解、生成画面与配音并合成最终短片',
    promptEn: 'Showcase how my product turns a single prompt into storyboard nodes, voiceover, and a final video on an interactive canvas',
    accent: '#8ea2ff',
    bgPreview: 'linear-gradient(135deg, #0d1020 0%, #1a1f3a 55%, #4355e8 100%)',
    thumbnailUrl: '/motion/examples/thumbnails/canvloom-motion-studio-concept.png',
    tagsZh: ['产品展示', '工作流演示'],
    tagsEn: ['Product', 'Workflow'],
    source: 'user_provided_html',
    isFrozenHistoricalExample: false,
    defaultDuration: 33,
    defaultRatio: '16:9',
  },
  {
    id: 'card-product-show',
    category: 'brand',
    nameZh: '卡片动效产品秀',
    nameEn: 'Card UI Product Show',
    descZh: '玻璃拟态 UI 卡片、标注气泡与物理弹簧推进',
    descEn: 'Glassmorphism UI cards, floating callouts & spring physics',
    promptZh: '把我的 App 核心卖点做成一组极简高级的动态卡片产品秀，带指标标注和弹性进场',
    promptEn: 'Turn my product features into a sleek glassmorphic UI card showcase with spring animations',
    accent: '#3b82f6',
    bgPreview: 'linear-gradient(135deg, #e0ecff 0%, #f5f7fb 50%, #dbeafe 100%)',
    badgeZh: '热门',
    badgeEn: 'Hot',
    defaultDuration: 8,
    defaultRatio: '16:9',
  },
  {
    id: 'ink-knowledge',
    category: 'knowledge',
    nameZh: '墨印知识科普',
    nameEn: 'Editorial Ink Explainer',
    descZh: '高对比东方排印、印章缩放与动力学字幕节拍',
    descEn: 'High-contrast editorial typography, ink seal & kinetic beats',
    promptZh: '用极简纸墨风格做一段高质感知识科普开场，强调节奏感与大字排印',
    promptEn: 'Create a crisp editorial ink-and-paper knowledge explainer with kinetic typography',
    accent: '#18181b',
    bgPreview: 'linear-gradient(180deg, #18181b 0%, #18181b 48%, #ecebe6 48%, #e5e4de 100%)',
    defaultDuration: 8,
    defaultRatio: '16:9',
  },
  {
    id: 'black-gold-corp',
    category: 'brand',
    nameZh: '黑金企业宣传片',
    nameEn: 'Obsidian Gold Keynote',
    descZh: '暗黑流金扫光、电影感宽屏字幕与核心数据跳动',
    descEn: 'Obsidian liquid-gold sweep, widescreen titles & animated KPIs',
    promptZh: '为品牌打造一段黑金电影感宣传片，展示年度增长数据与核心愿景',
    promptEn: 'Create an obsidian-and-gold cinematic keynote opener with animated growth KPIs',
    accent: '#f59e0b',
    bgPreview: 'linear-gradient(135deg, #0b0b0d 0%, #1c1608 55%, #3b2a08 100%)',
    defaultDuration: 8,
    defaultRatio: '16:9',
  },
  {
    id: '3d-product-explainer',
    category: 'vfx',
    nameZh: '3D 产品原理拆解',
    nameEn: '3D Exploded Hardware',
    descZh: '等距 3D 硬件爆炸分层视图、发光引线与镜头微倾',
    descEn: 'Isometric 3D exploded hardware layers, glowing callouts & camera orbit',
    promptZh: '用 3D 分层爆炸动画讲清智能硬件内部光学镜头、核心芯片与电池架构原理',
    promptEn: 'Explain our smart hardware architecture with an isometric 3D exploded layer animation',
    accent: '#10b981',
    bgPreview: 'linear-gradient(135deg, #071318 0%, #0d262b 60%, #064e3b 100%)',
    badgeZh: '3D',
    badgeEn: '3D',
    defaultDuration: 8,
    defaultRatio: '16:9',
  },
  {
    id: 'logo-sweep-intro',
    category: 'vfx',
    nameZh: 'Logo 扫光片头',
    nameEn: 'Logo Specular Sweep',
    descZh: '上传 Logo 自动做斜向流光掠过、光环汇聚与微弹定格',
    descEn: 'Diagonal specular light sweep, orbital rings & spring settle for your Logo',
    promptZh: '用我上传的 Logo 做一段极简电影感片头，斜向扫光掠过边缘，标志从暗处浮现',
    promptEn: 'Create a minimalist dark Logo reveal with diagonal specular sweep and orbital light',
    accent: '#6366f1',
    bgPreview: 'linear-gradient(135deg, #09090b 0%, #1e1b4b 60%, #09090b 100%)',
    badgeZh: '推荐',
    badgeEn: 'New',
    defaultDuration: 5,
    defaultRatio: '16:9',
  },
  {
    id: 'minimal-brand',
    category: 'story',
    nameZh: '极简品牌叙事',
    nameEn: 'Swiss Minimal Narrative',
    descZh: 'Apple Keynote 式大留白、几何形变转场与节奏卡片',
    descEn: 'Apple Keynote whitespace, geometric morphing & rhythmic typography',
    promptZh: '把品牌故事画成极简几何叙事动画，用色块变形与大字标题讲清理念',
    promptEn: 'Tell our brand story with Swiss-grid minimalism and smooth geometric morph transitions',
    accent: '#ef4444',
    bgPreview: 'linear-gradient(180deg, #ef4444 0%, #f97316 52%, #1d4ed8 52%, #1e3a8a 100%)',
    defaultDuration: 8,
    defaultRatio: '16:9',
  },
  {
    id: 'pixel-explainer',
    category: 'knowledge',
    nameZh: '像素动画讲解',
    nameEn: 'Retro Pixel Explainer',
    descZh: '复古像素 RPG 对话框、动态血条与像素粒子科普',
    descEn: 'Retro pixel RPG HUD, typewriter dialog & pixel particle effects',
    promptZh: '做一条像素风科普短片，用游戏面板与对话字幕介绍有趣知识点',
    promptEn: 'Build a retro pixel-art knowledge video with RPG HUD cards and typewriter subtitles',
    accent: '#a855f7',
    bgPreview: 'linear-gradient(135deg, #1e1b4b 0%, #4c1d95 55%, #be185d 100%)',
    defaultDuration: 8,
    defaultRatio: '16:9',
  },
  {
    id: 'app-feature-demo',
    category: 'story',
    nameZh: 'App 交互功能演示',
    nameEn: 'App Interactive Walkthrough',
    descZh: '仿真窗口框架、动态光标点击反馈与流畅通知弹出',
    descEn: 'Realistic app frame, animated cursor clicks & smooth toast reveals',
    promptZh: '把产品工作流做成一段丝滑的 App 界面交互演示，包含鼠标点击与成功反馈',
    promptEn: 'Animate a realistic app walkthrough with smooth cursor movement, clicks and toast feedback',
    accent: '#06b6d4',
    bgPreview: 'linear-gradient(135deg, #0f172a 0%, #164e63 55%, #0f172a 100%)',
    defaultDuration: 8,
    defaultRatio: '16:9',
  },
]

export interface MotionBuildOptions {
  presetId: string
  title: string
  subtitle: string
  accent: string
  durationSec: number
  logoUrl?: string | null
  gsapUrl?: string
}

function escapeHtml(raw: string): string {
  return raw
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

/**
 * Generates a self-contained, deterministic GSAP 3 HTML5 motion document.
 * Exposes `window.__canvloomMotion = { fps: 60, durationSec, seek(t) }`
 * and syncs playback with the parent MotionPlayer via postMessage.
 */
export function buildDemoMotionHtml(opts: MotionBuildOptions): string {
  const title = escapeHtml(opts.title.trim() || 'Canvloom Motion')
  const subtitle = escapeHtml(
    opts.subtitle.trim() || 'Programmatic Motion Graphics · 60fps Deterministic Engine',
  )
  const accent = /^#[0-9a-fA-F]{3,8}$/.test(opts.accent) ? opts.accent : '#10b981'
  const dur = Math.max(3, Math.min(360, opts.durationSec || 8))
  const gsapSrc = opts.gsapUrl || `${window.location.origin}/motion/gsap.min.js`
  const logoHtml = opts.logoUrl
    ? `<img src="${escapeHtml(opts.logoUrl)}" alt="Logo" class="user-logo" />`
    : `<svg class="user-logo" viewBox="0 0 64 64" fill="none"><rect width="64" height="64" rx="16" fill="${accent}" fill-opacity="0.16" stroke="${accent}" stroke-width="2.5"/><path d="M18 33L32 21L46 33L32 45L18 33Z" stroke="${accent}" stroke-width="3" stroke-linejoin="round"/><circle cx="32" cy="33" r="4.5" fill="${accent}"/></svg>`

  let sceneStyles = ''
  let sceneMarkup = ''
  let sceneScript = ''

  switch (opts.presetId) {
    case 'ink-knowledge': {
      sceneStyles = `
        body { background: #141416; color: #f4f4f0; }
        .stage { position: relative; width: 100%; height: 100%; overflow: hidden; display: flex; flex-direction: column; }
        .top-half { flex: 1; background: #141416; display: flex; align-items: flex-end; justify-content: center; padding-bottom: 24px; position: relative; }
        .bot-half { flex: 1; background: #eceae2; color: #141416; display: flex; flex-direction: column; align-items: center; justify-content: flex-start; padding-top: 28px; position: relative; }
        .rule { position: absolute; left: 0; right: 0; top: 50%; height: 2px; background: ${accent}; transform: scaleX(0); z-index: 5; }
        .seal { width: 52px; height: 52px; border: 2.5px solid #c82333; color: #c82333; border-radius: 6px; display: flex; align-items: center; justify-content: center; font-weight: 900; font-size: 20px; letter-spacing: 2px; position: absolute; right: 9%; top: 16%; opacity: 0; transform: scale(2.2) rotate(-14deg); }
        .big-title { font-size: clamp(32px, 6vw, 68px); font-weight: 900; letter-spacing: 0.08em; line-height: 1.1; text-align: center; padding: 0 8%; opacity: 0; transform: translateY(36px); }
        .sub-copy { font-size: clamp(14px, 2vw, 22px); font-weight: 500; color: #44403c; max-width: 72%; text-align: center; line-height: 1.6; opacity: 0; transform: translateY(20px); }
        .pill-row { display: flex; gap: 12px; margin-top: 22px; }
        .k-pill { padding: 6px 14px; border: 1.5px solid #141416; border-radius: 999px; font-size: 12px; font-weight: 700; letter-spacing: 0.05em; opacity: 0; transform: translateY(14px); }
      `
      sceneMarkup = `
        <div class="stage">
          <div class="rule"></div>
          <div class="top-half">
            <div class="seal">印记</div>
            <div class="big-title">${title}</div>
          </div>
          <div class="bot-half">
            <div class="sub-copy">${subtitle}</div>
            <div class="pill-row">
              <span class="k-pill">01 · 核心原理</span>
              <span class="k-pill">02 · 视觉拆解</span>
              <span class="k-pill">03 · 深度洞察</span>
            </div>
          </div>
        </div>
      `
      sceneScript = `
        tl.to('.rule', { scaleX: 1, duration: 0.9, ease: 'expo.inOut' }, 0.1)
          .to('.big-title', { opacity: 1, y: 0, duration: 1.0, ease: 'power4.out' }, 0.5)
          .to('.seal', { opacity: 1, scale: 1, rotate: -6, duration: 0.65, ease: 'back.out(2.2)' }, 1.2)
          .to('.sub-copy', { opacity: 1, y: 0, duration: 0.9, ease: 'power3.out' }, 1.6)
          .to('.k-pill', { opacity: 1, y: 0, duration: 0.6, stagger: 0.22, ease: 'back.out(1.6)' }, 2.4)
          .to('.big-title', { letterSpacing: '0.16em', duration: 2.2, ease: 'sine.inOut' }, 3.8)
          .to('.stage', { opacity: 0.95, duration: 1 }, ${dur - 1});
      `
      break
    }
    case 'black-gold-corp': {
      sceneStyles = `
        body { background: #070709; color: #fef3c7; }
        .stage { position: relative; width: 100%; height: 100%; overflow: hidden; display: flex; flex-direction: column; align-items: center; justify-content: center; background: radial-gradient(circle at 50% 45%, #2a1d06 0%, #070709 68%); }
        .bar-top, .bar-bot { position: absolute; left: 0; right: 0; height: 9%; background: #000; z-index: 10; }
        .bar-top { top: 0; } .bar-bot { bottom: 0; }
        .sweep { position: absolute; inset: -40%; background: linear-gradient(115deg, transparent 42%, rgba(251,191,36,0.22) 50%, transparent 58%); transform: translateX(-80%); pointer-events: none; }
        .eyebrow { font-size: 12px; letter-spacing: 0.42em; text-transform: uppercase; color: #fbbf24; opacity: 0; transform: translateY(12px); }
        .hero { margin-top: 12px; font-size: clamp(30px, 5.4vw, 62px); font-weight: 800; text-align: center; max-width: 82%; background: linear-gradient(135deg, #fffbeb 0%, #fbbf24 52%, #b45309 100%); -webkit-background-clip: text; color: transparent; opacity: 0; transform: scale(0.92); }
        .sub { margin-top: 14px; font-size: clamp(13px, 1.8vw, 19px); color: #d6d3d1; max-width: 68%; text-align: center; opacity: 0; }
        .kpi-row { display: grid; grid-template-columns: repeat(3, minmax(110px, 160px)); gap: 18px; margin-top: 30px; }
        .kpi { border: 1px solid rgba(251,191,36,0.28); background: rgba(251,191,36,0.06); border-radius: 14px; padding: 14px 16px; text-align: center; opacity: 0; transform: translateY(24px); backdrop-filter: blur(8px); }
        .kpi-val { font-size: clamp(22px, 3vw, 34px); font-weight: 800; color: #fbbf24; font-variant-numeric: tabular-nums; }
        .kpi-lbl { font-size: 11px; color: #a8a29e; margin-top: 4px; letter-spacing: 0.08em; }
      `
      sceneMarkup = `
        <div class="stage">
          <div class="bar-top"></div><div class="bar-bot"></div>
          <div class="sweep"></div>
          <div class="eyebrow">ANNUAL KEYNOTE · CANVLOOM MOTION</div>
          <div class="hero">${title}</div>
          <div class="sub">${subtitle}</div>
          <div class="kpi-row">
            <div class="kpi"><div class="kpi-val" id="k1">0%</div><div class="kpi-lbl">增长率</div></div>
            <div class="kpi"><div class="kpi-val" id="k2">0x</div><div class="kpi-lbl">效率提升</div></div>
            <div class="kpi"><div class="kpi-val" id="k3">0ms</div><div class="kpi-lbl">极速响应</div></div>
          </div>
        </div>
      `
      sceneScript = `
        const c1 = { v: 0 }, c2 = { v: 0 }, c3 = { v: 0 };
        tl.to('.eyebrow', { opacity: 1, y: 0, duration: 0.8, ease: 'power3.out' }, 0.2)
          .to('.hero', { opacity: 1, scale: 1, duration: 1.1, ease: 'expo.out' }, 0.5)
          .to('.sweep', { x: '85%', duration: 1.8, ease: 'power2.inOut' }, 0.7)
          .to('.sub', { opacity: 1, duration: 0.8 }, 1.2)
          .to('.kpi', { opacity: 1, y: 0, duration: 0.75, stagger: 0.18, ease: 'back.out(1.6)' }, 1.7)
          .to(c1, { v: 340, duration: 1.6, ease: 'power2.out', onUpdate: () => { document.getElementById('k1').textContent = Math.round(c1.v) + '%'; } }, 2.0)
          .to(c2, { v: 12, duration: 1.6, ease: 'power2.out', onUpdate: () => { document.getElementById('k2').textContent = c2.v.toFixed(1) + 'x'; } }, 2.1)
          .to(c3, { v: 42, duration: 1.6, ease: 'power2.out', onUpdate: () => { document.getElementById('k3').textContent = Math.round(c3.v) + 'ms'; } }, 2.2)
          .to('.sweep', { x: '-80%', duration: 0.01 }, 4.2)
          .to('.sweep', { x: '85%', duration: 1.8, ease: 'power2.inOut' }, 4.5);
      `
      break
    }
    case '3d-product-explainer': {
      sceneStyles = `
        body { background: #061014; color: #ecfeff; }
        .stage { position: relative; width: 100%; height: 100%; overflow: hidden; display: flex; align-items: center; justify-content: space-between; padding: 6% 8%; background: radial-gradient(circle at 68% 50%, rgba(16,185,129,0.22), transparent 55%), #061014; }
        .grid-bg { position: absolute; inset: 0; background-image: linear-gradient(rgba(255,255,255,0.04) 1px, transparent 1px), linear-gradient(90deg, rgba(255,255,255,0.04) 1px, transparent 1px); background-size: 36px 36px; pointer-events: none; }
        .left { width: 44%; z-index: 2; }
        .tag { display: inline-block; padding: 4px 10px; border-radius: 999px; border: 1px solid ${accent}; color: ${accent}; font-size: 11px; font-weight: 700; letter-spacing: 0.12em; opacity: 0; }
        .title { margin-top: 14px; font-size: clamp(24px, 3.8vw, 44px); font-weight: 800; line-height: 1.15; opacity: 0; transform: translateX(-24px); }
        .desc { margin-top: 12px; font-size: 14px; color: #94a3b8; line-height: 1.6; opacity: 0; }
        .right { width: 52%; height: 100%; display: flex; align-items: center; justify-content: center; perspective: 1000px; z-index: 2; }
        .stack { position: relative; width: 220px; height: 220px; transform-style: preserve-3d; transform: rotateX(58deg) rotateZ(-36deg); }
        .layer { position: absolute; inset: 0; border-radius: 26px; display: flex; align-items: center; justify-content: center; font-size: 12px; font-weight: 700; letter-spacing: 0.08em; box-shadow: 0 20px 50px rgba(0,0,0,0.55); border: 1.5px solid rgba(255,255,255,0.22); }
        .l1 { background: linear-gradient(135deg, rgba(255,255,255,0.22), rgba(255,255,255,0.05)); backdrop-filter: blur(10px); color: #fff; }
        .l2 { background: linear-gradient(135deg, ${accent}cc, #0f766ecc); color: #022c22; }
        .l3 { background: linear-gradient(135deg, #1e293b, #0f172a); color: #38bdf8; border-color: rgba(56,189,248,0.45); }
        .l4 { background: linear-gradient(135deg, #09090b, #27272a); color: #a1a1aa; }
      `
      sceneMarkup = `
        <div class="stage">
          <div class="grid-bg"></div>
          <div class="left">
            <span class="tag">3D ARCHITECTURE</span>
            <div class="title">${title}</div>
            <div class="desc">${subtitle}</div>
          </div>
          <div class="right">
            <div class="stack">
              <div class="layer l4">UNIBODY SHELL</div>
              <div class="layer l3">BATTERY CELL</div>
              <div class="layer l2">NEURAL CORE</div>
              <div class="layer l1">OPTICAL GLASS</div>
            </div>
          </div>
        </div>
      `
      sceneScript = `
        tl.to('.tag', { opacity: 1, duration: 0.6 }, 0.15)
          .to('.title', { opacity: 1, x: 0, duration: 0.9, ease: 'power3.out' }, 0.35)
          .to('.desc', { opacity: 1, duration: 0.8 }, 0.8)
          .to('.l1', { z: 96, duration: 1.2, ease: 'back.out(1.4)' }, 1.0)
          .to('.l2', { z: 34, duration: 1.2, ease: 'back.out(1.4)' }, 1.15)
          .to('.l3', { z: -28, duration: 1.2, ease: 'back.out(1.4)' }, 1.3)
          .to('.l4', { z: -88, duration: 1.2, ease: 'back.out(1.4)' }, 1.45)
          .to('.stack', { rotateZ: 12, rotateX: 52, duration: 3.4, ease: 'sine.inOut' }, 2.2)
          .to(['.l1','.l2','.l3','.l4'], { z: 0, duration: 1.1, ease: 'expo.inOut' }, ${Math.max(4.5, dur - 1.8)});
      `
      break
    }
    case 'logo-sweep-intro': {
      sceneStyles = `
        body { background: #050507; color: #fff; }
        .stage { position: relative; width: 100%; height: 100%; overflow: hidden; display: flex; flex-direction: column; align-items: center; justify-content: center; background: radial-gradient(circle at 50% 48%, ${accent}2e 0%, #050507 62%); }
        .ring { position: absolute; width: 240px; height: 240px; border-radius: 50%; border: 1px solid ${accent}55; transform: scale(0.3); opacity: 0; }
        .ring2 { width: 340px; height: 340px; border-style: dashed; border-color: ${accent}33; }
        .logo-wrap { position: relative; width: 108px; height: 108px; border-radius: 26px; overflow: hidden; display: flex; align-items: center; justify-content: center; background: rgba(255,255,255,0.04); border: 1px solid rgba(255,255,255,0.14); box-shadow: 0 0 60px ${accent}44; opacity: 0; transform: scale(0.65); }
        .user-logo { width: 76px; height: 76px; object-fit: contain; border-radius: 14px; }
        .glint { position: absolute; inset: -40%; background: linear-gradient(120deg, transparent 40%, rgba(255,255,255,0.75) 50%, transparent 60%); transform: translateX(-110%); }
        .title { margin-top: 26px; font-size: clamp(26px, 4.4vw, 50px); font-weight: 800; letter-spacing: 0.14em; opacity: 0; transform: translateY(18px); }
        .sub { margin-top: 10px; font-size: 14px; color: #a1a1aa; letter-spacing: 0.08em; opacity: 0; }
      `
      sceneMarkup = `
        <div class="stage">
          <div class="ring ring1"></div>
          <div class="ring ring2"></div>
          <div class="logo-wrap">${logoHtml}<div class="glint"></div></div>
          <div class="title">${title}</div>
          <div class="sub">${subtitle}</div>
        </div>
      `
      sceneScript = `
        tl.to('.ring1', { scale: 1, opacity: 1, duration: 1.2, ease: 'expo.out' }, 0.1)
          .to('.ring2', { scale: 1, opacity: 0.8, rotate: 90, duration: 2.2, ease: 'power2.out' }, 0.2)
          .to('.logo-wrap', { opacity: 1, scale: 1, duration: 1.0, ease: 'back.out(1.8)' }, 0.45)
          .to('.glint', { x: '120%', duration: 1.1, ease: 'power2.inOut' }, 1.2)
          .to('.title', { opacity: 1, y: 0, duration: 0.9, ease: 'power3.out' }, 1.5)
          .to('.sub', { opacity: 1, duration: 0.8 }, 2.1)
          .to('.ring2', { rotate: 180, duration: ${Math.max(1.5, dur - 2.4)}, ease: 'none' }, 2.4);
      `
      break
    }
    case 'pixel-explainer': {
      sceneStyles = `
        body { background: #171230; color: #fef08a; font-family: ui-monospace, 'Cascadia Mono', monospace; }
        .stage { position: relative; width: 100%; height: 100%; overflow: hidden; display: flex; flex-direction: column; align-items: center; justify-content: center; padding: 6%; background: repeating-linear-gradient(0deg, rgba(255,255,255,0.03) 0 2px, transparent 2px 6px), linear-gradient(180deg, #1e1b4b 0%, #3b0764 60%, #171230 100%); }
        .hud { width: min(640px, 90%); border: 4px solid #facc15; background: rgba(15,23,42,0.92); box-shadow: 8px 8px 0 #000; padding: 22px 26px; opacity: 0; transform: scale(0.85); }
        .hud-top { display: flex; align-items: center; justify-content: space-between; font-size: 12px; color: #38bdf8; margin-bottom: 14px; }
        .hp-bar { width: 140px; height: 12px; border: 2px solid #fff; padding: 1px; }
        .hp-fill { width: 0%; height: 100%; background: #4ade80; }
        .p-title { font-size: clamp(22px, 3.8vw, 38px); font-weight: 900; color: #fef08a; text-shadow: 3px 3px 0 #7e22ce; }
        .p-sub { margin-top: 12px; font-size: 14px; color: #e2e8f0; line-height: 1.65; }
        .badge-row { display: flex; gap: 10px; margin-top: 18px; }
        .p-badge { border: 2px solid #f472b6; background: #831843; color: #fbcfe8; padding: 4px 10px; font-size: 11px; font-weight: 700; opacity: 0; transform: translateY(10px); }
      `
      sceneMarkup = `
        <div class="stage">
          <div class="hud">
            <div class="hud-top"><span>LV.99 · PIXEL STUDIO</span><div class="hp-bar"><div class="hp-fill"></div></div></div>
            <div class="p-title">${title}</div>
            <div class="p-sub">${subtitle}</div>
            <div class="badge-row">
              <span class="p-badge">★ KNOWLEDGE +100</span>
              <span class="p-badge">⚡ 60FPS PIXEL</span>
              <span class="p-badge">▶ PRESS PLAY</span>
            </div>
          </div>
        </div>
      `
      sceneScript = `
        tl.to('.hud', { opacity: 1, scale: 1, duration: 0.7, ease: 'back.out(1.9)' }, 0.2)
          .to('.hp-fill', { width: '100%', duration: 1.4, ease: 'steps(10)' }, 0.8)
          .to('.p-badge', { opacity: 1, y: 0, duration: 0.45, stagger: 0.25, ease: 'steps(4)' }, 1.8)
          .to('.hud', { y: -6, duration: 1.2, yoyo: true, repeat: 2, ease: 'sine.inOut' }, 2.6);
      `
      break
    }
    case 'minimal-brand': {
      sceneStyles = `
        body { background: #f8fafc; color: #0f172a; }
        .stage { position: relative; width: 100%; height: 100%; overflow: hidden; display: flex; flex-direction: column; align-items: center; justify-content: center; }
        .sky { position: absolute; inset: 0 0 46% 0; background: #ef4444; transform: translateY(-100%); }
        .sea { position: absolute; inset: 54% 0 0 0; background: #1d4ed8; transform: translateY(100%); }
        .sun { position: absolute; width: 150px; height: 150px; border-radius: 50%; background: #fde047; top: 54%; left: 50%; transform: translate(-50%, 60%); }
        .card { position: relative; z-index: 5; background: rgba(255,255,255,0.92); backdrop-filter: blur(12px); padding: 26px 38px; border-radius: 24px; text-align: center; box-shadow: 0 24px 60px rgba(15,23,42,0.22); opacity: 0; transform: scale(0.88); max-width: 78%; }
        .title { font-size: clamp(26px, 4.2vw, 48px); font-weight: 900; color: #0f172a; letter-spacing: -0.02em; }
        .sub { margin-top: 8px; font-size: 14px; color: #475569; }
      `
      sceneMarkup = `
        <div class="stage">
          <div class="sky"></div><div class="sun"></div><div class="sea"></div>
          <div class="card"><div class="title">${title}</div><div class="sub">${subtitle}</div></div>
        </div>
      `
      sceneScript = `
        tl.to('.sky', { y: '0%', duration: 0.9, ease: 'expo.out' }, 0.1)
          .to('.sea', { y: '0%', duration: 0.9, ease: 'expo.out' }, 0.2)
          .to('.sun', { y: '-55%', duration: 1.4, ease: 'back.out(1.4)' }, 0.7)
          .to('.card', { opacity: 1, scale: 1, duration: 0.9, ease: 'back.out(1.6)' }, 1.6)
          .to('.sun', { scale: 1.18, duration: 2.4, ease: 'sine.inOut' }, 2.6);
      `
      break
    }
    case 'app-feature-demo': {
      sceneStyles = `
        body { background: #0b1120; color: #f8fafc; }
        .stage { position: relative; width: 100%; height: 100%; overflow: hidden; display: flex; align-items: center; justify-content: center; background: radial-gradient(circle at 25% 20%, ${accent}33, transparent 50%), #0b1120; }
        .win { width: min(640px, 86%); border-radius: 18px; border: 1px solid rgba(255,255,255,0.14); background: rgba(15,23,42,0.88); box-shadow: 0 32px 80px rgba(0,0,0,0.6); overflow: hidden; opacity: 0; transform: translateY(32px) scale(0.95); }
        .win-bar { display: flex; align-items: center; gap: 7px; padding: 12px 16px; border-bottom: 1px solid rgba(255,255,255,0.08); }
        .dot { width: 10px; height: 10px; border-radius: 50%; }
        .win-body { padding: 24px 28px; position: relative; }
        .w-title { font-size: clamp(20px, 3vw, 30px); font-weight: 800; }
        .w-sub { margin-top: 6px; font-size: 13px; color: #94a3b8; }
        .btn-row { display: flex; gap: 10px; margin-top: 18px; }
        .cta { padding: 9px 18px; border-radius: 10px; background: ${accent}; color: #042f2e; font-weight: 700; font-size: 13px; }
        .toast { position: absolute; right: 20px; bottom: 20px; padding: 10px 14px; border-radius: 10px; background: #10b981; color: #022c22; font-size: 12px; font-weight: 700; opacity: 0; transform: translateY(16px); }
        .cursor { position: absolute; left: 72%; top: 78%; width: 18px; height: 18px; border-radius: 50% 50% 50% 2px; background: #fff; box-shadow: 0 4px 14px rgba(0,0,0,0.45); transform: rotate(-45deg); opacity: 0; }
      `
      sceneMarkup = `
        <div class="stage">
          <div class="win">
            <div class="win-bar">
              <span class="dot" style="background:#ef4444"></span>
              <span class="dot" style="background:#f59e0b"></span>
              <span class="dot" style="background:#10b981"></span>
            </div>
            <div class="win-body">
              <div class="w-title">${title}</div>
              <div class="w-sub">${subtitle}</div>
              <div class="btn-row"><div class="cta">一键生成工作流 →</div></div>
              <div class="toast">✓ 已渲染 60fps 高清动效</div>
              <div class="cursor"></div>
            </div>
          </div>
        </div>
      `
      sceneScript = `
        tl.to('.win', { opacity: 1, y: 0, scale: 1, duration: 0.9, ease: 'expo.out' }, 0.2)
          .to('.cursor', { opacity: 1, duration: 0.3 }, 1.1)
          .to('.cursor', { left: '22%', top: '72%', duration: 1.0, ease: 'power3.inOut' }, 1.3)
          .to('.cta', { scale: 0.92, duration: 0.14, yoyo: true, repeat: 1 }, 2.35)
          .to('.toast', { opacity: 1, y: 0, duration: 0.55, ease: 'back.out(1.8)' }, 2.65);
      `
      break
    }
    default: {
      // card-product-show (default flagship)
      sceneStyles = `
        body { background: #eef2ff; color: #0f172a; }
        .stage { position: relative; width: 100%; height: 100%; overflow: hidden; display: flex; flex-direction: column; align-items: center; justify-content: center; background: radial-gradient(circle at 20% 20%, ${accent}24, transparent 48%), radial-gradient(circle at 80% 80%, #818cf828, transparent 50%), #f1f5f9; }
        .main-card { position: relative; width: min(460px, 78%); padding: 28px 30px; border-radius: 26px; background: rgba(255,255,255,0.82); border: 1.5px solid rgba(255,255,255,0.95); box-shadow: 0 28px 70px rgba(15,23,42,0.14); backdrop-filter: blur(14px); text-align: center; opacity: 0; transform: translateY(36px) scale(0.9); }
        .logo-slot { width: 54px; height: 54px; margin: 0 auto 14px; display: flex; align-items: center; justify-content: center; }
        .user-logo { width: 52px; height: 52px; object-fit: contain; border-radius: 12px; }
        .c-title { font-size: clamp(22px, 3.4vw, 36px); font-weight: 900; letter-spacing: -0.02em; color: #0f172a; }
        .c-sub { margin-top: 8px; font-size: 13px; color: #475569; line-height: 1.55; }
        .chip { position: absolute; padding: 7px 14px; border-radius: 999px; background: #fff; border: 1px solid rgba(15,23,42,0.08); box-shadow: 0 10px 25px rgba(15,23,42,0.09); font-size: 12px; font-weight: 700; color: #1e293b; opacity: 0; transform: scale(0.7); }
        .ch1 { top: 14%; left: 10%; }
        .ch2 { top: 18%; right: 9%; color: ${accent}; }
        .ch3 { bottom: 15%; left: 12%; }
        .ch4 { bottom: 16%; right: 11%; }
      `
      sceneMarkup = `
        <div class="stage">
          <div class="chip ch1">✦ 60fps 物理缓动</div>
          <div class="chip ch2">⚡ 矢量高清无乱码</div>
          <div class="chip ch3">◎ 随时改字换色</div>
          <div class="chip ch4">▶ 一键导出 MP4</div>
          <div class="main-card">
            <div class="logo-slot">${logoHtml}</div>
            <div class="c-title">${title}</div>
            <div class="c-sub">${subtitle}</div>
          </div>
        </div>
      `
      sceneScript = `
        tl.to('.main-card', { opacity: 1, y: 0, scale: 1, duration: 1.0, ease: 'back.out(1.6)' }, 0.25)
          .to('.chip', { opacity: 1, scale: 1, duration: 0.65, stagger: 0.18, ease: 'back.out(2)' }, 1.1)
          .to('.ch1', { y: -8, duration: 2.0, yoyo: true, repeat: 2, ease: 'sine.inOut' }, 2.1)
          .to('.ch2', { y: 8, duration: 2.2, yoyo: true, repeat: 2, ease: 'sine.inOut' }, 2.2)
          .to('.main-card', { scale: 1.03, duration: 2.4, yoyo: true, repeat: 1, ease: 'sine.inOut' }, 2.4);
      `
      break
    }
  }

  return `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width,initial-scale=1" />
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  html, body { width: 100%; height: 100%; overflow: hidden; font-family: "Plus Jakarta Sans", "PingFang SC", "Microsoft YaHei UI", sans-serif; -webkit-font-smoothing: antialiased; }
  ${sceneStyles}
</style>
<script src="${gsapSrc}"></script>
<script src="${typeof window !== 'undefined' ? window.location.origin : ''}/motion/canvloom-runtime.js"></script>
</head>
<body>
${sceneMarkup}
<script>
  (function () {
    const DURATION = ${dur};
    const tl = gsap.timeline({ paused: true });
    ${sceneScript}
    if (tl.duration() < DURATION) {
      tl.to({}, { duration: DURATION - tl.duration() });
    }
    let playing = true;
    let lastTs = performance.now();
    let currentTime = 0;

    function renderAt(t) {
      currentTime = Math.max(0, Math.min(DURATION, t));
      tl.time(currentTime, false);
    }

    function tick(now) {
      const dt = (now - lastTs) / 1000;
      lastTs = now;
      if (playing) {
        currentTime += dt;
        if (currentTime >= DURATION) currentTime = 0;
        tl.time(currentTime, false);
        try {
          window.parent.postMessage({ type: 'canvloom-time', timeSec: currentTime, durationSec: DURATION, playing }, '*');
        } catch {}
      }
      requestAnimationFrame(tick);
    }

    window.__canvloomMotion = {
      fps: 60,
      durationSec: DURATION,
      seek(t) { playing = false; renderAt(t); },
      play() { playing = true; lastTs = performance.now(); },
      pause() { playing = false; }
    };

    window.addEventListener('message', (e) => {
      const d = e.data || {};
      if (d.type === 'canvloom-seek' && typeof d.timeSec === 'number') {
        playing = false;
        renderAt(d.timeSec);
        window.parent.postMessage({ type: 'canvloom-time', timeSec: currentTime, durationSec: DURATION, playing }, '*');
      } else if (d.type === 'canvloom-play') {
        playing = Boolean(d.playing);
        lastTs = performance.now();
        window.parent.postMessage({ type: 'canvloom-time', timeSec: currentTime, durationSec: DURATION, playing }, '*');
      }
    });

    renderAt(0);
    requestAnimationFrame(tick);
  })();
</script>
</body>
</html>`
}
