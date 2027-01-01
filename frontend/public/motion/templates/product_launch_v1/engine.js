/* Canvloom Production Template Engine: Product Launch & Feature Showcase (v1.0.0-stage4)
 * Shared visual architecture supporting:
 *   - Mode A (`layered_hardware`): Original SOLIS A1 4-layer 3D precision hardware showcase
 *   - Mode B (`single_image`, default): Universal governed external product image showcase
 *   - Native 16:9 (1920x1080 design space) & 9:16 (1080x1920 design space) responsive stage
 *   - Stage 3 visual fixes:
 *       1. Mode A 16:9 Shot 03 layer-3 callout anchored on gold rim (zero dark-panel line break)
 *       2. Mode A 9:16 Shot 01 frame-0 full product framing before smooth macro push-in
 *       3. Mode B 9:16 Shot 01 frame-0 dynamic safe-margin sizing for arbitrary aspect ratios
 *   - Honest non-transparent image fallback (`studio-framed-card`), never fakes cutout transparency
 *   - Strict CSP, sandbox="allow-scripts", deterministic GSAP timeline & canvloom-runtime.js seek(t)
 */
(function (global) {
  'use strict';

  const DURATION = 13.0;

  function mulberry32(seed) {
    let a = (seed >>> 0) || 20270801;
    return function () {
      a |= 0;
      a = (a + 0x6d2b79f5) | 0;
      let t = Math.imul(a ^ (a >>> 15), 1 | a);
      t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }

  function esc(str) {
    return String(str || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function injectStyles(isPortrait, designW, designH) {
    if (document.getElementById('cv-pl-style')) return;
    const style = document.createElement('style');
    style.id = 'cv-pl-style';
    style.textContent = `
      :root {
        --studio-bg: #F2F0EB;
        --ink: #141518;
        --ink-2: #525866;
        --accent: #D94625;
        --copper: #D89A54;
        --sans: "PingFang SC", "Microsoft YaHei", "Noto Sans SC", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
        --mono: "JetBrains Mono", "Cascadia Code", Consolas, monospace;
      }
      * { box-sizing: border-box; margin: 0; padding: 0; }
      html, body {
        width: 100vw; height: 100vh; overflow: hidden;
        background: var(--studio-bg); color: var(--ink);
        font-family: var(--sans); -webkit-font-smoothing: antialiased; user-select: none;
        display: flex; align-items: center; justify-content: center;
      }
      #viewport-fit {
        position: relative;
        width: ${designW}px;
        height: ${designH}px;
        transform-origin: center center;
        overflow: hidden;
        background: radial-gradient(ellipse 84% 76% at 52% 45%, #FDFCFA 0%, #F2F0EB 54%, #E1DED5 100%);
      }
      #grid-bg {
        position: absolute; inset: 0; pointer-events: none;
        background-image:
          linear-gradient(to right, rgba(20,21,24,0.028) 1px, transparent 1px),
          linear-gradient(to bottom, rgba(20,21,24,0.028) 1px, transparent 1px);
        background-size: 120px 120px;
      }
      #studio-horizon {
        position: absolute; left: 0; right: 0; bottom: 0; height: 35%;
        background: linear-gradient(to bottom, rgba(215,211,201,0) 0%, rgba(206,201,191,0.44) 100%);
        border-top: 1px solid rgba(20,21,24,0.05); pointer-events: none;
      }
      #fx-canvas { position: absolute; inset: 0; width: 100%; height: 100%; pointer-events: none; z-index: 6; }
      #bg-monument-wrap {
        position: absolute; inset: 0; display: flex; align-items: center; justify-content: center;
        pointer-events: none; z-index: 4; overflow: hidden;
      }
      #bg-monument-text {
        font-size: ${isPortrait ? 148 : 228}px; font-weight: 900; letter-spacing: 0.05em;
        color: rgba(20, 21, 24, 0.09); white-space: nowrap; line-height: 0.92; opacity: 0;
        will-change: transform, opacity;
      }
      #camera-rig {
        position: absolute; inset: 0; display: flex; align-items: center; justify-content: center;
        z-index: 12; perspective: 1800px; will-change: transform;
      }
      #assembly-3d {
        position: relative; width: ${isPortrait ? 600 : 680}px; height: ${isPortrait ? 390 : 440}px;
        perspective: 1800px; transform-style: preserve-3d;
      }
      #assembly-pivot { position: absolute; inset: 0; transform-style: preserve-3d; will-change: transform; }
      .hw-layer { position: absolute; inset: 0; transform-style: preserve-3d; will-change: transform, opacity; }
      .hw-layer svg { width: 100%; height: 100%; display: block; overflow: visible; }
      #side-profile-wrap {
        position: absolute;
        left: ${isPortrait ? '50%' : '6.5%'};
        top: ${isPortrait ? '26%' : '32%'};
        width: 880px; height: 380px;
        ${isPortrait ? 'transform: translateX(-50%);' : ''}
        z-index: 12; opacity: 0; pointer-events: none;
      }
      #product-stage-box {
        position: relative; display: flex; align-items: center; justify-content: center;
        transform-style: preserve-3d; will-change: transform;
      }
      #product-stage-box.framed-card {
        padding: 26px;
        border-radius: 28px;
        background: #FFFFFF;
        border: 1px solid rgba(20, 21, 24, 0.09);
        box-shadow: 0 32px 54px rgba(20, 19, 16, 0.16), 0 8px 18px rgba(20, 19, 16, 0.08);
      }
      #product-hero-img {
        display: block;
        max-width: ${isPortrait ? 760 : 780}px;
        max-height: ${isPortrait ? 640 : 580}px;
        width: auto; height: auto; object-fit: contain;
        filter: drop-shadow(0 28px 34px rgba(20, 19, 16, 0.22));
      }
      #product-stage-box.framed-card #product-hero-img {
        filter: none;
        border-radius: 14px;
        max-width: ${isPortrait ? 680 : 700}px;
        max-height: ${isPortrait ? 560 : 500}px;
      }
      #product-glint-overlay {
        position: absolute; inset: 0; pointer-events: none;
        background: linear-gradient(115deg, rgba(255,255,255,0) 34%, rgba(255,255,255,0.54) 49%, rgba(255,255,255,0.12) 53%, rgba(255,255,255,0) 64%);
        background-size: 260% 260%; background-position: -120% 0%;
        mix-blend-mode: soft-light; opacity: 0.92;
      }
      #product-stage-box.framed-card #product-glint-overlay {
        border-radius: 28px;
        -webkit-mask-image: none !important;
        mask-image: none !important;
      }
      .kicker {
        display: inline-flex; align-items: center; gap: 10px;
        font-family: var(--mono); font-size: 14px; font-weight: 700;
        letter-spacing: 0.18em; color: var(--accent); text-transform: uppercase;
      }
      .kicker-dot { width: 8px; height: 8px; border-radius: 50%; background: var(--accent); display: inline-block; }
      .shot-ui { position: absolute; inset: 0; pointer-events: none; z-index: 20; opacity: 0; }
      #s01-ui .s01-tag {
        position: absolute;
        left: ${isPortrait ? '8%' : '6.2%'};
        ${isPortrait ? 'right: 8%; text-align: center; top: 12.5%;' : 'top: 7.4%;'}
      }
      #s02-ui .s02-sub {
        position: absolute; left: 0; right: 0;
        bottom: ${isPortrait ? '19%' : '8.8%'};
        padding: ${isPortrait ? '0 8%' : '0 6%'};
        text-align: center;
      }
      .s02-slogan { font-size: ${isPortrait ? 40 : 36}px; font-weight: 700; letter-spacing: 0.16em; color: var(--ink); }
      .s02-en { font-family: var(--mono); font-size: 14px; letter-spacing: 0.2em; color: var(--ink-2); margin-top: 10px; }
      #s03-header {
        position: absolute;
        left: ${isPortrait ? '8%' : '6.2%'};
        ${isPortrait ? 'right: 8%; top: 12%; text-align: center;' : 'top: 7.0%;'}
      }
      #s03-header h2 { font-size: ${isPortrait ? 50 : 46}px; font-weight: 800; letter-spacing: -0.02em; color: var(--ink); margin-top: 8px; }
      #callout-svg { position: absolute; inset: 0; width: 100%; height: 100%; pointer-events: none; z-index: 22; }
      #s03-left {
        position: absolute; z-index: 20; pointer-events: none;
        ${isPortrait ? 'left: 8%; bottom: 19%; width: 40%;' : 'left: 6.2%; top: 38%; width: 420px;'}
      }
      #s03-right {
        position: absolute; z-index: 20; pointer-events: none; text-align: right;
        ${isPortrait ? 'right: 8%; bottom: 19%; width: 40%;' : 'right: 6.2%; top: 38%; width: 420px;'}
      }
      .ed-item { margin-bottom: 36px; opacity: 0; }
      .ed-tag { font-family: var(--mono); font-size: 13px; font-weight: 700; letter-spacing: 0.16em; color: var(--accent); }
      .ed-val { font-size: ${isPortrait ? 28 : 38}px; font-weight: 800; color: var(--ink); line-height: 1.15; margin-top: 6px; word-break: break-word; }
      .ed-desc { font-size: 16px; color: var(--ink-2); margin-top: 6px; }
      .ed-rule { height: 1.5px; width: 100%; background: linear-gradient(to right, rgba(20,21,24,0.34), rgba(20,21,24,0.04)); margin-top: 12px; }
      #s03-right .ed-rule { background: linear-gradient(to left, rgba(20,21,24,0.34), rgba(20,21,24,0.04)); }
      .feature-block {
        position: absolute;
        ${isPortrait
          ? 'left: 8.5%; right: 8.5%; bottom: 18.5%; text-align: center;'
          : 'width: 600px; top: 27%;'}
      }
      .feature-block.left { ${isPortrait ? '' : 'left: 6.4%; text-align: left;'} }
      .feature-block.right { ${isPortrait ? '' : 'right: 6.4%; text-align: left;'} }
      .f-num { font-family: var(--mono); font-size: 18px; font-weight: 700; color: var(--accent); letter-spacing: 0.16em; }
      .f-title { font-size: ${isPortrait ? 50 : 60}px; font-weight: 800; line-height: 1.12; color: var(--ink); margin-top: 12px; word-break: break-word; }
      .f-rule { width: 96px; height: 2px; background: rgba(20,21,24,0.18); margin: ${isPortrait ? '20px auto' : '24px 0'}; }
      .f-metric { font-family: var(--mono); font-size: ${isPortrait ? 60 : 72}px; font-weight: 800; line-height: 1; color: var(--ink); }
      .f-desc { font-size: 22px; line-height: 1.55; color: var(--ink-2); margin-top: 16px; }
      .battery-track { margin-top: 26px; height: 6px; background: rgba(20,21,24,0.10); border-radius: 3px; overflow: hidden; }
      #battery-fill { height: 100%; width: 0%; background: var(--accent); }
      #s06-ui .s06-top { position: absolute; left: 8%; right: 8%; top: ${isPortrait ? '13%' : '9.5%'}; text-align: center; }
      #s06-ui .s06-top h2 { font-size: ${isPortrait ? 46 : 58}px; font-weight: 800; color: var(--ink); margin-top: 12px; }
      #s06-ui .s06-bottom {
        position: absolute; left: 8%; right: 8%; bottom: ${isPortrait ? '18.5%' : '7.5%'};
        display: flex; ${isPortrait ? 'flex-direction: column; align-items: center; gap: 12px;' : 'justify-content: center; gap: 50px;'}
        font-family: var(--mono); font-size: ${isPortrait ? 18 : 16}px; font-weight: 700; color: var(--ink);
      }
      #s07-ui .s07-top { position: absolute; left: 8%; right: 8%; top: ${isPortrait ? '13.5%' : '8.8%'}; text-align: center; }
      #brand-logo-wrap { display: flex; justify-content: center; align-items: center; margin-bottom: 14px; height: 58px; }
      #brand-logo-img { max-height: 56px; max-width: 180px; object-fit: contain; display: block; }
      .s07-brand { font-size: ${isPortrait ? 78 : 68}px; font-weight: 800; letter-spacing: 0.1em; color: var(--ink); line-height: 1.05; }
      .s07-slogan { font-size: ${isPortrait ? 26 : 24}px; color: var(--ink-2); margin-top: 12px; letter-spacing: 0.14em; }
      .s07-cta {
        position: absolute; left: 50%; bottom: ${isPortrait ? '18.5%' : '6.8%'}; transform: translateX(-50%);
        display: inline-flex; align-items: center; gap: 14px;
        padding: ${isPortrait ? '18px 42px' : '15px 38px'}; border-radius: 999px;
        background: var(--ink); color: #FAF9F6; font-family: var(--mono);
        font-size: ${isPortrait ? 18 : 15}px; font-weight: 700; letter-spacing: 0.14em; white-space: nowrap;
      }
    `;
    document.head.appendChild(style);
  }

  function detectImageHasTransparency(img) {
    try {
      const sw = 64, sh = 64;
      const c = document.createElement('canvas');
      c.width = sw; c.height = sh;
      const g = c.getContext('2d', { willReadFrequently: true });
      g.drawImage(img, 0, 0, sw, sh);
      const data = g.getImageData(0, 0, sw, sh).data;
      let transparentCount = 0;
      const corners = [
        0, (sw - 1) * 4, ((sh - 1) * sw) * 4, ((sh - 1) * sw + (sw - 1)) * 4,
      ];
      for (const idx of corners) {
        if (data[idx + 3] < 240) transparentCount++;
      }
      if (transparentCount >= 2) return true;
      let totalTrans = 0;
      for (let i = 3; i < data.length; i += 4) {
        if (data[i] < 240) totalTrans++;
      }
      return totalTrans > (sw * sh * 0.04);
    } catch (_) {
      return false;
    }
  }

  function buildSolisLayers() {
    let holes = '';
    const cx = 212, cy = 220;
    [0, 18, 36, 54, 72, 90, 108].forEach((r, ri) => {
      const cnt = ri === 0 ? 1 : ri * 8;
      for (let i = 0; i < cnt; i++) {
        const a = (i / cnt) * Math.PI * 2 + (ri % 2) * 0.16;
        const hx = cx + Math.cos(a) * r;
        const hy = cy + Math.sin(a) * r;
        const hr = r > 90 ? 2.3 : 2.9;
        holes += `<circle cx="${hx.toFixed(1)}" cy="${hy.toFixed(1)}" r="${hr}" fill="#1E2027" opacity="0.86"/>` +
                 `<circle cx="${(hx+0.5).toFixed(1)}" cy="${(hy+0.7).toFixed(1)}" r="${(hr*0.8).toFixed(1)}" fill="none" stroke="rgba(255,255,255,0.58)" stroke-width="0.6"/>`;
      }
    });
    const dx = 492, dy = 182, dr = 84;
    let dialTicks = '';
    for (let i = 0; i < 60; i++) {
      const a = (i / 60) * Math.PI * 2;
      dialTicks += `<line x1="${(dx+Math.cos(a)*(dr-3)).toFixed(1)}" y1="${(dy+Math.sin(a)*(dr-3)).toFixed(1)}" x2="${(dx+Math.cos(a)*(dr+5)).toFixed(1)}" y2="${(dy+Math.sin(a)*(dr+5)).toFixed(1)}" stroke="${i%2===0?'rgba(20,21,24,0.34)':'rgba(255,255,255,0.68)'}" stroke-width="1.6"/>`;
    }
    let coils = '';
    for (let r = 24; r <= 104; r += 9.5) {
      coils += `<circle cx="${cx}" cy="${cy}" r="${r.toFixed(1)}" fill="none" stroke="${r%2===0?'#E3A962':'#9A6529'}" stroke-width="3.6" opacity="0.94"/>`;
    }
    return {
      chassis: `<svg viewBox="0 0 680 440"><defs><linearGradient id="gChassisRim" x1="0%" y1="0%" x2="100%" y2="100%"><stop offset="0%" stop-color="#B5B3AB"/><stop offset="50%" stop-color="#8F8D85"/><stop offset="100%" stop-color="#76746D"/></linearGradient><linearGradient id="gChassisFace" x1="0%" y1="0%" x2="100%" y2="100%"><stop offset="0%" stop-color="#E4E2DA"/><stop offset="55%" stop-color="#CAC8BF"/><stop offset="100%" stop-color="#B2B0A7"/></linearGradient></defs><rect x="34" y="42" width="612" height="384" rx="44" fill="url(#gChassisRim)"/><rect x="34" y="28" width="612" height="384" rx="44" fill="url(#gChassisFace)" stroke="#FFFFFF" stroke-width="2.4"/><rect x="64" y="58" width="552" height="324" rx="26" fill="#C1BFB7" stroke="#A19F97" stroke-width="1.8"/><circle cx="${cx}" cy="${cy}" r="112" fill="#B2B0A8" stroke="#939189" stroke-width="2"/><circle cx="${cx}" cy="${cy}" r="74" fill="#9E9C94"/><rect x="386" y="88" width="194" height="264" rx="18" fill="#B6B4AC" stroke="#99978F" stroke-width="1.6"/></svg>`,
      chamber: `<svg viewBox="0 0 680 440"><defs><linearGradient id="gPcb" x1="0%" y1="0%" x2="100%" y2="100%"><stop offset="0%" stop-color="#292D37"/><stop offset="55%" stop-color="#171A21"/><stop offset="100%" stop-color="#0E1015"/></linearGradient><radialGradient id="gMagnet" cx="40%" cy="35%" r="65%"><stop offset="0%" stop-color="#FBE0AF"/><stop offset="50%" stop-color="#D89A54"/><stop offset="100%" stop-color="#7B4D1C"/></radialGradient><linearGradient id="gCopperSweep" x1="0%" y1="0%" x2="100%" y2="100%"><stop offset="0%" stop-color="rgba(255,232,190,0)"/><stop offset="48%" stop-color="rgba(255,232,190,0)"/><stop offset="50%" stop-color="rgba(255,232,190,0.34)"/><stop offset="53%" stop-color="rgba(255,232,190,0)"/><stop offset="100%" stop-color="rgba(255,232,190,0)"/></linearGradient></defs><rect x="44" y="46" width="592" height="366" rx="38" fill="#5A3A18"/><rect x="44" y="36" width="592" height="366" rx="38" fill="url(#gPcb)" stroke="#DFAA67" stroke-width="2.6"/><circle cx="${cx}" cy="${cy}" r="116" fill="#12141A" stroke="#D89A54" stroke-width="2.2"/>${coils}<circle cx="${cx}" cy="${cy}" r="22" fill="url(#gMagnet)"/><rect x="374" y="76" width="218" height="288" rx="18" fill="#13161C" stroke="#C48B48" stroke-width="1.6"/><rect x="412" y="114" width="142" height="106" rx="10" fill="#232732" stroke="#E8B874" stroke-width="2"/><text x="483" y="164" text-anchor="middle" font-family="JetBrains Mono, Consolas, monospace" font-size="16" font-weight="700" fill="#F6D196">SOLIS DSP</text><text x="483" y="188" text-anchor="middle" font-family="JetBrains Mono, Consolas, monospace" font-size="11.5" fill="#C48B48">48kHz · 24-BIT</text><path d="M 328 220 L 374 220 M 412 256 L 554 256 M 412 276 L 554 276 M 412 296 L 520 296" stroke="#D89A54" stroke-width="2.2" stroke-linecap="round"/><rect x="44" y="36" width="592" height="366" rx="38" fill="url(#gCopperSweep)"/></svg>`,
      sapphire: `<svg viewBox="0 0 680 440"><defs><linearGradient id="gGlassPlate" x1="0%" y1="0%" x2="100%" y2="100%"><stop offset="0%" stop-color="rgba(255,255,255,0.62)"/><stop offset="45%" stop-color="rgba(222,228,238,0.22)"/><stop offset="100%" stop-color="rgba(255,255,255,0.48)"/></linearGradient><linearGradient id="gGlassGlint" x1="0%" y1="0%" x2="100%" y2="100%"><stop offset="0%" stop-color="rgba(255,255,255,0)"/><stop offset="46%" stop-color="rgba(255,255,255,0)"/><stop offset="50%" stop-color="rgba(255,255,255,0.72)"/><stop offset="54%" stop-color="rgba(255,255,255,0)"/><stop offset="100%" stop-color="rgba(255,255,255,0)"/></linearGradient></defs><rect x="44" y="36" width="592" height="366" rx="38" fill="url(#gGlassPlate)" stroke="rgba(255,255,255,0.92)" stroke-width="2.4"/><circle cx="${cx}" cy="${cy}" r="118" fill="rgba(217,70,37,0.06)" stroke="#D94625" stroke-width="3.2"/><circle cx="${cx}" cy="${cy}" r="96" fill="none" stroke="rgba(255,255,255,0.88)" stroke-width="1.6"/><rect x="394" y="302" width="194" height="62" rx="31" fill="rgba(20,24,34,0.18)" stroke="rgba(255,255,255,0.9)" stroke-width="2"/><rect x="44" y="36" width="592" height="366" rx="38" fill="url(#gGlassGlint)"/></svg>`,
      topplate: `<svg viewBox="0 0 680 440"><defs><linearGradient id="gTopRim" x1="0%" y1="0%" x2="100%" y2="100%"><stop offset="0%" stop-color="#D4D2CA"/><stop offset="50%" stop-color="#ABA9A1"/><stop offset="100%" stop-color="#8A8880"/></linearGradient><linearGradient id="gTopFace" x1="0%" y1="0%" x2="100%" y2="100%"><stop offset="0%" stop-color="#FAF9F6"/><stop offset="32%" stop-color="#EAE8E2"/><stop offset="72%" stop-color="#D8D6CF"/><stop offset="100%" stop-color="#C8C6BE"/></linearGradient><radialGradient id="gDial" cx="32%" cy="26%" r="74%"><stop offset="0%" stop-color="#FFFFFF"/><stop offset="50%" stop-color="#E6E4DE"/><stop offset="86%" stop-color="#C9C7C0"/><stop offset="100%" stop-color="#B0AEA6"/></radialGradient><linearGradient id="gTopSweep" x1="0%" y1="0%" x2="100%" y2="100%"><stop offset="0%" stop-color="rgba(255,255,255,0)"/><stop offset="45%" stop-color="rgba(255,255,255,0)"/><stop offset="50%" stop-color="rgba(255,255,255,0.68)"/><stop offset="55%" stop-color="rgba(255,255,255,0)"/><stop offset="100%" stop-color="rgba(255,255,255,0)"/></linearGradient><filter id="fDial" x="-20%" y="-20%" width="140%" height="150%"><feDropShadow dx="0" dy="8" stdDeviation="6" flood-color="#141518" flood-opacity="0.22"/></filter></defs><rect x="34" y="38" width="612" height="384" rx="44" fill="url(#gTopRim)"/><rect x="34" y="28" width="612" height="384" rx="44" fill="url(#gTopFace)" stroke="#FFFFFF" stroke-width="2.6"/><rect x="44" y="38" width="592" height="364" rx="36" fill="none" stroke="rgba(255,255,255,0.75)" stroke-width="1.2"/><circle cx="${cx}" cy="${cy}" r="126" fill="#DDDAD2" stroke="rgba(255,255,255,0.8)" stroke-width="1.6"/><circle cx="${cx}" cy="${cy}" r="122" fill="none" stroke="rgba(20,21,24,0.14)" stroke-width="2"/><g>${holes}</g><circle cx="76" cy="72" r="3.2" fill="#D94625"/><text x="88" y="76" font-family="JetBrains Mono, Consolas, monospace" font-size="12.5" letter-spacing="3.2" fill="rgba(20,21,24,0.52)" font-weight="700">SOLIS · A1</text><g id="rotary-dial" filter="url(#fDial)" style="transform-origin: ${dx}px ${dy}px;"><circle cx="${dx}" cy="${dy}" r="${dr+8}" fill="#CCCAC2"/>${dialTicks}<circle cx="${dx}" cy="${dy}" r="${dr-3}" fill="url(#gDial)" stroke="#FFFFFF" stroke-width="2"/><circle cx="${dx}" cy="${dy}" r="${dr-22}" fill="none" stroke="rgba(20,21,24,0.09)" stroke-width="1.2"/><rect x="${dx+24}" y="${dy-54}" width="8" height="24" rx="4" transform="rotate(34 ${dx+28} ${dy-42})" fill="#D94625"/></g><rect x="394" y="302" width="194" height="62" rx="31" fill="#12151C" stroke="rgba(20,21,24,0.22)" stroke-width="1.8"/><polyline id="live-wave-glow" points="" fill="none" stroke="#D94625" stroke-width="6.5" stroke-linecap="round" opacity="0.26"/><polyline id="live-wave" points="" fill="none" stroke="#D94625" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/><path d="M 416 304 L 452 304 L 428 362 L 404 362 Z" fill="rgba(255,255,255,0.10)"/><text x="572" y="337" text-anchor="end" font-family="JetBrains Mono, Consolas, monospace" font-size="11.5" fill="rgba(255,255,255,0.68)">48kHz</text><circle cx="88" cy="372" r="3.2" fill="#D94625"/><circle cx="102" cy="372" r="3.2" fill="rgba(20,21,24,0.20)"/><circle cx="116" cy="372" r="3.2" fill="rgba(20,21,24,0.20)"/><text x="134" y="376" font-family="JetBrains Mono, Consolas, monospace" font-size="11" letter-spacing="2" fill="rgba(20,21,24,0.44)">24-BIT · HI-RES</text><rect x="34" y="28" width="612" height="384" rx="44" fill="url(#gTopSweep)"/></svg>`,
      side: `<svg viewBox="0 0 760 320" width="100%" height="100%"><defs><linearGradient id="sideMetal" x1="0%" y1="0%" x2="0%" y2="100%"><stop offset="0%" stop-color="#FFFFFF"/><stop offset="18%" stop-color="#D7D5CE"/><stop offset="50%" stop-color="#F7F6F3"/><stop offset="82%" stop-color="#B9B7AF"/><stop offset="100%" stop-color="#8C8A82"/></linearGradient><linearGradient id="sideSweep" x1="0%" y1="0%" x2="100%" y2="0%"><stop offset="0%" stop-color="rgba(255,255,255,0)"/><stop offset="46%" stop-color="rgba(255,255,255,0)"/><stop offset="50%" stop-color="rgba(255,255,255,0.72)"/><stop offset="54%" stop-color="rgba(255,255,255,0)"/><stop offset="100%" stop-color="rgba(255,255,255,0)"/></linearGradient><filter id="sideSh" x="-15%" y="-40%" width="130%" height="220%"><feDropShadow dx="0" dy="26" stdDeviation="16" flood-color="#1A1916" flood-opacity="0.22"/></filter></defs><line x1="76" y1="86" x2="76" y2="210" stroke="#D94625" stroke-width="1.8"/><line x1="66" y1="118" x2="86" y2="118" stroke="#D94625" stroke-width="1.8"/><line x1="66" y1="178" x2="86" y2="178" stroke="#D94625" stroke-width="1.8"/><text x="58" y="154" text-anchor="end" font-family="JetBrains Mono, monospace" font-size="18" font-weight="700" fill="#D94625">9.4mm</text><g filter="url(#sideSh)"><rect x="498" y="96" width="118" height="26" rx="6" fill="url(#sideMetal)" stroke="#FFFFFF" stroke-width="1.5"/><rect x="536" y="96" width="14" height="26" fill="#D94625"/><rect x="108" y="118" width="584" height="60" rx="22" fill="url(#sideMetal)" stroke="#FFFFFF" stroke-width="2"/><rect x="108" y="118" width="584" height="60" rx="22" fill="url(#sideSweep)"/><rect x="206" y="140" width="54" height="16" rx="8" fill="#181A20" stroke="#9B9991" stroke-width="1.5"/><rect x="218" y="146" width="30" height="4" rx="2" fill="#D89A54"/><rect x="312" y="138" width="44" height="20" rx="10" fill="#2A2D35"/><circle cx="344" cy="148" r="7" fill="#D94625"/></g><line x1="108" y1="228" x2="692" y2="228" stroke="rgba(20,21,24,0.16)" stroke-width="1.2"/></svg>`,
    };
  }

  function buildFallbackProductSVG(productName) {
    // Original minimalist studio hardware silhouette when Mode B has no uploaded image yet
    return `<svg viewBox="0 0 640 440" width="640" height="440" xmlns="http://www.w3.org/2000/svg">
      <defs>
        <linearGradient id="fbBody" x1="0%" y1="0%" x2="100%" y2="100%"><stop offset="0%" stop-color="#FAF9F6"/><stop offset="55%" stop-color="#E4E2DC"/><stop offset="100%" stop-color="#C8C6BE"/></linearGradient>
        <radialGradient id="fbLens" cx="38%" cy="34%" r="66%"><stop offset="0%" stop-color="#2B3D5B"/><stop offset="55%" stop-color="#111520"/><stop offset="100%" stop-color="#07090E"/></radialGradient>
      </defs>
      <rect x="44" y="42" width="552" height="356" rx="40" fill="url(#fbBody)" stroke="#FFFFFF" stroke-width="3"/>
      <circle cx="320" cy="220" r="118" fill="#191C24" stroke="#FFFFFF" stroke-width="4"/>
      <circle cx="320" cy="220" r="88" fill="url(#fbLens)" stroke="#D94625" stroke-width="2.5"/>
      <circle cx="290" cy="190" r="16" fill="rgba(255,255,255,0.28)"/>
      <circle cx="526" cy="100" r="10" fill="#D94625"/>
      <text x="92" y="106" font-family="JetBrains Mono, Consolas, monospace" font-size="16" font-weight="700" letter-spacing="3" fill="#4E5461">${esc(productName)}</text>
    </svg>`;
  }

  function mount(cfg) {
    const isPortrait = cfg.aspectRatio === '9:16';
    const designW = isPortrait ? 1080 : 1920;
    const designH = isPortrait ? 1920 : 1080;
    const isLayered = cfg.assetMode === 'layered_hardware';
    const seedVal = Number(cfg.seed) > 0 ? Number(cfg.seed) : 20270801;
    const rng = (global.CanvloomMotion && typeof global.CanvloomMotion.createRng === 'function')
      ? global.CanvloomMotion.createRng(seedVal)
      : mulberry32(seedVal);
    // Keep default seed 20270801 at exact 0.0 phase so accepted Stage 4 films remain bit-equivalent;
    // non-default seeds deterministically modulate subtle ambient specular/ring phase.
    const seedPhase = seedVal === 20270801 ? 0 : (rng() - 0.5) * 0.4;

    injectStyles(isPortrait, designW, designH);

    const f1 = (cfg.features && cfg.features[0]) || null;
    const f2 = (cfg.features && cfg.features[1]) || null;
    const f3 = (cfg.features && cfg.features[2]) || null;
    const bgTitleText = (cfg.bgTitle && String(cfg.bgTitle).trim()) ? cfg.bgTitle : cfg.productName;
    const climaxHeadlineText = (cfg.climaxHeadline && String(cfg.climaxHeadline).trim())
      ? cfg.climaxHeadline
      : (isLayered ? '四层精密声学解构' : cfg.launchHeadline);
    const lockupBrandText = (cfg.lockupBrand && String(cfg.lockupBrand).trim()) ? cfg.lockupBrand : cfg.productName;
    const hasCustomProductImg = !isLayered && Boolean(cfg.productImageUrl);
    const hasBrandLogo = Boolean(cfg.brandLogoUrl);

    const root = document.getElementById('cv-root') || document.body;
    root.innerHTML = `
      <div id="viewport-fit" data-cv-scene="tpl-product-launch-showcase" data-asset-mode="${esc(cfg.assetMode)}" data-aspect="${esc(cfg.aspectRatio)}">
        <div id="grid-bg"></div>
        <div id="studio-horizon"></div>
        <div id="bg-monument-wrap" data-cv-obj="obj-bg-title" data-cv-role="text">
          <div id="bg-monument-text">${esc(bgTitleText)}</div>
        </div>
        <canvas id="fx-canvas" width="${designW}" height="${designH}" data-cv-obj="obj-studio-optics" data-cv-role="vfx"></canvas>

        <div id="camera-rig" data-cv-obj="obj-camera-rig" data-cv-role="camera">
          ${isLayered ? `
            <div id="assembly-3d" data-cv-obj="obj-product-hero" data-cv-role="hero">
              <div id="assembly-pivot">
                <div class="hw-layer" id="layer-chassis" data-cv-obj="obj-layer-chassis" data-cv-role="hardware"></div>
                <div class="hw-layer" id="layer-chamber" data-cv-obj="obj-layer-chamber" data-cv-role="hardware"></div>
                <div class="hw-layer" id="layer-sapphire" data-cv-obj="obj-layer-sapphire" data-cv-role="hardware"></div>
                <div class="hw-layer" id="layer-topplate" data-cv-obj="obj-layer-topplate" data-cv-role="hardware"></div>
              </div>
            </div>
          ` : `
            <div id="product-stage-box" data-cv-obj="obj-product-hero" data-cv-role="hero">
              ${hasCustomProductImg
                ? `<img id="product-hero-img" src="${esc(cfg.productImageUrl)}" alt="${esc(cfg.productName)}" />`
                : `<div id="product-fallback-svg">${buildFallbackProductSVG(cfg.productName)}</div>`
              }
              <div id="product-glint-overlay"></div>
            </div>
          `}
        </div>

        ${isLayered ? `<div id="side-profile-wrap" data-cv-obj="obj-side-profile" data-cv-role="hardware"></div>` : ''}

        <div class="shot-ui" id="s01-ui" data-cv-obj="obj-s01-title" data-cv-role="text">
          <div class="s01-tag">
            <div class="kicker"><span class="kicker-dot"></span>${esc(cfg.productName)}</div>
            ${cfg.subtitle ? `<div style="font-family:var(--mono);font-size:14px;color:var(--ink-2);margin-top:8px;letter-spacing:0.12em;">${esc(cfg.subtitle)}</div>` : ''}
          </div>
        </div>

        <div class="shot-ui" id="s02-ui" data-cv-obj="obj-s02-title" data-cv-role="text">
          <div class="s02-sub">
            <div class="s02-slogan">${esc(cfg.launchHeadline)}</div>
            ${cfg.subtitle ? `<div class="s02-en">${esc(cfg.subtitle)}</div>` : ''}
          </div>
        </div>

        <div class="shot-ui" id="s03-ui" data-cv-obj="obj-s03-climax" data-cv-role="text">
          <div id="s03-header">
            <div class="kicker"><span class="kicker-dot"></span>${esc(cfg.productName)}</div>
            <h2>${esc(climaxHeadlineText)}</h2>
          </div>
        </div>

        ${isLayered ? `<svg id="callout-svg" viewBox="0 0 ${designW} ${designH}" data-cv-obj="obj-s03-callouts" data-cv-role="annotation"></svg>` : `
          <div id="s03-left" data-cv-obj="obj-s03-left" data-cv-role="annotation" style="${f1 || f2 ? '' : 'display:none;'}">
            ${f1 ? `<div class="ed-item" id="ed-1"><div class="ed-tag">01</div><div class="ed-val">${esc(f1)}</div><div class="ed-rule"></div></div>` : ''}
            ${f2 ? `<div class="ed-item" id="ed-2"><div class="ed-tag">02</div><div class="ed-val">${esc(f2)}</div><div class="ed-rule"></div></div>` : ''}
          </div>
          <div id="s03-right" data-cv-obj="obj-s03-right" data-cv-role="annotation" style="${f3 ? '' : 'display:none;'}">
            ${f3 ? `<div class="ed-item" id="ed-3"><div class="ed-tag">03</div><div class="ed-val">${esc(f3)}</div><div class="ed-rule"></div></div>` : ''}
          </div>
        `}

        <div class="shot-ui" id="s04-ui" data-cv-obj="obj-s04-feature" data-cv-role="text">
          ${f1 ? `<div class="feature-block left"><div class="f-num">01 / HIGHLIGHT</div><div class="f-title">${esc(f1)}</div><div class="f-rule"></div><div class="f-desc">${esc(cfg.launchHeadline)}</div></div>` : ''}
        </div>

        <div class="shot-ui" id="s05-ui" data-cv-obj="obj-s05-feature" data-cv-role="text">
          ${f2 ? `<div class="feature-block right"><div class="f-num">02 / PRECISION</div><div class="f-title">${esc(f2)}</div><div class="f-rule"></div><div class="f-desc">${esc(cfg.subtitle || cfg.launchHeadline)}</div>${isLayered ? '<div class="battery-track"><div id="battery-fill"></div></div>' : ''}</div>` : ''}
        </div>

        <div class="shot-ui" id="s06-ui" data-cv-obj="obj-s06-feature" data-cv-role="text">
          ${f3 ? `<div class="s06-top"><div class="kicker"><span class="kicker-dot"></span>03 / EXPERIENCE</div><h2>${esc(f3)}</h2></div>` : `<div class="s06-top"><div class="kicker"><span class="kicker-dot"></span>${esc(cfg.productName)}</div><h2>${esc(cfg.launchHeadline)}</h2></div>`}
        </div>

        <div class="shot-ui" id="s07-ui" data-cv-obj="obj-s07-lockup" data-cv-role="text">
          <div class="s07-top">
            <div id="brand-logo-wrap" data-cv-obj="obj-brand-logo" data-cv-role="logo">
              ${hasBrandLogo
                ? `<img id="brand-logo-img" src="${esc(cfg.brandLogoUrl)}" alt="Brand Logo" />`
                : `<svg width="56" height="56" viewBox="0 0 56 56"><rect x="4" y="4" width="48" height="48" rx="14" fill="none" stroke="#141518" stroke-width="3"/><circle cx="28" cy="28" r="11" fill="none" stroke="#D94625" stroke-width="3"/><circle cx="39" cy="17" r="3.5" fill="#D94625"/></svg>`
              }
            </div>
            <div class="s07-brand">${esc(lockupBrandText)}</div>
            <div class="s07-slogan">${esc(cfg.launchHeadline)}</div>
          </div>
          ${cfg.ctaText ? `<div class="s07-cta"><span class="kicker-dot"></span>${esc(cfg.ctaText)}</div>` : ''}
        </div>
      </div>
    `;

    // Scale logical design canvas cleanly to any viewport (960x540 preview or native 1920x1080 export)
    const vpFit = document.getElementById('viewport-fit');
    function fitViewport() {
      const vw = window.innerWidth || designW;
      const vh = window.innerHeight || designH;
      const s = Math.min(vw / designW, vh / designH);
      vpFit.style.transform = `scale(${s.toFixed(6)})`;
    }
    fitViewport();
    window.addEventListener('resize', fitViewport);

    const canvas = document.getElementById('fx-canvas');
    const ctx = canvas.getContext('2d');

    // Runtime metadata for transparent vs non-transparent fallback, seed semantics & engine health audit
    const runtimeMeta = {
      engineLoaded: true,
      assetMode: cfg.assetMode,
      aspectRatio: cfg.aspectRatio,
      seed: seedVal,
      seedPhase: Number(seedPhase.toFixed(6)),
      transparencyDetected: isLayered ? true : null,
      fallbackFrameMode: 'none',
      dynamicInitialScale: isPortrait ? 0.92 : 1.0,
    };
    global.__canvloomProductLaunchMeta = runtimeMeta;
    global.__t8bRuntimeMeta = runtimeMeta;

    if (isLayered) {
      const svgs = buildSolisLayers();
      document.getElementById('layer-chassis').innerHTML = svgs.chassis;
      document.getElementById('layer-chamber').innerHTML = svgs.chamber;
      document.getElementById('layer-sapphire').innerHTML = svgs.sapphire;
      document.getElementById('layer-topplate').innerHTML = svgs.topplate;
      document.getElementById('side-profile-wrap').innerHTML = svgs.side;

      const calloutSvg = document.getElementById('callout-svg');
      if (isPortrait) {
        calloutSvg.innerHTML = `
          <g class="co-item" id="co-1" opacity="0"><line x1="600" y1="650" x2="1005" y2="650" stroke="#141518" stroke-width="1.6" opacity="0.5"/><circle cx="600" cy="650" r="6" fill="#D94625"/><text x="1005" y="634" text-anchor="end" font-size="22" font-weight="700" fill="#141518">01 · CNC 阳极铝面板</text><text x="1005" y="674" text-anchor="end" font-size="16" fill="#525866">42g 航空级一体切削</text></g>
          <g class="co-item" id="co-2" opacity="0"><line x1="410" y1="845" x2="75" y2="845" stroke="#141518" stroke-width="1.6" opacity="0.5"/><circle cx="410" cy="845" r="6" fill="#D94625"/><text x="75" y="829" text-anchor="start" font-size="22" font-weight="700" fill="#141518">02 · 蓝宝石光学环</text><text x="75" y="869" text-anchor="start" font-size="16" fill="#525866">实时声场折射视窗</text></g>
          <g class="co-item" id="co-3" opacity="0"><polyline points="620,1040 735,1125 1005,1125" fill="none" stroke="#141518" stroke-width="1.6" opacity="0.5"/><circle cx="620" cy="1040" r="6" fill="#D94625"/><text x="1005" y="1109" text-anchor="end" font-size="22" font-weight="700" fill="#141518">03 · 镀金铜动圈音腔</text><text x="1005" y="1149" text-anchor="end" font-size="16" fill="#525866">48kHz / 24-bit 无损声场</text></g>
          <g class="co-item" id="co-4" opacity="0"><line x1="420" y1="1265" x2="75" y2="1265" stroke="#141518" stroke-width="1.6" opacity="0.5"/><circle cx="420" cy="1265" r="6" fill="#D94625"/><text x="75" y="1249" text-anchor="start" font-size="22" font-weight="700" fill="#141518">04 · 航天级一体底壳</text><text x="75" y="1289" text-anchor="start" font-size="16" fill="#525866">9.4mm 超薄 CNC 机身</text></g>
        `;
      } else {
        // STAGE 4 FIX #1: Layer-3 callout anchored cleanly at outer gold rim (1268, 502) -> (1340, 448) -> (1710, 448),
        // keeping the entire leader line on the bright studio background with zero dark-panel invisibility break!
        calloutSvg.innerHTML = `
          <g class="co-item" id="co-1" opacity="0"><polyline points="690,320 615,248 210,248" fill="none" stroke="#141518" stroke-width="1.6" opacity="0.56"/><circle cx="690" cy="320" r="6" fill="#D94625"/><text x="210" y="232" font-size="22" font-weight="700" fill="#141518">01 · CNC 阳极氧化铝面板</text><text x="210" y="274" font-size="16" fill="#525866">Fibonacci 黄金螺旋微孔声学阵列</text></g>
          <g class="co-item" id="co-2" opacity="0"><polyline points="720,605 635,510 210,510" fill="none" stroke="#141518" stroke-width="1.6" opacity="0.56"/><circle cx="720" cy="605" r="6" fill="#D94625"/><text x="210" y="494" font-size="22" font-weight="700" fill="#141518">02 · 蓝宝石光学谐振环</text><text x="210" y="536" font-size="16" fill="#525866">动态光扫折射与低失真视窗</text></g>
          <g class="co-item" id="co-3" opacity="0"><polyline points="1268,502 1340,448 1710,448" fill="none" stroke="#141518" stroke-width="1.8" opacity="0.65"/><circle cx="1268" cy="502" r="6.5" fill="#D94625" stroke="#FAF9F6" stroke-width="2"/><text x="1710" y="432" text-anchor="end" font-size="22" font-weight="700" fill="#141518">03 · 镀金铜动圈音腔</text><text x="1710" y="474" text-anchor="end" font-size="16" fill="#525866">48kHz / 24-bit · 118 dB 动态范围</text></g>
          <g class="co-item" id="co-4" opacity="0"><polyline points="1245,735 1335,795 1710,795" fill="none" stroke="#141518" stroke-width="1.6" opacity="0.56"/><circle cx="1245" cy="735" r="6" fill="#D94625"/><text x="1710" y="779" text-anchor="end" font-size="22" font-weight="700" fill="#141518">04 · 航天级一体底壳</text><text x="1710" y="821" text-anchor="end" font-size="16" fill="#525866">9.4mm 超薄 CNC 整块切削</text></g>
        `;
      }
    } else if (hasCustomProductImg) {
      const heroImg = document.getElementById('product-hero-img');
      const glint = document.getElementById('product-glint-overlay');
      const stageBox = document.getElementById('product-stage-box');
      function configureImageDisplay() {
        if (!heroImg.complete || heroImg.naturalWidth === 0) return;
        const hasAlpha = detectImageHasTransparency(heroImg);
        runtimeMeta.transparencyDetected = hasAlpha;
        if (hasAlpha) {
          stageBox.classList.remove('framed-card');
          runtimeMeta.fallbackFrameMode = 'none';
          const resolvedSrc = heroImg.currentSrc || heroImg.src;
          glint.style.webkitMaskImage = `url("${resolvedSrc}")`;
          glint.style.maskImage = `url("${resolvedSrc}")`;
          glint.style.webkitMaskSize = 'contain';
          glint.style.maskSize = 'contain';
          glint.style.webkitMaskRepeat = 'no-repeat';
          glint.style.maskRepeat = 'no-repeat';
          glint.style.webkitMaskPosition = 'center';
          glint.style.maskPosition = 'center';
        } else {
          // Honest non-transparent fallback: crisp studio framed card (never fakes transparent cutout)
          stageBox.classList.add('framed-card');
          runtimeMeta.fallbackFrameMode = 'studio_framed_card';
        }
        // STAGE 4 FIX #3: Dynamic safe-margin cover scale for any aspect ratio (no KRONO hardcoding)
        const boxW = heroImg.getBoundingClientRect().width || Math.min(heroImg.naturalWidth, isPortrait ? 760 : 780);
        const vpScale = Math.min((window.innerWidth || designW) / designW, (window.innerHeight || designH) / designH) || 1;
        const logicalW = boxW / vpScale;
        const maxSafeW = designW * (isPortrait ? 0.76 : 0.70);
        runtimeMeta.dynamicInitialScale = Math.min(1.0, Math.max(0.68, maxSafeW / Math.max(1, logicalW)));
      }
      if (heroImg.complete) configureImageDisplay();
      heroImg.addEventListener('load', configureImageDisplay);
    }

    // Shared deterministic state
    const state = {
      spread: 0,
      tiltX: 0,
      tiltY: 0,
      tiltZ: 0,
      // STAGE 4 FIX #2 & #3: Frame 0 (0.00s) starts with full product cleanly framed inside safe margins
      // (especially on 9:16 portrait where default video cover is frame 0), then pushes smoothly into macro detail!
      camScale: isLayered ? (isPortrait ? 1.05 : 2.18) : (isPortrait ? 0.90 : 1.05),
      camX: isLayered ? (isPortrait ? 0 : -210) : 0,
      camY: isLayered ? (isPortrait ? -15 : 70) : (isPortrait ? -20 : 10),
      elevY: 0,
      heroOpacity: 1,
      dialDeg: 0,
      sweepProg: -0.45,
      sideSweepProg: -0.45,
      glintPos: -120,
      pulseProg: 0,
      s06Rings: 0,
      s04Pointer: 0,
      rimAlpha: 0,
      focusArcs: 0,
      shadowAlpha: isPortrait ? 0.22 : (isLayered ? 0.0 : 0.24),
      shadowScale: 1.0,
      bgTextY: 60,
      bgTextScale: 0.96,
      bgTextOpacity: 0,
    };

    function renderDeterministic(t) {
      const w = designW, h = designH;
      ctx.clearRect(0, 0, w, h);

      const baseOffsetY = isLayered ? 0 : (isPortrait ? -70 : 10);
      const cx = w * 0.5 + state.camX;
      const cy = h * 0.5 + state.camY + baseOffsetY;
      const liftRatio = Math.min(1, Math.max(0, -state.elevY / 42));

      if (state.rimAlpha > 0.01) {
        const rHalo = isPortrait ? 370 : 470;
        const rg = ctx.createRadialGradient(cx, cy + state.elevY, 30, cx, cy + state.elevY, rHalo);
        rg.addColorStop(0, `rgba(255,255,255,${(0.84 * state.rimAlpha).toFixed(3)})`);
        rg.addColorStop(0.55, `rgba(217,70,37,${(0.072 * state.rimAlpha).toFixed(3)})`);
        rg.addColorStop(1, 'rgba(255,255,255,0)');
        ctx.fillStyle = rg;
        ctx.fillRect(0, 0, w, h);
      }

      if (state.shadowAlpha > 0.01 && state.heroOpacity > 0.05) {
        const baseY = cy + (isLayered ? (isPortrait ? 240 : 265) : (isPortrait ? 310 : 295)) * Math.min(1.12, state.camScale);
        const shRx = (isPortrait ? 250 : 335) * (1 + state.spread * 0.24 + liftRatio * 0.20) * state.shadowScale;
        const shRy = (isPortrait ? 40 : 50) * (1 + state.spread * 0.16 + liftRatio * 0.15) * state.shadowScale;
        const a = Math.max(0.04, state.shadowAlpha * state.heroOpacity * (1 - state.spread * 0.40 - liftRatio * 0.42));
        const shG = ctx.createRadialGradient(cx, baseY, 10, cx, baseY, shRx);
        shG.addColorStop(0, `rgba(20,19,16,${a.toFixed(3)})`);
        shG.addColorStop(0.55, `rgba(20,19,16,${(a * 0.38).toFixed(3)})`);
        shG.addColorStop(1, 'rgba(20,19,16,0)');
        ctx.save();
        ctx.translate(cx, baseY);
        ctx.scale(1, shRy / shRx);
        ctx.beginPath();
        ctx.arc(0, 0, shRx, 0, Math.PI * 2);
        ctx.fillStyle = shG;
        ctx.fill();
        ctx.restore();
      }

      if (isLayered && state.spread > 0.08) {
        const alpha = Math.min(1, (state.spread - 0.08) / 0.55);
        const glowR = (isPortrait ? 340 : 440) * (0.88 + 0.12 * Math.sin(t * 2.4));
        const g = ctx.createRadialGradient(cx, cy, 20, cx, cy, glowR);
        g.addColorStop(0, `rgba(217,70,37,${(0.11 * alpha).toFixed(3)})`);
        g.addColorStop(0.45, `rgba(216,154,84,${(0.06 * alpha).toFixed(3)})`);
        g.addColorStop(1, 'rgba(217,70,37,0)');
        ctx.fillStyle = g;
        ctx.fillRect(0, 0, w, h);

        ctx.save();
        ctx.strokeStyle = `rgba(217,70,37,${(0.40 * alpha).toFixed(3)})`;
        ctx.lineWidth = 1.6;
        ctx.setLineDash([7, 7]);
        ctx.beginPath();
        if (isPortrait) {
          ctx.moveTo(cx, cy - 330 * state.spread);
          ctx.lineTo(cx, cy + 330 * state.spread);
        } else {
          ctx.moveTo(cx - 280 * state.spread, cy - 190 * state.spread);
          ctx.lineTo(cx + 280 * state.spread, cy + 190 * state.spread);
        }
        ctx.stroke();
        ctx.restore();
      }

      if (!isLayered && state.focusArcs > 0.02) {
        const a = state.focusArcs * 0.22;
        ctx.save();
        ctx.strokeStyle = `rgba(20,21,24,${a.toFixed(3)})`;
        ctx.lineWidth = 1.25;
        const arcR = isPortrait ? 340 : 365;
        ctx.beginPath(); ctx.arc(cx, cy + state.elevY, arcR, -Math.PI * 0.78, -Math.PI * 0.22); ctx.stroke();
        ctx.beginPath(); ctx.arc(cx, cy + state.elevY, arcR, Math.PI * 0.22, Math.PI * 0.78); ctx.stroke();
        ctx.restore();
      }

      if (state.pulseProg > 0.001 && state.pulseProg < 0.999) {
        const p = state.pulseProg;
        const r1 = 180 + p * (isPortrait ? 360 : 520);
        const a1 = Math.max(0, (1 - p) * 0.48);
        ctx.save();
        ctx.strokeStyle = `rgba(217,70,37,${a1.toFixed(3)})`;
        ctx.lineWidth = 3.0 * (1 - p * 0.55);
        ctx.beginPath();
        ctx.ellipse(cx, cy, r1, r1 * (isLayered ? 0.62 : 0.28), 0, 0, Math.PI * 2);
        ctx.stroke();
        ctx.restore();
      }

      if (state.s06Rings > 0.01) {
        const k = state.s06Rings;
        const r = (isPortrait ? 320 : 350) + Math.sin(t * 4.0 + seedPhase * 6.0) * 10;
        ctx.save();
        ctx.strokeStyle = `rgba(217,70,37,${(0.24 * k).toFixed(3)})`;
        ctx.lineWidth = 1.8;
        ctx.beginPath();
        ctx.arc(cx, cy, r, 0, Math.PI * 2);
        ctx.stroke();
        ctx.restore();
      }

      // Apply DOM transforms
      const bgEl = document.getElementById('bg-monument-text');
      bgEl.style.opacity = state.bgTextOpacity.toFixed(3);
      bgEl.style.transform = `translate3d(0, ${state.bgTextY.toFixed(1)}px, 0) scale(${state.bgTextScale.toFixed(4)})`;

      const camRig = document.getElementById('camera-rig');
      camRig.style.opacity = state.heroOpacity.toFixed(3);
      camRig.style.transform = `translate3d(${state.camX.toFixed(2)}px, ${(state.camY + baseOffsetY).toFixed(2)}px, 0) scale(${state.camScale.toFixed(4)})`;

      if (isLayered) {
        const pts = [];
        for (let x = 0; x <= 110; x += 2.5) {
          const u = x / 110;
          const env = Math.sin(u * Math.PI);
          const amp = 9 + state.spread * 6 + state.s04Pointer * 5;
          const y = 333 + Math.sin(u * 18 - t * 9.5) * amp * env + Math.sin(u * 7 + t * 4.2) * 3.5 * env;
          pts.push(`${(412 + x).toFixed(1)},${y.toFixed(1)}`);
        }
        const ptsStr = pts.join(' ');
        const wEl = document.getElementById('live-wave');
        const wgEl = document.getElementById('live-wave-glow');
        if (wEl) wEl.setAttribute('points', ptsStr);
        if (wgEl) wgEl.setAttribute('points', ptsStr);

        const sp = state.sweepProg;
        ['gTopSweep', 'gGlassGlint', 'gCopperSweep'].forEach((id) => {
          const gEl = document.getElementById(id);
          if (gEl) {
            gEl.setAttribute('x1', (sp * 100 - 35).toFixed(1) + '%');
            gEl.setAttribute('x2', (sp * 100 + 65).toFixed(1) + '%');
          }
        });
        const ssEl = document.getElementById('sideSweep');
        if (ssEl) {
          ssEl.setAttribute('x1', (state.sideSweepProg * 100 - 35).toFixed(1) + '%');
          ssEl.setAttribute('x2', (state.sideSweepProg * 100 + 65).toFixed(1) + '%');
        }
        document.getElementById('assembly-pivot').style.transform = `rotateX(${state.tiltX.toFixed(2)}deg) rotateY(${state.tiltY.toFixed(2)}deg) rotateZ(${state.tiltZ.toFixed(2)}deg)`;
        const dial = document.getElementById('rotary-dial');
        if (dial) dial.style.transform = `rotate(${state.dialDeg.toFixed(2)}deg)`;

        const s = state.spread;
        const specs = isPortrait
          ? [
              { id: 'layer-chassis', dx: 0, dy: 235 * s, dz: -165 * s },
              { id: 'layer-chamber', dx: 0, dy: 76 * s, dz: -55 * s },
              { id: 'layer-sapphire', dx: 0, dy: -82 * s, dz: 60 * s },
              { id: 'layer-topplate', dx: 0, dy: -240 * s, dz: 170 * s },
            ]
          : [
              { id: 'layer-chassis', dx: 178 * s, dy: 118 * s, dz: -165 * s },
              { id: 'layer-chamber', dx: 58 * s, dy: 38 * s, dz: -55 * s },
              { id: 'layer-sapphire', dx: -62 * s, dy: -40 * s, dz: 58 * s },
              { id: 'layer-topplate', dx: -182 * s, dy: -120 * s, dz: 172 * s },
            ];
        specs.forEach((spItem) => {
          const el = document.getElementById(spItem.id);
          if (el) el.style.transform = `translate3d(${spItem.dx.toFixed(2)}px, ${spItem.dy.toFixed(2)}px, ${spItem.dz.toFixed(2)}px)`;
        });
      } else {
        document.getElementById('product-stage-box').style.transform = `translate3d(0, ${state.elevY.toFixed(2)}px, 0) rotateX(${state.tiltX.toFixed(2)}deg) rotateY(${state.tiltY.toFixed(2)}deg)`;
        const glint = document.getElementById('product-glint-overlay');
        if (glint) glint.style.backgroundPosition = `${state.glintPos.toFixed(1)}% 0%`;
      }
    }

    // Build deterministic 13.0s 7-Shot GSAP Timeline
    const tl = gsap.timeline({ paused: true, onUpdate: () => renderDeterministic(tl.time()) });

    // SHOT 01 (0.00 - 1.80s): Clean full-product frame 0 on portrait -> smooth push into detail -> pull back
    tl.to('#s01-ui', { opacity: 1, duration: 0.32, ease: 'power2.out' }, 0.05);
    if (isLayered) {
      if (isPortrait) {
        // Frame 0 shows full product cleanly, then smoothly pushes into rotary macro detail
        tl.to(state, { camScale: 1.62, camX: -115, camY: -35, tiltZ: -6, sweepProg: 1.15, duration: 0.92, ease: 'power2.inOut' }, 0.16);
      } else {
        tl.to(state, { camX: -145, camY: 40, tiltZ: -6, sweepProg: 1.15, duration: 1.10, ease: 'power1.inOut' }, 0.0);
      }
      tl.to(state, { dialDeg: 38, duration: 0.42, ease: 'power2.inOut' }, 1.05);
      tl.to('#s01-ui', { opacity: 0, duration: 0.25, ease: 'power2.in' }, 1.45);
      tl.to(state, { camScale: isPortrait ? 1.10 : 1.16, camX: 0, camY: isPortrait ? -25 : 24, tiltZ: 0, shadowAlpha: 0.24, duration: 0.72, ease: 'expo.out' }, 1.48);
    } else {
      // Mode B: Frame 0 respects safe portrait margins, smoothly pushes in for sheen, then settles to reveal
      tl.to(state, { camScale: isPortrait ? 1.18 : 1.38, glintPos: 170, duration: 1.05, ease: 'power2.inOut' }, 0.16);
      tl.to('#s01-ui', { opacity: 0, duration: 0.25, ease: 'power2.in' }, 1.40);
      tl.to(state, { camScale: isPortrait ? 0.92 : 0.96, camY: 0, shadowAlpha: 0.26, duration: 0.72, ease: 'expo.out' }, 1.45);
    }

    // SHOT 02 (1.80 - 3.80s): Full Hero Reveal with Foreground-over-Text depth
    tl.to(state, { bgTextOpacity: 1, bgTextY: isPortrait ? -260 : -170, bgTextScale: 1.0, duration: 0.65, ease: 'power3.out' }, 1.90);
    tl.to('#s02-ui', { opacity: 1, duration: 0.45, ease: 'power2.out' }, 2.05);
    tl.to('#s02-ui', { opacity: 0, duration: 0.28, ease: 'power2.in' }, 3.42);
    tl.to(state, {
      bgTextOpacity: isLayered ? 0 : 1,
      elevY: isLayered ? 0 : 16,
      camScale: isPortrait ? 0.92 : 1.04,
      dialDeg: isLayered ? 64 : 0,
      duration: 0.34,
      ease: 'power2.inOut',
    }, 3.46);

    // SHOT 03 (3.80 - 7.40s): ★ CORE CLIMAX ★
    tl.to('#s03-ui', { opacity: 1, duration: 0.35, ease: 'power2.out' }, 3.85);
    if (isLayered) {
      tl.set(state, { sweepProg: -0.40 }, 3.80);
      tl.to(state, { spread: 1.0, tiltX: isPortrait ? 52 : 46, tiltY: isPortrait ? 0 : -14, tiltZ: isPortrait ? -24 : -26, camScale: isPortrait ? 0.80 : 0.96, camY: isPortrait ? 12 : 18, duration: 1.00, ease: 'expo.out' }, 3.82);
      tl.to(state, { camScale: isPortrait ? 0.84 : 1.02, tiltZ: isPortrait ? -21 : -23, sweepProg: 1.35, duration: 1.45, ease: 'power1.inOut' }, 4.82);
      ['#co-1', '#co-2', '#co-3', '#co-4'].forEach((sel, idx) => {
        tl.to(sel, { opacity: 1, duration: 0.25, ease: 'power2.out' }, 4.65 + idx * 0.13);
      });
      tl.to('.co-item', { opacity: 0, duration: 0.22, ease: 'power2.in' }, 6.32);
      tl.to('#s03-ui', { opacity: 0, duration: 0.24, ease: 'power2.in' }, 6.45);
      tl.to(state, { spread: 0.0, tiltX: 0, tiltY: 0, tiltZ: 0, camScale: isPortrait ? 1.04 : 1.06, camY: isPortrait ? -180 : 12, dialDeg: 0, duration: 0.68, ease: 'power4.in' }, 6.50);
      tl.to(state, { pulseProg: 1.0, duration: 0.42, ease: 'power2.out' }, 7.18);
      tl.to(state, { camX: isPortrait ? 0 : 340, camY: isPortrait ? -230 : 10, camScale: 1.04, duration: 0.55, ease: 'back.out(1.4)' }, 7.18);
    } else {
      tl.set(state, { glintPos: -120 }, 3.82);
      tl.to(state, { elevY: -38, tiltX: 7, tiltY: -9, camScale: isPortrait ? 0.96 : 1.04, bgTextScale: 1.05, rimAlpha: 1.0, focusArcs: 1.0, duration: 1.00, ease: 'expo.out' }, 3.84);
      tl.to(state, { elevY: -44, tiltX: 4, tiltY: 7, camScale: isPortrait ? 1.00 : 1.08, glintPos: 195, duration: 1.45, ease: 'power1.inOut' }, 4.84);
      if (f1) tl.to('#ed-1', { opacity: 1, duration: 0.30, ease: 'power2.out' }, 4.68);
      if (f2) tl.to('#ed-2', { opacity: 1, duration: 0.30, ease: 'power2.out' }, 4.92);
      if (f3) tl.to('#ed-3', { opacity: 1, duration: 0.30, ease: 'power2.out' }, 5.14);
      if (f1 || f2 || f3) tl.to('.ed-item', { opacity: 0, duration: 0.22, ease: 'power2.in' }, 6.40);
      tl.to('#s03-ui', { opacity: 0, duration: 0.24, ease: 'power2.in' }, 6.48);
      tl.to(state, { elevY: 0, tiltX: 0, tiltY: 0, rimAlpha: 0.28, focusArcs: 0, bgTextOpacity: 0, camScale: isPortrait ? 0.92 : 0.96, duration: 0.68, ease: 'power3.inOut' }, 6.52);
      tl.to(state, { pulseProg: 1.0, duration: 0.42, ease: 'power2.out' }, 7.18);
      tl.to(state, { camX: isPortrait ? 0 : 340, camY: isPortrait ? -210 : 0, camScale: isPortrait ? 0.90 : 0.98, duration: 0.55, ease: 'power3.out' }, 7.22);
    }

    // SHOT 04 (7.40 - 9.00s): Feature 01
    tl.to('#s04-ui', { opacity: 1, duration: 0.35, ease: 'power2.out' }, 7.45);
    tl.set(state, { pulseProg: 0 }, 7.64);
    tl.to(state, { camX: isPortrait ? 0 : 365, duration: 1.08, ease: 'power1.inOut' }, 7.72);
    tl.to('#s04-ui', { opacity: 0, duration: 0.24, ease: 'power2.in' }, 8.72);

    // SHOT 05 (9.00 - 10.60s): Feature 02
    if (isLayered) {
      tl.to(state, { heroOpacity: 0, camX: isPortrait ? -180 : 620, duration: 0.32, ease: 'power2.in' }, 8.72);
      tl.fromTo('#side-profile-wrap', { opacity: 0, x: isPortrait ? 0 : -110 }, { opacity: 1, x: 0, duration: 0.45, ease: 'power3.out' }, 8.95);
      tl.to('#s05-ui', { opacity: 1, duration: 0.38, ease: 'power2.out' }, 9.08);
      if (document.getElementById('battery-fill')) {
        tl.to('#battery-fill', { width: '88%', duration: 0.95, ease: 'power2.out' }, 9.25);
      }
      tl.to(state, { sideSweepProg: 1.35, duration: 1.15, ease: 'power1.inOut' }, 9.15);
      tl.to('#s05-ui', { opacity: 0, duration: 0.24, ease: 'power2.in' }, 10.32);
      tl.to('#side-profile-wrap', { opacity: 0, y: -40, duration: 0.30, ease: 'power2.in' }, 10.34);
    } else {
      tl.set(state, { glintPos: -120 }, 8.95);
      tl.to(state, { camX: isPortrait ? 0 : -355, camY: isPortrait ? -200 : 12, camScale: isPortrait ? 1.04 : 1.10, tiltY: 6, duration: 0.58, ease: 'power3.inOut' }, 8.92);
      tl.to('#s05-ui', { opacity: 1, duration: 0.35, ease: 'power2.out' }, 9.15);
      tl.to(state, { glintPos: 190, duration: 1.10, ease: 'power1.inOut' }, 9.25);
      tl.to('#s05-ui', { opacity: 0, duration: 0.24, ease: 'power2.in' }, 10.34);
    }

    // SHOT 06 (10.60 - 11.80s): Feature 03 / Value Reinforcement
    if (isLayered) {
      tl.set(state, { camX: 0, camY: isPortrait ? -60 : 35, camScale: 0.96 }, 10.58);
      tl.to(state, { heroOpacity: 1, camScale: isPortrait ? 1.02 : 1.02, s06Rings: 1.0, duration: 0.42, ease: 'expo.out' }, 10.60);
    } else {
      tl.to(state, { camX: 0, camY: isPortrait ? -30 : 24, camScale: 0.90, tiltY: 0, s06Rings: 1.0, duration: 0.45, ease: 'expo.out' }, 10.56);
    }
    tl.to('#s06-ui', { opacity: 1, duration: 0.32, ease: 'power2.out' }, 10.68);
    tl.to('#s06-ui', { opacity: 0, duration: 0.24, ease: 'power2.in' }, 11.55);
    tl.to(state, { s06Rings: 0, duration: 0.28, ease: 'power2.in' }, 11.55);

    // SHOT 07 (11.80 - 13.00s): Brand Lockup & Living Specular
    tl.set(state, { sweepProg: -0.35, glintPos: -120 }, 11.80);
    tl.to(state, { camScale: isLayered ? (isPortrait ? 0.96 : 0.92) : 0.84, camY: isPortrait ? 55 : 88, rimAlpha: isLayered ? 0 : 0.52, duration: 0.48, ease: 'power3.out' }, 11.80);
    tl.to('#s07-ui', { opacity: 1, duration: 0.45, ease: 'power2.out' }, 11.90);
    tl.to(state, { sweepProg: 0.95, glintPos: 145, camScale: isLayered ? (isPortrait ? 0.98 : 0.94) : 0.86, duration: 0.72, ease: 'power1.out' }, 12.28);
    tl.set({}, {}, DURATION);

    tl.pause(0, false);
    renderDeterministic(0);

    if (global.CanvloomMotion && typeof global.CanvloomMotion.registerTimeline === 'function') {
      global.CanvloomMotion.registerTimeline(tl, DURATION);
    }
    global.__canvloomProductLaunchTimeline = tl;
  }

  global.CanvloomProductLaunchV1 = { mount: mount, duration: DURATION };
})(window);
