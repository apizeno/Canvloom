/* Canvloom Reusable Effect Module 5: GreetingReveal
 * Sequential multi-greeting particle morph & warm golden light-sweep reveal
 * (e.g. "新年快乐" -> "岁岁安康" -> "事事顺意"). 100% deterministic.
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });
  T7.effects = T7.effects || {};

  function render(env, opts) {
    const { ctx, t, state, config, sprites, math } = env;
    const { clamp, smoothstep, easeOutCubic } = math;
    const { W, H, isPortrait } = state;

    const tStart = opts.tStart != null ? opts.tStart : 17.4;
    const tEnd = opts.tEnd != null ? opts.tEnd : 20.0;
    if (t < tStart) return { activeGreeting: '', index: -1, progress: 0 };

    const greetings = state.greetingsList && state.greetingsList.length > 0
      ? state.greetingsList
      : [config.greeting || '新年快乐'];
    const totalSpan = Math.max(0.5, tEnd - tStart);
    const segDur = totalSpan / greetings.length;
    const rel = clamp(t - tStart, 0, totalSpan - 0.001);
    const idx = Math.min(greetings.length - 1, Math.floor(rel / segDur));
    const localT = rel - idx * segDur;
    const localU = clamp(localT / segDur, 0, 1);

    const activeText = greetings[idx];
    const isLast = idx === greetings.length - 1;
    const fadeIn = smoothstep(0.0, 0.24, localU);
    const fadeOut = isLast ? 1.0 : 1.0 - smoothstep(0.78, 1.0, localU);
    const alpha = clamp(fadeIn * fadeOut, 0, 1);
    const greetY = isPortrait ? H * 0.62 : H * 0.66;
    const greetFont = isPortrait ? Math.round(W * 0.088) : Math.round(H * 0.084);

    // 1. Particle formation morph into active greeting (when particleTextEnabled !== false)
    if (config.particleTextEnabled !== false && state.greetingParticleSets && state.greetingParticleSets[idx] && T7.effects.ParticleFormation) {
      const pSet = state.greetingParticleSets[idx];
      T7.effects.ParticleFormation.renderMorphParticles(env, {
        particles: pSet,
        progress: easeOutCubic(clamp(localU / 0.55, 0, 1)),
        alpha: alpha * 0.85,
        arcHeight: 26,
        breathe: 0.7,
      });
    }

    // 2. Crisp glowing calligraphy reveal with progressive light sweep
    ctx.save();
    const sweepP = smoothstep(0.06, 0.45, localU);
    const sweepX = math.lerp(W * 0.22, W * 0.78, sweepP);
    if (sweepP > 0.02 && sweepP < 0.96) {
      ctx.globalCompositeOperation = 'lighter';
      ctx.globalAlpha = clamp(Math.sin(sweepP * Math.PI) * 0.82 * alpha, 0, 0.9);
      ctx.drawImage(sprites.flareGold, sweepX - 160, greetY - 22, 320, 44);
    }

    ctx.globalCompositeOperation = 'source-over';
    ctx.font = `800 ${greetFont}px "PingFang SC", "Noto Serif CJK SC", "Microsoft YaHei", sans-serif`;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    ctx.shadowColor = 'rgba(251, 191, 36, 0.68)';
    ctx.shadowBlur = 22;
    ctx.globalAlpha = clamp(alpha * smoothstep(0.10, 0.36, localU), 0, 1);
    ctx.fillStyle = config.textColor || '#f8d8a5';
    ctx.fillText(activeText, W / 2, greetY);

    // Optional subtitle beneath final greeting
    if (isLast && config.subtitle) {
      ctx.shadowBlur = 8;
      ctx.font = `500 ${Math.round(greetFont * 0.42)}px "PingFang SC", "Microsoft YaHei", sans-serif`;
      ctx.globalAlpha = clamp(alpha * 0.82, 0, 0.85);
      ctx.fillStyle = '#e2e8f0';
      ctx.fillText(config.subtitle, W / 2, greetY + greetFont * 0.88);
    }

    ctx.restore();
    return { activeGreeting: activeText, index: idx, progress: localU };
  }

  T7.effects.GreetingReveal = { render };
})(window);
