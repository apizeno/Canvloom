/* Shot S08_greeting_lockup (17.4s - 20.0s):
 * Sequential multi-greeting particle morph & warm light-sweep reveal via GreetingReveal,
 * grounded by ClosingLockup (warm amber ember coda, date & optional governed Logo).
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });

  T7.shots.S08 = {
    shotId: 'S08_greeting_lockup',
    render(env) {
      const { t } = env;
      if (t < 17.35) return { blessingState: 'hidden', activeGreeting: '' };

      let gRes = { activeGreeting: '', index: -1, progress: 0 };
      if (T7.effects.GreetingReveal) {
        gRes = T7.effects.GreetingReveal.render(env, { tStart: 17.4, tEnd: 20.0 });
      }
      if (T7.effects.ClosingLockup) {
        T7.effects.ClosingLockup.render(env, { tStart: 17.6 });
      }

      const bState = t < 19.2 ? `multi_greeting_${gRes.index + 1}` : 'living_coda';
      return { blessingState: bState, activeGreeting: gRes.activeGreeting };
    },
  };
})(window);
