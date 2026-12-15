---
name: motion-design
description: Physical motion choreography, easing curves, anticipation, stagger rhythm, and continuous scene transitions.
stage: implementing
priority: core
required: true
legacy_baseline: true
version: 1.1.0
license: MIT
tags: [motion, easing, rhythm, transitions, choreography, stagger]
tools: [gsap-svg, gsap-html, gsap-canvas]
---

# Motion Design

## Workflow
1. Choreograph every major entrance with anticipation, primary movement, and settle using physical GSAP eases (`expo.out`, `power4.out`, `back.out(1.4)`, `power3.inOut`). Avoid robotic `linear` movement except for continuous slow camera drift or orbital rotation.
2. Stagger related items (`0.06s-0.15s`) so the eye tracks a clear focal path instead of everything popping simultaneously.
3. Connect adjacent scenes with continuous motion bridges (clip-path wipe, scale-through zoom, matching shape morph, or directional exit/enter) rather than abrupt blank cuts.
4. Hold key headlines and data callouts long enough for comfortable human reading (scaled to duration, typically `1.2s-1.8s` fully settled).
