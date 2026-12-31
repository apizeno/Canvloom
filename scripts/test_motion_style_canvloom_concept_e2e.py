#!/usr/bin/env python3
"""E2E regression test for the Canvloom Product Workflow Style DNA example.

Zero paid model calls. Verifies:
1. Style DNA card appears in Free Create mode with real Chromium thumbnail,
   product-friendly Chinese copy (zero internal IDs/enums), 33s · 16:9, tags, CTA.
2. Clicking card preserves existing user prompt, stays in Free Create mode,
   does NOT expand Advanced Settings, triggers 0 paid API calls.
3. Sandboxed iframe runs live HTML animation with 0 console/page errors and
   0 external network requests.
4. Play, Pause, Resume, Replay, and Timeline Seek all work via unified MotionPlayer.
5. Duration 33s is reported and displayed accurately.
6. Object probe (canvloom-inspect-objects) validates all 11 stable object IDs
   across >= 5 key timestamps.
7. Responsive rendering across 1920x1080, 1440x900, 1280x800, 900x760.
8. Frozen card-product-show.html matches motion-m8-quality-baseline byte-for-byte.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import subprocess
import sys
from pathlib import Path
from playwright.sync_api import sync_playwright

REQUIRED_OBJECT_IDS = [
    "obj-idea-input",
    "obj-agent-breakdown",
    "obj-keyframe-generation",
    "obj-voice-generation",
    "obj-video-generation",
    "obj-storyboard-composition",
    "obj-workspace-canvas",
    "obj-model-routing",
    "obj-task-center",
    "obj-usage-record",
    "obj-final-video",
]

FORBIDDEN_UI_TERMS = [
    "style-canvloom-product-workflow",
    "user_provided_html",
    "obj-idea-input",
    "obj-final-video",
    "AUDIO_QUALITY_FAIL",
    "ENGINEERING_ONLY",
    "license_unknown",
    "Static Compatibility",
]

RESPONSIVE_VIEWPORTS = [
    (1920, 1080),
    (1440, 900),
    (1280, 800),
    (900, 760),
]


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def verify_frozen_card_product_show() -> dict:
    repo = Path(__file__).resolve().parent.parent
    working_path = repo / "frontend/public/motion/examples/generated/card-product-show.html"
    working_bytes = working_path.read_bytes().replace(b"\r\n", b"\n")
    working_sha = sha256_bytes(working_bytes)
    baseline_bytes = subprocess.check_output(
        [
            "git",
            "show",
            "motion-m8-quality-baseline:frontend/public/motion/examples/generated/card-product-show.html",
        ],
        cwd=str(repo),
    ).replace(b"\r\n", b"\n")
    baseline_sha = sha256_bytes(baseline_bytes)
    git_diff = subprocess.check_output(
        [
            "git",
            "diff",
            "motion-m8-quality-baseline",
            "--",
            "frontend/public/motion/examples/generated/card-product-show.html",
        ],
        cwd=str(repo),
    )
    assert working_sha == baseline_sha and not git_diff, (
        f"Frozen card-product-show.html diverged! working={working_sha} baseline={baseline_sha}"
    )
    concept_path = repo / "frontend/public/motion/examples/generated/canvloom-motion-studio-concept.html"
    thumb_path = repo / "frontend/public/motion/examples/thumbnails/canvloom-motion-studio-concept.png"
    return {
        "cardProductShowWorkingSha256": working_sha,
        "cardProductShowBaselineSha256": baseline_sha,
        "cardProductShowUnchanged": True,
        "conceptHtmlSha256": sha256_bytes(concept_path.read_bytes().replace(b"\r\n", b"\n")),
        "thumbnailPngSha256": sha256_bytes(thumb_path.read_bytes()),
    }


def open_motion_studio(page, origin: str) -> None:
    page.add_init_script(
        """
        try {
          if (window === window.top) {
            window.localStorage.setItem('canvloom.locale', 'zh');
            window.localStorage.setItem('canvloom.theme', 'light');
          }
        } catch (_e) {}
        """
    )
    page.goto(origin, wait_until="domcontentloaded", timeout=30_000)
    page.wait_for_timeout(600)
    for label in ("动效", "Motion"):
        btn = page.locator("header button, nav button, button").filter(has_text=label).first
        if btn.count() > 0:
            btn.click()
            break
    page.locator('[data-testid="motion-toolbar"]').wait_for(state="visible", timeout=15_000)
    page.wait_for_timeout(400)


def probe_iframe_objects(page, target_time_sec: float) -> dict:
    return page.evaluate(
        """async (targetT) => {
            const iframe = document.querySelector('iframe[sandbox="allow-scripts"]');
            if (!iframe || !iframe.contentWindow) throw new Error('missing sandbox iframe');
            const reqId = 'probe-' + Math.random().toString(36).slice(2);
            return await new Promise((resolve, reject) => {
                const timer = setTimeout(() => {
                    window.removeEventListener('message', onMsg);
                    reject(new Error('probe timeout at t=' + targetT));
                }, 5000);
                function onMsg(ev) {
                    const d = ev.data;
                    if (!d || d.requestId !== reqId) return;
                    if (d.type === 'canvloom-probe-data') {
                        clearTimeout(timer);
                        window.removeEventListener('message', onMsg);
                        resolve(d);
                    } else if (d.type === 'canvloom-probe-error') {
                        clearTimeout(timer);
                        window.removeEventListener('message', onMsg);
                        reject(new Error(d.error || 'probe error'));
                    }
                }
                window.addEventListener('message', onMsg);
                iframe.contentWindow.postMessage({
                    type: 'canvloom-inspect-objects',
                    requestId: reqId,
                    runSessionId: 'e2e-concept-test',
                    timeSec: targetT,
                    maxObjects: 64,
                }, '*');
            });
        }""",
        target_time_sec,
    )


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--origin", default="http://127.0.0.1:5173")
    args = ap.parse_args()

    frozen_info = verify_frozen_card_product_show()
    console_errors: list[str] = []
    external_requests: list[str] = []
    paid_api_calls: list[str] = []

    with sync_playwright() as pw:
        browser = pw.chromium.launch(headless=True)
        try:
            ctx = browser.new_context(viewport={"width": 1440, "height": 900})
            page = ctx.new_page()

            page.on(
                "console",
                lambda m: console_errors.append(m.text) if m.type == "error" else None,
            )
            page.on("pageerror", lambda e: console_errors.append(str(e)))

            preview_active = False

            def on_request(req):
                u = req.url
                if preview_active and not u.startswith(("http://127.0.0.1:", "http://localhost:", "data:", "blob:")):
                    external_requests.append(u)
                if any(k in u for k in ("/api/v1/motion/generate", "/api/v1/motion/design", "/api/v1/motion/critique")):
                    paid_api_calls.append(u)

            page.on("request", on_request)

            open_motion_studio(page, args.origin)

            # Type user prompt first to ensure selecting Style DNA never overwrites it
            sentinel_prompt = "我的自定义产品介绍提示词，绝对不能被覆盖"
            prompt_area = page.locator("textarea").first
            prompt_area.fill(sentinel_prompt)

            # Locate the new Style DNA card in default Free Create mode
            card = page.locator('[data-testid="motion-style-preset-card"][data-preset-id="style-canvloom-product-workflow"]')
            assert card.count() == 1, "Canvloom Product Workflow Style DNA card not visible in default Free Create view"

            card_info = card.evaluate(
                """(el) => {
                    const img = el.querySelector('img');
                    return {
                        text: el.innerText || '',
                        hasImg: Boolean(img),
                        imgComplete: img ? img.complete : false,
                        imgW: img ? img.naturalWidth : 0,
                        imgH: img ? img.naturalHeight : 0,
                    };
                }"""
            )
            assert card_info["hasImg"] and card_info["imgComplete"] and card_info["imgW"] > 0 and card_info["imgH"] > 0, (
                f"Thumbnail image not loaded: {card_info}"
            )
            assert "Canvloom 产品工作流" in card_info["text"], f"Missing Chinese title: {card_info['text']}"
            assert "33s · 16:9" in card_info["text"], f"Missing 33s · 16:9 meta: {card_info['text']}"
            assert "产品展示" in card_info["text"] and "工作流演示" in card_info["text"], (
                f"Missing product tags: {card_info['text']}"
            )
            assert "使用此风格" in card_info["text"], f"Missing CTA copy: {card_info['text']}"
            for bad in FORBIDDEN_UI_TERMS:
                assert bad not in card_info["text"], f"Forbidden internal term '{bad}' leaked in card UI"

            # Click the Style DNA card and start tracking external network requests during preview
            preview_active = True
            card.click()
            page.wait_for_timeout(900)

            # Verify prompt preserved, mode stayed free, Advanced Settings still collapsed
            assert prompt_area.input_value() == sentinel_prompt, "Selecting Style DNA overwrote user prompt!"
            free_tab = page.locator('[data-testid="motion-entry-free"]')
            assert free_tab.get_attribute("aria-selected") == "true" or free_tab.get_attribute("data-active") == "true", (
                "Should stay in Free Create mode"
            )
            adv_panel = page.locator('[data-testid="motion-advanced-settings-panel"]')
            assert adv_panel.count() == 0, "Advanced Settings should remain collapsed"

            # Verify duration 33s displayed in player timeline
            body_text = page.locator("body").inner_text()
            assert "33.0s" in body_text or "33s" in body_text, "33s duration not reflected in MotionPlayer"

            # Verify Play / Pause / Resume / Replay / Seek controls via MotionPlayer
            play_pause_btn = page.locator('[data-testid="motion-play-pause-btn"]')
            replay_btn = page.locator('[data-testid="motion-replay-btn"]')
            if play_pause_btn.count() == 0:
                # Fallback to toolbar play/pause button
                play_pause_btn = page.locator('button[title*="暂停"], button[title*="播放"], button:has-text("暂停"), button:has-text("播放")').first

            # Read current playback time via runtime message
            def read_time_display() -> float:
                txt = page.evaluate("""() => {
                    const m = document.body.innerText.match(/(\\d+\\.\\d+)s\\s*\\/\\s*33\\.0s/);
                    return m ? parseFloat(m[1]) : -1;
                }""")
                return float(txt)

            t_initial = read_time_display()
            assert t_initial >= 0, "Could not read playback time from MotionPlayer"

            # Pause via MotionPlayer button
            play_pause_btn.click()
            page.wait_for_timeout(250)
            t_paused_1 = read_time_display()
            page.wait_for_timeout(550)
            t_paused_2 = read_time_display()
            assert abs(t_paused_2 - t_paused_1) <= 0.15, f"Time did not freeze on pause: {t_paused_1} -> {t_paused_2}"

            # Resume via MotionPlayer button
            play_pause_btn.click()
            page.wait_for_timeout(650)
            t_resumed = read_time_display()
            assert t_resumed > t_paused_2 + 0.15, f"Time did not advance on resume: {t_paused_2} -> {t_resumed}"

            # Seek via timeline slider / track
            slider = page.locator('input[type="range"]').first
            if slider.count() > 0:
                slider.fill("18")
                slider.dispatch_event("input")
                slider.dispatch_event("change")
            else:
                # Send seek directly via timeline bar click
                page.evaluate("""() => {
                    const iframe = document.querySelector('iframe[sandbox="allow-scripts"]');
                    iframe.contentWindow.postMessage({ type: 'canvloom-seek', timeSec: 18 }, '*');
                }""")
            page.wait_for_timeout(300)
            t_seeked = read_time_display()
            assert abs(t_seeked - 18.0) <= 1.2, f"Seek to 18s failed, got {t_seeked}"

            # Replay via replay button (or postMessage if button has no testid)
            if replay_btn.count() > 0:
                replay_btn.click()
            else:
                page.locator('button[title*="重播"], button[title*="Replay"]').first.click()
            page.wait_for_timeout(350)
            t_replayed = read_time_display()
            assert t_replayed < 3.0, f"Replay did not reset near 0s, got {t_replayed}"

            # Probe all 11 required objects across 6 key timestamps
            key_timestamps = [1.2, 5.6, 10.5, 22.0, 24.8, 27.2]
            seen_object_ids: set[str] = set()
            visible_object_ids: set[str] = set()
            probe_summary = {}
            for ts in key_timestamps:
                probe = probe_iframe_objects(page, ts)
                objs = probe.get("objects", [])
                vis_ids = [o["objectId"] for o in objs if o.get("visible") and float(o.get("effectiveOpacity", 0)) > 0.05]
                for o in objs:
                    seen_object_ids.add(o["objectId"])
                for oid in vis_ids:
                    visible_object_ids.add(oid)
                probe_summary[str(ts)] = {"total": len(objs), "visibleCount": len(vis_ids)}

            missing_ids = [oid for oid in REQUIRED_OBJECT_IDS if oid not in seen_object_ids]
            assert not missing_ids, f"Missing required object probe IDs: {missing_ids}"
            missing_visible = [oid for oid in REQUIRED_OBJECT_IDS if oid not in visible_object_ids]
            assert not missing_visible, f"Required objects never became visible across key timestamps: {missing_visible}"

            # Verify responsive rendering across 4 viewports
            viewport_results = {}
            for vw, vh in RESPONSIVE_VIEWPORTS:
                page.set_viewport_size({"width": vw, "height": vh})
                page.wait_for_timeout(250)
                rect = page.evaluate("""() => {
                    const iframe = document.querySelector('iframe[sandbox="allow-scripts"]');
                    const r = iframe ? iframe.getBoundingClientRect() : null;
                    return r ? { w: Math.round(r.width), h: Math.round(r.height) } : null;
                }""")
                assert rect and rect["w"] >= 280 and rect["h"] >= 150, f"Iframe squished at {vw}x{vh}: {rect}"
                viewport_results[f"{vw}x{vh}"] = rect

            assert len(console_errors) == 0, f"Console/page errors detected: {console_errors}"
            assert len(external_requests) == 0, f"External network requests detected: {external_requests}"
            assert len(paid_api_calls) == 0, f"Unexpected paid API calls: {paid_api_calls}"

            print(
                json.dumps(
                    {
                        "status": "PASS",
                        "frozenCheck": frozen_info,
                        "playback": {
                            "initial": t_initial,
                            "paused": [t_paused_1, t_paused_2],
                            "resumed": t_resumed,
                            "seeked": t_seeked,
                            "replayed": t_replayed,
                        },
                        "probeSummary": probe_summary,
                        "requiredObjectsFound": len(REQUIRED_OBJECT_IDS),
                        "requiredObjectsVisibleAcrossKeyframes": len(REQUIRED_OBJECT_IDS),
                        "responsiveViewports": viewport_results,
                        "consoleErrors": 0,
                        "externalRequests": 0,
                        "paidApiCalls": 0,
                    },
                    ensure_ascii=False,
                    indent=2,
                )
            )
            ctx.close()
        finally:
            browser.close()
    return 0


if __name__ == "__main__":
    sys.exit(main())
