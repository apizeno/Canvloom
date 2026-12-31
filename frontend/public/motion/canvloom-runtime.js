/* Canvloom Motion Trusted Runtime v5.0 (M1)
 * Runs inside an isolated sandbox="allow-scripts" (null-origin) iframe.
 * Provides:
 *  - Deterministic seeded PRNG (mulberry32)
 *  - Unified timeline registration & seek(t)
 *  - Font & image readiness barrier
 *  - Isolated frame capture via postMessage (zero allow-same-origin required)
 */
(function () {
  'use strict';

  function mulberry32(seed) {
    let a = (seed >>> 0) || 2026;
    return function () {
      a |= 0;
      a = (a + 0x6d2b79f5) | 0;
      let t = Math.imul(a ^ (a >>> 15), 1 | a);
      t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }

  let lastAssetStatus = { total: 0, loaded: 0, failed: [] };
  let lastViewportState = {
    mode: 'responsive_native',
    adapted: false,
    viewportWidth: 960,
    viewportHeight: 540,
    logicalDesignWidth: 960,
    logicalDesignHeight: 540,
    scaleX: 1,
    scaleY: 1,
    offsetX: 0,
    offsetY: 0,
    diagnostic: 'not_measured',
  };
  let savedViewportStyleSnapshot = null;
  let lockedLogicalCanvas = null;

  function restoreViewportStyles() {
    if (!savedViewportStyleSnapshot || !document.body || !document.documentElement) return;
    if (document.body.getAttribute('data-cv-viewport-adapted') === 'true') {
      document.documentElement.style.width = savedViewportStyleSnapshot.htmlWidth;
      document.documentElement.style.height = savedViewportStyleSnapshot.htmlHeight;
      document.documentElement.style.overflow = savedViewportStyleSnapshot.htmlOverflow;
      document.body.style.transform = savedViewportStyleSnapshot.bodyTransform;
      document.body.style.transformOrigin = savedViewportStyleSnapshot.bodyTransformOrigin;
      document.body.style.width = savedViewportStyleSnapshot.bodyWidth;
      document.body.style.height = savedViewportStyleSnapshot.bodyHeight;
      document.body.style.margin = savedViewportStyleSnapshot.bodyMargin;
      document.body.removeAttribute('data-cv-viewport-adapted');
    }
  }

  function isDecorativeOrAuxiliaryElement(el, cs) {
    if (!el || el.nodeType !== 1) return true;
    var role = String(el.getAttribute('data-cv-role') || '').toLowerCase();
    if (role === 'background' || role === 'decoration' || role === 'decorative' || role === 'mask' || role === 'overlay') {
      return true;
    }
    var hasManagedContent = Boolean(
      el.hasAttribute('data-cv-stage') ||
      el.hasAttribute('data-cv-scene') ||
      (el.querySelector && el.querySelector('[data-cv-scene], [data-cv-obj], [data-cv-three-canvas]'))
    );
    if (cs.pointerEvents === 'none' && !hasManagedContent) {
      return true;
    }
    var ident = (String(el.id || '') + ' ' + String(el.className || '')).toLowerCase();
    if (!hasManagedContent && /(?:^|[\s_-])(bg|background|glow|ambient|vignette|mask|wipe|transition|overlay|decor|particle|blur)(?:$|[\s_-])/.test(ident)) {
      return true;
    }
    return false;
  }

  function isReliableFixedStageCandidate(el, cs) {
    if (isDecorativeOrAuxiliaryElement(el, cs)) return false;
    // Never treat an element that already carries an author/animation CSS transform as a fixed logical canvas.
    if (cs.transform && cs.transform !== 'none') return false;
    var ident = (String(el.id || '') + ' ' + String(el.className || '')).toLowerCase();
    var isNamedStage =
      el.hasAttribute('data-cv-stage') ||
      /(?:^|[\s_-])(stage|canvas-root|motion-root)(?:$|[\s_-])/.test(ident);
    var hasSceneRoot =
      el.hasAttribute('data-cv-scene') ||
      Boolean(el.querySelector && el.querySelector('[data-cv-scene], [data-cv-obj]'));
    var clipsStage =
      cs.overflow === 'hidden' || cs.overflow === 'clip' ||
      (cs.overflowX === 'hidden' && cs.overflowY === 'hidden');
    return isNamedStage || (hasSceneRoot && clipsStage);
  }

  // Resolve and lock the document's logical design canvas ONCE (before timeline seeks animate elements).
  function resolveLogicalCanvasOnce(vw, vh) {
    if (lockedLogicalCanvas) return lockedLogicalCanvas;

    if (findStandaloneRootSvg()) {
      lockedLogicalCanvas = { kind: 'responsive', width: vw, height: vh, source: 'standalone_svg', diagnostic: 'ok_standalone_svg' };
      return lockedLogicalCanvas;
    }

    var bodyCs = getComputedStyle(document.body);
    // Never overwrite an author's own non-empty transform on <body>.
    if ((document.body.style.transform && document.body.style.transform !== 'none') || (bodyCs.transform && bodyCs.transform !== 'none')) {
      lockedLogicalCanvas = { kind: 'author_transform', width: vw, height: vh, source: 'author_body_transform', diagnostic: 'author_body_transform_preserved' };
      return lockedLogicalCanvas;
    }

    var explicitW = Number(document.documentElement.getAttribute('data-cv-design-width') || document.body.getAttribute('data-cv-design-width') || 0);
    var explicitH = Number(document.documentElement.getAttribute('data-cv-design-height') || document.body.getAttribute('data-cv-design-height') || 0);
    if (explicitW >= 240 && explicitH >= 240) {
      lockedLogicalCanvas = { kind: 'explicit', width: explicitW, height: explicitH, source: 'explicit_attr', diagnostic: 'explicit_design_canvas' };
      return lockedLogicalCanvas;
    }

    var ignored = { SCRIPT: 1, STYLE: 1, LINK: 1, TEMPLATE: 1, NOSCRIPT: 1 };
    var candidateW = 0;
    var candidateH = 0;
    var candidateSource = '';

    var bodyCssW = parseFloat(bodyCs.width) || 0;
    var bodyCssH = parseFloat(bodyCs.height) || 0;
    if (bodyCssW > vw * 1.04 || bodyCssH > vh * 1.04) {
      candidateW = Math.round(bodyCssW);
      candidateH = Math.round(bodyCssH);
      candidateSource = 'body_fixed_css';
    }

    // Legacy compatibility: inspect only reliable root stage wrappers (depth 1 & depth 2)
    // and ignore decorative glows, transition masks, and author-transformed elements.
    var scanQueue = [];
    var topChildren = Array.from(document.body.children || []);
    for (var ti = 0; ti < topChildren.length; ti++) {
      scanQueue.push(topChildren[ti]);
      var subChildren = Array.from((topChildren[ti] && topChildren[ti].children) || []);
      for (var si = 0; si < subChildren.length; si++) {
        scanQueue.push(subChildren[si]);
      }
    }
    for (var i = 0; i < scanQueue.length; i++) {
      var el = scanQueue[i];
      if (!el || el.nodeType !== 1) continue;
      if (ignored[(el.tagName || '').toUpperCase()]) continue;
      if (el.getAttribute('data-cv-editor-overlay') === 'true') continue;
      var elCs = getComputedStyle(el);
      if (elCs.display === 'none') continue;
      if (!isReliableFixedStageCandidate(el, elCs)) continue;
      var rect = el.getBoundingClientRect();
      var rw = Math.round(rect.width || 0);
      var rh = Math.round(rect.height || 0);
      if (rw > vw * 1.04 || rh > vh * 1.04) {
        var ew = Math.round(el.offsetWidth || rw);
        var eh = Math.round(el.offsetHeight || rh);
        if (ew * eh > candidateW * candidateH) {
          candidateW = ew;
          candidateH = eh;
          candidateSource = 'root_stage:' + (el.id || el.className || el.tagName.toLowerCase());
        }
      }
    }

    if (!(candidateW > vw * 1.04 || candidateH > vh * 1.04)) {
      lockedLogicalCanvas = { kind: 'responsive', width: vw, height: vh, source: 'responsive_native', diagnostic: 'ok_responsive' };
      return lockedLogicalCanvas;
    }

    var vpRatio = vw / vh;
    var candRatio = candidateH > 0 ? (candidateW / candidateH) : 0;
    var ratioDelta = vpRatio > 0 ? Math.abs(candRatio / vpRatio - 1) : 1;
    if (candidateW < 240 || candidateH < 240 || ratioDelta > 0.35) {
      lockedLogicalCanvas = {
        kind: 'ambiguous',
        width: candidateW,
        height: candidateH,
        source: candidateSource,
        diagnostic: 'ambiguous_canvas_overflow:' + candidateW + 'x' + candidateH + '_vs_' + vw + 'x' + vh + ' (' + candidateSource + ')',
      };
      return lockedLogicalCanvas;
    }

    lockedLogicalCanvas = { kind: 'fixed_stage', width: candidateW, height: candidateH, source: candidateSource, diagnostic: 'locked_fixed_stage' };
    return lockedLogicalCanvas;
  }

  // P0-29: Unified logical design canvas vs output viewport adapter.
  // Uses time-invariant locked logical dimensions, full html/body style restore,
  // author transform protection, and zero double-scaling on responsive works.
  function applyLogicalViewportAdaptation() {
    if (!document.body || !document.documentElement) {
      return lastViewportState;
    }
    var vw = Math.max(64, Math.round(window.innerWidth || document.documentElement.clientWidth || 960));
    var vh = Math.max(64, Math.round(window.innerHeight || document.documentElement.clientHeight || 540));

    restoreViewportStyles();
    var locked = resolveLogicalCanvasOnce(vw, vh);

    if (locked.kind === 'responsive' || locked.kind === 'author_transform') {
      lastViewportState = {
        mode: 'responsive_native',
        adapted: false,
        viewportWidth: vw,
        viewportHeight: vh,
        logicalDesignWidth: vw,
        logicalDesignHeight: vh,
        scaleX: 1,
        scaleY: 1,
        offsetX: 0,
        offsetY: 0,
        diagnostic: locked.diagnostic,
      };
      window.__canvloomViewportState = lastViewportState;
      return lastViewportState;
    }

    if (locked.kind === 'ambiguous') {
      lastViewportState = {
        mode: 'ambiguous_overflow',
        adapted: false,
        viewportWidth: vw,
        viewportHeight: vh,
        logicalDesignWidth: locked.width,
        logicalDesignHeight: locked.height,
        scaleX: 1,
        scaleY: 1,
        offsetX: 0,
        offsetY: 0,
        diagnostic: locked.diagnostic,
      };
      window.__canvloomViewportState = lastViewportState;
      return lastViewportState;
    }

    var scale = Math.min(vw / locked.width, vh / locked.height);
    if (Math.abs(scale - 1) <= 0.01 && vw >= locked.width * 0.99 && vh >= locked.height * 0.99) {
      lastViewportState = {
        mode: 'responsive_native',
        adapted: false,
        viewportWidth: vw,
        viewportHeight: vh,
        logicalDesignWidth: locked.width,
        logicalDesignHeight: locked.height,
        scaleX: 1,
        scaleY: 1,
        offsetX: 0,
        offsetY: 0,
        diagnostic: 'ok_native_1to1_' + locked.width + 'x' + locked.height,
      };
      window.__canvloomViewportState = lastViewportState;
      return lastViewportState;
    }

    var offsetX = Math.round(((vw - locked.width * scale) / 2) * 100) / 100;
    var offsetY = Math.round(((vh - locked.height * scale) / 2) * 100) / 100;

    if (!savedViewportStyleSnapshot) {
      savedViewportStyleSnapshot = {
        htmlWidth: document.documentElement.style.width || '',
        htmlHeight: document.documentElement.style.height || '',
        htmlOverflow: document.documentElement.style.overflow || '',
        bodyTransform: document.body.style.transform || '',
        bodyTransformOrigin: document.body.style.transformOrigin || '',
        bodyWidth: document.body.style.width || '',
        bodyHeight: document.body.style.height || '',
        bodyMargin: document.body.style.margin || '',
      };
    }

    document.documentElement.style.width = vw + 'px';
    document.documentElement.style.height = vh + 'px';
    document.documentElement.style.overflow = 'hidden';
    document.body.style.margin = '0';
    document.body.style.width = locked.width + 'px';
    document.body.style.height = locked.height + 'px';
    document.body.style.transformOrigin = '0 0';
    document.body.style.transform = 'translate(' + offsetX + 'px, ' + offsetY + 'px) scale(' + scale + ')';
    document.body.setAttribute('data-cv-viewport-adapted', 'true');

    lastViewportState = {
      mode: 'fixed_design_scaled',
      adapted: true,
      viewportWidth: vw,
      viewportHeight: vh,
      logicalDesignWidth: locked.width,
      logicalDesignHeight: locked.height,
      scaleX: Math.round(scale * 10000) / 10000,
      scaleY: Math.round(scale * 10000) / 10000,
      offsetX: offsetX,
      offsetY: offsetY,
      diagnostic: 'adapted_' + locked.source + '_' + locked.width + 'x' + locked.height + '_to_' + vw + 'x' + vh,
    };
    window.__canvloomViewportState = lastViewportState;
    return lastViewportState;
  }

  window.addEventListener('resize', function () {
    try { applyLogicalViewportAdaptation(); } catch (_e) {}
  });
  window.addEventListener('DOMContentLoaded', function () {
    try { applyLogicalViewportAdaptation(); } catch (_e) {}
  });
  window.addEventListener('load', function () {
    try { applyLogicalViewportAdaptation(); } catch (_e) {}
  });

  function inspectImageAssetsStatus() {
    const imgs = Array.from(document.querySelectorAll('img'));
    const failed = [];
    let loaded = 0;
    for (let i = 0; i < imgs.length; i++) {
      const img = imgs[i];
      const objId = String(img.getAttribute('data-cv-obj') || img.id || ('img-' + i));
      const assetId = String(img.getAttribute('data-cv-asset-id') || '');
      const src = String(img.getAttribute('src') || '');
      if (img.complete && img.naturalWidth > 0 && img.naturalHeight > 0) {
        loaded++;
      } else {
        failed.push({
          objectId: objId,
          assetId: assetId,
          reason: !src ? 'empty_src' : (!img.complete ? 'load_timeout' : 'decode_or_broken_image'),
        });
      }
    }
    lastAssetStatus = { total: imgs.length, loaded: loaded, failed: failed };
    return lastAssetStatus;
  }

  function waitReady() {
    const fontsReady =
      document.fonts && document.fonts.ready
        ? document.fonts.ready.catch(function () {})
        : Promise.resolve();
    const imgs = Array.from(document.querySelectorAll('img'));
    const imgPromises = imgs.map(function (img) {
      if (img.complete && img.naturalWidth > 0) {
        if (typeof img.decode === 'function') {
          return img.decode().catch(function () {});
        }
        return Promise.resolve();
      }
      if (img.complete && img.naturalWidth === 0) {
        return Promise.resolve();
      }
      return new Promise(function (resolve) {
        let settled = false;
        const done = function () {
          if (settled) return;
          settled = true;
          resolve();
        };
        img.addEventListener('load', function () {
          if (typeof img.decode === 'function') {
            img.decode().catch(function () {}).then(done);
          } else {
            done();
          }
        }, { once: true });
        img.addEventListener('error', done, { once: true });
        setTimeout(done, 4000);
      });
    });
    var threePending = Array.isArray(window.__canvloomThreePendingPromises)
      ? window.__canvloomThreePendingPromises.slice()
      : [];
    var threeReady = threePending.length > 0
      ? Promise.race([
          Promise.all(threePending).catch(function () {}),
          new Promise(function (resolve) { setTimeout(resolve, 6000); }),
        ])
      : Promise.resolve();
    return Promise.all([fontsReady, threeReady].concat(imgPromises)).then(function () {
      try { applyLogicalViewportAdaptation(); } catch (_e) {}
      return inspectImageAssetsStatus();
    });
  }

  function twoFrames() {
    return new Promise(function (resolve) {
      // Chromium may throttle requestAnimationFrame for a zero-visibility or
      // offscreen sandbox used by export. Keep the normal two-frame barrier,
      // but use a bounded wall-clock fallback so frame capture cannot hang.
      let settled = false;
      const finish = function () {
        if (settled) return;
        settled = true;
        resolve();
      };
      const fallback = setTimeout(finish, 120);
      requestAnimationFrame(function () {
        requestAnimationFrame(function () {
          clearTimeout(fallback);
          finish();
        });
      });
    });
  }

  function findStandaloneRootSvg() {
    const body = document.body;
    if (!body) return null;
    const ignored = { SCRIPT: 1, STYLE: 1, LINK: 1, TEMPLATE: 1, NOSCRIPT: 1 };
    const meaningful = Array.from(body.children || []).filter(function (el) {
      if (el.getAttribute && el.getAttribute('data-cv-editor-overlay') === 'true') return false;
      return !ignored[(el.tagName || '').toUpperCase()];
    });
    if (meaningful.length !== 1) return null;
    const only = meaningful[0];
    if ((only.tagName || '').toUpperCase() !== 'SVG') return null;
    if (only.querySelector('canvas')) return null;
    return only;
  }

  function inlineCanvasBitmaps(origRoot, cloneRoot) {
    const origCanvases = Array.from(origRoot.querySelectorAll('canvas'));
    const cloneCanvases = Array.from(cloneRoot.querySelectorAll('canvas'));
    const count = Math.min(origCanvases.length, cloneCanvases.length);
    for (let i = 0; i < count; i++) {
      const orig = origCanvases[i];
      const cloned = cloneCanvases[i];
      if (!orig.width || !orig.height || !cloned.parentNode) continue;
      try {
        const dataUrl = orig.toDataURL('image/png');
        const img = document.createElementNS('http://www.w3.org/1999/xhtml', 'img');
        for (let a = 0; a < cloned.attributes.length; a++) {
          const attr = cloned.attributes[a];
          if (attr.name !== 'width' && attr.name !== 'height') {
            img.setAttribute(attr.name, attr.value);
          }
        }
        const computed = getComputedStyle(orig);
        if (!img.style.width && computed.width) img.style.width = computed.width;
        if (!img.style.height && computed.height) img.style.height = computed.height;
        if (!img.style.display && computed.display) img.style.display = computed.display;
        img.setAttribute('src', dataUrl);
        cloned.parentNode.replaceChild(img, cloned);
      } catch (e) {}
    }
  }

  const ALLOWED_XMLNS_URIS = {
    'http://www.w3.org/2000/svg': true,
    'http://www.w3.org/1999/xhtml': true,
    'http://www.w3.org/1999/xlink': true,
  };

  function sanitizeSerializedSvgXml(xml) {
    if (!xml || typeof xml !== 'string') return xml;
    // Narrow whitelist-only repair for LLM-hallucinated Markdown auto-link namespaces
    // (exact pattern: xmlns="[http://www.w3.org/2000/svg](http://www.w3.org/2000/svg)").
    // Never performs generic string replacement; normal SVG attributes are untouched byte-for-byte.
    return xml.replace(
      /xmlns(:\w+)?="\[(https?:\/\/[^\]]+)\]\((https?:\/\/[^)]+)\)"/g,
      function (fullMatch, prefix, label, uri) {
        if (label === uri && ALLOWED_XMLNS_URIS[uri]) {
          return 'xmlns' + (prefix || '') + '="' + uri + '"';
        }
        return fullMatch;
      }
    );
  }

  function diagnoseSvgXmlError(svg) {
    try {
      const doc = new DOMParser().parseFromString(svg, 'image/svg+xml');
      const errNode = doc && doc.querySelector ? doc.querySelector('parsererror') : null;
      if (errNode && errNode.textContent) {
        return errNode.textContent.replace(/\s+/g, ' ').trim().slice(0, 320);
      }
    } catch (_e) {}
    return 'unknown_svg_rasterize_error';
  }

  function captureSnapshot(width, height, quality) {
    return new Promise(function (resolve, reject) {
      try {
        try { applyLogicalViewportAdaptation(); } catch (_e) {}
        const w = Math.max(64, Math.min(1920, width || window.innerWidth || 960));
        const h = Math.max(64, Math.min(1920, height || window.innerHeight || 540));
        const rootSvg = findStandaloneRootSvg();
        let svg;
        let captureMode = 'foreignObject';
        if (rootSvg) {
          captureMode = 'standalone_svg';
          // Standalone root SVG scenes can be serialized directly while
          // preserving local CSS rules.
          const clone = rootSvg.cloneNode(true);
          clone.setAttribute('xmlns', 'http://www.w3.org/2000/svg');
          clone.setAttribute('width', String(w));
          clone.setAttribute('height', String(h));
          const styles = Array.from(document.querySelectorAll('style'))
            .map(function (style) { return style.textContent || ''; })
            .join('\n');
          if (styles) {
            const styleNode = document.createElementNS('http://www.w3.org/2000/svg', 'style');
            styleNode.textContent = styles;
            clone.insertBefore(styleNode, clone.firstChild);
          }
          svg = sanitizeSerializedSvgXml(new XMLSerializer().serializeToString(clone));
        } else {
          // Full-document capture for HTML/CSS, hybrid HTML+SVG, Canvas 2D, and
          // image scenes. Inline canvas bitmaps and encode as a data: SVG URI
          // (never blob:null) so the canvas stays untainted inside an opaque
          // sandbox="allow-scripts" iframe.
          const clone = document.documentElement.cloneNode(true);
          const scripts = clone.querySelectorAll('script');
          scripts.forEach(function (s) { s.remove(); });
          const overlays = clone.querySelectorAll('[data-cv-editor-overlay="true"]');
          overlays.forEach(function (ov) { ov.remove(); });
          inlineCanvasBitmaps(document.documentElement, clone);
          clone.setAttribute('xmlns', 'http://www.w3.org/1999/xhtml');
          const serialized = sanitizeSerializedSvgXml(new XMLSerializer().serializeToString(clone));
          svg = '<svg xmlns="http://www.w3.org/2000/svg" width="' + w +
            '" height="' + h + '"><foreignObject width="100%" height="100%">' +
            serialized + '</foreignObject></svg>';
        }
        const svgUrl = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg);
        const img = new Image();
        img.onload = function () {
          try {
            const canvas = document.createElement('canvas');
            canvas.width = w;
            canvas.height = h;
            const ctx = canvas.getContext('2d');
            if (!ctx) {
              reject(new Error('Canvas 2D unavailable'));
              return;
            }
            ctx.fillStyle = getComputedStyle(document.body).backgroundColor || '#000000';
            ctx.fillRect(0, 0, w, h);
            ctx.drawImage(img, 0, 0, w, h);
            resolve(canvas.toDataURL('image/jpeg', quality || 0.88));
          } catch (err) {
            reject(err);
          }
        };
        img.onerror = function () {
          const detail = diagnoseSvgXmlError(svg);
          reject(new Error(
            'SVG snapshot render failed [stage=svg_snapshot_rasterize, mode=' + captureMode +
            ', svgLength=' + svg.length + ', parserError=' + detail + ']'
          ));
        };
        img.src = svgUrl;
      } catch (err) {
        reject(err);
      }
    });
  }

  function registerTimeline(tl, durationSec) {
    const DURATION = Math.max(1, Number(durationSec) || tl.duration() || 8);
    if (tl.duration() < DURATION) {
      tl.to({}, { duration: DURATION - tl.duration() });
    }
    let playing = true;
    let disposed = false;
    let rafId = 0;
    let lastTs = performance.now();
    let currentTime = 0;

    function renderAt(t) {
      if (disposed) return;
      currentTime = Math.max(0, Math.min(DURATION, Number(t) || 0));
      tl.time(currentTime, false);
    }

    function tick(now) {
      if (disposed) return;
      const dt = Math.min(0.1, (now - lastTs) / 1000);
      lastTs = now;
      if (playing) {
        currentTime += dt;
        if (currentTime >= DURATION) currentTime = 0;
        tl.time(currentTime, false);
        try {
          window.parent.postMessage(
            { type: 'canvloom-time', timeSec: currentTime, durationSec: DURATION, playing: true },
            '*',
          );
        } catch (e) {}
      }
      if (!disposed) {
        rafId = requestAnimationFrame(tick);
      }
    }

    window.__canvloomMotion = {
      fps: 60,
      durationSec: DURATION,
      ready: waitReady,
      seek: function (t) {
        playing = false;
        renderAt(t);
      },
      play: function () {
        if (disposed) return;
        playing = true;
        lastTs = performance.now();
      },
      pause: function () {
        playing = false;
      },
      getState: function () {
        return {
          playing: playing,
          timeSec: currentTime,
          durationSec: DURATION,
        };
      },
      dispose: function () {
        disposed = true;
        playing = false;
        if (rafId) {
          cancelAnimationFrame(rafId);
          rafId = 0;
        }
        if (tl && typeof tl.kill === 'function') tl.kill();
        if (window.gsap && window.gsap.ticker && typeof window.gsap.ticker.sleep === 'function') {
          window.gsap.ticker.sleep();
        }
      },
    };

    renderAt(0);
    rafId = requestAnimationFrame(tick);
    return window.__canvloomMotion;
  }

  function getPrimitivesEvidence() {
    var executed = Array.isArray(window.__canvloomPrimitivesExecuted)
      ? window.__canvloomPrimitivesExecuted.slice(0, 64)
      : [];
    var warnings = Array.isArray(window.__canvloomRuntimeWarnings)
      ? window.__canvloomRuntimeWarnings.slice(0, 32)
      : [];
    return { executed: executed, warnings: warnings };
  }

  window.CanvloomMotion = {
    version: '5.0-m1',
    createRng: mulberry32,
    ready: waitReady,
    registerTimeline: registerTimeline,
    getPrimitivesEvidence: getPrimitivesEvidence,
  };

  function findBoundElementById(objectId) {
    if (!objectId) return null;
    const nodes = document.querySelectorAll('[data-cv-obj]');
    for (let i = 0; i < nodes.length; i++) {
      if (nodes[i].getAttribute('data-cv-obj') === objectId) {
        return nodes[i];
      }
    }
    return null;
  }

  function applyEditorHighlight(objectId) {
    const existing = document.querySelectorAll('[data-cv-editor-overlay="true"]');
    existing.forEach(function (n) { n.remove(); });
    if (!objectId || !document.body) return false;
    const target = findBoundElementById(String(objectId));
    if (!target) return false;
    const rect = target.getBoundingClientRect();
    if (!rect || (rect.width <= 0 && rect.height <= 0)) return false;
    const box = document.createElement('div');
    box.setAttribute('data-cv-editor-overlay', 'true');
    box.style.position = 'fixed';
    box.style.left = Math.round(rect.left) + 'px';
    box.style.top = Math.round(rect.top) + 'px';
    box.style.width = Math.max(4, Math.round(rect.width)) + 'px';
    box.style.height = Math.max(4, Math.round(rect.height)) + 'px';
    box.style.border = '2px solid #f59e0b';
    box.style.borderRadius = '4px';
    box.style.boxShadow = '0 0 0 1px rgba(0,0,0,0.45)';
    box.style.pointerEvents = 'none';
    box.style.zIndex = '2147483647';
    document.body.appendChild(box);
    return true;
  }

  function computeEffectiveVisibility(el) {
    let cur = el;
    let effectiveOpacity = 1;
    let hiddenByAncestor = false;
    let hasClipOrMask = false;
    let isSelf = true;
    while (cur && cur.nodeType === 1) {
      const cs = getComputedStyle(cur);
      const op = parseFloat(cs.opacity);
      if (!isNaN(op)) {
        effectiveOpacity *= Math.max(0, Math.min(1, op));
      }
      const hiddenHere =
        cs.display === 'none' ||
        cs.visibility === 'hidden' ||
        cs.visibility === 'collapse' ||
        effectiveOpacity <= 0.01;
      if (!isSelf && hiddenHere) {
        hiddenByAncestor = true;
      }
      if (
        (cs.clipPath && cs.clipPath !== 'none') ||
        (cs.mask && cs.mask !== 'none') ||
        (cs.webkitMask && cs.webkitMask !== 'none')
      ) {
        hasClipOrMask = true;
      }
      if (cs.display === 'none') {
        effectiveOpacity = 0;
        break;
      }
      isSelf = false;
      cur = cur.parentElement;
    }
    const selfCs = getComputedStyle(el);
    const visible =
      !hiddenByAncestor &&
      selfCs.display !== 'none' &&
      selfCs.visibility !== 'hidden' &&
      selfCs.visibility !== 'collapse' &&
      effectiveOpacity > 0.01;
    return {
      visible: visible,
      effectiveOpacity: Math.round(effectiveOpacity * 1000) / 1000,
      hiddenByAncestor: hiddenByAncestor,
      hasClipOrMask: hasClipOrMask,
    };
  }

  function isElementRotated(el) {
    try {
      const cs = getComputedStyle(el);
      const tf = cs.transform || '';
      if (tf && tf !== 'none') {
        const m = tf.match(/matrix\(([^)]+)\)/);
        if (m) {
          const parts = m[1].split(',').map(function (v) { return parseFloat(v.trim()); });
          if (parts.length >= 4 && (Math.abs(parts[1]) > 0.01 || Math.abs(parts[2]) > 0.01)) {
            return true;
          }
        }
      }
      const svgTf = el.getAttribute && el.getAttribute('transform');
      if (svgTf && /rotate\s*\(/i.test(svgTf)) return true;
    } catch (e) {}
    return false;
  }

  function measureTextAndAncestorClip(el, rect, isSvg, vw, vh) {
    var scrollW = 0;
    var clientW = 0;
    var scrollH = 0;
    var clientH = 0;
    var textOverflowClipped = false;
    var ancestorClipped = false;
    var isDecorativeLayer = false;

    try {
      var targetTextEl = el;
      if (!isSvg && el.querySelector) {
        var slot = el.querySelector('[data-cv-text]');
        if (slot && (!slot.closest('[data-cv-obj]') || slot.closest('[data-cv-obj]') === el)) {
          targetTextEl = slot;
        }
      }

      var contentLeft = rect.left;
      var contentTop = rect.top;
      var contentRight = rect.right;
      var contentBottom = rect.bottom;

      if (!isSvg && targetTextEl) {
        scrollW = Math.round(targetTextEl.scrollWidth || 0);
        clientW = Math.round(targetTextEl.clientWidth || 0);
        scrollH = Math.round(targetTextEl.scrollHeight || 0);
        clientH = Math.round(targetTextEl.clientHeight || 0);
        var elCs = getComputedStyle(el);
        var tcs = getComputedStyle(targetTextEl);
        var hasClipPathSelf =
          (elCs.clipPath && elCs.clipPath !== 'none') ||
          (elCs.webkitClipPath && elCs.webkitClipPath !== 'none') ||
          (tcs.clipPath && tcs.clipPath !== 'none') ||
          (tcs.webkitClipPath && tcs.webkitClipPath !== 'none');
        var clipsSelf =
          hasClipPathSelf ||
          elCs.overflow === 'hidden' || elCs.overflow === 'clip' ||
          elCs.overflowX === 'hidden' || elCs.overflowX === 'clip' ||
          elCs.overflowY === 'hidden' || elCs.overflowY === 'clip' ||
          tcs.overflow === 'hidden' || tcs.overflow === 'clip' ||
          tcs.overflowX === 'hidden' || tcs.overflowX === 'clip' ||
          tcs.overflowY === 'hidden' || tcs.overflowY === 'clip';
        if (clientW > 0 && scrollW > clientW + 4) {
          textOverflowClipped = true;
        }
        if (clipsSelf && clientH > 0 && scrollH > clientH + 6) {
          textOverflowClipped = true;
        }
        // Also measure real Range text glyph bounds vs element box & ancestors
        if ((targetTextEl.textContent || '').trim().length > 0 && document.createRange) {
          var rng = document.createRange();
          rng.selectNodeContents(targetTextEl);
          var tRect = rng.getBoundingClientRect();
          if (tRect && tRect.width > 0 && tRect.height > 0) {
            contentLeft = Math.min(contentLeft, tRect.left);
            contentTop = Math.min(contentTop, tRect.top);
            contentRight = Math.max(contentRight, tRect.right);
            contentBottom = Math.max(contentBottom, tRect.bottom);
            if (clipsSelf && (tRect.right > rect.right + 4 || tRect.left < rect.left - 4 || tRect.bottom > rect.bottom + 6 || tRect.top < rect.top - 6)) {
              textOverflowClipped = true;
            }
          }
        }
      } else if (isSvg && el.tagName && String(el.tagName).toLowerCase() === 'text') {
        var hostSvg = el.closest ? el.closest('svg') : null;
        if (hostSvg) {
          var sRect = hostSvg.getBoundingClientRect();
          if (sRect.width > 0 && sRect.height > 0 && (rect.right > sRect.right + 2 || rect.left < sRect.left - 2 || rect.bottom > sRect.bottom + 2 || rect.top < sRect.top - 2)) {
            textOverflowClipped = true;
          }
        }
      }

      // Walk ancestors checking overflow:hidden / clip / clip-path containers
      var cur = el.parentElement;
      while (cur && cur.nodeType === 1 && cur !== document.documentElement) {
        var cs = getComputedStyle(cur);
        var hasAncClipPath = (cs.clipPath && cs.clipPath !== 'none') || (cs.webkitClipPath && cs.webkitClipPath !== 'none');
        var hidesX = hasAncClipPath || cs.overflow === 'hidden' || cs.overflow === 'clip' || cs.overflowX === 'hidden' || cs.overflowX === 'clip';
        var hidesY = hasAncClipPath || cs.overflow === 'hidden' || cs.overflow === 'clip' || cs.overflowY === 'hidden' || cs.overflowY === 'clip';
        if (hidesX || hidesY) {
          var ar = cur.getBoundingClientRect();
          if (ar.width > 0 && ar.height > 0) {
            if (hidesX && (contentRight > ar.right + 4 || contentLeft < ar.left - 4)) {
              ancestorClipped = true;
            }
            if (hidesY && (contentBottom > ar.bottom + 4 || contentTop < ar.top - 4)) {
              ancestorClipped = true;
            }
          }
        }
        cur = cur.parentElement;
      }

      // Detect weak decorative / noise-filter / full-canvas background overlay layers
      var areaRatio = (rect.width * rect.height) / Math.max(1, vw * vh);
      var hasText = (el.textContent || '').trim().length > 0;
      var roleAttr = String(el.getAttribute('data-cv-role') || '').toLowerCase();
      var objIdLow = String(el.getAttribute('data-cv-obj') || '').toLowerCase();
      var hasNoiseFilter = isSvg && el.querySelector && !!el.querySelector('feTurbulence');
      if (roleAttr === 'background' || hasNoiseFilter || (areaRatio >= 0.85 && !hasText) || (objIdLow.indexOf('paper-bg') >= 0 && !hasText)) {
        isDecorativeLayer = true;
      }
    } catch (e) {}

    return {
      scrollWidth: scrollW,
      clientWidth: clientW,
      scrollHeight: scrollH,
      clientHeight: clientH,
      textOverflowClipped: textOverflowClipped,
      ancestorClipped: ancestorClipped,
      isDecorativeLayer: isDecorativeLayer,
    };
  }

  function inspectBoundObjects(maxObjects) {
    try { applyLogicalViewportAdaptation(); } catch (_e) {}
    const cap = Math.max(1, Math.min(64, Number(maxObjects) || 64));
    const vw = Math.max(1, window.innerWidth || document.documentElement.clientWidth || 960);
    const vh = Math.max(1, window.innerHeight || document.documentElement.clientHeight || 540);
    const nodes = Array.from(document.querySelectorAll('[data-cv-obj]'));
    const truncated = nodes.length > cap;
    const out = [];
    for (let i = 0; i < Math.min(nodes.length, cap); i++) {
      const el = nodes[i];
      if (el.getAttribute('data-cv-editor-overlay') === 'true') continue;
      const objId = String(el.getAttribute('data-cv-obj') || '').trim().slice(0, 64);
      if (!objId) continue;
      const sceneHost = el.closest ? el.closest('[data-cv-scene]') : null;
      const sceneId = sceneHost ? String(sceneHost.getAttribute('data-cv-scene') || '').trim().slice(0, 64) : '';
      let parentObjId = '';
      if (el.parentElement && el.parentElement.closest) {
        const pObj = el.parentElement.closest('[data-cv-obj]');
        if (pObj) parentObjId = String(pObj.getAttribute('data-cv-obj') || '').trim().slice(0, 64);
      }
      const rect = el.getBoundingClientRect();
      const vis = computeEffectiveVisibility(el);
      const isSvg = typeof SVGElement !== 'undefined' && el instanceof SVGElement;
      const layoutMetrics = measureTextAndAncestorClip(el, rect, isSvg, vw, vh);
      const clippedEdges = [];
      if (rect.width > 0 && rect.height > 0) {
        if (rect.left < -2) clippedEdges.push('left');
        if (rect.top < -2) clippedEdges.push('top');
        if (rect.right > vw + 2) clippedEdges.push('right');
        if (rect.bottom > vh + 2) clippedEdges.push('bottom');
      }
      const rawText = (el.textContent || '').replace(/\s+/g, ' ').trim();
      out.push({
        objectId: objId,
        sceneId: sceneId,
        role: String(el.getAttribute('data-cv-role') || '').trim().slice(0, 32),
        tag: String(el.tagName || '').toLowerCase(),
        isSvg: isSvg,
        existsAtRuntime: true,
        visible: vis.visible && rect.width > 0 && rect.height > 0,
        effectiveOpacity: vis.effectiveOpacity,
        hiddenByAncestor: vis.hiddenByAncestor,
        clipped: clippedEdges.length > 0,
        clippedEdges: clippedEdges,
        rotated: isElementRotated(el),
        hasClipOrMask: vis.hasClipOrMask,
        parentObjectId: parentObjId,
        text: rawText.slice(0, 160),
        scrollWidth: layoutMetrics.scrollWidth,
        clientWidth: layoutMetrics.clientWidth,
        scrollHeight: layoutMetrics.scrollHeight,
        clientHeight: layoutMetrics.clientHeight,
        textOverflowClipped: layoutMetrics.textOverflowClipped,
        ancestorClipped: layoutMetrics.ancestorClipped,
        isDecorativeLayer: layoutMetrics.isDecorativeLayer,
        bbox: {
          x: Math.round((rect.left / vw) * 10000) / 10000,
          y: Math.round((rect.top / vh) * 10000) / 10000,
          width: Math.round((rect.width / vw) * 10000) / 10000,
          height: Math.round((rect.height / vh) * 10000) / 10000,
          px: Math.round(rect.left * 10) / 10,
          py: Math.round(rect.top * 10) / 10,
          pw: Math.round(rect.width * 10) / 10,
          ph: Math.round(rect.height * 10) / 10,
        },
      });
    }
    // Also collect visible unregistered scene-level text landmarks (e.g. #s01-kicker, #s01-subnote)
    // so local patch collision protection guards unlabeled sibling typography too.
    const landmarks = [];
    const seenLandmarkNodes = [];
    try {
      const lmCandidates = document.querySelectorAll('h1,h2,h3,h4,h5,h6,p,label,figcaption,[id]');
      for (let j = 0; j < lmCandidates.length && landmarks.length < 24; j++) {
        const lm = lmCandidates[j];
        if (!lm || lm.nodeType !== 1) continue;
        if (lm.getAttribute('data-cv-editor-overlay') === 'true') continue;
        if (lm.hasAttribute('data-cv-obj') || lm.hasAttribute('data-cv-scene')) continue;
        if (lm.closest && lm.closest('[data-cv-obj]')) continue;
        if (lm.querySelector && lm.querySelector('[data-cv-obj]')) continue;
        const lmText = (lm.textContent || '').replace(/\s+/g, ' ').trim();
        if (!lmText || lmText.length > 140) continue;
        if (lm.querySelector && lm.querySelector('h1,h2,h3,h4,h5,h6,p,div')) continue;
        const lmVis = computeEffectiveVisibility(lm);
        if (!lmVis.visible) continue;
        const lmRect = lm.getBoundingClientRect();
        if (!lmRect || lmRect.width < 4 || lmRect.height < 4) continue;
        if ((lmRect.width * lmRect.height) / Math.max(1, vw * vh) >= 0.5) continue;
        let dupParent = false;
        for (let k = 0; k < seenLandmarkNodes.length; k++) {
          if (seenLandmarkNodes[k].contains(lm) || lm.contains(seenLandmarkNodes[k])) {
            dupParent = true;
            break;
          }
        }
        if (dupParent) continue;
        seenLandmarkNodes.push(lm);
        const lmSceneHost = lm.closest ? lm.closest('[data-cv-scene]') : null;
        const lmSceneId = lmSceneHost ? String(lmSceneHost.getAttribute('data-cv-scene') || '').trim().slice(0, 64) : '';
        const lmId = lm.id ? '#' + String(lm.id).slice(0, 48) : String(lm.tagName || 'el').toLowerCase() + ':' + j;
        landmarks.push({
          id: lmId,
          sceneId: lmSceneId,
          text: lmText.slice(0, 80),
          visible: true,
          effectiveOpacity: lmVis.effectiveOpacity,
          bbox: {
            x: Math.round((lmRect.left / vw) * 10000) / 10000,
            y: Math.round((lmRect.top / vh) * 10000) / 10000,
            width: Math.round((lmRect.width / vw) * 10000) / 10000,
            height: Math.round((lmRect.height / vh) * 10000) / 10000,
            px: Math.round(lmRect.left * 10) / 10,
            py: Math.round(lmRect.top * 10) / 10,
            pw: Math.round(lmRect.width * 10) / 10,
            ph: Math.round(lmRect.height * 10) / 10,
          },
        });
      }
    } catch (e) {}

    return { viewportWidth: vw, viewportHeight: vh, objects: out, unregisteredLandmarks: landmarks, truncatedObjects: truncated };
  }

  function getThreeRuntimeStatus() {
    var isThreeDoc = Boolean(
      window.__canvloomThreeStatus ||
      document.querySelector('[data-cv-three-part], [data-cv-three-canvas], script[data-canvloom-trusted*="three"], script[src*="/motion/vendor/three/"], script[src*="canvloom-three-bridge"]')
    );
    if (!isThreeDoc) {
      return { isThreePiece: false, available: true, reason: 'not_three_piece', partIds: [] };
    }
    if (typeof window.THREE === 'undefined') {
      return { isThreePiece: true, available: false, reason: 'three_library_missing', error: 'window.THREE is not loaded', partIds: [] };
    }
    var st = window.__canvloomThreeStatus;
    if (!st || typeof st !== 'object') {
      return { isThreePiece: true, available: false, reason: 'three_stage_not_initialized', error: 'CanvloomThree stage was not initialized', partIds: [] };
    }
    if (!st.available || st.contextLost || st.disposed) {
      return {
        isThreePiece: true,
        available: false,
        reason: st.reason || (st.contextLost ? 'webgl_context_lost' : 'three_unavailable'),
        error: st.error || 'Three.js runtime unavailable',
        contextLost: Boolean(st.contextLost),
        disposed: Boolean(st.disposed),
        partIds: Array.isArray(st.partIds) ? st.partIds : [],
        duplicatePartIds: Array.isArray(st.duplicatePartIds) ? st.duplicatePartIds : [],
        aliasPartIds: Array.isArray(st.aliasPartIds) ? st.aliasPartIds : [],
        detachedPartIds: Array.isArray(st.detachedPartIds) ? st.detachedPartIds : [],
        invalidPartRegistrations: Array.isArray(st.invalidPartRegistrations) ? st.invalidPartRegistrations : [],
      };
    }
    var parts = Array.isArray(st.partIds) ? st.partIds : [];
    var dups = Array.isArray(st.duplicatePartIds) ? st.duplicatePartIds : [];
    var aliases = Array.isArray(st.aliasPartIds) ? st.aliasPartIds : [];
    var detached = Array.isArray(st.detachedPartIds) ? st.detachedPartIds : [];
    var invalidRegs = Array.isArray(st.invalidPartRegistrations) ? st.invalidPartRegistrations : [];
    if (dups.length > 0 || aliases.length > 0 || detached.length > 0 || invalidRegs.length > 0) {
      return {
        isThreePiece: true,
        available: false,
        reason: st.reason || (dups.length > 0 ? 'duplicate_three_part_id' : aliases.length > 0 ? 'aliased_three_object' : detached.length > 0 ? 'detached_three_part' : 'invalid_three_part_registration'),
        error: st.error || 'Three.js Object3D registration integrity check failed',
        partIds: parts,
        duplicatePartIds: dups,
        aliasPartIds: aliases,
        detachedPartIds: detached,
        invalidPartRegistrations: invalidRegs,
      };
    }
    if (parts.length === 0) {
      return {
        isThreePiece: true,
        available: false,
        reason: 'no_three_parts_registered',
        error: 'Three.js stage has zero registered 3D parts',
        partIds: [],
        duplicatePartIds: [],
        aliasPartIds: [],
        detachedPartIds: [],
        invalidPartRegistrations: [],
      };
    }
    return {
      isThreePiece: true,
      available: true,
      reason: 'ok',
      error: '',
      webglVersion: st.webglVersion || 'WebGL2',
      rendererInfo: st.rendererInfo || '',
      partIds: parts,
      duplicatePartIds: [],
      aliasPartIds: [],
      detachedPartIds: [],
      invalidPartRegistrations: [],
      partStates: st.partStates || {},
      appliedOverrides: st.appliedOverrides || {},
      renderCount: Number(st.renderCount || 0),
      memoryInfo: st.memoryInfo || null,
    };
  }

  window.addEventListener('message', function (e) {
    const d = e.data;
    if (!d || typeof d !== 'object') return;
    if (d.type === 'canvloom-play') {
      if (window.__canvloomMotion) {
        if (d.playing) {
          if (typeof window.__canvloomMotion.play === 'function') window.__canvloomMotion.play();
        } else {
          if (typeof window.__canvloomMotion.pause === 'function') window.__canvloomMotion.pause();
        }
        const st = typeof window.__canvloomMotion.getState === 'function'
          ? window.__canvloomMotion.getState()
          : { timeSec: 0, durationSec: window.__canvloomMotion.durationSec || 8, playing: Boolean(d.playing) };
        try {
          window.parent.postMessage(
            { type: 'canvloom-time', timeSec: st.timeSec || 0, durationSec: st.durationSec || 8, playing: Boolean(d.playing) },
            '*',
          );
        } catch (_e) {}
      }
      return;
    }
    if (d.type === 'canvloom-seek') {
      const targetT = Math.max(0, Number(d.timeSec) || 0);
      if (window.__canvloomMotion && typeof window.__canvloomMotion.seek === 'function') {
        window.__canvloomMotion.seek(targetT);
        const st = typeof window.__canvloomMotion.getState === 'function'
          ? window.__canvloomMotion.getState()
          : { timeSec: targetT, durationSec: window.__canvloomMotion.durationSec || 8, playing: false };
        try {
          window.parent.postMessage(
            { type: 'canvloom-time', timeSec: st.timeSec || targetT, durationSec: st.durationSec || 8, playing: Boolean(st.playing) },
            '*',
          );
        } catch (_e) {}
      }
      return;
    }
    if (d.type === 'canvloom-highlight-object') {
      const ok = applyEditorHighlight(d.objectId || null);
      if (d.requestId) {
        window.parent.postMessage(
          { type: 'canvloom-highlight-ack', requestId: String(d.requestId), matched: ok },
          '*',
        );
      }
      return;
    }
    if (d.type === 'canvloom-inspect-objects') {
      const reqId = String(d.requestId || '');
      const runSessionId = String(d.runSessionId || '');
      const targetT = Math.max(0, Number(d.timeSec) || 0);
      const maxObjs = Number(d.maxObjects) || 64;
      const prevState =
        window.__canvloomMotion && typeof window.__canvloomMotion.getState === 'function'
          ? window.__canvloomMotion.getState()
          : { playing: false, timeSec: 0 };
      waitReady()
        .then(function () {
          if (window.__canvloomMotion) {
            if (typeof window.__canvloomMotion.pause === 'function') {
              window.__canvloomMotion.pause();
            }
            if (typeof window.__canvloomMotion.seek === 'function') {
              window.__canvloomMotion.seek(targetT);
            }
          }
          return twoFrames();
        })
        .then(function () {
          const result = inspectBoundObjects(maxObjs);
          // Restore previous playback position and play/pause state so inspection never breaks preview.
          if (window.__canvloomMotion && typeof window.__canvloomMotion.seek === 'function') {
            window.__canvloomMotion.seek(prevState.timeSec || 0);
            if (prevState.playing && typeof window.__canvloomMotion.play === 'function') {
              window.__canvloomMotion.play();
            }
          }
          window.parent.postMessage(
            {
              type: 'canvloom-probe-data',
              requestId: reqId,
              runSessionId: runSessionId,
              timeSec: targetT,
              viewportWidth: result.viewportWidth,
              viewportHeight: result.viewportHeight,
              objects: result.objects,
              unregisteredLandmarks: result.unregisteredLandmarks || [],
              truncatedObjects: result.truncatedObjects,
              threeStatus: getThreeRuntimeStatus(),
              viewportState: lastViewportState,
              restoredState: prevState,
            },
            '*',
          );
        })
        .catch(function (err) {
          if (window.__canvloomMotion && prevState.playing && typeof window.__canvloomMotion.play === 'function') {
            window.__canvloomMotion.play();
          }
          window.parent.postMessage(
            {
              type: 'canvloom-probe-error',
              requestId: reqId,
              runSessionId: runSessionId,
              error: err && err.message ? err.message : 'Probe failed',
            },
            '*',
          );
        });
      return;
    }
    if (d.type === 'canvloom-dispose') {
      if (typeof window.__canvloomThreeDisposeAll === 'function') {
        try { window.__canvloomThreeDisposeAll(); } catch (_e) {}
      }
      if (window.__canvloomMotion && typeof window.__canvloomMotion.dispose === 'function') {
        window.__canvloomMotion.dispose();
      }
      return;
    }
    if (d.type === 'canvloom-ping') {
      waitReady().then(function (assetStatus) {
        var ev = getPrimitivesEvidence();
        window.parent.postMessage(
          {
            type: 'canvloom-ready',
            requestId: d.requestId || '',
            hasBridge: Boolean(window.__canvloomMotion),
            durationSec: (window.__canvloomMotion && window.__canvloomMotion.durationSec) || 8,
            primitivesVersion: (window.CanvloomPrimitives && window.CanvloomPrimitives.version) || '',
            primitivesExecuted: ev.executed,
            runtimeWarnings: ev.warnings,
            assetStatus: assetStatus || lastAssetStatus,
            threeStatus: getThreeRuntimeStatus(),
            viewportState: lastViewportState,
          },
          '*',
        );
      });
      return;
    }
    if (d.type === 'canvloom-capture-frame') {
      const reqId = String(d.requestId || '');
      const t = Number(d.timeSec) || 0;
      const w = Number(d.width) || 960;
      const h = Number(d.height) || 540;
      const q = Number(d.quality) || 0.88;
      waitReady()
        .then(function (assetStatus) {
          const st = assetStatus || inspectImageAssetsStatus();
          if (st && st.failed && st.failed.length > 0) {
            const detail = st.failed
              .map(function (f) { return (f.objectId || f.assetId || 'img') + ':' + (f.reason || 'failed'); })
              .join(', ');
            throw new Error('asset_load_failed (' + st.failed.length + '): ' + detail);
          }
          if (window.__canvloomMotion && typeof window.__canvloomMotion.seek === 'function') {
            window.__canvloomMotion.seek(t);
          }
          return twoFrames();
        })
        .then(function () {
          const stAfter = inspectImageAssetsStatus();
          if (stAfter && stAfter.failed && stAfter.failed.length > 0) {
            const detail = stAfter.failed
              .map(function (f) { return (f.objectId || f.assetId || 'img') + ':' + (f.reason || 'failed'); })
              .join(', ');
            throw new Error('asset_load_failed_at_capture (' + stAfter.failed.length + '): ' + detail);
          }
          const threeSt = getThreeRuntimeStatus();
          if (threeSt && threeSt.isThreePiece && !threeSt.available) {
            throw new Error('three_runtime_failed (' + (threeSt.reason || 'unavailable') + '): ' + (threeSt.error || 'Three.js stage failed'));
          }
          return captureSnapshot(w, h, q);
        })
        .then(function (dataUrl) {
          window.parent.postMessage(
            { type: 'canvloom-frame-data', requestId: reqId, dataUrl: dataUrl },
            '*',
          );
        })
        .catch(function (err) {
          window.parent.postMessage(
            {
              type: 'canvloom-frame-error',
              requestId: reqId,
              error: err && err.message ? err.message : 'Capture failed',
            },
            '*',
          );
        });
    }
  });
})();
