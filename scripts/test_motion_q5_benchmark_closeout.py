#!/usr/bin/env python3
"""
Q5 PR #47 Closeout End-to-End Verification (Zero Paid Calls):
  1. Real Mock OpenAI HTTP Server + Real Go Canvloom Server + Real Chromium + Real FFmpeg
  2. Verifies --model override actually changes the HTTP request JSON 'model' sent to upstream
     for two distinct models (mock-gpt-6.2-sol vs mock-gemini-4-neon)
  3. Verifies --resume strictly rejects config drift (model, visualReferencesEnabled,
     q5PrimitivesEnabled, runtimeSha256)
  4. Verifies runtimePrimitivesEvidence (effectivelyAnimated vs degraded) & FFmpeg MP4 export
  5. Verifies G0 q5PrimitiveContamination detection when LLM unexpectedly calls a Q5 primitive
"""
from __future__ import annotations

import json
import os
import socket
import subprocess
import sys
import tempfile
import threading
import time
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
BENCH = ROOT / "scripts" / "motion_q0_benchmark.py"

MOCK_SPEC = json.dumps({
    "schemaVersion": "1.0",
    "title": "Mock Closeout Motion",
    "intent": {"type": "product-explainer", "objective": "Explain module", "audience": "engineers"},
    "canvas": {"width": 960, "height": 540, "fps": 60, "duration": 8},
    "seed": 2026,
    "artDirection": {"concept": "clean studio", "palette": ["#F4F2EB", "#182A34", "#006B65"], "typography": "sans", "composition": "left-right", "motionLanguage": "crisp"},
    "scenes": [
        {"id": "s01", "start": 0, "end": 4, "purpose": "establish", "visual": "hero housing", "camera": "static", "engine": "gsap-svg", "primitives": ["maskReveal"], "transition": "continuous"},
        {"id": "s02", "start": 4, "end": 8, "purpose": "detail", "visual": "layered detail", "camera": "push", "engine": "gsap-svg", "primitives": ["cameraPush"], "transition": "hold"},
    ],
})

CLEAN_HTML = """<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="UTF-8"><title>Clean G0</title>
<style>html,body{margin:0;width:960px;height:540px;background:#F4F2EB;overflow:hidden;}</style>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script src="/motion/canvloom-primitives.js"></script>
</head><body>
<div id="rig" style="width:960px;height:540px;display:flex;align-items:center;justify-content:center;">
  <div id="card" style="width:360px;height:200px;background:#182A34;color:#F4F2EB;border-radius:16px;display:flex;align-items:center;justify-content:center;font-size:32px;font-weight:700;">CLEAN G0</div>
</div>
<script>
var tl = gsap.timeline({ paused: true });
CanvloomPrimitives.maskReveal(tl, '#card', 0.2, { direction: 'up', duration: 0.8 });
CanvloomPrimitives.cameraPush(tl, '#rig', 0.5, { fromScale: 1.0, toScale: 1.06, x: 10, duration: 3.0 });
CanvloomPrimitives.glowPulse(tl, '#does-not-exist', 1.0, { duration: 1.0 });
CanvloomMotion.registerTimeline(tl, 8);
</script></body></html>"""

CONTAMINATED_G0_HTML = """<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="UTF-8"><title>Contaminated G0</title>
<style>html,body{margin:0;width:960px;height:540px;background:#F4F2EB;overflow:hidden;}</style>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script src="/motion/canvloom-primitives.js"></script>
</head><body>
<svg id="stage" viewBox="0 0 960 540" width="960" height="540">
  <rect width="960" height="540" fill="#F4F2EB"/>
  <g id="shell"><rect x="280" y="180" width="400" height="160" rx="14" fill="#182A34"/></g>
</svg>
<script>
var tl = gsap.timeline({ paused: true });
CanvloomPrimitives.stagedExplode(tl, { housingSelector: '#shell', layers: [{ selector: '#shell', dy: -30 }], assembledHold: 0.5 }, 0.1);
CanvloomMotion.registerTimeline(tl, 8);
</script></body></html>"""


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def api_json(base: str, method: str, path: str, payload: dict | None = None) -> dict:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(base + path, data=data, method=method, headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=15) as resp:
        return json.loads(resp.read().decode("utf-8"))


def main() -> int:
    captured_requests: list[dict] = []
    mode_state = {"contaminated": False}
    lock = threading.Lock()

    class MockOpenAIHandler(BaseHTTPRequestHandler):
        def log_message(self, fmt, *args):
            pass

        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            raw = self.rfile.read(length).decode("utf-8")
            body = json.loads(raw)
            with lock:
                captured_requests.append(body)
                req_model = body.get("model", "unknown-mock")
                # Determine planning vs implementing by system prompt content
                sys_msg = ""
                for m in body.get("messages", []):
                    if m.get("role") == "system":
                        sys_msg += str(m.get("content", ""))
                is_impl = "HTML" in sys_msg or "MotionSpec" in str(body.get("messages", [])[-1].get("content", ""))
                if is_impl and "MotionSpec" in str(body.get("messages", [])[-1].get("content", "")):
                    content = CONTAMINATED_G0_HTML if mode_state["contaminated"] else CLEAN_HTML
                else:
                    content = MOCK_SPEC

            chunk = {
                "id": "chatcmpl-closeout",
                "model": req_model,
                "choices": [{"index": 0, "finish_reason": "stop", "delta": {"role": "assistant", "content": content}}],
                "usage": {"prompt_tokens": 420, "completion_tokens": 260, "total_tokens": 680},
            }
            payload = f"data: {json.dumps(chunk)}\n\ndata: [DONE]\n\n".encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Content-Length", str(len(payload)))
            self.end_headers()
            self.wfile.write(payload)

    mock_port = free_port()
    mock_srv = ThreadingHTTPServer(("127.0.0.1", mock_port), MockOpenAIHandler)
    t_mock = threading.Thread(target=mock_srv.serve_forever, daemon=True)
    t_mock.start()

    go_port = free_port()
    vite_port = free_port()
    go_base = f"http://127.0.0.1:{go_port}"
    vite_base = f"http://127.0.0.1:{vite_port}"

    with tempfile.TemporaryDirectory() as tmpdir:
        tmp = Path(tmpdir)
        bin_ext = ".exe" if os.name == "nt" else ""
        bin_path = tmp / f"canvloom-test{bin_ext}"
        subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)

        env = os.environ.copy()
        env["CANVLOOM_ADDR"] = f"127.0.0.1:{go_port}"
        env["CANVLOOM_DATA_DIR"] = str(tmp / "data")
        env["CANVLOOM_STATIC_DIR"] = str(ROOT / "frontend" / "dist")
        env["CANVLOOM_MOTION_REFERENCES_DIR"] = str(ROOT / "frontend" / "public" / "motion" / "references")
        env["CANVLOOM_ALLOW_PRIVATE_NETWORK_UPSTREAM"] = "1"
        go_proc = subprocess.Popen([str(bin_path)], cwd=ROOT, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)

        # Start lightweight Vite dev server (for /src/features/motion/motionExporter.ts) proxying /api -> go_base
        vite_env = os.environ.copy()
        vite_env["CANVLOOM_VITE_API_TARGET"] = go_base
        vite_cmd = ["pnpm", "exec", "vite", "--host", "127.0.0.1", "--port", str(vite_port), "--strictPort"]
        vite_proc = subprocess.Popen(
            vite_cmd, cwd=ROOT / "frontend", env=vite_env,
            shell=(os.name == "nt"), stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
        )

        try:
            # Wait for Go server & Vite
            for _ in range(40):
                try:
                    api_json(go_base, "GET", "/api/v1/health")
                    break
                except Exception:
                    time.sleep(0.3)
            else:
                raise RuntimeError("Go server did not become healthy")

            for _ in range(40):
                try:
                    urllib.request.urlopen(vite_base + "/", timeout=2)
                    break
                except Exception:
                    time.sleep(0.3)
            else:
                raise RuntimeError("Vite dev server did not become ready")

            # Register mock provider + openai.chat channel pointing to mock_srv
            prov = api_json(go_base, "POST", "/api/v1/providers", {
                "name": "mock-upstream",
                "baseUrl": f"http://127.0.0.1:{mock_port}",
                "apiKey": "sk-mock-secret-key",
                "enabled": True,
                "channels": [{"protocolType": "openai.chat", "baseUrlMode": "root", "timeoutMs": 60000, "enabled": True}],
            })
            prov_id = prov["id"]
            chan_id = [ch["id"] for ch in prov["channels"] if ch["protocolType"] == "openai.chat"][0]

            def run_bench(out_dir: Path, model_name: str, extra_args: list[str]):
                cmd = [
                    sys.executable, str(BENCH), "live",
                    "--out", str(out_dir),
                    "--origin", vite_base,
                    "--api-base", go_base,
                    "--provider", prov_id,
                    "--channel", chan_id,
                    "--model", model_name,
                    "--mode", "standard",
                    "--disable-quality-loop",
                    "--disable-task-routing",
                    "--disable-creative-design",
                    "--disable-visual-references",
                    "--disable-q5-primitives",
                    "--sample-ids", "B01-01",
                    "--approved-budget-usd", "1.0",
                    "--allow-runtime-drift",
                ] + extra_args
                return subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True)

            # 1. Run Model A: mock-gpt-6.2-sol (clean G0)
            print("[1/4] Running benchmark with --model mock-gpt-6.2-sol (clean G0)...")
            out_a = tmp / "run-gpt"
            r_a = run_bench(out_a, "mock-gpt-6.2-sol", [])
            if r_a.returncode != 0:
                rep_dbg = (out_a / "report.json").read_text(encoding="utf-8") if (out_a / "report.json").exists() else ""
                raise AssertionError(f"Run A failed (rc={r_a.returncode}):\nSTDOUT: {r_a.stdout}\nSTDERR: {r_a.stderr}\nREPORT: {rep_dbg[:1200]}")
            rep_a = json.loads((out_a / "report.json").read_text(encoding="utf-8"))
            assert rep_a["runConfig"]["model"] == "mock-gpt-6.2-sol"
            assert rep_a["runConfig"]["visualReferencesEnabled"] is False
            assert rep_a["runConfig"]["q5PrimitivesEnabled"] is False
            assert len(rep_a["runConfig"]["runtimeSha256"]) == 3
            s_a = rep_a["samples"][0]
            assert s_a["render"]["status"] == "succeeded", f"MP4 render failed: {s_a['render']}"
            assert s_a["modelRouting"]["modelRequested"] == "mock-gpt-6.2-sol"
            assert s_a["modelRouting"]["modelReturned"] == "mock-gpt-6.2-sol"
            assert s_a["modelRouting"]["modelIdentityStatus"] == "matched"
            pa = s_a["primitiveAudit"]
            assert "maskReveal" in pa["primitivesEffectivelyAnimated"] and "cameraPush" in pa["primitivesEffectivelyAnimated"], f"Missing animated primitives: {pa}"
            assert "glowPulse" in pa["primitivesDegradedInRuntime"] and "glowPulse" not in pa["primitivesEffectivelyAnimated"], f"Empty-target glowPulse wrongly counted as animated: {pa}"
            assert pa["q5PrimitiveContamination"] is False
            print("  PASS: Model A HTTP routing, MP4 export, runtimePrimitivesEvidence & empty-target guard verified.")

            # 2. Run Model B: mock-gemini-4-neon (and test G0 Q5 primitive contamination detection!)
            print("[2/4] Running benchmark with --model mock-gemini-4-neon (testing distinct model HTTP payload + G0 contamination flag)...")
            mode_state["contaminated"] = True
            out_b = tmp / "run-gemini"
            r_b = run_bench(out_b, "mock-gemini-4-neon", [])
            assert r_b.returncode == 0, f"Run B failed:\nSTDOUT: {r_b.stdout}\nSTDERR: {r_b.stderr}"
            rep_b = json.loads((out_b / "report.json").read_text(encoding="utf-8"))
            s_b = rep_b["samples"][0]
            assert s_b["modelRouting"]["modelRequested"] == "mock-gemini-4-neon"
            assert s_b["modelRouting"]["modelReturned"] == "mock-gemini-4-neon"
            assert s_b["primitiveAudit"]["q5PrimitiveContamination"] is True, f"Expected G0 contamination flag=True: {s_b['primitiveAudit']}"
            assert "stagedExplode" in s_b["primitiveAudit"]["q5ContaminationDetail"]

            # Verify BOTH distinct model IDs actually entered real upstream HTTP requests!
            seen_models = {req.get("model") for req in captured_requests}
            assert {"mock-gpt-6.2-sol", "mock-gemini-4-neon"}.issubset(seen_models), f"Mock upstream did not receive both model IDs: {seen_models}"
            print(f"  PASS: Upstream mock HTTP server actually received both distinct models: {sorted(seen_models)} + G0 contamination flagged.")

            # 3. Verify --resume config drift guards (model, visualReferences, q5Primitives, runtimeSha256)
            print("[3/4] Testing --resume configuration drift guards...")
            for label, drift_model, drift_flags in [
                ("model-drift", "mock-gemini-4-neon", ["--resume"]),
                ("visref-drift", "mock-gpt-6.2-sol", ["--resume", "--enable-visual-references"]),
                ("q5prim-drift", "mock-gpt-6.2-sol", ["--resume", "--enable-q5-primitives"]),
            ]:
                # Note: override disable flags cleanly for drift tests
                cmd = [
                    sys.executable, str(BENCH), "live",
                    "--out", str(out_a), "--origin", vite_base, "--api-base", go_base,
                    "--provider", prov_id, "--channel", chan_id,
                    "--model", drift_model, "--mode", "standard",
                    "--disable-quality-loop", "--disable-task-routing", "--disable-creative-design",
                    "--sample-ids", "B01-01", "--approved-budget-usd", "1.0", "--allow-runtime-drift",
                ] + drift_flags
                res = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True)
                assert res.returncode != 0 and "resume configuration drift detected" in (res.stderr + res.stdout), (
                    f"{label} should have been rejected by --resume drift guard! rc={res.returncode} out={res.stdout} err={res.stderr}"
                )

            # Tamper runtimeSha256 in report.json and confirm --resume rejects it
            tampered = json.loads((out_a / "report.json").read_text(encoding="utf-8"))
            tampered["runConfig"]["runtimeSha256"]["canvloom-primitives.js"] = "0" * 64
            (out_a / "report.json").write_text(json.dumps(tampered), encoding="utf-8")
            r_rt = run_bench(out_a, "mock-gpt-6.2-sol", ["--resume"])
            assert r_rt.returncode != 0 and "resume configuration drift detected" in (r_rt.stderr + r_rt.stdout), "runtimeSha256 drift not rejected!"
            print("  PASS: All 4 --resume drift checks (model, visualReferences, q5Primitives, runtimeSha256) rejected drift cleanly.")

            # 4. Verify strict visual-reference preflight (both positive live pass AND zero-call abort on stale references)
            print("[4/5] Testing strict --enable-visual-references preflight (positive pass + stale-manifest zero-call abort)...")
            mode_state["contaminated"] = False
            out_g1_ok = tmp / "run-g1-preflight-ok"
            cmd_g1_ok = [
                sys.executable, str(BENCH), "live",
                "--out", str(out_g1_ok), "--origin", vite_base, "--api-base", go_base,
                "--provider", prov_id, "--channel", chan_id,
                "--model", "mock-gpt-6.2-sol", "--mode", "standard",
                "--disable-quality-loop", "--disable-task-routing", "--disable-creative-design",
                "--enable-visual-references", "--disable-q5-primitives",
                "--sample-ids", "B02-01", "--approved-budget-usd", "1.0", "--allow-runtime-drift",
            ]
            r_g1_ok = subprocess.run(cmd_g1_ok, cwd=ROOT, capture_output=True, text=True)
            assert r_g1_ok.returncode == 0, f"G1 preflight positive run failed:\nSTDOUT: {r_g1_ok.stdout}\nSTDERR: {r_g1_ok.stderr}"
            rep_g1 = json.loads((out_g1_ok / "report.json").read_text(encoding="utf-8"))
            vpf = rep_g1.get("visualReferencePreflight") or {}
            assert vpf.get("passed") is True and vpf.get("admittedCount", 0) >= 6, f"Expected passed preflight with >=6 admitted refs: {vpf}"
            b02_match = (vpf.get("matchedByTask") or {}).get("B02-01") or {}
            assert b02_match.get("referenceId") == "ref-b02-diagram-mechanism" and b02_match.get("verifiedKeyframeBytes", 0) > 500, f"Unexpected B02 match: {b02_match}"

            # Negative test: start a Go server with a stale/tampered references dir and confirm abort BEFORE any LLM call
            stale_static = tmp / "stale-static"
            stale_ref_root = stale_static / "motion" / "references"
            stale_ref_dir = stale_ref_root / "ref-b02-diagram-mechanism"
            stale_ref_dir.mkdir(parents=True, exist_ok=True)
            (stale_ref_root / "index.json").write_text(json.dumps({"references": ["ref-b02-diagram-mechanism"]}), encoding="utf-8")
            stale_manifest = json.loads((ROOT / "frontend" / "public" / "motion" / "references" / "ref-b02-diagram-mechanism" / "manifest.json").read_text(encoding="utf-8"))
            stale_manifest["contentSha256"] = "0" * 64
            (stale_ref_dir / "manifest.json").write_text(json.dumps(stale_manifest), encoding="utf-8")

            stale_port = free_port()
            stale_base = f"http://127.0.0.1:{stale_port}"
            stale_env = os.environ.copy()
            stale_env["CANVLOOM_ADDR"] = f"127.0.0.1:{stale_port}"
            stale_env["CANVLOOM_DATA_DIR"] = str(tmp / "stale-go-data")
            stale_env["CANVLOOM_STATIC_DIR"] = str(stale_static)
            stale_env["CANVLOOM_MOTION_REFERENCES_DIR"] = str(stale_static / "motion" / "references")
            stale_env["CANVLOOM_ALLOW_PRIVATE_NETWORK_UPSTREAM"] = "1"
            stale_proc = subprocess.Popen([str(bin_path)], cwd=ROOT, env=stale_env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            try:
                for _ in range(40):
                    try:
                        api_json(stale_base, "GET", "/api/v1/health")
                        break
                    except Exception:
                        time.sleep(0.3)
                else:
                    raise RuntimeError("Stale Go server did not become healthy")
                stale_prov = api_json(stale_base, "POST", "/api/v1/providers", {
                    "name": "stale-mock-provider",
                    "baseUrl": f"http://127.0.0.1:{mock_port}",
                    "apiKey": "sk-test-mock-key-0000",
                    "enabled": True,
                    "channels": [{"protocolType": "openai.chat", "baseUrlMode": "root", "timeoutMs": 30000, "enabled": True}],
                })
                stale_prov_id = stale_prov["id"]
                stale_chan_id = stale_prov["channels"][0]["id"]
                calls_before = len(captured_requests)
                out_g1_fail = tmp / "run-g1-preflight-fail"
                cmd_g1_fail = [
                    sys.executable, str(BENCH), "live",
                    "--out", str(out_g1_fail), "--origin", vite_base, "--api-base", stale_base,
                    "--provider", stale_prov_id, "--channel", stale_chan_id,
                    "--model", "mock-gpt-6.2-sol", "--mode", "standard",
                    "--disable-quality-loop", "--disable-task-routing", "--disable-creative-design",
                    "--enable-visual-references", "--disable-q5-primitives",
                    "--sample-ids", "B02-01", "--approved-budget-usd", "1.0", "--allow-runtime-drift",
                ]
                r_g1_fail = subprocess.run(cmd_g1_fail, cwd=ROOT, capture_output=True, text=True)
                assert r_g1_fail.returncode != 0 and "Strict visual reference preflight failed before any paid call" in (r_g1_fail.stderr + r_g1_fail.stdout), (
                    f"Stale references were NOT blocked by strict preflight! rc={r_g1_fail.returncode} out={r_g1_fail.stdout} err={r_g1_fail.stderr}"
                )
                assert len(captured_requests) == calls_before, f"Expected ZERO LLM calls after strict preflight failure, got {len(captured_requests) - calls_before}"
            finally:
                stale_proc.terminate()
                try:
                    stale_proc.wait(timeout=5)
                except Exception:
                    stale_proc.kill()
            print("  PASS: Strict visual-reference preflight passed on fresh assets and blocked stale manifest with ZERO LLM calls.")

            print("[5/5] ALL Q5 PR #47 CLOSEOUT END-TO-END CHECKS PASSED.")
            return 0
        finally:
            go_proc.terminate()
            vite_proc.terminate()
            mock_srv.shutdown()
            for p in (go_proc, vite_proc):
                try:
                    p.wait(timeout=5)
                except Exception:
                    p.kill()


if __name__ == "__main__":
    sys.exit(main())
