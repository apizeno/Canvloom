/* Canvloom Reusable Effect Module 4: ParticleFormation
 * Deterministic offscreen glyph point sampler + parabolic-arc particle morphing
 * (q = 4*f*(1-f)) for Year ("2027") and multi-greeting particle text.
 * Supports particleTextEnabled toggle and safe readability halo. Zero Math.random.
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });
  T7.effects = T7.effects || {};

  function sampleTextPoints(text, w, h, fontSize, centerY, rand, maxPoints) {
    const off = document.createElement('canvas');
    off.width = w;
    off.height = h;
    const octx = off.getContext('2d');
    octx.fillStyle = '#000';
    octx.fillRect(0, 0, w, h);
    octx.fillStyle = '#fff';
    octx.font = `900 ${fontSize}px "PingFang SC", "Microsoft YaHei", "Segoe UI", "Arial Black", sans-serif`;
    octx.textAlign = 'center';
    octx.textBaseline = 'middle';
    octx.fillText(String(text || ''), w / 2, centerY);

    const data = octx.getImageData(0, 0, w, h).data;
    const step = Math.max(3, Math.round(Math.min(w, h) / 150));
    const yMin = Math.max(0, Math.round(centerY - fontSize * 0.72));
    const yMax = Math.min(h, Math.round(centerY + fontSize * 0.72));
    const xMin = Math.round(w * 0.05);
    const xMax = Math.round(w * 0.95);

    const pts = [];
    for (let y = yMin; y < yMax; y += step) {
      for (let x = xMin; x < xMax; x += step) {
        if (data[(y * w + x) * 4] > 135) {
          pts.push({ x, y });
        }
      }
    }

    // Deterministic Fisher-Yates shuffle for uniform density
    for (let i = pts.length - 1; i > 0; i--) {
      const j = Math.floor(rand() * (i + 1));
      const tmp = pts[i];
      pts[i] = pts[j];
      pts[j] = tmp;
    }

    if (maxPoints && pts.length > maxPoints) {
      return pts.slice(0, maxPoints);
    }
    return pts;
  }

  function renderMorphParticles(env, opts) {
    const { ctx, t, sprites, config, math } = env;
    const { clamp, lerp, easeInOutQuint } = math;
    const particles = opts.particles || [];
    const progress = clamp(opts.progress || 0, 0, 1);
    const alpha = clamp(opts.alpha != null ? opts.alpha : 1, 0, 1);
    const arcHeight = opts.arcHeight != null ? opts.arcHeight : 42;
    const breathe = opts.breathe != null ? opts.breathe : 1.0;
    const intensity = clamp(Number(config.visualIntensity) || 1.0, 0.4, 1.8);
    const density = clamp(Number(config.particleDensity) || 1.0, 0.4, 2.0);
    const limit = Math.max(80, Math.min(particles.length, Math.round(particles.length * Math.min(1, density))));

    if (alpha <= 0.01 || limit === 0) return 0;

    ctx.save();
    ctx.globalCompositeOperation = 'lighter';

    for (let i = 0; i < limit; i++) {
      const p = particles[i];
      const localP = clamp((progress - (p.delay || 0) * 0.25) / 0.75, 0, 1);
      const e = easeInOutQuint(localP);
      // Parabolic arc flight (inspired by Christmas.html glyph flight)
      const q = 4 * localP * (1 - localP);
      const swirl = (1 - e) * (p.swirlRadius || 28);
      const ang = (p.swirlAngle || 0) + t * 2.4;

      const x = lerp(p.sx, p.tx, e) + Math.cos(ang) * swirl;
      const y = lerp(p.sy, p.ty, e) + Math.sin(ang) * swirl * 0.6 - q * arcHeight;
      const bx = x + Math.sin(t * 3.1 + p.phase) * 1.15 * e * breathe;
      const by = y + Math.cos(t * 2.7 + p.phase) * 1.15 * e * breathe;

      const spr = sprites[p.col] || sprites.textGlow || sprites.gold;
      const sz = (p.sz || 6.0) * lerp(1.35, 0.96, e) * intensity;
      ctx.globalAlpha = clamp(alpha * (0.65 + 0.35 * Math.sin(t * 4.2 + p.phase)), 0.12, 0.98);
      ctx.drawImage(spr, bx - sz / 2, by - sz / 2, sz, sz);
    }

    ctx.restore();
    return limit;
  }

  T7.effects.ParticleFormation = {
    sampleTextPoints,
    renderMorphParticles,
  };
})(window);
