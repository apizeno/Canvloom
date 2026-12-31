/* Shot Module S05: 3-Depth, 3-Wave, 4-Geometry Optical Fireworks Climax (12.0s–16.2s)
 * Geometries: ring (环形), crown (花冠), radial (放射), comet (不规则流星).
 * Features pre-rendered optical bloom sprites, atmospheric sky illumination flashes, and secondary crackle splits.
 */
(function (global) {
  'use strict';
  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {} });

  T7.shots.S05 = {
    shotId: 'S05',
    startSec: 12.0,
    endSec: 16.2,
    render({ ctx, t, state, sprites, math }) {
      if (t < 12.0 || t > 16.8) return { fireworkEmitterState: t < 12.0 ? 'standby' : 'embers_released', fireworkParticleCount: 0 };
      const { W, H, fireworks } = state;
      const { clamp, easeOutCubic } = math;

      ctx.save();
      ctx.globalCompositeOperation = 'lighter';

      let activeParticles = 0;

      // Render back-to-front by depth (0 far bokeh -> 1 mid -> 2 near hero)
      for (let depth = 0; depth <= 2; depth++) {
        for (let bi = 0; bi < fireworks.length; bi++) {
          const fw = fireworks[bi];
          if (fw.depth !== depth) continue;
          const life = 2.45;
          if (t < fw.t0 || t > fw.t0 + life) continue;

          const u = (t - fw.t0) / life;
          const exp = easeOutCubic(Math.min(1, u * 1.48));
          const fade = clamp(1 - Math.max(0, u - 0.28) / 0.72, 0, 1);
          const depthAlpha = depth === 0 ? 0.52 : depth === 1 ? 0.84 : 1.0;

          // Atmospheric sky flash + anamorphic flare on burst ignition (u < 0.26)
          if (u < 0.28) {
            const flash = Math.pow(1 - u / 0.28, 1.8) * depthAlpha;
            const skyG = ctx.createRadialGradient(fw.cx, fw.cy, 4, fw.cx, fw.cy, fw.r * 2.4);
            skyG.addColorStop(0, `rgba(255, 252, 235, ${0.42 * flash})`);
            skyG.addColorStop(0.35, `rgba(251, 191, 36, ${0.20 * flash})`);
            skyG.addColorStop(1, 'rgba(0,0,0,0)');
            ctx.fillStyle = skyG;
            ctx.fillRect(0, 0, W, H);

            if (depth >= 1) {
              ctx.globalAlpha = flash * 0.9;
              const flW = fw.r * 2.6;
              ctx.drawImage(sprites.flareGold, fw.cx - flW / 2, fw.cy - 28, flW, 56);
            }
          }

          for (let si = 0; si < fw.sparks.length; si++) {
            const sp = fw.sparks[si];
            activeParticles++;
            let rx, ry, tx, ty;
            const prevExp = easeOutCubic(Math.max(0, Math.min(1, (u - 0.11) * 1.48)));
            const grav = u * u * (depth === 2 ? 78 : 54);
            const prevGrav = Math.max(0, u - 0.11) * Math.max(0, u - 0.11) * (depth === 2 ? 78 : 54);

            if (fw.type === 'ring') {
              // Tilted 3D Saturn ring burst
              const ex = Math.cos(sp.a) * sp.spd;
              const ey = Math.sin(sp.a) * sp.spd * 0.44;
              const cT = Math.cos(fw.tilt), sT = Math.sin(fw.tilt);
              rx = fw.cx + (ex * cT - ey * sT) * exp;
              ry = fw.cy + (ex * sT + ey * cT) * exp + grav * 0.55;
              tx = fw.cx + (ex * cT - ey * sT) * prevExp;
              ty = fw.cy + (ex * sT + ey * cT) * prevExp + prevGrav * 0.55;
            } else if (fw.type === 'comet') {
              // Irregular spiraling shooting-star swarm
              const swirl = Math.sin(u * 9 + sp.phase) * sp.wiggle * 9;
              rx = fw.cx + Math.cos(sp.a) * sp.spd * exp + Math.cos(sp.a + 1.57) * swirl;
              ry = fw.cy + Math.sin(sp.a) * sp.spd * exp + Math.sin(sp.a + 1.57) * swirl + grav * 0.85;
              tx = fw.cx + Math.cos(sp.a) * sp.spd * prevExp;
              ty = fw.cy + Math.sin(sp.a) * sp.spd * prevExp + prevGrav * 0.85;
            } else {
              // Crown peony & radial starburst
              rx = fw.cx + Math.cos(sp.a) * sp.spd * exp;
              ry = fw.cy + Math.sin(sp.a) * sp.spd * exp + grav;
              tx = fw.cx + Math.cos(sp.a) * sp.spd * prevExp;
              ty = fw.cy + Math.sin(sp.a) * sp.spd * prevExp + prevGrav;
            }

            const spr = sprites[sp.col] || sprites.gold;
            const twinkle = sp.crackle && u > 0.45 ? (0.45 + 0.55 * Math.sin(t * 42 + sp.phase)) : 1.0;
            const a = fade * depthAlpha * twinkle;
            if (a < 0.03) continue;

            // Luminous tapered trail
            ctx.strokeStyle = sp.col === 'cyan' ? `rgba(103,232,249,${a * 0.72})`
              : sp.col === 'rose' ? `rgba(251,113,133,${a * 0.72})`
              : sp.col === 'violet' ? `rgba(196,181,253,${a * 0.72})`
              : `rgba(253,224,71,${a * 0.76})`;
            ctx.lineWidth = (fw.type === 'radial' ? 2.4 : 1.8) * sp.sz;
            ctx.beginPath();
            ctx.moveTo(tx, ty);
            ctx.lineTo(rx, ry);
            ctx.stroke();

            // Pre-rendered soft optical glow head
            const gSz = (depth === 0 ? 18 : depth === 1 ? 16 : 22) * sp.sz;
            ctx.globalAlpha = a;
            ctx.drawImage(spr, rx - gSz / 2, ry - gSz / 2, gSz, gSz);

            // Secondary crackle micro-split at tip (u > 0.52)
            if (sp.crackle && u > 0.52 && u < 0.92) {
              const cu = (u - 0.52) / 0.4;
              for (let c = 0; c < 2; c++) {
                const ca = sp.a + (c === 0 ? 0.65 : -0.65);
                const cx2 = rx + Math.cos(ca) * 16 * cu;
                const cy2 = ry + Math.sin(ca) * 16 * cu + cu * 8;
                ctx.globalAlpha = a * (1 - cu) * 0.85;
                ctx.drawImage(sprites.white, cx2 - 5, cy2 - 5, 10, 10);
              }
            }
          }
        }
      }

      ctx.restore();
      return {
        fireworkEmitterState: t >= 14.8 ? 'grand_climax_active' : 'multi_wave_active',
        fireworkParticleCount: activeParticles,
      };
    },
  };
})(window);
