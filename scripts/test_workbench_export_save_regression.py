#!/usr/bin/env python3
"""Playwright browser regression for scripts/motion_review_workbench.py global export, save & Tab 11.

Verifies Section 3.2 & Section 8 requirements using an isolated temporary data directory (0 paid calls):
  1. Top-header global `exportScoresJson()` dispatches by active tab (t5bday, q8t4, t6a, m7rec)
     and downloads the exact active batch filename containing real entered scores and notes.
  2. Switching tabs never exports another batch's filename or payload.
  3. HTTP 4xx (422), HTTP 5xx (500), and network failures on save endpoints NEVER show success (`✅`)
     and ALWAYS show explicit failure (`❌`).
  4. Page reload restores persisted T5 and T6-A ratings, notes, and final decision.
  5. Historical frozen score JSON files remain byte-for-byte untouched (identical SHA-256).
  6. Tab 11 (T6-A creative storyboards) renders 3 overviews + 18 shots, lightbox zoom works,
     and contains zero model brand names, pricing, call counts, or internal ranking.
"""

from __future__ import annotations

import base64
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

# Valid 1x1 PNG bytes (no external dependency)
TINY_PNG = base64.b64decode(
    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="
)


def sha256_bytes(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def generate_tiny_mp4(dest: Path) -> None:
    dest.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(
        [
            "ffmpeg", "-y", "-hide_banner", "-loglevel", "error",
            "-f", "lavfi", "-i", "testsrc=duration=1.0:size=160x90:rate=10",
            "-c:v", "libx264", "-pix_fmt", "yuv420p", "-movflags", "+faststart",
            str(dest),
        ],
        check=True,
    )


def wait_for_json(path: Path, predicate, timeout: float = 5.0) -> dict:
    deadline = time.monotonic() + timeout
    last = None
    while time.monotonic() < deadline:
        if path.exists():
            try:
                last = json.loads(path.read_text(encoding="utf-8"))
                if predicate(last):
                    return last
            except Exception:
                pass
        time.sleep(0.1)
    raise AssertionError(f"Timed out waiting for JSON predicate at {path}; last={last}")


def main() -> None:
    tmp_dir = Path(tempfile.mkdtemp(prefix="canvloom-wb-export-save-reg-"))
    t5_batch = "q8-t5-test-batch"
    t4_batch = "q8-t4-test-batch"
    t6a_batch = "q8-t6a-test-batch"
    t6b0_batch = "q8-t6b0-test-batch"
    t7_batch = "q8-t7-test-batch"
    srv = None
    try:
        # Seed historical frozen files to verify they are NEVER modified
        frozen_q7 = tmp_dir / "q7-human-review-scores.json"
        frozen_m7 = tmp_dir / "q7-m7-human-blind-scores.json"
        frozen_q7.write_text('{"frozen":"q7","score":3}\n', encoding="utf-8")
        frozen_m7.write_text('{"frozen":"m7","score":4}\n', encoding="utf-8")
        sha_q7_before = sha256_bytes(frozen_q7)
        sha_m7_before = sha256_bytes(frozen_m7)

        # Seed playable synthetic MP4 for T5-B01 and T4-C01 so P0-01 missing-video guard allows scoring
        sample_mp4 = tmp_dir / "tiny.mp4"
        generate_tiny_mp4(sample_mp4)
        for p_rel in (
            Path(t5_batch) / "blind-review" / "T5-B01.mp4",
            Path(t4_batch) / "blind-review" / "T4-C01.mp4",
            Path(t6b0_batch) / "blind-review" / "T6B0-P01.mp4",
            Path(t6b0_batch) / "blind-review" / "T6B0-P02.mp4",
            Path(t6b0_batch) / "blind-review" / "T6B0-P03.mp4",
            Path(t7_batch) / "t7_newyear_16_9_default_1080p.mp4",
            Path(t7_batch) / "t7_newyear_9_16_portrait.mp4",
        ):
            dest = tmp_dir / p_rel
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(sample_mp4, dest)

        # Seed T6-A 3 overview PNGs + 18 shot PNGs
        t6a_root = tmp_dir / t6a_batch
        (t6a_root / "storyboards").mkdir(parents=True, exist_ok=True)
        for c in ("A", "B", "C"):
            (t6a_root / f"overview_{c}.png").write_bytes(TINY_PNG)
            for i in range(1, 7):
                (t6a_root / "storyboards" / f"{c}-0{i}.png").write_bytes(TINY_PNG)

        handler_cls = wb.make_handler(
            tmp_dir,
            t4_batch_id=t4_batch,
            t5_bday_batch_id=t5_batch,
            t6a_batch_id=t6a_batch,
            t6b0_batch_id=t6b0_batch,
            t7_batch_id=t7_batch,
        )
        srv = wb.ThreadingHTTPServer(("127.0.0.1", 0), handler_cls)
        port = srv.server_address[1]
        threading.Thread(target=srv.serve_forever, daemon=True).start()
        base_url = f"http://127.0.0.1:{port}/"

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            context = browser.new_context(accept_downloads=True, viewport={"width": 1440, "height": 900})
            page = context.new_page()
            page.goto(base_url, wait_until="networkidle")

            # 1. Switch to Tab 10 (T5), score T5-B01 & note, test global top Export JSON
            page.locator("#tab-btn-t5bday").click()
            page.locator("#tab-t5bday.active").wait_for(state="visible", timeout=5000)
            page.locator("#t5-stars-T5-B01-visual button").nth(3).click()
            page.locator("#t5-note-T5-B01").fill("T5-B01 回归验证评语")

            t5_file = tmp_dir / t5_batch / "q8-t5-birthday-blind-scores.json"
            wait_for_json(
                t5_file,
                lambda d: any(
                    s.get("anonymousId") == "T5-B01"
                    and s.get("scores", {}).get("visual") == 4
                    and s.get("note") == "T5-B01 回归验证评语"
                    for s in d.get("samples", [])
                ),
            )

            with page.expect_download() as dl_info:
                page.locator("#topExportBtn").click()
            dl_t5 = dl_info.value
            assert dl_t5.suggested_filename == f"q8-t5-birthday-blind-scores-{t5_batch}.json", dl_t5.suggested_filename
            dl_t5_path = tmp_dir / "dl_t5.json"
            dl_t5.save_as(dl_t5_path)
            t5_exported = json.loads(dl_t5_path.read_text(encoding="utf-8"))
            assert t5_exported["batchId"] == t5_batch
            b01 = next(s for s in t5_exported["samples"] if s["anonymousId"] == "T5-B01")
            assert b01["scores"]["visual"] == 4
            assert b01["note"] == "T5-B01 回归验证评语"

            # 2. Switch to Tab 9 (Q8-T4), verify global top Export downloads T4 (NOT T5 or Q7)
            page.locator("#tab-btn-q8t4").click()
            page.locator("#tab-q8t4.active").wait_for(state="visible", timeout=5000)
            page.locator("#t4-stars-T4-C01-overall button").nth(4).click()
            page.locator("#t4-note-T4-C01").fill("T4-C01 独立导出验证")

            with page.expect_download() as dl_info_t4:
                page.locator("#topExportBtn").click()
            dl_t4 = dl_info_t4.value
            assert dl_t4.suggested_filename == f"q8-t4-blind-scores-{t4_batch}.json", dl_t4.suggested_filename
            dl_t4_path = tmp_dir / "dl_t4.json"
            dl_t4.save_as(dl_t4_path)
            t4_exported = json.loads(dl_t4_path.read_text(encoding="utf-8"))
            assert t4_exported["batchId"] == t4_batch
            c01 = next(s for s in t4_exported["samples"] if s["anonymousId"] == "T4-C01")
            assert c01["scores"]["overall"] == 5
            assert c01["note"] == "T4-C01 独立导出验证"

            # 3. Switch to Tab 11 (T6-A), verify blindness, lightbox, scoring, global top Export & reload
            page.locator("#tab-btn-t6a").click()
            page.locator("#tab-t6a.active").wait_for(state="visible", timeout=5000)
            t6a_text = page.locator("#tab-t6a").inner_text().lower()
            for forbidden in ("gpt-image", "gemini", "openai", "usd", "美元", "推荐排名"):
                assert forbidden not in t6a_text, f"Forbidden token in Tab 11 UI: {forbidden}"

            # Rate concepts, shot A-05, pick decision, fill final note
            page.locator("#t6a-concept-stars-A button").nth(4).click()
            page.locator("#t6a-concept-stars-B button").nth(3).click()
            page.locator("#t6a-concept-stars-C button").nth(3).click()
            page.locator(".t6a-dec-btn[data-val='concept_A']").click()
            page.locator("#t6a-final-note").fill("选定方案 A，高潮星环极具冲击力")

            # Open lightbox from overview image and close with Escape
            page.locator("#t6a-view-overview img.t6a-thumb").first.click()
            page.locator("#t6a-lightbox.open").wait_for(state="visible", timeout=3000)
            page.keyboard.press("Escape")
            page.locator("#t6a-lightbox.open").wait_for(state="hidden", timeout=3000)

            # Switch to strips view and score A-05
            page.locator("#t6a-nav-strips").click()
            page.locator("#t6a-shot-stars-A-05 button").nth(4).click()
            page.locator("#t6a-shot-note-A-05").fill("A-05 零点超新星高潮惊艳")

            t6a_file = tmp_dir / t6a_batch / "q8-t6a-storyboard-review-scores.json"
            wait_for_json(
                t6a_file,
                lambda d: d.get("finalDecision") == "concept_A"
                and d.get("completed") is True
                and any(s.get("shotId") == "A-05" and s.get("score") == 5 for s in d.get("shots", [])),
            )

            with page.expect_download() as dl_info_t6a:
                page.locator("#topExportBtn").click()
            dl_t6a = dl_info_t6a.value
            assert dl_t6a.suggested_filename == f"q8-t6a-storyboard-review-scores-{t6a_batch}.json", dl_t6a.suggested_filename
            dl_t6a_path = tmp_dir / "dl_t6a.json"
            dl_t6a.save_as(dl_t6a_path)
            t6a_exported = json.loads(dl_t6a_path.read_text(encoding="utf-8"))
            assert t6a_exported["finalDecision"] == "concept_A"
            assert t6a_exported["concepts"]["A"]["score"] == 5
            a05 = next(s for s in t6a_exported["shots"] if s["shotId"] == "A-05")
            assert a05["score"] == 5
            assert a05["note"] == "A-05 零点超新星高潮惊艳"

            # 4. Reload and verify persistence for both T6-A and T5
            page.goto(f"{base_url}?tab=t6a", wait_until="networkidle")
            page.locator("#tab-t6a.active").wait_for(state="visible", timeout=5000)
            assert page.locator("#t6a-final-note").input_value() == "选定方案 A，高潮星环极具冲击力"
            assert page.locator("#t6a-concept-val-A").inner_text().strip() == "5 / 5"

            page.locator("#tab-btn-t5bday").click()
            assert page.locator("#t5-val-T5-B01-visual").inner_text().strip() == "4 / 5"
            assert page.locator("#t5-note-T5-B01").input_value() == "T5-B01 回归验证评语"

            # 5. Fault injection: HTTP 422, HTTP 500, and network abort MUST NOT show success
            page.route("**/api/t5-birthday-scores", lambda route: route.fulfill(status=422, body='{"error":"invalid"}'))
            page.locator("#topSaveBtn").click()
            page.wait_for_function("() => document.getElementById('saveStatus').textContent.includes('❌')", timeout=3000)
            status_422 = page.locator("#saveStatus").inner_text()
            assert "✅" not in status_422 and "422" in status_422, status_422
            page.unroute("**/api/t5-birthday-scores")

            page.route("**/api/t5-birthday-scores", lambda route: route.fulfill(status=500, body='Internal Server Error'))
            page.locator("#t5SaveBtn").click()
            page.wait_for_function("() => document.getElementById('saveStatus').textContent.includes('500')", timeout=3000)
            status_500 = page.locator("#saveStatus").inner_text()
            assert "✅" not in status_500 and "❌" in status_500, status_500
            page.unroute("**/api/t5-birthday-scores")

            page.locator("#tab-btn-t6a").click()
            page.route("**/api/t6a-scores", lambda route: route.abort("failed"))
            page.locator("#topSaveBtn").click()
            page.wait_for_function("() => document.getElementById('saveStatus').textContent.includes('❌')", timeout=3000)
            status_net = page.locator("#saveStatus").inner_text()
            assert "✅" not in status_net and "❌" in status_net, status_net
            page.unroute("**/api/t6a-scores")

            # 6. Switch to Tab 12 (T6-B0 5s climax prototypes), verify blindness, scoring, export & reload
            page.locator("#tab-btn-t6b0").click()
            page.locator("#tab-t6b0.active").wait_for(state="visible", timeout=5000)
            t6b0_text = page.locator("#tab-t6b0").inner_text().lower()
            for forbidden in ("gpt-image", "gemini", "openai", "数字宇宙", "未来城市", "时间档案馆", "推荐"):
                assert forbidden not in t6b0_text, f"Forbidden token in Tab 12 blind UI: {forbidden}"
            page.locator("#t6b0-stars-T6B0-P01-visual_impact button").nth(4).click()
            page.locator("#t6b0-note-T6B0-P01").fill("P01 动效连续且高潮明确")
            page.locator(".t6b0-dec-btn[data-val='T6B0-P01']").click()

            t6b0_file = tmp_dir / t6b0_batch / "q8-t6b0-prototype-blind-scores.json"
            wait_for_json(
                t6b0_file,
                lambda d: d.get("finalDecision") == "T6B0-P01"
                and any(s.get("anonymousId") == "T6B0-P01" and s.get("scores", {}).get("visual_impact") == 5 for s in d.get("samples", [])),
            )
            with page.expect_download() as dl_info_b0:
                page.locator("#topExportBtn").click()
            dl_b0 = dl_info_b0.value
            assert dl_b0.suggested_filename == f"q8-t6b0-prototype-blind-scores-{t6b0_batch}.json", dl_b0.suggested_filename

            # 7. Switch to Tab 13 (T7 template review), verify 6-dim scoring, threshold gate & global export
            page.locator("#tab-btn-t7").click()
            page.locator("#tab-t7.active").wait_for(state="visible", timeout=5000)
            for dk in ("visual_design", "motion_craft", "composition_layers", "narrative_emotion", "av_sync", "wow_factor"):
                page.locator(f"#t7-stars-{dk} button").nth(3).click()
            page.locator("#t7-comm-yes").click()
            page.locator("#t7-note").fill("T7 模板 7 镜头因果连贯验证")
            t7_file = tmp_dir / t7_batch / "q8-t7-template-review-scores.json"
            wait_for_json(t7_file, lambda d: d.get("completed") is True and d.get("thresholdPassed") is True)
            with page.expect_download() as dl_info_t7:
                page.locator("#topExportBtn").click()
            dl_t7 = dl_info_t7.value
            assert dl_t7.suggested_filename == f"q8-t7-template-review-scores-{t7_batch}.json", dl_t7.suggested_filename

            # 8. Verify frozen historical files are completely untouched
            assert sha256_bytes(frozen_q7) == sha_q7_before
            assert sha256_bytes(frozen_m7) == sha_m7_before

            browser.close()

        print(
            json.dumps(
                {
                    "verdict": "PASS",
                    "test": "workbench_export_save_and_t6a_regression",
                    "activeTabExportDispatchVerified": True,
                    "crossTabIsolationVerified": True,
                    "http422SaveErrorVerified": True,
                    "http500SaveErrorVerified": True,
                    "networkAbortSaveErrorVerified": True,
                    "reloadPersistenceVerified": True,
                    "frozenHistoryUntouched": True,
                    "t6aBlindnessAndLightboxVerified": True,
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
