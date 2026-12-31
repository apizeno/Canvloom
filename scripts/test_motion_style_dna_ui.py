#!/usr/bin/env python3
"""Playwright regression test for Motion Studio Style DNA area & unified scrollbars.

Validates:
- Standard desktop/compact/narrow viewports: 1920x1080, 1440x900, 1280x720,
  1280x600, 1024x768, 768x720.
- Equivalent browser zoom CSS viewports: 80% (2400x1350), 125% (1536x864),
  200% (960x540).
- Both zh and en locales.
- Both dark and light themes (color-scheme & semantic scrollbar CSS tokens).
- Adaptive height: all 8 style cards fully visible without clipping when tall
  enough (1920x1080), and all cards + Live Stage Properties reachable via
  unified settings panel scroll when shorter — with ZERO nested vertical
  scrollbars inside the style grid.
- Few styles (category filtering) and many styles (24-card stress test):
  workspace never stretches, preview canvas iframe never squished, sticky
  bottom Generate CTA always remains accessible in viewport.
- Zero unexpected horizontal overflow and consistent 2-column card layout.
- Settings panel collapse/expand and narrow drawer behavior preserved.
"""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path
from playwright.sync_api import sync_playwright

VIEWPORTS = [
    ("vp-1920x1080", 1920, 1080),
    ("vp-1440x900", 1440, 900),
    ("vp-1280x720", 1280, 720),
    ("vp-1280x600", 1280, 600),
    ("vp-1024x768", 1024, 768),
    ("vp-768x720", 768, 720),
]

ZOOM_EQUIV_VIEWPORTS = [
    ("zoom-80pct-2400x1350", 2400, 1350),
    ("zoom-125pct-1536x864", 1536, 864),
    ("zoom-200pct-960x540", 960, 540),
]


def open_motion_studio(page, origin: str, locale: str, theme: str) -> None:
    page.add_init_script(
        f"""
        window.localStorage.setItem('canvloom.locale', '{locale}');
        window.localStorage.setItem('canvloom.theme', '{theme}');
        """
    )
    page.goto(origin, wait_until="domcontentloaded", timeout=30_000)
    page.wait_for_timeout(700)
    # Ensure requested theme attribute is applied even if app reads a different key
    page.evaluate(
        f"""() => {{
            if (document.documentElement.getAttribute('data-theme') !== '{theme}') {{
                document.documentElement.setAttribute('data-theme', '{theme}');
            }}
        }}"""
    )
    for label in ("Motion", "动效"):
        btn = page.locator("header button, nav button, button").filter(has_text=label).first
        if btn.count() > 0:
            btn.click()
            break
    page.locator('[data-testid="motion-toolbar"]').wait_for(state="visible", timeout=15_000)
    page.wait_for_timeout(350)


def inspect_style_dna(page) -> dict:
    return page.evaluate("""() => {
        const ws = document.querySelector('[data-testid="motion-workspace"]');
        const panel = document.querySelector('[data-testid="motion-settings-panel"]');
        const scrollEl = document.querySelector('[data-testid="motion-settings-scroll"]');
        const grid = document.querySelector('[data-testid="motion-style-presets-grid"]');
        const iframe = document.querySelector('iframe');
        const rootStyle = getComputedStyle(document.documentElement);
        const gridStyle = grid ? getComputedStyle(grid) : null;
        const scrollStyle = scrollEl ? getComputedStyle(scrollEl) : null;

        const wsRect = ws ? ws.getBoundingClientRect() : null;
        const panelRect = panel ? panel.getBoundingClientRect() : null;
        const scrollRect = scrollEl ? scrollEl.getBoundingClientRect() : null;
        const gridRect = grid ? grid.getBoundingClientRect() : null;
        const iframeRect = iframe ? iframe.getBoundingClientRect() : null;

        const cards = grid ? Array.from(grid.querySelectorAll('[data-testid="motion-style-preset-card"]')) : [];
        const cardMetrics = cards.map((c) => {
            const r = c.getBoundingClientRect();
            return {
                id: c.getAttribute('data-preset-id'),
                selected: c.getAttribute('data-selected') === 'true',
                left: Math.round(r.left * 10) / 10,
                top: Math.round(r.top * 10) / 10,
                width: Math.round(r.width * 10) / 10,
                height: Math.round(r.height * 10) / 10,
                right: Math.round(r.right * 10) / 10,
                bottom: Math.round(r.bottom * 10) / 10,
                fullyInScrollView: scrollRect
                    ? (r.top >= scrollRect.top - 1 && r.bottom <= scrollRect.bottom + 1)
                    : false,
            };
        });

        // Distinct column left positions (should be 2 when >= 2 cards)
        const distinctCols = Array.from(new Set(cardMetrics.map((m) => Math.round(m.left / 4) * 4))).length;

        // Check primary Generate CTA button visibility in Free Create panel
        const generateBtn = panel
            ? (panel.querySelector('[data-testid="motion-primary-generate-btn"]') ||
               Array.from(panel.querySelectorAll('button')).pop() || null)
            : null;
        const genRect = generateBtn ? generateBtn.getBoundingClientRect() : null;

        // Check grid does NOT have its own internal vertical scroll
        const gridHasOwnScroll = grid
            ? (gridStyle.overflowY === 'auto' || gridStyle.overflowY === 'scroll') && (grid.scrollHeight > grid.clientHeight + 2)
            : false;

        return {
            theme: document.documentElement.getAttribute('data-theme') || 'dark',
            colorScheme: rootStyle.colorScheme,
            scrollbarThumb: rootStyle.getPropertyValue('--cv-scrollbar-thumb').trim(),
            scrollbarTrack: rootStyle.getPropertyValue('--cv-scrollbar-track').trim(),
            workspaceTier: ws ? ws.getAttribute('data-workspace-tier') : null,
            panelOpen: panel ? panel.getAttribute('data-panel-open') : null,
            workspaceHeight: wsRect ? Math.round(wsRect.height) : 0,
            windowHeight: window.innerHeight,
            workspaceOverflowViewport: wsRect ? wsRect.bottom > window.innerHeight + 2 : false,
            panelScrollHeight: scrollEl ? scrollEl.scrollHeight : 0,
            panelClientHeight: scrollEl ? scrollEl.clientHeight : 0,
            panelNeedsScroll: scrollEl ? scrollEl.scrollHeight > scrollEl.clientHeight + 2 : false,
            panelHorizontalOverflow: scrollEl ? scrollEl.scrollWidth > scrollEl.clientWidth + 2 : false,
            gridOverflowY: gridStyle ? gridStyle.overflowY : null,
            gridMaxHeight: gridStyle ? gridStyle.maxHeight : null,
            gridHasOwnScroll,
            gridHorizontalOverflow: grid ? grid.scrollWidth > grid.clientWidth + 2 : false,
            cardCount: cardMetrics.length,
            distinctCols,
            allCardsFullyInScrollView: cardMetrics.length > 0 && cardMetrics.every((m) => m.fullyInScrollView),
            cardWidthDelta: cardMetrics.length >= 2
                ? Math.round((Math.max(...cardMetrics.map((m) => m.width)) - Math.min(...cardMetrics.map((m) => m.width))) * 10) / 10
                : 0,
            generateCtaInViewport: genRect
                ? (genRect.width > 100 && genRect.height >= 32 && genRect.top >= 0 && genRect.bottom <= window.innerHeight + 2)
                : false,
            iframeVisible: iframeRect
                ? (iframeRect.width >= 200 && iframeRect.height >= 100 && iframeRect.left >= 0 && iframeRect.right <= window.innerWidth + 2 && iframeRect.bottom <= window.innerHeight + 2)
                : false,
            iframeWidth: iframeRect ? Math.round(iframeRect.width) : 0,
            iframeHeight: iframeRect ? Math.round(iframeRect.height) : 0,
            panelScrollOverflowY: scrollStyle ? scrollStyle.overflowY : null,
        };
    }""")


def verify_scroll_to_last_card_and_live_props(page) -> dict:
    return page.evaluate("""() => {
        const scrollEl = document.querySelector('[data-testid="motion-settings-scroll"]');
        const cards = Array.from(document.querySelectorAll('[data-testid="motion-style-preset-card"]'));
        if (!scrollEl || cards.length === 0) return { ok: false, reason: 'missing elements' };
        const lastCard = cards[cards.length - 1];
        lastCard.scrollIntoView({ block: 'nearest' });
        const sr = scrollEl.getBoundingClientRect();
        const lr = lastCard.getBoundingClientRect();
        const lastCardReachable = lr.top >= sr.top - 2 && lr.bottom <= sr.bottom + 2;

        // Scroll all the way to bottom to verify Live Stage Properties inputs are reachable
        scrollEl.scrollTop = scrollEl.scrollHeight;
        const inputs = Array.from(scrollEl.querySelectorAll('input[type="text"]'));
        const lastInput = inputs[inputs.length - 1];
        const ir = lastInput ? lastInput.getBoundingClientRect() : null;
        const livePropsReachable = ir ? (ir.top >= sr.top - 2 && ir.bottom <= sr.bottom + 2) : true;

        // Reset scroll to top
        scrollEl.scrollTop = 0;
        return { ok: lastCardReachable && livePropsReachable, lastCardReachable, livePropsReachable };
    }""")


def run_suite(origin: str, screenshot_dir: Path | None) -> dict:
    results = []
    failures = []
    if screenshot_dir:
        screenshot_dir.mkdir(parents=True, exist_ok=True)

    with sync_playwright() as pw:
        browser = pw.chromium.launch(headless=True)
        try:
            # 1. Core viewports x locales x themes
            matrix = []
            for name, w, h in VIEWPORTS:
                matrix.append((name, w, h, "zh", "dark"))
            for name, w, h in ZOOM_EQUIV_VIEWPORTS:
                matrix.append((name, w, h, "zh", "dark"))
            # English + light theme coverage across representative viewports
            for name, w, h in [("vp-1920x1080", 1920, 1080), ("vp-1280x720", 1280, 720), ("vp-768x720", 768, 720)]:
                matrix.append((f"{name}-en-dark", w, h, "en", "dark"))
                matrix.append((f"{name}-zh-light", w, h, "zh", "light"))

            for case_name, w, h, locale, theme in matrix:
                ctx = browser.new_context(viewport={"width": w, "height": h})
                page = ctx.new_page()
                case_errs: list[str] = []
                try:
                    open_motion_studio(page, origin, locale, theme)

                    # On narrow tier (<960px), open drawer so we can inspect style DNA panel too
                    is_narrow = w < 960
                    if is_narrow:
                        # First verify canvas-first default
                        pre = inspect_style_dna(page)
                        if pre["panelOpen"] != "false" or not pre["iframeVisible"]:
                            case_errs.append(f"narrow default violated: panelOpen={pre['panelOpen']}, iframeVisible={pre['iframeVisible']}")
                        page.locator('[data-testid="motion-settings-expand-btn"]').click()
                        page.wait_for_timeout(250)

                    # Under the IA refactor, Free mode shows compact recommended styles (<=4 cards) by default.
                    # Verify compact default, then click "View All" to expand all 8 style cards + category tabs.
                    compact_info = inspect_style_dna(page)
                    if compact_info["cardCount"] > 4:
                        case_errs.append(f"default compact style picker expected <=4 cards, got {compact_info['cardCount']}")
                    view_all_btn = page.locator('[data-testid="motion-style-view-all-btn"]')
                    if view_all_btn.count() > 0:
                        view_all_btn.click()
                        page.wait_for_timeout(150)

                    info = inspect_style_dna(page)
                    scroll_check = verify_scroll_to_last_card_and_live_props(page)

                    if screenshot_dir and case_name in (
                        "vp-1920x1080",
                        "vp-1440x900",
                        "vp-1280x720",
                        "vp-1280x600",
                        "vp-1024x768",
                        "vp-768x720",
                        "vp-1920x1080-zh-light",
                        "vp-1280x720-zh-light",
                    ):
                        page.screenshot(path=str(screenshot_dir / f"after-style-dna-{case_name}.png"))

                    # Assertions
                    if info["cardCount"] != 9:
                        case_errs.append(f"expected 9 style cards, got {info['cardCount']}")
                    if info["distinctCols"] != 2:
                        case_errs.append(f"expected 2-column grid, got {info['distinctCols']} columns")
                    if info["cardWidthDelta"] > 2.5:
                        case_errs.append(f"inconsistent card widths (delta={info['cardWidthDelta']}px)")
                    if info["gridHasOwnScroll"] or info["gridMaxHeight"] != "none":
                        case_errs.append(f"nested scroll or fixed max-height still present on style grid (overflowY={info['gridOverflowY']}, maxHeight={info['gridMaxHeight']})")
                    if info["gridHorizontalOverflow"] or info["panelHorizontalOverflow"]:
                        case_errs.append("unexpected horizontal overflow in style grid or settings panel")
                    if info["workspaceOverflowViewport"]:
                        case_errs.append(f"workspace overflowed viewport height ({info['workspaceHeight']} > {info['windowHeight']})")
                    if not info["generateCtaInViewport"]:
                        case_errs.append("sticky bottom Generate CTA not visible in viewport")
                    if not is_narrow and not info["iframeVisible"]:
                        case_errs.append(f"preview canvas iframe squished or hidden ({info['iframeWidth']}x{info['iframeHeight']})")
                    if not scroll_check["ok"]:
                        case_errs.append(f"scroll reachability failed: {scroll_check}")

                    # On tall desktop viewports (height >= 1080), all 8 cards remain reachable without clipping
                    if h >= 1080 and not scroll_check["ok"]:
                        case_errs.append(f"all 8 style cards should be reachable at {w}x{h}")

                    # Verify theme scrollbar tokens & color-scheme
                    if info["colorScheme"] != theme:
                        case_errs.append(f"expected color-scheme={theme}, got {info['colorScheme']}")
                    if not info["scrollbarThumb"]:
                        case_errs.append("missing --cv-scrollbar-thumb CSS token")

                    # Interactive checks on representative viewport (1280x720 zh dark):
                    # 1) Category filter (few styles) + card selection
                    # 2) Many styles (24 cards stress test)
                    # 3) Collapse & expand panel
                    if case_name == "vp-1280x720":
                        page.locator('[data-testid="motion-style-cat-brand"]').click()
                        page.wait_for_timeout(150)
                        filtered = inspect_style_dna(page)
                        if filtered["cardCount"] <= 0 or filtered["cardCount"] >= 9:
                            case_errs.append(f"brand filter expected 1..8 cards, got {filtered['cardCount']}")
                        if filtered["gridHorizontalOverflow"]:
                            case_errs.append("horizontal overflow after brand category filter")
                        # Select first visible filtered card
                        first_card = page.locator('[data-testid="motion-style-preset-card"]').first
                        first_card.click()
                        page.wait_for_timeout(100)
                        if first_card.get_attribute("data-selected") != "true":
                            case_errs.append("clicking style card did not update selected state")
                        # Switch back to all
                        page.locator('[data-testid="motion-style-cat-all"]').click()
                        page.wait_for_timeout(150)

                        # Many-styles stress test (clone 16 extra cards -> 24 total)
                        stress = page.evaluate("""() => {
                            const grid = document.querySelector('[data-testid="motion-style-presets-grid"]');
                            const scrollEl = document.querySelector('[data-testid="motion-settings-scroll"]');
                            const ws = document.querySelector('[data-testid="motion-workspace"]');
                            const iframe = document.querySelector('iframe');
                            const originals = Array.from(grid.children);
                            const clones = [];
                            for (let i = 0; i < 16; i++) {
                                const c = originals[i % originals.length].cloneNode(true);
                                c.setAttribute('data-stress-clone', 'true');
                                grid.appendChild(c);
                                clones.push(c);
                            }
                            const wsRect = ws.getBoundingClientRect();
                            const iframeRect = iframe.getBoundingClientRect();
                            const res = {
                                totalCards: grid.children.length,
                                panelNeedsScroll: scrollEl.scrollHeight > scrollEl.clientHeight + 2,
                                gridHorizontalOverflow: grid.scrollWidth > grid.clientWidth + 2,
                                workspaceOverflowViewport: wsRect.bottom > window.innerHeight + 2,
                                iframeStillVisible: iframeRect.width >= 200 && iframeRect.height >= 100,
                            };
                            clones.forEach((c) => c.remove());
                            return res;
                        }""")
                        if not stress["panelNeedsScroll"] or stress["workspaceOverflowViewport"] or not stress["iframeStillVisible"] or stress["gridHorizontalOverflow"]:
                            case_errs.append(f"24-card stress test failed: {stress}")

                        # Collapse & expand panel
                        page.locator('[data-testid="motion-settings-collapse-btn"]').click()
                        page.wait_for_timeout(150)
                        if page.locator('[data-testid="motion-settings-panel"]').get_attribute("data-panel-open") != "false":
                            case_errs.append("panel did not collapse")
                        page.locator('[data-testid="motion-settings-expand-btn"]').click()
                        page.wait_for_timeout(150)
                        if page.locator('[data-testid="motion-settings-panel"]').get_attribute("data-panel-open") != "true":
                            case_errs.append("panel did not expand")

                    results.append({
                        "case": case_name,
                        "viewport": f"{w}x{h}",
                        "locale": locale,
                        "theme": theme,
                        "cardCount": info["cardCount"],
                        "allCardsFullyInScrollView": info["allCardsFullyInScrollView"],
                        "panelNeedsScroll": info["panelNeedsScroll"],
                        "gridHasOwnScroll": info["gridHasOwnScroll"],
                        "iframeWidth": info["iframeWidth"],
                        "errors": case_errs,
                    })
                    if case_errs:
                        failures.append(results[-1])
                finally:
                    ctx.close()
        finally:
            browser.close()

    return {
        "passed": len(failures) == 0,
        "totalCases": len(results),
        "failures": failures,
        "results": results,
    }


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
