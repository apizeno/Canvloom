/* Shot Module S02: 7 Annual Keywords Emerging from Code Rain with Particle Filaments (2.4s–6.2s) */
(function (global) {
  'use strict';
  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {} });

  T7.shots.S02 = {
    shotId: 'S02',
    startSec: 2.4,
    endSec: 6.2,
    render({ ctx, t, state, config, sprites, math }) {
      if (t < 2.2 || t > 9.1) return { keywordCount: 0 };
      const { W, H, isPortrait, keywords } = state;
      const { clamp, lerp, smoothstep, easeOutCubic, easeInCubic } = math;

      const compressU = t > 6.0 ? easeInCubic(smoothstep(6.0, 8.85, t)) : 0;
      const fadeOut = t > 8.6 ? 1 - smoothstep(8.6, 9.05, t) : 1;
      const positions = [];
      let visibleCount = 0;

      ctx.save();
      // Compute spatial positions of all active keywords
      for (let i = 0; i < keywords.length; i++) {
        const kw = keywords[i];
        if (t < kw.enterTime) continue;
        const enterU = easeOutCubic(clamp((t - kw.enterTime) / 0.72, 0, 1));
        const driftX = Math.sin(t * 1.3 + i * 1.7) * 8 * (1 - compressU);
        const driftY = Math.cos(t * 1.1 + i * 1.2) * 6 * (1 - compressU);
        const baseX = lerp(kw.tx + kw.fromDx, kw.tx, enterU) + driftX;
        const baseY = lerp(kw.ty + kw.fromDy, kw.ty, enterU) + driftY;
        const x = lerp(baseX, W * 0.5, compressU);
        const y = lerp(baseY, H * 0.5, compressU);
        const sc = lerp(0.68, kw.depthScale, enterU) * lerp(1.0, 0.25, compressU);
        const alpha = enterU * fadeOut;
        if (alpha > 0.04) visibleCount++;
        positions.push({ kw, x, y, sc, alpha, enterU });
      }

      // Draw glowing curved Bezier energy filaments linking consecutive keywords!
      if (positions.length > 1) {
        ctx.save();
        ctx.globalCompositeOperation = 'lighter';
        for (let i = 1; i < positions.length; i++) {
          const prev = positions[i - 1];
          const curr = positions[i];
          const lineA = Math.min(prev.alpha, curr.alpha) * 0.52;
          const mx = (prev.x + curr.x) / 2;
          const my = (prev.y + curr.y) / 2 - 28 * (i % 2 === 0 ? 1 : -1);

          ctx.strokeStyle = `rgba(103, 232, 249, ${lineA})`;
          ctx.lineWidth = 1.4;
          ctx.beginPath();
          ctx.moveTo(prev.x, prev.y);
          ctx.quadraticCurveTo(mx, my, curr.x, curr.y);
          ctx.stroke();

          // Traveling luminous pulse along the Bezier filament
          const pU = (t * 0.85 + i * 0.23) % 1;
          const px = (1 - pU) * (1 - pU) * prev.x + 2 * (1 - pU) * pU * mx + pU * pU * curr.x;
          const py = (1 - pU) * (1 - pU) * prev.y + 2 * (1 - pU) * pU * my + pU * pU * curr.y;
          ctx.globalAlpha = lineA * 1.4;
          ctx.drawImage(sprites.gold, px - 14, py - 14, 28, 28);
        }
        ctx.restore();
      }

      // Render each spatial keyword with optical edge glow (NOT flat sticker cards!)
      const baseFont = Math.round((isPortrait ? 24 : 26) * (Math.min(W, H) / 540));
      for (let i = 0; i < positions.length; i++) {
        const { kw, x, y, sc, alpha, enterU } = positions[i];
        ctx.save();
        ctx.translate(x, y);
        ctx.scale(sc, sc);
        ctx.globalAlpha = alpha;

        // Soft volumetric anchor flare behind keyword
        ctx.save();
        ctx.globalCompositeOperation = 'lighter';
        ctx.globalAlpha = alpha * 0.45;
        ctx.drawImage(sprites.flareCyan, -95, -16, 190, 32);
        ctx.restore();

        ctx.font = `700 ${baseFont}px "PingFang SC", "Microsoft YaHei", "Segoe UI", sans-serif`;
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.shadowColor = 'rgba(56, 189, 248, 0.85)';
        ctx.shadowBlur = 18;
        ctx.fillStyle = kw.color;
        ctx.fillText(kw.text, 0, 0);

        // Subtle thin underline light trace
        const tw = ctx.measureText(kw.text).width;
        ctx.shadowBlur = 0;
        ctx.strokeStyle = `rgba(253, 224, 71, ${0.65 * enterU})`;
        ctx.lineWidth = 1.6;
        ctx.beginPath();
        ctx.moveTo(-tw * 0.42 * enterU, baseFont * 0.72);
        ctx.lineTo(tw * 0.42 * enterU, baseFont * 0.72);
        ctx.stroke();

        ctx.restore();
      }

      ctx.restore();
      return { keywordCount: visibleCount };
    },
  };
})(window);
