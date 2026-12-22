/* Canvloom Three.js Deterministic Motion Bridge v1.1 (Q7 M4.5-C1 / P0-23 / P0-24 / P1-29 / P1-30)
 * Loaded ON DEMAND only for 3D motion works (ordinary 2D works never load Three.js).
 * Runs inside strict sandbox="allow-scripts" + StrictCSP without independent RAF loops.
 * Requires WebGL2 (matching pinned Three.js 0.187.0; WebGL1 was removed upstream in r163).
 *
 * Guarantees:
 *  - P0-23: Explicit WebGL2 / context-loss / init / render error status reported to trusted runtime;
 *  - P0-24: Tracks real registered Object3D part IDs and rejects duplicate/ambiguous registrations;
 *  - P1-29: Strict lifecycle visibility gating (visible override can hide inside lifecycle, NEVER
 *           force-show outside lifecycle) & shared-material cloning isolation on color edits;
 *  - P1-30: Full geometry/material/texture/renderer disposal, no duplicate seek wrapping,
 *           preserves existing GSAP onUpdate callbacks, and caps canvas size & DPR.
 */
(function () {
  'use strict';

  var MAX_CANVAS_WIDTH = 1920;
  var MAX_CANVAS_HEIGHT = 1080;
  var MAX_DPR = 2;

  var activeStages = [];
  var globalSeekWrapped = false;
  var originalGlobalSeek = null;
  window.__canvloomThreePendingPromises = window.__canvloomThreePendingPromises || [];

  function parseThreeOverrides() {
    var el = document.getElementById('cv-three-overrides');
    if (!el) return {};
    try {
      var parsed = JSON.parse(el.textContent || '{}');
      return parsed && typeof parsed === 'object' ? parsed : {};
    } catch (_e) {
      return {};
    }
  }

  function setStatus(status) {
    window.__canvloomThreeStatus = status;
  }

  function notifyParentError(status) {
    try {
      if (window.parent && window.parent !== window) {
        window.parent.postMessage(
          {
            type: 'canvloom-three-error',
            reason: status.reason || 'three_runtime_error',
            error: status.error || 'Three.js rendering failed',
            threeStatus: status,
          },
          '*'
        );
      }
    } catch (_e) {}
  }

  function ensureGlobalSeekHook() {
    if (!window.__canvloomMotion || typeof window.__canvloomMotion.seek !== 'function') {
      return;
    }
    if (globalSeekWrapped) {
      return;
    }
    originalGlobalSeek = window.__canvloomMotion.seek;
    window.__canvloomMotion.seek = function (t) {
      var res = originalGlobalSeek.call(window.__canvloomMotion, t);
      for (var i = 0; i < activeStages.length; i++) {
        var st = activeStages[i];
        if (st && typeof st.renderAt === 'function') {
          st.renderAt(t);
        }
      }
      return res;
    };
    globalSeekWrapped = true;
  }

  function restoreGlobalSeekIfIdle() {
    if (activeStages.length === 0 && globalSeekWrapped && originalGlobalSeek && window.__canvloomMotion) {
      window.__canvloomMotion.seek = originalGlobalSeek;
      globalSeekWrapped = false;
      originalGlobalSeek = null;
    }
  }

  function disposeMaterialTextures(mat) {
    if (!mat || typeof mat !== 'object') return;
    var texKeys = [
      'map', 'alphaMap', 'aoMap', 'bumpMap', 'displacementMap',
      'emissiveMap', 'envMap', 'lightMap', 'metalnessMap',
      'normalMap', 'roughnessMap', 'clearcoatMap', 'clearcoatNormalMap',
      'clearcoatRoughnessMap', 'transmissionMap', 'thicknessMap'
    ];
    for (var i = 0; i < texKeys.length; i++) {
      var tex = mat[texKeys[i]];
      if (tex && typeof tex.dispose === 'function') {
        tex.dispose();
      }
    }
  }

  function createStage(containerOrSelector, opts) {
    var o = opts || {};
    var width = Math.max(64, Math.min(MAX_CANVAS_WIDTH, Number(o.width || 960)));
    var height = Math.max(64, Math.min(MAX_CANVAS_HEIGHT, Number(o.height || 540)));
    var dpr = Math.min(Math.max(1, Number(window.devicePixelRatio || 1)), MAX_DPR);
    var container =
      typeof containerOrSelector === 'string'
        ? document.querySelector(containerOrSelector)
        : containerOrSelector;

    var status = {
      isThreePiece: true,
      available: false,
      reason: 'initializing',
      error: '',
      webglVersion: 'WebGL2',
      contextLost: false,
      disposed: false,
      rendererInfo: '',
      partIds: [],
      duplicatePartIds: [],
      aliasPartIds: [],
      detachedPartIds: [],
      invalidPartRegistrations: [],
      glbLoadInfo: null,
      partStates: {},
      appliedOverrides: {},
      renderCount: 0,
      lastRenderTimeSec: 0,
      firstRenderMs: 0,
      memoryInfo: { geometries: 0, textures: 0 },
      canvasSize: { width: width, height: height, dpr: dpr },
    };
    setStatus(status);

    if (!window.THREE) {
      status.reason = 'three_library_missing';
      status.error = 'window.THREE is not loaded';
      setStatus(status);
      notifyParentError(status);
      return { available: false, status: status, getStatus: function () { return status; } };
    }
    if (!container) {
      status.reason = 'container_not_found';
      status.error = 'Three.js mount container not found';
      setStatus(status);
      notifyParentError(status);
      return { available: false, status: status, getStatus: function () { return status; } };
    }

    var THREE = window.THREE;
    var canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    // P0-29: Fit WebGL display size to responsive container so a 1920x1080 logical Three.js
    // stage never overflows a 960x540 (or arbitrary preview) viewport, while preserving logical
    // camera aspect ratio and projectToScreen(0..width, 0..height) alignment with HUD SVGs.
    var containerW = container.clientWidth || 0;
    var containerH = container.clientHeight || 0;
    var cssDisplayMode = 'fit_container';
    if (containerW >= 32 && containerH >= 32) {
      canvas.style.width = '100%';
      canvas.style.height = '100%';
    } else {
      cssDisplayMode = 'bounded_logical';
      canvas.style.width = width + 'px';
      canvas.style.height = height + 'px';
      canvas.style.maxWidth = '100%';
      canvas.style.maxHeight = '100%';
    }
    canvas.style.objectFit = 'contain';
    canvas.style.display = 'block';
    canvas.setAttribute('data-cv-three-canvas', 'true');
    canvas.setAttribute('data-cv-logical-width', String(width));
    canvas.setAttribute('data-cv-logical-height', String(height));
    status.canvasSize = {
      width: width,
      height: height,
      logicalWidth: width,
      logicalHeight: height,
      containerWidth: containerW,
      containerHeight: containerH,
      cssDisplayMode: cssDisplayMode,
      dpr: dpr,
    };

    var ctxOpts = {
      antialias: true,
      alpha: o.alpha !== false,
      preserveDrawingBuffer: true,
      powerPreference: 'high-performance',
    };
    // Three.js 0.187.0 requires WebGL2 (WebGL1 was removed upstream in r163).
    var gl = null;
    try {
      gl = canvas.getContext('webgl2', ctxOpts);
    } catch (_e) {
      gl = null;
    }
    if (!gl) {
      status.available = false;
      status.reason = 'webgl_unavailable';
      status.error = 'WebGL2 context creation returned null (Three.js 0.187.0 requires WebGL2)';
      setStatus(status);
      notifyParentError(status);
      return { available: false, status: status, getStatus: function () { return status; } };
    }

    var renderer;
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
      notifyParentError(status);
      return { available: false, status: status, getStatus: function () { return status; } };
    }

    renderer.setPixelRatio(dpr);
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
      var dbg = gl.getExtension('WEBGL_debug_renderer_info');
      status.rendererInfo = dbg
        ? String(gl.getParameter(dbg.UNMASKED_RENDERER_WEBGL) || '')
        : String(gl.getParameter(gl.RENDERER) || '');
    } catch (_e) {
      status.rendererInfo = 'unknown';
    }

    var onContextLost = function (ev) {
      if (ev && typeof ev.preventDefault === 'function') ev.preventDefault();
      status.available = false;
      status.contextLost = true;
      status.reason = 'webgl_context_lost';
      status.error = 'WebGL2 rendering context was lost';
      setStatus(status);
      notifyParentError(status);
    };
    canvas.addEventListener('webglcontextlost', onContextLost, false);

    var scene = new THREE.Scene();
    if (o.backgroundColor) {
      scene.background = new THREE.Color(o.backgroundColor);
    }
    var camera = new THREE.PerspectiveCamera(
      Number(o.fov || 38),
      width / height,
      Number(o.near || 0.1),
      Number(o.far || 100)
    );
    camera.position.set(0, 1.2, 6.2);
    camera.lookAt(0, 0, 0);

    var parts = new Map();
    var registeredObjects = new Map();
    var clonedMaterials = [];
    var overrides = parseThreeOverrides();
    status.available = true;
    status.reason = 'ok';
    status.appliedOverrides = overrides;
    setStatus(status);

    function isAttachedToScene(obj) {
      if (!obj || typeof obj !== 'object') return false;
      var cur = obj;
      var hops = 0;
      while (cur && hops < 64) {
        if (cur === scene) return true;
        cur = cur.parent;
        hops++;
      }
      return false;
    }

    function recordInvalidPart(partId, reason, detail, listKey) {
      if (listKey && Array.isArray(status[listKey]) && status[listKey].indexOf(partId) === -1) {
        status[listKey].push(partId);
      }
      status.invalidPartRegistrations.push({ partId: partId, reason: reason });
      status.available = false;
      status.reason = reason;
      status.error = detail;
      setStatus(status);
      notifyParentError(status);
    }

    // P1-29: Clone shared materials per mesh before mutating color so editing one part
    // NEVER mutates any non-target part sharing the same MeshStandardMaterial instance.
    function applyMaterialColorOverride(obj3d, hexColor) {
      if (!obj3d || !hexColor) return;
      obj3d.traverse(function (node) {
        if (!node || !node.isMesh || !node.material) return;
        if (!node.userData) node.userData = {};
        if (!node.userData._cvMaterialIsolated) {
          if (Array.isArray(node.material)) {
            node.material = node.material.map(function (m) {
              var cm = m && typeof m.clone === 'function' ? m.clone() : m;
              if (cm && cm !== m) clonedMaterials.push(cm);
              return cm;
            });
          } else if (typeof node.material.clone === 'function') {
            var cloned = node.material.clone();
            clonedMaterials.push(cloned);
            node.material = cloned;
          }
          node.userData._cvMaterialIsolated = true;
        }
        var mats = Array.isArray(node.material) ? node.material : [node.material];
        for (var i = 0; i < mats.length; i++) {
          var m = mats[i];
          if (m && m.color && typeof m.color.set === 'function') {
            m.color.set(hexColor);
            m.needsUpdate = true;
          }
        }
      });
    }

    function registerPart(id, object3d, cfg) {
      var partId = String(id || '').trim();
      if (!partId || !object3d) {
        recordInvalidPart(partId || '(empty)', 'invalid_three_part_args', 'registerPart requires non-empty partId and Object3D', null);
        return null;
      }
      // P1-31: Verify genuine Three.js Object3D type (reject plain objects / DOM nodes / fake mocks).
      if (!object3d.isObject3D) {
        recordInvalidPart(partId, 'non_object3d_registration', 'Registered part is not a real THREE.Object3D: ' + partId, null);
        return null;
      }
      // P1-31: Verify object belongs to this stage's active Scene graph.
      if (!isAttachedToScene(object3d)) {
        recordInvalidPart(partId, 'detached_three_part', 'Registered THREE.Object3D is not attached to the active Scene: ' + partId, 'detachedPartIds');
        return null;
      }
      // P0-24: Detect and record duplicate/ambiguous 3D part ID registrations.
      if (parts.has(partId)) {
        recordInvalidPart(partId, 'duplicate_three_part_id', 'Duplicate Three.js part registration detected: ' + partId, 'duplicatePartIds');
        return null;
      }
      // P1-31: Reject distinct part IDs aliasing the exact same Object3D instance.
      if (registeredObjects.has(object3d)) {
        var existingId = registeredObjects.get(object3d);
        recordInvalidPart(
          partId,
          'aliased_three_object',
          'Distinct partId "' + partId + '" aliases the same Object3D already registered as "' + existingId + '"',
          'aliasPartIds'
        );
        return null;
      }
      var c = cfg || {};
      var lcStart = Array.isArray(c.lifecycle) ? Number(c.lifecycle[0] || 0) : 0;
      var lcEnd = Array.isArray(c.lifecycle) ? Number(c.lifecycle[1] || 6) : 6;
      var entry = {
        id: partId,
        object: object3d,
        basePos: object3d.position.clone(),
        baseRot: object3d.rotation.clone(),
        baseScale: object3d.scale.clone(),
        explodeOffset: Array.isArray(c.explodeOffset)
          ? new THREE.Vector3(c.explodeOffset[0] || 0, c.explodeOffset[1] || 0, c.explodeOffset[2] || 0)
          : new THREE.Vector3(0, 0, 0),
        lifecycle: [lcStart, lcEnd],
        inLifecycle: true,
      };
      parts.set(entry.id, entry);
      registeredObjects.set(object3d, entry.id);
      status.partIds.push(entry.id);
      var ov = overrides[entry.id];
      if (ov && typeof ov === 'object' && ov.color) {
        applyMaterialColorOverride(entry.object, String(ov.color));
      }
      setStatus(status);
      return entry;
    }

    function setPartExplode(id, factor) {
      var entry = parts.get(String(id));
      if (!entry) return;
      var ov = overrides[entry.id] || {};
      var mult = typeof ov.explodeScale === 'number' ? ov.explodeScale : 1.0;
      var eff = Number(factor || 0) * mult;
      entry.object.position.set(
        entry.basePos.x + entry.explodeOffset.x * eff,
        entry.basePos.y + entry.explodeOffset.y * eff,
        entry.basePos.z + entry.explodeOffset.z * eff
      );
    }

    function isInLifecycle(entry, tSec) {
      var t = Number(tSec || 0);
      return t >= entry.lifecycle[0] - 1e-6 && t <= entry.lifecycle[1] + 1e-6;
    }

    function applyDeterministicStateAndOverrides(tSec) {
      parts.forEach(function (entry) {
        var inLc = isInLifecycle(entry, tSec);
        entry.inLifecycle = inLc;
        var ov = overrides[entry.id];
        // P1-29: Strict lifecycle visibility priority.
        // A visible=false override hides inside lifecycle; visible=true NEVER shows outside lifecycle!
        var visibleOverride = ov && typeof ov === 'object' && typeof ov.visible === 'boolean' ? ov.visible : true;
        entry.object.visible = Boolean(inLc && visibleOverride);

        if (ov && typeof ov === 'object') {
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
        }
        status.partStates[entry.id] = {
          visible: entry.object.visible,
          inLifecycle: inLc,
          lifecycle: entry.lifecycle,
        };
      });
    }

    function projectToScreen(id) {
      var entry = parts.get(String(id));
      if (!entry) return null;
      var v = new THREE.Vector3();
      entry.object.getWorldPosition(v);
      v.project(camera);
      return {
        x: Math.round(((v.x + 1) * 0.5) * width),
        y: Math.round(((-v.y + 1) * 0.5) * height),
        ndcZ: v.z,
        visible: Boolean(entry.object.visible && entry.inLifecycle && v.z >= -1 && v.z <= 1),
      };
    }

    var boundFrameFn = null;
    var boundTimeline = null;
    var savedPrevOnUpdate = null;

    function renderAt(tSec) {
      if (status.disposed || !status.available || status.contextLost) {
        return false;
      }
      var t = Number(tSec || 0);
      var t0 = performance.now();
      try {
        // P1-31: Re-verify every registered Object3D remains attached to the active Scene.
        var detachedNow = null;
        parts.forEach(function (entry) {
          if (!detachedNow && !isAttachedToScene(entry.object)) {
            detachedNow = entry.id;
          }
        });
        if (detachedNow) {
          recordInvalidPart(
            detachedNow,
            'detached_three_part',
            'Registered THREE.Object3D was detached from Scene before render: ' + detachedNow,
            'detachedPartIds'
          );
          return false;
        }
        parts.forEach(function (entry) {
          entry.object.position.copy(entry.basePos);
          entry.object.rotation.copy(entry.baseRot);
          entry.object.scale.copy(entry.baseScale);
          var inLc = isInLifecycle(entry, t);
          entry.inLifecycle = inLc;
          entry.object.visible = inLc;
        });
        applyDeterministicStateAndOverrides(t);
        if (typeof boundFrameFn === 'function') {
          boundFrameFn(t, {
            setPartExplode: setPartExplode,
            projectToScreen: projectToScreen,
            parts: parts,
            camera: camera,
            scene: scene,
            overrides: overrides,
          });
        }
        // Re-assert deterministic lifecycle visibility after user frameFn so frameFn cannot bypass lifecycle.
        parts.forEach(function (entry) {
          var ov = overrides[entry.id];
          var visibleOverride = ov && typeof ov === 'object' && typeof ov.visible === 'boolean' ? ov.visible : true;
          entry.object.visible = Boolean(entry.inLifecycle && visibleOverride);
          status.partStates[entry.id] = {
            visible: entry.object.visible,
            inLifecycle: entry.inLifecycle,
            lifecycle: entry.lifecycle,
          };
        });
        camera.updateMatrixWorld();
        scene.updateMatrixWorld(true);
        renderer.render(scene, camera);
        var dt = performance.now() - t0;
        if (status.renderCount === 0) {
          status.firstRenderMs = Math.round(dt * 100) / 100;
        }
        status.renderCount++;
        status.lastRenderTimeSec = t;
        if (renderer.info && renderer.info.memory) {
          status.memoryInfo = {
            geometries: Number(renderer.info.memory.geometries || 0),
            textures: Number(renderer.info.memory.textures || 0),
          };
        }
        setStatus(status);
        return true;
      } catch (err) {
        status.available = false;
        status.reason = 'three_render_error';
        status.error = String(err && err.message ? err.message : err);
        setStatus(status);
        notifyParentError(status);
        return false;
      }
    }

    function loadGLBFromDataUrl(dataUrl, partConfigs) {
      var t0 = performance.now();
      var p = new Promise(function (resolve, reject) {
        if (status.disposed) {
          reject(new Error('Three.js stage was disposed before GLB load'));
          return;
        }
        if (!window.CanvloomGLTFLoader) {
          status.available = false;
          status.reason = 'gltf_loader_missing';
          status.error = 'window.CanvloomGLTFLoader is not loaded';
          setStatus(status);
          notifyParentError(status);
          reject(new Error(status.error));
          return;
        }
        var raw = String(dataUrl || '').trim();
        var prefix = 'data:model/gltf-binary;base64,';
        if (raw.indexOf(prefix) !== 0) {
          status.available = false;
          status.reason = 'invalid_glb_data_url';
          status.error = 'Only trusted host-inlined data:model/gltf-binary;base64, GLB assets are permitted under StrictCSP';
          setStatus(status);
          notifyParentError(status);
          reject(new Error(status.error));
          return;
        }
        var binStr;
        try {
          binStr = atob(raw.slice(prefix.length));
        } catch (err) {
          status.available = false;
          status.reason = 'glb_base64_decode_failed';
          status.error = 'Failed to decode GLB base64 payload';
          setStatus(status);
          notifyParentError(status);
          reject(err);
          return;
        }
        var bytes = new Uint8Array(binStr.length);
        for (var i = 0; i < binStr.length; i++) {
          bytes[i] = binStr.charCodeAt(i);
        }
        var loader = new window.CanvloomGLTFLoader();
        loader.parse(
          bytes.buffer,
          '',
          function (gltf) {
            if (status.disposed) {
              reject(new Error('Three.js stage disposed during async GLB parse'));
              return;
            }
            try {
              if (!gltf || !gltf.scene) {
                throw new Error('GLB parse returned empty scene');
              }
              scene.add(gltf.scene);
              var cfgMap = partConfigs && typeof partConfigs === 'object' ? partConfigs : {};
              var boundIds = [];
              var nodeNames = [];
              var nameCounts = {};
              gltf.scene.traverse(function (node) {
                if (node && node.name) {
                  nodeNames.push(node.name);
                  nameCounts[node.name] = (nameCounts[node.name] || 0) + 1;
                }
              });
              var missingRequired = [];
              Object.keys(cfgMap).forEach(function (pid) {
                if (nameCounts[pid] > 1) {
                  recordInvalidPart(pid, 'duplicate_glb_node_name', 'GLB asset contains duplicate node name: ' + pid, 'duplicatePartIds');
                  return;
                }
                var targetNode = gltf.scene.getObjectByName(pid);
                if (!targetNode) {
                  missingRequired.push(pid);
                  recordInvalidPart(pid, 'glb_node_not_found', 'GLB asset missing declared part node: ' + pid, null);
                  return;
                }
                var reg = registerPart(pid, targetNode, cfgMap[pid]);
                if (reg) boundIds.push(pid);
              });
              if (missingRequired.length > 0 || !status.available) {
                throw new Error(status.error || ('GLB missing required part nodes: ' + missingRequired.join(', ')));
              }
              status.glbLoadInfo = {
                loaded: true,
                loadMs: Math.round((performance.now() - t0) * 100) / 100,
                byteLength: bytes.byteLength,
                nodeNames: nodeNames,
                boundPartIds: boundIds,
              };
              setStatus(status);
              resolve({ gltf: gltf, boundPartIds: boundIds, loadInfo: status.glbLoadInfo });
            } catch (err) {
              status.available = false;
              status.reason = status.reason && status.reason !== 'ok' ? status.reason : 'glb_bind_failed';
              status.error = String(err && err.message ? err.message : err);
              setStatus(status);
              notifyParentError(status);
              reject(err);
            }
          },
          function (err) {
            if (status.disposed) {
              reject(new Error('Three.js stage disposed during async GLB parse error'));
              return;
            }
            status.available = false;
            status.reason = 'glb_parse_failed';
            status.error = String(err && err.message ? err.message : err);
            setStatus(status);
            notifyParentError(status);
            reject(err);
          }
        );
      });
      window.__canvloomThreePendingPromises.push(p.catch(function () {}));
      return p;
    }

    var stageController = {
      available: true,
      scene: scene,
      camera: camera,
      renderer: renderer,
      canvas: canvas,
      status: status,
      registerPart: registerPart,
      loadGLBFromDataUrl: loadGLBFromDataUrl,
      setPartExplode: setPartExplode,
      projectToScreen: projectToScreen,
      renderAt: renderAt,
      bindToTimeline: function (tl, durationSec, frameFn) {
        boundFrameFn = frameFn;
        boundTimeline = tl;
        if (tl && typeof tl.eventCallback === 'function') {
          // P1-30: Preserve any existing GSAP onUpdate callback instead of overwriting it.
          savedPrevOnUpdate = tl.eventCallback('onUpdate') || null;
          tl.eventCallback('onUpdate', function () {
            if (typeof savedPrevOnUpdate === 'function') {
              savedPrevOnUpdate.apply(this, arguments);
            }
            if (!status.disposed) {
              renderAt(tl.time());
            }
          });
        }
        if (window.CanvloomMotion && typeof window.CanvloomMotion.registerTimeline === 'function') {
          window.CanvloomMotion.registerTimeline(tl, durationSec);
        }
        ensureGlobalSeekHook();
        renderAt(0);
      },
      getStatus: function () { return status; },
      dispose: function () {
        if (status.disposed) return;
        status.disposed = true;
        canvas.removeEventListener('webglcontextlost', onContextLost, false);
        if (boundTimeline && typeof boundTimeline.eventCallback === 'function') {
          boundTimeline.eventCallback('onUpdate', savedPrevOnUpdate || null);
        }
        boundTimeline = null;
        savedPrevOnUpdate = null;
        boundFrameFn = null;
        var idx = activeStages.indexOf(stageController);
        if (idx >= 0) activeStages.splice(idx, 1);
        restoreGlobalSeekIfIdle();

        scene.traverse(function (node) {
          if (node && node.geometry && typeof node.geometry.dispose === 'function') {
            node.geometry.dispose();
          }
          if (node && node.material) {
            var mats = Array.isArray(node.material) ? node.material : [node.material];
            for (var i = 0; i < mats.length; i++) {
              disposeMaterialTextures(mats[i]);
              if (mats[i] && typeof mats[i].dispose === 'function') mats[i].dispose();
            }
          }
        });
        for (var ci = 0; ci < clonedMaterials.length; ci++) {
          disposeMaterialTextures(clonedMaterials[ci]);
          if (clonedMaterials[ci] && typeof clonedMaterials[ci].dispose === 'function') {
            clonedMaterials[ci].dispose();
          }
        }
        clonedMaterials.length = 0;
        parts.clear();
        registeredObjects.clear();
        if (renderer && typeof renderer.dispose === 'function') {
          renderer.dispose();
        }
        if (renderer && renderer.info && renderer.info.memory) {
          status.memoryInfo = {
            geometries: Number(renderer.info.memory.geometries || 0),
            textures: Number(renderer.info.memory.textures || 0),
          };
        }
        setStatus(status);
      },
    };

    activeStages.push(stageController);
    return stageController;
  }

  function disposeAllStages() {
    var copy = activeStages.slice();
    for (var i = 0; i < copy.length; i++) {
      if (copy[i] && typeof copy[i].dispose === 'function') {
        copy[i].dispose();
      }
    }
    activeStages.length = 0;
    restoreGlobalSeekIfIdle();
  }

  window.__canvloomThreeDisposeAll = disposeAllStages;
  window.CanvloomThree = {
    version: '1.2.0',
    createStage: createStage,
    parseThreeOverrides: parseThreeOverrides,
    disposeAll: disposeAllStages,
    getActiveStageCount: function () { return activeStages.length; },
  };
})();
