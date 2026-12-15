---
name: editorial-explainer
description: Information-first visual storytelling for knowledge explainers, historical maps/routes, scientific diagrams, and structured step-by-step walkthroughs.
stage: any
priority: domain
required: false
legacy_baseline: false
version: 1.0.0
license: MIT
tasks: [knowledge-explainer, app-feature-demo, pixel-explainer, web-portfolio-recap]
styles: [ink-knowledge, pixel-explainer, app-feature-demo]
tags: [explainer, knowledge, editorial, ink, paper, history, map, route, diagram, science, chart, data, timeline, infographic, walkthrough]
anti_triggers: [logo-only, festive]
tools: [gsap-svg, gsap-html, gsap-canvas]
---

# Editorial Knowledge & Information Design

## When To Use
- Science/knowledge explainers, historical timelines and map routes, paper-and-ink educational pieces, structured data stories, and step-by-step product walkthroughs.
- Do NOT apply to pure 5-second logo idents or abstract decorative bumpers.

## Executable Method
1. Structure the stage with a clear asymmetrical editorial split (e.g., 58/42 diagram-to-copy ratio) and generous margins so explanatory copy and visual diagrams never compete for the same pixels.
2. Reveal information progressively: show the guiding question or map/diagram skeleton first, then draw routes, causal arrows, or chart bars sequentially (`drawSvgPath`, `barChartGrow`, `countUp`) synchronized to concise 1-line captions.
3. Preserve visual anchors across beats (e.g., persistent timeline spine, map coordinate grid, or hairline editorial rules) so viewers always know where they are in the explanation.
4. Keep on-screen copy scannable: at most 1 short heading + 1-2 crisp callout phrases per beat, held settled for comfortable reading before transitioning.

## Anti-Patterns
- Never dump all map pins, arrows, and paragraphs onto frame 1 simultaneously.
- Never default to dark cyberpunk neon glows when warm editorial paper, archival maps, or crisp educational clarity fits the subject.
