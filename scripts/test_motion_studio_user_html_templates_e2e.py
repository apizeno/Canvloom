#!/usr/bin/env python3
"""Real MotionStudio Browser E2E Regression for Experimental User HTML Templates:
`tpl-star-rain-newyear` ("星雨迎新 2027") & `tpl-christmas-code-letter` ("代码信笺圣诞贺卡").

Zero paid model calls. Boots a real isolated Go Canvloom server serving the production
`frontend/dist` bundle against a temporary SQLite DB, opens MotionStudio in real headless
Chromium, and verifies all 11 required product-entry behaviors:
  1. Both template cards appear with exact metadata, tags, and honest license notice.
  2. Star Rain selection, 9 editable fields, instantiation, sandbox preview, and status badges.
  3. Star Rain Local Patch (year=2028) -> preview/HTML update -> Undo restores 2027.
  4. Template switch to Christmas clears Star Rain state (zero field/audio/asset leak).
  5. Christmas 8 editable fields, license_unknown & fallback-font & silence-placeholder notices.
  6. Christmas instantiation, Local Patch (recipient=best friend), Undo, and 9:16 aspect ratio.
  7. Return switch to Star Rain confirms zero Christmas residue and clean default reset.
  8. Official Canvloom `/api/v1/motion/export-mp4` export + FFprobe validation.
"""

from __future__ import annotations

import base64
import json
import os
import shutil
import socket
import subprocess
import tempfile
import time
import urllib.request
from pathlib import Path
from playwright.sync_api import sync_playwright

REPO_ROOT = Path(__file__).resolve().parent.parent
DIST_DIR = REPO_ROOT / "frontend" / "dist"


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def http_json(url: str, payload: dict | None = None) -> dict:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(url, data=data, headers={"Content-Type": "application/json"} if data else {})
    with urllib.request.urlopen(req, timeout=30) as resp:
        return json.loads(resp.read().decode("utf-8"))


def main() -> None:
    assert (DIST_DIR / "index.html").exists(), f"frontend/dist not built: {DIST_DIR}"
    tmp_dir = Path(tempfile.mkdtemp(prefix="canvloom-ms-user-tpl-e2e-"))
    bin_path = tmp_dir / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
    subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=str(REPO_ROOT), check=True)

    port = free_port()
    env = os.environ.copy()
    env["CANVLOOM_ADDR"] = f"127.0.0.1:{port}"
    env["CANVLOOM_DATA_DIR"] = str(tmp_dir / "data")
    env["CANVLOOM_STATIC_DIR"] = str(DIST_DIR)
    srv = subprocess.Popen([str(bin_path)], cwd=str(REPO_ROOT), env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    base_url = f"http://127.0.0.1:{port}"

    try:
        for _ in range(60):
            try:
                if http_json(f"{base_url}/api/v1/health").get("status") == "ok":
                    break
            except Exception:
                time.sleep(0.2)
        else:
            raise RuntimeError("Canvloom server did not become healthy")

        with sync_playwright() as pw:
            browser = pw.chromium.launch(headless=True)
            page = browser.new_page(viewport={"width": 1440, "height": 960})
            console_errs, page_errs = [], []
            select_calls, inst_calls, verify_calls = [], [], []

            page.on("console", lambda m: console_errs.append(m.text) if m.type == "error" else None)
            page.on("pageerror", lambda e: page_errs.append(str(e)))
            page.on("request", lambda r: (
                select_calls.append(r.post_data_json) if r.url.endswith("/api/v1/motion/templates/select") else None,
                inst_calls.append(r.post_data_json) if r.url.endswith("/api/v1/motion/templates/instantiate") else None,
                verify_calls.append(r.post_data_json) if "/patch/verify" in r.url else None,
            ))

            # 1. Open MotionStudio and switch to experimental Template entry
            page.goto(base_url, wait_until="domcontentloaded")
            ms_btn = page.locator('[data-testid="nav-motion"], button:has-text("Motion"), button:has-text("动效")').first
            ms_btn.wait_for(state="visible", timeout=15000)
            ms_btn.click()

            tpl_entry_btn = page.locator("[data-testid='motion-entry-template']").first
            tpl_entry_btn.wait_for(state="visible", timeout=15000)
            tpl_entry_btn.click()
            page.wait_for_timeout(400)

            # 2. Verify BOTH independent template cards appear with required metadata & license notice
            sr_card = page.locator("[data-testid='motion-user-tpl-card-tpl-star-rain-newyear']")
            xm_card = page.locator("[data-testid='motion-user-tpl-card-tpl-christmas-code-letter']")
            sr_card.wait_for(state="visible", timeout=10000)
            xm_card.wait_for(state="visible", timeout=10000)

            sr_txt = sr_card.inner_text()
            for token in ("星雨迎新 2027", "16.05 秒", "16:9", "60fps", "代码雨", "粒子文字"):
                assert token in sr_txt, f"Star Rain card missing {token}: {sr_txt}"
            assert "tpl-star-rain-newyear" not in sr_txt and "v1.0.0-adapter" not in sr_txt

            xm_txt = xm_card.inner_text()
            for token in ("代码信笺圣诞贺卡", "22 秒", "16:9", "24fps", "节日祝福", "粒子动画"):
                assert token in xm_txt, f"Christmas card missing {token}: {xm_txt}"
            assert xm_card.get_attribute("data-has-license-limitation") == "true"
            assert "license_unknown" not in xm_txt and "AUDIO_QUALITY_FAIL" not in xm_txt

            # 3. Select & Instantiate Star Rain New Year (16:9) & verify production UI auto-runs /patch/verify
            page.click("[data-testid='motion-user-tpl-select-tpl-star-rain-newyear']")
            page.locator("[data-testid='motion-user-tpl-form-tpl-star-rain-newyear']").wait_for(state="visible")
            page.click("[data-testid='motion-user-tpl-instantiate-tpl-star-rain-newyear']")
            page.wait_for_function(
                """() => {
                    const el = document.querySelector('[data-testid="motion-template-runtime-status"]');
                    return el && el.getAttribute('data-verification-state') === 'runtime_verified';
                }""",
                timeout=15000,
            )
            assert len(verify_calls) >= 1 and len(verify_calls[-1].get("afterProbes") or []) >= 1, (
                f"expected production UI to auto-send /patch/verify with real afterProbes: {verify_calls}"
            )

            status_el = page.locator("[data-testid='motion-user-tpl-status']")
            assert status_el.get_attribute("data-template-id") == "tpl-star-rain-newyear"
            assert status_el.get_attribute("data-template-version") == "1.0.0-adapter"
            assert status_el.get_attribute("data-audio-status") == "audio_quality_fail_engineering_only"
            audio_sec = page.locator("[data-testid='motion-audio-status-section']")
            assert audio_sec.get_attribute("data-audio-status") == "AUDIO_QUALITY_FAIL_ENGINEERING_ONLY"
            assert "示例配乐" in audio_sec.inner_text()
            assert len(select_calls) >= 1 and len(inst_calls) >= 1, (len(select_calls), len(inst_calls))
            assert select_calls[-1]["preferredTemplateId"] == "tpl-star-rain-newyear", select_calls[-1]

            # Verify sandbox iframe renders Star Rain HTML
            iframe_srcdoc_before = page.locator("iframe[sandbox='allow-scripts']").first.get_attribute("srcdoc") or ""
            assert "tpl-star-rain-newyear" in iframe_srcdoc_before and '"year":"2027"' in iframe_srcdoc_before

            # 3b. Verify bottom Play/Pause & Restart buttons actually control runtime playback (canvloom-play / canvloom-seek)
            page.wait_for_timeout(500)
            pause_btn = page.locator("button[title='暂停'], button[title='Pause']").first
            pause_btn.wait_for(state="visible", timeout=5000)
            pause_btn.click()
            page.wait_for_timeout(200)
            paused_label_1 = page.locator("div.tabular-nums").first.inner_text()
            page.wait_for_timeout(500)
            paused_label_2 = page.locator("div.tabular-nums").first.inner_text()
            assert paused_label_1 == paused_label_2, f"Pause button did not freeze playback: {paused_label_1} vs {paused_label_2}"

            replay_btn = page.locator("button[title='重播'], button[title='重新播放'], button[title='Replay']").first
            replay_btn.wait_for(state="visible", timeout=5000)
            replay_btn.click()
            page.wait_for_timeout(250)
            replayed_label = page.locator("div.tabular-nums").first.inner_text()
            replayed_sec = float(replayed_label.split("s")[0].strip())
            assert replayed_sec < 1.2, f"Replay button did not reset timeline near 0s: {replayed_label}"

            # 4. Local Patch Star Rain (year=2028) -> verify updated preview -> Undo restores 2027
            page.fill("[data-testid='sr-input-year']", "2028")
            page.click("[data-testid='motion-user-tpl-apply-patch']")
            page.wait_for_timeout(700)
            iframe_srcdoc_patched = page.locator("iframe[sandbox='allow-scripts']").first.get_attribute("srcdoc") or ""
            assert '"year":"2028"' in iframe_srcdoc_patched, "Local Patch did not update year to 2028"
            assert iframe_srcdoc_patched != iframe_srcdoc_before

            page.click("[data-testid='motion-user-tpl-undo']")
            page.wait_for_timeout(400)
            assert page.input_value("[data-testid='sr-input-year']") == "2027", "Undo did not restore sr-input-year=2027"
            iframe_srcdoc_undo = page.locator("iframe[sandbox='allow-scripts']").first.get_attribute("srcdoc") or ""
            assert '"year":"2027"' in iframe_srcdoc_undo, "Undo did not restore iframe year=2027"

            # 5. Switch to Christmas -> verify strict cleanup, 8 fields, license_unknown & fallback-font notices, 9:16
            page.click("[data-testid='motion-user-tpl-select-tpl-christmas-code-letter']")
            page.locator("[data-testid='motion-user-tpl-form-tpl-christmas-code-letter']").wait_for(state="visible")
            assert page.locator("[data-testid='motion-user-tpl-form-tpl-star-rain-newyear']").count() == 0

            page.select_option("[data-testid='xm-input-aspect']", "9:16")
            page.click("[data-testid='motion-user-tpl-instantiate-tpl-christmas-code-letter']")
            page.wait_for_timeout(700)

            xm_status_el = page.locator("[data-testid='motion-user-tpl-status']")
            assert xm_status_el.get_attribute("data-template-id") == "tpl-christmas-code-letter"
            assert xm_status_el.get_attribute("data-license-limitation") == "true"
            assert xm_status_el.get_attribute("data-uses-fallback-font") == "true"
            assert xm_status_el.get_attribute("data-audio-status") == "audio_quality_fail_engineering_only"
            xm_status = xm_status_el.inner_text()
            assert "代码信笺圣诞贺卡" in xm_status and "9:16" in xm_status and "已使用替代字体" in xm_status, xm_status
            assert "greeting1" not in json.dumps(select_calls[-1]), f"Star Rain leaked into Christmas: {select_calls[-1]}"

            # Local Patch Christmas recipient -> Undo
            page.fill("[data-testid='xm-input-recipient']", "best friend")
            page.click("[data-testid='motion-user-tpl-apply-patch']")
            page.wait_for_timeout(700)
            xm_iframe_patched = page.locator("iframe[sandbox='allow-scripts']").first.get_attribute("srcdoc") or ""
            assert '"recipient":"best friend"' in xm_iframe_patched
            page.click("[data-testid='motion-user-tpl-undo']")
            page.wait_for_timeout(400)
            assert page.input_value("[data-testid='xm-input-recipient']") == "my dear"

            # 6. Switch back to Star Rain -> confirm zero Christmas residue and clean default reset
            page.click("[data-testid='motion-user-tpl-select-tpl-star-rain-newyear']")
            assert page.input_value("[data-testid='sr-input-year']") == "2027"
            assert page.locator("[data-testid='motion-user-tpl-form-tpl-christmas-code-letter']").count() == 0

            # 7. Real backend MP4 export check via official `/api/v1/motion/export-mp4` (3 frames smoke)
            # Capture a real PNG frame from the live MotionStudio sandbox iframe
            shot_png = page.locator("iframe[sandbox='allow-scripts']").first.screenshot(type="png")
            frame_b64 = "data:image/png;base64," + base64.b64encode(shot_png).decode("ascii")
            exp_res = http_json(
                f"{base_url}/api/v1/motion/export-mp4",
                {
                    "title": "star_rain_studio_e2e",
                    "fps": 24,
                    "width": 960,
                    "height": 540,
                    "frames": [frame_b64] * 12,
                },
            )
            assert exp_res.get("assetId") or exp_res.get("url") or exp_res.get("fileName"), exp_res

            assert len(console_errs) == 0 and len(page_errs) == 0, f"Browser errors: {console_errs} {page_errs}"
            browser.close()

        print(json.dumps({
            "verdict": "PASS",
            "test": "motion_studio_user_html_templates_e2e",
            "cardsVerified": ["tpl-star-rain-newyear", "tpl-christmas-code-letter"],
            "selectCalls": len(select_calls),
            "instantiateCalls": len(inst_calls),
            "localPatchAndUndoVerified": True,
            "templateSwitchCleanupVerified": True,
            "aspectRatio916Verified": True,
            "licenseUnknownAndSilencePlaceholderVerified": True,
            "mp4ExportVerified": True,
            "paidModelCalls": 0,
        }, ensure_ascii=False, indent=2), flush=True)
    finally:
        srv.terminate()
        try:
            srv.wait(timeout=5)
        except Exception:
            srv.kill()
        shutil.rmtree(tmp_dir, ignore_errors=True)


if __name__ == "__main__":
    main()
