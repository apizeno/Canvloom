/* Canvloom Three.js Deterministic Motion Bridge v1.0 (Q7 M4.5-C1)
 * Loaded ON DEMAND only for 3D motion works (ordinary 2D works never load Three.js).
 * Runs inside strict sandbox="allow-scripts" + StrictCSP without independent RAF loops.
 * Synchronizes Three.js scene state & rendering directly with CanvloomMotion global timeline seek(t),
 * applies zero-call declarative JSON overrides from #cv-three-overrides, projects 3D anchors to
 * 2D HUD coordinates, and explicitly reports WebGL unavailability or context loss.
 */
(function () {
  'use strict';

  function parseThreeOverrides() {
    const el = document.getElementById('cv-three-overrides');
    if (!el) return {};
    try {
      const parsed = JSON.parse(el.textContent || '{}');
      return parsed && typeof parsed === 'object' ? parsed : {};
    } catch (_e) {
      return {};
    }
  }

  function setStatus(status) {
    window.__canvloomThreeStatus = status;
  }

  function createStage(containerOrSelector, opts) {
    const o = opts || {};
    const width = Math.max(64, Number(o.width || 960));
    const height = Math.max(64, Number(o.height || 540));
    const container =
      typeof containerOrSelector === 'string'
        ? document.querySelector(containerOrSelector)
        : containerOrSelector;

    const status = {
      available: false,
      reason: 'initializing',
      error: '',
      contextLost: false,
      rendererInfo: '',
      partIds: [],
      appliedOverrides: {},
      renderCount: 0,
      lastRenderTimeSec: 0,
      firstRenderMs: 0,
    };
    setStatus(status);

    if (!window.THREE) {
      status.reason = 'three_library_missing';
      status.error = 'window.THREE is not loaded';
      setStatus(status);
      return { available: false, status: status, getStatus: function () { return status; } };
    }
    if (!container) {
      status.reason = 'container_not_found';
      status.error = 'Three.js mount container not found';
      setStatus(status);
      return { available: false, status: status, getStatus: function () { return status; } };
    }

    const THREE = window.THREE;
    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    canvas.style.width = width + 'px';
    canvas.style.height = height + 'px';
    canvas.style.display = 'block';
    canvas.setAttribute('data-cv-three-canvas', 'true');

    const ctxOpts = {
      antialias: true,
      alpha: o.alpha !== false,
      preserveDrawingBuffer: true,
      powerPreference: 'high-performance',
    };
    let gl = null;
    try {
      gl = canvas.getContext('webgl2', ctxOpts) || canvas.getContext('webgl', ctxOpts);
    } catch (_e) {
      gl = null;
    }
    if (!gl) {
      status.available = false;
      status.reason = 'webgl_unavailable';
      status.error = 'WebGL2/WebGL1 context creation returned null';
      setStatus(status);
      return { available: false, status: status, getStatus: function () { return status; } };
    }

    let renderer;
    try {
      renderer = new THREE.WebGLRenderer({
        canvas: canvas,
        context: gl,
        antialias: true,
        alpha: o.alpha !== false,
        preserveDrawingBuffer: true,
      });
    } catch (err) {
      status.available = false;
      status.reason = 'webgl_renderer_init_failed';
      status.error = String(err && err.message ? err.message : err);
      setStatus(status);
      return { available: false, status: status, getStatus: function () { return status; } };
    }

    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
    renderer.setSize(width, height, false);
    if (THREE.ACESFilmicToneMapping) {
      renderer.toneMapping = THREE.ACESFilmicToneMapping;
      renderer.toneMappingExposure = Number(o.exposure || 1.15);
    }
    if (THREE.SRGBColorSpace && 'outputColorSpace' in renderer) {
      renderer.outputColorSpace = THREE.SRGBColorSpace;
    }
    container.innerHTML = '';
    container.appendChild(canvas);

    try {
      const dbg = gl.getExtension('WEBGL_debug_renderer_info');
      status.rendererInfo = dbg
        ? String(gl.getParameter(dbg.UNMASKED_RENDERER_WEBGL) || '')
        : String(gl.getParameter(gl.RENDERER) || '');
    } catch (_e) {
      status.rendererInfo = 'unknown';
    }

    canvas.addEventListener(
      'webglcontextlost',
      function (ev) {
        if (ev && typeof ev.preventDefault === 'function') ev.preventDefault();
        status.available = false;
        status.contextLost = true;
        status.reason = 'webgl_context_lost';
        status.error = 'WebGL rendering context was lost';
        setStatus(status);
      },
      false
    );

    const scene = new THREE.Scene();
    if (o.backgroundColor) {
      scene.background = new THREE.Color(o.backgroundColor);
    }
    const camera = new THREE.PerspectiveCamera(
      Number(o.fov || 38),
      width / height,
      Number(o.near || 0.1),
      Number(o.far || 100)
    );
    camera.position.set(0, 1.2, 6.2);
    camera.lookAt(0, 0, 0);

    const parts = new Map();
    const overrides = parseThreeOverrides();
    status.available = true;
    status.reason = 'ok';
    status.appliedOverrides = overrides;
    setStatus(status);

    function applyMaterialColorOverride(obj3d, hexColor) {
      if (!obj3d || !hexColor) return;
      obj3d.traverse(function (node) {
        if (!node || !node.isMesh || !node.material) return;
        const mats = Array.isArray(node.material) ? node.material : [node.material];
        for (let i = 0; i < mats.length; i++) {
          const m = mats[i];
          if (m && m.color && typeof m.color.set === 'function') {
            if (!m.userData) m.userData = {};
            if (!m.userData._cvOrigColorHex) {
              m.userData._cvOrigColorHex = '#' + m.color.getHexString();
            }
            m.color.set(hexColor);
            m.needsUpdate = true;
          }
        }
      });
    }

    function registerPart(id, object3d, cfg) {
      const c = cfg || {};
      const entry = {
        id: String(id),
        object: object3d,
        basePos: object3d.position.clone(),
        baseRot: object3d.rotation.clone(),
        baseScale: object3d.scale.clone(),
        explodeOffset: Array.isArray(c.explodeOffset)
          ? new THREE.Vector3(c.explodeOffset[0] || 0, c.explodeOffset[1] || 0, c.explodeOffset[2] || 0)
          : new THREE.Vector3(0, 0, 0),
        lifecycle: Array.isArray(c.lifecycle) ? [Number(c.lifecycle[0] || 0), Number(c.lifecycle[1] || 6)] : [0, 6],
      };
      parts.set(entry.id, entry);
      if (status.partIds.indexOf(entry.id) === -1) {
        status.partIds.push(entry.id);
      }
      const ov = overrides[entry.id];
      if (ov && typeof ov === 'object' && ov.color) {
        applyMaterialColorOverride(entry.object, String(ov.color));
      }
      return entry;
    }

    function setPartExplode(id, factor) {
      const entry = parts.get(String(id));
      if (!entry) return;
      const ov = overrides[entry.id] || {};
      const mult = typeof ov.explodeScale === 'number' ? ov.explodeScale : 1.0;
      const eff = Number(factor || 0) * mult;
      entry.object.position.set(
        entry.basePos.x + entry.explodeOffset.x * eff,
        entry.basePos.y + entry.explodeOffset.y * eff,
        entry.basePos.z + entry.explodeOffset.z * eff
      );
    }

    function applyDeterministicOverrides() {
      parts.forEach(function (entry) {
        const ov = overrides[entry.id];
        if (!ov || typeof ov !== 'object') return;
        if (typeof ov.visible === 'boolean') {
          entry.object.visible = ov.visible;
        }
        if (typeof ov.scale === 'number' && ov.scale > 0) {
          entry.object.scale.set(
            entry.baseScale.x * ov.scale,
            entry.baseScale.y * ov.scale,
            entry.baseScale.z * ov.scale
          );
        }
        if (typeof ov.rotationYDeg === 'number') {
          entry.object.rotation.y += (ov.rotationYDeg * Math.PI) / 180.0;
        }
        if (typeof ov.color === 'string' && ov.color) {
          applyMaterialColorOverride(entry.object, ov.color);
        }
      });
    }

    function projectToScreen(id) {
      const entry = parts.get(String(id));
      if (!entry) return null;
      const v = new THREE.Vector3();
      entry.object.getWorldPosition(v);
      v.project(camera);
      return {
        x: Math.round(((v.x + 1) * 0.5) * width),
        y: Math.round(((-v.y + 1) * 0.5) * height),
        ndcZ: v.z,
        visible: entry.object.visible && v.z >= -1 && v.z <= 1,
      };
    }

    let boundFrameFn = null;
    function renderAt(tSec) {
      if (!status.available || status.contextLost) {
        return false;
      }
      const t0 = performance.now();
      parts.forEach(function (entry) {
        entry.object.position.copy(entry.basePos);
        entry.object.rotation.copy(entry.baseRot);
        entry.object.scale.copy(entry.baseScale);
        entry.object.visible = true;
      });
      if (typeof boundFrameFn === 'function') {
        boundFrameFn(Number(tSec || 0), {
          setPartExplode: setPartExplode,
          projectToScreen: projectToScreen,
          parts: parts,
          camera: camera,
          scene: scene,
          overrides: overrides,
        });
      }
      applyDeterministicOverrides();
      camera.updateMatrixWorld();
      scene.updateMatrixWorld(true);
      renderer.render(scene, camera);
      const dt = performance.now() - t0;
      if (status.renderCount === 0) {
        status.firstRenderMs = Math.round(dt * 100) / 100;
      }
      status.renderCount++;
      status.lastRenderTimeSec = Number(tSec || 0);
      setStatus(status);
      return true;
    }

    function bindToTimeline(tl, durationSec, frameFn) {
      boundFrameFn = frameFn;
      if (tl && typeof tl.eventCallback === 'function') {
        tl.eventCallback('onUpdate', function () {
          renderAt(tl.time());
        });
      }
      if (window.CanvloomMotion && typeof window.CanvloomMotion.registerTimeline === 'function') {
        window.CanvloomMotion.registerTimeline(tl, durationSec);
      }
      // Wrap __canvloomMotion.seek so every explicit seek(t) synchronously renders Three.js + HUD projection!
      if (window.__canvloomMotion && typeof window.__canvloomMotion.seek === 'function') {
        const origSeek = window.__canvloomMotion.seek;
        window.__canvloomMotion.seek = function (t) {
          const res = origSeek.call(window.__canvloomMotion, t);
          renderAt(t);
          return res;
        };
      }
      renderAt(0);
    }

    function dispose() {
      scene.traverse(function (node) {
        if (node && node.geometry && typeof node.geometry.dispose === 'function') {
          node.geometry.dispose();
        }
        if (node && node.material) {
          const mats = Array.isArray(node.material) ? node.material : [node.material];
          for (let i = 0; i < mats.length; i++) {
            if (mats[i] && typeof mats[i].dispose === 'function') mats[i].dispose();
          }
        }
      });
      if (renderer && typeof renderer.dispose === 'function') {
        renderer.dispose();
      }
    }

    return {
      available: true,
      scene: scene,
      camera: camera,
      renderer: renderer,
      canvas: canvas,
      status: status,
      registerPart: registerPart,
      setPartExplode: setPartExplode,
      projectToScreen: projectToScreen,
      renderAt: renderAt,
      bindToTimeline: bindToTimeline,
      getStatus: function () { return status; },
      dispose: dispose,
    };
  }

  window.CanvloomThree = {
    version: '1.0.0',
    createStage: createStage,
    parseThreeOverrides: parseThreeOverrides,
  };
})();
