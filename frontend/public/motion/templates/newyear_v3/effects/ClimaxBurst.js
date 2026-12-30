/* Canvloom Reusable Effect Module 6: ClimaxBurst
 * 3-wave far/mid/near optical fireworks triggered by S05 ascending launch particles,
 * with 4 geometries (crown, ring, radial, comet), secondary crackle sub-bursts,
 * ambient sky flash & subtle bottom water reflection. 100% deterministic.
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });
  T7.effects = T7.effects || {};

  function render(env) {
    const { ctx, t, state, sprites, config, math } = env;
    const { clamp, easeOutCubic, smoothstep } = math;
    const { W, H } = state;

    if (t < 11.75 || t > 16.3) {
      return { fireworkEmitterState: t < 11.75 ? 'standby' : 'embers_handed_off', fireworkParticleCount: 0 };
    }

    const intensity = clamp(Number(config.visualIntensity) || 1.0, 0.4, 1.8);
    const density = clamp(Number(config.particleDensity) || 1.0, 0.4, 2.0);
    let activeSparks = 0;
    let waveLabel = 'wave_1_far';
    if (t >= 14.35) waveLabel = 'wave_3_near_climax';
    else if (t >= 13.05) waveLabel = 'wave_2_mid';

    const handoffFade = 1 - smoothstep(15.2, 16.1, t);

    ctx.save();
    ctx.globalCompositeOperation = 'lighter';

    for (let bi = 0; bi < state.fireworks.length; bi++) {
      const fw = state.fireworks[bi];
      const dt = t - fw.t0;
      if (dt < 0 || dt > 3.1) continue;

      const life = clamp(dt / 2.65, 0, 1);
      const envAlpha = (1 - Math.pow(life, 1.85)) * handoffFade * intensity;
      if (envAlpha <= 0.01) continue;

      // Ambient sky flash & core optical flare right at detonation
      if (dt < 0.48) {
        const fp = Math.pow(1 - dt / 0.48, 2);
        const flashR = fw.r * (0.65 + (1 - fp) * 0.9);
        const cSpr = sprites[fw.col] || sprites.gold;
        ctx.globalAlpha = clamp(fp * 0.72 * handoffFade * intensity, 0, 0.9);
        ctx.drawImage(cSpr, fw.cx - flashR, fw.cy - flashR, flashR * 2, flashR * 2);
        if (fw.depth >= 1) {
          ctx.globalAlpha = clamp(fp * 0.85 * handoffFade, 0, 0.95);
          ctx.drawImage(sprites.flareGold, fw.cx - fw.r * 1.15, fw.cy - 22, fw.r * 2.3, 44);
        }
      }

      const depthScale = fw.depth === 0 ? 0.65 : fw.depth === 1 ? 1.0 : 1.32;
      const sparkLimit = Math.max(24, Math.min(fw.sparks.length, Math.round(fw.sparks.length * Math.min(1, density))));

      for (let si = 0; si < sparkLimit; si++) {
        const sp = fw.sparks[si];
        const expand = easeOutCubic(clamp(dt / 1.42, 0, 1));
        const grav = 38 * dt * dt * (fw.depth === 0 ? 0.55 : 1.0);
        const sway = fw.type === 'comet' ? Math.sin(dt * 8.5 + sp.phase) * 9 * dt : 0;

        const rx = Math.cos(sp.a) * sp.spd * expand + sway;
        let ry = Math.sin(sp.a) * sp.spd * expand;
        if (fw.type === 'ring') {
          ry *= 0.46;
          const rotX = rx * Math.cos(fw.tilt) - ry * Math.sin(fw.tilt);
          const rotY = rx * Math.sin(fw.tilt) + ry * Math.cos(fw.tilt);
          const px = fw.cx + rotX;
          const py = fw.cy + rotY + grav;
          drawSpark(ctx, sprites, sp, px, py, fw.cx + rotX * 0.78, fw.cy + rotY * 0.78 + grav * 0.7, envAlpha, depthScale, dt);
        } else {
          const px = fw.cx + rx;
          const py = fw.cy + ry + grav;
          const prevExpand = easeOutCubic(clamp((dt - 0.085) / 1.42, 0, 1));
          const tx = fw.cx + Math.cos(sp.a) * sp.spd * prevExpand;
          const ty = fw.cy + Math.sin(sp.a) * sp.spd * prevExpand + 38 * Math.max(0, dt - 0.085) * Math.max(0, dt - 0.085) * (fw.depth === 0 ? 0.55 : 1.0);
          drawSpark(ctx, sprites, sp, px, py, tx, ty, envAlpha, depthScale, dt);
        }
        activeSparks++;

        // Secondary crackle micro-split
        if (sp.crackle && dt > 0.78 && dt < 1.9) {
          const cdt = dt - 0.78;
          const ca = (1 - cdt / 1.12) * envAlpha * 0.88;
          const basePx = fw.cx + rx;
          const basePy = fw.cy + ry + grav;
          for (let m = 0; m < 3; m++) {
            const ma = sp.phase + m * 2.094;
            const md = cdt * 30 * depthScale;
            const mx = basePx + Math.cos(ma) * md;
            const my = basePy + Math.sin(ma) * md + 16 * cdt * cdt;
            ctx.globalAlpha = clamp(ca, 0, 0.9);
            ctx.drawImage(sprites.white, mx - 4, my - 4, 8, 8);
          }
        }
      }

      // Subtle bottom water reflection of each active firework burst
      const reflY = H * 0.84 + (H * 0.5 - fw.cy) * 0.14;
      const reflW = fw.r * (0.45 + 0.55 * easeOutCubic(clamp(dt / 1.2, 0, 1)));
      const reflSpr = sprites[fw.col] || sprites.gold;
      ctx.globalAlpha = clamp(envAlpha * 0.22, 0, 0.28);
      ctx.drawImage(reflSpr, fw.cx - reflW, reflY - 14, reflW * 2, 28);
    }

    ctx.restore();
    return { fireworkEmitterState: waveLabel, fireworkParticleCount: activeSparks };
  }

  function drawSpark(ctx, sprites, sp, px, py, tx, ty, envAlpha, depthScale, dt) {
    const twinkle = 0.65 + 0.35 * Math.sin(dt * 18 + sp.phase);
    const a = Math.max(0, Math.min(1, envAlpha * twinkle));
    ctx.strokeStyle = sp.col === 'gold' ? 'rgba(253,224,71,0.72)'
      : sp.col === 'rose' ? 'rgba(251,113,133,0.70)'
      : sp.col === 'violet' ? 'rgba(216,180,254,0.68)'
      : sp.col === 'amber' ? 'rgba(251,146,60,0.70)'
      : 'rgba(125,211,252,0.72)';
    ctx.lineWidth = Math.max(1.0, 2.0 * depthScale * sp.sz * 0.55);
    ctx.globalAlpha = a * 0.66;
    ctx.beginPath();
    ctx.moveTo(tx, ty);
    ctx.lineTo(px, py);
    ctx.stroke();

    const spr = sprites[sp.col] || sprites.gold;
    const d = 14.5 * sp.sz * depthScale;
    ctx.globalAlpha = a;
    ctx.drawImage(spr, px - d / 2, py - d / 2, d, d);
  }

  T7.effects.ClimaxBurst = { render };
})(window);
