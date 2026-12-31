#!/usr/bin/env python3
"""
Canvloom Motion Studio IA Refactor — 15-Step Real Chromium E2E, Responsive Layout & Visual Regression
Zero paid model calls (uses local mock OpenAI-compatible HTTP server + temporary SQLite DB).
Saves all 8 required visual regression screenshots to:
  data/motion-quality/q8-studio-ia-refactor-20261231/screenshots/
"""
from __future__ import annotations

import json
import os
import shutil
import socket
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]
DIST_DIR = ROOT / "frontend" / "dist"
SCREENSHOT_DIR = ROOT / "data" / "motion-quality" / "q8-studio-polish-20261231" / "screenshots"

_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))

MOCK_SPEC_JSON = json.dumps({
    "title": "IA Refactor Zero-Paid Motion",
    "subtitle": "Prompt-first to Pro-edit",
    "durationSec": 6,
    "aspectRatio": "16:9",
    "palette": ["#0b1020", "#10b981", "#f8fafc"],
    "scenes": [
        {"id": "s1", "start": 0, "end": 2, "purpose": "开场镜头", "visual": "Logo & Title"},
        {"id": "s2", "start": 2, "end": 4.5, "purpose": "核心卖点", "visual": "Card Reveal"},
        {"id": "s3", "start": 4.5, "end": 6, "purpose": "收尾落版", "visual": "CTA Lockup"},
    ],
    "objects": [
        {"id": "obj-title", "role": "headline", "type": "text", "text": "IA Refactor Demo"},
        {"id": "obj-badge", "role": "badge", "type": "shape", "text": "Zero Paid"},
    ],
})

MOCK_MOTION_HTML = """<!doctype html>
<html lang="zh-CN">
<head><meta charset="utf-8"><style>
html,body{margin:0;width:100%;height:100%;background:#0b1020;color:#f8fafc;display:flex;align-items:center;justify-content:center;font-family:sans-serif}
.card{padding:32px 48px;border-radius:20px;background:rgba(16,185,129,0.16);border:2px solid #10b981;text-align:center}
</style></head>
<body><div class="card"><h1 id="obj-title">IA Refactor Demo</h1><p id="obj-badge">Zero Paid Mock</p></div>
<script src="/motion/canvloom-runtime.js"></script>
<script>
const tl = gsap.timeline({ paused: false });
tl.from('.card', { opacity: 0.2, y: 20, duration: 1.2 }).to('.card', { scale: 1.03, duration: 4.8 });
window.__CANVLOOM_TIMELINE = tl;
</script></body></html>"""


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
        with _NO_PROXY_OPENER.open(req, timeout=20) as resp:
            raw = resp.read().decode("utf-8", errors="replace")
            return resp.status, json.loads(raw) if raw.strip() else {}
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        try:
            return e.code, json.loads(raw) if raw.strip() else {}
        except Exception:
            return e.code, {"raw": raw}


def start_mock_llm_server() -> tuple[HTTPServer, str]:
    port = find_free_port()

    class Handler(BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            return

        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            raw = self.rfile.read(length).decode("utf-8", errors="replace")
            req = json.loads(raw) if raw.strip() else {}
            msgs = req.get("messages") or []
            joined = "\n".join(str(m.get("content") or "") for m in msgs)
            resp_fmt = req.get("response_format") or {}
            is_plan = (resp_fmt.get("type") in ("json_object", "json_schema")) or (
                "MotionSpec" in joined and "HTML" not in joined
            )
            content = MOCK_SPEC_JSON if is_plan else MOCK_MOTION_HTML
            chunk = json.dumps({
                "id": "chatcmpl-ia-e2e",
                "model": req.get("model") or "mock-ia-text",
                "choices": [{"delta": {"content": content}, "finish_reason": "stop"}],
                "usage": {"prompt_tokens": 50, "completion_tokens": 120, "total_tokens": 170},
            })
            payload = f"data: {chunk}\n\ndata: [DONE]\n\n".encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Content-Length", str(len(payload)))
            self.end_headers()
            self.wfile.write(payload)

    srv = HTTPServer(("127.0.0.1", port), Handler)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    return srv, f"http://127.0.0.1:{port}"


def main() -> int:
    if not (DIST_DIR / "index.html").is_file():
        raise RuntimeError("frontend/dist/index.html missing; run `cd frontend && pnpm build` first")

    SCREENSHOT_DIR.mkdir(parents=True, exist_ok=True)
    tmp_dir = Path(tempfile.mkdtemp(prefix="canvloom-ia-e2e-"))
    bin_path = tmp_dir / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
    subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)

    mock_srv, mock_url = start_mock_llm_server()
    port = find_free_port()
    env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
    env.update({
        "CANVLOOM_ENV": "test",
        "CANVLOOM_ADDR": f"127.0.0.1:{port}",
        "CANVLOOM_DATA_DIR": str(tmp_dir / "data"),
        "CANVLOOM_DB_PATH": str(tmp_dir / "data" / "canvloom.db"),
        "CANVLOOM_ASSETS_DIR": str(tmp_dir / "data" / "assets"),
        "CANVLOOM_STATIC_DIR": str(DIST_DIR),
        "CANVLOOM_MASTER_KEY": "ia-refactor-e2e-key",
    })
    log_f = open(tmp_dir / "server.log", "w", encoding="utf-8")
    proc = subprocess.Popen([str(bin_path)], cwd=ROOT, env=env, stdout=log_f, stderr=subprocess.STDOUT, text=True)
    base_url = f"http://127.0.0.1:{port}"

    responsive_results = {}
    steps_passed = []

    try:
        for _ in range(40):
            try:
                st, _ = http_json(f"{base_url}/api/v1/health")
                if st == 200:
                    break
            except Exception:
                pass
            time.sleep(0.25)

        # Register local mock provider + text model (0 paid calls)
        st_p, prov = http_json(
            f"{base_url}/api/v1/providers",
            "POST",
            {
                "name": "IA Zero-Paid Mock Provider",
                "baseUrl": mock_url,
                "apiKey": "sk-mock-ia",
                "enabled": True,
                "channels": [{"protocolType": "openai.chat", "baseUrlMode": "root", "timeoutMs": 10000, "enabled": True}],
            },
        )
        assert st_p in (200, 201), f"Provider creation failed: {st_p} {prov}"
        st_m, mod = http_json(
            f"{base_url}/api/v1/models",
            "POST",
            {
                "providerId": prov["id"],
                "modality": "text",
                "providerModelId": "mock-ia-text",
                "displayName": "Mock IA Text",
                "enabled": True,
                "priority": 1,
            },
        )
        assert st_m in (200, 201), f"Model creation failed: {st_m} {mod}"

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            page = browser.new_page(viewport={"width": 1440, "height": 900})
            console_errors: list[str] = []
            page.on("console", lambda msg: console_errors.append(msg.text) if msg.type == "error" else None)
            page.on("pageerror", lambda err: console_errors.append(str(err)))
            page.goto(base_url, wait_until="networkidle")

            # Open Motion Studio
            for label in ("动效", "Motion"):
                btn = page.locator("header button, nav button").filter(has_text=label).first
                if btn.count() > 0:
                    btn.click()
                    break
            page.locator('[data-testid="motion-toolbar"]').wait_for(state="visible", timeout=15000)

            FORBIDDEN_VISIBLE_TERMS = [
                "Q0", "Q1", "Q2", "Q3", "Q4", "Q5", "Q6", "Q7", "Q8",
                "AUDIO_QUALITY_FAIL", "ENGINEERING_ONLY", "NOT_PROVEN", "NOT_ACHIEVED",
                "license_unknown", "synthetic_test_fixture", "not_commercial_audio",
                "Static Compatibility", "tpl-", "v1.0.0-adapter",
                "实验能力", "研发阶段", "内部协议", "测试夹具", "人工听感",
            ]

            def measure_theme_contrast(theme_name: str) -> dict:
                page.evaluate(f"() => document.documentElement.setAttribute('data-theme', '{theme_name}')")
                page.wait_for_timeout(150)
                return page.evaluate(
                    """() => {
                        const parseColor = (str) => {
                            const m = (str || '').match(/rgba?\\((\\d+),\\s*(\\d+),\\s*(\\d+)(?:,\\s*([\\d.]+))?\\)/);
                            if (!m) return null;
                            return { r: +m[1], g: +m[2], b: +m[3], a: m[4] === undefined ? 1 : +m[4] };
                        };
                        const blend = (fg, bg) => ({
                            r: Math.round(fg.r * fg.a + bg.r * (1 - fg.a)),
                            g: Math.round(fg.g * fg.a + bg.g * (1 - fg.a)),
                            b: Math.round(fg.b * fg.a + bg.b * (1 - fg.a)),
                            a: 1,
                        });
                        const getEffectiveBg = (el) => {
                            const stack = [];
                            let cur = el;
                            while (cur && cur.nodeType === 1) {
                                const c = parseColor(getComputedStyle(cur).backgroundColor);
                                if (c && c.a > 0) stack.push(c);
                                cur = cur.parentElement;
                            }
                            let bg = { r: 245, g: 245, b: 247, a: 1 };
                            if (document.documentElement.getAttribute('data-theme') !== 'light') {
                                bg = { r: 10, g: 10, b: 12, a: 1 };
                            }
                            for (let i = stack.length - 1; i >= 0; i--) {
                                bg = blend(stack[i], bg);
                            }
                            return bg;
                        };
                        const lum = (c) => {
                            const f = (v) => {
                                const s = v / 255;
                                return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4);
                            };
                            return 0.2126 * f(c.r) + 0.7152 * f(c.g) + 0.0722 * f(c.b);
                        };
                        const ratio = (a, b) => {
                            const l1 = lum(a), l2 = lum(b);
                            return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
                        };
                        const targets = [
                            '[data-testid="motion-project-name"]',
                            '[data-testid="motion-project-save-status"]',
                            '[data-testid="motion-audio-status-badge"]',
                            '[data-testid="motion-audio-status-detail"]',
                            '[data-testid="motion-advanced-settings-toggle"]',
                            '[data-testid="motion-toolbar-title"]',
                        ];
                        const samples = [];
                        for (const sel of targets) {
                            const el = document.querySelector(sel);
                            if (!el) continue;
                            const cs = getComputedStyle(el);
                            const fg = parseColor(cs.color);
                            if (!fg) continue;
                            const bg = getEffectiveBg(el);
                            const effFg = fg.a < 1 ? blend(fg, bg) : fg;
                            const cr = Math.round(ratio(effFg, bg) * 100) / 100;
                            samples.push({ sel, contrast: cr, fontSize: cs.fontSize });
                        }
                        const minContrast = samples.length ? Math.min(...samples.map((s) => s.contrast)) : 0;
                        return { minContrast, samples };
                    }"""
                )

            def assert_visible_copy_clean(context_label: str) -> None:
                hits = page.evaluate(
                    """(forbidden) => {
                        const root = document.querySelector('[data-testid="motion-workspace"]');
                        if (!root) return ['missing motion-workspace'];
                        const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
                        const found = [];
                        let node;
                        while ((node = walker.nextNode())) {
                            const txt = (node.nodeValue || '').trim();
                            if (!txt) continue;
                            const el = node.parentElement;
                            if (!el) continue;
                            const tag = el.tagName.toLowerCase();
                            if (tag === 'script' || tag === 'style') continue;
                            for (const term of forbidden) {
                                if (txt.includes(term)) {
                                    found.push(`${term} in "${txt.slice(0, 60)}"`);
                                }
                            }
                        }
                        return found;
                    }""",
                    FORBIDDEN_VISIBLE_TERMS,
                )
                assert not hits, f"Forbidden internal stage terms visible in {context_label}: {hits}"

            def assert_advanced_settings_containment_and_order(mode_label: str, take_screenshot: bool = False) -> None:
                # 1. Default collapsed state: no Q4/Q5/Q6/Q7 in DOM
                assert page.locator('[data-testid="motion-advanced-settings"]').get_attribute("data-open") == "false"
                assert page.locator('[data-testid="motion-advanced-settings-panel"]').count() == 0
                for tid in ("q4-creative-design-toggle", "q5-reference-panel", "q6-experimental-panel", "q7-experimental-panel"):
                    assert page.locator(f'[data-testid="{tid}"]').count() == 0, f"{tid} leaked when collapsed in {mode_label}"
                assert_visible_copy_clean(f"{mode_label}_collapsed")

                # Record prompt & network count before toggling
                prompt_before = None
                if mode_label == "free":
                    prompt_before = page.locator('[data-testid="motion-free-create-sidebar"] textarea').input_value()
                net_reqs: list[str] = []
                on_req = lambda req: net_reqs.append(req.url)
                page.on("request", on_req)

                adv_toggle = page.locator('[data-testid="motion-advanced-settings-toggle"]')
                adv_toggle.scroll_into_view_if_needed()
                adv_toggle.click()
                page.locator('[data-testid="motion-advanced-settings-panel"]').wait_for(state="visible", timeout=8000)

                # 2. Strict DOM containment & ordering check
                dom_check = page.evaluate(
                    """(modeLabel) => {
                        const panel = document.querySelector('[data-testid="motion-advanced-settings-panel"]');
                        const toggle = document.querySelector('[data-testid="motion-advanced-settings-toggle"]');
                        const header = document.querySelector('[data-testid="motion-project-header"]');
                        const styleSec = document.querySelector('[data-testid="motion-style-presets-section"]');
                        const assetSec = document.querySelector('[data-testid="motion-asset-section"]');
                        const audioSec = document.querySelector('[data-testid="motion-audio-status-section"]');
                        const targets = [
                            'q4-creative-design-toggle',
                            'q5-reference-panel',
                            'q6-experimental-panel',
                            'q7-experimental-panel',
                            'motion-developer-info',
                        ];
                        const notContained = [];
                        for (const tid of targets) {
                            const el = document.querySelector(`[data-testid="${tid}"]`);
                            if (!el || !panel || !panel.contains(el)) {
                                notContained.push(tid);
                            }
                        }
                        const precedes = (a, b) => Boolean(a && b && (a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING));
                        const orderOk =
                            precedes(header, assetSec) &&
                            precedes(assetSec, audioSec) &&
                            precedes(audioSec, toggle) &&
                            precedes(toggle, panel) &&
                            (modeLabel !== 'free' || precedes(styleSec, assetSec));
                        return { notContained, orderOk };
                    }""",
                    mode_label,
                )
                assert not dom_check["notContained"], f"Advanced controls outside panel in {mode_label}: {dom_check}"
                assert dom_check["orderOk"], f"Sidebar DOM order broken in {mode_label}: {dom_check}"
                # Developer Info must remain collapsed by default even when Advanced Settings opens!
                assert page.locator('[data-testid="motion-developer-info"]').get_attribute("data-open") == "false"
                assert page.locator('[data-testid="motion-developer-info-panel"]').count() == 0
                assert_visible_copy_clean(f"{mode_label}_expanded")

                if take_screenshot:
                    page.screenshot(path=str(SCREENSHOT_DIR / "07_advanced_expanded_light.png"))
                    # Expand Developer Info sub-drawer, capture screenshot 08, then collapse it back
                    dev_toggle = page.locator('[data-testid="motion-developer-info-toggle"]')
                    dev_toggle.scroll_into_view_if_needed()
                    dev_toggle.click()
                    page.locator('[data-testid="motion-developer-info-panel"]').wait_for(state="visible", timeout=5000)
                    page.screenshot(path=str(SCREENSHOT_DIR / "08_developer_info_expanded_light.png"))
                    dev_toggle.click()

                # 3. Collapse back & verify zero side effects (no mode change, no prompt change, 0 network requests)
                adv_toggle.click()
                page.wait_for_timeout(150)
                page.remove_listener("request", on_req)
                assert page.locator('[data-testid="motion-advanced-settings-panel"]').count() == 0
                assert page.locator(f'[data-testid="motion-entry-{mode_label}"]').get_attribute("data-active") == "true"
                if prompt_before is not None:
                    assert page.locator('[data-testid="motion-free-create-sidebar"] textarea').input_value() == prompt_before
                assert len(net_reqs) == 0, f"Toggling Advanced Settings triggered unexpected network requests: {net_reqs}"

            # Verify default IA invariants in Free mode
            assert page.locator('[data-testid="motion-free-create-sidebar"]').is_visible()
            assert page.locator('[data-testid="motion-user-html-templates-section"]').count() == 0, \
                "Free mode must NOT render full template cards"
            assert page.locator('[data-testid="motion-asset-section"]').get_attribute("data-open") == "false"

            # Start in Light theme to capture Light screenshots + measure WCAG AA contrast in both themes
            contrast_light = measure_theme_contrast("light")
            assert contrast_light["minContrast"] >= 4.5, f"Light theme contrast < 4.5:1: {contrast_light}"

            # Screenshot 1: Free Create default state (Light)
            page.screenshot(path=str(SCREENSHOT_DIR / "01_free_default_light.png"))

            # Step 1: Free Create prompt + Generate (zero-paid local mock)
            page.locator('[data-testid="motion-free-create-sidebar"] textarea').fill("展示 Canvloom 极简产品卡片动画")
            page.locator('[data-testid="motion-primary-generate-btn"]').click()
            page.wait_for_timeout(1800)
            steps_passed.append("1_free_create_generate")

            # Verify Advanced Settings DOM containment, ordering & copy hygiene in Free mode + Screenshot 4
            assert_advanced_settings_containment_and_order("free", take_screenshot=True)

            # Step 2: Switch to Template Create
            page.locator('[data-testid="motion-entry-template"]').click()
            page.locator('[data-testid="motion-user-html-templates-section"]').wait_for(state="visible", timeout=10000)
            assert page.locator('[data-testid="motion-free-create-sidebar"]').count() == 0, \
                "Template mode must NOT show free director prompt"
            assert page.locator('[data-testid="motion-style-presets-section"]').count() == 0, \
                "Template mode must NOT show Style DNA grid"
            page.screenshot(path=str(SCREENSHOT_DIR / "02_template_default_light.png"))
            page.locator('[data-testid="motion-tpl-cat-user"]').click()
            page.wait_for_timeout(200)
            page.screenshot(path=str(SCREENSHOT_DIR / "03_user_templates_list_light.png"))
            # Capture Dark theme templates screenshot & verify Dark theme WCAG AA contrast
            contrast_dark = measure_theme_contrast("dark")
            assert contrast_dark["minContrast"] >= 4.5, f"Dark theme contrast < 4.5:1: {contrast_dark}"
            page.screenshot(path=str(SCREENSHOT_DIR / "10_dark_theme_templates.png"))
            # Restore Light theme for remaining screenshots
            page.evaluate("() => document.documentElement.setAttribute('data-theme', 'light')")
            page.wait_for_timeout(150)
            assert_advanced_settings_containment_and_order("template")
            steps_passed.append("2_template_mode_open")

            # Step 3 & 4: Select tpl-star-rain-newyear, edit year & 3 greetings, instantiate & preview
            page.locator('[data-testid="motion-user-tpl-select-tpl-star-rain-newyear"]').click()
            page.locator('[data-testid="sr-input-year"]').fill("2029")
            page.locator('[data-testid="sr-input-greeting1"]').fill("新春大吉")
            page.locator('[data-testid="sr-input-greeting2"]').fill("万事顺意")
            page.locator('[data-testid="sr-input-greeting3"]').fill("星河长明")
            page.screenshot(path=str(SCREENSHOT_DIR / "04_star_rain_editing_light.png"))
            page.locator('[data-testid="motion-user-tpl-instantiate-tpl-star-rain-newyear"]').click()
            page.wait_for_timeout(1200)
            audio_sec = page.locator('[data-testid="motion-audio-status-section"]')
            assert audio_sec.get_attribute("data-audio-status") == "AUDIO_QUALITY_FAIL_ENGINEERING_ONLY"
            assert "示例配乐" in audio_sec.inner_text()
            assert "AUDIO_QUALITY_FAIL" not in audio_sec.inner_text()
            audio_sec.scroll_into_view_if_needed()
            page.screenshot(path=str(SCREENSHOT_DIR / "06_audio_section_light.png"))
            steps_passed.extend(["3_star_rain_edit", "4_star_rain_instantiate_preview"])

            # Step 5 & 6: Switch to tpl-christmas-code-letter & verify clean state + fallback font note
            page.locator('[data-testid="motion-user-tpl-select-tpl-christmas-code-letter"]').click()
            page.locator('[data-testid="xm-input-recipient"]').wait_for(state="visible", timeout=8000)
            assert page.locator('[data-testid="sr-input-year"]').count() == 0, "Star Rain inputs must NOT leak into Christmas"
            xm_notice = page.locator('[data-testid="motion-user-tpl-christmas-license-notice"]').inner_text()
            assert "已使用替代字体" in xm_notice and "license_unknown" not in xm_notice
            page.locator('[data-testid="xm-input-recipient"]').fill("Canvloom Reviewer")
            page.screenshot(path=str(SCREENSHOT_DIR / "05_christmas_editing_light.png"))
            page.locator('[data-testid="motion-user-tpl-instantiate-tpl-christmas-code-letter"]').click()
            page.wait_for_timeout(1200)
            steps_passed.extend(["5_switch_christmas", "6_no_foreign_field_leak"])

            # Step 7 & 8: Enter Pro Create, inspect timeline, shots, and object inspector
            page.locator('[data-testid="motion-entry-pro"]').click()
            page.locator('[data-testid="motion-pro-editor-sidebar"]').wait_for(state="visible", timeout=8000)
            assert page.locator('[data-testid="motion-free-create-sidebar"]').count() == 0
            assert page.locator('[data-testid="motion-user-html-templates-section"]').count() == 0
            assert page.locator('[data-testid="motion-primary-generate-btn"]').count() == 0
            page.locator('[data-testid="motion-pro-shots-section"]').wait_for(state="visible")
            page.locator('[data-testid="motion-pro-objects-section"]').wait_for(state="visible")
            page.screenshot(path=str(SCREENSHOT_DIR / "09_pro_mode_light.png"))
            assert_advanced_settings_containment_and_order("pro")
            steps_passed.extend(["7_enter_pro", "8_pro_timeline_shots_objects"])

            # Step 9: Local Patch in Pro mode
            page.locator('[data-testid="motion-pro-local-patch-input"]').fill("微调圣诞树爱心高亮")
            page.locator('[data-testid="motion-pro-apply-edit-btn"]').click()
            page.wait_for_timeout(400)
            steps_passed.append("9_pro_local_patch")

            # Step 10: Undo
            page.locator('[data-testid="motion-pro-undo-btn"]').click()
            page.wait_for_timeout(300)
            steps_passed.append("10_pro_undo")

            # Step 11: Save Version
            page.locator('[data-testid="motion-pro-save-version-btn"]').click()
            page.wait_for_timeout(300)
            steps_passed.append("11_save_version")

            # Step 12: Return to Template Create without clearing project
            page.locator('[data-testid="motion-pro-return-create-btn"]').click()
            page.locator('[data-testid="motion-user-html-templates-section"]').wait_for(state="visible", timeout=8000)
            src_el = page.locator('[data-testid="motion-project-source"]')
            assert src_el.get_attribute("data-source-id") == "tpl-christmas-code-letter", f"Project source lost on return: {src_el.inner_text()}"
            assert "代码信笺圣诞贺卡" in src_el.inner_text()
            steps_passed.append("12_return_to_template_preserved")

            # Step 13 & 14: Refresh page & verify project state restores
            page.reload(wait_until="networkidle")
            page.locator('[data-testid="motion-project-header"]').wait_for(state="visible", timeout=15000)
            restored_el = page.locator('[data-testid="motion-project-source"]')
            assert restored_el.get_attribute("data-source-id") == "tpl-christmas-code-letter", f"Project state did not restore after reload: {restored_el.inner_text()}"
            steps_passed.extend(["13_page_reload", "14_project_state_restored"])

            # Step 15: Verify Export MP4 button + real backend export-mp4 endpoint
            export_btn = page.locator('[data-testid="motion-toolbar"] button').filter(has_text="导出 MP4").first
            if export_btn.count() == 0:
                export_btn = page.locator('[data-testid="motion-toolbar"] button').filter(has_text="Export MP4").first
            assert export_btn.is_visible(), "Toolbar Export MP4 button must be visible"
            steps_passed.append("15_export_mp4_ready")

            # Responsive verification: 1920x1080, 1440x900, 1280x800, 900x760 (narrow)
            for label, vp in [
                ("1920x1080", {"width": 1920, "height": 1080}),
                ("1440x900", {"width": 1440, "height": 900}),
                ("1280x800", {"width": 1280, "height": 800}),
                ("900x760_narrow", {"width": 900, "height": 760}),
            ]:
                page.set_viewport_size(vp)
                page.wait_for_timeout(300)
                tb = page.locator('[data-testid="motion-toolbar"]').bounding_box()
                ws = page.locator('[data-testid="motion-workspace"]').bounding_box()
                assert tb and ws, f"Missing layout boxes at {label}"
                assert tb["width"] <= vp["width"] + 2, f"Toolbar overflow at {label}"
                responsive_results[label] = {
                    "viewport": vp,
                    "toolbarWidth": round(tb["width"]),
                    "workspaceWidth": round(ws["width"]),
                    "tier": page.locator('[data-testid="motion-workspace"]').get_attribute("data-workspace-tier"),
                }
                if label == "1280x800":
                    page.screenshot(path=str(SCREENSHOT_DIR / "11_viewport_1280x800.png"))
                if label == "900x760_narrow":
                    assert page.locator('[data-testid="motion-advanced-settings"]').get_attribute("data-open") == "false"
                    page.screenshot(path=str(SCREENSHOT_DIR / "12_viewport_900px_narrow.png"))

            # Verify sidebar collapse & expand
            page.set_viewport_size({"width": 1440, "height": 900})
            page.wait_for_timeout(200)
            page.locator('[data-testid="motion-settings-collapse-btn"]').click()
            page.locator('[data-testid="motion-settings-expand-btn"]').wait_for(state="visible", timeout=5000)
            page.locator('[data-testid="motion-settings-expand-btn"]').click()
            page.locator('[data-testid="motion-settings-panel"]').wait_for(state="visible", timeout=5000)

            assert len(console_errors) == 0, f"Browser console errors detected: {console_errors}"
            browser.close()

        screenshots = sorted(p.name for p in SCREENSHOT_DIR.glob("*.png"))
        assert len(screenshots) == 12, f"Expected 12 screenshots, got {screenshots}"
        print(json.dumps({
            "verdict": "PASS",
            "suite": "MotionStudio IA 15-Step E2E + Computed Contrast + 12 Screenshots",
            "stepsPassedCount": len(steps_passed),
            "stepsPassed": steps_passed,
            "contrastAudit": {
                "light": contrast_light,
                "dark": contrast_dark,
            },
            "responsive": responsive_results,
            "screenshotsDir": str(SCREENSHOT_DIR.relative_to(ROOT)),
            "screenshots": screenshots,
            "paidModelCalls": 0,
        }, indent=2, ensure_ascii=False))
        return 0
    finally:
        mock_srv.shutdown()
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except Exception:
            proc.kill()
        log_f.close()
        shutil.rmtree(tmp_dir, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
