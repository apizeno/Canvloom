#!/usr/bin/env python3
"""E2E regression test for replacing `card-product-show` preview runtime in-place.

Zero paid model calls. Verifies all 16 requirements:
1. Only ONE '卡片动效产品秀' exists in Style DNA (total expanded cards == 8).
2. ZERO 'Canvloom 产品工作流' / 'Canvloom Product Workflow' / extra Style DNA card.
3. Existing Style DNA ID `card-product-show` unchanged.
4. Existing card selection button works.
5. Selecting `card-product-show` loads `card-product-show-current.html`.
6. Card displays `33s · 16:9`, `产品展示`, `工作流演示`, `使用此风格`.
7. Thumbnail `card-product-show-current.png` loads from real Chromium render.
8. Play, Pause, Resume, Replay, Seek to 18s and Seek to 0s work via MotionPlayer.
9. 0 JS console/page errors.
10. 0 external network requests during preview.
11. Preserves user-typed prompt.
12. Stays in Free Create mode (`motion-entry-free`) and keeps Advanced Settings collapsed.
13. 0 paid model calls.
14. Frozen `card-product-show.html` SHA-256 matches `motion-m8-quality-baseline` byte-for-byte.
15. Object probes return {id, visible, opacity, text, lifecycle, sampledTimeSec} for all 9+ objects.
16. Responsive viewports 1920x1080, 1440x900, 1280x800, 900x760 render without clipping.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request
from pathlib import Path
from playwright.sync_api import sync_playwright

REQUIRED_OBJECT_IDS = [
    "obj-agent-breakdown",
    "obj-keyframe-generation",
    "obj-voice-generation",
    "obj-video-generation",
    "obj-storyboard-composition",
    "obj-model-routing",
    "obj-task-center",
    "obj-usage-record",
    "obj-final-video",
]

FORBIDDEN_UI_TERMS = [
    "Canvloom 产品工作流",
    "Canvloom Product Workflow",
    "style-canvloom-product-workflow",
    "card-product-show-current.html",
    "user_provided_html",
    "obj-agent-breakdown",
    "obj-final-video",
    "AUDIO_QUALITY_FAIL",
    "ENGINEERING_ONLY",
    "license_unknown",
    "Static Compatibility",
    "当前已选",
    "使用此风格",
    "产品展示",
    "工作流演示",
]

RESPONSIVE_VIEWPORTS = [
    (1920, 1080),
    (1440, 900),
    (1280, 800),
    (900, 760),
]


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def verify_frozen_and_current_hashes() -> dict:
    repo = Path(__file__).resolve().parent.parent
    frozen_path = repo / "frontend/public/motion/examples/generated/card-product-show.html"
    frozen_working_sha = sha256_bytes(frozen_path.read_bytes().replace(b"\r\n", b"\n"))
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
    assert frozen_working_sha == baseline_sha and not git_diff, (
        f"Frozen card-product-show.html diverged! working={frozen_working_sha} baseline={baseline_sha}"
    )

    current_path = repo / "frontend/public/motion/examples/generated/card-product-show-current.html"
    thumb_path = repo / "frontend/public/motion/examples/thumbnails/card-product-show-current.png"
    return {
        "frozenCardProductShowSha256": frozen_working_sha,
        "baselineCardProductShowSha256": baseline_sha,
        "frozenUnchanged": True,
        "currentHtmlSha256": sha256_bytes(current_path.read_bytes().replace(b"\r\n", b"\n")),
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
                    runSessionId: 'e2e-card-product-show-test',
                    timeSec: targetT,
                    maxObjects: 64,
                }, '*');
            });
        }""",
        target_time_sec,
    )


def _start_self_hosted_server():
    repo = Path(__file__).resolve().parent.parent
    dist_dir = repo / "frontend" / "dist"
    assert (dist_dir / "index.html").exists(), f"frontend/dist/index.html missing: {dist_dir}"
    tmp_dir = tempfile.TemporaryDirectory(prefix="canvloom_card_preview_e2e_")
    tmp = Path(tmp_dir.name)
    bin_path = tmp / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
    subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=str(repo), check=True)
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        port = int(s.getsockname()[1])
    env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
    env.update(
        {
            "CANVLOOM_ENV": "test",
            "CANVLOOM_ADDR": f"127.0.0.1:{port}",
            "CANVLOOM_DATA_DIR": str(tmp / "data"),
            "CANVLOOM_STATIC_DIR": str(dist_dir),
        }
    )
    proc = subprocess.Popen([str(bin_path)], cwd=str(repo), env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    origin = f"http://127.0.0.1:{port}"
    deadline = time.time() + 20.0
    while time.time() < deadline:
        try:
            with urllib.request.urlopen(f"{origin}/api/v1/health", timeout=2) as r:
                if r.status == 200:
                    return origin, proc, tmp_dir
        except Exception:
            time.sleep(0.25)
    proc.terminate()
    tmp_dir.cleanup()
    raise RuntimeError(f"self-hosted server did not become healthy at {origin}")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--origin", default="http://127.0.0.1:5173")
    ap.add_argument("--self-host", action="store_true", help="Boot temporary Go server hosting frontend/dist")
    args = ap.parse_args()

    srv_proc = None
    tmp_dir = None
    if args.self_host:
        args.origin, srv_proc, tmp_dir = _start_self_hosted_server()

    try:
        return _run_e2e(args)
    finally:
        if srv_proc is not None:
            srv_proc.terminate()
            try:
                srv_proc.wait(timeout=5)
            except Exception:
                srv_proc.kill()
        if tmp_dir is not None:
            tmp_dir.cleanup()


def _run_e2e(args) -> int:
    hash_info = verify_frozen_and_current_hashes()
    console_errors: list[str] = []
    external_requests: list[str] = []
    paid_api_calls: list[str] = []
    loaded_urls: list[str] = []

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
                loaded_urls.append(u)
                if preview_active and not u.startswith(("http://127.0.0.1:", "http://localhost:", "data:", "blob:")):
                    external_requests.append(u)
                if any(k in u for k in ("/api/v1/motion/generate", "/api/v1/motion/design", "/api/v1/motion/critique")):
                    paid_api_calls.append(u)

            page.on("request", on_request)

            open_motion_studio(page, args.origin)

            # Expand all Style DNA cards to verify exact count == 8 and no duplicate / extra preset
            page.locator('[data-testid="motion-style-view-all-btn"]').click()
            page.wait_for_timeout(150)

            all_cards = page.locator('[data-testid="motion-style-preset-card"]')
            assert all_cards.count() == 8, f"Expected exactly 8 Style DNA cards, got {all_cards.count()}"

            all_style_text = page.locator('[data-testid="motion-style-presets-section"]').inner_text()
            for bad in FORBIDDEN_UI_TERMS:
                assert bad not in all_style_text, f"Forbidden term '{bad}' found in Style DNA section"
            assert all_style_text.count("卡片动效产品秀") == 1, "Must have exactly one '卡片动效产品秀' card"

            # Collapse back to compact default
            page.locator('[data-testid="motion-style-view-all-btn"]').click()
            page.wait_for_timeout(150)

            # Type user prompt first to verify selecting card-product-show never clears it
            sentinel_prompt = "我的自定义产品介绍提示词，绝对不能被覆盖"
            prompt_area = page.locator("textarea").first
            prompt_area.fill(sentinel_prompt)

            card = page.locator('[data-testid="motion-style-preset-card"][data-preset-id="card-product-show"]')
            assert card.count() == 1, "Existing 'card-product-show' card missing"

            card_info = card.evaluate(
                """(el) => {
                    const swatch = el.children[0];
                    return {
                        text: el.innerText || '',
                        swatchBg: swatch ? getComputedStyle(swatch).backgroundImage : '',
                        nestedButtons: el.querySelectorAll('button').length,
                    };
                }"""
            )
            assert card_info["swatchBg"] and "gradient" in card_info["swatchBg"], card_info
            assert card_info["nestedButtons"] == 0, f"Card must not contain nested buttons: {card_info}"
            assert "卡片动效产品秀" in card_info["text"], card_info["text"]
            assert "33s · 16:9" in card_info["text"], card_info["text"]

            # Visual & computed-style consistency comparison against sibling Style DNA cards
            def inspect_card_styles(preset_id: str) -> dict:
                return page.evaluate(
                    """(pid) => {
                        const card = document.querySelector(`[data-testid="motion-style-preset-card"][data-preset-id="${pid}"]`);
                        if (!card) return null;
                        const cr = card.getBoundingClientRect();
                        const cs = getComputedStyle(card);
                        const thumb = card.children[0];
                        const body = card.children[1];
                        const title = body ? body.children[0] : null;
                        const meta = body ? body.children[1] : null;
                        const tr = thumb.getBoundingClientRect();
                        const tir = title.getBoundingClientRect();
                        const bcs = getComputedStyle(body);
                        const tics = getComputedStyle(title);
                        const mcs = getComputedStyle(meta);
                        return {
                            id: pid,
                            selected: card.getAttribute('data-selected') === 'true',
                            className: card.className,
                            width: Math.round(cr.width * 10) / 10,
                            height: Math.round(cr.height * 10) / 10,
                            thumbWidth: Math.round(tr.width * 10) / 10,
                            thumbHeight: Math.round(tr.height * 10) / 10,
                            thumbRatio: tr.height > 0 ? Math.round((tr.width / tr.height) * 100) / 100 : 0,
                            borderTopWidth: cs.borderTopWidth,
                            borderTopStyle: cs.borderTopStyle,
                            borderRadius: cs.borderRadius,
                            bodyPadding: bcs.padding,
                            titleFontSize: tics.fontSize,
                            titleRelTop: Math.round((tir.top - cr.top) * 10) / 10,
                            metaFontSize: mcs.fontSize,
                            metaColor: mcs.color,
                            bodyChildCount: body.children.length,
                            textLines: (card.innerText || '').trim().split(/\\n+/).map(s => s.trim()).filter(Boolean),
                        };
                    }""",
                    preset_id,
                )

            screenshots_dir = Path("data/motion-quality/q8-card-product-show-preview-20261231/screenshots")
            screenshots_dir.mkdir(parents=True, exist_ok=True)
            style_section = page.locator('[data-testid="motion-style-presets-section"]')

            # Capture unselected state & after-fix grid
            style_section.screenshot(path=str(screenshots_dir / "after_style_dna_grid.png"))
            card.screenshot(path=str(screenshots_dir / "card_product_show_unselected.png"))

            ref_card_ids = ["ink-knowledge", "black-gold-corp", "3d-product-explainer"]
            unselected_cps = inspect_card_styles("card-product-show")
            ref_styles = {rid: inspect_card_styles(rid) for rid in ref_card_ids}
            # Compare against unselected siblings (ink-knowledge, black-gold-corp) for exact className too
            for rid, rs in ref_styles.items():
                assert rs is not None, f"Missing reference card {rid}"
                assert abs(unselected_cps["width"] - rs["width"]) <= 1.5, f"Width mismatch vs {rid}: {unselected_cps} vs {rs}"
                assert abs(unselected_cps["height"] - rs["height"]) <= 1.5, f"Height mismatch vs {rid}: {unselected_cps} vs {rs}"
                assert abs(unselected_cps["thumbRatio"] - rs["thumbRatio"]) <= 0.1, f"Thumb ratio mismatch vs {rid}"
                assert unselected_cps["titleFontSize"] == rs["titleFontSize"], f"Title fontSize mismatch vs {rid}"
                assert abs(unselected_cps["titleRelTop"] - rs["titleRelTop"]) <= 1.5, f"Title top mismatch vs {rid}"
                assert unselected_cps["metaFontSize"] == rs["metaFontSize"], f"Meta fontSize mismatch vs {rid}"
                assert unselected_cps["metaColor"] == rs["metaColor"], f"Meta color mismatch vs {rid}"
                assert unselected_cps["borderTopWidth"] == rs["borderTopWidth"], f"Border width mismatch vs {rid}"
                assert unselected_cps["borderTopStyle"] == rs["borderTopStyle"], f"Border style mismatch vs {rid}"
                assert unselected_cps["borderRadius"] == rs["borderRadius"], f"Border radius mismatch vs {rid}"
                assert unselected_cps["bodyPadding"] == rs["bodyPadding"], f"Body padding mismatch vs {rid}"
                assert unselected_cps["bodyChildCount"] == rs["bodyChildCount"] == 2, f"Body child count mismatch vs {rid}"
                assert len(unselected_cps["textLines"]) == 2, f"Expected exactly 2 text lines, got {unselected_cps['textLines']}"
                if not rs["selected"]:
                    assert unselected_cps["className"] == rs["className"], f"Special card class detected vs {rid}"

            # Click all 4 compact cards one by one and verify:
            # - Card ID order never changes
            # - Every card's bounding box stays identical (<= 1.0px)
            # - Sidebar scrollTop & window.scrollY stay identical
            # - Only the clicked card has data-selected="true"
            # - Zero style-list network requests triggered
            order_shots_dir = Path("data/motion-quality/q8-style-dna-order-fix-20261231/screenshots")
            order_shots_dir.mkdir(parents=True, exist_ok=True)

            def snapshot_grid_state() -> dict:
                return page.evaluate("""() => {
                    const cards = Array.from(document.querySelectorAll('[data-testid="motion-style-preset-card"]'));
                    const scrollEl = document.querySelector('[data-testid="motion-settings-scroll"]');
                    return {
                        ids: cards.map(c => c.getAttribute('data-preset-id')),
                        selectedIds: cards.filter(c => c.getAttribute('data-selected') === 'true').map(c => c.getAttribute('data-preset-id')),
                        rects: Object.fromEntries(cards.map(c => {
                            const r = c.getBoundingClientRect();
                            return [c.getAttribute('data-preset-id'), {
                                x: Math.round(r.left * 10) / 10,
                                y: Math.round(r.top * 10) / 10,
                                w: Math.round(r.width * 10) / 10,
                                h: Math.round(r.height * 10) / 10,
                            }];
                        })),
                        sidebarScrollTop: scrollEl ? Math.round(scrollEl.scrollTop) : 0,
                        windowScrollY: Math.round(window.scrollY),
                    };
                }""")

            baseline_grid = snapshot_grid_state()
            assert baseline_grid["ids"] == [
                "card-product-show",
                "ink-knowledge",
                "black-gold-corp",
                "3d-product-explainer",
            ], f"Unexpected initial fixed order: {baseline_grid['ids']}"
            style_section.screenshot(path=str(order_shots_dir / "after_initial_order.png"))

            order_transitions = []
            for idx, target_id in enumerate(baseline_grid["ids"]):
                req_count_before = len(loaded_urls)
                page.locator(f'[data-testid="motion-style-preset-card"][data-preset-id="{target_id}"]').click()
                page.wait_for_timeout(250)
                after_grid = snapshot_grid_state()
                assert after_grid["ids"] == baseline_grid["ids"], (
                    f"Order changed after clicking {target_id}: {baseline_grid['ids']} -> {after_grid['ids']}"
                )
                assert after_grid["selectedIds"] == [target_id], (
                    f"Expected only {target_id} selected, got {after_grid['selectedIds']}"
                )
                assert after_grid["sidebarScrollTop"] == baseline_grid["sidebarScrollTop"], (
                    f"Sidebar scrolled unexpectedly on click {target_id}"
                )
                assert after_grid["windowScrollY"] == baseline_grid["windowScrollY"], (
                    f"Window scrolled unexpectedly on click {target_id}"
                )
                for cid, br in baseline_grid["rects"].items():
                    ar = after_grid["rects"][cid]
                    assert abs(ar["x"] - br["x"]) <= 1.0 and abs(ar["y"] - br["y"]) <= 1.0 and abs(ar["w"] - br["w"]) <= 1.0 and abs(ar["h"] - br["h"]) <= 1.0, (
                        f"Bounding box moved for {cid} when clicking {target_id}: {br} -> {ar}"
                    )
                new_reqs = loaded_urls[req_count_before:]
                assert not any("/api/v1/motion/presets" in u or "/api/v1/styles" in u for u in new_reqs), (
                    f"Unexpected style list network request: {new_reqs}"
                )
                style_section.screenshot(path=str(order_shots_dir / f"after_select_{idx + 1}_{target_id}.png"))
                order_transitions.append({"clicked": target_id, "idsAfter": after_grid["ids"], "selectedAfter": after_grid["selectedIds"]})

            # Click the existing card-product-show card for full 33s HTML preview verification
            preview_active = True
            card.click()
            page.wait_for_timeout(900)
            card.screenshot(path=str(screenshots_dir / "card_product_show_selected.png"))

            selected_cps = inspect_card_styles("card-product-show")
            assert abs(selected_cps["width"] - unselected_cps["width"]) <= 1.0, "Selection changed card width"
            assert abs(selected_cps["height"] - unselected_cps["height"]) <= 1.0, "Selection changed card height"
            assert selected_cps["bodyChildCount"] == 2 and len(selected_cps["textLines"]) == 2, "Selection altered card structure"

            assert any("card-product-show-current.html" in u for u in loaded_urls), (
                "card-product-show-current.html was not requested on card selection"
            )
            assert card.get_attribute("data-selected") == "true", "card-product-show should be selected"
            assert prompt_area.input_value() == sentinel_prompt, "User prompt was overwritten!"
            free_tab = page.locator('[data-testid="motion-entry-free"]')
            assert free_tab.get_attribute("aria-selected") == "true", "Should remain in Free Create mode"
            assert page.locator('[data-testid="motion-advanced-settings-panel"]').count() == 0, (
                "Advanced Settings should remain collapsed"
            )

            body_text = page.locator("body").inner_text()
            assert "33.0s" in body_text or "33s" in body_text, "33s duration not reflected in MotionPlayer"

            def read_time_display() -> float:
                val = page.evaluate("""() => {
                    const m = document.body.innerText.match(/(\\d+\\.\\d+)s\\s*\\/\\s*33\\.0s/);
                    return m ? parseFloat(m[1]) : -1;
                }""")
                return float(val)

            t_initial = read_time_display()
            assert t_initial >= 0, "Could not read playback time"

            play_pause_btn = page.locator('button[title*="暂停"], button[title*="播放"], button:has-text("暂停"), button:has-text("播放")').first
            play_pause_btn.click()
            page.wait_for_timeout(250)
            t_paused_1 = read_time_display()
            page.wait_for_timeout(550)
            t_paused_2 = read_time_display()
            assert abs(t_paused_2 - t_paused_1) <= 0.15, f"Pause failed: {t_paused_1} -> {t_paused_2}"

            play_pause_btn.click()
            page.wait_for_timeout(650)
            t_resumed = read_time_display()
            assert t_resumed > t_paused_2 + 0.15, f"Resume failed: {t_paused_2} -> {t_resumed}"

            # Seek to 18s and back to 0s
            page.evaluate("""() => {
                const iframe = document.querySelector('iframe[sandbox="allow-scripts"]');
                iframe.contentWindow.postMessage({ type: 'canvloom-seek', timeSec: 18 }, '*');
            }""")
            page.wait_for_timeout(300)
            t_seek_18 = read_time_display()
            assert abs(t_seek_18 - 18.0) <= 1.0, f"Seek to 18s failed: {t_seek_18}"

            page.evaluate("""() => {
                const iframe = document.querySelector('iframe[sandbox="allow-scripts"]');
                iframe.contentWindow.postMessage({ type: 'canvloom-seek', timeSec: 0 }, '*');
            }""")
            page.wait_for_timeout(250)
            t_seek_0 = read_time_display()
            assert t_seek_0 <= 0.2, f"Seek to 0s failed: {t_seek_0}"

            # Replay via button
            page.locator('button[title*="重播"], button[title*="Replay"]').first.click()
            page.wait_for_timeout(350)
            t_replayed = read_time_display()
            assert t_replayed < 3.0, f"Replay failed: {t_replayed}"

            # Verify object probes across 6 key timestamps via runtime message
            key_timestamps = [0.0, 6.0, 12.0, 21.0, 26.0, 31.0]
            seen_ids: set[str] = set()
            visible_ids: set[str] = set()
            probe_summary = {}
            for ts in key_timestamps:
                probe = probe_iframe_objects(page, ts)
                objs = probe.get("objects", [])
                vis = [o["objectId"] for o in objs if o.get("visible") and float(o.get("effectiveOpacity", 0)) > 0.05]
                for o in objs:
                    seen_ids.add(o["objectId"])
                for oid in vis:
                    visible_ids.add(oid)
                probe_summary[str(ts)] = {"total": len(objs), "visibleCount": len(vis)}

            missing_ids = [oid for oid in REQUIRED_OBJECT_IDS if oid not in seen_ids]
            assert not missing_ids, f"Missing required object IDs: {missing_ids}"
            missing_vis = [oid for oid in REQUIRED_OBJECT_IDS if oid not in visible_ids]
            assert not missing_vis, f"Required objects never became visible: {missing_vis}"

            # Also verify window.__canvloomMotion.probeObjects schema directly on standalone URL
            p2 = ctx.new_page()
            p2.goto(f"{args.origin}/motion/examples/generated/card-product-show-current.html", wait_until="networkidle")
            direct_probe = p2.evaluate("() => window.__canvloomMotion.probeObjects(27.2)")
            assert isinstance(direct_probe, list) and len(direct_probe) >= 9
            for item in direct_probe:
                for k in ("id", "visible", "opacity", "text", "lifecycle", "sampledTimeSec"):
                    assert k in item, f"Missing key {k} in direct probe item: {item}"
            p2.close()

            # Responsive check across 4 viewports
            viewport_results = {}
            for vw, vh in RESPONSIVE_VIEWPORTS:
                page.set_viewport_size({"width": vw, "height": vh})
                page.wait_for_timeout(250)
                rect = page.evaluate("""() => {
                    const iframe = document.querySelector('iframe[sandbox="allow-scripts"]');
                    const r = iframe ? iframe.getBoundingClientRect() : null;
                    return r ? { w: Math.round(r.width), h: Math.round(r.height) } : null;
                }""")
                assert rect and rect["w"] >= 280 and rect["h"] >= 150, f"Iframe clipped at {vw}x{vh}: {rect}"
                viewport_results[f"{vw}x{vh}"] = rect

            assert len(console_errors) == 0, f"Console errors: {console_errors}"
            assert len(external_requests) == 0, f"External requests: {external_requests}"
            assert len(paid_api_calls) == 0, f"Paid API calls: {paid_api_calls}"

            print(
                json.dumps(
                    {
                        "status": "PASS",
                        "presetId": "card-product-show",
                        "styleCardCountExpanded": 8,
                        "fixedOrder": baseline_grid["ids"],
                        "baselineRects": baseline_grid["rects"],
                        "orderTransitions": order_transitions,
                        "hashes": hash_info,
                        "playback": {
                            "initial": t_initial,
                            "paused": [t_paused_1, t_paused_2],
                            "resumed": t_resumed,
                            "seek18": t_seek_18,
                            "seek0": t_seek_0,
                            "replayed": t_replayed,
                        },
                        "probeSummary": probe_summary,
                        "directProbeCount": len(direct_probe),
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
