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

  function waitReady() {
    const fontsReady =
      document.fonts && document.fonts.ready
        ? document.fonts.ready.catch(function () {})
        : Promise.resolve();
    const imgs = Array.from(document.images || []);
    const imgPromises = imgs.map(function (img) {
      if (img.complete) return Promise.resolve();
      return new Promise(function (resolve) {
        const done = function () {
          resolve();
        };
        img.addEventListener('load', done, { once: true });
        img.addEventListener('error', done, { once: true });
        setTimeout(done, 3000);
      });
    });
    return Promise.all([fontsReady].concat(imgPromises)).then(function () {});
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

  function captureSnapshot(width, height, quality) {
    return new Promise(function (resolve, reject) {
      try {
        const w = Math.max(64, Math.min(1920, width || window.innerWidth || 960));
        const h = Math.max(64, Math.min(1920, height || window.innerHeight || 540));
        const rootSvg = findStandaloneRootSvg();
        let svg;
        if (rootSvg) {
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
          svg = new XMLSerializer().serializeToString(clone);
        } else {
          // Full-document capture for HTML/CSS, hybrid HTML+SVG, Canvas 2D, and
          // image scenes. Inline canvas bitmaps and encode as a data: SVG URI
          // (never blob:null) so the canvas stays untainted inside an opaque
          // sandbox="allow-scripts" iframe.
          const clone = document.documentElement.cloneNode(true);
          const scripts = clone.querySelectorAll('script');
          scripts.forEach(function (s) { s.remove(); });
          inlineCanvasBitmaps(document.documentElement, clone);
          clone.setAttribute('xmlns', 'http://www.w3.org/1999/xhtml');
          const serialized = new XMLSerializer().serializeToString(clone);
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
          reject(new Error('SVG snapshot render failed'));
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

  window.addEventListener('message', function (e) {
    const d = e.data;
    if (!d || typeof d !== 'object') return;
    if (d.type === 'canvloom-dispose') {
      if (window.__canvloomMotion && typeof window.__canvloomMotion.dispose === 'function') {
        window.__canvloomMotion.dispose();
      }
      return;
    }
    if (d.type === 'canvloom-ping') {
      waitReady().then(function () {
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
        .then(function () {
          if (window.__canvloomMotion && typeof window.__canvloomMotion.seek === 'function') {
            window.__canvloomMotion.seek(t);
          }
          return twoFrames();
        })
        .then(function () {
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
