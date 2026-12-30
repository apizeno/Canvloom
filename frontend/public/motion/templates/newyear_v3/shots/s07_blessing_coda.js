/* Shot Module S07: New Year Blessing Light-Sweep Reveal & Living Coda (18.0s–20.0s)
 * Blessing emerges via a warm ember light-ribbon sweep (NOT plain opacity fade-in),
 * accompanied by lightweight date, optional subtitle, and governed Logo or fallback star emblem.
 */
(function (global) {
  'use strict';
  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {} });

  T7.shots.S07 = {
    shotId: 'S07',
    startSec: 18.0,
    endSec: 20.0,
    render({ ctx, t, state, config, sprites, logoImg, math }) {
      if (t < 17.85) return { blessingState: 'hidden' };
      const { W, H, isPortrait } = state;
      const { clamp, lerp, smoothstep, easeOutCubic } = math;

      const u = easeOutCubic(clamp((t - 17.85) / 1.15, 0, 1));
      const baseY = isPortrait ? H * 0.56 : H * 0.66;
      const minDim = Math.min(W, H);

      ctx.save();

      // Golden light-sweep clip reveal for the greeting (emerges from moving ember beam!)
      const greetText = config.greeting || '新年快乐';
      const greetSize = Math.round(minDim * (isPortrait ? 0.088 : 0.095));
      ctx.font = `700 ${greetSize}px "PingFang SC", "Microsoft YaHei", "Segoe UI", sans-serif`;
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      const textW = Math.max(200, ctx.measureText(greetText).width + 48);
      const revealW = textW * u;

      ctx.save();
      ctx.beginPath();
      ctx.rect(W * 0.5 - textW * 0.5, baseY - greetSize, revealW, greetSize * 2);
      ctx.clip();
      ctx.shadowColor = 'rgba(251, 191, 36, 0.85)';
      ctx.shadowBlur = 22;
      ctx.fillStyle = '#fef9c3';
      ctx.fillText(greetText, W * 0.5, baseY);
      ctx.restore();

      // Leading optical ember flare riding the reveal edge (17.85–19.1s)
      if (u > 0.02 && u < 0.98) {
        const edgeX = W * 0.5 - textW * 0.5 + revealW;
        ctx.save();
        ctx.globalCompositeOperation = 'lighter';
        ctx.globalAlpha = Math.sin(u * Math.PI);
        ctx.drawImage(sprites.gold, edgeX - 34, baseY - 34, 68, 68);
        ctx.drawImage(sprites.flareGold, edgeX - 80, baseY - 14, 160, 28);
        ctx.restore();
      }

      // Optional subtitle
      let nextY = baseY + greetSize * 0.95;
      if (config.subtitle) {
        const subU = smoothstep(18.35, 19.1, t);
        ctx.globalAlpha = subU * 0.88;
        ctx.font = `500 ${Math.round(minDim * 0.036)}px "PingFang SC", "Segoe UI", sans-serif`;
        ctx.fillStyle = '#cbd5e1';
        ctx.fillText(config.subtitle, W * 0.5, nextY + (1 - subU) * 8);
        nextY += minDim * 0.068;
      }

      // Lightweight date & divider lockup
      const dateU = smoothstep(18.45, 19.25, t);
      if (dateU > 0.01) {
        ctx.globalAlpha = dateU * 0.86;
        const dateStr = config.dateText || '2027.01.01';
        ctx.font = `600 ${Math.round(minDim * 0.034)}px "Cascadia Code", monospace`;
        ctx.fillStyle = '#93c5fd';
        ctx.fillText(dateStr, W * 0.5, nextY + (1 - dateU) * 6);

        // Optional governed Logo or lightweight geometric star-spark fallback emblem
        const logoY = nextY + minDim * 0.075;
        if (logoImg && logoImg.complete && logoImg.naturalWidth > 0) {
          const lh = Math.round(minDim * 0.075);
          const lw = Math.round((logoImg.naturalWidth / logoImg.naturalHeight) * lh);
          ctx.drawImage(logoImg, W * 0.5 - lw / 2, logoY - lh / 2, lw, lh);
        } else {
          // Minimal glowing 4-point star emblem so missing logo never leaves a broken box
          ctx.save();
          ctx.globalCompositeOperation = 'lighter';
          ctx.globalAlpha = dateU * 0.72;
          ctx.drawImage(sprites.gold, W * 0.5 - 16, logoY - 16, 32, 32);
          ctx.restore();
        }
      }

      // Subtle living bottom horizon afterglow until 20.0s
      ctx.save();
      ctx.globalCompositeOperation = 'lighter';
      const glowPulse = 0.22 + 0.06 * Math.sin(t * 2.5);
      const hg = ctx.createRadialGradient(W * 0.5, H + minDim * 0.25, minDim * 0.15, W * 0.5, H + minDim * 0.25, minDim * 0.75);
      hg.addColorStop(0, `rgba(251, 191, 36, ${glowPulse})`);
      hg.addColorStop(0.5, `rgba(56, 189, 248, ${glowPulse * 0.5})`);
      hg.addColorStop(1, 'rgba(0,0,0,0)');
      ctx.fillStyle = hg;
      ctx.fillRect(0, H * 0.65, W, H * 0.35);
      ctx.restore();

      ctx.restore();
      return { blessingState: u >= 0.95 ? 'locked_coda' : 'light_sweep_reveal' };
    },
  };
})(window);
