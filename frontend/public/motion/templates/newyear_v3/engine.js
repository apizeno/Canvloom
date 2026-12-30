/* Canvloom T7 Modular New Year Template Engine (v3.0.0-t7)
 * Shared deterministic PRNG, optical glow sprite bank, causal ObjectGraph particle pool,
 * 16:9 & 9:16 responsive camera rig, runtime probe, and Local Patch support.
 * Zero static image stitching. Runs inside Strict CSP + sandbox="allow-scripts".
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {} });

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

  // Pre-rendered optical radial glow & anamorphic flare sprites (eliminates crude flat Canvas dots!)
  function createGlowSprite(coreHex, midHex, outerRgba, size) {
    const c = document.createElement('canvas');
    c.width = size;
    c.height = size;
    const g = c.getContext('2d');
    const half = size / 2;
    const grad = g.createRadialGradient(half, half, 0, half, half, half);
    grad.addColorStop(0.0, '#ffffff');
    grad.addColorStop(0.14, coreHex);
    grad.addColorStop(0.42, midHex);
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

  function buildSpriteBank() {
    return {
      white: createGlowSprite('#ffffff', 'rgba(226,232,240,0.55)', 'rgba(148,163,184,0.08)', 64),
      cyan: createGlowSprite('#e0f2fe', 'rgba(56,189,248,0.62)', 'rgba(14,165,233,0.10)', 64),
      sky: createGlowSprite('#bae6fd', 'rgba(99,102,241,0.58)', 'rgba(59,130,246,0.10)', 64),
      gold: createGlowSprite('#fef9c3', 'rgba(251,191,36,0.68)', 'rgba(245,158,11,0.12)', 64),
      amber: createGlowSprite('#ffedd5', 'rgba(249,115,22,0.62)', 'rgba(234,88,12,0.10)', 64),
      rose: createGlowSprite('#ffe4e6', 'rgba(244,63,94,0.62)', 'rgba(225,29,72,0.10)', 64),
      violet: createGlowSprite('#f3e8ff', 'rgba(192,132,252,0.62)', 'rgba(147,51,234,0.10)', 64),
      emerald: createGlowSprite('#d1fae5', 'rgba(52,211,153,0.62)', 'rgba(16,185,129,0.10)', 64),
      flareCyan: createFlareSprite('rgba(56,189,248,0.85)', 256, 36),
      flareGold: createFlareSprite('rgba(253,224,71,0.9)', 256, 40),
    };
  }

  function sampleYearPoints(yearText, w, h, isPortrait, rand) {
    const off = document.createElement('canvas');
    off.width = w;
    off.height = h;
    const octx = off.getContext('2d');
    octx.fillStyle = '#000';
    octx.fillRect(0, 0, w, h);
    octx.fillStyle = '#fff';
    const fontSize = isPortrait ? Math.round(w * 0.30) : Math.round(h * 0.36);
    octx.font = `900 ${fontSize}px "Segoe UI", "Arial Black", "PingFang SC", sans-serif`;
    octx.textAlign = 'center';
    octx.textBaseline = 'middle';
    const cy = isPortrait ? h * 0.41 : h * 0.44;
    octx.fillText(yearText || '2027', w / 2, cy);
    const data = octx.getImageData(0, 0, w, h).data;
    const step = Math.max(4, Math.round(Math.min(w, h) / 145));
    const pts = [];
    for (let y = Math.round(h * 0.16); y < Math.round(h * 0.72); y += step) {
      for (let x = Math.round(w * 0.06); x < Math.round(w * 0.94); x += step) {
        if (data[(y * w + x) * 4] > 140) {
          pts.push({ x, y });
        }
      }
    }
    // Fisher-Yates shuffle for uniform density across all digits
    for (let i = pts.length - 1; i > 0; i--) {
      const j = Math.floor(rand() * (i + 1));
      const tmp = pts[i];
      pts[i] = pts[j];
      pts[j] = tmp;
    }
    return pts;
  }

  const AUDIO_TIMELINE = [
    { t: 0.0, cue: 'ambient_bed_start' },
    { t: 2.4, cue: 'keywords_chime_in' },
    { t: 6.5, cue: 'countdown_prep' },
    { t: 7.0, cue: 'countdown_3' },
    { t: 7.8, cue: 'countdown_2' },
    { t: 8.6, cue: 'countdown_1' },
    { t: 9.2, cue: 'launch_riser_start' },
    { t: 12.2, cue: 'firework_wave_1' },
    { t: 13.4, cue: 'firework_wave_2' },
    { t: 14.8, cue: 'firework_grand_climax' },
    { t: 16.2, cue: 'year_coalesce_bloom' },
    { t: 18.2, cue: 'blessing_coda_chime' },
  ];

  function resolveAudioCue(t) {
    let active = AUDIO_TIMELINE[0].cue;
    for (let i = 0; i < AUDIO_TIMELINE.length; i++) {
      if (t >= AUDIO_TIMELINE[i].t) active = AUDIO_TIMELINE[i].cue;
    }
    return active;
  }

  function resolveActiveShot(t) {
    if (t < 2.6) return 'S01';
    if (t < 6.1) return 'S02';
    if (t < 9.2) return 'S03';
    if (t < 12.2) return 'S04';
    if (t < 15.8) return 'S05';
    if (t < 18.2) return 'S06';
    return 'S07';
  }

  T7.createInstance = function (canvas, initialConfig) {
    const ctx = canvas.getContext('2d');
    const sprites = buildSpriteBank();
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
        dateText: '2027.01.01',
        subtitle: '',
        title: '2026 年度数字记忆',
        codeCharset: '01λ∑✦2027>{}[]#*',
        fireworkColors: ['gold', 'cyan', 'rose', 'violet', 'amber'],
        countdownBeatSec: 0.8,
        keywords: ['米兰冬奥会', '春晚机器人', 'AI 智能体', '美加墨世界杯', '名古屋亚运会', '你我在线', '记忆打包'],
        logoUrl: '',
      },
      initialConfig || {},
    );

    let logoImg = document.getElementById('cv-governed-logo');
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

    // Build shared causal ObjectGraph state (deterministic from config.seed)
    let state = null;
    function rebuildState() {
      const W = config.width;
      const H = config.height;
      const isPortrait = H > W;
      const rand = mulberry32(Number(config.seed) || 20270101);
      const charset = String(config.codeCharset || '01λ∑✦2027').split('');

      // 1. Background starfield (3 depth layers)
      const stars = Array.from({ length: 210 }, () => ({
        x: rand() * W,
        y: rand() * H,
        z: 0.35 + rand() * 1.65,
        sz: 0.7 + rand() * 1.7,
        tw: rand() * Math.PI * 2,
        sp: rand() > 0.75 ? 'gold' : 'cyan',
      }));

      // 2. Shared Code Rain Columns (S01 -> S03 -> S04 causal continuity!)
      const colCount = isPortrait ? 52 : 76;
      const codeColumns = Array.from({ length: colCount }, (_, i) => {
        const depth = i % 3; // 0 far, 1 mid, 2 near
        const x = ((i + 0.5) / colCount) * W + (rand() - 0.5) * 14;
        const speed = (depth === 0 ? 55 : depth === 1 ? 115 : 195) * (0.8 + rand() * 0.45);
        const len = depth === 0 ? 8 : depth === 1 ? 13 : 17;
        const chars = Array.from({ length: len }, () => charset[Math.floor(rand() * charset.length)]);
        return {
          id: i,
          depth,
          x,
          y0: -rand() * H,
          speed,
          len,
          chars,
          fontSize: Math.round((depth === 0 ? 11 : depth === 1 ? 14 : 18) * (Math.min(W, H) / 540)),
          brightness: depth === 0 ? 0.34 : depth === 1 ? 0.66 : 0.96,
          launchDelay: rand() * 0.95,
          launchArcX: (rand() - 0.5) * (isPortrait ? 130 : 240),
          launchApexY: H * (0.14 + rand() * 0.36),
          spriteKey: i % 5 === 0 ? 'gold' : (i % 3 === 0 ? 'sky' : 'cyan'),
        };
      });

      // 3. 7 Annual Keywords with distinct Z-depths & entry vectors (S02 -> S03 -> S04)
      const kwList = (Array.isArray(config.keywords) && config.keywords.length > 0
        ? config.keywords
        : ['米兰冬奥会', '春晚机器人', 'AI 智能体', '美加墨世界杯', '名古屋亚运会', '你我在线', '记忆打包']
      ).slice(0, 7);

      const kwAnchors = isPortrait
        ? [
            [0.32, 0.23, 0.92], [0.68, 0.31, 1.06], [0.34, 0.41, 1.15],
            [0.64, 0.50, 0.96], [0.35, 0.60, 1.10], [0.66, 0.69, 0.98], [0.50, 0.78, 1.18],
          ]
        : [
            [0.22, 0.27, 0.94], [0.76, 0.25, 1.05], [0.49, 0.39, 1.18],
            [0.24, 0.64, 1.02], [0.75, 0.62, 0.96], [0.40, 0.76, 1.08], [0.62, 0.74, 1.12],
          ];

      const keywords = kwList.map((text, idx) => {
        const anc = kwAnchors[idx % kwAnchors.length];
        return {
          idx,
          text,
          tx: W * anc[0],
          ty: H * anc[1],
          depthScale: anc[2],
          enterTime: 2.4 + idx * 0.44,
          fromDx: (idx % 2 === 0 ? -1 : 1) * (110 + rand() * 80),
          fromDy: (idx % 3 === 0 ? -65 : 55),
          color: idx % 3 === 0 ? '#fde68a' : (idx % 2 === 0 ? '#e0f2fe' : '#c4b5fd'),
        };
      });

      // 4. Causal Firework Bursts across 3 depth layers & 3 waves with 4 distinct geometries (S05)
      // Geometries: 'ring' (环形), 'crown' (花冠), 'radial' (放射), 'comet' (不规则流星)
      const fwCols = Array.isArray(config.fireworkColors) && config.fireworkColors.length >= 3
        ? config.fireworkColors
        : ['gold', 'cyan', 'rose', 'violet', 'amber'];

      const burstDefs = isPortrait
        ? [
            // Wave 1 (12.2s)
            { t0: 12.20, cx: W * 0.50, cy: H * 0.30, depth: 1, type: 'crown', col: fwCols[0], sec: fwCols[1], r: W * 0.34, count: 96 },
            { t0: 12.55, cx: W * 0.26, cy: H * 0.44, depth: 0, type: 'ring', col: fwCols[1], sec: 'white', r: W * 0.22, count: 64 },
            // Wave 2 (13.4s)
            { t0: 13.40, cx: W * 0.72, cy: H * 0.26, depth: 2, type: 'radial', col: fwCols[2], sec: fwCols[0], r: W * 0.36, count: 108 },
            { t0: 13.72, cx: W * 0.30, cy: H * 0.22, depth: 1, type: 'comet', col: fwCols[3], sec: fwCols[1], r: W * 0.30, count: 72 },
            { t0: 14.05, cx: W * 0.52, cy: H * 0.48, depth: 0, type: 'ring', col: fwCols[4], sec: 'white', r: W * 0.24, count: 64 },
            // Wave 3 Grand Climax (14.8s)
            { t0: 14.80, cx: W * 0.50, cy: H * 0.32, depth: 2, type: 'crown', col: fwCols[0], sec: fwCols[2], r: W * 0.46, count: 150 },
            { t0: 14.95, cx: W * 0.25, cy: H * 0.25, depth: 1, type: 'ring', col: fwCols[1], sec: 'white', r: W * 0.30, count: 80 },
            { t0: 15.05, cx: W * 0.76, cy: H * 0.38, depth: 1, type: 'comet', col: fwCols[2], sec: fwCols[0], r: W * 0.32, count: 84 },
          ]
        : [
            // Wave 1 (12.2s)
            { t0: 12.20, cx: W * 0.50, cy: H * 0.36, depth: 1, type: 'crown', col: fwCols[0], sec: fwCols[1], r: H * 0.38, count: 104 },
            { t0: 12.55, cx: W * 0.23, cy: H * 0.44, depth: 0, type: 'ring', col: fwCols[1], sec: 'white', r: H * 0.24, count: 68 },
            // Wave 2 (13.4s)
            { t0: 13.40, cx: W * 0.75, cy: H * 0.32, depth: 2, type: 'radial', col: fwCols[2], sec: fwCols[0], r: H * 0.42, count: 112 },
            { t0: 13.72, cx: W * 0.28, cy: H * 0.28, depth: 1, type: 'comet', col: fwCols[3], sec: fwCols[1], r: H * 0.34, count: 78 },
            { t0: 14.05, cx: W * 0.54, cy: H * 0.50, depth: 0, type: 'ring', col: fwCols[4], sec: 'white', r: H * 0.26, count: 68 },
            // Wave 3 Grand Climax (14.8s)
            { t0: 14.80, cx: W * 0.50, cy: H * 0.38, depth: 2, type: 'crown', col: fwCols[0], sec: fwCols[2], r: H * 0.52, count: 164 },
            { t0: 14.95, cx: W * 0.20, cy: H * 0.30, depth: 1, type: 'ring', col: fwCols[1], sec: 'white', r: H * 0.34, count: 84 },
            { t0: 15.05, cx: W * 0.80, cy: H * 0.34, depth: 1, type: 'comet', col: fwCols[2], sec: fwCols[0], r: H * 0.36, count: 88 },
          ];

      const fireworks = burstDefs.map((b, bi) => {
        const sparks = Array.from({ length: b.count }, (_, si) => {
          const baseA = (si / b.count) * Math.PI * 2;
          const jitter = (rand() - 0.5) * (b.type === 'ring' ? 0.04 : 0.22);
          const a = baseA + jitter;
          let spd = b.r;
          if (b.type === 'ring') {
            spd = b.r * (0.94 + rand() * 0.12);
          } else if (b.type === 'crown') {
            spd = b.r * (si % 3 === 0 ? 0.52 : 0.78 + rand() * 0.36);
          } else if (b.type === 'radial') {
            spd = b.r * (0.35 + rand() * 0.85);
          } else {
            // comet irregular shooting stars
            spd = b.r * (0.55 + rand() * 0.85);
          }
          return {
            a,
            spd,
            wiggle: (rand() - 0.5) * 2.8,
            crackle: rand() < 0.28,
            sz: (b.depth === 0 ? 0.65 : b.depth === 1 ? 1.0 : 1.35) * (0.8 + rand() * 0.55),
            col: si % 3 === 0 ? b.sec : b.col,
            phase: rand() * Math.PI * 2,
          };
        });
        return Object.assign({ id: bi, tilt: (rand() - 0.5) * 0.55 }, b, { sparks });
      });

      // 5. Year Coalescence Particle Pool (S05 embers -> S06 "2027" -> S07 breathing coda)
      const yearPts = sampleYearPoints(config.year, W, H, isPortrait, rand);
      const emberCount = Math.min(1450, Math.max(900, yearPts.length + 220));
      const yearEmbers = Array.from({ length: emberCount }, (_, i) => {
        const srcFw = fireworks[i % fireworks.length];
        const srcSp = srcFw.sparks[i % srcFw.sparks.length];
        const tgt = yearPts[i % Math.max(1, yearPts.length)] || { x: W / 2, y: H * 0.44 };
        // Starting position matches actual S05 firework ember position at t=15.5s!
        const sx = srcFw.cx + Math.cos(srcSp.a) * srcSp.spd * 0.92;
        const sy = srcFw.cy + Math.sin(srcSp.a) * srcSp.spd * 0.82 + 28;
        return {
          sx,
          sy,
          swirlAngle: rand() * Math.PI * 2,
          swirlRadius: 24 + rand() * 68,
          tx: tgt.x + (rand() - 0.5) * 1.4,
          ty: tgt.y + (rand() - 0.5) * 1.4,
          isYearCarrier: i < Math.min(emberCount - 180, yearPts.length),
          col: i % 5 === 0 ? 'white' : (i % 3 === 0 ? 'cyan' : 'gold'),
          sz: (isPortrait ? 5.2 : 5.8) * (0.75 + rand() * 0.55),
          phase: rand() * Math.PI * 2,
          delay: rand() * 0.35,
        };
      });

      state = { W, H, isPortrait, stars, codeColumns, keywords, fireworks, yearEmbers, yearPtsCount: yearPts.length };
    }

    rebuildState();

    const probeEls = {
      background: document.querySelector('[data-cv-obj="background"]'),
      codeRain: document.querySelector('[data-cv-obj="code_rain_particles"]'),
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
      // S01-S02: gradual forward push-in
      if (t < 6.0) {
        zoom = lerp(0.95, 1.08, smoothstep(0.0, 6.0, t));
      } else if (t < 9.0) {
        // S03: tighten into countdown core + subtle pulse on 7.0 / 7.8 / 8.6
        zoom = lerp(1.08, 1.22, smoothstep(6.0, 8.8, t));
        [7.0, 7.8, 8.6].forEach((bt) => {
          if (t >= bt && t < bt + 0.32) {
            const p = 1 - (t - bt) / 0.32;
            zoom += p * 0.045;
            shakeX += Math.sin(t * 95) * p * 5;
            shakeY += Math.cos(t * 82) * p * 4;
          }
        });
      } else if (t < 12.2) {
        // S04: vertical camera tilt-up following ascending particles into open night sky!
        const u = smoothstep(9.0, 12.2, t);
        zoom = lerp(1.22, 1.0, u);
        panY = lerp(42, -26, u);
      } else if (t < 16.0) {
        // S05: wide climax view + real recoil shake on waves 12.2 / 13.4 / 14.8
        zoom = lerp(1.0, 0.96, smoothstep(12.2, 15.6, t));
        panY = lerp(-26, 0, smoothstep(12.2, 13.5, t));
        [[12.2, 5], [13.4, 6], [14.8, 10]].forEach(([bt, amp]) => {
          if (t >= bt && t < bt + 0.52) {
            const p = Math.pow(1 - (t - bt) / 0.52, 2);
            shakeX += Math.sin(t * 86) * amp * p;
            shakeY += Math.cos(t * 74) * amp * p;
          }
        });
      } else {
        // S06-S07: calm settle for 2027 & New Year blessing
        zoom = lerp(0.96, 1.02, smoothstep(16.0, 20.0, t));
      }
      return { zoom, panY, shakeX, shakeY };
    }

    function renderFrame(rawT) {
      const t = clamp(Number(rawT) || 0, 0, DURATION);
      const { W, H } = state;
      const cam = computeCamera(t);
      const isLight = config.themeMode === 'light';
      const isWarm = config.palette === 'warm_gold_gala';

      // Clear & atmospheric sky backdrop
      ctx.save();
      ctx.globalCompositeOperation = 'source-over';
      const bgGrad = ctx.createRadialGradient(W * 0.5, H * 0.44, 20, W * 0.5, H * 0.5, Math.max(W, H) * 0.78);
      if (isLight) {
        bgGrad.addColorStop(0, '#1e293b');
        bgGrad.addColorStop(0.55, '#0f172a');
        bgGrad.addColorStop(1, '#090d1a');
      } else if (isWarm) {
        bgGrad.addColorStop(0, '#1d1224');
        bgGrad.addColorStop(0.55, '#0d0917');
        bgGrad.addColorStop(1, '#05040b');
      } else {
        bgGrad.addColorStop(0, '#0c1933');
        bgGrad.addColorStop(0.55, '#060c1d');
        bgGrad.addColorStop(1, '#02040a');
      }
      ctx.fillStyle = bgGrad;
      ctx.fillRect(0, 0, W, H);

      // Apply camera rig
      ctx.translate(W / 2 + cam.shakeX, H / 2 + cam.shakeY + cam.panY);
      ctx.scale(cam.zoom, cam.zoom);
      ctx.translate(-W / 2, -H / 2);

      // Ambient distant starfield + subtle edge atmosphere
      ctx.save();
      ctx.globalCompositeOperation = 'lighter';
      for (let i = 0; i < state.stars.length; i++) {
        const s = state.stars[i];
        const a = (0.18 + 0.42 * (0.5 + 0.5 * Math.sin(t * 2.8 + s.tw))) / s.z;
        const spr = sprites[s.sp];
        const d = s.sz * 6;
        ctx.globalAlpha = clamp(a, 0.06, 0.7);
        ctx.drawImage(spr, s.x - d / 2, s.y - d / 2, d, d);
      }
      ctx.restore();

      // Execute the 7 modular shots in causal order
      const env = { ctx, t, state, config, sprites, cam, logoImg, math: T7.math };
      let metrics = {
        codeParticleCount: 0,
        keywordCount: 0,
        countdownState: 'idle',
        fireworkEmitterState: 'standby',
        fireworkParticleCount: 0,
        yearParticleState: 'hidden',
        blessingState: 'hidden',
      };

      if (T7.shots.S01) Object.assign(metrics, T7.shots.S01.render(env) || {});
      if (T7.shots.S02) Object.assign(metrics, T7.shots.S02.render(env) || {});
      if (T7.shots.S03) Object.assign(metrics, T7.shots.S03.render(env) || {});
      if (T7.shots.S04) Object.assign(metrics, T7.shots.S04.render(env) || {});
      if (T7.shots.S05) Object.assign(metrics, T7.shots.S05.render(env) || {});
      if (T7.shots.S06) Object.assign(metrics, T7.shots.S06.render(env) || {});
      if (T7.shots.S07) Object.assign(metrics, T7.shots.S07.render(env) || {});

      ctx.restore();

      // Update runtime probe state & bound DOM attributes
      const activeShot = resolveActiveShot(t);
      const activeAudioCue = resolveAudioCue(t);
      lastProbe = {
        timeSec: Number(t.toFixed(3)),
        currentShot: activeShot,
        cameraState: {
          zoom: Number(cam.zoom.toFixed(3)),
          panY: Number(cam.panY.toFixed(2)),
          shakeX: Number(cam.shakeX.toFixed(2)),
          shakeY: Number(cam.shakeY.toFixed(2)),
        },
        codeParticleCount: metrics.codeParticleCount,
        keywordCount: metrics.keywordCount,
        countdownState: metrics.countdownState,
        fireworkEmitterState: metrics.fireworkEmitterState,
        fireworkParticleCount: metrics.fireworkParticleCount,
        yearParticleState: metrics.yearParticleState,
        blessingState: metrics.blessingState,
        activeAudioCue,
        configSnapshot: {
          year: config.year,
          greeting: config.greeting,
          dateText: config.dateText,
          palette: config.palette,
          themeMode: config.themeMode,
          seed: config.seed,
        },
      };

      if (probeEls.camera) probeEls.camera.setAttribute('data-cv-state', `shot=${activeShot};zoom=${cam.zoom.toFixed(2)};panY=${cam.panY.toFixed(1)}`);
      if (probeEls.codeRain) probeEls.codeRain.setAttribute('data-cv-state', `count=${metrics.codeParticleCount}`);
      if (probeEls.keywords) probeEls.keywords.setAttribute('data-cv-state', `visible=${metrics.keywordCount}`);
      if (probeEls.countdown) probeEls.countdown.setAttribute('data-cv-state', metrics.countdownState);
      if (probeEls.fireworks) probeEls.fireworks.setAttribute('data-cv-state', `${metrics.fireworkEmitterState}:${metrics.fireworkParticleCount}`);
      if (probeEls.yearText) probeEls.yearText.setAttribute('data-cv-state', `${metrics.yearParticleState}:${config.year}`);
      if (probeEls.blessing) probeEls.blessing.setAttribute('data-cv-state', `${metrics.blessingState}:${config.greeting}`);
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
      getState() {
        return { timeSec: curT, playing, durationSec: DURATION };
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
