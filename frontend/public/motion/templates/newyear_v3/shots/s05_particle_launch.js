/* Shot S05_particle_launch (9.0s - 12.0s):
 * Continuous causal conversion from S01/S04 code & singularity particles into skyward
 * ascending launch rockets with glowing comet tails feeding directly into S06 fireworks.
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });

  T7.shots.S05 = {
    shotId: 'S05_particle_launch',
    render(env) {
      const { ctx, t, state, sprites, math } = env;
      const { clamp, lerp, easeInCubic, smoothstep } = math;
      const { W, H, codeColumns, fireworks } = state;

      if (t < 8.95 || t > 12.15) return { launchState: t < 8.95 ? 'standby' : 'ignited' };

      const cx = W * 0.5;
      const cy = H * 0.52;
      const launchGlobal = clamp((t - 9.0) / 2.8, 0, 1);

      ctx.save();
      ctx.globalCompositeOperation = 'lighter';

      // 1. Code columns shatter into rising skyward streams
      for (let i = 0; i < codeColumns.length; i++) {
        const col = codeColumns[i];
        const lt = clamp((t - (9.0 + col.launchDelay * 0.72)) / 1.85, 0, 1);
        if (lt <= 0 || lt >= 1) continue;

        const rise = easeInCubic(lt);
        const startX = lerp(col.x, cx + (col.x - cx) * 0.25, 0.55);
        const startY = lerp(H * 0.84, cy, 0.35);
        const x = startX + col.launchArcX * Math.sin(lt * Math.PI * 0.85);
        const y = lerp(startY, col.launchApexY, rise);
        const prevY = lerp(startY, col.launchApexY, easeInCubic(clamp(lt - 0.09, 0, 1)));
        const prevX = startX + col.launchArcX * Math.sin(clamp(lt - 0.09, 0, 1) * Math.PI * 0.85);

        const alpha = smoothstep(0, 0.14, lt) * (1 - smoothstep(0.84, 1.0, lt));
        const grad = ctx.createLinearGradient(prevX, prevY, x, y);
        grad.addColorStop(0, 'rgba(216, 61, 145, 0)');
        grad.addColorStop(0.55, 'rgba(248, 216, 165, 0.65)');
        grad.addColorStop(1, 'rgba(255, 255, 255, 0.96)');
        ctx.strokeStyle = grad;
        ctx.lineWidth = col.depth === 2 ? 2.6 : 1.5;
        ctx.globalAlpha = clamp(alpha * 0.85, 0, 0.92);
        ctx.beginPath();
        ctx.moveTo(prevX, prevY);
        ctx.lineTo(x, y);
        ctx.stroke();

        const spr = sprites[col.spriteKey] || sprites.textGlow || sprites.gold;
        const hs = col.depth === 2 ? 22 : 14;
        ctx.globalAlpha = clamp(alpha, 0, 1);
        ctx.drawImage(spr, x - hs / 2, y - hs / 2, hs, hs);
      }

      // 2. Hero primary rockets targeted directly to S06 firework detonation coordinates!
      for (let bi = 0; bi < fireworks.length; bi++) {
        const fw = fireworks[bi];
        const travelDur = 1.18;
        const lt = clamp((t - (fw.t0 - travelDur)) / travelDur, 0, 1);
        if (lt <= 0 || lt >= 1) continue;

        const rise = 1 - Math.pow(1 - lt, 2.2);
        const startX = fw.cx + (fw.cx - W * 0.5) * 0.15;
        const startY = H * 1.04;
        const x = lerp(startX, fw.cx, rise) + Math.sin(lt * Math.PI) * (bi % 2 === 0 ? 18 : -18);
        const y = lerp(startY, fw.cy, rise);
        const pRise = 1 - Math.pow(1 - clamp(lt - 0.11, 0, 1), 2.2);
        const px = lerp(startX, fw.cx, pRise);
        const py = lerp(startY, fw.cy, pRise);

        const grad = ctx.createLinearGradient(px, py, x, y);
        grad.addColorStop(0, 'rgba(251, 191, 36, 0)');
        grad.addColorStop(0.6, 'rgba(253, 224, 71, 0.82)');
        grad.addColorStop(1, '#ffffff');
        ctx.strokeStyle = grad;
        ctx.lineWidth = fw.depth === 2 ? 3.8 : 2.6;
        ctx.globalAlpha = 0.96;
        ctx.beginPath();
        ctx.moveTo(px, py);
        ctx.lineTo(x, y);
        ctx.stroke();

        const spr = sprites[fw.col] || sprites.gold;
        const hs = fw.depth === 2 ? 34 : 26;
        ctx.drawImage(spr, x - hs / 2, y - hs / 2, hs, hs);
      }

      ctx.restore();
      return { launchState: launchGlobal < 0.85 ? 'ascending' : 'apex_ignition' };
    },
  };
})(window);
