---
name: motion-director
description: Creative direction, visual narrative structure, and scene-by-scene storyboarding for motion graphics.
stage: planning
priority: core
required: true
legacy_baseline: true
version: 1.1.0
license: MIT
tags: [director, storyboard, narrative, concept, pacing, scenes]
tools: [gsap-svg, gsap-html, gsap-canvas]
---

# Motion Director

## Workflow
1. Identify the core subject, emotional tone, and single most memorable visual metaphor for the brief.
2. Break the total duration into purposeful narrative beats scaled to duration (Hook -> Reveal -> Elaboration -> Climax/Resolve) with exact non-overlapping `[start, end]` timestamps.
3. Give every scene a distinct visual state and camera intent (`dolly-in`, `pan-left`, `orbit`, `focus-shift`, `pull-back`) rather than keeping one static screen for the whole duration.
4. Respect user constraints strictly (aspect ratio, language, brand logo, specified colors, or copy).

## Anti-Patterns
- Never default to generic web-app SaaS dashboard cards or glowing purple boxes unless the user explicitly asks for UI cards.
- Never cram multiple paragraphs of small text onto one screen; keep copy punchy and readable within its visible window.
