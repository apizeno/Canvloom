/* Canvloom Motion Primitives Registry v5.0
 * Deterministic, GSAP 3 verified motion building blocks for AI-generated scenes.
 * Exposed globally at window.CanvloomPrimitives.
 */
(function () {
  'use strict';

  function splitTextReveal(tl, selector, startAt, opts) {
    const cfg = opts || {};
    const el = typeof selector === 'string' ? document.querySelector(selector) : selector;
    if (!el || !tl) return tl;
    const text = el.textContent || '';
    if (!el.dataset.cvSplit) {
      el.dataset.cvSplit = '1';
      el.innerHTML = Array.from(text)
        .map(function (ch) {
          if (ch === ' ') return '<span class="cv-ch" style="display:inline-block">&nbsp;</span>';
          return '<span class="cv-ch" style="display:inline-block">' + ch + '</span>';
        })
        .join('');
    }
    const chars = el.querySelectorAll('.cv-ch');
    return tl.from(
      chars,
      {
        opacity: 0,
        y: cfg.y != null ? cfg.y : 26,
        duration: cfg.duration || 0.65,
        stagger: cfg.stagger || 0.035,
        ease: cfg.ease || 'power4.out',
      },
      startAt || 0,
    );
  }

  function maskReveal(tl, selector, startAt, opts) {
    const cfg = opts || {};
    const dir = cfg.direction || 'up';
    const fromClip =
      dir === 'left'
        ? 'inset(0 0 0 100%)'
        : dir === 'right'
          ? 'inset(0 100% 0 0)'
          : dir === 'down'
            ? 'inset(0 0 100% 0)'
            : 'inset(100% 0 0 0)';
    return tl.fromTo(
      selector,
      { clipPath: fromClip, opacity: 0.01 },
      {
        clipPath: 'inset(0% 0% 0% 0%)',
        opacity: 1,
        duration: cfg.duration || 0.85,
        ease: cfg.ease || 'expo.out',
      },
      startAt || 0,
    );
  }

  function drawSvgPath(tl, selector, startAt, opts) {
    const cfg = opts || {};
    const paths = document.querySelectorAll(selector);
    paths.forEach(function (p) {
      if (typeof p.getTotalLength === 'function') {
        const len = p.getTotalLength();
        p.style.strokeDasharray = String(len);
        p.style.strokeDashoffset = String(len);
      }
    });
    return tl.to(
      paths,
      {
        strokeDashoffset: 0,
        duration: cfg.duration || 1.1,
        stagger: cfg.stagger || 0.12,
        ease: cfg.ease || 'power2.inOut',
      },
      startAt || 0,
    );
  }

  function countUp(tl, selector, startAt, opts) {
    const cfg = opts || {};
    const el = typeof selector === 'string' ? document.querySelector(selector) : selector;
    if (!el || !tl) return tl;
    const state = { v: Number(cfg.from) || 0 };
    const to = Number(cfg.to) || 100;
    const decimals = Number(cfg.decimals) || 0;
    const prefix = cfg.prefix || '';
    const suffix = cfg.suffix || '';
    return tl.to(
      state,
      {
        v: to,
        duration: cfg.duration || 1.4,
        ease: cfg.ease || 'power2.out',
        onUpdate: function () {
          el.textContent = prefix + state.v.toFixed(decimals) + suffix;
        },
      },
      startAt || 0,
    );
  }

  function cameraPush(tl, selector, startAt, opts) {
    const cfg = opts || {};
    return tl.fromTo(
      selector,
      { scale: cfg.fromScale != null ? cfg.fromScale : 1.0, x: cfg.fromX || 0, y: cfg.fromY || 0 },
      {
        scale: cfg.toScale != null ? cfg.toScale : 1.08,
        x: cfg.toX || 0,
        y: cfg.toY || 0,
        duration: cfg.duration || 3.0,
        ease: cfg.ease || 'sine.inOut',
      },
      startAt || 0,
    );
  }

  function explodeLayers(tl, selectors, startAt, opts) {
    const cfg = opts || {};
    const list = Array.isArray(selectors) ? selectors : [selectors];
    const spacing = cfg.spacing != null ? cfg.spacing : 52;
    const center = (list.length - 1) / 2;
    list.forEach(function (sel, idx) {
      const z = (center - idx) * spacing;
      tl.to(
        sel,
        {
          z: z,
          duration: cfg.duration || 1.15,
          ease: cfg.ease || 'back.out(1.4)',
        },
        (startAt || 0) + idx * (cfg.stagger || 0.12),
      );
    });
    return tl;
  }

  function lightSweep(tl, selector, startAt, opts) {
    const cfg = opts || {};
    return tl.fromTo(
      selector,
      { x: cfg.fromX || '-110%' },
      {
        x: cfg.toX || '120%',
        duration: cfg.duration || 1.2,
        ease: cfg.ease || 'power2.inOut',
      },
      startAt || 0,
    );
  }

  function staggerCards(tl, selector, startAt, opts) {
    const cfg = opts || {};
    return tl.fromTo(
      selector,
      { opacity: 0, y: cfg.y != null ? cfg.y : 28, scale: cfg.scale != null ? cfg.scale : 0.94 },
      {
        opacity: 1,
        y: 0,
        scale: 1,
        duration: cfg.duration || 0.7,
        stagger: cfg.stagger || 0.14,
        ease: cfg.ease || 'back.out(1.5)',
      },
      startAt || 0,
    );
  }

  window.CanvloomPrimitives = {
    version: '5.0-m3',
    splitTextReveal: splitTextReveal,
    maskReveal: maskReveal,
    drawSvgPath: drawSvgPath,
    countUp: countUp,
    cameraPush: cameraPush,
    explodeLayers: explodeLayers,
    lightSweep: lightSweep,
    staggerCards: staggerCards,
  };
})();
