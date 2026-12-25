#!/usr/bin/env python3
"""Behavior-level Playwright regression test for scripts/motion_review_workbench.py.

Verifies the Tab 8 offline render-recovery re-review scoring interaction using an isolated
temporary data directory and synthetic tiny MP4 files (never reads or writes user `data/`):
  1. Clicking score buttons preserves exact <video> DOM node identity (no innerHTML rebuild).
  2. Paused video `currentTime` and playing video `paused`/`currentTime` are NOT reset by scoring.
  3. Score values, `.selected` button state, and note textareas update, remain editable, and persist
     to `<tmp_dir>/q7-m7-recovery-rereview-scores.json` across reloads.
  4. `completed` stays `False` when partially scored and becomes `True` only when all 6x4 ratings
     are populated.
"""

from __future__ import annotations

import hashlib
import json
import shutil
import subprocess
import sys
import tempfile
import threading
import time
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))
import motion_review_workbench as wb  # noqa: E402


SAMPLES = ("A1", "A2", "B1", "B2", "C1", "C2")
DIMS = ("framing", "visual", "motion", "overall")


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def generate_synthetic_mp4(dest: Path) -> None:
    dest.parent.mkdir(parents=True, exist_ok=True)
    cmd = [
        "ffmpeg",
        "-y",
        "-hide_banner",
        "-loglevel",
        "error",
        "-f",
        "lavfi",
        "-i",
        "testsrc=duration=2.5:size=160x90:rate=10",
        "-c:v",
        "libx264",
        "-pix_fmt",
        "yuv420p",
        "-movflags",
        "+faststart",
        str(dest),
    ]
    subprocess.run(cmd, check=True)


def wait_for_json(path: Path, predicate, timeout: float = 5.0) -> dict:
    deadline = time.monotonic() + timeout
    last_data = None
    while time.monotonic() < deadline:
        if path.exists():
            try:
                last_data = json.loads(path.read_text(encoding="utf-8"))
                if predicate(last_data):
                    return last_data
            except Exception:
                pass
        time.sleep(0.1)
    raise AssertionError(f"Timed out waiting for persisted JSON condition at {path}; last={last_data}")


def main() -> None:
    tmp_dir = Path(tempfile.mkdtemp(prefix="canvloom-workbench-e2e-"))
    batch_id = "q7-m7-live-20261221"
    srv = None
    try:
        sample_mp4 = tmp_dir / "synthetic_sample.mp4"
        generate_synthetic_mp4(sample_mp4)
        sample_sha = sha256_file(sample_mp4)

        for sid in SAMPLES:
            orig_p = tmp_dir / batch_id / sid / "export.mp4"
            rec_p = tmp_dir / "q7-m7-render-recovery" / sid / "recovered.mp4"
            orig_p.parent.mkdir(parents=True, exist_ok=True)
            rec_p.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(sample_mp4, orig_p)
            shutil.copy2(sample_mp4, rec_p)

        handler_cls = wb.make_handler(tmp_dir, m7_batch_id=batch_id)
        srv = wb.ThreadingHTTPServer(("127.0.0.1", 0), handler_cls)
        port = srv.server_address[1]
        thread = threading.Thread(target=srv.serve_forever, daemon=True)
        thread.start()

        base_url = f"http://127.0.0.1:{port}/"
        scores_file = tmp_dir / "q7-m7-recovery-rereview-scores.json"

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            page = browser.new_page(viewport={"width": 1440, "height": 900})
            page.goto(base_url, wait_until="networkidle")

            # Tab 8 should be active and render recovery video elements
            page.locator("#tab-m7rec.active").wait_for(state="visible", timeout=10000)
            page.locator("#v-rec-o-C2").wait_for(state="visible", timeout=10000)
            page.locator("#v-rec-n-C2").wait_for(state="visible", timeout=10000)

            # Wait for video metadata to load
            page.wait_for_function(
                """() => {
                    const o = document.getElementById('v-rec-o-C2');
                    const n = document.getElementById('v-rec-n-C2');
                    return o && n && o.readyState >= 1 && n.readyState >= 1 && o.duration > 1.5 && n.duration > 1.5;
                }""",
                timeout=10000,
            )

            # Capture exact DOM references, seek paused video to 1.2s, start playing orig video from 0.8s
            setup_state = page.evaluate(
                """async () => {
                    const o = document.getElementById('v-rec-o-C2');
                    const n = document.getElementById('v-rec-n-C2');
                    const b2 = document.getElementById('v-rec-o-B2');
                    window.__wbTestRefs = { orig: o, rec: n, b2Orig: b2 };

                    n.pause();
                    n.currentTime = 1.2;

                    o.muted = true;
                    o.currentTime = 0.8;
                    await o.play();
                    await new Promise(r => setTimeout(r, 150));
                    return {
                        recTime: n.currentTime,
                        recPaused: n.paused,
                        origTime: o.currentTime,
                        origPaused: o.paused,
                    };
                }"""
            )
            if abs(setup_state["recTime"] - 1.2) > 0.25 or not setup_state["recPaused"]:
                raise AssertionError(f"Unexpected initial paused video state: {setup_state}")
            if setup_state["origPaused"] or setup_state["origTime"] < 0.75:
                raise AssertionError(f"Unexpected initial playing video state: {setup_state}")

            # Click score buttons for C2 (4, 2, 4, 3) and B2 (framing=1)
            page.locator("#rec-stars-C2-framing button").nth(3).click()
            page.locator("#rec-stars-C2-visual button").nth(1).click()
            page.locator("#rec-stars-C2-motion button").nth(3).click()
            page.locator("#rec-stars-C2-overall button").nth(2).click()
            page.locator("#rec-stars-B2-framing button").nth(0).click()

            # Verify DOM identity, playback position & playback state are NOT reset
            after_click = page.evaluate(
                """() => {
                    const o = document.getElementById('v-rec-o-C2');
                    const n = document.getElementById('v-rec-n-C2');
                    const b2 = document.getElementById('v-rec-o-B2');
                    return {
                        sameOrig: o === window.__wbTestRefs.orig && o.isConnected,
                        sameRec: n === window.__wbTestRefs.rec && n.isConnected,
                        sameB2: b2 === window.__wbTestRefs.b2Orig && b2.isConnected,
                        recTime: n.currentTime,
                        recPaused: n.paused,
                        origTime: o.currentTime,
                        origPaused: o.paused,
                    };
                }"""
            )
            if not (after_click["sameOrig"] and after_click["sameRec"] and after_click["sameB2"]):
                raise AssertionError(f"Video DOM nodes were recreated on score click: {after_click}")
            if abs(after_click["recTime"] - 1.2) > 0.25 or not after_click["recPaused"]:
                raise AssertionError(f"Paused video position/state was reset on score click: {after_click}")
            if after_click["origPaused"] or after_click["origTime"] < 0.75:
                raise AssertionError(f"Playing video state/position was reset on score click: {after_click}")

            # Verify score labels and selected button classes updated
            assert page.locator("#rec-val-C2-framing").inner_text().strip() == "4 / 5"
            assert page.locator("#rec-val-C2-visual").inner_text().strip() == "2 / 5"
            assert page.locator("#rec-val-C2-motion").inner_text().strip() == "4 / 5"
            assert page.locator("#rec-val-C2-overall").inner_text().strip() == "3 / 5"
            assert "selected" in (page.locator("#rec-stars-C2-framing button").nth(3).get_attribute("class") or "")

            # Verify note textarea remains editable across score clicks and saves to disk
            note_box = page.locator("#rec-note-C2")
            note_box.fill("行为测试评语：C2 画面完整")
            page.locator("#rec-stars-B2-visual button").nth(0).click()
            assert note_box.input_value() == "行为测试评语：C2 画面完整", "Note wiped by subsequent score click"
            note_box.fill("行为测试评语：C2 画面完整（追加保存）")

            persisted = wait_for_json(
                scores_file,
                lambda d: any(
                    s.get("sampleId") == "C2"
                    and s.get("note") == "行为测试评语：C2 画面完整（追加保存）"
                    and s.get("dimensions", {}).get("overall") == 3
                    for s in d.get("samples", [])
                ),
            )
            assert persisted["reviewType"] == "offline_render_recovery_rereview_non_blind"
            assert persisted["blindMode"] is False
            assert persisted["completed"] is False, "Partial scores must not mark completed=True"
            c2_entry = next(s for s in persisted["samples"] if s["sampleId"] == "C2")
            assert c2_entry["dimensions"] == {"framing": 4, "visual": 2, "motion": 4, "overall": 3}
            assert c2_entry["artifacts"]["before"]["sha256"] == sample_sha
            assert c2_entry["artifacts"]["after"]["sha256"] == sample_sha

            # Verify reload restores persisted scores and note
            page.reload(wait_until="networkidle")
            page.locator("#rec-val-C2-framing").wait_for(state="visible", timeout=10000)
            assert page.locator("#rec-val-C2-framing").inner_text().strip() == "4 / 5"
            assert page.locator("#rec-note-C2").input_value() == "行为测试评语：C2 画面完整（追加保存）"

            # Fill all remaining ratings and verify completed transitions to True
            for sid in SAMPLES:
                for dk in DIMS:
                    page.locator(f"#rec-stars-{sid}-{dk} button").nth(2).click()

            completed_payload = wait_for_json(scores_file, lambda d: d.get("completed") is True)
            assert completed_payload["completed"] is True
            page.wait_for_load_state("networkidle")
            browser.close()

        print(
            json.dumps(
                {
                    "verdict": "PASS",
                    "test": "motion_review_workbench_recovery_scoring_behavior",
                    "videoDomPreserved": True,
                    "pausedCurrentTimePreserved": True,
                    "playingStatePreserved": True,
                    "scoreAndNotePersisted": True,
                    "completedGateVerified": True,
                    "usedIsolatedTempDir": True,
                    "paidModelCalls": 0,
                },
                indent=2,
            )
        )
    finally:
        if srv is not None:
            srv.shutdown()
            srv.server_close()
        shutil.rmtree(tmp_dir, ignore_errors=True)


if __name__ == "__main__":
    main()
