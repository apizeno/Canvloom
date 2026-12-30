/* Canvloom Faithful Adapter Runtime: tpl-christmas-code-letter (v1.0.0-adapter)
 * Faithfully preserves the original visual engine, interactive envelope open ("拆开贺卡 ♡"),
 * line-by-line syntax-highlighted code typing, curved starlight drop, 5 concentric water ripples,
 * live horizontal scanline water mirror reflection, 7200-particle 9-tier spiral Christmas tree,
 * 1600-particle ascending ribbon, glowing pulsing treetop heart, "my dear" + 6-line greeting,
 * gift box rise/open/dissolve, parabolic "Merry Christmas" particle morph, replay, and audio toggle
 * from `Christmas.html` — with ZERO embedded unverified Base64 font/audio (license_unknown excluded)
 * and 100% deterministic LCG PRNG for exact seek(t) and MP4 export inside Strict CSP + sandbox.
 */
(function (global) {
  'use strict';

  const { sin, cos, PI } = Math;
  const C = (v) => Math.max(0, Math.min(1, v));
  const ease = (v) => {
    const x = C(v);
    return x * x * (3 - 2 * x);
  };

  const DEFAULT_CODE_LINES = [
    [0, 'const to = "my dear";'],
    [1, 'let star = sky.drop();'],
    [2.3, 'water.ripple(star);'],
    [3.7, '// No tree bought this year.'],
    [5.5, 'let tree = grow(star,'],
    [6.4, '  ["pink", "white"]);'],
    [7.6, 'tree.lightUp("♡");'],
    [9.4, 'wish("Happy holidays!");'],
    [11.3, 'meet("old friends", more);'],
    [13.4, 'reply('],
    [14.7, '  "work emails", less);'],
    [17, 'gift.open();'],
  ];

  const DEFAULT_GREETING_LINES = [
    '今年没买圣诞树，',
    '给你写了一棵。',
    '祝你假期愉快，',
    '多见几个老朋友，',
    '少回几封',
    '工作邮件。',
  ];

  const GREETING_TIMES = [3.7, 5.35, 9.4, 11.3, 13.4, 14.7];

  global.CanvloomChristmasAdapter = {
    createInstance(canvas, initialConfig) {
      const c = canvas.getContext('2d');
      const DURATION = 22.0;

      let cfg = Object.assign(
        {
          width: canvas.width || 1440,
          height: canvas.height || 900,
          seed: 777,
          recipient: 'my dear',
          codeLines: DEFAULT_CODE_LINES.map((x) => x[1]),
          greetingLines: DEFAULT_GREETING_LINES.slice(),
          particleColor: '#ff93bf',
          backgroundColor: '#100d20',
          heartColor: '#ff488f',
          audioAsset: '',
          replayEnabled: true,
          autoOpenOnSeek: true,
        },
        initialConfig || {},
      );

      const WCOL = '#fff7fa';
      // Safe script/serif fallback font stack (excludes license_unknown Base64 OTF from public repo)
      const PEN_FONT = '"Segoe Script", "Brush Script MT", "Apple Chancery", Georgia, serif';

      let snow = [];
      let tree = [];
      let words = [];
      let timedCodeLines = [];
      let opened = false;
      let curT = 0;
      let playing = false;
      let rafId = 0;
      let lastTs = 0;
      let audioMuted = false;
      let lastProbe = {};

      const audioEl = document.getElementById('cv-christmas-audio');
      const startBtn = document.getElementById('start');
      const againBtn = document.getElementById('again');
      const soundBtn = document.getElementById('sound');

      function rebuildDeterministicState() {
        let seed = (Number(cfg.seed) || 777) >>> 0;
        const r = () => {
          seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
          return seed / 4294967296;
        };
        const list = (n, f) => Array.from({ length: n }, (_, i) => f(i));

        snow = list(480, () => [r() * 2200 - 1100, r() * 2000, r() * 2 + 0.4, r() * 7]);
        tree = list(7200, (i) => {
          const k = i % 9;
          const u = r();
          const h = (k + u) / 9;
          const b = (29 + k * 24) * (0.46 + 0.54 * u) * Math.sqrt(r());
          const a = r() * 6.283;
          return [h, b, a, 193 + h * 465 + u * u * 15 + r() * 12, Math.pow(r(), 4) * 2.2 + 0.55, r(), r()];
        });

        // Deterministic offscreen glyph sampling for "Merry Christmas"
        words = [];
        const m = document.createElement('canvas');
        m.width = 900;
        m.height = 150;
        const q = m.getContext('2d');
        q.font = `italic 96px ${PEN_FONT}`;
        q.textAlign = 'center';
        q.fillStyle = '#fff';
        q.fillText('Merry Christmas', 450, 108);
        const d = q.getImageData(0, 0, 900, 150).data;
        for (let y = 0; y < 150; y += 2) {
          for (let x = 0; x < 900; x += 2) {
            if (d[4 * (y * 900 + x) + 3] > 80) {
              words.push([x - 450, y - 108, r(), r()]);
            }
          }
        }

        // Map editable codeLines onto original timestamps (substitute recipient into line 0 if default)
        const srcLines = Array.isArray(cfg.codeLines) && cfg.codeLines.length > 0
          ? cfg.codeLines
          : DEFAULT_CODE_LINES.map((x) => x[1]);
        timedCodeLines = srcLines.slice(0, 14).map((lineText, idx) => {
          const at = idx < DEFAULT_CODE_LINES.length ? DEFAULT_CODE_LINES[idx][0] : 17.5 + (idx - DEFAULT_CODE_LINES.length) * 0.8;
          let txt = String(lineText || '');
          if (idx === 0 && txt === 'const to = "my dear";' && cfg.recipient && cfg.recipient !== 'my dear') {
            txt = `const to = "${cfg.recipient}";`;
          }
          return [at, txt];
        });

        if (audioEl) {
          if (cfg.audioAsset) audioEl.src = cfg.audioAsset;
          else audioEl.removeAttribute('src');
        }
        if (againBtn) {
          againBtn.style.display = cfg.replayEnabled === false ? 'none' : '';
        }
      }

      rebuildDeterministicState();

      function label(s, x, y, font, color = WCOL, a = 1, align = 'center') {
        c.globalAlpha = C(a);
        c.fillStyle = color;
        c.font = font;
        c.textAlign = align;
        c.fillText(s, x, y);
      }

      function glow(x, y, size, col, a) {
        const g = c.createRadialGradient(x, y, 0, x, y, size);
        g.addColorStop(0, col);
        g.addColorStop(1, col.length === 7 ? col + '00' : 'rgba(0,0,0,0)');
        c.globalAlpha = C(a);
        c.fillStyle = g;
        c.fillRect(x - size, y - size, size * 2, size * 2);
      }

      function dot(x, y, z, col, a) {
        c.fillStyle = col;
        c.globalAlpha = C(a);
        c.beginPath();
        c.arc(x, y, z, 0, 7);
        c.fill();
      }

      function star(x, y, z, a = 1) {
        const P = cfg.particleColor || '#ff93bf';
        glow(x, y, z * 2, P, a * 0.55);
        c.globalAlpha = C(a);
        c.fillStyle = WCOL;
        c.beginPath();
        for (let i = 0; i < 8; i++) {
          const f = i % 2 ? 0.17 : 1;
          c.lineTo(x + cos((i * PI) / 4) * z * f, y + sin((i * PI) / 4) * z * f * 1.35);
        }
        c.fill();
      }

      function renderLetter(t, small) {
        const P = cfg.particleColor || '#ff93bf';
        c.save();
        if (small) {
          c.translate(-342, 408);
          c.scale(0.79, 0.79);
        } else {
          c.translate(-655, 250);
        }
        for (let i = 0; i < timedCodeLines.length; i++) {
          const [at, s] = timedCodeLines[i];
          if (t < at) continue;
          const str = s.slice(0, 1 + Math.floor((t - at) * 24));
          const y = i * 32;
          label(String(i + 1).padStart(2, '0'), 0, y, '15px monospace', '#ad88aa', 0.7, 'left');
          let x = 40;
          for (const part of str.split(/("[^"]*"?|const|let|more|less)/)) {
            if (!part) continue;
            const col = s.startsWith('//')
              ? '#c499b5'
              : part.startsWith('"')
                ? P
                : /const|let|more|less/.test(part)
                  ? '#dfafff'
                  : WCOL;
            label(part, x, y, '18px monospace', col, 0.96, 'left');
            x += c.measureText(part).width;
          }
          const nextAt = timedCodeLines[i + 1] ? timedCodeLines[i + 1][0] : 18;
          if (t < nextAt && sin(t * 10) > 0) {
            c.fillStyle = WCOL;
            c.globalAlpha = 0.95;
            c.fillRect(x, y - 17, 2, 20);
          }
        }
        c.restore();

        c.save();
        if (small) {
          c.translate(15, 407);
          c.scale(0.88, 0.88);
        } else {
          c.translate(330, 287);
        }
        label(cfg.recipient || 'my dear', 0, 0, `italic 60px ${PEN_FONT}`, P, ease((t - 2.9) * 1.7), 'left');
        const gLines = Array.isArray(cfg.greetingLines) && cfg.greetingLines.length > 0
          ? cfg.greetingLines
          : DEFAULT_GREETING_LINES;
        gLines.slice(0, 8).forEach((s, i) => {
          const at = i < GREETING_TIMES.length ? GREETING_TIMES[i] : 15.2 + (i - GREETING_TIMES.length) * 0.8;
          const f = ease((t - at) * 1.5);
          const gx = i === 5 && gLines.length === 6 ? 112 : 0;
          const gy = 64 + Math.min(i, 4) * 51 + (i > 1 ? 20 : 0) + (i > 5 ? (i - 5) * 48 : 0) + 10 * (1 - f);
          label(String(s || ''), gx, gy, '28px "Songti SC", "SimSun", "PingFang SC", serif', WCOL, f, 'left');
        });
        c.restore();
      }

      function renderGift(t) {
        const P = cfg.particleColor || '#ff93bf';
        const D = cfg.heartColor || '#ff488f';
        const f = ease((t - 15.3) / 1.1);
        const o = ease((t - 17) * 2);
        const v = ease((t - 19.1) / 1.5);
        if (!f) return;
        c.save();
        c.translate(0, 691 - 54 * f);
        c.scale(f, f);
        glow(0, 0, 145, P, 0.38 + o - v);
        c.globalAlpha = 1 - v;
        c.fillStyle = P;
        c.fillRect(-42, -4, 84, 55);
        c.fillStyle = WCOL;
        c.fillRect(-7, -4, 14, 55);
        c.translate(-40 * o, -12 - 103 * o);
        c.rotate(-o * 0.52);
        c.fillStyle = D;
        c.fillRect(-47, -10, 94, 20);
        c.fillStyle = WCOL;
        c.fillRect(-7, -10, 14, 20);
        c.strokeStyle = WCOL;
        c.lineWidth = 4;
        for (const j of [-1, 1]) {
          c.beginPath();
          c.moveTo(0, -10);
          c.bezierCurveTo(j * 52, -10, j * 21, -50, 0, -10);
          c.stroke();
        }
        c.restore();
        if (v > 0 && v < 1) {
          for (let i = 0; i < 450; i++) {
            dot(
              42 * sin(i * 43) * (1 - v) + tree[i][1] * cos(i) * v,
              640 + 42 * cos(i * 7) * (1 - v) - (640 - tree[i][3]) * v,
              1.8,
              i % 2 ? P : WCOL,
              1 - v * v,
            );
          }
        }
      }

      function renderScene(t) {
        const P = cfg.particleColor || '#ff93bf';
        const D = cfg.heartColor || '#ff488f';
        const u = t - 2;
        if (u < 0.6) {
          for (let i = 25; i >= 0; i--) {
            const f = C((t - i * 0.015) / 2);
            star(86 * sin(f * PI), -65 + 755 * f * f, i ? 3 : 15, (1 - i / 26) * C(-u * 2 + 1));
          }
        }
        for (let i = 0; i < 5; i++) {
          const v = (u - i * 0.32) / 3;
          if (v > 0 && v < 1) {
            c.strokeStyle = P;
            c.lineWidth = 2;
            c.globalAlpha = 0.85 * (1 - v);
            c.beginPath();
            c.ellipse(0, 690, 390 * Math.sqrt(v), 59 * Math.sqrt(v), 0, 0, 7);
            c.stroke();
          }
        }
        if (t < 3.55) return;
        glow(0, 489, 314, D, 0.21 * ease(t - 4));
        for (let idx = 0; idx < tree.length; idx++) {
          const [h, b, a, y, z, l, j] = tree[idx];
          const f = ease((t - 3.55 - (1 - h) * 2.28 - j * 0.34) / 1.22);
          if (!f) continue;
          const theta = a + 0.105 * t + 1.4 * (1 - f);
          const x = (b + 310 * (1 - f)) * cos(theta);
          const Y = y + sin(theta) * b * 0.163 + (1 - f) * (690 - y - 185 * l) + 2 * sin(2 * t + a);
          const A = f * (0.68 + 0.27 * sin(theta) + 0.16 * sin(t * 3 + l * 65));
          if (z > 2.47) glow(x, Y, 11, P, A * 0.58);
          dot(x, Y, z, l > 0.68 ? WCOL : l > 0.24 ? P : D, A);
          if (j > 0.992) star(x, Y, 4 + 4 * sin(t * 3 + a), A);
        }
        for (let i = 0; i < 1600; i++) {
          const h = i / 1600;
          if (h > (t - 7) / 2.45) break;
          const a = h * 29 + 0.28 * t;
          const b = 256 * Math.pow(1 - h, 0.82);
          const x = cos(a) * b;
          const y = 660 - 478 * h + sin(a) * b * 0.17 + 2 * sin(i * 9);
          const A = 0.57 + 0.43 * sin(a);
          if (i % 5 === 0) glow(x, y, 13, P, A * 0.55);
          dot(x, y, 1.65, WCOL, A);
          if (i % 73 === 0) star(x, y, 9, A);
        }
        const hf = ease((t - 9.25) * 2);
        if (hf) {
          c.save();
          c.translate(0, 157);
          const z = hf * (1 + 0.07 * sin(t * 4));
          c.scale(z, z);
          glow(0, 0, 105, D, 0.85);
          c.shadowColor = P;
          c.shadowBlur = 19;
          label('♥', 0, 24, '78px serif', '#ffbad6');
          c.restore();
          for (let i = 0; i < 24; i++) {
            const k = C((t - 9.4) / 1.35);
            star(120 * k * cos(i * 5), 157 + 103 * k * sin(i * 5), 5, k ? 1 - k : 0);
          }
        }
        renderGift(t);
      }

      function resolvePhase(t, isOpen) {
        if (!isOpen) return 'envelope_idle';
        if (t < 2.0) return 'star_drop_and_code';
        if (t < 3.55) return 'water_ripple';
        if (t < 9.25) return 'tree_grow_and_letter';
        if (t < 15.3) return 'heart_lit_and_wishes';
        if (t < 17.0) return 'gift_appear';
        if (t < 19.3) return 'gift_open_and_particle_words';
        return 'merry_christmas_finale';
      }

      function renderFrame(rawT) {
        const t = C(Number(rawT) / DURATION) * DURATION;
        const isOpen = opened || (cfg.autoOpenOnSeek && t > 0.001);
        const w = canvas.width;
        const h = canvas.height;
        const small = w / h < 1;
        const s = Math.min(w / (small ? 760 : 1440), h / (small ? 1430 : 900));
        const P = cfg.particleColor || '#ff93bf';
        const D = cfg.heartColor || '#ff488f';

        c.setTransform(s, 0, 0, s, w / 2, h / 2);
        c.globalAlpha = 1;
        c.fillStyle = cfg.backgroundColor || '#100d20';
        c.fillRect(-w / s, -h / s, (2 * w) / s, (2 * h) / s);
        glow(0, 80, 810, '#632647', 0.52);

        const time = t;
        for (let i = 0; i < snow.length; i++) {
          const [x, y, z, a] = snow[i];
          const Y = ((y + time * z * 8) % 2000) - 1000;
          dot(x + 13 * sin(time * 0.45 + a), Y, z * 0.67, a > 3 ? P : WCOL, 0.43 + 0.32 * sin(a * 7 + time));
          if (a > 6.8) star(x, Y, 5, 0.7);
        }

        if (!isOpen) {
          const k = small ? 1.42 : 1;
          c.scale(k, k);
          glow(0, -90, 240, P, 0.18);
          c.save();
          c.translate(0, -150 + 6 * sin(time * 1.6));
          c.rotate(-0.12);
          c.globalAlpha = 1;
          c.fillStyle = '#ffdbeb';
          c.fillRect(-91, -56, 182, 112);
          c.fillStyle = P;
          c.beginPath();
          c.moveTo(-91, -56);
          c.lineTo(0, 15);
          c.lineTo(91, -56);
          c.fill();
          label('♥', 0, 23, '45px serif', '#bd396e');
          c.restore();
          label(cfg.recipient || 'my dear', 0, 36, `italic 84px ${PEN_FONT}`, WCOL, 1, 'center');
          star(109, -218, 13);
          star(-114, -113, 8);
        } else {
          c.translate(0, small ? -675 : -450);
          if (small) c.translate(0, -35);
          renderScene(t);

          // Live horizontal scanline water mirror reflection
          const y = 690;
          const mid = h / 2 + s * (small ? -710 : -450);
          c.save();
          c.translate(0, 2 * y);
          c.scale(1, -1);
          for (let i = 0; i < 150; i += 2) {
            c.globalAlpha = 0.34 * (1 - i / 150);
            const sy = mid + (y - i - 2) * s;
            if (sy >= 0 && sy + 2 * s <= h) {
              c.drawImage(
                canvas,
                Math.max(0, w / 2 - 315 * s),
                sy,
                Math.min(w, 630 * s),
                2 * s,
                -315 + sin(i * 3 + t * 3) * (2 + i * 0.19),
                y - i - 2,
                630,
                2,
              );
            }
          }
          c.restore();

          if (small) c.translate(0, 408);
          renderLetter(t, small);

          if (t > 17) {
            const Y = small ? 858 : 831;
            const F = ease((t - 19.3) / 1.4);
            for (let wi = 0; wi < words.length; wi++) {
              const [wx, wy, j, l] = words[wi];
              const f = ease((t - 17 - j * 0.83 - wx * 0.001) / 2.25);
              const q = 4 * f * (1 - f);
              if (f > 0) {
                dot(
                  f * wx + q * (j - 0.5) * 380,
                  (637 - (small ? 408 : 0)) * (1 - f) + (Y + wy) * f - q * (110 + l * 215),
                  0.8 + l,
                  j > 0.45 ? P : WCOL,
                  (1 - F * 0.88) * C(f * 6),
                );
              }
            }
            c.shadowBlur = 17;
            c.shadowColor = P;
            label('Merry Christmas', 0, Y, `italic 96px ${PEN_FONT}`, WCOL, F);
            c.shadowBlur = 0;
            star(290, Y - 49, 8 + 3 * sin(t * 3), F);
          }
        }

        const phase = resolvePhase(t, isOpen);
        const sampledT = Number(t.toFixed(3));
        const gLinesStr = (Array.isArray(cfg.greetingLines) ? cfg.greetingLines : DEFAULT_GREETING_LINES).join('|');
        const cLinesStr = timedCodeLines.map((x) => x[1]).join('|');
        const objects = [
          { objectId: 'obj-envelope', visible: !isOpen, opacity: !isOpen ? 1.0 : 0.0, color: P, text: cfg.recipient || 'my dear', lifecycle: [0, 0.5], sampledTimeSec: sampledT },
          { objectId: 'obj-code-lines', visible: isOpen, opacity: isOpen ? 0.96 : 0.0, color: WCOL, text: cLinesStr, lifecycle: [0, 22.0], sampledTimeSec: sampledT },
          { objectId: 'obj-star-drop', visible: isOpen && t <= 2.6, opacity: isOpen && t <= 2.6 ? 1.0 : 0.0, color: P, text: '', lifecycle: [0, 2.6], sampledTimeSec: sampledT },
          { objectId: 'obj-water-ripple', visible: isOpen && t >= 2.0 && t <= 6.3, opacity: isOpen && t >= 2.0 && t <= 6.3 ? 0.85 : 0.0, color: P, text: '', lifecycle: [2.0, 6.3], sampledTimeSec: sampledT },
          { objectId: 'obj-tree-particles', visible: isOpen && t >= 3.55, opacity: isOpen && t >= 3.55 ? 1.0 : 0.0, color: P, text: '', lifecycle: [3.55, 22.0], sampledTimeSec: sampledT },
          { objectId: 'obj-heart', visible: isOpen && t >= 9.25, opacity: isOpen && t >= 9.25 ? Number(ease((t - 9.25) * 2).toFixed(3)) : 0.0, color: D, text: '♥', lifecycle: [9.25, 22.0], sampledTimeSec: sampledT },
          { objectId: 'obj-letter', visible: isOpen && t >= 2.9, opacity: isOpen && t >= 2.9 ? Number(ease((t - 2.9) * 1.7).toFixed(3)) : 0.0, color: WCOL, text: `${cfg.recipient || 'my dear'}|${gLinesStr}`, lifecycle: [2.9, 22.0], sampledTimeSec: sampledT },
          { objectId: 'obj-gift', visible: isOpen && t >= 15.3 && t <= 20.6, opacity: isOpen && t >= 15.3 && t <= 20.6 ? Number((1 - ease((t - 19.1) / 1.5)).toFixed(3)) : 0.0, color: P, text: '', lifecycle: [15.3, 20.6], sampledTimeSec: sampledT },
          { objectId: 'obj-merry-christmas', visible: isOpen && t >= 17.0, opacity: isOpen && t >= 17.0 ? Number(ease((t - 19.3) / 1.4).toFixed(3)) : 0.0, color: WCOL, text: 'Merry Christmas', lifecycle: [17.0, 22.0], sampledTimeSec: sampledT },
        ];

        lastProbe = {
          templateId: 'tpl-christmas-code-letter',
          templateVersion: '1.0.0-adapter',
          timeSec: sampledT,
          durationSec: DURATION,
          opened: isOpen,
          phase,
          treeParticleCount: tree.length,
          wordParticleCount: words.length,
          audioMuted,
          objects,
          configSnapshot: {
            recipient: cfg.recipient,
            codeLines: cfg.codeLines,
            greetingLines: cfg.greetingLines,
            particleColor: cfg.particleColor,
            backgroundColor: cfg.backgroundColor,
            heartColor: cfg.heartColor,
            audioAsset: cfg.audioAsset || '',
            replayEnabled: cfg.replayEnabled !== false,
            seed: cfg.seed,
          },
        };

        const pEl = document.querySelector('[data-cv-obj="christmas_stage"]');
        if (pEl) pEl.setAttribute('data-cv-state', `${phase}:${cfg.recipient}`);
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
        curT = Math.min(DURATION, curT + (ts - lastTs) / 1000);
        lastTs = ts;
        renderFrame(curT);
        if (curT < DURATION) rafId = requestAnimationFrame(tick);
        else playing = false;
      }

      function openCard() {
        opened = true;
        curT = 0;
        if (startBtn) startBtn.hidden = true;
        if (againBtn && cfg.replayEnabled !== false) againBtn.hidden = false;
        if (audioEl && audioEl.src && !audioMuted) {
          audioEl.currentTime = 0;
          audioEl.play().catch(() => {});
        }
        renderFrame(0);
        playing = true;
        lastTs = 0;
        rafId = requestAnimationFrame(tick);
      }

      const api = {
        durationSec: DURATION,
        openCard,
        seek(t) {
          curT = C(Number(t) / DURATION) * DURATION;
          if (curT > 0.001 && cfg.autoOpenOnSeek) {
            opened = true;
            if (startBtn) startBtn.hidden = true;
          }
          renderFrame(curT);
        },
        play() {
          if (!opened) {
            openCard();
            return;
          }
          if (playing) return;
          playing = true;
          lastTs = 0;
          rafId = requestAnimationFrame(tick);
        },
        pause() {
          playing = false;
          if (rafId) cancelAnimationFrame(rafId);
          if (audioEl) audioEl.pause();
        },
        replay() {
          if (cfg.replayEnabled === false) return;
          openCard();
        },
        toggleAudio() {
          audioMuted = !audioMuted;
          if (audioEl) audioEl.muted = audioMuted;
          if (soundBtn) soundBtn.textContent = audioMuted ? '♫ 关' : '♫ 开';
          renderFrame(curT);
          return !audioMuted;
        },
        exportConfigJson() {
          return JSON.stringify(lastProbe.configSnapshot || cfg, null, 2);
        },
        applyPatch(patch) {
          if (!patch || typeof patch !== 'object') return;
          Object.assign(cfg, patch);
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

      if (startBtn) startBtn.onclick = () => api.openCard();
      if (againBtn) againBtn.onclick = () => api.replay();
      if (soundBtn) soundBtn.onclick = () => api.toggleAudio();

      global.__canvloomAdapterProbe = () => api.getProbe();
      global.__canvloomMotion = api;
      renderFrame(0);
      return api;
    },
  };
})(window);
