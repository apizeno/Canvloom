/* Canvloom Reusable Effect Module 2: StarDropEffect
 * Luminous 8-point starlight dropping along a graceful curved arc from outside the viewport
 * to the center horizon impact point, trailing glittering stardust. 100% deterministic.
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });
  T7.effects = T7.effects || {};

  function drawStar8(ctx, x, y, r, color, alpha) {
    ctx.save();
    ctx.translate(x, y);
    ctx.globalAlpha = alpha;
    ctx.fillStyle = color;
    ctx.beginPath();
    for (let i = 0; i < 16; i++) {
      const ang = (i * Math.PI) / 8;
      const rad = i % 2 === 0 ? r : r * 0.24;
      const px = Math.cos(ang) * rad;
      const py = Math.sin(ang) * rad;
      if (i === 0) ctx.moveTo(px, py);
      else ctx.lineTo(px, py);
    }
    ctx.closePath();
    ctx.fill();
    ctx.restore();
  }

  function getStarPosition(env, t, tStart, tImpact) {
    const { state, math } = env;
    const { W, H, isPortrait } = state;
    const u = math.clamp((t - tStart) / Math.max(0.01, tImpact - tStart), 0, 1);
    const e = u * u * (2.2 - 1.2 * u); // accelerating graceful curve

    const sx = isPortrait ? W * 0.88 : W * 0.84;
    const sy = -H * 0.08;
    const ex = W * 0.50;
    const ey = isPortrait ? H * 0.64 : H * 0.66;
    const cx = isPortrait ? W * 0.66 : W * 0.62;
    const cy = H * 0.16;

    const inv = 1 - e;
    const x = inv * inv * sx + 2 * inv * e * cx + e * e * ex;
    const y = inv * inv * sy + 2 * inv * e * cy + e * e * ey;
    return { x, y, u, ex, ey };
  }

  function render(env, opts) {
    const { ctx, t, sprites, config, math } = env;
    const { clamp } = math;
    const tStart = opts.tStart != null ? opts.tStart : 2.0;
    const tImpact = opts.tImpact != null ? opts.tImpact : 3.15;
    const intensity = clamp(Number(config.visualIntensity) || 1.0, 0.4, 1.8);

    const pos = getStarPosition(env, t, tStart, tImpact);
    if (t < tStart || t > tImpact + 0.55) {
      return { impacted: t >= tImpact, impactPoint: { x: pos.ex, y: pos.ey }, active: false };
    }

    ctx.save();
    ctx.globalCompositeOperation = 'lighter';

    if (t <= tImpact) {
      // Curved glittering stardust wake trail (22 deterministic historical samples)
      for (let k = 1; k <= 22; k++) {
        const dt = t - k * 0.032;
        if (dt < tStart) continue;
        const p = getStarPosition(env, dt, tStart, tImpact);
        const fade = Math.pow(1 - k / 23, 1.5);
        const wobbleX = Math.sin(k * 2.1 + t * 12) * k * 0.7;
        const wobbleY = Math.cos(k * 1.7 + t * 10) * k * 0.45;
        const spr = k % 3 === 0 ? (sprites.textGlow || sprites.gold) : (sprites.rainGlow || sprites.cyan);
        const sz = (18 - k * 0.55) * intensity;
        ctx.globalAlpha = clamp(fade * 0.85, 0, 0.9);
        ctx.drawImage(spr, p.x + wobbleX - sz / 2, p.y + wobbleY - sz / 2, sz, sz);
      }

      // Main luminous 8-point starlight head + optical anamorphic flare
      const haloSz = 88 * intensity;
      ctx.globalAlpha = clamp(0.95 * intensity, 0, 1);
      ctx.drawImage(sprites.textGlow || sprites.gold, pos.x - haloSz / 2, pos.y - haloSz / 2, haloSz, haloSz);
      const flareW = 140 * intensity;
      const flareH = 22 * intensity;
      ctx.globalAlpha = 0.72;
      ctx.drawImage(sprites.flareGold, pos.x - flareW / 2, pos.y - flareH / 2, flareW, flareH);

      drawStar8(ctx, pos.x, pos.y, 18 * intensity, '#ffffff', 0.98);
      drawStar8(ctx, pos.x, pos.y, 10 * intensity, config.textColor || '#f8d8a5', 0.95);
    } else {
      // Impact flash bloom fading out over 0.55s
      const p = clamp(1 - (t - tImpact) / 0.55, 0, 1);
      const flashR = (70 + (1 - p) * 140) * intensity;
      ctx.globalAlpha = clamp(p * p * 0.95, 0, 1);
      ctx.drawImage(sprites.white, pos.ex - flashR, pos.ey - flashR, flashR * 2, flashR * 2);
      ctx.globalAlpha = clamp(p * 0.85, 0, 1);
      ctx.drawImage(sprites.flareGold, pos.ex - flashR * 1.4, pos.ey - 20, flashR * 2.8, 40);
    }

    ctx.restore();
    return {
      impacted: t >= tImpact,
      impactPoint: { x: pos.ex, y: pos.ey },
      active: true,
    };
  }

  T7.effects.StarDropEffect = {
    render,
    drawStar8,
    getStarPosition,
  };
})(window);
