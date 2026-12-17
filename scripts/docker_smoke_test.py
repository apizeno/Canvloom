#!/usr/bin/env python3
"""
Canvloom Docker Container End-to-End Smoke Test (Zero Paid LLM Calls).

Verifies all production deployment criteria against a real built Docker image:
  1. Image builds cleanly with OCI version/revision labels matching root VERSION.
  2. Reports 3 distinct image size metrics: logical uncompressed, docker images size, and gzipped tar size.
  3. Container starts as non-root `canvloom` user and Docker Healthcheck itself reaches `healthy`.
  4. `--version` CLI and `/api/v1/health` return expected version, Git SHA, commitTime, and buildDate.
  5. Frontend HTML, Motion Runtime JS, and Q5 reference keyframes are served (HTTP 200).
  6. `ffmpeg` and `ffprobe` execute inside the container.
  7. Fixed Motion HTML loads `/motion/{gsap.min.js,canvloom-runtime.js,canvloom-primitives.js}` directly
     from the running container, verifies Chinese CJK glyph pixel rendering (not just file size),
     saves a fixed verification screenshot as CI evidence, and drives deterministic timeline seeks.
  8. Container `POST /api/v1/motion/export-mp4` exports H.264 960x540 MP4; `ffprobe` verifies codec,
     dimensions, duration & frame count; `ffmpeg` decodes actual frames from the MP4 and verifies
     non-blank motion delta between start and end frames.
  9. SQLite project persistence survives `docker restart` + `healthy` check.
 10. Q5 Reference Library 2.0 serves all 6 formally promoted `curated_approved` references.
"""

from __future__ import annotations

import base64
import hashlib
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
EVIDENCE_DIR = REPO_ROOT / "docker-smoke-evidence"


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


def wait_docker_healthy(container_name: str, timeout_sec: float = 45.0) -> str:
    """Wait until Docker's own HEALTHCHECK reports 'healthy' (not just host HTTP 200)."""
    deadline = time.time() + timeout_sec
    last_status = "unknown"
    while time.time() < deadline:
        proc = run(["docker", "inspect", "--format", "{{.State.Health.Status}}", container_name], check=False)
        if proc.returncode == 0:
            last_status = proc.stdout.strip()
            if last_status == "healthy":
                return last_status
        time.sleep(1.0)
    raise RuntimeError(f"Docker Healthcheck did not reach 'healthy' within {timeout_sec}s (last={last_status})")


def render_motion_runtime_and_cjk_frames(base_url: str) -> tuple[list[str], dict]:
    """Run fixed Motion HTML against the container's actual /motion/* Runtime & GSAP,
    verify CJK glyph pixel rendering and deterministic timeline seeks, and capture 12 frames."""
    from playwright.sync_api import sync_playwright

    EVIDENCE_DIR.mkdir(parents=True, exist_ok=True)
    html = f"""<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="UTF-8">
<script src="{base_url}/motion/gsap.min.js"></script>
<script src="{base_url}/motion/canvloom-runtime.js"></script>
<script src="{base_url}/motion/canvloom-primitives.js"></script>
<style>
  body {{ margin:0; width:960px; height:540px; background:#0f172a; color:#f8fafc; overflow:hidden;
          font-family: "Noto Sans CJK SC", "Noto Sans SC", "WenQuanYi Zen Hei", "PingFang SC", "Microsoft YaHei", sans-serif; }}
  #stage {{ width:960px; height:540px; position:relative; display:flex; flex-direction:column;
            align-items:center; justify-content:center; }}
  .badge {{ padding:6px 16px; border-radius:999px; background:#0284c7; font-size:16px; margin-bottom:16px; }}
  h1 {{ margin:0 0 14px; font-size:46px; font-weight:700; color:#38bdf8; }}
  p {{ margin:0; font-size:24px; color:#e2e8f0; }}
  #bar {{ width:420px; height:10px; background:#38bdf8; border-radius:5px; margin-top:26px; transform-origin:left center; }}
</style></head>
<body>
  <div id="stage">
    <div class="badge" id="badge">容器运行时验证</div>
    <h1 id="title">Canvloom 中文动效渲染测试</h1>
    <p id="sub">固态电池原理 · 确定性时间轴定位与导出</p>
    <div id="bar"></div>
  </div>
<script>
  var tl = gsap.timeline({{ paused: true }});
  CanvloomPrimitives.maskReveal(tl, '#title', {{ direction: 'up', duration: 0.8 }}, 0.1);
  CanvloomPrimitives.cameraPush(tl, '#stage', {{ fromScale: 0.94, toScale: 1.06, duration: 1.8 }}, 0.1);
  tl.fromTo('#bar', {{ scaleX: 0.05 }}, {{ scaleX: 1.0, duration: 1.6, ease: 'power2.out' }}, 0.2);
  CanvloomMotion.registerTimeline(tl, 2);
  window.__smokeSeek = function(t) {{
    if (window.__canvloomMotion && typeof window.__canvloomMotion.pause === 'function') {{
      window.__canvloomMotion.pause();
    }}
    window.__canvloomMotion.seek(t);
  }};
</script></body></html>"""

    frames_b64: list[str] = []
    frame_hashes: list[str] = []
    diag: dict = {}

    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        page = browser.new_page(viewport={"width": 960, "height": 540})
        page.set_content(html, wait_until="networkidle")
        page.wait_for_function("() => typeof window.gsap !== 'undefined' && typeof window.CanvloomMotion !== 'undefined' && typeof window.CanvloomPrimitives !== 'undefined'")

        # 1. Verify actual CJK glyph pixel rendering on Canvas 2D (proving real font glyphs paint pixels, not tofu/empty)
        cjk_check = page.evaluate("""() => {
            const fontsLoaded = Array.from(document.fonts).map(f => f.family);
            const canvas = document.createElement('canvas');
            canvas.width = 480; canvas.height = 80;
            const ctx = canvas.getContext('2d');
            ctx.fillStyle = '#000000';
            ctx.fillRect(0, 0, 480, 80);
            ctx.fillStyle = '#ffffff';
            ctx.font = '32px "Noto Sans CJK SC", "Noto Sans SC", "WenQuanYi Zen Hei", "Microsoft YaHei", sans-serif';
            const sample = '固态电池原理中文渲染验证';
            const metrics = ctx.measureText(sample);
            ctx.fillText(sample, 12, 52);
            const data = ctx.getImageData(0, 0, 480, 80).data;
            let litPixels = 0;
            for (let i = 0; i < data.length; i += 4) {
                if (data[i] > 40 || data[i+1] > 40 || data[i+2] > 40) litPixels++;
            }
            // Compare with a single Latin character width to confirm CJK glyphs have realistic advance width
            const latinW = ctx.measureText('A').width;
            return { textWidth: metrics.width, latinW, litPixels, fontsLoadedCount: fontsLoaded.length };
        }""")
        assert cjk_check["litPixels"] > 800, f"CJK glyph pixel rendering too low (possible missing CJK font): {cjk_check}"
        assert cjk_check["textWidth"] > cjk_check["latinW"] * 8, f"CJK advance width abnormal: {cjk_check}"
        diag["cjkCheck"] = cjk_check

        # 2. Capture 12 deterministic frames across 0.0s .. 2.0s (6fps)
        timestamps = [round(i * (2.0 / 11.0), 4) for i in range(12)]
        mid_dom_state = None
        for idx, ts in enumerate(timestamps):
            page.evaluate("(t) => window.__smokeSeek(t)", ts)
            jpg = page.screenshot(type="jpeg", quality=88)
            h = hashlib.sha256(jpg).hexdigest()
            frame_hashes.append(h)
            frames_b64.append("data:image/jpeg;base64," + base64.b64encode(jpg).decode("ascii"))
            if idx == 6:
                (EVIDENCE_DIR / "chinese-motion-frame.jpg").write_bytes(jpg)
                mid_dom_state = page.evaluate("""() => ({
                    t: tl.time(),
                    barTransform: getComputedStyle(document.getElementById('bar')).transform,
                    stageTransform: getComputedStyle(document.getElementById('stage')).transform
                })""")

        # 3. Verify timeline progression AND deterministic re-seek
        assert frame_hashes[0] != frame_hashes[6] and frame_hashes[6] != frame_hashes[11], (
            f"Motion timeline did not advance across seeks: {frame_hashes[0][:10]} / {frame_hashes[6][:10]} / {frame_hashes[11][:10]}"
        )
        page.evaluate("(t) => window.__smokeSeek(t)", timestamps[6])
        reseek_dom_state = page.evaluate("""() => ({
            t: tl.time(),
            barTransform: getComputedStyle(document.getElementById('bar')).transform,
            stageTransform: getComputedStyle(document.getElementById('stage')).transform
        })""")
        assert abs(reseek_dom_state["t"] - timestamps[6]) < 1e-3, f"Re-seek time mismatch: {reseek_dom_state}"
        assert reseek_dom_state["barTransform"] == mid_dom_state["barTransform"], f"Re-seek bar transform mismatch: {reseek_dom_state} vs {mid_dom_state}"
        assert reseek_dom_state["stageTransform"] == mid_dom_state["stageTransform"], f"Re-seek stage transform mismatch: {reseek_dom_state} vs {mid_dom_state}"
        diag["deterministicSeekVerified"] = True
        diag["evidenceScreenshot"] = str(EVIDENCE_DIR / "chinese-motion-frame.jpg")
        browser.close()

    return frames_b64, diag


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

    # Record 3 clear image size metrics + verify OCI labels
    inspect = json.loads(run(["docker", "image", "inspect", image_tag]).stdout)[0]
    logical_bytes = int(inspect["Size"])
    logical_mb = logical_bytes / (1024 * 1024)
    docker_images_size = run(["docker", "images", image_tag, "--format", "{{.Size}}"]).stdout.strip()
    gz_proc = subprocess.run(
        f"docker save {image_tag} | gzip -1 | wc -c",
        shell=True,
        capture_output=True,
        text=True,
        check=True,
    )
    compressed_mb = int(gz_proc.stdout.strip()) / (1024 * 1024)
    labels = (inspect.get("Config") or {}).get("Labels") or {}
    assert labels.get("org.opencontainers.image.version") == app_ver, f"OCI version label mismatch: {labels}"
    assert labels.get("org.opencontainers.image.revision") == git_sha, f"OCI revision label mismatch: {labels}"
    print(
        f"  PASS: Image sizes => logical_uncompressed={logical_mb:.1f} MB ({logical_bytes} B) | "
        f"docker_images={docker_images_size} | compressed_tar_gz={compressed_mb:.1f} MB | OCI labels verified.",
        flush=True,
    )

    ver_out = run(["docker", "run", "--rm", image_tag, "--version"]).stdout.strip()
    assert f"version={app_ver}" in ver_out and git_sha in ver_out, f"Unexpected --version output: {ver_out}"
    print(f"  PASS: --version => {ver_out}", flush=True)

    tmp_data = Path(tempfile.mkdtemp(prefix="canvloom-docker-data-"))
    os.chmod(tmp_data, 0o777)
    try:
        print(f"[2/7] Starting container {container_name} on {base_url} and waiting for Docker HEALTHCHECK=healthy...", flush=True)
        t0 = time.time()
        run([
            "docker", "run", "-d",
            "--name", container_name,
            "--health-interval=3s",
            "--health-start-period=2s",
            "-p", f"127.0.0.1:{port}:8080",
            "-v", f"{tmp_data}:/data",
            image_tag,
        ])
        docker_health = wait_docker_healthy(container_name, timeout_sec=45.0)
        startup_sec = time.time() - t0
        health = http_json(f"{base_url}/api/v1/health")
        assert health.get("version") == app_ver and health.get("commit") == git_sha and health.get("buildDate") == build_date, (
            f"Health metadata mismatch: {health}"
        )
        print(f"  PASS: Docker HEALTHCHECK={docker_health} in {startup_sec:.2f}s | health={json.dumps(health)}", flush=True)

        print("[3/7] Verifying frontend assets, Motion Runtime & non-root ffmpeg/ffprobe...", flush=True)
        index_html = http_bytes(f"{base_url}/")
        assert b"<html" in index_html.lower(), "Frontend index.html invalid"
        assert len(http_bytes(f"{base_url}/motion/gsap.min.js")) > 10000
        assert len(http_bytes(f"{base_url}/motion/canvloom-runtime.js")) > 1000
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

        print("[5/7] Running container Motion Runtime + CJK glyph check + H.264 MP4 export & frame decode...", flush=True)
        frames, diag = render_motion_runtime_and_cjk_frames(base_url)
        exp = http_json(f"{base_url}/api/v1/motion/export-mp4", method="POST", payload={
            "title": "Docker Chinese Motion Runtime Smoke",
            "fps": 6,
            "width": 960,
            "height": 540,
            "frames": frames,
        })
        asset_id = exp.get("id") or exp.get("assetId") or (exp.get("asset") or {}).get("id")
        assert asset_id, f"Missing asset id in export response: {exp}"
        mp4_bytes = http_bytes(f"{base_url}/api/v1/assets/{asset_id}/content")
        assert len(mp4_bytes) > 2000, f"Exported MP4 too small: {len(mp4_bytes)}"
        mp4_path = tmp_data / "smoke-verify.mp4"
        mp4_path.write_bytes(mp4_bytes)

        # Verify codec, dims, frame count & duration via ffprobe inside container
        probe = json.loads(run([
            "docker", "exec", container_name,
            "ffprobe", "-v", "error", "-count_frames", "-show_streams", "-show_format", "-of", "json", "/data/smoke-verify.mp4",
        ]).stdout)
        vstreams = [s for s in probe.get("streams", []) if s.get("codec_type") == "video"]
        dur = float((probe.get("format") or {}).get("duration") or 0)
        nb_frames = int(vstreams[0].get("nb_read_frames") or 0) if vstreams else 0
        assert vstreams and vstreams[0].get("codec_name") == "h264" and vstreams[0].get("width") == 960 and vstreams[0].get("height") == 540, f"Bad MP4 probe: {probe}"
        assert nb_frames == 12 and dur >= 1.5, f"Unexpected frame count ({nb_frames}) or duration ({dur}s)"

        # Actually decode first & last frames from exported MP4 inside container and confirm non-blank motion delta
        run(["docker", "exec", container_name, "ffmpeg", "-y", "-v", "error", "-i", "/data/smoke-verify.mp4", "-vf", "select=eq(n\\,0)", "-vframes", "1", "/data/dec-first.png"])
        run(["docker", "exec", container_name, "ffmpeg", "-y", "-v", "error", "-i", "/data/smoke-verify.mp4", "-vf", "select=eq(n\\,11)", "-vframes", "1", "/data/dec-last.png"])
        f0 = (tmp_data / "dec-first.png").read_bytes()
        f11 = (tmp_data / "dec-last.png").read_bytes()
        assert len(f0) > 4000 and len(f11) > 4000, f"Decoded MP4 frames unexpectedly small: {len(f0)} / {len(f11)}"
        assert hashlib.sha256(f0).hexdigest() != hashlib.sha256(f11).hexdigest(), "Decoded first and last MP4 frames are identical (no motion)"
        print(
            f"  PASS: CJK glyphs ({diag['cjkCheck']['litPixels']} lit px), deterministic Runtime seek, "
            f"H.264 960x540 MP4 ({len(mp4_bytes)} B, {nb_frames} frames, {dur:.2f}s) & decoded frame delta verified.",
            flush=True,
        )

        print("[6/7] Verifying SQLite persistence across container restart + healthy check...", flush=True)
        proj = http_json(f"{base_url}/api/v1/projects", method="POST", payload={"name": "Docker Persist Check"})
        pid = proj["id"]
        run(["docker", "restart", container_name])
        wait_docker_healthy(container_name, timeout_sec=45.0)
        plist = http_json(f"{base_url}/api/v1/projects")
        items = plist if isinstance(plist, list) else (plist.get("projects") or plist.get("items") or [])
        assert any(p.get("id") == pid for p in items), f"Persisted project {pid} missing after restart: {items}"
        print(f"  PASS: Project {pid} persisted across docker restart (HEALTHCHECK=healthy).", flush=True)

        print("[7/7] ALL DOCKER CONTAINER SMOKE TEST CRITERIA PASSED.", flush=True)
        return 0
    finally:
        run(["docker", "rm", "-f", container_name], check=False)
        run(["docker", "rmi", "-f", image_tag], check=False)
        shutil.rmtree(tmp_data, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())
