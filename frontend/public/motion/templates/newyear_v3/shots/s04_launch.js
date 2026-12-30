/* Shot Module S04: Code-to-Particle Conversion & Skyward Rocket Ascent (9.0s–12.5s)
 * Crucial causal bridge: S01 code columns convert directly into ascending physics trajectories
 * with curved drag, sparkling exhaust trails, and upward camera follow into S05 fireworks.
 */
(function (global) {
  'use strict';
  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {} });

  T7.shots.S04 = {
    shotId: 'S04',
    startSec: 9.0,
    endSec: 12.5,
    render({ ctx, t, state, sprites, math }) {
      if (t < 8.95 || t > 12.65) return {};
      const { W, H, codeColumns, fireworks } = state;
      const { clamp, lerp, easeOutCubic } = math;

      ctx.save();
      ctx.globalCompositeOperation = 'lighter';

      // Initial launch ignition flash at bottom/center around 9.2s
      if (t >= 9.0 && t < 9.85) {
        const fu = (t - 9.0) / 0.85;
        const fa = Math.sin(fu * Math.PI) * 0.72;
        const fw = W * 0.85;
        ctx.globalAlpha = fa;
        ctx.drawImage(sprites.flareGold, W * 0.5 - fw / 2, H * 0.56 - 48, fw, 96);
      }

      // Every S01 code column becomes a luminous ascending particle stream arcing toward S05 burst skies!
      for (let i = 0; i < codeColumns.length; i++) {
        const col = codeColumns[i];
        const tStart = 9.0 + col.launchDelay;
        const dur = 2.55;
        const u = clamp((t - tStart) / dur, 0, 1);
        if (u <= 0 || t > 12.55) continue;

        const targetFw = fireworks[i % fireworks.length];
        const startX = lerp(col.x, W * 0.5, 0.35);
        const startY = H * 0.86;
        const endX = lerp(col.x + col.launchArcX, targetFw.cx, 0.65);
        const endY = targetFw.cy;

        // Parabolic ascent with gravity deceleration near apex
        const ascend = easeOutCubic(u);
        const curveOffset = Math.sin(u * Math.PI) * col.launchArcX * 0.25;
        const x = lerp(startX, endX, u) + curveOffset;
        const y = lerp(startY, endY, ascend);

        const prevU = Math.max(0, u - 0.14);
        const prevAscend = easeOutCubic(prevU);
        const px = lerp(startX, endX, prevU) + Math.sin(prevU * Math.PI) * col.launchArcX * 0.25;
        const py = lerp(startY, endY, prevAscend);

        const fade = u > 0.85 ? (1 - (u - 0.85) / 0.15) : clamp(u * 4, 0, 1);
        const spr = sprites[col.spriteKey] || sprites.gold;

        // Glowing curved rocket trail
        const grad = ctx.createLinearGradient(px, py, x, y);
        grad.addColorStop(0, 'rgba(56, 189, 248, 0)');
        grad.addColorStop(0.5, `rgba(251, 191, 36, ${0.55 * fade})`);
        grad.addColorStop(1, `rgba(255, 255, 255, ${0.95 * fade})`);
        ctx.strokeStyle = grad;
        ctx.lineWidth = col.depth === 2 ? 3.2 : (col.depth === 1 ? 2.2 : 1.4);
        ctx.beginPath();
        ctx.moveTo(px, py);
        ctx.lineTo(x, y);
        ctx.stroke();

        // Luminous optical rocket head
        const sz = (col.depth === 2 ? 28 : col.depth === 1 ? 20 : 14) * fade;
        ctx.globalAlpha = fade;
        ctx.drawImage(spr, x - sz / 2, y - sz / 2, sz, sz);

        // Trailing exhaust micro-sparks
        for (let s = 1; s <= 3; s++) {
          const su = Math.max(0, u - s * 0.045);
          const sx = lerp(startX, endX, su) + Math.sin(su * Math.PI) * col.launchArcX * 0.25 + Math.sin(t * 28 + i + s) * 3.5;
          const sy = lerp(startY, endY, easeOutCubic(su)) + s * 4;
          ctx.globalAlpha = fade * (0.6 - s * 0.14);
          ctx.drawImage(sprites.gold, sx - 5, sy - 5, 10, 10);
        }
      }

      ctx.restore();
      return { fireworkEmitterState: 'ascending_from_code' };
    },
  };
})(window);
