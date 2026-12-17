# Third-Party Notices and License Boundaries

Canvloom's original source code, documentation, and original Q5 procedural motion reference cases are licensed under the **MIT License** (see [LICENSE](LICENSE)), except where explicitly noted below for bundled third-party components.

Last verified: **2026-12-15**

---

## 1. Bundled Third-Party Runtime

### GSAP (GreenSock Animation Platform) — `v3.15.1`
- **Bundled file**: `frontend/public/motion/gsap.min.js`
- **Upstream**: https://gsap.com / https://github.com/greensock/GSAP
- **Copyright**: `Copyright 2026, GreenSock. All rights reserved.`
- **License**: **Standard "No Charge" GSAP License** (administered by Webflow) — **NOT MIT**.
- **Summary of terms**:
  - Free for commercial and non-commercial use without paid membership or auth keys.
  - **Restriction**: May not be used to build a visual, no-code animation builder or tool that competes directly with Webflow's animation capabilities, nor reverse-engineered to create a competing product.
  - Original copyright and license header inside `gsap.min.js` is preserved verbatim.
- **Maintainer compliance note**: Including this notice does not waive product-scope terms. Canvloom's current scope is a local-first AI programmatic motion & multimodal canvas workbench; if future milestones introduce a visual no-code animation editor, maintainers should confirm licensing applicability directly with GreenSock/Webflow.

---

## 2. Upstream Projects Audited (Not Bundled as Runtimes in Q5)

Full license audit is maintained in [docs/motion-quality/Q5-third-party-license-audit.md](docs/motion-quality/Q5-third-party-license-audit.md):

- **HyperFrames** (`https://github.com/heygen-com/hyperframes`, Apache-2.0): Studied conceptually; not bundled.
- **GSAP Skills** (`https://github.com/greensock/gsap-skills`, MIT for skill markdown): Studied for GSAP best practices; not redistributed verbatim.
- **Remotion / Remotion Skills** (`https://github.com/remotion-dev/skills`, proprietary commercial Company/Automators license for Remotion core): **Not bundled and not copied**.
- **Motion Canvas** (`https://github.com/motion-canvas/motion-canvas`, v3.17.2, MIT): Studied conceptually; not bundled.
- **Three.js** (`https://github.com/mrdoob/three.js`, r187, MIT code / heterogeneous third-party example assets): **Not bundled in Q5**; example assets are never redistributed without per-asset license verification.
- **PixiJS** (`https://github.com/pixijs/pixijs`, v8.23.0, MIT): **Not bundled in Q5**.

---

## 3. Original Canvloom Motion Reference Cases & Legacy Text Blueprints

- **Q5 Original Candidate/Curated Cases** (`frontend/public/motion/references/`): 100% original procedural HTML/SVG/CSS/Canvas implementations authored for Canvloom under the **MIT License**, using system font fallbacks and zero external network assets.
- **Legacy M4 Text Blueprints** (`internal/motion/resources/cases.go`, 12 `text_blueprint` entries): Retain their original M4 metadata tag (`Apache-2.0`) with no external upstream assets attached.
