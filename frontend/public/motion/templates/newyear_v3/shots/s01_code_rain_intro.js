/* Shot S01_code_rain_intro (0.0s - 2.4s, persists through S04 countdown):
 * 3-layer glowing code rain + synchronized line-by-line syntax-highlighted code typing
 * via reusable CodeTextAnimator effect module.
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });

  T7.shots.S01 = {
    shotId: 'S01_code_rain_intro',
    render(env) {
      const { t, state, math } = env;
      const { smoothstep } = math;

      const fadeIn = smoothstep(0.0, 0.75, t);
      const fadeOut = 1 - smoothstep(9.0, 10.1, t);
      const alphaScale = fadeIn * fadeOut;
      const pullFactor = smoothstep(6.4, 8.8, t) * 0.76;

      let codeParticleCount = 0;
      let codeLinesVisible = 0;

      if (T7.effects.CodeTextAnimator) {
        codeParticleCount = T7.effects.CodeTextAnimator.renderCodeRain(env, {
          alphaScale,
          pullFactor,
          rippleCenter: state.ripple && state.ripple.active ? state.ripple.center : null,
          rippleRadius: state.ripple ? state.ripple.leadRadius : 0,
          rippleStrength: state.ripple ? state.ripple.strength : 0,
        });

        const overlayAlpha = smoothstep(0.2, 0.9, t) * (1 - smoothstep(3.8, 4.7, t));
        codeLinesVisible = T7.effects.CodeTextAnimator.renderCodeOverlay(env, {
          alpha: overlayAlpha,
        });
      }

      return { codeParticleCount, codeLinesVisible };
    },
  };
})(window);
