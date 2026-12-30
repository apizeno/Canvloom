/* Shot S02_star_or_particle_drop (2.0s - 4.2s):
 * Curved 8-point starlight drops from outside the viewport via StarDropEffect,
 * impacts the horizon plane at t=3.15s, triggering expanding perspective ripples
 * via RippleEffect that causally disturb the code rain field.
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });

  T7.shots.S02 = {
    shotId: 'S02_star_or_particle_drop',
    preCompute(env) {
      const { t, state, math } = env;
      const tImpact = 3.15;
      const cx = state.W * 0.50;
      const cy = state.isPortrait ? state.H * 0.64 : state.H * 0.66;
      if (t >= tImpact && t <= tImpact + 2.1) {
        const p = math.clamp((t - tImpact) / 1.55, 0, 1);
        state.ripple = {
          active: true,
          center: { x: cx, y: cy },
          leadRadius: math.easeOutCubic(p) * Math.min(state.W, state.H) * 0.58,
          strength: Math.pow(1 - p, 1.2),
        };
      } else {
        state.ripple = { active: false, center: { x: cx, y: cy }, leadRadius: 0, strength: 0 };
      }
      return {};
    },
    render(env) {
      const { t, state } = env;
      const tStart = 2.0;
      const tImpact = 3.15;
      const cx = state.W * 0.50;
      const cy = state.isPortrait ? state.H * 0.64 : state.H * 0.66;

      let starRes = { impacted: t >= tImpact, active: false };
      let ripRes = { active: false };

      if (T7.effects.StarDropEffect) {
        starRes = T7.effects.StarDropEffect.render(env, { tStart, tImpact });
      }
      if (T7.effects.RippleEffect) {
        ripRes = T7.effects.RippleEffect.render(env, { tImpact, duration: 2.1, cx, cy });
      }

      let starDropState = 'idle';
      if (t >= tStart && t < tImpact) starDropState = 'falling';
      else if (t >= tImpact && t <= tImpact + 2.1) starDropState = 'impacted_rippling';
      else if (t > tImpact + 2.1) starDropState = 'completed';

      return { starDropState, rippleActive: Boolean(ripRes.active) };
    },
  };
})(window);
