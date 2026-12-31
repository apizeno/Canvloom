/* Shot S06_fireworks_burst (11.8s - 15.6s):
 * 3-wave far/mid/near optical fireworks triggered by S05 ascending rockets,
 * powered by reusable ClimaxBurst effect module.
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });

  T7.shots.S06 = {
    shotId: 'S06_fireworks_burst',
    render(env) {
      if (T7.effects.ClimaxBurst) {
        return T7.effects.ClimaxBurst.render(env);
      }
      return { fireworkEmitterState: 'standby', fireworkParticleCount: 0 };
    },
  };
})(window);
