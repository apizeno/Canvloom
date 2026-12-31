/* Shot Module S01: Code Rain Spatial Establishment (0.0s–2.8s, continues causally into S03/S04) */
(function (global) {
  'use strict';
  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {} });

  T7.shots.S01 = {
    shotId: 'S01',
    startSec: 0.0,
    endSec: 2.8,
    render({ ctx, t, state, config, sprites, math }) {
      if (t > 9.4) return { codeParticleCount: 0 };
      const { W, H, codeColumns } = state;
      const { clamp, lerp, smoothstep, easeInCubic } = math;

      // S01 establishes columns (0–2.8s); S03 compresses them inward (6.0–9.0s); S04 hands them off to ascending rockets (9.0s+)
      const enterAlpha = smoothstep(0.0, 0.7, t);
      const compressU = t > 6.0 ? smoothstep(6.0, 8.9, t) : 0;
      const handoffFade = t > 8.95 ? 1 - smoothstep(8.95, 9.35, t) : 1;
      const globalAlpha = enterAlpha * handoffFade;
      if (globalAlpha <= 0.01) return { codeParticleCount: 0 };

      const isWarm = config.palette === 'warm_gold_gala';
      const headSprite = isWarm ? sprites.gold : sprites.cyan;

      ctx.save();
      let activeGlyphs = 0;

      // Subtle atmospheric edge glow
      const edgeG = ctx.createRadialGradient(W * 0.5, H * 0.5, Math.min(W, H) * 0.25, W * 0.5, H * 0.5, Math.max(W, H) * 0.65);
      edgeG.addColorStop(0, 'rgba(0,0,0,0)');
      edgeG.addColorStop(1, isWarm ? `rgba(245,158,11,${0.12 * globalAlpha})` : `rgba(14,165,233,${0.14 * globalAlpha})`);
      ctx.fillStyle = edgeG;
      ctx.fillRect(0, 0, W, H);

      for (let i = 0; i < codeColumns.length; i++) {
        const col = codeColumns[i];
        const pull = easeInCubic(compressU);
        const colX = lerp(col.x, W * 0.5 + (col.x - W * 0.5) * 0.08, pull);
        const headY = ((col.y0 + t * col.speed) % (H + col.len * col.fontSize * 1.4)) - col.fontSize;

        ctx.font = `600 ${col.fontSize}px "Cascadia Code", "JetBrains Mono", Consolas, monospace`;
        ctx.textAlign = 'center';

        for (let k = 0; k < col.len; k++) {
          const gyRaw = headY - k * (col.fontSize * 1.18);
          const gy = lerp(gyRaw, H * 0.5 + (gyRaw - H * 0.5) * 0.12, pull);
          if (gy < -30 || gy > H + 30) continue;
          activeGlyphs++;
          const tailRatio = 1 - k / col.len;
          const a = col.brightness * Math.pow(tailRatio, 1.55) * globalAlpha;
          if (a < 0.03) continue;

          // Leading head gets an optical bloom sprite + bright white glyph
          if (k === 0) {
            ctx.save();
            ctx.globalCompositeOperation = 'lighter';
            const glowSz = col.fontSize * (col.depth === 2 ? 3.2 : 2.3);
            ctx.globalAlpha = a * 0.9;
            ctx.drawImage(headSprite, colX - glowSz / 2, gy - glowSz / 2, glowSz, glowSz);
            ctx.restore();
            ctx.fillStyle = `rgba(255, 255, 255, ${clamp(a * 1.15, 0, 1)})`;
          } else {
            ctx.fillStyle = isWarm
              ? `rgba(251, 191, 36, ${a * 0.82})`
              : (col.depth === 2 ? `rgba(103, 232, 249, ${a * 0.85})` : `rgba(56, 189, 248, ${a * 0.72})`);
          }
          const ch = col.chars[(k + Math.floor(t * 7 + i)) % col.chars.length];
          ctx.fillText(ch, colX, gy);
        }
      }
      ctx.restore();
      return { codeParticleCount: activeGlyphs };
    },
  };
})(window);
