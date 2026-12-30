/* Shot Module S03: Old Year Compression & Synchronized 3-2-1 Countdown (6.0s–9.4s) */
(function (global) {
  'use strict';
  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {} });

  T7.shots.S03 = {
    shotId: 'S03',
    startSec: 6.0,
    endSec: 9.4,
    render({ ctx, t, state, config, sprites, math }) {
      if (t < 6.0 || t > 9.5) return { countdownState: 'idle' };
      const { W, H } = state;
      const { clamp, lerp, smoothstep, easeOutCubic } = math;
      const cx = W * 0.5;
      const cy = H * 0.5;
      const minDim = Math.min(W, H);

      ctx.save();
      ctx.globalCompositeOperation = 'lighter';

      // Swirling gravitational compression rings (6.0–9.3s)
      const compU = smoothstep(6.0, 9.0, t);
      const exitFade = t > 9.1 ? 1 - smoothstep(9.1, 9.45, t) : 1;
      for (let r = 0; r < 4; r++) {
        const rad = minDim * (0.38 - r * 0.065) * lerp(1.2, 0.32, compU);
        ctx.strokeStyle = r % 2 === 0
          ? `rgba(56, 189, 248, ${(0.45 - r * 0.07) * compU * exitFade})`
          : `rgba(253, 224, 71, ${(0.42 - r * 0.07) * compU * exitFade})`;
        ctx.lineWidth = 2.2 - r * 0.3;
        ctx.beginPath();
        ctx.ellipse(cx, cy, rad * 1.15, rad * 0.72, t * (1.2 + r * 0.45), 0, Math.PI * 2);
        ctx.stroke();
      }

      // Central core optical bloom
      const coreSz = minDim * lerp(0.18, 0.48, compU) * (t >= 6.5 && t < 7.0 ? 0.55 : 1.0);
      ctx.globalAlpha = 0.85 * compU * exitFade;
      ctx.drawImage(sprites.cyan, cx - coreSz / 2, cy - coreSz / 2, coreSz, coreSz);

      // Breathless pause 6.5s–7.0s, then 3 (7.0s), 2 (7.8s), 1 (8.6s)
      let countdownState = t < 6.5 ? 'compressing' : (t < 7.0 ? 'breathless_pause' : 'charging_launch');
      const beat = Number(config.countdownBeatSec) || 0.8;
      const beats = [
        { num: '3', t0: 7.0, col: '#e0f2fe', flare: sprites.flareCyan },
        { num: '2', t0: 7.0 + beat, col: '#fde68a', flare: sprites.flareGold },
        { num: '1', t0: 7.0 + beat * 2, col: '#ffffff', flare: sprites.flareGold },
      ];

      for (const b of beats) {
        if (t >= b.t0 && t < b.t0 + beat * 0.92) {
          countdownState = `digit_${b.num}`;
          const u = (t - b.t0) / (beat * 0.92);
          const sc = lerp(1.85, 0.94, easeOutCubic(Math.min(1, u * 1.45)));
          const alpha = u < 0.72 ? 1.0 : 1 - (u - 0.72) / 0.28;

          // Expanding optical shockwave ring & anamorphic lens flare on each digit impact!
          const ringR = minDim * (0.12 + easeOutCubic(u) * 0.42);
          ctx.strokeStyle = `rgba(253, 224, 71, ${(1 - u) * 0.85})`;
          ctx.lineWidth = Math.max(1, 5 * (1 - u));
          ctx.beginPath();
          ctx.arc(cx, cy, ringR, 0, Math.PI * 2);
          ctx.stroke();

          ctx.globalAlpha = (1 - u) * 0.95;
          const fw = minDim * (0.9 + u * 0.6);
          ctx.drawImage(b.flare, cx - fw / 2, cy - 36, fw, 72);

          // Particle burst recoil spokes around the countdown digit
          for (let k = 0; k < 18; k++) {
            const a = (k / 18) * Math.PI * 2 + Number(b.num) * 0.35;
            const d1 = minDim * (0.09 + easeOutCubic(u) * 0.24);
            const d2 = d1 + 18 * (1 - u);
            ctx.strokeStyle = `rgba(103, 232, 249, ${(1 - u) * 0.75})`;
            ctx.lineWidth = 2;
            ctx.beginPath();
            ctx.moveTo(cx + Math.cos(a) * d1, cy + Math.sin(a) * d1);
            ctx.lineTo(cx + Math.cos(a) * d2, cy + Math.sin(a) * d2);
            ctx.stroke();
          }

          ctx.save();
          ctx.translate(cx, cy);
          ctx.scale(sc, sc);
          ctx.globalAlpha = alpha;
          ctx.font = `900 ${Math.round(minDim * 0.34)}px "Segoe UI", "Arial Black", sans-serif`;
          ctx.textAlign = 'center';
          ctx.textBaseline = 'middle';
          ctx.shadowColor = '#38bdf8';
          ctx.shadowBlur = 32;
          ctx.fillStyle = b.col;
          ctx.fillText(b.num, 0, 0);
          ctx.restore();
        }
      }

      ctx.restore();
      return { countdownState };
    },
  };
})(window);
