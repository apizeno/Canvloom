#!/usr/bin/env python3
"""Q7 M5 & M6 Real Motion Studio Browser Production UI E2E (Zero Paid Calls, Zero PIL).

Verifies against the REAL release frontend/dist served by Canvloom Go server:
  1. Ordinary 2D user flow: Q6 & Q7 experimental toggles are ALL OFF by default (Static Compatibility).
  2. Progressive disclosure: expanding `q7-experimental-panel` reveals Q7-A/Q7-B/Three.js toggles
     and `blender-extension-panel` showing honest `Host Admin Required` status & guidance (never auto-installs).
  3. Host-admin permission check: `POST /api/v1/extensions/blender/install` returns 403 when host-admin gate is off.
"""

from __future__ import annotations

import json
import os
import shutil
import socket
import subprocess
import tempfile
import time
import urllib.error
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
DIST_DIR = ROOT / "frontend" / "dist"
_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def find_free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def http_json(url: str, method: str = "GET", payload: dict | None = None) -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    try:
        with _NO_PROXY_OPENER.open(req, timeout=15) as resp:
            raw = resp.read().decode("utf-8", errors="replace")
            return resp.status, json.loads(raw) if raw.strip() else {}
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        try:
            return e.code, json.loads(raw) if raw.strip() else {}
        except Exception:
            return e.code, {"raw": raw}


def main():
    if not (DIST_DIR / "index.html").is_file():
        raise RuntimeError("frontend/dist/index.html missing; run `cd frontend && pnpm build` first")

    tmp_dir = Path(tempfile.mkdtemp(prefix="canvloom-m5m6-ui-"))
    bin_path = tmp_dir / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
    subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)

    port = find_free_port()
    env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
    env.update({
        "CANVLOOM_ENV": "test",
        "CANVLOOM_ADDR": f"127.0.0.1:{port}",
        "CANVLOOM_DATA_DIR": str(tmp_dir / "data"),
        "CANVLOOM_DB_PATH": str(tmp_dir / "data" / "canvloom.db"),
        "CANVLOOM_ASSETS_DIR": str(tmp_dir / "data" / "assets"),
        "CANVLOOM_STATIC_DIR": str(DIST_DIR),
        "CANVLOOM_MASTER_KEY": "m5m6-ui-e2e-key",
    })
    log_f = open(tmp_dir / "server.log", "w", encoding="utf-8")
    proc = subprocess.Popen([str(bin_path)], cwd=ROOT, env=env, stdout=log_f, stderr=subprocess.STDOUT, text=True)
    base_url = f"http://127.0.0.1:{port}"
    try:
        for _ in range(40):
            try:
                st, _ = http_json(f"{base_url}/api/v1/health")
                if st == 200:
                    break
            except Exception:
                pass
            time.sleep(0.25)

        # Verify default-off Blender extension install returns 403
        st_i, _ = http_json(f"{base_url}/api/v1/extensions/blender/install", "POST", {"confirmed": True})
        if st_i != 403:
            raise AssertionError(f"Expected 403 for default-off Blender install, got {st_i}")

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            page = browser.new_page(viewport={"width": 1440, "height": 900})
            page.goto(base_url, wait_until="networkidle")

            # Navigate to Motion Studio tab/view (supports both zh and en locales)
            for label in ("Motion", "动效"):
                btn = page.locator("header button, nav button, button").filter(has_text=label).first
                if btn.count() > 0:
                    btn.click()
                    break
            page.locator('[data-testid="motion-toolbar"]').wait_for(state="visible", timeout=15000)

            # Under the IA refactor, Q7 & Blender controls are hidden by default inside Advanced Settings
            assert page.locator('[data-testid="q7-experimental-panel"]').count() == 0, (
                "Q7 experimental panel must be collapsed inside Advanced Settings by default"
            )
            adv_toggle = page.locator('[data-testid="motion-advanced-settings-toggle"]')
            adv_toggle.scroll_into_view_if_needed()
            adv_toggle.click()

            q7_details = page.locator('[data-testid="q7-experimental-panel"]')
            q7_details.scroll_into_view_if_needed()
            q7_details.wait_for(state="visible", timeout=15000)
            # Expand Q7 progressive panel
            q7_details.locator("summary").click()

            sf_checked = page.locator('[data-testid="q7-styleframe-toggle"]').is_checked()
            as_checked = page.locator('[data-testid="q7-assets-toggle"]').is_checked()
            th_checked = page.locator('[data-testid="q7-three-toggle"]').is_checked()
            if sf_checked or as_checked or th_checked:
                raise AssertionError(f"Q7 toggles MUST be OFF by default: sf={sf_checked} as={as_checked} th={th_checked}")

            auth_notice = page.locator('[data-testid="q7-auth-boundary-notice"]')
            auth_notice.wait_for(state="visible", timeout=10000)
            notice_text = auth_notice.inner_text()
            if ("显式授权" not in notice_text) and ("explicitly check" not in notice_text):
                raise AssertionError(f"Expected Q7-A/Q7-B explicit authorization boundary notice, got: {notice_text!r}")

            ext_panel = page.locator('[data-testid="blender-extension-panel"]')
            ext_panel.wait_for(state="visible", timeout=10000)
            guidance = page.locator('[data-testid="blender-admin-guidance"]')
            guidance.wait_for(state="visible", timeout=10000)
            # Install button must NOT be shown when host-admin gate is OFF
            if page.locator('[data-testid="blender-install-btn"]').count() != 0:
                raise AssertionError("Blender install button must not be exposed when host-admin gate is disabled")

            browser.close()

        print(json.dumps({
            "verdict": "PASS",
            "milestone": "Q7 M5/M6 Studio UI E2E",
            "q7DefaultsAllOff": True,
            "blenderHostAdminGuidanceShown": True,
            "unauthenticatedInstallBlocked403": True,
            "paidModelCalls": 0,
        }, indent=2))
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except Exception:
            proc.kill()
        log_f.close()
        shutil.rmtree(tmp_dir, ignore_errors=True)


if __name__ == "__main__":
    main()
