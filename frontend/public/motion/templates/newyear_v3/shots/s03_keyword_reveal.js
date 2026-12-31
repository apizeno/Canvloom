/* Shot S03_keyword_reveal (3.8s - 6.6s):
 * 7 user-editable annual keywords emerge from the disturbed code/ripple field,
 * linked by luminous Bezier particle filaments, then compress into S04 countdown.
 */
(function (global) {
  'use strict';

  const T7 = (global.CanvloomNewYearT7 = global.CanvloomNewYearT7 || { shots: {}, effects: {} });

  T7.shots.S03 = {
    shotId: 'S03_keyword_reveal',
    render(env) {
      const { ctx, t, state, sprites, math } = env;
      const { clamp, lerp, smoothstep, easeOutCubic } = math;
      const { W, H, isPortrait, keywords } = state;

      if (t < 3.6 || t > 7.4) return { keywordCount: 0 };

      const pull = smoothstep(6.35, 7.15, t);
      const exitFade = 1 - smoothstep(6.75, 7.35, t);
      const cx = W * 0.5;
      const cy = H * 0.5;

      const activeNodes = [];
      for (let i = 0; i < keywords.length; i++) {
        const kw = keywords[i];
        const u = clamp((t - kw.enterTime) / 0.65, 0, 1);
        if (u <= 0) continue;
        const e = easeOutCubic(u);
        let x = lerp(kw.tx + kw.fromDx, kw.tx, e);
        let y = lerp(kw.ty + kw.fromDy, kw.ty, e);
        x = lerp(x, cx, pull * 0.88);
        y = lerp(y, cy, pull * 0.88);
        const driftX = Math.sin(t * 1.4 + i * 1.7) * 5 * (1 - pull);
        const driftY = Math.cos(t * 1.2 + i * 2.1) * 4 * (1 - pull);
        activeNodes.push({ kw, x: x + driftX, y: y + driftY, alpha: e * exitFade });
      }

      if (activeNodes.length === 0) return { keywordCount: 0 };

      ctx.save();
      ctx.globalCompositeOperation = 'lighter';
      for (let i = 1; i < activeNodes.length; i++) {
        const prev = activeNodes[i - 1];
        const curr = activeNodes[i];
        const lineA = Math.min(prev.alpha, curr.alpha) * 0.36;
        if (lineA <= 0.01) continue;
        const mx = (prev.x + curr.x) * 0.5;
        const my = (prev.y + curr.y) * 0.5 - 20;
        ctx.strokeStyle = 'rgba(248, 216, 165, 0.58)';
        ctx.lineWidth = 1.25;
        ctx.globalAlpha = lineA;
        ctx.beginPath();
        ctx.moveTo(prev.x, prev.y);
        ctx.quadraticCurveTo(mx, my, curr.x, curr.y);
        ctx.stroke();

        const fp = (t * 0.68 + i * 0.23) % 1;
        const inv = 1 - fp;
        const px = inv * inv * prev.x + 2 * inv * fp * mx + fp * fp * curr.x;
        const py = inv * inv * prev.y + 2 * inv * fp * my + fp * fp * curr.y;
        ctx.globalAlpha = clamp(lineA * 2.3, 0, 0.9);
        ctx.drawImage(sprites.textGlow || sprites.gold, px - 8, py - 8, 16, 16);
      }

      const baseFont = isPortrait ? Math.round(W * 0.044) : Math.round(H * 0.046);
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';

      for (let i = 0; i < activeNodes.length; i++) {
        const n = activeNodes[i];
        const sc = n.kw.depthScale * (1 - pull * 0.38);
        const fz = Math.max(12, Math.round(baseFont * sc));

        ctx.globalCompositeOperation = 'lighter';
        ctx.globalAlpha = clamp(n.alpha * 0.52, 0, 0.68);
        ctx.drawImage(sprites.rainGlow || sprites.cyan, n.x - fz * 2.2, n.y - fz * 0.85, fz * 4.4, fz * 1.7);

        ctx.globalCompositeOperation = 'source-over';
        ctx.font = `700 ${fz}px "PingFang SC", "Microsoft YaHei", sans-serif`;
        ctx.shadowColor = 'rgba(216, 61, 145, 0.65)';
        ctx.shadowBlur = 16;
        ctx.globalAlpha = clamp(n.alpha, 0, 1);
        ctx.fillStyle = n.kw.color;
        ctx.fillText(n.kw.text, n.x, n.y);
      }

      ctx.restore();
      return { keywordCount: activeNodes.length };
    },
  };
})(window);
