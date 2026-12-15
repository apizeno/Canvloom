---
name: art-direction
description: Composition, typographic hierarchy, color harmony, negative space, and anti-cliche visual styling.
stage: planning
priority: core
required: true
legacy_baseline: true
version: 1.1.0
license: MIT
tags: [art, composition, typography, palette, layout, contrast, negative-space]
tools: [gsap-svg, gsap-html, gsap-canvas]
---

# Art Direction

## Workflow
1. Choose a cohesive 3-to-4 color palette tailored to the brief's subject (not automatically dark-neon-grid). Maintain strong contrast (>= 4.5:1 body, >= 3:1 display).
2. Enforce generous safe margins scaled to aspect ratio (typically 6%-8% viewport padding, wider vertical bands on 9:16) so no headline, badge, or SVG illustration clips.
3. Establish clear typographic scale: 1 bold focal headline (`clamp()`), 1 concise supporting line, and restrained micro-labels.
4. Build depth intentionally using layered geometry, crisp SVG linework, subtle texture/grain, or masked photography — keep supporting elements quiet so the focal subject dominates.

## Anti-Patterns
- Never stack overlapping floating badges over the main headline.
- Never rely on generic "glassmorphic dark card + grid" when the brief calls for editorial print, warm craft, minimalist Swiss typography, or bright product daylight.
