---
name: motion-engineering
description: Deterministic GSAP 3 + SVG/Canvas implementation bound to the Canvloom Motion trusted runtime and primitives.
stage: implementing
priority: core
required: true
legacy_baseline: true
version: 1.2.0
license: MIT
tags: [gsap, svg, canvas, runtime, deterministic, primitives, timeline, sandbox]
tools: [gsap-svg, gsap-html, gsap-canvas]
---

# Motion Engineering

## Runtime Contract (Mandatory)
1. Load GSAP 3 and trusted runtime scripts strictly via local paths:
   - `<script src="/motion/gsap.min.js"></script>`
   - `<script src="/motion/canvloom-runtime.js"></script>`
   - `<script src="/motion/canvloom-primitives.js"></script>`
2. NEVER use external CDNs, `fetch()`, `XMLHttpRequest`, `setInterval`, `setTimeout`, or uncontrolled `Math.random()`. Respect strict `sandbox="allow-scripts"` (no `allow-same-origin`).
3. For procedural particles or grain, use `const rng = window.CanvloomMotion.createRng(SEED);`.
4. Build ONE paused master GSAP timeline (`const tl = gsap.timeline({ paused: true });`), add all scene animations at exact timestamps matching `MotionSpec.scenes`, and register it with:
   `window.CanvloomMotion.registerTimeline(tl, DURATION);`
   (Do NOT manually re-implement `requestAnimationFrame` or `postMessage` sync — `registerTimeline` handles deterministic `seek(t)`, playback, and frame capture automatically.)
5. Prefer verified helpers on `window.CanvloomPrimitives` (`splitTextReveal`, `maskReveal`, `drawSvgPath`, `countUp`, `cameraPush`, `explodeLayers`, `lightSweep`, `staggerCards`, `heroParallax`, `glowPulse`, `barChartGrow`, `wipeTransition`) combined with bespoke SVG/Canvas graphics.
