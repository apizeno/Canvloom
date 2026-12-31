/* Canvloom Reusable Effect Module 1: CodeTextAnimator
 * Combines 3-layer depth-sorted glowing code rain (driven by rainColor, particleDensity,
 * particleSpeed, visualIntensity) with synchronized line-by-line syntax-highlighted code typing
 * and blinking cursor. 100% deterministic (zero Math.random).
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });
  T7.effects = T7.effects || {};

  function renderCodeRain(env, opts) {
    const { ctx, t, state, config, sprites, math } = env;
    const { clamp, smoothstep } = math;
    const { W, H } = state;

    const alphaScale = opts.alphaScale != null ? opts.alphaScale : 1.0;
    if (alphaScale <= 0.005) return 0;

    const density = clamp(Number(config.particleDensity) || 1.0, 0.4, 2.0);
    const speedMul = clamp(Number(config.particleSpeed) || 1.0, 0.4, 2.0);
    const intensity = clamp(Number(config.visualIntensity) || 1.0, 0.4, 1.8);
    const pullFactor = opts.pullFactor || 0;
    const rippleCenter = opts.rippleCenter || null;
    const rippleRadius = opts.rippleRadius || 0;
    const rippleStrength = opts.rippleStrength || 0;
    const cx = W * 0.5;
    const cy = H * 0.5;

    const maxCols = Math.max(12, Math.min(state.codeColumns.length, Math.round(state.codeColumns.length * Math.min(1, density))));
    let activeGlyphs = 0;

    ctx.save();
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';

    for (let i = 0; i < maxCols; i++) {
      const col = state.codeColumns[i];
      const depthFade = col.depth === 0 ? 0.40 : col.depth === 1 ? 0.72 : 1.0;
      const headY = ((col.y0 + t * col.speed * speedMul) % (H + col.len * col.fontSize * 1.35)) - col.fontSize;

      ctx.font = `${col.depth === 2 ? 700 : 500} ${col.fontSize}px "Cascadia Mono", "Consolas", monospace`;

      for (let j = 0; j < col.len; j++) {
        let gx = col.x;
        let gy = headY - j * col.fontSize * 1.18;
        if (gy < -col.fontSize * 2 || gy > H + col.fontSize * 2) continue;

        // Causal disturbance from S02 star impact ripple
        if (rippleCenter && rippleStrength > 0.01) {
          const dx = gx - rippleCenter.x;
          const dy = gy - rippleCenter.y;
          const dist = Math.hypot(dx, dy) || 1;
          const band = Math.exp(-Math.pow((dist - rippleRadius) / 56, 2));
          if (band > 0.02) {
            const push = band * rippleStrength * 34;
            gx += (dx / dist) * push;
            gy += (dy / dist) * push * 0.65;
          }
        }

        // Causal gravitational compression during S04 countdown
        if (pullFactor > 0.001) {
          gx = math.lerp(gx, cx + (gx - cx) * 0.16, pullFactor);
          gy = math.lerp(gy, cy + (gy - cy) * 0.16, pullFactor);
        }

        const tailRatio = 1 - j / col.len;
        const a = clamp(tailRatio * col.brightness * depthFade * alphaScale * intensity, 0, 1);
        if (a <= 0.02) continue;

        activeGlyphs++;
        const ch = col.chars[(j + Math.floor(t * 5.5 + i)) % col.chars.length];

        if (j === 0) {
          ctx.globalCompositeOperation = 'lighter';
          const headSpr = sprites.rainGlow || sprites.rose || sprites.cyan;
          const hs = col.fontSize * 2.5;
          ctx.globalAlpha = clamp(a * 0.85, 0, 0.95);
          ctx.drawImage(headSpr, gx - hs / 2, gy - hs / 2, hs, hs);

          ctx.globalCompositeOperation = 'source-over';
          ctx.globalAlpha = clamp(a, 0, 1);
          ctx.fillStyle = '#ffffff';
          ctx.fillText(ch, gx, gy);
        } else {
          ctx.globalCompositeOperation = 'source-over';
          ctx.globalAlpha = clamp(a * 0.88, 0, 0.95);
          ctx.fillStyle = col.tintHex || config.rainColor || '#d83d91';
          ctx.fillText(ch, gx, gy);
        }
      }
    }

    // Subtle bottom horizon bokeh band (inspired by 星雨迎新 horizon shimmer)
    const bokehAlpha = alphaScale * 0.45 * smoothstep(0.0, 1.0, t);
    if (bokehAlpha > 0.01 && state.horizonBokeh) {
      ctx.globalCompositeOperation = 'lighter';
      for (let b = 0; b < state.horizonBokeh.length; b++) {
        const bk = state.horizonBokeh[b];
        const bx = (bk.x + t * bk.drift * speedMul) % W;
        const by = bk.y + Math.sin(t * 1.8 + bk.phase) * 5;
        const tw = 0.55 + 0.45 * Math.sin(t * 2.6 + bk.phase);
        const spr = b % 3 === 0 ? (sprites.textGlow || sprites.gold) : (sprites.rainGlow || sprites.rose);
        const sz = bk.sz * 5.5;
        ctx.globalAlpha = clamp(bokehAlpha * tw * bk.alpha, 0, 0.65);
        ctx.drawImage(spr, bx - sz / 2, by - sz / 2, sz, sz);
      }
    }

    ctx.restore();
    return activeGlyphs;
  }

  function renderCodeOverlay(env, opts) {
    const { ctx, t, state, config, math } = env;
    const { clamp, smoothstep } = math;
    const { W, H, isPortrait } = state;

    const alpha = opts.alpha != null ? opts.alpha : 0;
    if (alpha <= 0.01) return 0;

    const year = config.year || '2027';
    const firstGreet = (Array.isArray(config.greetings) && config.greetings[0]) || config.greeting || '新年快乐';
    const lines = [
      { t0: 0.25, tokens: [{ c: '#c084fc', s: 'const ' }, { c: '#e2e8f0', s: 'targetYear = ' }, { c: '#fbbf24', s: `"${year}"` }, { c: '#94a3b8', s: ';' }] },
      { t0: 0.95, tokens: [{ c: '#c084fc', s: 'const ' }, { c: '#e2e8f0', s: 'starlight = ' }, { c: '#38bdf8', s: 'dropStar' }, { c: '#94a3b8', s: '(' }, { c: '#f472b6', s: '"midnight"' }, { c: '#94a3b8', s: ');' }] },
      { t0: 1.85, tokens: [{ c: '#64748b', s: '// ripple & awaken annual memories' }] },
      { t0: 2.55, tokens: [{ c: '#38bdf8', s: 'await ' }, { c: '#e2e8f0', s: 'igniteFireworks' }, { c: '#94a3b8', s: '(' }, { c: '#fbbf24', s: `"${firstGreet}"` }, { c: '#94a3b8', s: ');' }] },
    ];

    const padX = isPortrait ? W * 0.08 : W * 0.055;
    const startY = isPortrait ? H * 0.11 : H * 0.12;
    const fontSize = Math.round((isPortrait ? 13 : 15) * (Math.min(W, H) / 540));
    const lineH = Math.round(fontSize * 1.62);

    ctx.save();
    ctx.font = `500 ${fontSize}px "Cascadia Mono", "Consolas", "PingFang SC", monospace`;
    ctx.textAlign = 'left';
    ctx.textBaseline = 'middle';

    let visibleLines = 0;
    for (let i = 0; i < lines.length; i++) {
      const ln = lines[i];
      if (t < ln.t0) continue;
      const fullStr = ln.tokens.map((tk) => tk.s).join('');
      const charsToShow = Math.min(fullStr.length, Math.floor((t - ln.t0) * 28));
      if (charsToShow <= 0) continue;
      visibleLines++;

      const y = startY + i * lineH;
      let rem = charsToShow;
      let x = padX;
      ctx.globalAlpha = clamp(alpha * smoothstep(ln.t0, ln.t0 + 0.25, t), 0, 0.92);

      for (let k = 0; k < ln.tokens.length && rem > 0; k++) {
        const tk = ln.tokens[k];
        const seg = tk.s.slice(0, rem);
        rem -= seg.length;
        ctx.fillStyle = tk.c;
        ctx.fillText(seg, x, y);
        x += ctx.measureText(seg).width;
      }

      // Blinking cursor on the currently active typing line
      const isLastActive = i === lines.length - 1 || t < lines[i + 1].t0;
      if (isLastActive && Math.floor(t * 4) % 2 === 0) {
        ctx.fillStyle = config.textColor || '#f8d8a5';
        ctx.fillRect(x + 3, y - fontSize * 0.45, Math.max(2, fontSize * 0.45), fontSize * 0.9);
      }
    }

    ctx.restore();
    return visibleLines;
  }

  T7.effects.CodeTextAnimator = {
    renderCodeRain,
    renderCodeOverlay,
  };
})(window);
