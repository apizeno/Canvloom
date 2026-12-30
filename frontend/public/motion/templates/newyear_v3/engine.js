/* Canvloom Modular New Year Template Engine (v3.1.0-reference-rebuild)
 * 8 modular shots (S01_code_rain_intro .. S08_greeting_lockup) + 7 reusable effect modules.
 * 100% deterministic seeded PRNG (zero Math.random), optical glow sprite bank, causal ObjectGraph,
 * 13+ editable fields, Local Patch + Undo, replay/audio/exportConfigJson hooks,
 * 16:9 & 9:16 responsive camera rig, Strict CSP + sandbox="allow-scripts".
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });
  T7.shots = T7.shots || {};
  T7.effects = T7.effects || {};

  function mulberry32(seed) {
    let a = (seed >>> 0) || 20270101;
    return function () {
      a |= 0;
      a = (a + 0x6d2b79f5) | 0;
      let t = Math.imul(a ^ (a >>> 15), 1 | a);
      t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }

  const clamp = (v, lo, hi) => Math.max(lo, Math.min(hi, v));
  const lerp = (a, b, t) => a + (b - a) * t;
  const smoothstep = (e0, e1, x) => {
    const t = clamp((x - e0) / Math.max(1e-6, e1 - e0), 0, 1);
    return t * t * (3 - 2 * t);
  };
  const easeOutCubic = (t) => 1 - Math.pow(1 - clamp(t, 0, 1), 3);
  const easeInCubic = (t) => Math.pow(clamp(t, 0, 1), 3);
  const easeInOutQuint = (t) => {
    t = clamp(t, 0, 1);
    return t < 0.5 ? 16 * t * t * t * t * t : 1 - Math.pow(-2 * t + 2, 5) / 2;
  };

  T7.math = { mulberry32, clamp, lerp, smoothstep, easeOutCubic, easeInCubic, easeInOutQuint };

  function hexToRgba(hex, alpha) {
    const h = String(hex || '#d83d91').replace('#', '').trim();
    const full = h.length === 3 ? h.split('').map((c) => c + c).join('') : h;
    if (!/^[0-9a-fA-F]{6}$/.test(full)) return `rgba(216,61,145,${alpha})`;
    const r = parseInt(full.slice(0, 2), 16);
    const g = parseInt(full.slice(2, 4), 16);
    const b = parseInt(full.slice(4, 6), 16);
    return `rgba(${r},${g},${b},${alpha})`;
  }

  function createGlowSprite(coreHex, midRgba, outerRgba, size) {
    const c = document.createElement('canvas');
    c.width = size;
    c.height = size;
    const g = c.getContext('2d');
    const half = size / 2;
    const grad = g.createRadialGradient(half, half, 0, half, half, half);
    grad.addColorStop(0.0, '#ffffff');
    grad.addColorStop(0.14, coreHex);
    grad.addColorStop(0.42, midRgba);
    grad.addColorStop(0.75, outerRgba);
    grad.addColorStop(1.0, 'rgba(0,0,0,0)');
    g.fillStyle = grad;
    g.fillRect(0, 0, size, size);
    return c;
  }

  function createFlareSprite(hex, w, h) {
    const c = document.createElement('canvas');
    c.width = w;
    c.height = h;
    const g = c.getContext('2d');
    const grad = g.createRadialGradient(w / 2, h / 2, 0, w / 2, h / 2, w / 2);
    grad.addColorStop(0, '#ffffff');
    grad.addColorStop(0.18, hex);
    grad.addColorStop(1, 'rgba(0,0,0,0)');
    g.save();
    g.translate(w / 2, h / 2);
    g.scale(1, h / w);
    g.translate(-w / 2, -h / 2);
    g.fillStyle = grad;
    g.fillRect(0, 0, w, w);
    g.restore();
    return c;
  }

  function buildSpriteBank(rainColor, textColor) {
    return {
      white: createGlowSprite('#ffffff', 'rgba(226,232,240,0.55)', 'rgba(148,163,184,0.08)', 64),
      cyan: createGlowSprite('#e0f2fe', 'rgba(56,189,248,0.62)', 'rgba(14,165,233,0.10)', 64),
      sky: createGlowSprite('#bae6fd', 'rgba(99,102,241,0.58)', 'rgba(59,130,246,0.10)', 64),
      gold: createGlowSprite('#fef9c3', 'rgba(251,191,36,0.68)', 'rgba(245,158,11,0.12)', 64),
      amber: createGlowSprite('#ffedd5', 'rgba(249,115,22,0.62)', 'rgba(234,88,12,0.10)', 64),
      rose: createGlowSprite('#ffe4e6', 'rgba(244,63,94,0.62)', 'rgba(225,29,72,0.10)', 64),
      violet: createGlowSprite('#f3e8ff', 'rgba(192,132,252,0.62)', 'rgba(147,51,234,0.10)', 64),
      emerald: createGlowSprite('#d1fae5', 'rgba(52,211,153,0.62)', 'rgba(16,185,129,0.10)', 64),
      rainGlow: createGlowSprite('#ffffff', hexToRgba(rainColor || '#d83d91', 0.65), hexToRgba(rainColor || '#d83d91', 0.12), 64),
      textGlow: createGlowSprite('#ffffff', hexToRgba(textColor || '#f8d8a5', 0.70), hexToRgba(textColor || '#f8d8a5', 0.12), 64),
      flareCyan: createFlareSprite('rgba(56,189,248,0.85)', 256, 36),
      flareGold: createFlareSprite('rgba(253,224,71,0.9)', 256, 40),
    };
  }

  const AUDIO_TIMELINE = [
    { t: 0.0, cue: 'ambient_bed_start' },
    { t: 2.0, cue: 'star_drop_whoosh' },
    { t: 3.15, cue: 'ripple_impact_chime' },
    { t: 3.8, cue: 'keywords_chime_in' },
    { t: 6.4, cue: 'countdown_prep' },
    { t: 7.0, cue: 'countdown_3' },
    { t: 7.8, cue: 'countdown_2' },
    { t: 8.6, cue: 'countdown_1' },
    { t: 9.0, cue: 'launch_riser_start' },
    { t: 11.8, cue: 'firework_wave_1' },
    { t: 13.05, cue: 'firework_wave_2' },
    { t: 14.35, cue: 'firework_grand_climax' },
    { t: 15.2, cue: 'year_coalesce_bloom' },
    { t: 17.4, cue: 'blessing_coda_chime' },
  ];

  function resolveAudioCue(t) {
    let active = AUDIO_TIMELINE[0].cue;
    for (let i = 0; i < AUDIO_TIMELINE.length; i++) {
      if (t >= AUDIO_TIMELINE[i].t) active = AUDIO_TIMELINE[i].cue;
    }
    return active;
  }

  function resolveActiveShot(t) {
    if (t < 2.2) return 'S01_code_rain_intro';
    if (t < 4.0) return 'S02_star_or_particle_drop';
    if (t < 6.4) return 'S03_keyword_reveal';
    if (t < 9.2) return 'S04_countdown';
    if (t < 11.8) return 'S05_particle_launch';
    if (t < 15.4) return 'S06_fireworks_burst';
    if (t < 17.6) return 'S07_year_particle_formation';
    return 'S08_greeting_lockup';
  }

  T7.createInstance = function (canvas, initialConfig) {
    const ctx = canvas.getContext('2d');
    const DURATION = 20.0;

    let config = Object.assign(
      {
        width: canvas.width || 960,
        height: canvas.height || 540,
        seed: 20270101,
        palette: 'midnight_cyber',
        themeMode: 'dark',
        year: '2027',
        greeting: '新年快乐',
        greetings: ['新年快乐', '岁岁安康', '事事顺意'],
        dateText: '2027.01.01',
        subtitle: '',
        title: '2026 年度数字记忆',
        rainColor: '#d83d91',
        textColor: '#f8d8a5',
        codeCharset: '01λ∑✦2027>{}[]#*',
        fireworkColors: ['gold', 'cyan', 'rose', 'violet', 'amber'],
        countdownBeatSec: 0.8,
        countdownEnabled: true,
        particleTextEnabled: true,
        particleDensity: 1.0,
        particleSpeed: 1.0,
        visualIntensity: 1.0,
        keywords: ['米兰冬奥会', '春晚机器人', 'AI 智能体', '美加墨世界杯', '名古屋亚运会', '你我在线', '记忆打包'],
        logoUrl: '',
      },
      initialConfig || {},
    );

    let sprites = buildSpriteBank(config.rainColor, config.textColor);
    let logoImg = document.getElementById('cv-governed-logo');
    let audioMuted = false;

    function loadLogo(url) {
      if (!url) {
        logoImg = document.getElementById('cv-governed-logo');
        return;
      }
      const im = new Image();
      im.onload = () => { logoImg = im; };
      im.src = url;
    }
    if (config.logoUrl) loadLogo(config.logoUrl);

    let state = null;
    function rebuildState() {
      sprites = buildSpriteBank(config.rainColor, config.textColor);
      const W = config.width;
      const H = config.height;
      const isPortrait = H > W;
      const rand = mulberry32(Number(config.seed) || 20270101);
      const charset = String(config.codeCharset || '01λ∑✦2027').split('');

      // 1. Background starfield (3 depth layers)
      const stars = Array.from({ length: 220 }, () => ({
        x: rand() * W,
        y: rand() * H,
        z: 0.35 + rand() * 1.65,
        sz: 0.7 + rand() * 1.7,
        tw: rand() * Math.PI * 2,
        sp: rand() > 0.7 ? 'textGlow' : (rand() > 0.45 ? 'cyan' : 'rainGlow'),
      }));

      // 2. Bottom horizon bokeh shimmer (inspired by 星雨迎新)
      const horizonBokeh = Array.from({ length: 42 }, () => ({
        x: rand() * W,
        y: H * (0.78 + rand() * 0.20),
        sz: 2.5 + rand() * 5.5,
        drift: (rand() - 0.5) * 14,
        phase: rand() * Math.PI * 2,
        alpha: 0.35 + rand() * 0.65,
      }));

      // 3. Shared Code Rain Columns (S01 -> S02 ripple -> S04 countdown -> S05 launch)
      const colCount = isPortrait ? 56 : 80;
      const codeColumns = Array.from({ length: colCount }, (_, i) => {
        const depth = i % 3;
        const x = ((i + 0.5) / colCount) * W + (rand() - 0.5) * 14;
        const speed = (depth === 0 ? 58 : depth === 1 ? 118 : 196) * (0.8 + rand() * 0.45);
        const len = depth === 0 ? 8 : depth === 1 ? 13 : 17;
        const chars = Array.from({ length: len }, () => charset[Math.floor(rand() * charset.length)]);
        const tintHex = i % 4 === 0 ? (config.textColor || '#f8d8a5') : (config.rainColor || '#d83d91');
        return {
          id: i,
          depth,
          x,
          y0: -rand() * H,
          speed,
          len,
          chars,
          tintHex,
          fontSize: Math.round((depth === 0 ? 11 : depth === 1 ? 14 : 18) * (Math.min(W, H) / 540)),
          brightness: depth === 0 ? 0.38 : depth === 1 ? 0.70 : 0.98,
          launchDelay: rand() * 0.92,
          launchArcX: (rand() - 0.5) * (isPortrait ? 130 : 240),
          launchApexY: H * (0.14 + rand() * 0.34),
          spriteKey: i % 5 === 0 ? 'gold' : (i % 3 === 0 ? 'rainGlow' : 'cyan'),
        };
      });

      // 4. 7 Annual Keywords with distinct Z-depths & entry vectors (S03 -> S04)
      const kwList = (Array.isArray(config.keywords) && config.keywords.length > 0
        ? config.keywords
        : ['米兰冬奥会', '春晚机器人', 'AI 智能体', '美加墨世界杯', '名古屋亚运会', '你我在线', '记忆打包']
      ).slice(0, 7);

      const kwAnchors = isPortrait
        ? [
            [0.32, 0.24, 0.92], [0.68, 0.32, 1.06], [0.34, 0.41, 1.15],
            [0.64, 0.50, 0.96], [0.35, 0.59, 1.10], [0.66, 0.68, 0.98], [0.50, 0.77, 1.18],
          ]
        : [
            [0.22, 0.28, 0.94], [0.76, 0.26, 1.05], [0.49, 0.40, 1.18],
            [0.24, 0.63, 1.02], [0.75, 0.61, 0.96], [0.40, 0.75, 1.08], [0.62, 0.73, 1.12],
          ];

      const keywords = kwList.map((text, idx) => {
        const anc = kwAnchors[idx % kwAnchors.length];
        return {
          idx,
          text,
          tx: W * anc[0],
          ty: H * anc[1],
          depthScale: anc[2],
          enterTime: 3.8 + idx * 0.32,
          fromDx: (idx % 2 === 0 ? -1 : 1) * (105 + rand() * 75),
          fromDy: (idx % 3 === 0 ? -60 : 50),
          color: idx % 3 === 0 ? (config.textColor || '#f8d8a5') : (idx % 2 === 0 ? '#e0f2fe' : '#f5d0fe'),
        };
      });

      // 5. 3-Wave Far/Mid/Near Causal Fireworks (S06_fireworks_burst: 11.8s - 15.6s)
      const fwCols = Array.isArray(config.fireworkColors) && config.fireworkColors.length >= 3
        ? config.fireworkColors
        : ['gold', 'cyan', 'rose', 'violet', 'amber'];

      const burstDefs = isPortrait
        ? [
            // Wave 1 Far (11.8s)
            { t0: 11.80, cx: W * 0.50, cy: H * 0.30, depth: 0, type: 'crown', col: fwCols[0], sec: fwCols[1], r: W * 0.34, count: 96 },
            { t0: 12.18, cx: W * 0.25, cy: H * 0.44, depth: 0, type: 'ring', col: fwCols[1], sec: 'white', r: W * 0.22, count: 64 },
            // Wave 2 Mid (13.05s)
            { t0: 13.05, cx: W * 0.72, cy: H * 0.26, depth: 1, type: 'radial', col: fwCols[2], sec: fwCols[0], r: W * 0.36, count: 108 },
            { t0: 13.38, cx: W * 0.30, cy: H * 0.22, depth: 1, type: 'comet', col: fwCols[3], sec: fwCols[1], r: W * 0.30, count: 72 },
            { t0: 13.72, cx: W * 0.52, cy: H * 0.46, depth: 1, type: 'ring', col: fwCols[4], sec: 'white', r: W * 0.24, count: 64 },
            // Wave 3 Near Grand Climax (14.35s)
            { t0: 14.35, cx: W * 0.50, cy: H * 0.32, depth: 2, type: 'crown', col: fwCols[0], sec: fwCols[2], r: W * 0.46, count: 152 },
            { t0: 14.52, cx: W * 0.24, cy: H * 0.25, depth: 2, type: 'ring', col: fwCols[1], sec: 'white', r: W * 0.30, count: 82 },
            { t0: 14.64, cx: W * 0.76, cy: H * 0.38, depth: 2, type: 'comet', col: fwCols[2], sec: fwCols[0], r: W * 0.32, count: 86 },
          ]
        : [
            // Wave 1 Far (11.8s)
            { t0: 11.80, cx: W * 0.50, cy: H * 0.36, depth: 0, type: 'crown', col: fwCols[0], sec: fwCols[1], r: H * 0.38, count: 104 },
            { t0: 12.18, cx: W * 0.23, cy: H * 0.44, depth: 0, type: 'ring', col: fwCols[1], sec: 'white', r: H * 0.24, count: 68 },
            // Wave 2 Mid (13.05s)
            { t0: 13.05, cx: W * 0.75, cy: H * 0.32, depth: 1, type: 'radial', col: fwCols[2], sec: fwCols[0], r: H * 0.42, count: 112 },
            { t0: 13.38, cx: W * 0.28, cy: H * 0.28, depth: 1, type: 'comet', col: fwCols[3], sec: fwCols[1], r: H * 0.34, count: 78 },
            { t0: 13.72, cx: W * 0.54, cy: H * 0.48, depth: 1, type: 'ring', col: fwCols[4], sec: 'white', r: H * 0.26, count: 68 },
            // Wave 3 Near Grand Climax (14.35s)
            { t0: 14.35, cx: W * 0.50, cy: H * 0.38, depth: 2, type: 'crown', col: fwCols[0], sec: fwCols[2], r: H * 0.52, count: 164 },
            { t0: 14.52, cx: W * 0.20, cy: H * 0.30, depth: 2, type: 'ring', col: fwCols[1], sec: 'white', r: H * 0.34, count: 84 },
            { t0: 14.64, cx: W * 0.80, cy: H * 0.34, depth: 2, type: 'comet', col: fwCols[2], sec: fwCols[0], r: H * 0.36, count: 88 },
          ];

      const fireworks = burstDefs.map((b, bi) => {
        const sparks = Array.from({ length: b.count }, (_, si) => {
          const baseA = (si / b.count) * Math.PI * 2;
          const jitter = (rand() - 0.5) * (b.type === 'ring' ? 0.04 : 0.22);
          const a = baseA + jitter;
          let spd = b.r;
          if (b.type === 'ring') spd = b.r * (0.94 + rand() * 0.12);
          else if (b.type === 'crown') spd = b.r * (si % 3 === 0 ? 0.52 : 0.78 + rand() * 0.36);
          else if (b.type === 'radial') spd = b.r * (0.35 + rand() * 0.85);
          else spd = b.r * (0.55 + rand() * 0.85);
          return {
            a,
            spd,
            crackle: rand() < 0.28,
            sz: (b.depth === 0 ? 0.68 : b.depth === 1 ? 1.0 : 1.32) * (0.8 + rand() * 0.55),
            col: si % 3 === 0 ? b.sec : b.col,
            phase: rand() * Math.PI * 2,
          };
        });
        return Object.assign({ id: bi, tilt: (rand() - 0.5) * 0.55 }, b, { sparks });
      });

      // 6. Year Coalescence Particle Pool (S06 embers -> S07 "2027" -> S08 coda)
      const yearFont = isPortrait ? Math.round(W * 0.30) : Math.round(H * 0.34);
      const yearCy = isPortrait ? H * 0.38 : H * 0.40;
      const yearPts = T7.effects.ParticleFormation
        ? T7.effects.ParticleFormation.sampleTextPoints(config.year || '2027', W, H, yearFont, yearCy, rand, 1180)
        : [];
      const emberCount = Math.min(1380, Math.max(850, yearPts.length + 200));
      const yearEmbers = Array.from({ length: emberCount }, (_, i) => {
        const srcFw = fireworks[i % fireworks.length];
        const srcSp = srcFw.sparks[i % srcFw.sparks.length];
        const tgt = yearPts[i % Math.max(1, yearPts.length)] || { x: W / 2, y: yearCy };
        const sx = srcFw.cx + Math.cos(srcSp.a) * srcSp.spd * 0.92;
        const sy = srcFw.cy + Math.sin(srcSp.a) * srcSp.spd * 0.82 + 24;
        return {
          sx,
          sy,
          swirlAngle: rand() * Math.PI * 2,
          swirlRadius: 22 + rand() * 64,
          tx: tgt.x + (rand() - 0.5) * 1.3,
          ty: tgt.y + (rand() - 0.5) * 1.3,
          isYearCarrier: i < Math.min(emberCount - 160, yearPts.length),
          col: i % 5 === 0 ? 'white' : (i % 3 === 0 ? 'rainGlow' : 'textGlow'),
          sz: (isPortrait ? 5.2 : 5.8) * (0.75 + rand() * 0.55),
          phase: rand() * Math.PI * 2,
          delay: rand() * 0.32,
        };
      });

      // 7. Sequential Multi-Greeting Particle Sets (S08_greeting_lockup)
      const greetingsList = (Array.isArray(config.greetings) && config.greetings.length > 0
        ? config.greetings
        : [config.greeting || '新年快乐']
      ).slice(0, 4);
      const greetFont = isPortrait ? Math.round(W * 0.088) : Math.round(H * 0.084);
      const greetCy = isPortrait ? H * 0.62 : H * 0.66;
      const greetingParticleSets = greetingsList.map((txt) => {
        const pts = T7.effects.ParticleFormation
          ? T7.effects.ParticleFormation.sampleTextPoints(txt, W, H, greetFont, greetCy, rand, 360)
          : [];
        return pts.map((pt, pi) => ({
          sx: W * 0.5 + (rand() - 0.5) * W * 0.55,
          sy: yearCy + (rand() - 0.5) * H * 0.16,
          tx: pt.x,
          ty: pt.y,
          swirlAngle: rand() * Math.PI * 2,
          swirlRadius: 12 + rand() * 24,
          col: pi % 3 === 0 ? 'white' : (pi % 2 === 0 ? 'textGlow' : 'rainGlow'),
          sz: (isPortrait ? 4.4 : 4.8) * (0.75 + rand() * 0.45),
          phase: rand() * Math.PI * 2,
          delay: rand() * 0.25,
        }));
      });

      state = {
        W,
        H,
        isPortrait,
        stars,
        horizonBokeh,
        codeColumns,
        keywords,
        fireworks,
        yearEmbers,
        yearPtsCount: yearPts.length,
        greetingsList,
        greetingParticleSets,
        ripple: { active: false, leadRadius: 0, strength: 0, center: { x: W * 0.5, y: isPortrait ? H * 0.64 : H * 0.66 } },
      };
    }

    rebuildState();

    const probeEls = {
      background: document.querySelector('[data-cv-obj="background"]'),
      codeRain: document.querySelector('[data-cv-obj="code_rain_particles"]'),
      starDrop: document.querySelector('[data-cv-obj="star_drop_ripple"]'),
      keywords: document.querySelector('[data-cv-obj="annual_keywords"]'),
      countdown: document.querySelector('[data-cv-obj="countdown_core"]'),
      launch: document.querySelector('[data-cv-obj="launch_particles"]'),
      fireworks: document.querySelector('[data-cv-obj="firework_emitter"]'),
      yearText: document.querySelector('[data-cv-obj="year_particles"]'),
      blessing: document.querySelector('[data-cv-obj="blessing_lockup"]'),
      camera: document.querySelector('[data-cv-obj="camera_rig"]'),
      audioCue: document.querySelector('[data-cv-obj="audio_cue"]'),
    };

    let lastProbe = {};

    function computeCamera(t) {
      let zoom = 1.0;
      let panY = 0;
      let shakeX = 0;
      let shakeY = 0;
      if (t < 6.4) {
        zoom = lerp(0.95, 1.07, smoothstep(0.0, 6.4, t));
        // Subtle impact shudder when star hits water at t=3.15s
        if (t >= 3.15 && t < 3.55) {
          const p = 1 - (t - 3.15) / 0.40;
          shakeY += Math.sin(t * 75) * p * 3.5;
        }
      } else if (t < 9.0) {
        zoom = lerp(1.07, 1.20, smoothstep(6.4, 8.8, t));
        if (config.countdownEnabled !== false) {
          [7.0, 7.8, 8.6].forEach((bt) => {
            if (t >= bt && t < bt + 0.32) {
              const p = 1 - (t - bt) / 0.32;
              zoom += p * 0.045;
              shakeX += Math.sin(t * 95) * p * 5;
              shakeY += Math.cos(t * 82) * p * 4;
            }
          });
        }
      } else if (t < 11.8) {
        const u = smoothstep(9.0, 11.8, t);
        zoom = lerp(1.20, 1.0, u);
        panY = lerp(40, -24, u);
      } else if (t < 15.6) {
        zoom = lerp(1.0, 0.96, smoothstep(11.8, 15.4, t));
        panY = lerp(-24, 0, smoothstep(11.8, 13.0, t));
        [[11.8, 5], [13.05, 6], [14.35, 10]].forEach(([bt, amp]) => {
          if (t >= bt && t < bt + 0.52) {
            const p = Math.pow(1 - (t - bt) / 0.52, 2);
            shakeX += Math.sin(t * 86) * amp * p;
            shakeY += Math.cos(t * 74) * amp * p;
          }
        });
      } else {
        zoom = lerp(0.96, 1.02, smoothstep(15.6, 20.0, t));
      }
      return { zoom, panY, shakeX, shakeY };
    }

    function renderFrame(rawT) {
      const t = clamp(Number(rawT) || 0, 0, DURATION);
      const { W, H } = state;
      const cam = computeCamera(t);
      const isLight = config.themeMode === 'light';
      const isWarm = config.palette === 'warm_gold_gala';

      ctx.save();
      ctx.globalCompositeOperation = 'source-over';
      const bgGrad = ctx.createRadialGradient(W * 0.5, H * 0.42, 20, W * 0.5, H * 0.5, Math.max(W, H) * 0.80);
      if (isLight) {
        bgGrad.addColorStop(0, '#271e38');
        bgGrad.addColorStop(0.55, '#13162b');
        bgGrad.addColorStop(1, '#080b18');
      } else if (isWarm) {
        bgGrad.addColorStop(0, '#26112d');
        bgGrad.addColorStop(0.55, '#11091c');
        bgGrad.addColorStop(1, '#05020a');
      } else {
        // Rich midnight plum-indigo inspired by 星雨迎新 + deep night sky
        bgGrad.addColorStop(0, '#1e0e2e');
        bgGrad.addColorStop(0.48, '#0b0b22');
        bgGrad.addColorStop(1, '#03020a');
      }
      ctx.fillStyle = bgGrad;
      ctx.fillRect(0, 0, W, H);

      ctx.translate(W / 2 + cam.shakeX, H / 2 + cam.shakeY + cam.panY);
      ctx.scale(cam.zoom, cam.zoom);
      ctx.translate(-W / 2, -H / 2);

      // Ambient distant starfield
      ctx.save();
      ctx.globalCompositeOperation = 'lighter';
      for (let i = 0; i < state.stars.length; i++) {
        const s = state.stars[i];
        const a = (0.18 + 0.42 * (0.5 + 0.5 * Math.sin(t * 2.8 + s.tw))) / s.z;
        const spr = sprites[s.sp] || sprites.cyan;
        const d = s.sz * 6;
        ctx.globalAlpha = clamp(a, 0.06, 0.72);
        ctx.drawImage(spr, s.x - d / 2, s.y - d / 2, d, d);
      }
      ctx.restore();

      const env = { ctx, t, state, config, sprites, cam, logoImg, math: T7.math };
      let metrics = {
        codeParticleCount: 0,
        codeLinesVisible: 0,
        starDropState: 'idle',
        rippleActive: false,
        keywordCount: 0,
        countdownState: 'idle',
        launchState: 'idle',
        fireworkEmitterState: 'standby',
        fireworkParticleCount: 0,
        yearParticleState: 'hidden',
        blessingState: 'hidden',
        activeGreeting: '',
      };

      // Execute the 8 modular shots in strict causal order
      if (T7.shots.S02) Object.assign(metrics, T7.shots.S02.preCompute ? T7.shots.S02.preCompute(env) : {});
      if (T7.shots.S01) Object.assign(metrics, T7.shots.S01.render(env) || {});
      if (T7.shots.S02) Object.assign(metrics, T7.shots.S02.render(env) || {});
      if (T7.shots.S03) Object.assign(metrics, T7.shots.S03.render(env) || {});
      if (T7.shots.S04) Object.assign(metrics, T7.shots.S04.render(env) || {});
      if (T7.shots.S05) Object.assign(metrics, T7.shots.S05.render(env) || {});
      if (T7.shots.S06) Object.assign(metrics, T7.shots.S06.render(env) || {});
      if (T7.shots.S07) Object.assign(metrics, T7.shots.S07.render(env) || {});
      if (T7.shots.S08) Object.assign(metrics, T7.shots.S08.render(env) || {});

      ctx.restore();

      const activeShot = resolveActiveShot(t);
      const activeAudioCue = resolveAudioCue(t);
      lastProbe = {
        templateVersion: '3.1.0-reference-rebuild',
        timeSec: Number(t.toFixed(3)),
        currentShot: activeShot,
        cameraState: {
          zoom: Number(cam.zoom.toFixed(3)),
          panY: Number(cam.panY.toFixed(2)),
          shakeX: Number(cam.shakeX.toFixed(2)),
          shakeY: Number(cam.shakeY.toFixed(2)),
        },
        codeParticleCount: metrics.codeParticleCount,
        codeLinesVisible: metrics.codeLinesVisible,
        starDropState: metrics.starDropState,
        rippleActive: metrics.rippleActive,
        keywordCount: metrics.keywordCount,
        countdownState: metrics.countdownState,
        launchState: metrics.launchState,
        fireworkEmitterState: metrics.fireworkEmitterState,
        fireworkParticleCount: metrics.fireworkParticleCount,
        yearParticleState: metrics.yearParticleState,
        blessingState: metrics.blessingState,
        activeGreeting: metrics.activeGreeting,
        activeAudioCue,
        audioMuted,
        configSnapshot: {
          year: config.year,
          greeting: config.greeting,
          greetings: config.greetings,
          dateText: config.dateText,
          rainColor: config.rainColor,
          textColor: config.textColor,
          palette: config.palette,
          themeMode: config.themeMode,
          particleDensity: config.particleDensity,
          particleSpeed: config.particleSpeed,
          visualIntensity: config.visualIntensity,
          countdownEnabled: config.countdownEnabled,
          particleTextEnabled: config.particleTextEnabled,
          seed: config.seed,
        },
      };

      if (probeEls.camera) probeEls.camera.setAttribute('data-cv-state', `shot=${activeShot};zoom=${cam.zoom.toFixed(2)};panY=${cam.panY.toFixed(1)}`);
      if (probeEls.codeRain) probeEls.codeRain.setAttribute('data-cv-state', `count=${metrics.codeParticleCount};lines=${metrics.codeLinesVisible}`);
      if (probeEls.starDrop) probeEls.starDrop.setAttribute('data-cv-state', `${metrics.starDropState};ripple=${metrics.rippleActive}`);
      if (probeEls.keywords) probeEls.keywords.setAttribute('data-cv-state', `visible=${metrics.keywordCount}`);
      if (probeEls.countdown) probeEls.countdown.setAttribute('data-cv-state', metrics.countdownState);
      if (probeEls.launch) probeEls.launch.setAttribute('data-cv-state', metrics.launchState);
      if (probeEls.fireworks) probeEls.fireworks.setAttribute('data-cv-state', `${metrics.fireworkEmitterState}:${metrics.fireworkParticleCount}`);
      if (probeEls.yearText) probeEls.yearText.setAttribute('data-cv-state', `${metrics.yearParticleState}:${config.year}`);
      if (probeEls.blessing) probeEls.blessing.setAttribute('data-cv-state', `${metrics.blessingState}:${metrics.activeGreeting || config.greeting}`);
      if (probeEls.audioCue) probeEls.audioCue.setAttribute('data-cv-state', activeAudioCue);
    }

    let curT = 0;
    let playing = false;
    let rafId = 0;
    let lastTs = 0;

    function tick(ts) {
      if (!playing) return;
      if (!lastTs) lastTs = ts;
      curT = (curT + (ts - lastTs) / 1000) % DURATION;
      lastTs = ts;
      renderFrame(curT);
      rafId = requestAnimationFrame(tick);
    }

    const api = {
      durationSec: DURATION,
      seek(t) {
        curT = clamp(Number(t) || 0, 0, DURATION);
        renderFrame(curT);
      },
      play() {
        if (playing) return;
        playing = true;
        lastTs = 0;
        rafId = requestAnimationFrame(tick);
      },
      pause() {
        playing = false;
        if (rafId) cancelAnimationFrame(rafId);
      },
      replay() {
        curT = 0;
        renderFrame(0);
        this.play();
      },
      toggleAudio() {
        audioMuted = !audioMuted;
        renderFrame(curT);
        return !audioMuted;
      },
      exportConfigJson() {
        return JSON.stringify(lastProbe.configSnapshot || config, null, 2);
      },
      getState() {
        return { timeSec: curT, playing, durationSec: DURATION, audioMuted };
      },
      getProbe() {
        return Object.assign({}, lastProbe);
      },
      applyPatch(patch) {
        if (!patch || typeof patch !== 'object') return;
        const prevLogo = config.logoUrl;
        Object.assign(config, patch);
        if (config.logoUrl !== prevLogo) loadLogo(config.logoUrl);
        rebuildState();
        renderFrame(curT);
      },
      dispose() {
        this.pause();
      },
    };

    global.__canvloomT7Probe = () => api.getProbe();
    global.__canvloomMotion = api;
    renderFrame(0);
    return api;
  };
})(window);
