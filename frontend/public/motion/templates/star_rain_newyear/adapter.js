/* Canvloom Faithful Adapter Runtime: tpl-star-rain-newyear (v1.0.0-adapter)
 * Faithfully preserves the original visual rendering, 16.05s rhythm, pink code rain (#d83d91),
 * digital midnight countdown (23:59:57 -> 00:00:00), light-gold particle text (#f8d8a5),
 * starlight horizon ground, replay, config JSON export, and custom audio hook of
 * `星雨迎新_2027_可编辑模板.html`, with deterministic seeded PRNG (zero Math.random)
 * for exact seek(t) and MP4 export inside Strict CSP + sandbox="allow-scripts".
 */
(function (global) {
  'use strict';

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

  function clamp(v, lo, hi) {
    return Math.max(lo, Math.min(hi, v));
  }

  const CHARS = '01ABCDEF<>#{}[]+=/*';

  global.CanvloomStarRainAdapter = {
    createInstance(canvas, initialConfig) {
      const ctx = canvas.getContext('2d');
      let cfg = Object.assign(
        {
          width: canvas.width || 1920,
          height: canvas.height || 1080,
          seed: 20270101,
          year: '2027',
          greeting1: '新年快乐',
          greeting2: '岁岁安康',
          greeting3: '事事顺意',
          rainColor: '#d83d91',
          textColor: '#f8d8a5',
          duration: 16.05,
          fps: 60,
          audioAsset: '',
        },
        initialConfig || {},
      );

      let parts = [];
      let textSeeds = {};

      function rebuildDeterministicState() {
        const W = cfg.width;
        const H = cfg.height;
        const rand = mulberry32(Number(cfg.seed) || 20270101);
        parts = [];
        for (let i = 0; i < 1500; i++) {
          parts.push({
            x: rand() * W,
            y: rand() * H,
            v: (40 + rand() * 180) * (H / 1080),
            s: rand(),
            l: rand(),
          });
        }

        // Pre-seed deterministic per-character particle offsets so seek(t) is 100% reproducible
        // while preserving the exact visual scatter & convergence of original textParticles()
        const labels = [cfg.year, cfg.greeting1, cfg.greeting2, cfg.greeting3];
        textSeeds = {};
        labels.forEach((str, li) => {
          const s = String(str || '');
          const pr = mulberry32((Number(cfg.seed) || 20270101) + (li + 1) * 7919);
          const charsData = [];
          for (let i = 0; i < s.length; i++) {
            const dots = [];
            for (let k = 0; k < 150; k++) {
              dots.push({
                rx: pr() - 0.5,
                ry: pr() - 0.5,
                ox: pr() - 0.5,
                oy: pr() - 0.5,
                a: 0.25 + pr() * 0.75,
              });
            }
            charsData.push(dots);
          }
          textSeeds[li] = charsData;
        });
      }

      rebuildDeterministicState();

      let curT = 0;
      let playing = false;
      let rafId = 0;
      let lastTs = 0;
      let audioMuted = false;
      let lastProbe = {};

      const audioEl = document.getElementById('cv-star-rain-audio');
      if (audioEl && cfg.audioAsset) {
        audioEl.src = cfg.audioAsset;
      }

      function resolvePhase(sec) {
        if (sec < 3.0) return 'countdown';
        if (sec < 5.2) return 'year';
        if (sec < 8.0) return 'greeting1';
        if (sec < 10.7) return 'greeting2';
        return 'greeting3';
      }

      function renderFrame(rawT) {
        const dur = Math.max(4, Number(cfg.duration) || 16.05);
        const t = clamp(Number(rawT) || 0, 0, dur);
        const W = cfg.width;
        const H = cfg.height;
        const isPortrait = H > W;
        const scale = isPortrait ? W / 1080 : H / 1080;

        // 1. Original deep plum radial gradient backdrop (#240d2d -> #05020a)
        const g = ctx.createRadialGradient(
          W / 2,
          H * 0.42,
          30 * scale,
          W / 2,
          H * 0.5,
          Math.max(W, H) * 0.52,
        );
        g.addColorStop(0, '#240d2d');
        g.addColorStop(1, '#05020a');
        ctx.globalAlpha = 1;
        ctx.fillStyle = g;
        ctx.fillRect(0, 0, W, H);

        // 2. Original 1500 pink code rain characters
        ctx.textAlign = 'left';
        ctx.textBaseline = 'alphabetic';
        for (let i = 0; i < parts.length; i++) {
          const p = parts[i];
          const yy = (p.y + t * p.v) % H;
          ctx.fillStyle = cfg.rainColor || '#d83d91';
          ctx.globalAlpha = 0.15 + p.s * 0.65;
          const fz = Math.max(8, (12 + p.s * 16) * (H / 1080));
          ctx.font = `${fz.toFixed(1)}px monospace`;
          const ch = CHARS[(Math.floor(yy / Math.max(8, 18 * (H / 1080))) + Math.floor(p.x)) % CHARS.length];
          ctx.fillText(ch, p.x, yy);
        }
        ctx.globalAlpha = 1;

        // 3. Exact 16.05s original timeline stages
        const sec = t;
        let activeText = '';
        if (sec < 3.0) {
          const n = Math.max(0, 3 - Math.floor(sec));
          activeText = n === 3 ? '23:59:57' : n === 2 ? '23:59:58' : n === 1 ? '23:59:59' : '00:00:00';
          const dfz = Math.round((isPortrait ? W * 0.16 : 180 * (H / 1080)));
          ctx.font = `${dfz}px monospace`;
          ctx.textAlign = 'center';
          ctx.textBaseline = 'alphabetic';
          ctx.fillStyle = cfg.textColor || '#f8d8a5';
          ctx.shadowColor = cfg.textColor || '#f8d8a5';
          ctx.shadowBlur = 25 * scale;
          ctx.fillText(activeText, W / 2, H * (530 / 1080));
          ctx.shadowBlur = 0;
        } else {
          let labelIdx = 0;
          let phaseStart = 3.0;
          if (sec < 5.2) {
            activeText = String(cfg.year || '2027');
            labelIdx = 0;
            phaseStart = 3.0;
          } else if (sec < 8.0) {
            activeText = String(cfg.greeting1 || '新年快乐');
            labelIdx = 1;
            phaseStart = 5.2;
          } else if (sec < 10.7) {
            activeText = String(cfg.greeting2 || '岁岁安康');
            labelIdx = 2;
            phaseStart = 8.0;
          } else {
            activeText = String(cfg.greeting3 || '事事顺意');
            labelIdx = 3;
            phaseStart = 10.7;
          }

          const baseFz = activeText.length > 4 ? 190 : 250;
          const fz = Math.round(isPortrait ? Math.min(W * 0.21, baseFz * 0.55) : baseFz * (H / 1080));
          ctx.font = `${fz}px "Noto Serif CJK SC", "Songti SC", "PingFang SC", serif`;
          ctx.textAlign = 'center';
          ctx.textBaseline = 'middle';
          const m = ctx.measureText(activeText);
          const sx = (W - m.width) / 2;
          const sy = H * (510 / 1080);
          const q = clamp((t - phaseStart) / 0.9, 0, 1);
          const dotsByChar = textSeeds[labelIdx] || [];
          const dotSz = Math.max(1.8, 3 * (H / 1080));

          for (let i = 0; i < activeText.length; i++) {
            const ch = activeText[i];
            const cw = ctx.measureText(ch).width;
            const dots = dotsByChar[i] || [];
            for (let k = 0; k < dots.length; k++) {
              const d = dots[k];
              const px = sx + cw * (i + 0.5) + d.rx * cw * 0.8;
              const py = sy + d.ry * (220 * (H / 1080));
              const ox = d.ox * (600 * (W / 1920)) * (1 - q);
              const oy = d.oy * (500 * (H / 1080)) * (1 - q);
              ctx.globalAlpha = d.a;
              ctx.fillStyle = cfg.textColor || '#f8d8a5';
              ctx.fillRect(px + ox, py + oy, dotSz, dotSz);
            }
          }
          ctx.globalAlpha = 1;
        }

        // 4. Original 240 starlight horizon ground particles (y = 820..1050 scaled)
        for (let i = 0; i < 240; i++) {
          const z = (i % 60) / 60;
          const xx = ((i * 83) % 1920) * (W / 1920);
          const yy = (820 + z * 230) * (H / 1080);
          const glow = (0.5 + 0.5 * Math.sin(t * 3 + i)) * z;
          const sz = (2 + z * 4) * (H / 1080);
          ctx.fillStyle = cfg.textColor || '#f8d8a5';
          ctx.globalAlpha = glow * 0.45;
          ctx.fillRect(xx, yy, sz, sz);
        }
        ctx.globalAlpha = 1;

        const phase = resolvePhase(sec);
        const objects = [
          { objectId: 'obj-code-rain', visible: true, opacity: 0.8, color: cfg.rainColor || '#d83d91', text: CHARS, lifecycle: [0, dur], sampledTimeSec: Number(t.toFixed(3)) },
          { objectId: 'obj-countdown', visible: sec < 3.0, opacity: sec < 3.0 ? 1.0 : 0.0, color: cfg.textColor || '#f8d8a5', text: sec < 3.0 ? activeText : '23:59:57', lifecycle: [0, Math.min(3.0, dur)], sampledTimeSec: Number(t.toFixed(3)) },
          { objectId: 'obj-year-particles', visible: sec >= 3.0 && sec < 5.2, opacity: sec >= 3.0 && sec < 5.2 ? 1.0 : 0.0, color: cfg.textColor || '#f8d8a5', text: String(cfg.year || '2027'), lifecycle: [3.0, Math.min(5.2, dur)], sampledTimeSec: Number(t.toFixed(3)) },
          { objectId: 'obj-greeting-1', visible: sec >= 5.2 && sec < 8.0, opacity: sec >= 5.2 && sec < 8.0 ? 1.0 : 0.0, color: cfg.textColor || '#f8d8a5', text: String(cfg.greeting1 || '新年快乐'), lifecycle: [5.2, Math.min(8.0, dur)], sampledTimeSec: Number(t.toFixed(3)) },
          { objectId: 'obj-greeting-2', visible: sec >= 8.0 && sec < 10.7, opacity: sec >= 8.0 && sec < 10.7 ? 1.0 : 0.0, color: cfg.textColor || '#f8d8a5', text: String(cfg.greeting2 || '岁岁安康'), lifecycle: [8.0, Math.min(10.7, dur)], sampledTimeSec: Number(t.toFixed(3)) },
          { objectId: 'obj-greeting-3', visible: sec >= 10.7, opacity: sec >= 10.7 ? 1.0 : 0.0, color: cfg.textColor || '#f8d8a5', text: String(cfg.greeting3 || '事事顺意'), lifecycle: [10.7, dur], sampledTimeSec: Number(t.toFixed(3)) },
          { objectId: 'obj-starlight-horizon', visible: true, opacity: 0.45, color: cfg.textColor || '#f8d8a5', text: '', lifecycle: [0, dur], sampledTimeSec: Number(t.toFixed(3)) },
        ];

        lastProbe = {
          templateId: 'tpl-star-rain-newyear',
          templateVersion: '1.0.0-adapter',
          timeSec: Number(t.toFixed(3)),
          durationSec: dur,
          phase,
          activeText,
          rainParticleCount: parts.length,
          audioMuted,
          objects,
          configSnapshot: {
            year: cfg.year,
            greeting1: cfg.greeting1,
            greeting2: cfg.greeting2,
            greeting3: cfg.greeting3,
            rainColor: cfg.rainColor,
            textColor: cfg.textColor,
            duration: dur,
            fps: cfg.fps,
            audioAsset: cfg.audioAsset || '',
            seed: cfg.seed,
          },
        };

        const pEl = document.querySelector('[data-cv-obj="star_rain_stage"]');
        if (pEl) pEl.setAttribute('data-cv-state', `${phase}:${activeText}`);
        for (let oi = 0; oi < objects.length; oi++) {
          const ob = objects[oi];
          const el = document.querySelector(`[data-cv-obj="${ob.objectId}"]`);
          if (el) {
            el.setAttribute('data-cv-visible', String(ob.visible));
            el.setAttribute('data-cv-opacity', String(ob.opacity));
            el.setAttribute('data-cv-color', ob.color);
            el.setAttribute('data-cv-state', JSON.stringify(ob));
          }
        }
      }

      function tick(ts) {
        if (!playing) return;
        if (!lastTs) lastTs = ts;
        const dur = Math.max(4, Number(cfg.duration) || 16.05);
        curT = (curT + (ts - lastTs) / 1000) % dur;
        lastTs = ts;
        renderFrame(curT);
        rafId = requestAnimationFrame(tick);
      }

      const api = {
        durationSec: Number(cfg.duration) || 16.05,
        seek(t) {
          curT = clamp(Number(t) || 0, 0, Math.max(4, Number(cfg.duration) || 16.05));
          renderFrame(curT);
        },
        play() {
          if (playing) return;
          playing = true;
          lastTs = 0;
          if (audioEl && audioEl.src && !audioMuted) {
            audioEl.currentTime = curT;
            audioEl.play().catch(() => {});
          }
          rafId = requestAnimationFrame(tick);
        },
        pause() {
          playing = false;
          if (rafId) cancelAnimationFrame(rafId);
          if (audioEl) audioEl.pause();
        },
        replay() {
          curT = 0;
          renderFrame(0);
          if (audioEl && audioEl.src && !audioMuted) {
            audioEl.currentTime = 0;
            audioEl.play().catch(() => {});
          }
          this.play();
        },
        toggleAudio() {
          audioMuted = !audioMuted;
          if (audioEl) audioEl.muted = audioMuted;
          renderFrame(curT);
          return !audioMuted;
        },
        exportConfigJson() {
          return JSON.stringify(lastProbe.configSnapshot || cfg, null, 2);
        },
        applyPatch(patch) {
          if (!patch || typeof patch !== 'object') return;
          Object.assign(cfg, patch);
          api.durationSec = Math.max(4, Number(cfg.duration) || 16.05);
          if (audioEl && patch.audioAsset !== undefined) {
            audioEl.src = patch.audioAsset || '';
          }
          rebuildDeterministicState();
          renderFrame(curT);
        },
        getProbe() {
          return Object.assign({}, lastProbe);
        },
        dispose() {
          this.pause();
        },
      };

      global.__canvloomAdapterProbe = () => api.getProbe();
      global.__canvloomMotion = api;
      renderFrame(0);
      return api;
    },
  };
})(window);
