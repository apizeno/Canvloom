/* Shot S07_year_particle_formation (15.2s - 17.8s, persists into S08 coda):
 * S06 firework embers coalesce along parabolic arcs via ParticleFormation into a
 * living, breathing, luminous "2027" glyph (zero static fade-in!).
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });

  T7.shots.S07 = {
    shotId: 'S07_year_particle_formation',
    render(env) {
      const { ctx, t, state, sprites, config, math } = env;
      const { clamp, smoothstep, easeInOutQuint } = math;
      const { W, H, isPortrait, yearEmbers } = state;

      if (t < 15.15) return { yearParticleState: 'hidden' };

      const appear = smoothstep(15.2, 15.65, t);
      const morphP = clamp((t - 15.45) / 1.85, 0, 1);
      const locked = smoothstep(16.95, 17.55, t);
      const yearCy = isPortrait ? H * 0.38 : H * 0.40;
      const yearFont = isPortrait ? Math.round(W * 0.30) : Math.round(H * 0.34);

      if (config.particleTextEnabled !== false && T7.effects.ParticleFormation) {
        T7.effects.ParticleFormation.renderMorphParticles(env, {
          particles: yearEmbers,
          progress: morphP,
          alpha: appear,
          arcHeight: 46,
          breathe: 1.0,
        });
      }

      // Soft optical halo + clean inner stroke once coalesced for crisp readability
      if (locked > 0.02 || config.particleTextEnabled === false) {
        const textAlpha = config.particleTextEnabled === false ? appear : locked;
        ctx.save();
        ctx.globalCompositeOperation = 'lighter';
        ctx.globalAlpha = clamp(textAlpha * 0.48, 0, 0.6);
        ctx.drawImage(sprites.flareGold, W * 0.5 - W * 0.36, yearCy - 26, W * 0.72, 52);

        ctx.globalCompositeOperation = 'source-over';
        ctx.font = `900 ${yearFont}px "Segoe UI", "Arial Black", "PingFang SC", sans-serif`;
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.shadowColor = 'rgba(251, 191, 36, 0.68)';
        ctx.shadowBlur = 24;
        ctx.globalAlpha = clamp(textAlpha * (config.particleTextEnabled === false ? 0.96 : 0.74), 0, 0.96);
        ctx.fillStyle = config.textColor || '#f8d8a5';
        ctx.fillText(config.year || '2027', W / 2, yearCy);
        ctx.restore();
      }

      const yState = morphP < 0.28 ? 'ember_swirl' : (morphP < 0.92 ? 'coalescing' : 'breathing_locked');
      return { yearParticleState: yState };
    },
  };
})(window);
