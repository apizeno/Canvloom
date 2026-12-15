#!/usr/bin/env python3
"""Run a no-provider browser smoke test through the real Canvloom workbench path."""

from __future__ import annotations

import os
import json
import socket
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright


ROOT = Path(__file__).resolve().parents[1]
FRONTEND = ROOT / "frontend"
LOCAL_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def wait_http(url: str, process: subprocess.Popen[str] | None = None, timeout: float = 45.0) -> None:
    deadline = time.monotonic() + timeout
    last_error = ""
    while time.monotonic() < deadline:
        try:
            with LOCAL_OPENER.open(url, timeout=2) as response:
                if response.status < 500:
                    return
        except (OSError, urllib.error.URLError) as error:
            last_error = str(error)
            if process is not None and process.poll() is not None:
                output = process.stdout.read() if process.stdout else ""
                raise RuntimeError(f"process exited while waiting for {url}: {output[-2000:]}")
        time.sleep(0.25)
    raise RuntimeError(f"timed out waiting for {url}: {last_error}")


def assert_port_available(port: int) -> None:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        if sock.connect_ex(("127.0.0.1", port)) == 0:
            raise RuntimeError(f"E2E port is already in use: {port}")


def stop_process(process: subprocess.Popen[str] | None) -> None:
    if process is None or process.poll() is not None:
        return
    if os.name == "nt":
        subprocess.run(
            ["taskkill", "/PID", str(process.pid), "/T", "/F"],
            check=False,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
        )
    else:
        process.terminate()
    try:
        process.wait(timeout=8)
    except subprocess.TimeoutExpired:
        process.kill()
        process.wait(timeout=8)


def main() -> int:
    go_bin = shutil.which("go")
    pnpm_bin = shutil.which("pnpm.cmd") or shutil.which("pnpm")
    if go_bin is None or pnpm_bin is None:
        raise RuntimeError("go and pnpm are required")

    backend_port = 18080
    frontend_port = 15173
    assert_port_available(backend_port)
    assert_port_available(frontend_port)

    with tempfile.TemporaryDirectory(prefix="canvloom-e2e-") as data_dir:
        data_path = Path(data_dir)
        db_path = data_path / "test.sqlite"
        assets_path = data_path / "assets"
        test_key = "e2e-test-master-key-do-not-use-outside-test"
        environment = {
            key: value for key, value in os.environ.items()
            if not key.startswith("CANVLOOM_")
        }
        environment.update(
            {
                "CANVLOOM_ENV": "test",
                "CANVLOOM_ADDR": f"127.0.0.1:{backend_port}",
                "CANVLOOM_DATA_DIR": data_dir,
                "CANVLOOM_DB_PATH": str(db_path),
                "CANVLOOM_ASSETS_DIR": str(assets_path),
                "CANVLOOM_MASTER_KEY": test_key,
                "CANVLOOM_STATIC_DIR": "",
                "CANVLOOM_ALLOWED_ORIGIN": f"http://127.0.0.1:{frontend_port}",
            }
        )
        server_binary = Path(data_dir) / ("canvloom-e2e.exe" if os.name == "nt" else "canvloom-e2e")
        subprocess.run(
            [go_bin, "build", "-o", str(server_binary), "./cmd/server"],
            cwd=ROOT,
            env=environment,
            check=True,
        )
        frontend_environment = environment.copy()
        frontend_environment["npm_config_frozen_lockfile"] = "true"
        frontend_environment["CANVLOOM_VITE_API_TARGET"] = f"http://127.0.0.1:{backend_port}"
        backend: subprocess.Popen[str] | None = None
        frontend: subprocess.Popen[str] | None = None
        backend_log = (data_path / "backend.log").open("w", encoding="utf-8")
        frontend_log = (data_path / "frontend.log").open("w", encoding="utf-8")
        try:
            backend = subprocess.Popen(
                [str(server_binary)], cwd=ROOT, env=environment,
                stdout=backend_log, stderr=subprocess.STDOUT, text=True,
            )
            frontend = subprocess.Popen(
                [pnpm_bin, "exec", "vite", "--host", "127.0.0.1", "--strictPort", "--port", str(frontend_port)],
                cwd=FRONTEND, env=frontend_environment,
                stdout=frontend_log, stderr=subprocess.STDOUT, text=True,
            )
            wait_http(f"http://127.0.0.1:{backend_port}/api/v1/health", backend)
            wait_http(f"http://127.0.0.1:{frontend_port}/", frontend)
            if backend.poll() is not None or frontend.poll() is not None:
                raise RuntimeError("the E2E-owned server or Vite process exited before the browser run")
            with sync_playwright() as playwright:
                browser = playwright.chromium.launch(headless=True)
                page = browser.new_page(viewport={"width": 1280, "height": 720})
                errors: list[str] = []
                page.on("pageerror", lambda error: errors.append(error.message))
                page.goto(f"http://127.0.0.1:{frontend_port}/", wait_until="domcontentloaded", timeout=30_000)
                page.wait_for_timeout(750)
                health = page.evaluate(
                    """async () => {
                      const response = await fetch('/api/v1/health');
                      return await response.json();
                    }"""
                )
                if health.get("status") != "ok":
                    raise RuntimeError(f"health check failed: {health}")
                providers = page.evaluate(
                    """async () => (await (await fetch('/api/v1/providers')).json()).providers"""
                )
                if providers:
                    raise RuntimeError("E2E server did not start with an isolated empty provider database")
                if not db_path.exists() or not assets_path.exists():
                    raise RuntimeError("E2E server did not use its isolated database and assets paths")

                manifest = page.evaluate(
                    """async () => {
                      const response = await fetch('/motion/examples/manifest.json');
                      return await response.json();
                    }"""
                )
                if len(manifest.get("examples", [])) != 8:
                    raise RuntimeError("expected eight bundled Motion examples")

                example = page.evaluate(
                    """async () => {
                      const response = await fetch('/motion/examples/generated/3d-product-explainer.html');
                      return await response.text();
                    }"""
                )
                spec = page.evaluate(
                    """async () => {
                      const response = await fetch('/motion/examples/generated/3d-product-explainer.json');
                      return (await response.json()).spec;
                    }"""
                )
                result = page.evaluate(
                    """async ({html, spec}) => {
                      const {captureMotionKeyframes, exportMotionVideo} =
                        await import('/src/features/motion/motionExporter.ts');
                      const keyframes = await captureMotionKeyframes({
                        html, durationSec: 8, aspectRatio: '16:9', spec,
                      });
                      const exported = await exportMotionVideo({
                        html, durationSec: 8, aspectRatio: '16:9',
                        title: 'e2e-smoke', profile: '540p24',
                      });
                      return {
                        keyframes: keyframes.length,
                        format: exported.format,
                        width: exported.width,
                        height: exported.height,
                        fps: exported.fps,
                        durationSec: exported.durationSec,
                        downloadUrl: exported.downloadUrl,
                      };
                    }""",
                    {"html": example, "spec": spec},
                )
                expected_result = {
                    "keyframes": 6, "format": "mp4", "width": 960,
                    "height": 540, "fps": 24, "durationSec": 8,
                }
                if any(result.get(key) != value for key, value in expected_result.items()):
                    raise RuntimeError(f"unexpected Motion E2E result: {result}")
                if shutil.which("ffprobe") is None:
                    raise RuntimeError("ffprobe is required to verify the exported MP4")
                video_url = f"http://127.0.0.1:{frontend_port}{result['downloadUrl']}"
                with tempfile.TemporaryDirectory() as video_dir:
                    video_path = Path(video_dir) / "export.mp4"
                    video_path.write_bytes(LOCAL_OPENER.open(video_url, timeout=20).read())
                    if video_path.stat().st_size < 1024:
                        raise RuntimeError(f"exported MP4 response is unexpectedly small: {video_path.stat().st_size}")
                    probe = subprocess.run(
                        [
                            "ffprobe", "-v", "error", "-select_streams", "v:0",
                            "-show_entries", "stream=codec_name,width,height,r_frame_rate",
                            "-of", "json", str(video_path),
                        ],
                        check=False,
                        capture_output=True,
                        text=True,
                    )
                    if probe.returncode != 0:
                        raise RuntimeError(f"ffprobe failed: {probe.stderr}")
                    stream = json.loads(probe.stdout)["streams"][0]
                    expected_stream = {
                        "codec_name": "h264", "width": 960, "height": 540,
                        "r_frame_rate": "24/1",
                    }
                    if any(stream.get(key) != value for key, value in expected_stream.items()):
                        raise RuntimeError(f"unexpected MP4 stream: {stream}")
                    # Verify decoded MP4 frames are non-blank and exhibit real motion across time.
                    if shutil.which("ffmpeg") is None:
                        raise RuntimeError("ffmpeg is required to verify decoded MP4 frame content")
                    frame_start = Path(video_dir) / "frame_start.rgb"
                    frame_mid = Path(video_dir) / "frame_mid.rgb"
                    frame_end = Path(video_dir) / "frame_end.rgb"
                    subprocess.run(
                        ["ffmpeg", "-y", "-v", "error", "-i", str(video_path),
                         "-vf", "select=eq(n\\,0),scale=160:90", "-vframes", "1",
                         "-f", "rawvideo", "-pix_fmt", "rgb24", str(frame_start)],
                        check=True,
                    )
                    subprocess.run(
                        ["ffmpeg", "-y", "-v", "error", "-i", str(video_path),
                         "-vf", "select=eq(n\\,60),scale=160:90", "-vframes", "1",
                         "-f", "rawvideo", "-pix_fmt", "rgb24", str(frame_mid)],
                        check=True,
                    )
                    subprocess.run(
                        ["ffmpeg", "-y", "-v", "error", "-sseof", "-0.1", "-i", str(video_path),
                         "-vf", "scale=160:90", "-vframes", "1",
                         "-f", "rawvideo", "-pix_fmt", "rgb24", str(frame_end)],
                        check=True,
                    )
                    b_start, b_mid, b_end = (
                        frame_start.read_bytes(), frame_mid.read_bytes(), frame_end.read_bytes()
                    )
                    if not b_start or len(b_start) != len(b_mid) or len(b_start) != len(b_end):
                        raise RuntimeError("decoded MP4 frames have unexpected byte length")
                    luma = [0.299 * b_mid[i] + 0.587 * b_mid[i + 1] + 0.114 * b_mid[i + 2] for i in range(0, len(b_mid), 3)]
                    mean_luma = sum(luma) / len(luma)
                    stddev_luma = (sum((v - mean_luma) ** 2 for v in luma) / len(luma)) ** 0.5
                    motion_delta = max(
                        sum(abs(a - b) for a, b in zip(b_start, b_mid)) / len(b_start),
                        sum(abs(a - b) for a, b in zip(b_start, b_end)) / len(b_start),
                    )
                    if stddev_luma < 3.0 or motion_delta < 1.0:
                        raise RuntimeError(
                            f"exported MP4 frame content appears blank or static (stddev={stddev_luma:.2f}, delta={motion_delta:.2f})"
                        )
                if errors:
                    raise RuntimeError(f"browser errors: {errors}")
                page.close()
                browser.close()
            # Run Style DNA responsive UI regression suite against the already-running frontend
            import test_motion_style_dna_ui
            style_dna_summary = test_motion_style_dna_ui.run_suite(f"http://127.0.0.1:{frontend_port}", None)
            if not style_dna_summary.get("passed"):
                raise RuntimeError(f"Style DNA UI regression failed: {style_dna_summary.get('failures')}")
        finally:
            stop_process(frontend)
            stop_process(backend)
            backend_log.close()
            frontend_log.close()
    print("Canvloom browser E2E smoke: PASS (representative Motion example only)")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as error:
        print(f"Canvloom browser E2E smoke: FAIL: {error}", file=sys.stderr)
        raise SystemExit(1)
