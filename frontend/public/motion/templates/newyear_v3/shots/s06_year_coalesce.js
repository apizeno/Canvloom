/* Shot Module S06: Firework Embers Coalescing into Dynamic Year Particles (15.5s–18.5s, lives into S07)
 * S05 embers enter a brief uncertain shimmer (15.5–16.2s), then magnetically lock into `config.year`
 * with living optical bloom & breathing micro-drift (ZERO static text overwrite!).
 */
(function (global) {
  'use strict';
  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {} });

  T7.shots.S06 = {
    shotId: 'S06',
    startSec: 15.5,
    endSec: 18.5,
    render({ ctx, t, state, sprites, math }) {
      if (t < 15.35) return { yearParticleState: 'hidden' };
      const { yearEmbers, W, H } = state;
      const { clamp, lerp, smoothstep, easeInOutQuint } = math;

      ctx.save();
      ctx.globalCompositeOperation = 'lighter';

      const appear = smoothstep(15.35, 15.85, t);
      const lockBase = smoothstep(16.15, 17.85, t);
      const stateLabel = t < 16.15 ? 'uncertain_swirl' : (t < 17.85 ? 'coalescing' : 'breathing_locked');

      // Subtle warm atmospheric halo behind coalesced year once locked
      if (lockBase > 0.25) {
        const cy = state.isPortrait ? H * 0.41 : H * 0.44;
        const halo = ctx.createRadialGradient(W * 0.5, cy, 10, W * 0.5, cy, Math.min(W, H) * 0.46);
        halo.addColorStop(0, `rgba(251, 191, 36, ${0.22 * lockBase})`);
        halo.addColorStop(0.5, `rgba(56, 189, 248, ${0.09 * lockBase})`);
        halo.addColorStop(1, 'rgba(0,0,0,0)');
        ctx.fillStyle = halo;
        ctx.fillRect(0, 0, W, H);
      }

      for (let i = 0; i < yearEmbers.length; i++) {
        const e = yearEmbers[i];
        const u = clamp((t - 16.05 - e.delay) / 1.45, 0, 1);
        const lock = easeInOutQuint(u);

        // Uncertain organic swirl before magnetic lock (15.5–16.2s)
        const swirlAmt = (1 - lock) * smoothstep(15.35, 16.15, t);
        const sx = e.sx + Math.cos(t * 2.4 + e.swirlAngle) * e.swirlRadius * swirlAmt;
        const sy = e.sy + Math.sin(t * 2.1 + e.swirlAngle) * e.swirlRadius * 0.72 * swirlAmt;

        let x, y, a, sz;
        if (e.isYearCarrier) {
          // Living breathing micro-drift after locking into year glyph
          const breathX = Math.sin(t * 3.2 + e.phase) * 1.15 * lock;
          const breathY = Math.cos(t * 2.8 + e.phase) * 1.15 * lock;
          x = lerp(sx, e.tx, lock) + breathX;
          y = lerp(sy, e.ty, lock) + breathY;
          const pulse = 0.82 + 0.18 * Math.sin(t * 4.5 + e.phase);
          a = appear * pulse;
          sz = e.sz * lerp(1.45, 1.85, lock);
        } else {
          // Ambient lingering embers drift downward softly through S07 coda
          const post = Math.max(0, t - 15.5);
          x = sx + Math.sin(t * 1.4 + e.phase) * 18;
          y = sy + post * 22;
          a = appear * clamp(1 - post / 5.2, 0.16, 0.68);
          sz = e.sz * 1.3;
        }

        const spr = sprites[lock > 0.68 && e.isYearCarrier ? (i % 4 === 0 ? 'white' : 'gold') : e.col] || sprites.gold;
        ctx.globalAlpha = clamp(a, 0, 1);
        ctx.drawImage(spr, x - sz / 2, y - sz / 2, sz, sz);
      }

      // Brief horizontal optical flare sweep across newly formed year at 17.5–18.3s
      if (t >= 17.4 && t < 18.45) {
        const fu = (t - 17.4) / 1.05;
        const fa = Math.sin(fu * Math.PI) * 0.78;
        const cy = state.isPortrait ? H * 0.41 : H * 0.44;
        const fx = lerp(W * 0.18, W * 0.82, fu);
        ctx.globalAlpha = fa;
        ctx.drawImage(sprites.flareGold, fx - 140, cy - 26, 280, 52);
      }

      ctx.restore();
      return { yearParticleState: stateLabel };
    },
  };
})(window);
