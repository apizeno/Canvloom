---
name: brand-typography
description: High-craft editorial and modernist brand storytelling, kinetic typography hierarchy, geometric transitions, and ceremonial lockups.
stage: any
priority: domain
required: false
legacy_baseline: false
version: 1.0.0
license: MIT
tasks: [brand-narrative, logo-intro, card-product-show, festive-card, web-portfolio-recap]
styles: [minimal-brand, black-gold-corp, logo-sweep-intro, card-product-show]
tags: [brand, typography, minimal, swiss, magazine, keynote, luxury, logo, narrative, geometric, festive, greeting, poster, headline]
anti_triggers: [pixel, hardware-cutaway]
tools: [gsap-html, gsap-svg]
---

# Brand Storytelling & Kinetic Typography

## When To Use
- Brand films, Swiss minimalist narratives, executive obsidian-gold keynotes, magazine-style brand showcases, logo idents, and festive greeting cards.
- Do NOT apply to technical hardware cutaways or retro pixel-art explainers.

## Executable Method
1. Treat typography as the primary architectural sculpture: pair an oversized display headline (`clamp()` sized for zero clipping) with restrained subhead and hairline accent geometry.
2. Choreograph word/line entrances with directional masked reveals (`maskReveal`, `splitTextReveal`) and physical deceleration (`expo.out`), reserving specular `lightSweep` strictly for hero marks or gold/metallic highlights.
3. Drive scene progression through geometric continuity (color-block wipes via `wipeTransition`, scale-through focal shapes, or aligned baseline anchors) so every act feels part of one cohesive film.
4. Resolve with a clean, balanced brand lockup held steady for the final 15%-20% of the timeline (minimum ~0.9s).

## Anti-Patterns
- Never clutter a brand piece with generic SaaS dashboard widgets or unmotivated floating particles.
- Never distort uploaded brand logos or place low-contrast text directly across bright/busy shapes without a tonal scrim.
