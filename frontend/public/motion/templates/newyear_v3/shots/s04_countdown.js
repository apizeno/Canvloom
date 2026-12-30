/* Shot S04_countdown (6.4s - 9.4s):
 * Gravitational compression + breathless pause + synchronized 3-2-1 countdown
 * (and digital midnight clock readout 23:59:57 -> 58 -> 59) governed by countdownEnabled.
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });

  T7.shots.S04 = {
    shotId: 'S04_countdown',
    render(env) {
      const { ctx, t, state, sprites, config, math } = env;
      const { clamp, easeOutCubic, smoothstep } = math;
      const { W, H, isPortrait } = state;

      if (t < 6.2 || t > 9.5) return { countdownState: 'idle' };

      const cx = W * 0.5;
      const cy = H * 0.5;
      const beat = clamp(Number(config.countdownBeatSec) || 0.8, 0.5, 1.0);
      const t3 = 7.0;
      const t2 = t3 + beat;
      const t1 = t2 + beat;
      const enabled = config.countdownEnabled !== false;

      let label = '';
      let clockStr = '';
      let beatProgress = 0;
      let cState = enabled ? 'compressing_pause' : 'charging_no_countdown';

      if (enabled) {
        if (t >= t1 && t < t1 + beat + 0.15) {
          label = '1';
          clockStr = '23:59:59';
          beatProgress = clamp((t - t1) / beat, 0, 1);
          cState = 'count_1';
        } else if (t >= t2 && t < t1) {
          label = '2';
          clockStr = '23:59:58';
          beatProgress = clamp((t - t2) / beat, 0, 1);
          cState = 'count_2';
        } else if (t >= t3 && t < t2) {
          label = '3';
          clockStr = '23:59:57';
          beatProgress = clamp((t - t3) / beat, 0, 1);
          cState = 'count_3';
        }
      }

      ctx.save();
      ctx.globalCompositeOperation = 'lighter';

      // Charged singularity halo
      const coreAlpha = smoothstep(6.25, 6.95, t) * (1 - smoothstep(9.05, 9.45, t));
      const coreSize = (isPortrait ? 145 : 175) * (0.7 + 0.35 * Math.sin(t * 9.5));
      ctx.globalAlpha = clamp(coreAlpha * 0.68, 0, 0.85);
      ctx.drawImage(sprites.rainGlow || sprites.cyan, cx - coreSize / 2, cy - coreSize / 2, coreSize, coreSize);

      // Orbiting compressed energy particles
      for (let i = 0; i < 42; i++) {
        const ang = (i / 42) * Math.PI * 2 + t * (2.6 + (i % 3) * 0.55);
        const rad = (isPortrait ? 95 : 122) * (1 - smoothstep(6.3, 8.95, t) * 0.52) + Math.sin(t * 6 + i) * 7;
        const px = cx + Math.cos(ang) * rad;
        const py = cy + Math.sin(ang) * rad * 0.84;
        const spr = i % 3 === 0 ? (sprites.textGlow || sprites.gold) : (sprites.rainGlow || sprites.cyan);
        ctx.globalAlpha = clamp(coreAlpha * 0.85, 0, 0.92);
        ctx.drawImage(spr, px - 8, py - 8, 16, 16);
      }

      if (label) {
        const burst = easeOutCubic(clamp(beatProgress * 3.2, 0, 1));
        const fade = 1 - smoothstep(0.68, 1.0, beatProgress);
        const ringR = (isPortrait ? 85 : 105) + easeOutCubic(beatProgress) * (isPortrait ? 145 : 205);

        ctx.strokeStyle = label === '1' ? 'rgba(253,224,71,0.85)' : 'rgba(216,61,145,0.82)';
        ctx.lineWidth = 3.2 * (1 - beatProgress * 0.7);
        ctx.globalAlpha = clamp((1 - beatProgress) * 0.92, 0, 1);
        ctx.beginPath();
        ctx.arc(cx, cy, ringR, 0, Math.PI * 2);
        ctx.stroke();

        const flW = (isPortrait ? 240 : 380) * (1.2 - beatProgress * 0.4);
        ctx.globalAlpha = clamp((1 - beatProgress) * 0.88, 0, 0.95);
        ctx.drawImage(label === '1' ? sprites.flareGold : sprites.flareCyan, cx - flW / 2, cy - 22, flW, 44);

        const numFont = Math.round((isPortrait ? W * 0.34 : H * 0.38) * (1.28 - 0.28 * burst));
        ctx.globalCompositeOperation = 'source-over';
        ctx.font = `900 ${numFont}px "Segoe UI", "Arial Black", sans-serif`;
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.shadowColor = label === '1' ? 'rgba(251,191,36,0.85)' : 'rgba(216,61,145,0.85)';
        ctx.shadowBlur = 28;
        ctx.globalAlpha = clamp(fade, 0, 1);
        ctx.fillStyle = label === '1' ? '#fef9c3' : (config.textColor || '#f8d8a5');
        ctx.fillText(label, cx, cy);

        // Midnight clock readout below digit (from 星雨迎新)
        const clkFont = Math.round(numFont * 0.16);
        ctx.shadowBlur = 10;
        ctx.font = `600 ${clkFont}px "Cascadia Mono", "Consolas", monospace`;
        ctx.globalAlpha = clamp(fade * 0.82, 0, 0.88);
        ctx.fillStyle = '#e2e8f0';
        ctx.fillText(clockStr, cx, cy + numFont * 0.62);
      }

      ctx.restore();
      return { countdownState: cState };
    },
  };
})(window);
