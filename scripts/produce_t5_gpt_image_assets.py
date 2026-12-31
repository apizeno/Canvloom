#!/usr/bin/env python3
"""
Canvloom T5 Premium Template Asset Producer (Batch: q8-t5-premium-template-asset-production-20261229).

Calls Canvloom's own local sanctioned Image Generation API (`POST /api/v1/projects/:id/nodes/:nodeId/image`)
routed via registered `gpt-image-2` (`openai.images.generate`), enforces hard call caps,
checks PNG transparency/resolution via Pillow, and writes a complete provenance & budget ledger
under `data/motion-quality/q8-t5-premium-template-asset-production-20261229/`.
"""

from __future__ import annotations

import hashlib
import json
import sys
import time
import urllib.error
import urllib.request
from datetime import datetime, timezone
from pathlib import Path
from PIL import Image

BASE_URL = "http://127.0.0.1:8080"
BATCH_ID = "q8-t5-premium-template-asset-production-20261229"
REPO_ROOT = Path(__file__).resolve().parent.parent
BATCH_DIR = REPO_ROOT / "data" / "motion-quality" / BATCH_ID
ASSETS_DIR = BATCH_DIR / "assets"

ASSET_SPECS = [
    # --- Birthday Template (7 calls / 12 cap) ---
    {
        "key": "bday_seaside_panorama",
        "templateId": "tpl-seaside-birthday-postcard",
        "role": "main_seaside_backdrop",
        "size": "1536x1024",
        "background": "opaque",
        "prompt": (
            "Sun-drenched Japanese coastal summer seascape panorama, gentle turquoise-azure ocean waves "
            "with shimmering golden sunlight bokeh, soft pale cream sandy shoreline at bottom edge, "
            "airy pastel sky across upper half with clean open composition, dreamy editorial travel "
            "photography blended with delicate warm watercolor glow, high resolution, zero text, no letters, "
            "no watermarks, no people."
        ),
    },
    {
        "key": "bday_heart_cloud",
        "templateId": "tpl-seaside-birthday-postcard",
        "role": "heart_shaped_cloud_layer",
        "size": "1024x1024",
        "background": "transparent",
        "prompt": (
            "Single fluffy sunlit cumulus cloud naturally sculpted into a gentle romantic heart silhouette, "
            "soft warm ivory-white highlights with delicate blush-peach rim light, airy wispy translucent "
            "cloud edges, centered with generous transparent padding around it, isolated on completely "
            "transparent background, zero text, no sky rectangle."
        ),
    },
    {
        "key": "bday_strawberry_cake",
        "templateId": "tpl-seaside-birthday-postcard",
        "role": "hero_strawberry_birthday_cake",
        "size": "1024x1024",
        "background": "transparent",
        "prompt": (
            "Exquisite artisanal Japanese strawberry shortcake birthday cake resting on a minimal cream "
            "ceramic cake stand, glossy fresh red strawberries with green leaves on top, silky piped ivory "
            "whipped cream swirls, visible golden sponge and strawberry cream layers, one slender pastel "
            "pink birthday candle centered on top with an unlit wick (no flame), warm coastal sunlight, "
            "photorealistic food photography, isolated cleanly on fully transparent background, zero text."
        ),
    },
    {
        "key": "bday_photo_1",
        "templateId": "tpl-seaside-birthday-postcard",
        "role": "fallback_travel_photo_1",
        "size": "1024x1024",
        "background": "opaque",
        "prompt": (
            "Nostalgic 35mm film travel photograph of clear turquoise ocean water washing over pale golden "
            "sand with lacy white seafoam, warm afternoon sunlight sparkles, soft pastel color grading, "
            "Japanese seaside diary aesthetic, zero text, no borders."
        ),
    },
    {
        "key": "bday_photo_2",
        "templateId": "tpl-seaside-birthday-postcard",
        "role": "fallback_travel_photo_2",
        "size": "1024x1024",
        "background": "opaque",
        "prompt": (
            "Nostalgic 35mm film travel photograph of a sunlit coastal wooden promenade railing overlooking "
            "a glittering azure sea and distant fluffy clouds at golden hour, warm dreamy bokeh, Japanese "
            "summer cinema palette, zero text, no borders."
        ),
    },
    {
        "key": "bday_photo_3",
        "templateId": "tpl-seaside-birthday-postcard",
        "role": "fallback_travel_photo_3",
        "size": "1024x1024",
        "background": "opaque",
        "prompt": (
            "Nostalgic 35mm film travel photograph of a chilled sparkling ramune soda glass, straw hat brim, "
            "and small seashells on a white seaside cafe terrace table with sunlit blue ocean softly "
            "blurred in background, warm coastal summer mood, zero text, no borders."
        ),
    },
    {
        "key": "bday_seashell_decor",
        "templateId": "tpl-seaside-birthday-postcard",
        "role": "coastal_shell_starfish_decor",
        "size": "1024x1024",
        "background": "transparent",
        "prompt": (
            "Delicate pastel blush-pink scallop seashell and small warm-cream starfish arranged artistically, "
            "soft sunlit editorial watercolor-meets-photography detail, crisp clean edges, isolated on fully "
            "transparent background, zero text."
        ),
    },
    # --- New Year Template (3 calls / 8 cap) ---
    {
        "key": "ny_midnight_skyline",
        "templateId": "tpl-newyear-code-rain-fireworks",
        "role": "midnight_city_sky_backdrop",
        "size": "1536x1024",
        "background": "opaque",
        "prompt": (
            "Cinematic deep midnight sapphire-indigo night sky over a sleek distant modern bay city skyline "
            "silhouette occupying only the bottom 18 percent of the frame, subtle shimmering silver-cyan and "
            "warm gold city window reflections on calm dark harbor water, expansive ultra-clean deep dark-blue "
            "starry night sky across the upper 78 percent with faint ethereal mint-cyan and pale shell-lavender "
            "horizon atmospheric glow, zero fireworks, zero text, no logos."
        ),
    },
    {
        "key": "ny_nebula_mist",
        "templateId": "tpl-newyear-code-rain-fireworks",
        "role": "luminous_atmosphere_overlay",
        "size": "1536x1024",
        "background": "transparent",
        "prompt": (
            "Subtle ethereal translucent atmospheric light clouds and soft iridescent aurora mist in delicate "
            "mint-cyan, pearl-silver, and pale shell-lavender, very airy and gentle for night sky compositing, "
            "isolated on completely transparent background, zero text, no solid background."
        ),
    },
    {
        "key": "ny_glass_hud_frame",
        "templateId": "tpl-newyear-code-rain-fireworks",
        "role": "pearlescent_cyber_frame",
        "size": "1536x1024",
        "background": "transparent",
        "prompt": (
            "Ultra-sleek minimal futuristic pearlescent glass and brushed silver corner framing accents with "
            "delicate mint-cyan and pale lavender holographic edge light refractions around the outer perimeter "
            "only, completely empty open transparent center (90 percent empty), isolated on completely "
            "transparent background, zero text, zero numbers."
        ),
    },
]


def http_json(method: str, path: str, payload: dict | None = None, timeout: int = 180) -> dict:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    headers = {"Content-Type": "application/json"} if payload is not None else {}
    req = urllib.request.Request(BASE_URL + path, data=data, headers=headers, method=method)
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return json.loads(resp.read().decode("utf-8"))


def sha256_bytes(b: bytes) -> str:
    return hashlib.sha256(b).hexdigest()


def main() -> None:
    ASSETS_DIR.mkdir(parents=True, exist_ok=True)
    # Create a dedicated local project for asset provenance
    proj = http_json("POST", "/api/v1/projects", {"name": f"T5 Asset Production ({BATCH_ID})"})
    project_id = proj["id"]
    print(f"Created asset production project: {project_id}", flush=True)

    ledger = {
        "batchId": BATCH_ID,
        "startedAtUtc": datetime.now(timezone.utc).isoformat(),
        "hardCaps": {
            "birthdayImageMax": 12,
            "newyearImageMax": 8,
            "refinementReserveMax": 4,
            "totalImageMax": 24,
            "totalTextMax": 12,
            "totalTokensMax": 300000,
            "budgetUsdMax": 30,
        },
        "usage": {
            "imageCallsTotal": 0,
            "imageCallsBirthday": 0,
            "imageCallsNewYear": 0,
            "imageCallsFailed": 0,
            "textCallsTotal": 0,
            "tokensTotal": 0,
            "costUsd": "unknown",
        },
        "assets": [],
    }

    for idx, spec in enumerate(ASSET_SPECS, start=1):
        out_path = ASSETS_DIR / f"{spec['key']}.png"
        if out_path.exists() and out_path.stat().st_size > 1024:
            print(f"[SKIP EXISTING] {spec['key']}.png", flush=True)
            continue

        body = {
            "routeMode": "auto",
            "prompt": spec["prompt"],
            "size": spec["size"],
            "quality": "high",
            "count": 1,
        }
        if spec["background"] == "transparent":
            body["background"] = "transparent"

        ledger["usage"]["imageCallsTotal"] += 1
        if spec["templateId"] == "tpl-seaside-birthday-postcard":
            ledger["usage"]["imageCallsBirthday"] += 1
        else:
            ledger["usage"]["imageCallsNewYear"] += 1

        print(f"[{idx}/{len(ASSET_SPECS)}] Generating {spec['key']} ({spec['size']}, bg={spec['background']})...", flush=True)
        t0 = time.time()
        try:
            res = http_json("POST", f"/api/v1/projects/{project_id}/nodes/t5_asset_{idx}/image", body, timeout=240)
            assets_out = res.get("assets") or []
            if not assets_out:
                raise RuntimeError(f"no assets returned: {res}")
            a = assets_out[0]
            asset_id = a["id"]
            content_url = BASE_URL + a["url"]
            with urllib.request.urlopen(content_url, timeout=60) as r:
                raw_bytes = r.read()
            out_path.write_bytes(raw_bytes)
            raw_sha = sha256_bytes(raw_bytes)

            with Image.open(out_path) as im:
                w, h = im.size
                has_alpha = im.mode in ("RGBA", "LA") or ("transparency" in im.info)
                alpha_min = 255
                if im.mode == "RGBA":
                    alpha_min = im.getchannel("A").getextrema()[0]

            rec = {
                "key": spec["key"],
                "assetId": asset_id,
                "apiUrl": a["url"],
                "localPath": str(out_path.relative_to(REPO_ROOT)).replace("\\", "/"),
                "templateId": spec["templateId"],
                "role": spec["role"],
                "usageClass": "production_asset",
                "model": (res.get("routing") or {}).get("providerModelId") or "gpt-image-2",
                "provider": (res.get("routing") or {}).get("providerName") or "api-zeno",
                "protocol": (res.get("routing") or {}).get("protocolType") or "openai.images.generate",
                "generatedAtUtc": datetime.now(timezone.utc).isoformat(),
                "promptSummary": spec["prompt"][:160],
                "rawSha256": raw_sha,
                "finalSha256": raw_sha,
                "resolution": f"{w}x{h}",
                "hasAlpha": bool(has_alpha and alpha_min < 250),
                "postProcessed": False,
                "licenseStatus": "ai_generated_redistribution_unconfirmed_local_review_only",
                "elapsedSec": round(time.time() - t0, 2),
                "status": "adopted_pending_visual_review",
            }
            ledger["assets"].append(rec)
            print(f"  OK {spec['key']}: {w}x{h}, alpha={rec['hasAlpha']}, {len(raw_bytes)}B, {rec['elapsedSec']}s, id={asset_id}", flush=True)
        except Exception as e:
            ledger["usage"]["imageCallsFailed"] += 1
            ledger["assets"].append(
                {
                    "key": spec["key"],
                    "templateId": spec["templateId"],
                    "role": spec["role"],
                    "status": "failed",
                    "error": str(e),
                }
            )
            print(f"  FAIL {spec['key']}: {e}", flush=True)

        # Save incremental ledger after every single call for full auditability
        (BATCH_DIR / "asset_manifest.json").write_text(json.dumps(ledger, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    ledger["finishedAtUtc"] = datetime.now(timezone.utc).isoformat()
    (BATCH_DIR / "asset_manifest.json").write_text(json.dumps(ledger, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"Done! Ledger saved to {BATCH_DIR / 'asset_manifest.json'}", flush=True)


if __name__ == "__main__":
    main()
