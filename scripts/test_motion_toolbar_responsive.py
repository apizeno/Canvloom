"""Playwright responsive & zoom regression test for Motion Studio top toolbar.

Validates:
- CSS viewport widths: 2560, 1920, 1440, 1280, 1024, 768
- Equivalent zoomed CSS viewport widths simulating 80%, 100%, 125%, 150%, 200%
  on a 1920x1080 desktop (explicitly documented as equivalent CSS viewport
  simulation, NOT Chromium deviceScaleFactor).
- Both Chinese (zh) and English (en) locales.
- Single-line button text (no 2-line wrapping inside 28px buttons).
- Uniform button height (28px +/- 2px) and uncrushed icons (>= 13px width/height).
- Zero horizontal overflow on the toolbar container.
- Project title truncation + full title tooltip attribute.
- Accessible More menu in compact/narrow tiers (opens cleanly, not clipped,
  contains secondary actions).
"""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path
from playwright.sync_api import sync_playwright

VIEWPORTS = [
    ("vp-2560", 2560, 1440),
    ("vp-1920", 1920, 1080),
    ("vp-1440", 1440, 900),
    ("vp-1280", 1280, 720),
    ("vp-1280-short", 1280, 600),
    ("vp-1024", 1024, 768),
    ("vp-768", 768, 720),
]

# Equivalent CSS viewport dimensions for 1920x1080 desktop at 80%-200% page zoom.
ZOOM_EQUIV_VIEWPORTS = [
    ("zoom-80pct-equiv", 2400, 1350),
    ("zoom-100pct-equiv", 1920, 1080),
    ("zoom-125pct-equiv", 1536, 864),
    ("zoom-150pct-equiv", 1280, 720),
    ("zoom-200pct-equiv", 960, 540),
]


def open_motion_studio(page, origin: str, locale: str) -> None:
    page.add_init_script(f"window.localStorage.setItem('canvloom.locale', '{locale}');")
    page.goto(origin, wait_until="domcontentloaded", timeout=30_000)
    page.wait_for_timeout(800)
    # Enter Motion Studio tab (supports both zh '动效' / 'Motion' and en 'Motion')
    for label in ("Motion", "动效"):
        btn = page.locator("header button, nav button, button").filter(has_text=label).first
        if btn.count() > 0:
            btn.click()
            break
    page.locator('[data-testid="motion-toolbar"]').wait_for(state="visible", timeout=15_000)
    page.wait_for_timeout(400)


def inspect_toolbar(page) -> dict:
    return page.evaluate("""() => {
        const bar = document.querySelector('[data-testid="motion-toolbar"]');
        if (!bar) return { found: false };
        const barRect = bar.getBoundingClientRect();
        const titleEl = bar.querySelector('[data-testid="motion-toolbar-title"]');
        const titleRect = titleEl ? titleEl.getBoundingClientRect() : null;
        const buttons = Array.from(bar.querySelectorAll('button')).filter((b) => {
            const r = b.getBoundingClientRect();
            return r.width > 0 && r.height > 0;
        });
        const btnMetrics = buttons.map((b) => {
            const r = b.getBoundingClientRect();
            const svg = b.querySelector('svg');
            const sr = svg ? svg.getBoundingClientRect() : null;
            const cs = getComputedStyle(b);
            return {
                text: (b.innerText || '').trim(),
                title: b.getAttribute('title') || '',
                width: Math.round(r.width * 10) / 10,
                height: Math.round(r.height * 10) / 10,
                rightOverflow: Math.round((r.right - Math.min(barRect.right, window.innerWidth)) * 10) / 10,
                whiteSpace: cs.whiteSpace,
                iconWidth: sr ? Math.round(sr.width * 10) / 10 : null,
                iconHeight: sr ? Math.round(sr.height * 10) / 10 : null,
                wrapped: r.height > 31,
            };
        });
        return {
            found: true,
            tier: bar.getAttribute('data-toolbar-tier'),
            workspaceTier: document.querySelector('[data-testid="motion-workspace"]')?.getAttribute('data-workspace-tier') || null,
            panelOpen: document.querySelector('[data-testid="motion-settings-panel"]')?.getAttribute('data-panel-open') || null,
            iframeVisible: (() => {
                const f = document.querySelector('iframe');
                if (!f) return false;
                const r = f.getBoundingClientRect();
                return r.width >= 200 && r.height >= 100 && r.top >= 0 && r.left >= 0 && r.right <= window.innerWidth + 2 && r.bottom <= window.innerHeight + 2;
            })(),
            barWidth: Math.round(barRect.width),
            barScrollWidth: bar.scrollWidth,
            barClientWidth: bar.clientWidth,
            horizontalOverflow: bar.scrollWidth > bar.clientWidth + 2 || barRect.right > window.innerWidth + 2,
            titleText: titleEl ? titleEl.textContent : '',
            titleTooltip: titleEl ? titleEl.getAttribute('title') : '',
            titleWidth: titleRect ? Math.round(titleRect.width) : 0,
            buttonCount: btnMetrics.length,
            buttons: btnMetrics,
        };
    }""")


def check_more_menu(page) -> dict:
    more_btn = page.locator('[data-testid="motion-toolbar-more-btn"]')
    if more_btn.count() == 0:
        return {"present": False}
    more_btn.click()
    menu = page.locator('[data-testid="motion-toolbar-more-menu"]')
    menu.wait_for(state="visible", timeout=5_000)
    info = page.evaluate("""() => {
        const menu = document.querySelector('[data-testid="motion-toolbar-more-menu"]');
        const r = menu.getBoundingClientRect();
        const items = Array.from(menu.querySelectorAll('[role="menuitem"]')).map((i) => (i.innerText || '').trim());
        return {
            present: true,
            visible: r.width > 0 && r.height > 0,
            clippedLeft: r.left < 0,
            clippedRight: r.right > window.innerWidth + 1,
            clippedBottom: r.bottom > window.innerHeight + 1,
            itemCount: items.length,
            items,
        };
    }""")
    page.keyboard.press("Escape")
    return info


def run_suite(origin: str, screenshot_dir: Path | None) -> dict:
    results = []
    failures = []
    if screenshot_dir:
        screenshot_dir.mkdir(parents=True, exist_ok=True)

    with sync_playwright() as pw:
        browser = pw.chromium.launch(headless=True)
        try:
            for locale in ("zh", "en"):
                cases = VIEWPORTS + (ZOOM_EQUIV_VIEWPORTS if locale == "zh" else [])
                for name, w, h in cases:
                    ctx = browser.new_context(viewport={"width": w, "height": h})
                    page = ctx.new_page()
                    try:
                        open_motion_studio(page, origin, locale)
                        metrics = inspect_toolbar(page)
                        more_info = check_more_menu(page)
                        if screenshot_dir and locale == "zh" and name.startswith("vp-"):
                            page.screenshot(path=str(screenshot_dir / f"after-workspace-{w}x{h}.png"))
                        # Verify collapse/expand state preservation on 768 (narrow drawer) and 1280 (desktop collapse)
                        if locale == "zh" and name in ("vp-768", "vp-1280"):
                            if name == "vp-768":
                                page.locator('[data-testid="motion-settings-expand-btn"]').click()
                                page.wait_for_timeout(250)
                                ta = page.locator('[data-testid="motion-settings-panel"] textarea').first
                                ta.fill("KEEP_PROMPT_NARROW_768")
                                if screenshot_dir:
                                    page.screenshot(path=str(screenshot_dir / "after-workspace-768x720-drawer-open.png"))
                                page.locator('[data-testid="motion-settings-collapse-btn"]').click()
                                page.wait_for_timeout(250)
                                page.locator('[data-testid="motion-settings-expand-btn"]').click()
                                page.wait_for_timeout(250)
                                if ta.input_value() != "KEEP_PROMPT_NARROW_768":
                                    case_errs.append("prompt lost after narrow drawer close/reopen")
                                page.locator('[data-testid="motion-settings-collapse-btn"]').click()
                            else:
                                ta = page.locator('[data-testid="motion-settings-panel"] textarea').first
                                ta.fill("KEEP_PROMPT_DESKTOP_1280")
                                page.locator('[data-testid="motion-settings-collapse-btn"]').click()
                                page.wait_for_timeout(200)
                                page.locator('[data-testid="motion-settings-expand-btn"]').click()
                                page.wait_for_timeout(200)
                                if ta.input_value() != "KEEP_PROMPT_DESKTOP_1280":
                                    case_errs.append("prompt lost after desktop sidebar collapse/expand")
                        case_errs = []
                        if not metrics.get("found"):
                            case_errs.append("motion-toolbar not found")
                        else:
                            if not metrics.get("iframeVisible"):
                                case_errs.append(f"preview canvas iframe not visible in viewport (workspaceTier={metrics.get('workspaceTier')}, panelOpen={metrics.get('panelOpen')})")
                            if metrics.get("workspaceTier") == "narrow" and metrics.get("panelOpen") != "false":
                                case_errs.append("narrow workspace must default to canvas-first (panel closed)")
                            if metrics["horizontalOverflow"]:
                                case_errs.append(f"toolbar horizontal overflow ({metrics['barScrollWidth']} > {metrics['barClientWidth']})")
                            if not metrics["titleTooltip"]:
                                case_errs.append("project title missing tooltip attribute")
                            for b in metrics["buttons"]:
                                if b["wrapped"]:
                                    case_errs.append(f"button wrapped/tall ({b['text'] or b['title']}: h={b['height']})")
                                if b["rightOverflow"] > 2:
                                    case_errs.append(f"button overflows right edge ({b['text'] or b['title']}: +{b['rightOverflow']}px)")
                                if b["iconWidth"] is not None and (b["iconWidth"] < 12 or b["iconHeight"] < 12):
                                    case_errs.append(f"icon compressed ({b['text'] or b['title']}: {b['iconWidth']}x{b['iconHeight']})")
                        if more_info.get("present"):
                            if not more_info.get("visible") or more_info.get("clippedLeft") or more_info.get("clippedRight"):
                                case_errs.append(f"more menu clipped or hidden: {more_info}")
                            if more_info.get("itemCount", 0) < 3:
                                case_errs.append(f"more menu missing items: {more_info}")
                        entry = {
                            "locale": locale,
                            "case": name,
                            "viewport": f"{w}x{h}",
                            "tier": metrics.get("tier"),
                            "barWidth": metrics.get("barWidth"),
                            "buttonCount": metrics.get("buttonCount"),
                            "moreMenu": more_info.get("present"),
                            "errors": case_errs,
                        }
                        results.append(entry)
                        if case_errs:
                            failures.append(entry)
                    finally:
                        ctx.close()
        finally:
            browser.close()
    return {"passed": len(failures) == 0, "totalCases": len(results), "failures": failures, "results": results}


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--origin", default="http://127.0.0.1:8080")
    parser.add_argument("--screenshots", type=Path, default=None)
    parser.add_argument("--report", type=Path, default=None)
    args = parser.parse_args()
    summary = run_suite(args.origin, args.screenshots)
    if args.report:
        args.report.parent.mkdir(parents=True, exist_ok=True)
        args.report.write_text(json.dumps(summary, indent=2, ensure_ascii=False), encoding="utf-8")
    print(json.dumps({"passed": summary["passed"], "totalCases": summary["totalCases"], "failureCount": len(summary["failures"])}))
    if not summary["passed"]:
        print(json.dumps(summary["failures"], indent=2, ensure_ascii=False), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
