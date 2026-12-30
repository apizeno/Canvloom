/* Canvloom Reusable Effect Module 3: RippleEffect
 * Expanding concentric perspective water ripples triggered by starlight impact,
 * plus subtle horizontal reflection shimmer below the horizon plane. 100% deterministic.
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });
  T7.effects = T7.effects || {};

  function render(env, opts) {
    const { ctx, t, state, config, sprites, math } = env;
    const { clamp, easeOutCubic } = math;
    const { W, H } = state;

    const tImpact = opts.tImpact != null ? opts.tImpact : 3.15;
    const duration = opts.duration != null ? opts.duration : 2.1;
    const cx = opts.cx != null ? opts.cx : W * 0.50;
    const cy = opts.cy != null ? opts.cy : H * 0.66;
    const intensity = clamp(Number(config.visualIntensity) || 1.0, 0.4, 1.8);

    if (t < tImpact || t > tImpact + duration) {
      return { active: false, leadRadius: 0, strength: 0 };
    }

    const dt = t - tImpact;
    const maxR = Math.min(W, H) * 0.58;
    let leadRadius = 0;
    let peakStrength = 0;

    ctx.save();
    ctx.globalCompositeOperation = 'lighter';

    // 5 staggered concentric perspective ellipses
    for (let r = 0; r < 5; r++) {
      const rt = dt - r * 0.16;
      if (rt <= 0 || rt >= 1.55) continue;
      const p = clamp(rt / 1.55, 0, 1);
      const radius = easeOutCubic(p) * maxR;
      const alpha = Math.pow(1 - p, 1.55) * (r === 0 ? 0.92 : 0.65) * intensity;
      if (r === 0) {
        leadRadius = radius;
        peakStrength = Math.pow(1 - p, 1.2);
      }

      ctx.strokeStyle = r % 2 === 0 ? (config.textColor || '#f8d8a5') : (config.rainColor || '#d83d91');
      ctx.lineWidth = Math.max(1.0, (3.2 - r * 0.45) * (1 - p * 0.6));
      ctx.globalAlpha = clamp(alpha, 0, 0.95);
      ctx.beginPath();
      ctx.ellipse(cx, cy, radius, radius * 0.24, 0, 0, Math.PI * 2);
      ctx.stroke();

      // Specular shimmer knots along the leading ripple ring
      if (r < 2) {
        for (let k = 0; k < 8; k++) {
          const ang = (k / 8) * Math.PI * 2 + r * 0.4 + dt * 0.5;
          const sx = cx + Math.cos(ang) * radius;
          const sy = cy + Math.sin(ang) * radius * 0.24;
          const d = 14 * (1 - p * 0.5);
          ctx.globalAlpha = clamp(alpha * 0.7, 0, 0.85);
          ctx.drawImage(sprites.white, sx - d / 2, sy - d / 2, d, d);
        }
      }
    }

    // Subtle water-plane reflection scanlines below impact point
    const reflAlpha = Math.pow(1 - clamp(dt / duration, 0, 1), 1.3) * 0.42 * intensity;
    if (reflAlpha > 0.01) {
      for (let s = 0; s < 10; s++) {
        const sy = cy + 12 + s * ((H - cy) / 11);
        const halfW = (180 - s * 13) * (0.6 + 0.4 * easeOutCubic(clamp(dt / 0.8, 0, 1)));
        const shift = Math.sin(dt * 7.5 + s * 1.1) * (6 + s * 1.4);
        ctx.fillStyle = s % 2 === 0 ? (config.textColor || '#f8d8a5') : (config.rainColor || '#d83d91');
        ctx.globalAlpha = clamp(reflAlpha * (1 - s / 12), 0, 0.45);
        ctx.fillRect(cx - halfW + shift, sy, halfW * 2, 1.8);
      }
    }

    ctx.restore();
    return { active: true, leadRadius, strength: peakStrength };
  }

  T7.effects.RippleEffect = { render };
})(window);
