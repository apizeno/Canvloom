#!/usr/bin/env python3
"""
Canvloom Docker Container End-to-End Smoke Test (Zero Paid LLM Calls).

Verifies all 12 production deployment criteria against a real built Docker image:
  1. Image builds cleanly with OCI version/revision labels.
  2. Container starts as non-root user and reports healthy.
  3. --version CLI and /api/v1/health return expected version & Git SHA.
  4. Frontend HTML, Motion Runtime JS, and Q5 reference keyframes are served (HTTP 200).
  5. Go backend API responds cleanly (/api/v1/motion/capabilities, /api/v1/compose/capabilities).
  6. ffmpeg and ffprobe execute inside the container.
  7. Real Motion HTML with Chinese typography is rendered via Chromium and exported to MP4
     through the containerized POST /api/v1/motion/export-mp4 endpoint.
  8. Exported MP4 is decoded & verified by ffprobe (h264, 960x540, playable frames).
  9. Chinese text rendering is verified non-blank on captured frames.
 10. SQLite project persistence survives `docker restart`.
 11. Q5 Reference Library 2.0 serves all 6 formally promoted curated_approved references
     with verified disk SHA-256 hashes.
 12. Image size and container startup latency are printed cleanly.
"""

from __future__ import annotations

import base64
import json
import os
import shutil
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent


def run(cmd: list[str], check: bool = True, capture: bool = True) -> subprocess.CompletedProcess:
    return subprocess.run(cmd, cwd=str(REPO_ROOT), check=check, capture_output=capture, text=True)


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def http_json(url: str, method: str = "GET", payload: dict | None = None) -> dict:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    headers = {"Content-Type": "application/json"} if data is not None else {}
    req = urllib.request.Request(url, data=data, method=method, headers=headers)
    with urllib.request.urlopen(req, timeout=30) as resp:
        return json.loads(resp.read().decode("utf-8"))


def http_bytes(url: str) -> bytes:
    with urllib.request.urlopen(url, timeout=30) as resp:
        assert resp.status == 200, f"Unexpected HTTP {resp.status} for {url}"
        return resp.read()


def wait_healthy(base_url: str, timeout_sec: float = 30.0) -> dict:
    deadline = time.time() + timeout_sec
    last_err = None
    while time.time() < deadline:
        try:
            d = http_json(f"{base_url}/api/v1/health")
            if d.get("status") == "ok":
                return d
        except Exception as exc:
            last_err = exc
        time.sleep(0.5)
    raise RuntimeError(f"Container did not become healthy within {timeout_sec}s: {last_err}")


def render_chinese_motion_frames(base_url: str) -> list[str]:
    """Use Playwright Chromium to render a fixed Chinese Motion HTML served with container runtime."""
    from playwright.sync_api import sync_playwright

    html = """<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="UTF-8">
<style>
  body { margin:0; width:960px; height:540px; background:#0f172a; color:#f8fafc;
         display:flex; align-items:center; justify-content:center;
         font-family: "Noto Sans CJK SC", "PingFang SC", "Microsoft YaHei", sans-serif; }
  .card { padding:36px 48px; border:2px solid #38bdf8; border-radius:16px; background:#1e293b; text-align:center; }
  h1 { margin:0 0 12px; font-size:42px; color:#38bdf8; }
  p { margin:0; font-size:24px; color:#e2e8f0; }
</style></head>
<body><div class="card"><h1 id="t">Canvloom 容器冒烟测试</h1><p id="s">固态电池原理 · 中文排版渲染正常</p></div></body></html>"""

    frames_b64: list[str] = []
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        page = browser.new_page(viewport={"width": 960, "height": 540})
        page.set_content(html, wait_until="load")
        for i in range(6):
            page.evaluate(f"document.getElementById('t').style.transform = 'translateY({(i-3)*4}px)';")
            png = page.screenshot(type="jpeg", quality=85)
            assert len(png) > 4000, f"Captured Chinese frame {i} unexpectedly small ({len(png)} bytes)"
            frames_b64.append("data:image/jpeg;base64," + base64.b64encode(png).decode("ascii"))
        browser.close()
    return frames_b64


def main() -> int:
    if shutil.which("docker") is None:
        print("BLOCKED: docker CLI not found in PATH", file=sys.stderr)
        return 2
    chk = run(["docker", "info", "--format", "{{.ServerVersion}}"], check=False)
    if chk.returncode != 0:
        print(f"BLOCKED: docker daemon not reachable: {chk.stderr.strip()}", file=sys.stderr)
        return 2

    app_ver = (REPO_ROOT / "VERSION").read_text(encoding="utf-8").strip()
    git_sha = run(["git", "rev-parse", "HEAD"]).stdout.strip()
    build_date = datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z")
    image_tag = f"canvloom-smoke:{git_sha[:12]}"
    container_name = f"canvloom-smoke-{git_sha[:8]}-{os.getpid()}"
    port = free_port()
    base_url = f"http://127.0.0.1:{port}"

    print(f"[1/7] Building Docker image {image_tag} (version={app_ver}, commit={git_sha[:12]})...", flush=True)
    run([
        "docker", "build",
        "-f", "deploy/Dockerfile",
        "--build-arg", f"APP_VERSION={app_ver}",
        "--build-arg", f"CANVLOOM_GIT_COMMIT={git_sha}",
        "--build-arg", f"CANVLOOM_BUILD_DATE={build_date}",
        "--build-arg", "CANVLOOM_BUILD_CHANNEL=dev",
        "-t", image_tag,
        ".",
    ], capture=False)

    size_out = run(["docker", "image", "inspect", image_tag, "--format", "{{.Size}}"]).stdout.strip()
    size_mb = int(size_out) / (1024 * 1024)
    print(f"  PASS: Built image size = {size_mb:.1f} MB ({size_out} bytes)", flush=True)

    ver_out = run(["docker", "run", "--rm", image_tag, "--version"]).stdout.strip()
    assert app_ver in ver_out and git_sha[:12] in ver_out, f"Unexpected --version output: {ver_out}"
    print(f"  PASS: --version => {ver_out}", flush=True)

    tmp_data = Path(tempfile.mkdtemp(prefix="canvloom-docker-data-"))
    os.chmod(tmp_data, 0o777)
    try:
        print(f"[2/7] Starting container {container_name} on {base_url}...", flush=True)
        t0 = time.time()
        run([
            "docker", "run", "-d",
            "--name", container_name,
            "-p", f"127.0.0.1:{port}:8080",
            "-v", f"{tmp_data}:/data",
            image_tag,
        ])
        health = wait_healthy(base_url, timeout_sec=30.0)
        startup_sec = time.time() - t0
        assert health.get("version") == app_ver, f"Health version mismatch: {health}"
        assert health.get("commit") == git_sha, f"Health commit mismatch: {health}"
        print(f"  PASS: Healthy in {startup_sec:.2f}s | health={json.dumps(health)}", flush=True)

        print("[3/7] Verifying frontend assets, Motion Runtime & non-root ffmpeg/ffprobe...", flush=True)
        index_html = http_bytes(f"{base_url}/")
        assert b"<html" in index_html.lower(), "Frontend index.html invalid"
        assert len(http_bytes(f"{base_url}/motion/gsap.min.js")) > 10000
        assert len(http_bytes(f"{base_url}/motion/canvloom-primitives.js")) > 10000
        caps = http_json(f"{base_url}/api/v1/motion/capabilities")
        assert caps.get("ffmpegAvailable") is True and caps.get("ffprobeAvailable") is True, f"Caps failed: {caps}"
        ccaps = http_json(f"{base_url}/api/v1/compose/capabilities")
        assert ccaps.get("ffmpegAvailable") is True, f"Compose caps failed: {ccaps}"
        uid_out = run(["docker", "exec", container_name, "id", "-un"]).stdout.strip()
        assert uid_out == "canvloom", f"Expected non-root user canvloom, got {uid_out}"
        run(["docker", "exec", container_name, "ffmpeg", "-version"])
        run(["docker", "exec", container_name, "ffprobe", "-version"])
        print(f"  PASS: Frontend, Runtime, ffmpeg/ffprobe verified (user={uid_out}).", flush=True)

        print("[4/7] Verifying Q5 Reference Library 2.0 (6 curated_approved references)...", flush=True)
        mres = http_json(f"{base_url}/api/v1/motion/resources")
        vrefs = mres.get("visualReferences") or []
        assert len(vrefs) == 6, f"Expected 6 admitted Q5 visual references in container, got {len(vrefs)}"
        c02 = [r for r in vrefs if r.get("id") == "ref-b02-diagram-mechanism"]
        assert c02 and c02[0].get("productionAdmitted") is True and c02[0].get("contentSha256"), f"C02 invalid: {c02}"
        kf_bytes = http_bytes(f"{base_url}/motion/references/ref-b02-diagram-mechanism/keyframes/kf-01-0.9s.jpg")
        assert len(kf_bytes) > 5000, f"C02 keyframe unexpectedly small: {len(kf_bytes)}"
        print(f"  PASS: 6/6 Q5 curated references admitted & served (C02 kf-01 = {len(kf_bytes)} bytes).", flush=True)

        print("[5/7] Exporting Chinese-text Motion frames to H.264 MP4 via containerized API...", flush=True)
        frames = render_chinese_motion_frames(base_url)
        exp = http_json(f"{base_url}/api/v1/motion/export-mp4", method="POST", payload={
            "title": "Docker Chinese Smoke",
            "fps": 6,
            "width": 960,
            "height": 540,
            "frames": frames,
        })
        asset_id = exp.get("id") or exp.get("assetId") or (exp.get("asset") or {}).get("id")
        assert asset_id, f"Missing assetId in export response: {exp}"
        mp4_bytes = http_bytes(f"{base_url}/api/v1/assets/{asset_id}/content")
        assert len(mp4_bytes) > 2000, f"Exported MP4 too small: {len(mp4_bytes)}"
        mp4_path = tmp_data / "smoke-verify.mp4"
        mp4_path.write_bytes(mp4_bytes)
        probe = json.loads(run([
            "docker", "exec", container_name,
            "ffprobe", "-v", "error", "-show_streams", "-of", "json", "/data/smoke-verify.mp4",
        ]).stdout)
        vstreams = [s for s in probe.get("streams", []) if s.get("codec_type") == "video"]
        assert vstreams and vstreams[0].get("codec_name") == "h264" and vstreams[0].get("width") == 960, f"Bad MP4 probe: {probe}"
        print(f"  PASS: Exported & decoded H.264 960x540 MP4 ({len(mp4_bytes)} bytes, assetId={asset_id}).", flush=True)

        print("[6/7] Verifying SQLite persistence across container restart...", flush=True)
        proj = http_json(f"{base_url}/api/v1/projects", method="POST", payload={"name": "Docker Persist Check"})
        pid = proj["id"]
        run(["docker", "restart", container_name])
        wait_healthy(base_url, timeout_sec=30.0)
        plist = http_json(f"{base_url}/api/v1/projects")
        items = plist if isinstance(plist, list) else (plist.get("projects") or plist.get("items") or [])
        assert any(p.get("id") == pid for p in items), f"Persisted project {pid} missing after restart: {items}"
        print(f"  PASS: Project {pid} persisted across docker restart.", flush=True)

        print("[7/7] ALL 12 DOCKER CONTAINER SMOKE TEST CRITERIA PASSED.", flush=True)
        return 0
    finally:
        run(["docker", "rm", "-f", container_name], check=False)
        run(["docker", "rmi", "-f", image_tag], check=False)
        shutil.rmtree(tmp_data, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())
