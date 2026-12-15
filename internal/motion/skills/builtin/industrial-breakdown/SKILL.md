---
name: industrial-breakdown
description: Precision isometric/layered hardware cutaway, mechanical separation choreography, material shading, and anchored SVG callout leader lines.
stage: any
priority: domain
required: false
legacy_baseline: false
version: 1.0.0
license: MIT
tasks: [3d-product-explainer, miniature-diorama]
styles: [3d-product-explainer]
tags: [3d, exploded, hardware, mechanical, cutaway, isometric, optical, lens, chip, battery, architecture, diorama, layers, callout]
anti_triggers: [pixel, retro, festive, greeting, logo-only]
tools: [gsap-svg, gsap-html]
---

# Industrial Breakdown & Spatial Layering

## When To Use
- Exploded product architecture, hardware cutaways (optics, processors, batteries, enclosures), mechanical principle explainers, or layered isometric dioramas.
- Do NOT apply to flat logo idents, retro pixel art, or festive greeting cards.

## Executable Method
1. Construct the hero assembly inside a dedicated centered-left SVG `<g id="assembly">` with explicit z-ordered sub-layers (`layer-top`, `layer-mid`, `layer-base`) sharing a consistent isometric projection angle (`~30deg`) and material tonal hierarchy (metallic rim highlights, matte core shadows, subtle specular edges).
2. Establish the assembled silhouette first, then separate layers sequentially along a single vertical/isometric axis using `CanvloomPrimitives.explodeLayers` or staggered `y` tweens with mechanical deceleration (`power3.out`).
3. Anchor every technical callout with a crisp SVG elbow leader line (`CanvloomPrimitives.drawSvgPath`) starting from a visible node dot on the target layer and terminating in a dedicated non-overlapping label column inside the 7% safe margin.
4. Spotlight one subsystem at a time (dim non-active layers to `opacity: 0.42`) before reassembling cleanly for the final title lockup.

## Anti-Patterns
- Never claim real WebGL 3D shaders when rendering 2D SVG/CSS geometry; achieve honest depth via layered silhouettes, contact shadows, and parallax.
- Never let leader lines cross over headline text or stack callout labels at overlapping Y coordinates.
