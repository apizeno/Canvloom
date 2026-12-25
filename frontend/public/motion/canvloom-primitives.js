/* Canvloom Motion Primitives Registry v5.1-q5
 * Deterministic, GSAP 3 verified motion building blocks for AI-generated scenes.
 * Exposed globally at window.CanvloomPrimitives.
 *
 * Q5 M2 upgrades:
 *  - Base contract fixes (backward-compatible): explodeLayers (2D SVG spreadY + legacy Z),
 *    cameraPush (x/y + toX/toY), countUp (to=0 + initial t=0), splitTextReveal (XSS-safe + word wrap),
 *    drawSvgPath (fromTo + zero-length guard), wipeTransition (+down direction).
 *  - 6 new composable Q5 primitives: safeTypeReveal, calloutLeader, stagedExplode,
 *    pathFlow, shapeMaskTransition, cameraFocus.
 *  - Bounded execution evidence log on window.__canvloomPrimitivesExecuted (client evidence only).
 */
(function () {
  'use strict';

  var PRIMITIVES_VERSION = '5.1-q5';
  var SVG_NS = 'http://www.w3.org/2000/svg';
  var MAX_TRACE_ENTRIES = 64;
  var MAX_WARNINGS = 32;
  var scopeSeq = 0;

  var PRIMITIVE_META = {
    splitTextReveal: { version: '1.1.0', tier: 'base' },
    maskReveal: { version: '1.1.0', tier: 'base' },
    drawSvgPath: { version: '1.1.0', tier: 'base' },
    countUp: { version: '1.1.0', tier: 'base' },
    cameraPush: { version: '1.1.0', tier: 'base' },
    explodeLayers: { version: '1.1.0', tier: 'base' },
    lightSweep: { version: '1.1.0', tier: 'base' },
    staggerCards: { version: '1.1.0', tier: 'base' },
    heroParallax: { version: '1.1.0', tier: 'base' },
    glowPulse: { version: '1.1.0', tier: 'base' },
    barChartGrow: { version: '1.1.0', tier: 'base' },
    wipeTransition: { version: '1.1.0', tier: 'base' },
    safeTypeReveal: { version: '1.0.0', tier: 'q5_pro' },
    calloutLeader: { version: '1.0.0', tier: 'q5_pro' },
    stagedExplode: { version: '1.0.0', tier: 'q5_pro' },
    pathFlow: { version: '1.0.0', tier: 'q5_pro' },
    shapeMaskTransition: { version: '1.0.0', tier: 'q5_pro' },
    cameraFocus: { version: '1.0.0', tier: 'q5_pro' },
  };

  function ensureTraceStore() {
    if (!Array.isArray(window.__canvloomPrimitivesExecuted)) {
      window.__canvloomPrimitivesExecuted = [];
    }
    if (!Array.isArray(window.__canvloomRuntimeWarnings)) {
      window.__canvloomRuntimeWarnings = [];
    }
  }

  function pushWarning(msg) {
    ensureTraceStore();
    if (window.__canvloomRuntimeWarnings.length < MAX_WARNINGS) {
      window.__canvloomRuntimeWarnings.push(String(msg));
    }
  }

  function recordExecution(id, matchedCount, animated, degraded, warning, extra) {
    ensureTraceStore();
    var meta = PRIMITIVE_META[id] || { version: '1.0.0', tier: 'base' };
    var effectiveAnimated = Boolean(animated && matchedCount > 0);
    var effectiveDegraded = Boolean(degraded || matchedCount === 0);
    if (warning) {
      pushWarning(id + ': ' + warning);
    }
    var list = window.__canvloomPrimitivesExecuted;
    for (var i = 0; i < list.length; i++) {
      if (list[i].id === id) {
        list[i].callCount += 1;
        list[i].matchedCount += matchedCount;
        list[i].animated = list[i].animated || effectiveAnimated;
        list[i].degraded = list[i].degraded || effectiveDegraded;
        if (warning && list[i].warnings.length < 4) {
          list[i].warnings.push(String(warning));
        }
        if (extra && typeof extra === 'object') {
          Object.keys(extra).forEach(function (k) {
            list[i][k] = extra[k];
          });
        }
        return;
      }
    }
    if (list.length >= MAX_TRACE_ENTRIES) return;
    var entry = {
      id: id,
      version: meta.version,
      tier: meta.tier,
      callCount: 1,
      matchedCount: matchedCount,
      animated: effectiveAnimated,
      degraded: effectiveDegraded,
      warnings: warning ? [String(warning)] : [],
    };
    if (extra && typeof extra === 'object') {
      Object.keys(extra).forEach(function (k) {
        entry[k] = extra[k];
      });
    }
    list.push(entry);
  }

  function nextScopeId(prefix) {
    scopeSeq += 1;
    return 'cvp-' + prefix + '-' + scopeSeq;
  }

  function clampNum(val, min, max, fallback) {
    if (val === null || val === undefined || val === '') return fallback;
    var n = Number(val);
    if (!isFinite(n)) return fallback;
    if (n < min) return min;
    if (n > max) return max;
    return n;
  }

  function resolveElements(selector) {
    if (!selector) return [];
    if (typeof selector === 'string') {
      try {
        return Array.from(document.querySelectorAll(selector));
      } catch (e) {
        return [];
      }
    }
    if (selector instanceof Element) {
      return [selector];
    }
    if (Array.isArray(selector) || (typeof selector.length === 'number' && typeof selector !== 'function')) {
      var out = [];
      for (var i = 0; i < selector.length; i++) {
        var sub = resolveElements(selector[i]);
        for (var j = 0; j < sub.length; j++) {
          out.push(sub[j]);
        }
      }
      return out;
    }
    return [];
  }

  function isSvgNode(el) {
    return Boolean(el && typeof SVGElement !== 'undefined' && el instanceof SVGElement);
  }

  function isCjkChar(ch) {
    if (!ch) return false;
    var code = ch.charCodeAt(0);
    return (
      (code >= 0x4e00 && code <= 0x9fff) ||
      (code >= 0x3400 && code <= 0x4dbf) ||
      (code >= 0x3000 && code <= 0x303f) ||
      (code >= 0xff00 && code <= 0xffef)
    );
  }

  function tokenizeBilingualText(text, mode) {
    var m = mode || 'auto';
    var chars = Array.from(String(text || ''));
    if (m === 'char') {
      return chars.map(function (c) {
        return { text: c, isSpace: c === ' ' };
      });
    }
    var tokens = [];
    var buf = '';
    var flushBuf = function () {
      if (buf) {
        tokens.push({ text: buf, isSpace: false });
        buf = '';
      }
    };
    for (var i = 0; i < chars.length; i++) {
      var ch = chars[i];
      if (/\s/.test(ch)) {
        flushBuf();
        tokens.push({ text: ' ', isSpace: true });
      } else if (m === 'auto' && isCjkChar(ch)) {
        flushBuf();
        tokens.push({ text: ch, isSpace: false });
      } else {
        buf += ch;
      }
    }
    flushBuf();
    return tokens;
  }

  function buildSafeTokenSpans(el, mode) {
    var text = el.textContent || '';
    if (el.dataset && el.dataset.cvSplit === '1') {
      return Array.from(el.querySelectorAll('.cv-ch'));
    }
    var tokens = tokenizeBilingualText(text, mode);
    while (el.firstChild) {
      el.removeChild(el.firstChild);
    }
    var spans = [];
    var scope = nextScopeId('txt');
    for (var i = 0; i < tokens.length; i++) {
      var tok = tokens[i];
      if (tok.isSpace) {
        el.appendChild(document.createTextNode(' '));
      } else {
        var span = document.createElement('span');
        span.className = 'cv-ch';
        span.setAttribute('data-cvp-scope', scope);
        span.style.display = 'inline-block';
        span.textContent = tok.text;
        el.appendChild(span);
        spans.push(span);
      }
    }
    if (el.dataset) {
      el.dataset.cvSplit = '1';
      el.dataset.cvScope = scope;
    }
    return spans;
  }

  /* =========================================================================
   * BASE 12 PRIMITIVES (v1.1.0 — backward-compatible contract & safety fixes)
   * ========================================================================= */

  function splitTextReveal(tl, selector, startAt, opts) {
    var cfg = opts || {};
    var els = resolveElements(selector);
    var el = els[0];
    if (!el || !tl) {
      recordExecution('splitTextReveal', 0, false, true, 'target element or timeline missing');
      return tl;
    }
    var dur = clampNum(cfg.duration, 0.05, 10, 0.65);
    var stag = clampNum(cfg.stagger, 0, 1.5, 0.035);
    var y = clampNum(cfg.y, -240, 240, 26);
    var t0 = clampNum(startAt, 0, 300, 0);

    if (isSvgNode(el)) {
      tl.fromTo(
        el,
        { opacity: 0, y: y },
        { opacity: 1, y: 0, duration: dur, ease: cfg.ease || 'power4.out' },
        t0,
      );
      recordExecution('splitTextReveal', 1, true, false, '');
      return tl;
    }

    var tokens = buildSafeTokenSpans(el, cfg.mode || 'auto');
    if (tokens.length === 0) {
      recordExecution('splitTextReveal', 1, false, true, 'empty text content');
      return tl;
    }
    tl.fromTo(
      tokens,
      { opacity: 0, y: y },
      { opacity: 1, y: 0, duration: dur, stagger: stag, ease: cfg.ease || 'power4.out' },
      t0,
    );
    recordExecution('splitTextReveal', 1, true, false, '');
    return tl;
  }

  function maskReveal(tl, selector, startAt, opts) {
    var cfg = opts || {};
    var els = resolveElements(selector);
    if (!tl || els.length === 0) {
      recordExecution('maskReveal', 0, false, true, 'no matching elements');
      return tl;
    }
    var dir = cfg.direction || 'up';
    var fromClip =
      dir === 'left'
        ? 'inset(0% 0% 0% 100%)'
        : dir === 'right'
          ? 'inset(0% 100% 0% 0%)'
          : dir === 'down'
            ? 'inset(0% 0% 100% 0%)'
            : 'inset(100% 0% 0% 0%)';
    var dur = clampNum(cfg.duration, 0.05, 10, 0.85);
    var t0 = clampNum(startAt, 0, 300, 0);
    tl.fromTo(
      els,
      { clipPath: fromClip, opacity: 0.01 },
      { clipPath: 'inset(0% 0% 0% 0%)', opacity: 1, duration: dur, ease: cfg.ease || 'expo.out' },
      t0,
    );
    recordExecution('maskReveal', els.length, true, false, '');
    return tl;
  }

  function drawSvgPath(tl, selector, startAt, opts) {
    var cfg = opts || {};
    var els = resolveElements(selector);
    if (!tl || els.length === 0) {
      recordExecution('drawSvgPath', 0, false, true, 'no matching SVG path elements');
      return tl;
    }
    var dur = clampNum(cfg.duration, 0.05, 15, 1.1);
    var stag = clampNum(cfg.stagger, 0, 2, 0.12);
    var t0 = clampNum(startAt, 0, 300, 0);
    var drawn = 0;
    els.forEach(function (p, idx) {
      if (typeof p.getTotalLength !== 'function') return;
      var len = 0;
      try {
        len = p.getTotalLength();
      } catch (e) {
        len = 0;
      }
      if (!isFinite(len) || len <= 0) return;
      p.style.strokeDasharray = String(len);
      tl.fromTo(
        p,
        { strokeDashoffset: len },
        { strokeDashoffset: 0, duration: dur, ease: cfg.ease || 'power2.inOut' },
        t0 + idx * stag,
      );
      drawn += 1;
    });
    recordExecution('drawSvgPath', drawn, drawn > 0, drawn === 0, drawn === 0 ? 'zero drawable SVG paths' : '');
    return tl;
  }

  function countUp(tl, selector, startAt, opts) {
    var cfg = opts || {};
    var els = resolveElements(selector);
    var el = els[0];
    if (!el || !tl) {
      recordExecution('countUp', 0, false, true, 'target element or timeline missing');
      return tl;
    }
    var fromVal = clampNum(cfg.from, -1e9, 1e9, 0);
    var toVal = cfg.to !== null && cfg.to !== undefined && cfg.to !== '' ? clampNum(cfg.to, -1e9, 1e9, 100) : 100;
    var decimals = Math.round(clampNum(cfg.decimals, 0, 4, 0));
    var dur = clampNum(cfg.duration, 0.05, 15, 1.4);
    var t0 = clampNum(startAt, 0, 300, 0);
    var prefix = cfg.prefix != null ? String(cfg.prefix) : '';
    var suffix = cfg.suffix != null ? String(cfg.suffix) : '';
    var state = { v: fromVal };
    var formatVal = function (n) {
      return prefix + Number(n).toFixed(decimals) + suffix;
    };
    el.textContent = formatVal(fromVal);
    tl.fromTo(
      state,
      { v: fromVal },
      {
        v: toVal,
        duration: dur,
        ease: cfg.ease || 'power2.out',
        immediateRender: true,
        onUpdate: function () {
          el.textContent = formatVal(state.v);
        },
      },
      t0,
    );
    recordExecution('countUp', 1, true, false, '');
    return tl;
  }

  function cameraPush(tl, selector, startAt, opts) {
    var cfg = opts || {};
    var els = resolveElements(selector);
    if (!tl || els.length === 0) {
      recordExecution('cameraPush', 0, false, true, 'no matching camera element');
      return tl;
    }
    var fromScale = clampNum(cfg.fromScale, 0.25, 4.0, 1.0);
    var toScale = clampNum(cfg.toScale, 0.25, 4.0, 1.08);
    var fromX = clampNum(cfg.fromX, -1920, 1920, 0);
    var fromY = clampNum(cfg.fromY, -1920, 1920, 0);
    var toX = cfg.toX != null ? clampNum(cfg.toX, -1920, 1920, 0) : clampNum(cfg.x, -1920, 1920, 0);
    var toY = cfg.toY != null ? clampNum(cfg.toY, -1920, 1920, 0) : clampNum(cfg.y, -1920, 1920, 0);
    var dur = clampNum(cfg.duration, 0.05, 30, 3.0);
    var t0 = clampNum(startAt, 0, 300, 0);
    tl.fromTo(
      els,
      { scale: fromScale, x: fromX, y: fromY },
      { scale: toScale, x: toX, y: toY, duration: dur, ease: cfg.ease || 'sine.inOut' },
      t0,
    );
    recordExecution('cameraPush', els.length, true, false, '');
    return tl;
  }

  function explodeLayers(tl, selectors, startAt, opts) {
    var cfg = opts || {};
    var els = resolveElements(selectors);
    if (!tl || els.length === 0) {
      recordExecution('explodeLayers', 0, false, true, 'no matching layer elements');
      return tl;
    }
    var dur = clampNum(cfg.duration, 0.05, 15, 1.15);
    var stag = clampNum(cfg.stagger, 0, 2, 0.12);
    var t0 = clampNum(startAt, 0, 300, 0);
    var center = (els.length - 1) / 2;

    var hasSvg = els.some(isSvgNode);
    var axis = cfg.axis || 'auto';
    if (axis === 'auto') {
      if (cfg.spreadY != null || cfg.spreadX != null || hasSvg) {
        axis = cfg.spreadX != null ? 'isometric' : 'y';
      } else {
        axis = 'z';
      }
    }

    var spreadY = clampNum(cfg.spreadY != null ? cfg.spreadY : cfg.spacing, -400, 400, 46);
    var spreadX = clampNum(cfg.spreadX, -400, 400, axis === 'isometric' ? Math.round(spreadY * 0.45) : 0);
    var spacingZ = clampNum(cfg.spacing, -400, 400, 52);

    els.forEach(function (el, idx) {
      var offset = idx - center;
      var props = { duration: dur, ease: cfg.ease || (axis === 'z' ? 'back.out(1.4)' : 'power3.out') };
      if (axis === 'z' && !isSvgNode(el)) {
        props.z = (center - idx) * spacingZ;
      } else if (axis === 'isometric') {
        props.y = offset * spreadY;
        props.x = offset * spreadX;
      } else {
        props.y = offset * spreadY;
      }
      tl.to(el, props, t0 + idx * stag);
    });
    recordExecution('explodeLayers', els.length, true, false, '');
    return tl;
  }

  function lightSweep(tl, selector, startAt, opts) {
    var cfg = opts || {};
    var els = resolveElements(selector);
    if (!tl || els.length === 0) {
      recordExecution('lightSweep', 0, false, true, 'no matching sheen element');
      return tl;
    }
    var dur = clampNum(cfg.duration, 0.05, 10, 1.2);
    var t0 = clampNum(startAt, 0, 300, 0);
    tl.fromTo(
      els,
      { x: cfg.fromX != null ? cfg.fromX : '-110%' },
      { x: cfg.toX != null ? cfg.toX : '120%', duration: dur, ease: cfg.ease || 'power2.inOut' },
      t0,
    );
    recordExecution('lightSweep', els.length, true, false, '');
    return tl;
  }

  function staggerCards(tl, selector, startAt, opts) {
    var cfg = opts || {};
    var els = resolveElements(selector);
    if (!tl || els.length === 0) {
      recordExecution('staggerCards', 0, false, true, 'no matching card elements');
      return tl;
    }
    var y = clampNum(cfg.y, -240, 240, 28);
    var scale = clampNum(cfg.scale, 0.2, 2.0, 0.94);
    var dur = clampNum(cfg.duration, 0.05, 10, 0.7);
    var stag = clampNum(cfg.stagger, 0, 2, 0.14);
    var t0 = clampNum(startAt, 0, 300, 0);
    tl.fromTo(
      els,
      { opacity: 0, y: y, scale: scale },
      { opacity: 1, y: 0, scale: 1, duration: dur, stagger: stag, ease: cfg.ease || 'back.out(1.5)' },
      t0,
    );
    recordExecution('staggerCards', els.length, true, false, '');
    return tl;
  }

  function heroParallax(tl, layers, startAt, opts) {
    var cfg = opts || {};
    var list = Array.isArray(layers) ? layers : [];
    if (!tl || list.length === 0) {
      recordExecution('heroParallax', 0, false, true, 'empty layers descriptor');
      return tl;
    }
    var dur = clampNum(cfg.duration, 0.05, 30, 4);
    var t0 = clampNum(startAt, 0, 300, 0);
    var sub = gsap.timeline();
    var matched = 0;
    list.forEach(function (layer) {
      if (!layer || !layer.el) return;
      var els = resolveElements(layer.el);
      if (els.length === 0) return;
      matched += els.length;
      sub.to(
        els,
        {
          x: clampNum(layer.x, -800, 800, 0),
          y: clampNum(layer.y, -800, 800, 0),
          scale: clampNum(layer.scale, 0.25, 3.0, 1),
          duration: dur,
          ease: cfg.ease || 'sine.inOut',
        },
        0,
      );
    });
    if (matched > 0) {
      tl.add(sub, t0);
    }
    recordExecution('heroParallax', matched, matched > 0, matched === 0, matched === 0 ? 'no layer elements matched' : '');
    return tl;
  }

  function glowPulse(tl, selector, startAt, opts) {
    var cfg = opts || {};
    var els = resolveElements(selector);
    if (!tl || els.length === 0) {
      recordExecution('glowPulse', 0, false, true, 'no matching glow elements');
      return tl;
    }
    var dur = clampNum(cfg.duration, 0.1, 20, 2.4);
    var minOp = clampNum(cfg.minOpacity, 0, 1, 0.35);
    var maxOp = clampNum(cfg.maxOpacity, 0, 1, 0.88);
    var sc = clampNum(cfg.scale, 0.5, 2.0, 1.08);
    var t0 = clampNum(startAt, 0, 300, 0);
    var sub = gsap.timeline();
    sub
      .fromTo(els, { opacity: minOp, scale: 1 }, { opacity: maxOp, scale: sc, duration: dur * 0.5, ease: 'sine.inOut' })
      .to(els, { opacity: Math.min(1, minOp + 0.1), scale: 1, duration: dur * 0.5, ease: 'sine.inOut' });
    tl.add(sub, t0);
    recordExecution('glowPulse', els.length, true, false, '');
    return tl;
  }

  function barChartGrow(tl, selector, startAt, opts) {
    var cfg = opts || {};
    var els = resolveElements(selector);
    if (!tl || els.length === 0) {
      recordExecution('barChartGrow', 0, false, true, 'no matching bar elements');
      return tl;
    }
    var horizontal = cfg.axis === 'x';
    var dur = clampNum(cfg.duration, 0.05, 10, 0.85);
    var stag = clampNum(cfg.stagger, 0, 2, 0.08);
    var t0 = clampNum(startAt, 0, 300, 0);
    var hasExplicitBaseline = cfg.baseline !== undefined && cfg.baseline !== null && isFinite(Number(cfg.baseline));
    var explicitBaseline = hasExplicitBaseline ? Number(cfg.baseline) : null;
    var fromOpacity = clampNum(cfg.fromOpacity, 0, 1, hasExplicitBaseline ? 1 : 0.4);
    var ease = cfg.ease || 'power3.out';
    var anchorMode = cfg.anchorMode || 'auto';

    var svgAnchored = 0;
    var htmlEls = [];
    for (var i = 0; i < els.length; i++) {
      var el = els[i];
      var offset = t0 + i * stag;
      if (isSvgNode(el) && anchorMode !== 'css' && typeof el.getBBox === 'function') {
        var bbox = null;
        try {
          bbox = el.getBBox();
        } catch (e) {
          bbox = null;
        }
        if (bbox && (bbox.width > 0 || bbox.height > 0)) {
          var ox = horizontal
            ? (hasExplicitBaseline ? explicitBaseline : bbox.x)
            : (bbox.x + bbox.width * 0.5);
          var oy = horizontal
            ? (bbox.y + bbox.height * 0.5)
            : (hasExplicitBaseline ? explicitBaseline : (bbox.y + bbox.height));
          var svgOrigin = ox.toFixed(2) + ' ' + oy.toFixed(2);
          tl.fromTo(
            el,
            horizontal
              ? { scaleX: 0, svgOrigin: svgOrigin, opacity: fromOpacity }
              : { scaleY: 0, svgOrigin: svgOrigin, opacity: fromOpacity },
            horizontal
              ? { scaleX: 1, svgOrigin: svgOrigin, opacity: 1, duration: dur, ease: ease, immediateRender: true }
              : { scaleY: 1, svgOrigin: svgOrigin, opacity: 1, duration: dur, ease: ease, immediateRender: true },
            offset,
          );
          svgAnchored += 1;
          continue;
        }
      }
      htmlEls.push({ el: el, offset: offset });
    }

    for (var j = 0; j < htmlEls.length; j++) {
      var item = htmlEls[j];
      tl.fromTo(
        item.el,
        horizontal
          ? { scaleX: 0, transformOrigin: '0% 50%', opacity: fromOpacity }
          : { scaleY: 0, transformOrigin: '50% 100%', opacity: fromOpacity },
        horizontal
          ? { scaleX: 1, opacity: 1, duration: dur, ease: ease, immediateRender: true }
          : { scaleY: 1, opacity: 1, duration: dur, ease: ease, immediateRender: true },
        item.offset,
      );
    }

    recordExecution('barChartGrow', els.length, true, false, '', {
      svgAnchoredCount: svgAnchored,
      axis: horizontal ? 'x' : 'y',
      baselineAnchored: true,
    });
    return tl;
  }

  function wipeTransition(tl, outSelector, inSelector, startAt, opts) {
    var cfg = opts || {};
    var outEls = resolveElements(outSelector);
    var inEls = resolveElements(inSelector);
    if (!tl || (outEls.length === 0 && inEls.length === 0)) {
      recordExecution('wipeTransition', 0, false, true, 'no matching out/in elements');
      return tl;
    }
    var dir = cfg.direction || 'left';
    var dur = clampNum(cfg.duration, 0.05, 10, 0.65);
    var t0 = clampNum(startAt, 0, 300, 0);
    var ease = cfg.ease || 'power3.inOut';
    var inFrom =
      dir === 'up'
        ? 'inset(100% 0% 0% 0%)'
        : dir === 'down'
          ? 'inset(0% 0% 100% 0%)'
          : dir === 'right'
            ? 'inset(0% 100% 0% 0%)'
            : 'inset(0% 0% 0% 100%)';
    var sub = gsap.timeline();
    if (outEls.length > 0) {
      sub.to(outEls, { opacity: 0, scale: 0.97, duration: dur * 0.75, ease: ease }, 0);
    }
    if (inEls.length > 0) {
      sub.fromTo(
        inEls,
        { clipPath: inFrom, autoAlpha: 1 },
        { clipPath: 'inset(0% 0% 0% 0%)', autoAlpha: 1, duration: dur, ease: ease, immediateRender: false },
        0,
      );
    }
    tl.add(sub, t0);
    recordExecution('wipeTransition', outEls.length + inEls.length, true, false, '');
    return tl;
  }

  /* =========================================================================
   * Q5 NEW PROFESSIONAL COMPOSABLE PRIMITIVES (v1.0.0, tier: q5_pro)
   * ========================================================================= */

  // 1. safeTypeReveal (P0): Measured bilingual text reveal with readability floor
  function safeTypeReveal(tl, selector, startAt, opts) {
    var cfg = opts || {};
    var els = resolveElements(selector);
    var el = els[0];
    if (!el || !tl) {
      recordExecution('safeTypeReveal', 0, false, true, 'target element or timeline missing');
      return tl;
    }
    var minFont = clampNum(cfg.minFontPx, 10, 72, 14);
    var maxFont = clampNum(cfg.maxFontPx, minFont, 180, 96);
    var dur = clampNum(cfg.duration, 0.05, 10, 0.65);
    var stag = clampNum(cfg.stagger, 0, 1.5, 0.03);
    var y = clampNum(cfg.y, -200, 200, 22);
    var t0 = clampNum(startAt, 0, 300, 0);
    var degraded = false;
    var warning = '';
    var measuredFontPx = 0;

    if (isSvgNode(el)) {
      var curSvgSize = parseFloat(getComputedStyle(el).fontSize || el.getAttribute('font-size') || '24');
      if (!isFinite(curSvgSize) || curSvgSize <= 0) curSvgSize = 24;
      curSvgSize = clampNum(curSvgSize, minFont, maxFont, 24);
      el.style.fontSize = curSvgSize + 'px';
      var maxW = clampNum(cfg.maxWidth, 40, 1920, 0);
      if (maxW > 0 && typeof el.getBBox === 'function') {
        var guard = 0;
        while (guard < 40 && curSvgSize > minFont) {
          var box = el.getBBox();
          if (box.width <= maxW) break;
          curSvgSize = Math.max(minFont, curSvgSize - 2);
          el.style.fontSize = curSvgSize + 'px';
          guard += 1;
        }
        var finalBox = el.getBBox();
        if (finalBox.width > maxW + 1) {
          degraded = true;
          warning = 'overflow_at_min_font(' + Math.round(finalBox.width) + '>' + Math.round(maxW) + ')';
          el.setAttribute('data-cv-overflow', '1');
        }
      }
      measuredFontPx = curSvgSize;
      tl.fromTo(el, { opacity: 0, y: y }, { opacity: 1, y: 0, duration: dur, ease: cfg.ease || 'power3.out' }, t0);
      recordExecution('safeTypeReveal', 1, true, degraded, warning, { fontPx: measuredFontPx, overflow: degraded });
      return tl;
    }

    // HTML element measurement: never shrinks below minFontPx and never silently clips
    el.style.wordBreak = 'break-word';
    el.style.overflowWrap = 'anywhere';
    var cs = getComputedStyle(el);
    var fontPx = parseFloat(cs.fontSize || '28');
    if (!isFinite(fontPx) || fontPx <= 0) fontPx = 28;
    fontPx = clampNum(fontPx, minFont, maxFont, 28);
    el.style.fontSize = fontPx + 'px';

    var parentRect = el.parentElement ? el.parentElement.getBoundingClientRect() : null;
    var limitW = clampNum(cfg.maxWidth, 40, 1920, parentRect && parentRect.width > 0 ? parentRect.width : el.clientWidth || 0);
    var limitH = clampNum(cfg.maxHeight, 20, 1920, parentRect && parentRect.height > 0 && cs.overflow === 'hidden' ? parentRect.height : 0);

    var fits = function () {
      var rect = el.getBoundingClientRect();
      var wOk = limitW <= 0 || (el.scrollWidth <= limitW + 2 && rect.width <= limitW + 2);
      var hOk = limitH <= 0 || (el.scrollHeight <= limitH + 2 && rect.height <= limitH + 2);
      return wOk && hOk;
    };

    var steps = 0;
    while (steps < 48 && fontPx > minFont && !fits()) {
      fontPx = Math.max(minFont, fontPx - 2);
      el.style.fontSize = fontPx + 'px';
      steps += 1;
    }
    if (!fits()) {
      degraded = true;
      warning = 'overflow_at_min_font(font=' + fontPx + 'px)';
      if (el.dataset) el.dataset.cvOverflow = '1';
    }
    measuredFontPx = fontPx;

    var tokens = buildSafeTokenSpans(el, cfg.mode || 'auto');
    if (tokens.length === 0) {
      recordExecution('safeTypeReveal', 1, false, true, 'empty text content', { fontPx: measuredFontPx });
      return tl;
    }
    tl.fromTo(
      tokens,
      { opacity: 0, y: y },
      { opacity: 1, y: 0, duration: dur, stagger: stag, ease: cfg.ease || 'power3.out' },
      t0,
    );
    recordExecution('safeTypeReveal', 1, true, degraded, warning, { fontPx: measuredFontPx, overflow: degraded });
    return tl;
  }

  // Geometry helper: segment vs axis-aligned box intersection check
  function segIntersectsBox(x1, y1, x2, y2, bx, by, bw, bh) {
    var minX = Math.min(x1, x2);
    var maxX = Math.max(x1, x2);
    var minY = Math.min(y1, y2);
    var maxY = Math.max(y1, y2);
    if (maxX < bx || minX > bx + bw || maxY < by || minY > by + bh) return false;
    return true;
  }

  // 2. calloutLeader (P0): Local-scope measured SVG elbow leader + non-overlapping rail callouts
  function calloutLeader(tl, opts, startAt) {
    var cfg = opts || {};
    var svgEls = resolveElements(cfg.svgSelector || 'svg');
    var svg = svgEls[0];
    var items = Array.isArray(cfg.items) ? cfg.items : [];
    if (!tl || !svg || !isSvgNode(svg) || items.length === 0) {
      recordExecution('calloutLeader', 0, false, true, 'missing svg root or items');
      return tl;
    }
    var vb = (svg.getAttribute('viewBox') || '0 0 960 540').trim().split(/[\s,]+/).map(Number);
    var vbW = vb.length === 4 && isFinite(vb[2]) ? vb[2] : 960;
    var vbH = vb.length === 4 && isFinite(vb[3]) ? vb[3] : 540;
    var rail = cfg.rail === 'left' ? 'left' : 'right';
    var railX = clampNum(cfg.railX, 40, vbW - 40, rail === 'right' ? Math.round(vbW * 0.68) : Math.round(vbW * 0.32));
    var startY = clampNum(cfg.startY, 24, vbH - 60, Math.round(vbH * 0.22));
    var endY = clampNum(cfg.endY, startY + 20, vbH - 24, Math.round(vbH * 0.82));
    var fontSize = clampNum(cfg.fontSize, 11, 28, 15);
    var lineColor = cfg.lineColor || '#182A34';
    var textColor = cfg.textColor || '#182A34';
    var subColor = cfg.subColor || '#4B5D67';
    var dotColor = cfg.dotColor || '#006B65';
    var dur = clampNum(cfg.duration, 0.1, 8, 0.7);
    var stag = clampNum(cfg.stagger, 0, 2, 0.22);
    var t0 = clampNum(startAt, 0, 300, 0);

    var resolved = [];
    items.forEach(function (item, idx) {
      if (!item || !item.label) return;
      var ax = item.anchorX;
      var ay = item.anchorY;
      if ((ax == null || ay == null) && item.target) {
        var tEl = resolveElements(item.target)[0];
        if (tEl && typeof tEl.getBBox === 'function') {
          try {
            var b = tEl.getBBox();
            ax = rail === 'right' ? b.x + b.width * 0.88 : b.x + b.width * 0.12;
            ay = b.y + b.height * 0.5;
          } catch (e) {}
        }
      }
      if (ax == null || ay == null) return;
      resolved.push({
        idx: idx,
        ax: Number(ax),
        ay: Number(ay),
        label: String(item.label),
        sublabel: item.sublabel ? String(item.sublabel) : '',
        dotColor: item.dotColor || dotColor,
      });
    });

    if (resolved.length === 0) {
      recordExecution('calloutLeader', 0, false, true, 'no callout anchors resolved');
      return tl;
    }

    // Sort deterministically by anchor Y to prevent leader crossings
    resolved.sort(function (a, b) {
      return a.ay - b.ay;
    });

    var minSlotHeight = Math.round(fontSize * 2.8);
    var availH = Math.max(0, endY - startY);
    var neededH = resolved.length > 1 ? (resolved.length - 1) * minSlotHeight : 0;
    var residualConflicts = 0;
    var warnings = [];
    if (neededH > availH) {
      residualConflicts += 1;
      warnings.push('rail_vertical_space_insufficient(' + neededH + '>' + availH + ')');
    }

    var stepY = resolved.length > 1 ? Math.max(minSlotHeight, availH / (resolved.length - 1)) : 0;
    var scope = nextScopeId('callout');
    var group = document.createElementNS(SVG_NS, 'g');
    group.setAttribute('id', scope);
    group.setAttribute('class', 'cvp-callout-group');
    svg.appendChild(group);

    var labelBoxes = [];
    var segments = [];
    var animatedCount = 0;

    resolved.forEach(function (it, i) {
      var slotY = resolved.length === 1 ? (startY + endY) * 0.5 : startY + i * Math.min(stepY, availH / Math.max(1, resolved.length - 1));
      var elbowX = rail === 'right' ? railX - 24 : railX + 24;
      var textX = rail === 'right' ? railX + 10 : railX - 10;
      var textAnchor = rail === 'right' ? 'start' : 'end';

      // Dot
      var dot = document.createElementNS(SVG_NS, 'circle');
      dot.setAttribute('cx', String(it.ax));
      dot.setAttribute('cy', String(it.ay));
      dot.setAttribute('r', '4');
      dot.setAttribute('fill', it.dotColor);
      group.appendChild(dot);

      // Clean 2-segment elbow leader path
      var path = document.createElementNS(SVG_NS, 'path');
      var d = 'M ' + it.ax.toFixed(1) + ' ' + it.ay.toFixed(1) + ' L ' + elbowX.toFixed(1) + ' ' + slotY.toFixed(1) + ' L ' + railX.toFixed(1) + ' ' + slotY.toFixed(1);
      path.setAttribute('d', d);
      path.setAttribute('fill', 'none');
      path.setAttribute('stroke', lineColor);
      path.setAttribute('stroke-width', '1.4');
      path.setAttribute('stroke-linecap', 'round');
      path.setAttribute('stroke-linejoin', 'round');
      group.appendChild(path);
      segments.push({ idx: i, x1: it.ax, y1: it.ay, x2: elbowX, y2: slotY, x3: railX, y3: slotY });

      // Label group
      var txtG = document.createElementNS(SVG_NS, 'g');
      var mainText = document.createElementNS(SVG_NS, 'text');
      mainText.setAttribute('x', String(textX));
      mainText.setAttribute('y', String(slotY + 4));
      mainText.setAttribute('text-anchor', textAnchor);
      mainText.setAttribute('fill', textColor);
      mainText.setAttribute('font-size', String(fontSize));
      mainText.setAttribute('font-weight', '600');
      mainText.textContent = it.label;
      txtG.appendChild(mainText);

      if (it.sublabel) {
        var subText = document.createElementNS(SVG_NS, 'text');
        subText.setAttribute('x', String(textX));
        subText.setAttribute('y', String(slotY + fontSize + 6));
        subText.setAttribute('text-anchor', textAnchor);
        subText.setAttribute('fill', subColor);
        subText.setAttribute('font-size', String(Math.max(11, fontSize - 3)));
        subText.textContent = it.sublabel;
        txtG.appendChild(subText);
      }
      group.appendChild(txtG);

      // Measure label bbox for honest conflict detection
      var lb = null;
      try {
        lb = txtG.getBBox();
        labelBoxes.push({ idx: i, x: lb.x, y: lb.y, w: lb.width, h: lb.height });
      } catch (e) {}

      // Animate dot -> leader path -> label deterministically
      var itemStart = t0 + i * stag;
      tl.fromTo(dot, { opacity: 0, scale: 0, transformOrigin: 'center center' }, { opacity: 1, scale: 1, duration: dur * 0.35, ease: 'back.out(2)' }, itemStart);
      var pathLen = 120;
      try {
        pathLen = path.getTotalLength() || 120;
      } catch (e) {}
      path.style.strokeDasharray = String(pathLen);
      tl.fromTo(path, { strokeDashoffset: pathLen, opacity: 0 }, { strokeDashoffset: 0, opacity: 1, duration: dur * 0.65, ease: 'power2.out' }, itemStart + 0.08);
      tl.fromTo(txtG, { opacity: 0, x: rail === 'right' ? 10 : -10 }, { opacity: 1, x: 0, duration: dur * 0.55, ease: 'power2.out' }, itemStart + dur * 0.38);
      animatedCount += 1;
    });

    // Honest post-layout conflict audit: check label-label overlap & leader-through-label intersection
    for (var a = 0; a < labelBoxes.length; a++) {
      for (var b = a + 1; b < labelBoxes.length; b++) {
        var ba = labelBoxes[a];
        var bb = labelBoxes[b];
        var overlap = ba.x < bb.x + bb.w && ba.x + ba.w > bb.x && ba.y < bb.y + bb.h && ba.y + ba.h > bb.y;
        if (overlap) {
          residualConflicts += 1;
          warnings.push('label_overlap(' + a + ',' + b + ')');
        }
      }
      for (var s = 0; s < segments.length; s++) {
        if (segments[s].idx === labelBoxes[a].idx) continue;
        var seg = segments[s];
        var box = labelBoxes[a];
        if (segIntersectsBox(seg.x1, seg.y1, seg.x2, seg.y2, box.x, box.y, box.w, box.h) || segIntersectsBox(seg.x2, seg.y2, seg.x3, seg.y3, box.x, box.y, box.w, box.h)) {
          residualConflicts += 1;
          warnings.push('leader_crosses_label(leader=' + seg.idx + ',label=' + a + ')');
        }
      }
    }

    var degraded = residualConflicts > 0;
    recordExecution('calloutLeader', animatedCount, animatedCount > 0, degraded, warnings.join('; '), {
      residualConflicts: residualConflicts,
      scopeId: scope,
    });
    return tl;
  }

  // 3. stagedExplode (P0): Assembled first -> hide internals until separation -> explode -> spotlight -> reassemble
  function stagedExplode(tl, opts, startAt) {
    var cfg = opts || {};
    var layers = Array.isArray(cfg.layers) ? cfg.layers : [];
    var housingEls = resolveElements(cfg.housingSelector);
    var internalEls = resolveElements(cfg.internalSelectors);
    if (!tl || (layers.length === 0 && housingEls.length === 0)) {
      recordExecution('stagedExplode', 0, false, true, 'missing layers or housingSelector');
      return tl;
    }
    var t0 = clampNum(startAt, 0, 300, 0);
    var hold = clampNum(cfg.assembledHold, 0, 10, 0.9);
    var expDur = clampNum(cfg.explodeDuration, 0.1, 10, 1.2);
    var ease = cfg.ease || 'power3.inOut';
    var matched = 0;

    // Step 1: Guarantee assembled housing is visible and internal parts are strictly hidden at t=0
    if (housingEls.length > 0) {
      tl.set(housingEls, { opacity: 1, visibility: 'visible' }, 0);
      matched += housingEls.length;
    }
    if (internalEls.length > 0) {
      tl.set(internalEls, { opacity: 0, visibility: 'hidden' }, 0);
      matched += internalEls.length;
    }

    // Step 2: Phased explode after assembledHold
    var explodeAt = t0 + hold;
    var internalSet = new Set(internalEls);
    var animatedLayers = [];
    layers.forEach(function (layer, idx) {
      if (!layer || !layer.selector) return;
      var els = resolveElements(layer.selector);
      if (els.length === 0) return;
      matched += els.length;
      var dx = clampNum(layer.dx, -600, 600, 0);
      var dy = clampNum(layer.dy, -600, 600, 0);
      var lDelay = clampNum(layer.delay, 0, 5, idx * 0.08);
      var isInternal = Boolean(layer.internal) || els.some(function (e) { return internalSet.has(e); });

      if (isInternal) {
        tl.set(els, { visibility: 'hidden', opacity: 0 }, 0);
        tl.fromTo(
          els,
          { x: 0, y: 0, opacity: 0, visibility: 'hidden' },
          { x: dx, y: dy, opacity: 1, visibility: 'visible', duration: expDur, ease: ease },
          explodeAt + Math.max(0.12, lDelay),
        );
      } else {
        tl.fromTo(
          els,
          { x: 0, y: 0 },
          { x: dx, y: dy, duration: expDur, ease: ease },
          explodeAt + lDelay,
        );
      }
      animatedLayers.push({ els: els, isInternal: isInternal, lDelay: lDelay });
    });

    // Step 3: Optional clean reassembly (internals hide cleanly as housing closes)
    if (cfg.reassembleAt != null) {
      var reAt = clampNum(cfg.reassembleAt, explodeAt + expDur * 0.5, 300, explodeAt + expDur + 1.5);
      var reDur = clampNum(cfg.reassembleDuration, 0.1, 10, 1.0);
      animatedLayers.forEach(function (item) {
        if (item.isInternal) {
          tl.to(item.els, { x: 0, y: 0, opacity: 0, duration: reDur * 0.65, ease: 'power2.in' }, reAt);
          tl.set(item.els, { visibility: 'hidden' }, reAt + reDur * 0.66);
        } else {
          tl.to(item.els, { x: 0, y: 0, duration: reDur, ease: ease }, reAt + 0.08);
        }
      });
    }

    recordExecution('stagedExplode', matched, animatedLayers.length > 0, animatedLayers.length === 0, animatedLayers.length === 0 ? 'no layer selectors matched' : '');
    return tl;
  }

  // 4. pathFlow (P1): Deterministic SVG path draw + optional traveling signal pulse
  function pathFlow(tl, selector, startAt, opts) {
    var cfg = opts || {};
    var els = resolveElements(selector);
    if (!tl || els.length === 0) {
      recordExecution('pathFlow', 0, false, true, 'no matching SVG path elements');
      return tl;
    }
    var dur = clampNum(cfg.duration, 0.05, 15, 1.2);
    var stag = clampNum(cfg.stagger, 0, 2, 0.15);
    var t0 = clampNum(startAt, 0, 300, 0);
    var reverse = cfg.direction === 'reverse';
    var pulse = Boolean(cfg.pulse);
    var pulseColor = cfg.pulseColor || '#006B65';
    var pulseRadius = clampNum(cfg.pulseRadius, 2, 16, 4);
    var drawn = 0;

    els.forEach(function (p, idx) {
      if (typeof p.getTotalLength !== 'function') return;
      var len = 0;
      try {
        len = p.getTotalLength();
      } catch (e) {
        len = 0;
      }
      if (!isFinite(len) || len <= 0) return;
      p.style.strokeDasharray = String(len);
      var itemStart = t0 + idx * stag;
      tl.fromTo(
        p,
        { strokeDashoffset: reverse ? -len : len },
        { strokeDashoffset: 0, duration: dur, ease: cfg.ease || 'power2.inOut' },
        itemStart,
      );

      if (pulse && typeof p.getPointAtLength === 'function' && p.parentNode) {
        var dot = document.createElementNS(SVG_NS, 'circle');
        dot.setAttribute('id', nextScopeId('flowdot'));
        dot.setAttribute('r', String(pulseRadius));
        dot.setAttribute('fill', pulseColor);
        dot.setAttribute('opacity', '0');
        p.parentNode.appendChild(dot);
        var state = { t: reverse ? 1 : 0 };
        var updatePos = function () {
          try {
            var pt = p.getPointAtLength(Math.max(0, Math.min(1, state.t)) * len);
            dot.setAttribute('cx', pt.x.toFixed(2));
            dot.setAttribute('cy', pt.y.toFixed(2));
          } catch (e) {}
        };
        updatePos();
        tl.fromTo(
          state,
          { t: reverse ? 1 : 0 },
          { t: reverse ? 0 : 1, duration: dur, ease: cfg.ease || 'power2.inOut', onUpdate: updatePos },
          itemStart,
        );
        tl.fromTo(dot, { opacity: 0 }, { opacity: 1, duration: Math.min(0.15, dur * 0.2) }, itemStart);
        tl.to(dot, { opacity: 0, duration: Math.min(0.18, dur * 0.25) }, itemStart + dur * 0.8);
      }
      drawn += 1;
    });

    recordExecution('pathFlow', drawn, drawn > 0, drawn === 0, drawn === 0 ? 'zero drawable paths' : '');
    return tl;
  }

  // 5. shapeMaskTransition (P1): Composable clip-path transition (up/down/left/right/circle/diagonal)
  function shapeMaskTransition(tl, outSelector, inSelector, startAt, opts) {
    var cfg = opts || {};
    var outEls = resolveElements(outSelector);
    var inEls = resolveElements(inSelector);
    if (!tl || (outEls.length === 0 && inEls.length === 0)) {
      recordExecution('shapeMaskTransition', 0, false, true, 'no matching out/in elements');
      return tl;
    }
    var shape = cfg.shape || 'left';
    var dur = clampNum(cfg.duration, 0.05, 10, 0.7);
    var t0 = clampNum(startAt, 0, 300, 0);
    var ease = cfg.ease || 'power3.inOut';
    var fromClip = 'inset(0% 0% 0% 100%)';
    var toClip = 'inset(0% 0% 0% 0%)';
    if (shape === 'right') {
      fromClip = 'inset(0% 100% 0% 0%)';
    } else if (shape === 'up') {
      fromClip = 'inset(100% 0% 0% 0%)';
    } else if (shape === 'down') {
      fromClip = 'inset(0% 0% 100% 0%)';
    } else if (shape === 'circle') {
      fromClip = 'circle(0% at 50% 50%)';
      toClip = 'circle(150% at 50% 50%)';
    } else if (shape === 'diagonal') {
      fromClip = 'polygon(0% 0%, 0% 0%, 0% 100%, 0% 100%)';
      toClip = 'polygon(0% 0%, 100% 0%, 100% 100%, 0% 100%)';
    }
    var sub = gsap.timeline();
    if (outEls.length > 0) {
      sub.to(outEls, { opacity: 0, duration: dur * 0.7, ease: ease }, dur * 0.15);
    }
    if (inEls.length > 0) {
      sub.fromTo(
        inEls,
        { clipPath: fromClip, autoAlpha: 1 },
        { clipPath: toClip, autoAlpha: 1, duration: dur, ease: ease, immediateRender: false },
        0,
      );
    }
    tl.add(sub, t0);
    recordExecution('shapeMaskTransition', outEls.length + inEls.length, true, false, '');
    return tl;
  }

  // 6. cameraFocus (P1): Measured target focus zoom/pan clamped within stage safe bounds
  function cameraFocus(tl, cameraSelector, targetSelector, startAt, opts) {
    var cfg = opts || {};
    var cam = resolveElements(cameraSelector)[0];
    var target = resolveElements(targetSelector)[0];
    if (!tl || !cam || !target) {
      recordExecution('cameraFocus', 0, false, true, 'camera or target element not found');
      return tl;
    }
    var scale = clampNum(cfg.scale, 1.0, 2.2, 1.22);
    var dur = clampNum(cfg.duration, 0.1, 15, 1.0);
    var holdDur = clampNum(cfg.holdDuration, 0, 15, 0);
    var retDur = clampNum(cfg.returnDuration, 0, 15, 0);
    var t0 = clampNum(startAt, 0, 300, 0);
    var ease = cfg.ease || 'power2.inOut';

    var camRect = cam.getBoundingClientRect();
    var tgtRect = target.getBoundingClientRect();
    var dx = 0;
    var dy = 0;
    if (camRect.width > 0 && camRect.height > 0 && tgtRect.width > 0 && tgtRect.height > 0) {
      var camCx = camRect.left + camRect.width * 0.5;
      var camCy = camRect.top + camRect.height * 0.5;
      var tgtCx = tgtRect.left + tgtRect.width * 0.5;
      var tgtCy = tgtRect.top + tgtRect.height * 0.5;
      var rawDx = (camCx - tgtCx) * scale;
      var rawDy = (camCy - tgtCy) * scale;
      // Clamp pan so scaled stage never exposes blank outside-canvas void
      var maxPanX = (camRect.width * (scale - 1)) * 0.48;
      var maxPanY = (camRect.height * (scale - 1)) * 0.48;
      dx = clampNum(rawDx, -maxPanX, maxPanX, 0);
      dy = clampNum(rawDy, -maxPanY, maxPanY, 0);
    }

    tl.to(cam, { scale: scale, x: dx, y: dy, duration: dur, ease: ease, transformOrigin: 'center center' }, t0);
    if (retDur > 0) {
      tl.to(cam, { scale: 1, x: 0, y: 0, duration: retDur, ease: ease }, t0 + dur + holdDur);
    }
    recordExecution('cameraFocus', 1, true, false, '', { scale: scale, dx: Math.round(dx), dy: Math.round(dy) });
    return tl;
  }

  window.CanvloomPrimitives = {
    version: PRIMITIVES_VERSION,
    meta: PRIMITIVE_META,
    splitTextReveal: splitTextReveal,
    maskReveal: maskReveal,
    drawSvgPath: drawSvgPath,
    countUp: countUp,
    cameraPush: cameraPush,
    explodeLayers: explodeLayers,
    lightSweep: lightSweep,
    staggerCards: staggerCards,
    heroParallax: heroParallax,
    glowPulse: glowPulse,
    barChartGrow: barChartGrow,
    wipeTransition: wipeTransition,
    safeTypeReveal: safeTypeReveal,
    calloutLeader: calloutLeader,
    stagedExplode: stagedExplode,
    pathFlow: pathFlow,
    shapeMaskTransition: shapeMaskTransition,
    cameraFocus: cameraFocus,
  };
})();
