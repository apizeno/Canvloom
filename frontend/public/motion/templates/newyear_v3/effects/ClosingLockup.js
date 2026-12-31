/* Canvloom Reusable Effect Module 7: ClosingLockup
 * Warm living ember coda, glowing date lockup, optional governed Logo (or optical 4-point
 * star fallback emblem) without any harsh white-card cut. 100% deterministic.
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });
  T7.effects = T7.effects || {};

  function render(env, opts) {
    const { ctx, t, state, config, sprites, logoImg, math } = env;
    const { clamp, smoothstep } = math;
    const { W, H, isPortrait } = state;

    const tStart = opts.tStart != null ? opts.tStart : 17.6;
    if (t < tStart) return { lockupAlpha: 0 };

    const alpha = smoothstep(tStart, tStart + 0.75, t);
    const dateY = isPortrait ? H * 0.78 : H * 0.80;
    const dateFont = isPortrait ? Math.round(W * 0.036) : Math.round(H * 0.035);

    ctx.save();

    // Soft warm amber horizon glow grounding the closing frame
    ctx.globalCompositeOperation = 'lighter';
    const gGrad = ctx.createRadialGradient(W * 0.5, H * 0.96, 10, W * 0.5, H * 0.96, W * 0.55);
    gGrad.addColorStop(0, 'rgba(251, 191, 36, 0.24)');
    gGrad.addColorStop(0.55, 'rgba(216, 61, 145, 0.12)');
    gGrad.addColorStop(1, 'rgba(0, 0, 0, 0)');
    ctx.globalAlpha = alpha;
    ctx.fillStyle = gGrad;
    ctx.fillRect(0, 0, W, H);

    // Subtle divider hairlines & date
    ctx.globalCompositeOperation = 'source-over';
    ctx.font = `600 ${dateFont}px "Cascadia Mono", "Consolas", monospace`;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    ctx.globalAlpha = clamp(alpha * 0.88, 0, 0.92);
    ctx.fillStyle = '#cbd5e1';
    const dateStr = config.dateText || '2027.01.01';
    ctx.fillText(dateStr, W / 2, dateY);

    const halfDate = ctx.measureText(dateStr).width / 2 + 16;
    ctx.strokeStyle = 'rgba(248, 216, 165, 0.42)';
    ctx.lineWidth = 1.2;
    ctx.beginPath();
    ctx.moveTo(W / 2 - halfDate - 48, dateY);
    ctx.lineTo(W / 2 - halfDate, dateY);
    ctx.moveTo(W / 2 + halfDate, dateY);
    ctx.lineTo(W / 2 + halfDate + 48, dateY);
    ctx.stroke();

    // Optional governed Logo or optical 4-point star fallback emblem
    const logoY = isPortrait ? H * 0.865 : H * 0.89;
    const logoH = isPortrait ? 34 : 30;
    if (logoImg && logoImg.complete && logoImg.naturalWidth > 0) {
      const ratio = logoImg.naturalWidth / Math.max(1, logoImg.naturalHeight);
      const drawW = Math.min(130, logoH * ratio);
      const drawH = drawW / Math.max(0.1, ratio);
      ctx.globalAlpha = clamp(alpha * 0.92, 0, 0.96);
      ctx.drawImage(logoImg, W / 2 - drawW / 2, logoY - drawH / 2, drawW, drawH);
    } else {
      ctx.globalCompositeOperation = 'lighter';
      ctx.globalAlpha = clamp(alpha * 0.82, 0, 0.9);
      ctx.drawImage(sprites.textGlow || sprites.gold, W / 2 - 18, logoY - 18, 36, 36);
      if (T7.effects.StarDropEffect && T7.effects.StarDropEffect.drawStar8) {
        T7.effects.StarDropEffect.drawStar8(ctx, W / 2, logoY, 9, '#fef9c3', alpha * 0.9);
      }
    }

    ctx.restore();
    return { lockupAlpha: Number(alpha.toFixed(3)) };
  }

  T7.effects.ClosingLockup = { render };
})(window);
