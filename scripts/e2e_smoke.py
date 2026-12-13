#!/usr/bin/env python3
"""Run a no-provider browser smoke test through the real Canvloom workbench path."""

from __future__ import annotations

import os
import json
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


def wait_http(url: str, timeout: float = 45.0) -> None:
    deadline = time.monotonic() + timeout
    last_error = ""
    while time.monotonic() < deadline:
        try:
            with urllib.request.urlopen(url, timeout=2) as response:
                if response.status < 500:
                    return
        except (OSError, urllib.error.URLError) as error:
            last_error = str(error)
        time.sleep(0.25)
    raise RuntimeError(f"timed out waiting for {url}: {last_error}")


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

    with tempfile.TemporaryDirectory(prefix="canvloom-e2e-") as data_dir:
        environment = os.environ.copy()
        environment.update(
            {
                "CANVLOOM_ADDR": "127.0.0.1:18080",
                "CANVLOOM_DATA_DIR": data_dir,
                "CANVLOOM_ALLOWED_ORIGIN": "http://127.0.0.1:15173",
            }
        )
        server_binary = Path(data_dir) / ("canvloom-e2e.exe" if os.name == "nt" else "canvloom-e2e")
        subprocess.run(
            [go_bin, "build", "-o", str(server_binary), "./cmd/server"],
            cwd=ROOT,
            env=environment,
            check=True,
        )
        backend = subprocess.Popen(
            [str(server_binary)],
            cwd=ROOT,
            env=environment,
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            text=True,
        )
        frontend_environment = environment.copy()
        frontend_environment["npm_config_frozen_lockfile"] = "true"
        frontend_environment["CANVLOOM_VITE_API_TARGET"] = "http://127.0.0.1:18080"
        frontend = subprocess.Popen(
            [pnpm_bin, "exec", "vite", "--host", "127.0.0.1", "--strictPort", "--port", "15173"],
            cwd=FRONTEND,
            env=frontend_environment,
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            text=True,
        )
        try:
            wait_http("http://127.0.0.1:18080/api/v1/health")
            wait_http("http://127.0.0.1:15173/")
            with sync_playwright() as playwright:
                browser = playwright.chromium.launch(headless=True)
                page = browser.new_page(viewport={"width": 1280, "height": 720})
                errors: list[str] = []
                page.on("pageerror", lambda error: errors.append(error.message))
                page.goto("http://127.0.0.1:15173/", wait_until="domcontentloaded", timeout=30_000)
                page.wait_for_timeout(750)
                health = page.evaluate(
                    """async () => {
                      const response = await fetch('/api/v1/health');
                      return await response.json();
                    }"""
                )
                if health.get("status") != "ok":
                    raise RuntimeError(f"health check failed: {health}")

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
                video_url = f"http://127.0.0.1:15173{result['downloadUrl']}"
                with tempfile.TemporaryDirectory() as video_dir:
                    video_path = Path(video_dir) / "export.mp4"
                    video_path.write_bytes(urllib.request.urlopen(video_url, timeout=20).read())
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
                if errors:
                    raise RuntimeError(f"browser errors: {errors}")
                page.close()
                browser.close()
        finally:
            stop_process(frontend)
            stop_process(backend)
    print("Canvloom browser E2E smoke: PASS")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as error:
        print(f"Canvloom browser E2E smoke: FAIL: {error}", file=sys.stderr)
        raise SystemExit(1)
