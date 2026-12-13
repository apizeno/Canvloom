# Canvloom scripts

## Q0 benchmark

`motion_q0_benchmark.py` archives the frozen Motion examples and can run explicitly authorized live samples. Archive mode copies source HTML and metadata before rendering. Live mode requires a configured provider, channel and positive budget argument. It never creates provider credentials.

`motion_q0_blind_pack.py` creates an anonymous reviewer packet from a completed report. Keep `coordinator-key.json` private and send only the `reviewer` directory to reviewers.

`test_motion_q0.py` checks tracked Q0 configuration, reports, security boundaries and source artifact declarations. It does not claim real model generation or human review.

## Browser E2E

`e2e_smoke.py` starts an isolated Go server and Vite development server, opens the real workbench in Chromium, checks the health endpoint and one representative Motion example (`3d-product-explainer`), then uses the product `motionExporter.ts` path for keyframes and MP4 export. It uses no provider and no paid model. It does not cover all eight examples or every mixed HTML/SVG scene. Install `requirements-dev.txt` and Chromium first.

```powershell
python -m pip install -r requirements-dev.txt
python -m playwright install chromium
python scripts/e2e_smoke.py
```

All scripts use fresh output or temporary directories. Do not point them at production data. Large media, browser traces and test databases belong under ignored `data/` paths.
