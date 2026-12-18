#!/usr/bin/env python3
"""Run the Motion Q0 benchmark through the existing Canvloom API and exporter."""

import argparse
import base64
import hashlib
import json
import os
import re
import subprocess
import sys
import time
from datetime import datetime, timezone
from importlib.metadata import version
from pathlib import Path
from urllib.parse import urlsplit

try:
    from playwright.sync_api import Error as BrowserError, sync_playwright
except ImportError:
    class BrowserError(Exception):
        pass
    sync_playwright = None

ROOT = Path(__file__).resolve().parents[1]
SUITE = ROOT / "docs/benchmarks/motion_q0.json"
PUBLIC = "frontend/public/motion/"
TAG = "motion-m8-quality-baseline"
RUNTIME_FILES = ("gsap.min.js", "canvloom-runtime.js", "canvloom-primitives.js")

RENDER = """async ({html, durationSec, aspectRatio, spec, title}) => {
    const {captureMotionKeyframes, exportMotionVideo} =
        await import('/src/features/motion/motionExporter.ts');
    const evidence = {runtime: [], progress: []};
    const observe = (event) => {
        const frame = Array.from(document.querySelectorAll('iframe'))
            .find((item) => item.contentWindow === event.source);
        if (!frame) return;
        if (event.data?.type === 'canvloom-ready') {
            evidence.runtime.push({
                origin: event.origin, sandbox: frame.getAttribute('sandbox'),
                hasBridge: event.data.hasBridge, durationSec: event.data.durationSec,
                primitivesVersion: event.data.primitivesVersion || '',
                primitivesExecuted: Array.isArray(event.data.primitivesExecuted) ? event.data.primitivesExecuted : [],
                runtimeWarnings: Array.isArray(event.data.runtimeWarnings) ? event.data.runtimeWarnings : [],
            });
        }
        if (event.data?.type === 'canvloom-frame-data' &&
            evidence.exportStarted && !evidence.firstFrame) {
            evidence.firstFrame = event.data.dataUrl;
        }
    };
    window.addEventListener('message', observe);
    const start = performance.now();
    try {
        evidence.keyframes = await captureMotionKeyframes({html, durationSec, aspectRatio, spec});
        evidence.keyframeMs = Math.round(performance.now() - start);
        evidence.exportStarted = true;
        const exportStart = performance.now();
        let lastStage;
        evidence.export = await exportMotionVideo({
            html, durationSec, aspectRatio, title, profile: '540p24',
            onProgress: (pct, stage) => {
                if (stage !== lastStage || pct === 100) {
                    evidence.progress.push({pct, stage, ms: Math.round(performance.now() - exportStart)});
                }
                lastStage = stage;
            },
        });
        evidence.exportMs = Math.round(performance.now() - exportStart);
    } catch (error) {
        evidence.error = String(error);
    } finally {
        window.removeEventListener('message', observe);
    }
    evidence.totalMs = Math.round(performance.now() - start);
    return evidence;
}"""


RENDER_STYLEFRAME = """async ({html, width, height}) => {
    const {renderStyleframeInSandbox} =
        await import('/src/features/motion/motionExporter.ts');
    return await renderStyleframeInSandbox({html, width, height});
}"""

def write_json(path, value):
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def read_json(path):
    return json.loads(path.read_text(encoding="utf-8"))


def command(*args):
    return subprocess.run(args, cwd=ROOT, capture_output=True, check=True).stdout


def artifact(root, path):
    data = path.read_bytes()
    return {"path": path.relative_to(root).as_posix(), "bytes": len(data),
            "sha256": hashlib.sha256(data).hexdigest()}


def git_blob(commit, path):
    return command("git", "show", f"{commit}:{path}")


def archive(commit, root):
    source = root / "source"
    source.mkdir()
    manifest_file = "examples/manifest.json"
    manifest = json.loads(git_blob(commit, PUBLIC + manifest_file))
    paths = [manifest_file, "gsap.min.js", "canvloom-runtime.js", "canvloom-primitives.js"]
    for item in manifest["examples"]:
        paths.extend("examples/" + item[key] for key in ("html", "metadata"))
    for name in paths:
        destination = source / name
        destination.parent.mkdir(parents=True, exist_ok=True)
        destination.write_bytes(git_blob(commit, PUBLIC + name))
    return manifest, [artifact(root, source / name) for name in paths]


def probe(path, duration):
    raw = command("ffprobe", "-v", "error", "-count_frames", "-show_entries",
                  "stream=codec_name,codec_type,width,height,r_frame_rate,nb_read_frames:"
                  "format=format_name,duration", "-of", "json", str(path))
    result = json.loads(raw)
    streams = result["streams"]
    if len(streams) != 1:
        raise ValueError("expected one silent video stream")
    stream = streams[0]
    if (stream.get("codec_name"), stream.get("width"), stream.get("height"),
        stream.get("r_frame_rate"), int(stream.get("nb_read_frames", 0))) != (
            "h264", 960, 540, "24/1", duration * 24):
        raise ValueError(f"unexpected MP4 stream: {stream}")
    if abs(float(result["format"]["duration"]) - duration) > 1 / 24:
        raise ValueError("unexpected MP4 duration")
    return result


def save_frame(root, directory, name, data_url, timestamp):
    path = directory / name
    prefix, data = data_url.split(",", 1)
    if prefix != "data:image/jpeg;base64":
        raise ValueError("unexpected runtime frame format")
    path.write_bytes(base64.b64decode(data, validate=True))
    return {**artifact(root, path), "timeSec": timestamp}


def inline_archived_runtime(source, html):
    """Load only the three pinned scripts into the archival render input."""
    for name in RUNTIME_FILES:
        script = (source / name).read_text(encoding="utf-8")
        if "</script" in script.lower():
            raise ValueError(f"script cannot be embedded: {name}")
        pattern = rf"""<script\s+src=["']/motion/{re.escape(name)}["']></script>"""
        html, count = re.subn(pattern, lambda _: f"<script>/* {name} */\n{script}</script>", html)
        if count != 1:
            raise ValueError(f"unexpected reference count: {name}")
    return html


def capture_archive(page, context, origin, html, duration, spec, title):
    """Capture frozen examples in an opaque iframe and use the production encoder."""
    frame = page.evaluate_handle("""html => {
        document.body.style.margin = '0';
        const iframe = document.createElement('iframe');
        iframe.sandbox = 'allow-scripts';
        iframe.style.cssText = 'width:960px;height:540px;border:0;display:block';
        iframe.srcdoc = html;
        return document.body.appendChild(iframe);
    }""", html).as_element().content_frame()
    frame.wait_for_function("() => !!window.__canvloomMotion", timeout=6000)
    runtime = frame.evaluate("""async () => {
        const runtime = window.__canvloomMotion;
        runtime.pause();
        await runtime.ready();
        return {durationSec: runtime.durationSec, origin: self.origin};
    }""")
    if runtime != {"durationSec": duration, "origin": "null"}:
        raise ValueError(f"unexpected archive runtime: {runtime}")
    times = page.evaluate("""async ([duration, spec]) => {
        const {planAdaptiveKeyframeTimestamps} = await import('/src/features/motion/motionExporter.ts');
        return planAdaptiveKeyframeTimestamps(duration, spec);
    }""", [duration, spec])
    started = time.perf_counter()
    frame_count = duration * 24
    keyframes = []
    frames = []
    sample_indices = {round(t * 24): t for t in times}
    for i in range(frame_count):
        frame.evaluate("t => window.__canvloomMotion.seek(t)", i / 24)
        jpeg = page.screenshot(type="jpeg", quality=90, clip={
            "x": 0, "y": 0, "width": 960, "height": 540})
        data_url = "data:image/jpeg;base64," + base64.b64encode(jpeg).decode("ascii")
        frames.append(data_url)
        if i in sample_indices:
            keyframes.append({"timeSec": i / 24, "nominalTimeSec": sample_indices[i],
                              "dataUrl": data_url})
    captured = time.perf_counter()
    response = context.request.post(origin + "/api/v1/motion/export-mp4", data={
        "frames": frames, "fps": 24, "title": title,
    }, timeout=180_000, max_redirects=0)
    evidence = {
        "runtime": [{**runtime, "sandbox": "allow-scripts", "hasBridge": True}],
        "keyframes": keyframes, "firstFrame": frames[0],
        "capturedFrames": frame_count, "captureMs": round((captured - started) * 1000),
        "encodeMs": round((time.perf_counter() - captured) * 1000),
    }
    if response.ok:
        evidence["export"] = {"format": "mp4", "downloadUrl": response.json()["url"]}
    else:
        evidence["error"] = f"MP4 encoder HTTP {response.status}"
    headers = {"httpStatus": response.status, "dims": response.headers.get("x-canvloom-export-dims"),
               "verified": response.headers.get("x-canvloom-export-verified")}
    return evidence, headers


def render(context, origin, root, directory, html, metadata, archived=False, screenshot=False):
    duration = metadata["durationSec"]
    result = {"status": "failed"}
    if metadata.get("technicalReport", {}).get("passed") is not True:
        return {**result, "failureReason": "technical report did not pass"}
    page = context.new_page()
    browser_errors = []
    blocked = []
    export_headers = {}

    def route_request(route):
        request = route.request
        parsed = urlsplit(request.url)
        path = parsed.path
        if request.url == origin + "/__motion_q0__":
            route.fulfill(content_type="text/html", body="<!doctype html><title>Motion Q0</title>")
            return
        trusted = path in ("/motion/gsap.min.js", "/motion/canvloom-runtime.js",
                           "/motion/canvloom-primitives.js")
        parent_request = request.frame == page.main_frame
        local = f"{parsed.scheme}://{parsed.netloc}" == origin
        exporter_request = (path.startswith(("/src/", "/@vite/", "/node_modules/"))
                            or path in ("/api/v1/motion/capabilities", "/api/v1/motion/export-mp4"))
        if local and (trusted or (parent_request and exporter_request)):
            route.continue_()
        else:
            blocked.append({"resourceType": request.resource_type, "sameOrigin": local})
            route.abort()

    def on_response(response):
        if response.url == origin + "/api/v1/motion/export-mp4":
            export_headers.update(httpStatus=response.status,
                                  dims=response.headers.get("x-canvloom-export-dims"),
                                  verified=response.headers.get("x-canvloom-export-verified"))

    page.route("**/*", route_request)
    page.on("pageerror", lambda error: browser_errors.append(
        error.message if archived else "uncaught page error"
    ))
    page.on("response", on_response)
    try:
        page.goto(origin + "/__motion_q0__")
        if screenshot:
            evidence, export_headers = capture_archive(page, context, origin, html, duration,
                                                       metadata.get("spec"), directory.name)
        else:
            evidence = page.evaluate(RENDER, {"html": html, "durationSec": duration,
                                             "aspectRatio": metadata["aspectRatio"],
                                             "spec": metadata.get("spec"), "title": directory.name})
        first = evidence.pop("firstFrame", None)
        keyframes = evidence.pop("keyframes", [])
        export = evidence.pop("export", None)
        result.update(evidence)
        result["keyframes"] = [
            {**save_frame(root, directory, f"keyframe-{i:02d}.jpg",
                          frame["dataUrl"], frame["timeSec"]),
             "nominalTimeSec": frame.get("nominalTimeSec", frame["timeSec"])}
            for i, frame in enumerate(keyframes, 1)
        ]
        if first:
            result["firstFrame"] = save_frame(root, directory, "first-frame.jpg", first, 0)
        if evidence.get("error"):
            raise ValueError(evidence["error"])
        if not export or export["format"] != "mp4" or export_headers.get("httpStatus") != 201:
            raise ValueError("Canvloom did not export an MP4")
        if not first or not keyframes or len(evidence["runtime"]) != (1 if screenshot else 2) or any(
            {
                "origin": ack.get("origin"),
                "sandbox": ack.get("sandbox"),
                "hasBridge": ack.get("hasBridge"),
                "durationSec": ack.get("durationSec"),
            } != {"origin": "null", "sandbox": "allow-scripts",
                  "hasBridge": True, "durationSec": duration} for ack in evidence["runtime"]
        ):
            raise ValueError("missing frame evidence or runtime bridge acknowledgement")
        result["runtimePrimitivesEvidence"] = summarize_runtime_primitives(evidence["runtime"])
        if blocked or browser_errors:
            raise ValueError("browser reported blocked requests or script errors")
        video_url = urlsplit(export["downloadUrl"])
        if video_url.netloc or video_url.scheme or not video_url.path.startswith("/api/v1/assets/"):
            raise ValueError("Canvloom did not return a local asset URL")
        video = context.request.get(origin + export["downloadUrl"])
        if not video.ok:
            raise ValueError(f"MP4 download HTTP {video.status}")
        path = directory / "video.mp4"
        path.write_bytes(video.body())
        result["video"] = {**artifact(root, path), "probe": probe(path, duration)}
        result["status"] = "succeeded"
    except (BrowserError, OSError, ValueError, subprocess.CalledProcessError) as error:
        result["failureReason"] = str(error)
    finally:
        result["exportResponse"] = export_headers
        result["blockedRequests"] = blocked
        result["browserErrors"] = browser_errors
        page.close()
    return result


Q5_PRO_PRIMITIVE_IDS = frozenset({
    "safeTypeReveal", "calloutLeader", "stagedExplode",
    "pathFlow", "shapeMaskTransition", "cameraFocus",
})


def summarize_runtime_primitives(runtime_acks):
    """Aggregate bounded client-side runtime primitive execution evidence from canvloom-ready ACKs."""
    called = []
    effectively_animated = []
    degraded = []
    warnings = []
    raw_by_id = {}
    primitives_version = ""
    for ack in runtime_acks or []:
        if ack.get("primitivesVersion"):
            primitives_version = ack["primitivesVersion"]
        for w in ack.get("runtimeWarnings") or []:
            if w not in warnings and len(warnings) < 32:
                warnings.append(str(w))
        for item in ack.get("primitivesExecuted") or []:
            if not isinstance(item, dict) or not item.get("id"):
                continue
            pid = str(item["id"])
            matched = int(item.get("matchedCount") or 0)
            animated = bool(item.get("animated")) and matched > 0
            deg = bool(item.get("degraded")) or matched == 0
            if pid not in called:
                called.append(pid)
            if animated and pid not in effectively_animated:
                effectively_animated.append(pid)
            if deg and pid not in degraded:
                degraded.append(pid)
            raw_by_id[pid] = {
                "id": pid,
                "version": item.get("version", ""),
                "tier": item.get("tier", ""),
                "callCount": int(item.get("callCount") or 0),
                "matchedCount": matched,
                "animated": animated,
                "degraded": deg,
                "warnings": list(item.get("warnings") or [])[:4],
            }
    q5_called = [pid for pid in called if pid in Q5_PRO_PRIMITIVE_IDS]
    q5_animated = [pid for pid in effectively_animated if pid in Q5_PRO_PRIMITIVE_IDS]
    return {
        "evidenceScope": "client_runtime_reported_not_server_unforgeable",
        "primitivesVersion": primitives_version,
        "called": called,
        "effectivelyAnimated": effectively_animated,
        "degraded": degraded,
        "q5ProCalled": q5_called,
        "q5ProEffectivelyAnimated": q5_animated,
        "rawExecuted": list(raw_by_id.values())[:64],
        "runtimeWarnings": warnings,
    }


def build_sample_primitive_audit(metadata, render_result, q5_primitives_enabled):
    """Separate L1-L5 primitive evidence and detect unexpected Q5 primitive contamination on G0/G1."""
    rt = (metadata or {}).get("retrievalTrace") or {}
    if not rt and isinstance((metadata or {}).get("runReport"), dict):
        rt = metadata["runReport"].get("retrievalTrace") or {}
    injected_q5 = list(rt.get("injectedQ5Primitives") or [])
    code_refs = list(rt.get("referencedPrimitivesInCode") or [])
    runtime_ev = (render_result or {}).get("runtimePrimitivesEvidence") or {}
    called = list(runtime_ev.get("called") or [])
    animated = list(runtime_ev.get("effectivelyAnimated") or [])
    degraded = list(runtime_ev.get("degraded") or [])
    q5_in_code = [pid for pid in code_refs if pid in Q5_PRO_PRIMITIVE_IDS]
    q5_in_runtime = list(runtime_ev.get("q5ProCalled") or [])
    contaminated = (not bool(q5_primitives_enabled)) and (bool(q5_in_code) or bool(q5_in_runtime))
    return {
        "q5PrimitivesEnabled": bool(q5_primitives_enabled),
        "primitivesContractInjected": injected_q5,
        "primitivesReferencedInCode": code_refs,
        "primitivesCalledInRuntime": called,
        "primitivesEffectivelyAnimated": animated,
        "primitivesDegradedInRuntime": degraded,
        "q5PrimitiveContamination": contaminated,
        "q5ContaminationDetail": (
            f"unexpected Q5 primitives used while disabled: code={q5_in_code}, runtime={q5_in_runtime}"
            if contaminated else None
        ),
        "humanQualityBenefit": "not_evaluated",
    }


def build_model_routing_audit(request, metadata, channel_info, resolved_model_row):
    """Record complete model routing, capabilities, and upstream identity verification."""
    req_model = request.get("model")
    run_rep = (metadata or {}).get("runReport") if isinstance(metadata, dict) else {}
    if not isinstance(run_rep, dict):
        run_rep = {}
    returned = run_rep.get("providerReturnedModel") or None
    if not returned:
        identity_status = "unconfirmed_upstream"
    elif str(returned).strip().lower() == str(req_model or "").strip().lower():
        identity_status = "matched"
    else:
        identity_status = "mismatch_or_alias"
    caps = run_rep.get("capabilities") if isinstance(run_rep.get("capabilities"), dict) else {}
    return {
        "modelRequested": req_model,
        "providerId": request.get("providerId"),
        "channelId": request.get("channelId"),
        "protocolType": (channel_info or {}).get("protocolType"),
        "channelTimeoutMs": (channel_info or {}).get("timeoutMs"),
        "providerModelId": (resolved_model_row or {}).get("providerModelId") or req_model,
        "modelReturned": returned,
        "modelIdentityStatus": identity_status,
        "capabilities": caps,
        "maxOutputTokens": caps.get("maxOutputTokens"),
        "reasoningSupported": caps.get("supportsReasoning"),
    }


def compute_local_runtime_sha256():
    out = {}
    for name in RUNTIME_FILES:
        p = ROOT / PUBLIC / name
        if p.is_file():
            out[name] = hashlib.sha256(p.read_bytes().replace(b"\r\n", b"\n")).hexdigest()
    return out


def compute_admitted_reference_digests():
    idx_path = ROOT / PUBLIC / "references" / "index.json"
    if not idx_path.is_file():
        return {}
    try:
        idx = read_json(idx_path)
    except Exception:
        return {}
    digests = {}
    for item in idx.get("entries") or []:
        if item.get("maturity") != "curated_approved":
            continue
        man_path = ROOT / PUBLIC / "references" / item["manifestPath"]
        if man_path.is_file():
            man = read_json(man_path)
            digests[man["id"]] = {
                "version": man.get("version"),
                "contentSha256": man.get("contentSha256"),
            }
    return digests


REDACT_URL_RE = re.compile(r"https?://\S+")
REDACT_SECRET_RE = re.compile(r"(?i)(authorization:\s*bearer\s+\S+|bearer\s+\S+|sk-[a-z0-9_-]+|(?:api[_-]?key|token|secret)\s*[:=]\s*\S+)")


def sanitize_diagnostic_text(text):
    cleaned = REDACT_URL_RE.sub("<url>", str(text or ""))
    cleaned = REDACT_SECRET_RE.sub("<redacted>", cleaned)
    return cleaned


def sanitize_diagnostic_value(value):
    if isinstance(value, str):
        return sanitize_diagnostic_text(value)
    if isinstance(value, list):
        return [sanitize_diagnostic_value(item) for item in value]
    if isinstance(value, dict):
        return {str(k): sanitize_diagnostic_value(v) for k, v in value.items()}
    return value


def extract_failure_diagnostics(payload):
    """Whitelist and sanitize structured failure fields from a non-2xx API JSON body."""
    diag = {"status": "failed"}
    if not isinstance(payload, dict):
        return diag
    raw_status = payload.get("status")
    if isinstance(raw_status, str) and raw_status.strip() and raw_status.strip().lower() != "succeeded":
        diag["status"] = raw_status.strip()
    for key in ("planningStatus", "finishReason"):
        val = payload.get(key)
        if isinstance(val, str) and val.strip():
            diag[key] = sanitize_diagnostic_text(val.strip())
    for key in ("runReport", "technicalReport"):
        val = payload.get(key)
        if isinstance(val, dict):
            diag[key] = sanitize_diagnostic_value(val)
    raw_err = payload.get("error")
    if isinstance(raw_err, str) and raw_err.strip():
        diag["errorSummary"] = sanitize_diagnostic_text(raw_err.strip())[:240]
    return diag


def task_record(metadata):
    stages = metadata.get("stages") or []
    run_report = metadata.get("runReport")
    rec = {
        "routeModel": metadata.get("model"),
        "providerReturnedModel": metadata.get("providerReturnedModel") or None,
        "mode": metadata.get("mode"), "finishReason": metadata.get("finishReason"),
        "durationMs": metadata.get("durationMs"), "stages": stages,
        "modelCallsInferredFromStages": len(stages) if stages else None,
        "degradedStages": [s["stage"] for s in stages if s["status"] == "fallback"],
        "hasSpec": bool(metadata.get("spec")),
        "resources": {key: metadata.get(key) for key in (
            "styleProfileId", "skillRefs", "knowledgeRefs", "caseRefs", "primitiveRefs")},
        "technical": metadata.get("technicalReport"),
        "artistic": {"status": "not_evaluated", "score": None, "durationMs": None},
        "usage": {"inputTokens": None, "outputTokens": None, "totalTokens": None,
                  "reasoningTokens": None, "estimatedCostUsd": None},
    }
    if metadata.get("status"):
        rec["status"] = metadata.get("status")
    elif isinstance(run_report, dict) and run_report.get("status"):
        rec["status"] = run_report.get("status")
    if metadata.get("planningStatus"):
        rec["planningStatus"] = metadata.get("planningStatus")
    if metadata.get("errorSummary"):
        rec["errorSummary"] = metadata.get("errorSummary")
    if isinstance(run_report, dict):
        rec["runReport"] = run_report
        if not rec["providerReturnedModel"] and run_report.get("providerReturnedModel"):
            rec["providerReturnedModel"] = run_report.get("providerReturnedModel")
        for report_key, usage_key in (
            ("totalInputTokens", "inputTokens"),
            ("totalOutputTokens", "outputTokens"),
            ("totalTokens", "totalTokens"),
            ("totalReasoningTokens", "reasoningTokens"),
            ("estimatedCostUsd", "estimatedCostUsd"),
        ):
            if run_report.get(report_key) is not None:
                rec["usage"][usage_key] = run_report.get(report_key)
    return rec


def collect_usage(api, route_parameters, prior_ids):
    response = api.get("/api/v1/usage")
    if not response.ok:
        return None
    matches = [
        row for row in response.json().get("records", [])
        if row["id"] not in prior_ids and row["modality"] == "text"
        and row["routeMode"] == "manual" and row["providerId"] == route_parameters["providerId"]
        and row["channelId"] == route_parameters["channelId"]
        and row["modelId"] == route_parameters["model"]
    ]
    if len(matches) != 1:
        return None
    row = matches[0]
    return {"inputTokens": row["promptTokens"] or None, "outputTokens": row["completionTokens"] or None,
            "totalTokens": row["totalTokens"] or None, "reasoningTokens": None,
            "estimatedCostUsd": row["estimatedCostUsd"] if row["billingMode"] == "estimated" else None,
            "source": "existing usage API, one matching new record during serial generation"}


CAPTURE_EVENT_AWARE = """async ({html, durationSec, aspectRatio, spec, samplingPlan, mode}) => {
    const {captureEventAwareKeyframes} =
        await import('/src/features/motion/motionExporter.ts');
    return await captureEventAwareKeyframes({
        html, durationSec, aspectRatio, spec, samplingPlan, mode
    });
}"""


def capture_event_aware(context, origin, html, metadata, mode="standard"):
    page = context.new_page()
    try:
        page.goto(origin, wait_until="domcontentloaded", timeout=30_000)
        return page.evaluate(CAPTURE_EVENT_AWARE, {
            "html": html,
            "durationSec": metadata.get("durationSec") or 8,
            "aspectRatio": metadata.get("aspectRatio") or "16:9",
            "spec": metadata.get("spec"),
            "samplingPlan": metadata.get("samplingPlan"),
            "mode": mode,
        })
    except (BrowserError, ValueError) as error:
        return {
            "status": "capture_failed",
            "frames": [],
            "blankFrames": 0,
            "durationMs": 0,
            "failureReason": sanitize_diagnostic_text(str(error))[:240],
        }
    finally:
        page.close()


def apply_run_report_usage(generation_rec, run_report, report_complete=True):
    """Maps cumulative RunReport calls/tokens/cost into generation stats without forging unknowns."""
    if not isinstance(run_report, dict):
        return
    generation_rec["runReport"] = run_report
    if run_report.get("totalCalls") is not None:
        generation_rec["totalCalls"] = run_report.get("totalCalls")
    usage = generation_rec.setdefault("usage", {
        "inputTokens": None, "outputTokens": None, "totalTokens": None,
        "reasoningTokens": None, "estimatedCostUsd": None,
    })
    for report_key, usage_key in (
        ("totalInputTokens", "inputTokens"),
        ("totalOutputTokens", "outputTokens"),
        ("totalTokens", "totalTokens"),
        ("totalReasoningTokens", "reasoningTokens"),
        ("estimatedCostUsd", "estimatedCostUsd"),
    ):
        if run_report.get(report_key) is not None:
            usage[usage_key] = run_report.get(report_key)

    unk_usage = int(run_report.get("unknownUsageCalls") or 0)
    unk_pricing = int(run_report.get("unknownPricingCalls") or 0)
    cost_status = run_report.get("costEnforcementStatus") or ""
    if not report_complete:
        usage["usageCompleteness"] = "incomplete_missing_final_report"
        usage["costCompleteness"] = "incomplete_missing_final_report" if usage.get("estimatedCostUsd") is not None else "unknown"
    else:
        usage["usageCompleteness"] = "partial_unknown_usage" if unk_usage > 0 else "complete"
        if usage.get("estimatedCostUsd") is None:
            usage["costCompleteness"] = "unknown"
        elif unk_usage > 0:
            usage["costCompleteness"] = "partial_unknown_usage"
        elif unk_pricing > 0 or "partial_unknown_pricing" in cost_status:
            usage["costCompleteness"] = "partial_unknown_pricing"
        else:
            usage["costCompleteness"] = "complete"
    usage["unknownUsageCalls"] = unk_usage
    usage["unknownPricingCalls"] = unk_pricing
    usage["source"] = "authoritative_run_report" if report_complete else "latest_known_pre_finalize_run_report"


def save_critique_evidence_frames(root, directory, rnd, revision_id, html_sha256, frames):
    """Writes actual rendered screenshots sent to VisualCritic as standalone evidence files (never Base64 in logs)."""
    evidence = []
    if not frames:
        return evidence
    out_dir = directory / "critique-frames" / f"round-{rnd:02d}-{revision_id}"
    out_dir.mkdir(parents=True, exist_ok=True)
    for idx, frame in enumerate(frames, start=1):
        f_idx = int(frame.get("index") or idx)
        data_url = frame.get("dataUrl") or ""
        ext = "jpg"
        raw_bytes = None
        if isinstance(data_url, str) and ";base64," in data_url:
            header, b64 = data_url.split(";base64,", 1)
            if "image/png" in header:
                ext = "png"
            elif "image/webp" in header:
                ext = "webp"
            try:
                raw_bytes = base64.b64decode(b64)
            except Exception:
                raw_bytes = None
        rec = {
            "index": f_idx,
            "timeSec": frame.get("timeSec"),
            "sceneId": frame.get("sceneId"),
            "event": frame.get("event"),
            "revisionId": revision_id,
            "htmlSha256": html_sha256,
            "isBlank": bool(frame.get("isBlank")),
        }
        if raw_bytes:
            path = out_dir / f"frame-{f_idx:02d}.{ext}"
            path.write_bytes(raw_bytes)
            rec.update(artifact(root, path))
        evidence.append(rec)
    return evidence


def run_quality_loop_for_sample(context, origin, root, directory, metadata, mode="standard", api_request=None):
    """Drives the unified production Q2 QualityLoop APIs with resilient error capture, evidence frames, and cumulative RunReport preservation."""
    api = api_request if api_request is not None else context.request
    run_id = metadata.get("runId")
    ql_meta = metadata.get("qualityLoop") or {}
    if not run_id or not ql_meta.get("enabled"):
        return None

    ql_start = time.perf_counter()
    timings = {
        "captureMs": 0,
        "critiqueMs": 0,
        "repairMs": 0,
        "reverifyMs": 0,
        "qualityLoopTotalMs": 0,
    }
    current_rev = metadata.get("revisionId") or "rev-000"
    current_html = metadata.get("html") or ""
    current_sha = metadata.get("htmlSha256") or hashlib.sha256(current_html.encode("utf-8")).hexdigest()
    current_plan = metadata.get("samplingPlan")
    max_rounds = int(ql_meta.get("maxRepairRounds") or 0)
    round_logs = []
    repair_candidates = []
    loop_error = None
    revisions_dir = directory / "revisions"
    latest_run_report = metadata.get("runReport") if isinstance(metadata.get("runReport"), dict) else None

    for rnd in range(max_rounds + 1):
        cap_t0 = time.perf_counter()
        cap = capture_event_aware(context, origin, current_html, {
            **metadata, "samplingPlan": current_plan
        }, mode=mode)
        timings["captureMs"] += round((time.perf_counter() - cap_t0) * 1000)

        evidence_frames = save_critique_evidence_frames(
            root, directory, rnd, current_rev, current_sha, cap.get("frames") or []
        )

        crit_t0 = time.perf_counter()
        crit_status = None
        crit_ok = False
        crit_body = {}
        try:
            crit_resp = api.post(
                f"/api/v1/motion/runs/{run_id}/critique",
                data={
                    "revisionId": current_rev,
                    "htmlSha256": current_sha,
                    "idempotencyKey": f"bench-crit-r{rnd}",
                    "capture": cap,
                },
                timeout=600_000,
                max_redirects=0,
            )
            crit_status = crit_resp.status
            crit_ok = crit_resp.ok
            try:
                crit_body = crit_resp.json()
            except Exception:
                crit_body = {"status": "failed", "stopReason": f"non-JSON critique response (HTTP {crit_status})"}
        except (BrowserError, ValueError, OSError) as err:
            loop_error = sanitize_diagnostic_text(f"critique request failed: {err}")[:240]
            crit_body = {"status": "failed", "stopReason": loop_error}
        crit_elapsed = round((time.perf_counter() - crit_t0) * 1000)
        if rnd == 0:
            timings["critiqueMs"] += crit_elapsed
        else:
            timings["reverifyMs"] += crit_elapsed

        if isinstance(crit_body.get("runReport"), dict):
            latest_run_report = sanitize_diagnostic_value(crit_body["runReport"])

        crit_obj = crit_body.get("critique") if isinstance(crit_body.get("critique"), dict) else {}
        defects = sanitize_diagnostic_value(crit_obj.get("defects") or [])
        round_entry = {
            "round": rnd,
            "revisionId": current_rev,
            "htmlSha256": current_sha,
            "captureStatus": cap.get("status"),
            "capturedFrames": len(cap.get("frames") or []),
            "evidenceFrames": evidence_frames,
            "sampledTimestamps": [f.get("timeSec") for f in (cap.get("frames") or []) if f.get("timeSec") is not None],
            "sampledScenes": cap.get("sampledScenes") or [],
            "uncoveredScenes": cap.get("uncoveredScenes") or [],
            "blankFrames": cap.get("blankFrames", 0),
            "critiqueHttpStatus": crit_status,
            "evaluationStatus": crit_obj.get("evaluationStatus"),
            "artisticScore": crit_obj.get("artisticScore"),
            "coverage": crit_obj.get("coverage") or [],
            "missingDimensions": crit_obj.get("missingDimensions") or [],
            "defects": defects,
            "shouldRepair": bool(crit_body.get("shouldRepair")),
            "promoted": crit_body.get("promoted"),
            "rolledBack": bool(crit_body.get("rolledBack")),
            "selectionReason": sanitize_diagnostic_text(crit_body.get("selectionReason") or "") or None,
            "stopReason": sanitize_diagnostic_text(crit_body.get("stopReason") or "") or None,
        }
        round_logs.append(round_entry)

        if not crit_ok or not crit_body.get("shouldRepair") or rnd >= max_rounds:
            break

        rep_t0 = time.perf_counter()
        rep_status = None
        rep_ok = False
        rep_body = {}
        try:
            rep_resp = api.post(
                f"/api/v1/motion/runs/{run_id}/repair",
                data={
                    "parentRevisionId": current_rev,
                    "idempotencyKey": f"bench-rep-r{rnd + 1}",
                },
                timeout=600_000,
                max_redirects=0,
            )
            rep_status = rep_resp.status
            rep_ok = rep_resp.ok
            try:
                rep_body = rep_resp.json()
            except Exception:
                rep_body = {"eligible": False, "stopReason": f"non-JSON repair response (HTTP {rep_status})"}
        except (BrowserError, ValueError, OSError) as err:
            loop_error = sanitize_diagnostic_text(f"repair request failed: {err}")[:240]
            rep_body = {"eligible": False, "stopReason": loop_error}
        timings["repairMs"] += round((time.perf_counter() - rep_t0) * 1000)

        if isinstance(rep_body.get("runReport"), dict):
            latest_run_report = sanitize_diagnostic_value(rep_body["runReport"])

        round_entry["repairHttpStatus"] = rep_status
        round_entry["repairRevisionId"] = rep_body.get("revisionId")
        round_entry["repairEligible"] = bool(rep_body.get("eligible"))
        round_entry["repairTruncated"] = bool(rep_body.get("truncated"))
        if rep_body.get("stopReason"):
            round_entry["repairStopReason"] = sanitize_diagnostic_text(rep_body["stopReason"])

        # Q3-10A: Persist every repair candidate HTML + SHA-256 immediately so rolled-back
        # candidates never lose raw evidence even if finalize reverts to draft.
        rep_html = rep_body.get("html") or ""
        if rep_html:
            cand_rev_id = rep_body.get("revisionId") or f"rev-r{rnd + 1}"
            cand_dir = revisions_dir / cand_rev_id
            cand_dir.mkdir(parents=True, exist_ok=True)
            cand_html_path = cand_dir / "source.html"
            cand_html_path.write_text(rep_html, encoding="utf-8")
            cand_sha = hashlib.sha256(rep_html.encode("utf-8")).hexdigest()
            cand_rec = {
                "revisionId": cand_rev_id,
                "round": rnd + 1,
                "eligible": bool(rep_body.get("eligible")),
                "truncated": bool(rep_body.get("truncated")),
                "htmlSha256": cand_sha,
                "htmlArtifact": artifact(root, cand_html_path),
                "renderStatus": "pending",
            }
            if rep_body.get("stopReason"):
                cand_rec["stopReason"] = sanitize_diagnostic_text(rep_body["stopReason"])
            repair_candidates.append(cand_rec)
            round_entry["repairHtmlSha256"] = cand_sha
            round_entry["repairHtmlArtifact"] = cand_rec["htmlArtifact"]

        if not rep_ok or not rep_body.get("eligible") or not rep_body.get("shouldRecapture") or not rep_html:
            break

        # P0 QL2 Guard: benchmark QualityLoop MUST collect real multi-timestamp, aspect-ratio-aware
        # before/after sandbox probes AND real browser/runtime errors, and call POST /patch/verify.
        if rep_body.get("repairMode") == "local_patch":
            dur_sec = float(metadata.get("durationSec") or 8)
            ratio = str(metadata.get("aspectRatio") or "16:9").strip()
            dim_map = {"9:16": (540, 960), "1:1": (720, 720), "4:3": (800, 600), "21:9": (1050, 450)}
            pw, ph = dim_map.get(ratio, (960, 540))
            sampled_ts = [float(t) for t in (round_entry.get("sampledTimestamps") or []) if isinstance(t, (int, float))]
            if len(sampled_ts) >= 3:
                probe_times = sorted({sampled_ts[0], sampled_ts[len(sampled_ts) // 2], sampled_ts[-1]})[:4]
            else:
                probe_times = sorted({round(min(0.6, dur_sec * 0.1), 2), round(dur_sec * 0.45, 2), round(max(0.5, dur_sec - 0.5), 2)})
            probe_page = context.new_page()
            try:
                def _probe_doc(doc_html: str) -> tuple[list[dict], list[str], int]:
                    inlined = inline_runtime_scripts(doc_html)
                    errs: list[str] = []
                    probe_page.on("pageerror", lambda e: errs.append(f"pageerror: {str(e)[:180]}"))
                    probe_page.on("console", lambda m: errs.append(f"console.error: {m.text[:180]}") if m.type == "error" else None)
                    probe_page.set_content(
                        f"<!doctype html><html><body style='margin:0;background:#000;'>"
                        f"<iframe id='pstage' sandbox='allow-scripts' style='width:{pw}px;height:{ph}px;border:0;'></iframe>"
                        f"<script>window.__cvIframeErrs=[];window.__cvReady=false;"
                        f"window.addEventListener('message',function(e){{"
                        f"var f=document.getElementById('pstage');if(!f||e.source!==f.contentWindow)return;"
                        f"var d=e.data||{{}};if(d.type==='canvloom-ready')window.__cvReady=true;"
                        f"if(d.type==='canvloom-error'||d.type==='canvloom-runtime-error')window.__cvIframeErrs.push(String(d.error||d.message||'iframe error').slice(0,180));"
                        f"}});</script></body></html>",
                        wait_until="load",
                    )
                    probe_page.evaluate("(h) => { document.getElementById('pstage').srcdoc = h; }", inlined)
                    probe_page.wait_for_timeout(650)
                    iframe_errs = probe_page.evaluate("() => window.__cvIframeErrs || []")
                    for ie in iframe_errs:
                        errs.append(f"iframe: {ie}")
                    if not probe_page.evaluate("() => !!window.__cvReady"):
                        errs.append("runtime_not_ready: canvloom-ready handshake not received")
                    snaps: list[dict] = []
                    blank_cnt = 0
                    for ts in probe_times:
                        snap = probe_page.evaluate(
                            """([t, sid]) => new Promise((resolve, reject) => {
                                const ifr = document.getElementById('pstage');
                                const rid = 'bench-probe-' + Date.now() + '-' + Math.random().toString(36).slice(2,6);
                                const timer = setTimeout(() => reject(new Error('probe timeout at t=' + t)), 5000);
                                const onMsg = (e) => {
                                    if (e.source !== ifr.contentWindow || !e.data || e.data.type !== 'canvloom-probe-data') return;
                                    if (e.data.requestId !== rid || e.data.runSessionId !== sid) return;
                                    const rawLen = JSON.stringify(e.data).length;
                                    if (rawLen > 65536) { clearTimeout(timer); window.removeEventListener('message', onMsg); reject(new Error('probe payload > 65536 bytes')); return; }
                                    if (!Array.isArray(e.data.objects)) { clearTimeout(timer); window.removeEventListener('message', onMsg); reject(new Error('probe objects missing')); return; }
                                    clearTimeout(timer); window.removeEventListener('message', onMsg); resolve(e.data);
                                };
                                window.addEventListener('message', onMsg);
                                ifr.contentWindow.postMessage({ type: 'canvloom-inspect-objects', requestId: rid, runSessionId: sid, timeSec: t }, '*');
                            })""",
                            [ts, run_id],
                        )
                        snaps.append(snap)
                        has_vis = any(
                            o.get("existsAtRuntime") and o.get("visible") and (o.get("effectiveOpacity") or 0) > 0.01
                            for o in (snap.get("objects") or [])
                        )
                        if snap.get("objects") and not has_vis:
                            blank_cnt += 1
                    return snaps, errs, blank_cnt

                before_probes, _, _ = _probe_doc(current_html)
                after_probes, after_errs, blank_cnt = _probe_doc(rep_html)
                v_resp = api.post(
                    f"/api/v1/motion/runs/{run_id}/patch/verify",
                    data={
                        "revisionId": rep_body["revisionId"],
                        "htmlSha256": rep_body.get("htmlSha256") or cand_sha,
                        "specSha256": rep_body.get("specSha256") or "",
                        "action": "verify",
                        "runSessionId": run_id,
                        "jsErrors": after_errs,
                        "blankFrameCount": blank_cnt,
                        "beforeProbes": before_probes,
                        "afterProbes": after_probes,
                    },
                    timeout=30_000,
                    max_redirects=0,
                )
                v_body = v_resp.json() if v_resp.ok else {"technicalRuntimeVerified": False, "rolledBack": True, "httpStatus": v_resp.status}
                round_entry["localPatchVerify"] = sanitize_diagnostic_value(v_body)
                if not v_body.get("technicalRuntimeVerified") or v_body.get("rolledBack"):
                    break
            except Exception as probe_err:
                round_entry["localPatchVerifyError"] = sanitize_diagnostic_text(str(probe_err))[:200]
                break
            finally:
                probe_page.close()

        current_rev = rep_body["revisionId"]
        current_html = rep_html
        current_sha = rep_body.get("htmlSha256") or hashlib.sha256(current_html.encode("utf-8")).hexdigest()
        if rep_body.get("samplingPlan"):
            current_plan = rep_body["samplingPlan"]

    fin_status = None
    fin_ok = False
    fin_body = {}
    try:
        fin_resp = api.post(
            f"/api/v1/motion/runs/{run_id}/finalize",
            data={"action": "finalize"},
            timeout=60_000,
            max_redirects=0,
        )
        fin_status = fin_resp.status
        fin_ok = fin_resp.ok
        try:
            fin_body = fin_resp.json()
        except Exception:
            fin_body = {"status": "failed", "stopReason": f"non-JSON finalize response (HTTP {fin_status})"}
    except (BrowserError, ValueError, OSError) as err:
        loop_error = sanitize_diagnostic_text(f"finalize request failed: {err}")[:240]
        fin_body = {"status": "failed", "stopReason": loop_error}

    final_report_complete = bool(fin_ok and isinstance(fin_body.get("runReport"), dict))
    effective_run_report = sanitize_diagnostic_value(fin_body["runReport"]) if final_report_complete else latest_run_report

    timings["qualityLoopTotalMs"] = round((time.perf_counter() - ql_start) * 1000)
    ql_summary = {
        "runId": run_id,
        "finalizeHttpStatus": fin_status,
        "status": fin_body.get("status") or "failed",
        "qualityLoopStatus": fin_body.get("qualityLoopStatus"),
        "statsCompleteness": "complete" if final_report_complete else "incomplete_finalize_failed",
        "selectedRevisionId": fin_body.get("selectedRevisionId"),
        "rolledBack": bool(fin_body.get("rolledBack")),
        "selectionReason": sanitize_diagnostic_text(fin_body.get("selectionReason") or "") or None,
        "stopReason": sanitize_diagnostic_text(fin_body.get("stopReason") or loop_error or "") or None,
        "timingsMs": timings,
        "rounds": round_logs,
        "repairCandidates": repair_candidates,
    }
    if effective_run_report is not None:
        ql_summary["runReport"] = effective_run_report
    write_json(directory / "quality-loop.json", ql_summary)
    return ql_summary, fin_ok, fin_body, final_report_complete


def persist_rolled_back_candidate_renders(context, origin, root, directory, ql_summary, final_sha, metadata):
    """Offline-render any persisted repair candidate that was rolled back (not selected as final)
    so keyframes, MP4, and SHA-256 hashes are preserved with zero extra model calls."""
    candidates = ql_summary.get("repairCandidates") or []
    changed = False
    for cand in candidates:
        rev_id = cand.get("revisionId") or "rev-unknown"
        if cand.get("htmlSha256") == final_sha:
            cand["renderStatus"] = "reused_as_final"
            changed = True
            continue
        if not cand.get("eligible"):
            cand["renderStatus"] = "unrenderable_not_eligible"
            changed = True
            continue
        cand_dir = directory / "revisions" / rev_id
        cand_html_path = cand_dir / "source.html"
        if not cand_html_path.exists():
            cand["renderStatus"] = "unrecoverable_missing_html"
            changed = True
            continue
        cand_html = cand_html_path.read_text(encoding="utf-8")
        try:
            cand_render = render(context, origin, root, cand_dir, cand_html, metadata)
            cand["render"] = cand_render
            cand["renderStatus"] = cand_render.get("status") or "failed"
        except Exception as err:
            cand["renderStatus"] = "export_failed"
            cand["renderFailureReason"] = sanitize_diagnostic_text(str(err))[:240]
        changed = True
    if changed:
        write_json(directory / "quality-loop.json", ql_summary)


def is_systematic_upstream_failure(sample):
    """Identify clear systematic upstream transport/gateway failures (EOF, connection reset,
    502/503/504) for batch stop protection without adding automatic retries."""
    http_info = sample.get("http") or {}
    gen_info = sample.get("generation") or {}
    status_code = http_info.get("httpStatus")
    combined = " ".join(
        str(x or "") for x in (
            http_info.get("failureReason"),
            gen_info.get("errorSummary"),
            (sample.get("qualityLoop") or {}).get("stopReason"),
        )
    ).lower()
    if gen_info.get("status") != "failed" and status_code not in (502, 503, 504):
        return False, ""
    for marker in (
        "unexpected eof",
        "eof",
        "connection reset",
        "connection refused",
        "broken pipe",
        "upstream gateway timeout",
        "bad gateway",
        "service unavailable",
        "gateway timeout",
    ):
        if marker in combined:
            return True, f"systematic upstream failure ({marker})"
    if status_code in (502, 503, 504) and gen_info.get("status") == "failed":
        return True, f"systematic upstream HTTP {status_code}"
    return False, ""


def live_sample(context, origin, root, directory, request, enable_quality_loop=False, api_request=None):
    sample_start = time.perf_counter()
    api = api_request if api_request is not None else context.request
    response = api.get("/api/v1/usage")
    prior = {row["id"] for row in response.json().get("records", [])} if response.ok else None
    write_json(directory / "request.json", request)
    start = time.perf_counter()
    metadata = {}
    http_record = {}
    request_succeeded = False
    failure_diag_written = False
    try:
        response = api.post("/api/v1/motion/generate", data=request, timeout=600_000,
                            max_redirects=0)
        http_record["httpStatus"] = response.status
        if response.ok:
            metadata = response.json()
            if not isinstance(metadata, dict):
                raise ValueError("generation response JSON is not an object")
            write_json(directory / "response.json", metadata)
            request_succeeded = True
        else:
            http_record["failureReason"] = f"generation API returned HTTP {response.status}"
            raw_payload = None
            try:
                raw_payload = response.json()
            except Exception:
                raw_payload = None
            metadata = extract_failure_diagnostics(raw_payload)
            write_json(directory / "failure-diagnostics.json", metadata)
            failure_diag_written = True
            if metadata.get("errorSummary"):
                print(f"  [diagnostic] HTTP {response.status}: {metadata['errorSummary']}", file=sys.stderr, flush=True)
    except (BrowserError, ValueError, OSError):
        http_record["failureReason"] = "generation request or response decoding failed"
        metadata = {"status": "failed"}
    initial_gen_ms = round((time.perf_counter() - start) * 1000)
    http_record["latencyMs"] = initial_gen_ms
    write_json(directory / "http.json", http_record)
    timings = {
        "initialGenerateMs": initial_gen_ms,
        "draftExportMs": None,
        "finalExportMs": None,
        "sampleTotalMs": None,
    }
    result = {
        "generation": task_record(metadata),
        "http": {**http_record, "generateRequests": 1},
        "timingsMs": timings,
        "artifacts": {
            key: artifact(root, directory / name)
            for key, name in (("request", "request.json"), ("http", "http.json"))
        },
    }
    if failure_diag_written:
        result["artifacts"]["failureDiagnostics"] = artifact(root, directory / "failure-diagnostics.json")
    if isinstance(metadata.get("runReport"), dict):
        apply_run_report_usage(result["generation"], metadata["runReport"])
    elif prior is not None:
        usage = collect_usage(api, request, prior)
        if usage:
            existing_reasoning = result["generation"]["usage"].get("reasoningTokens")
            if usage.get("reasoningTokens") is None and existing_reasoning is not None:
                usage["reasoningTokens"] = existing_reasoning
            result["generation"]["usage"] = usage

    if request_succeeded and metadata.get("html") and result["generation"].get("status") != "failed":
        draft_html = metadata["html"]
        final_html = draft_html
        if enable_quality_loop and metadata.get("runId") and (metadata.get("qualityLoop") or {}).get("enabled"):
            # Preserve immutable initial draft for Q2 paired blind review (draft vs final).
            (directory / "draft.html").write_text(draft_html, encoding="utf-8")
            result["artifacts"]["draftHtml"] = artifact(root, directory / "draft.html")
            ql_outcome = run_quality_loop_for_sample(context, origin, root, directory, metadata, mode=request.get("mode", "standard"), api_request=api)
            if ql_outcome is not None:
                ql_summary, fin_ok, fin_body, final_report_complete = ql_outcome
                result["qualityLoop"] = ql_summary
                result["artifacts"]["qualityLoop"] = artifact(root, directory / "quality-loop.json")
                timings.update(ql_summary.get("timingsMs") or {})
                if ql_summary.get("runReport"):
                    apply_run_report_usage(result["generation"], ql_summary["runReport"], report_complete=final_report_complete)
                elif not final_report_complete:
                    result["generation"]["usage"]["usageCompleteness"] = "incomplete_missing_final_report"
                    result["generation"]["usage"]["costCompleteness"] = "incomplete_missing_final_report"
                result["generation"]["status"] = ql_summary.get("status") or result["generation"].get("status")
                if not fin_ok or ql_summary.get("status") == "failed" or not fin_body.get("html"):
                    result["render"] = {
                        "status": "not_run",
                        "failureReason": ql_summary.get("stopReason") or "quality loop finalized with no eligible candidate",
                    }
                    timings["sampleTotalMs"] = round((time.perf_counter() - sample_start) * 1000)
                    return result
                final_html = fin_body["html"]

            # Render independent real MP4 for draft (zero extra LLM calls) and compare hashes honestly.
            draft_dir = directory / "draft"
            draft_dir.mkdir(exist_ok=True)
            t_draft = time.perf_counter()
            draft_render = render(context, origin, root, draft_dir, draft_html, metadata)
            timings["draftExportMs"] = round((time.perf_counter() - t_draft) * 1000)
            result["draftRender"] = draft_render

            draft_sha = hashlib.sha256(draft_html.encode("utf-8")).hexdigest()
            final_sha = hashlib.sha256(final_html.encode("utf-8")).hexdigest()
            identical = (draft_sha == final_sha)
            result["pairedComparison"] = {
                "draftHtmlSha256": draft_sha,
                "finalHtmlSha256": final_sha,
                "draftAndFinalIdentical": identical,
            }
            (directory / "source.html").write_text(final_html, encoding="utf-8")
            write_json(directory / "motion-spec.json", metadata.get("spec"))
            result["artifacts"].update({
                key: artifact(root, directory / name) for key, name in (
                    ("response", "response.json"), ("html", "source.html"), ("spec", "motion-spec.json"))
            })
            if identical:
                # Explicitly reuse identical artifact without fabricating separate improvement.
                result["render"] = draft_render
                timings["finalExportMs"] = 0
            else:
                t_final = time.perf_counter()
                result["render"] = render(context, origin, root, directory, final_html, metadata)
                timings["finalExportMs"] = round((time.perf_counter() - t_final) * 1000)

            # Q3-10A: Persist offline MP4/keyframes/SHA-256 for any rolled-back repair candidates.
            if enable_quality_loop and isinstance(result.get("qualityLoop"), dict):
                persist_rolled_back_candidate_renders(
                    context, origin, root, directory, result["qualityLoop"], final_sha, metadata,
                )
            timings["sampleTotalMs"] = round((time.perf_counter() - sample_start) * 1000)
            return result

        (directory / "source.html").write_text(final_html, encoding="utf-8")
        write_json(directory / "motion-spec.json", metadata.get("spec"))
        result["artifacts"].update({
            key: artifact(root, directory / name) for key, name in (
                ("response", "response.json"), ("html", "source.html"), ("spec", "motion-spec.json"))
        })
        t_final = time.perf_counter()
        result["render"] = render(context, origin, root, directory, final_html, metadata)
        timings["finalExportMs"] = round((time.perf_counter() - t_final) * 1000)
        # P0: Zero-paid production piece-integrity check on QualityLoop=OFF default creation path.
        int_body = run_default_path_integrity_check(
            context, origin, api, root, final_html, metadata, request, result.get("render"),
        )
        apply_default_path_integrity_result(result, int_body)
    else:
        result["render"] = {
            "status": "not_run",
            "failureReason": http_record.get("failureReason") or "generation produced no renderable HTML",
        }
    timings["sampleTotalMs"] = round((time.perf_counter() - sample_start) * 1000)
    return result


def run_default_path_integrity_check(context, origin, api, root, final_html, metadata, request, render_info):
    """Zero-paid production integrity check for QualityLoop=OFF default & Q4 paths.
    Never conflates MP4 export failure with runtime/GSAP unload; collects real browser
    runtimeLoaded, gsapLoaded, actualTimelineDuration, and JS errors, and records
    non-200 / timeout / INSUFFICIENT_EVIDENCE explicitly without silent fallback.
    """
    runtime_loaded = None
    gsap_loaded = None
    actual_dur = None
    js_errors = []
    probe_page = None
    try:
        probe_page = context.new_page()
        probe_page.on("pageerror", lambda exc: js_errors.append(str(exc)[:200]))
        probe_page.on("console", lambda msg: js_errors.append(msg.text[:200]) if msg.type == "error" else None)
        probe_page.goto(origin, wait_until="domcontentloaded", timeout=15_000)
        probe_page.set_content(
            "<!doctype html><html><body style='margin:0;background:#000;overflow:hidden;'>"
            "<iframe id='cv-int-stage' sandbox='allow-scripts' style='width:640px;height:360px;border:0;display:block;'></iframe>"
            "</body></html>",
            wait_until="load",
        )
        probe_page.evaluate(
            """(h) => {
                window.__cvIntErrs = [];
                window.addEventListener('message', (e) => {
                    const f = document.getElementById('cv-int-stage');
                    if (!f || e.source !== f.contentWindow || !e.data) return;
                    if (e.data.type === 'canvloom-error' || e.data.type === 'canvloom-runtime-error') {
                        window.__cvIntErrs.push(String(e.data.message || e.data.error || e.data.type).slice(0, 200));
                    }
                });
                document.getElementById('cv-int-stage').srcdoc = h;
            }""",
            final_html,
        )
        probe_page.wait_for_timeout(500)
        frame = probe_page.locator("#cv-int-stage").element_handle().content_frame()
        if frame is not None:
            rt_info = frame.evaluate(
                """() => ({
                    runtimeLoaded: !!window.__canvloomMotion,
                    gsapLoaded: !!window.gsap,
                    duration: (window.__canvloomMotion && typeof window.__canvloomMotion.getDuration === 'function')
                        ? Number(window.__canvloomMotion.getDuration())
                        : null
                })"""
            )
            runtime_loaded = bool(rt_info.get("runtimeLoaded"))
            gsap_loaded = bool(rt_info.get("gsapLoaded"))
            if isinstance(rt_info.get("duration"), (int, float)) and rt_info["duration"] > 0:
                actual_dur = float(rt_info["duration"])
        iframe_errs = probe_page.evaluate("() => window.__cvIntErrs || []") or []
        for ie in iframe_errs:
            if ie and ie not in js_errors:
                js_errors.append(str(ie)[:200])
    except Exception as probe_exc:
        js_errors.append(f"integrity_probe_exception: {str(probe_exc)[:180]}")
    finally:
        if probe_page is not None:
            try:
                probe_page.close()
            except Exception:
                pass

    kf_list = (render_info or {}).get("keyframes") or []
    frames_payload = []
    for idx_f, kf in enumerate(kf_list, start=1):
        rel_p = kf.get("path")
        if not rel_p:
            continue
        fp = root / rel_p
        if not fp.exists():
            continue
        frames_payload.append({
            "index": idx_f,
            "timeSec": float(kf.get("timeSec") or 0.0),
            "mimeType": "image/jpeg",
            "dataUrl": "data:image/jpeg;base64," + base64.b64encode(fp.read_bytes()).decode("ascii"),
            "width": int(kf.get("width") or 960),
            "height": int(kf.get("height") or 540),
            "isBlank": bool(kf.get("isBlank", False)),
        })

    cap_status = "succeeded" if frames_payload else ("capture_failed" if (render_info or {}).get("status") not in ("succeeded", None) else "empty")
    int_payload = {
        "runId": metadata.get("runId") or "",
        "revisionId": metadata.get("revisionId") or "rev-000",
        "declaredDurationSec": int(metadata.get("durationSec") or request.get("durationSec") or 8),
        "spec": metadata.get("spec"),
        "jsErrors": js_errors,
        "capture": {
            "status": cap_status,
            "frames": frames_payload,
        },
    }
    if runtime_loaded is not None:
        int_payload["runtimeLoaded"] = runtime_loaded
    if gsap_loaded is not None:
        int_payload["gsapLoaded"] = gsap_loaded
    if actual_dur is not None:
        int_payload["actualTimelineDuration"] = actual_dur

    try:
        int_resp = api.post("/api/v1/motion/integrity-check", data=int_payload, timeout=30_000)
        if not int_resp.ok:
            return {
                "status": "INTEGRITY_CHECK_HTTP_ERROR",
                "httpStatus": int_resp.status,
                "passed": False,
                "modelCalls": 0,
                "runtimeLoaded": runtime_loaded,
                "gsapLoaded": gsap_loaded,
                "jsErrors": js_errors,
                "error": (int_resp.text() or "")[:240],
            }
        body = int_resp.json()
        body["observedRuntimeLoaded"] = runtime_loaded
        body["observedGsapLoaded"] = gsap_loaded
        body["observedJsErrors"] = js_errors
        return body
    except Exception as exc:
        return {
            "status": "INTEGRITY_CHECK_ERROR",
            "passed": False,
            "modelCalls": 0,
            "runtimeLoaded": runtime_loaded,
            "gsapLoaded": gsap_loaded,
            "jsErrors": js_errors,
            "error": str(exc)[:240],
        }


def apply_default_path_integrity_result(result, int_body):
    result["productionIntegrity"] = int_body
    st = (int_body or {}).get("status")
    result["generation"]["integrityStatus"] = st or "INSUFFICIENT_EVIDENCE"
    if st == "PIECE_INTEGRITY_FAILED":
        result["generation"]["status"] = "piece_integrity_failed"
        result["generation"]["integrityFailureCategory"] = int_body.get("failureCategory")
    elif st == "INVALID_RENDER":
        result["generation"]["status"] = "invalid_render"
        result["generation"]["integrityFailureCategory"] = int_body.get("failureCategory")
    elif st in ("INSUFFICIENT_EVIDENCE", "INTEGRITY_CHECK_HTTP_ERROR", "INTEGRITY_CHECK_ERROR"):
        result["generation"]["integrityFailureCategory"] = int_body.get("failureCategory") or "insufficient_evidence"


def check_vite_capture_module(context, render_origin):
    """Verify the Vite render origin serves /src/features/motion/motionExporter.ts cleanly."""
    page = context.new_page()
    try:
        page.goto(render_origin, wait_until="domcontentloaded", timeout=30_000)
        ok = page.evaluate("""async () => {
            const mod = await import('/src/features/motion/motionExporter.ts');
            return Boolean(mod && typeof mod.planAdaptiveKeyframeTimestamps === 'function');
        }""")
        return bool(ok), ""
    except (BrowserError, ValueError) as exc:
        return False, sanitize_diagnostic_text(str(exc))[:240]
    finally:
        page.close()


def run_environment_preflight(context, api_request, render_origin, api_base, root,
                              draft_html_path=None, repaired_html_path=None, spec_path=None):
    """Zero-paid-call preflight verifying Vite TS dynamic module loading, Go backend API
    separation, Chromium capture/MP4 export, and comparable timestamps before any paid run."""
    checks = {
        "renderOrigin": render_origin,
        "apiBase": api_base,
        "viteCaptureModuleOk": False,
        "backendApiHealthOk": False,
        "qualityLoopAuditEndpointOk": False,
        "paidModelCalls": 0,
    }
    mod_ok, mod_err = check_vite_capture_module(context, render_origin)
    checks["viteCaptureModuleOk"] = mod_ok
    if not mod_ok:
        checks["viteCaptureModuleError"] = mod_err or "captureEventAwareFrames not exported by /src/utils/motionCapture.ts"
        return False, checks

    health_resp = api_request.get("/api/v1/health")
    checks["backendApiHealthOk"] = bool(health_resp.ok)
    if not health_resp.ok:
        checks["backendApiHealthError"] = f"HTTP {health_resp.status}"
        return False, checks

    # Verify /api/v1/motion/runs/audit -> /finalize round-trip with 0 paid calls.
    probe_html = "<!doctype html><html><head><title>Preflight</title></head><body><div>OK</div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>"
    spec_data = None
    if spec_path and Path(spec_path).exists():
        spec_data = read_json(Path(spec_path))
    if draft_html_path and Path(draft_html_path).exists():
        probe_html = Path(draft_html_path).read_text(encoding="utf-8")

    aud_resp = api_request.post("/api/v1/motion/runs/audit", data={
        "currentHtml": probe_html,
        "prompt": "preflight zero-cost check",
        "spec": spec_data,
        "aspectRatio": "16:9",
        "durationSec": 8,
        "language": "zh",
        "mode": "standard",
        "routeMode": "auto",
        "budget": {"maxCalls": 1, "maxWallTimeSeconds": 60},
    }, timeout=30_000)
    try:
        aud_data = aud_resp.json()
    except Exception:
        aud_data = None
    # Note: if no provider is configured in a clean CI env, audit may return 400 (route resolution);
    # when a provider IS configured, audit returns 200 with runId & samplingPlan and we finalize immediately (0 LLM calls).
    sampling_plan = None
    if aud_resp.ok and isinstance(aud_data, dict) and aud_data.get("runId"):
        checks["qualityLoopAuditEndpointOk"] = True
        sampling_plan = aud_data.get("samplingPlan")
        fin_resp = api_request.post(f"/api/v1/motion/runs/{aud_data['runId']}/finalize",
                                    data={"action": "finalize"}, timeout=30_000)
        checks["qualityLoopFinalizeEndpointOk"] = bool(fin_resp.ok)
    else:
        checks["qualityLoopAuditEndpointOk"] = False
        checks["qualityLoopAuditError"] = f"HTTP {aud_resp.status}: {sanitize_diagnostic_text(str((aud_data or {}).get('error', '')))[:160]}"
        return False, checks

    # Optional full Chromium capture + MP4 export check on paired draft & repaired HTML.
    if draft_html_path and Path(draft_html_path).exists():
        meta = {
            "durationSec": 8,
            "aspectRatio": "16:9",
            "spec": spec_data,
            "samplingPlan": sampling_plan,
            "technicalReport": {"passed": True, "score": 100},
        }
        d_html = Path(draft_html_path).read_text(encoding="utf-8")
        d_cap = capture_event_aware(context, render_origin, d_html, meta, mode="standard")
        d_dir = root / "preflight-draft"
        d_dir.mkdir(parents=True, exist_ok=True)
        d_ren = render(context, render_origin, root, d_dir, d_html, meta)
        d_ts = [round(float(f.get("timeSec", 0.0)), 2) for f in d_cap.get("frames", [])]
        checks["draftCapture"] = {
            "status": d_cap.get("status"),
            "frames": len(d_cap.get("frames", [])),
            "blankFrames": d_cap.get("blankFrames"),
            "timestamps": d_ts,
        }
        checks["draftRenderStatus"] = d_ren.get("status")
        if d_cap.get("status") not in ("succeeded", "partial") or not d_ts or d_ren.get("status") != "succeeded":
            return False, checks

        if repaired_html_path and Path(repaired_html_path).exists():
            r_html = Path(repaired_html_path).read_text(encoding="utf-8")
            r_cap = capture_event_aware(context, render_origin, r_html, meta, mode="standard")
            r_dir = root / "preflight-repaired"
            r_dir.mkdir(parents=True, exist_ok=True)
            r_ren = render(context, render_origin, root, r_dir, r_html, meta)
            r_ts = [round(float(f.get("timeSec", 0.0)), 2) for f in r_cap.get("frames", [])]
            comparable = len(d_ts) == len(r_ts) and all(abs(a - b) <= 0.1 for a, b in zip(d_ts, r_ts))
            checks["repairedCapture"] = {
                "status": r_cap.get("status"),
                "frames": len(r_cap.get("frames", [])),
                "blankFrames": r_cap.get("blankFrames"),
                "timestamps": r_ts,
            }
            checks["repairedRenderStatus"] = r_ren.get("status")
            checks["timestampsComparable"] = comparable
            if r_cap.get("status") not in ("succeeded", "partial") or not comparable or r_ren.get("status") != "succeeded":
                return False, checks

    return True, checks


def write_text_lf(path, text):
    """Write UTF-8 text with explicit LF newlines so disk SHA-256 matches Go backend HashHTML across OSes."""
    path.write_bytes((text or "").replace("\r\n", "\n").encode("utf-8"))


def live_sample_q4(context, origin, root, directory, request, enable_quality_loop=False, api_request=None):
    """Execute the Q4 two-phase production API (Design -> Styleframe -> Implement -> MP4 -> QualityLoop -> Finalize)."""
    sample_start = time.perf_counter()
    api = api_request if api_request is not None else context.request
    write_json(directory / "request.json", {**request, "providerId": "configured", "channelId": "configured"})

    timings = {
        "designMs": None,
        "styleframeRenderMs": 0,
        "implementMs": None,
        "draftExportMs": None,
        "finalExportMs": None,
        "sampleTotalMs": None,
    }
    http_record = {"designRequests": 1, "styleframeRequests": 0, "implementRequests": 0}
    artifacts_map = {"request": artifact(root, directory / "request.json")}

    # 1. Design stage (Explorer / Fused Planning + Styleframe HTML gen)
    t_design = time.perf_counter()
    design_body = {}
    design_ok = False
    try:
        design_resp = api.post("/api/v1/motion/runs/design", data=request, timeout=1_500_000, max_redirects=0)
        http_record["designHttpStatus"] = design_resp.status
        design_ok = design_resp.ok
        try:
            design_body = design_resp.json()
        except Exception:
            design_body = {"status": "failed", "error": f"non-JSON design response (HTTP {design_resp.status})"}
    except (BrowserError, ValueError, OSError) as err:
        http_record["failureReason"] = sanitize_diagnostic_text(f"design request failed: {err}")[:240]
        design_body = {"status": "failed", "error": http_record["failureReason"]}
    timings["designMs"] = round((time.perf_counter() - t_design) * 1000)
    write_json(directory / "design-response.json", sanitize_diagnostic_value(design_body))
    artifacts_map["designResponse"] = artifact(root, directory / "design-response.json")

    if not design_ok or not isinstance(design_body, dict) or not design_body.get("runId"):
        http_record["httpStatus"] = http_record.get("designHttpStatus")
        http_record["failureReason"] = http_record.get("failureReason") or f"design API returned HTTP {http_record.get('designHttpStatus')}"
        write_json(directory / "http.json", http_record)
        artifacts_map["http"] = artifact(root, directory / "http.json")
        fail_diag = extract_failure_diagnostics(design_body)
        write_json(directory / "failure-diagnostics.json", fail_diag)
        artifacts_map["failureDiagnostics"] = artifact(root, directory / "failure-diagnostics.json")
        rec = task_record(fail_diag)
        if isinstance(design_body.get("runReport"), dict):
            apply_run_report_usage(rec, design_body["runReport"], report_complete=False)
        timings["sampleTotalMs"] = round((time.perf_counter() - sample_start) * 1000)
        return {
            "generation": rec,
            "http": http_record,
            "timingsMs": timings,
            "artifacts": artifacts_map,
            "render": {"status": "not_run", "failureReason": http_record["failureReason"]},
        }

    run_id = design_body["runId"]
    sf_dir = directory / "styleframes"
    sf_dir.mkdir(exist_ok=True)
    sf_records = []
    styleframe_submit_failed = False
    styleframe_fail_reason = None

    # 2. Isolated Chromium Styleframe rendering & per-version evidence persistence
    pending = [p for p in (design_body.get("styleframePayloads") or []) if p.get("renderStatus") == "pending" and p.get("html")]
    if pending:
        page = context.new_page()
        try:
            page.goto(origin, wait_until="domcontentloaded")
            safety = 0
            while pending and safety < 4:
                safety += 1
                next_pending = []
                for sf in pending:
                    sf_id = sf["styleframeId"]
                    ver = sf["version"]
                    html_path = sf_dir / f"{sf_id}-v{ver}.html"
                    write_text_lf(html_path, sf["html"])

                    t_sf = time.perf_counter()
                    rendered = page.evaluate(RENDER_STYLEFRAME, {
                        "html": sf["html"],
                        "width": sf["spec"].get("width", 960),
                        "height": sf["spec"].get("height", 540),
                    })
                    timings["styleframeRenderMs"] += round((time.perf_counter() - t_sf) * 1000)

                    img_art = None
                    if rendered.get("dataUrl") and ";base64," in rendered["dataUrl"]:
                        img_bytes = base64.b64decode(rendered["dataUrl"].split(";base64,", 1)[1])
                        img_path = sf_dir / f"{sf_id}-v{ver}.jpg"
                        img_path.write_bytes(img_bytes)
                        img_art = artifact(root, img_path)

                    http_record["styleframeRequests"] += 1
                    sub_resp = api.post(
                        f"/api/v1/motion/runs/{run_id}/styleframes/{sf_id}/render",
                        data={
                            "version": ver,
                            "htmlSha256": sf["htmlSha256"],
                            "renderStatus": rendered["renderStatus"],
                            "dataUrl": rendered.get("dataUrl"),
                            "clientIsBlank": bool(rendered.get("clientIsBlank")),
                            "failureReason": rendered.get("failureReason"),
                            "idempotencyKey": f"bench-{sf_id}-v{ver}",
                        },
                        timeout=900_000,
                        max_redirects=0,
                    )
                    try:
                        sub_body = sub_resp.json()
                    except Exception:
                        sub_body = {"status": "failed", "error": f"non-JSON styleframe submit response (HTTP {sub_resp.status})"}

                    rev_path = sf_dir / f"{sf_id}-v{ver}-review.json"
                    write_json(rev_path, sanitize_diagnostic_value(sub_body))

                    # Find exact version record in allStyleframes (immutable per-version evidence)
                    ver_meta = None
                    for item in (sub_body.get("allStyleframes") or []):
                        if (item.get("spec") or {}).get("styleframeId") == sf_id and item.get("version") == ver:
                            ver_meta = item
                            break
                    if ver_meta is None:
                        ver_meta = sub_body.get("styleframe") or {}

                    sf_records.append({
                        "styleframeId": sf_id,
                        "version": ver,
                        "httpStatus": sub_resp.status,
                        "html": artifact(root, html_path),
                        "image": img_art,
                        "reviewJson": artifact(root, rev_path),
                        "renderStatus": ver_meta.get("renderStatus"),
                        "persistenceStatus": ver_meta.get("persistenceStatus"),
                        "reviewStatus": ver_meta.get("reviewStatus"),
                        "assetId": ver_meta.get("assetId"),
                        "imageSha256": ver_meta.get("imageSha256"),
                    })

                    if not sub_resp.ok:
                        styleframe_submit_failed = True
                        styleframe_fail_reason = sanitize_diagnostic_text(sub_body.get("error") or f"styleframe submit HTTP {sub_resp.status}")[:240]
                        break

                    if sub_body.get("needsRevision") and sub_body.get("revisedHtml"):
                        next_sf = sub_body.get("styleframe") or {}
                        next_pending.append({
                            **sf,
                            "version": next_sf.get("version", ver + 1),
                            "htmlSha256": next_sf.get("htmlSha256"),
                            "html": sub_body["revisedHtml"],
                            "renderStatus": "pending",
                        })
                if styleframe_submit_failed:
                    break
                pending = next_pending
        finally:
            page.close()

    if styleframe_submit_failed:
        http_record["httpStatus"] = 502
        http_record["failureReason"] = styleframe_fail_reason
        write_json(directory / "http.json", http_record)
        artifacts_map["http"] = artifact(root, directory / "http.json")
        rec = task_record({"status": "failed", "errorSummary": styleframe_fail_reason})
        if isinstance(design_body.get("runReport"), dict):
            apply_run_report_usage(rec, design_body["runReport"], report_complete=False)
        timings["sampleTotalMs"] = round((time.perf_counter() - sample_start) * 1000)
        return {
            "generation": rec,
            "http": http_record,
            "timingsMs": timings,
            "artifacts": artifacts_map,
            "q4Design": {"styleframes": sf_records, "failedReason": styleframe_fail_reason},
            "render": {"status": "not_run", "failureReason": styleframe_fail_reason},
        }

    # 3. Implement stage (freezes FrozenArtDirection + generates final motion HTML)
    t_impl = time.perf_counter()
    http_record["implementRequests"] = 1
    metadata = {}
    impl_ok = False
    try:
        impl_resp = api.post(f"/api/v1/motion/runs/{run_id}/implement", data={"idempotencyKey": "bench-impl-1"}, timeout=600_000, max_redirects=0)
        http_record["httpStatus"] = impl_resp.status
        impl_ok = impl_resp.ok
        try:
            metadata = impl_resp.json()
        except Exception:
            metadata = {"status": "failed", "error": f"non-JSON implement response (HTTP {impl_resp.status})"}
    except (BrowserError, ValueError, OSError) as err:
        http_record["failureReason"] = sanitize_diagnostic_text(f"implement request failed: {err}")[:240]
        metadata = {"status": "failed", "error": http_record["failureReason"]}
    timings["implementMs"] = round((time.perf_counter() - t_impl) * 1000)
    http_record["latencyMs"] = (timings["designMs"] or 0) + (timings["implementMs"] or 0)
    write_json(directory / "http.json", http_record)
    artifacts_map["http"] = artifact(root, directory / "http.json")

    if not impl_ok or not isinstance(metadata, dict) or not metadata.get("html"):
        fail_diag = extract_failure_diagnostics(metadata)
        write_json(directory / "failure-diagnostics.json", fail_diag)
        artifacts_map["failureDiagnostics"] = artifact(root, directory / "failure-diagnostics.json")
        rec = task_record(fail_diag)
        if isinstance(metadata.get("runReport"), dict):
            apply_run_report_usage(rec, metadata["runReport"], report_complete=False)
        timings["sampleTotalMs"] = round((time.perf_counter() - sample_start) * 1000)
        return {
            "generation": rec,
            "http": http_record,
            "timingsMs": timings,
            "artifacts": artifacts_map,
            "q4Design": {"styleframes": sf_records},
            "render": {"status": "not_run", "failureReason": http_record.get("failureReason") or metadata.get("error") or "implement failed"},
        }

    write_json(directory / "response.json", sanitize_diagnostic_value(metadata))
    artifacts_map["response"] = artifact(root, directory / "response.json")

    result = {
        "generation": task_record(metadata),
        "http": http_record,
        "timingsMs": timings,
        "artifacts": artifacts_map,
        "q4Design": {
            "artDirectionHash": (metadata.get("frozenArtDirection") or {}).get("hash"),
            "degradedWithoutVisual": bool((metadata.get("frozenArtDirection") or {}).get("degradedWithoutVisual")),
            "styleframeImagesAttached": metadata.get("styleframeImagesAttached", 0),
            "attachedStyleframes": metadata.get("attachedStyleframes") or [],
            "designEvidenceAssetId": metadata.get("designEvidenceAssetId"),
            "styleframes": sf_records,
        },
    }
    if isinstance(metadata.get("runReport"), dict):
        apply_run_report_usage(result["generation"], metadata["runReport"])

    draft_html = metadata["html"]
    final_html = draft_html
    write_text_lf(directory / "draft.html", draft_html)
    artifacts_map["draftHtml"] = artifact(root, directory / "draft.html")

    # 4. Seamless handoff to existing Q2 QualityLoop + MP4 export (reusing verified render & run_quality_loop_for_sample!)
    if enable_quality_loop and metadata.get("runId") and (metadata.get("qualityLoop") or {}).get("enabled"):
        ql_outcome = run_quality_loop_for_sample(
            context, origin, root, directory, metadata,
            mode=request.get("mode", "standard"), api_request=api,
        )
        if ql_outcome is not None:
            ql_summary, fin_ok, fin_body, final_report_complete = ql_outcome
            result["qualityLoop"] = ql_summary
            artifacts_map["qualityLoop"] = artifact(root, directory / "quality-loop.json")
            timings.update(ql_summary.get("timingsMs") or {})
            if ql_summary.get("runReport"):
                apply_run_report_usage(result["generation"], ql_summary["runReport"], report_complete=final_report_complete)
            elif not final_report_complete:
                result["generation"]["usage"]["usageCompleteness"] = "incomplete_missing_final_report"
                result["generation"]["usage"]["costCompleteness"] = "incomplete_missing_final_report"
            result["generation"]["status"] = ql_summary.get("status") or result["generation"].get("status")
            if not fin_ok or ql_summary.get("status") == "failed" or not fin_body.get("html"):
                result["render"] = {
                    "status": "not_run",
                    "failureReason": ql_summary.get("stopReason") or "quality loop finalized with no eligible candidate",
                }
                timings["sampleTotalMs"] = round((time.perf_counter() - sample_start) * 1000)
                return result
            final_html = fin_body["html"]

        draft_dir = directory / "draft"
        draft_dir.mkdir(exist_ok=True)
        t_draft = time.perf_counter()
        draft_render = render(context, origin, root, draft_dir, draft_html, metadata)
        timings["draftExportMs"] = round((time.perf_counter() - t_draft) * 1000)
        result["draftRender"] = draft_render

        draft_sha = hashlib.sha256(draft_html.replace("\r\n", "\n").encode("utf-8")).hexdigest()
        final_sha = hashlib.sha256(final_html.replace("\r\n", "\n").encode("utf-8")).hexdigest()
        identical = (draft_sha == final_sha)
        result["pairedComparison"] = {
            "draftHtmlSha256": draft_sha,
            "finalHtmlSha256": final_sha,
            "draftAndFinalIdentical": identical,
        }
        write_text_lf(directory / "source.html", final_html)
        write_json(directory / "motion-spec.json", metadata.get("spec"))
        artifacts_map["html"] = artifact(root, directory / "source.html")
        artifacts_map["spec"] = artifact(root, directory / "motion-spec.json")
        if identical:
            result["render"] = draft_render
            timings["finalExportMs"] = 0
        else:
            t_final = time.perf_counter()
            result["render"] = render(context, origin, root, directory, final_html, metadata)
            timings["finalExportMs"] = round((time.perf_counter() - t_final) * 1000)

        if isinstance(result.get("qualityLoop"), dict):
            persist_rolled_back_candidate_renders(
                context, origin, root, directory, result["qualityLoop"], final_sha, metadata,
            )
    else:
        write_text_lf(directory / "source.html", final_html)
        write_json(directory / "motion-spec.json", metadata.get("spec"))
        artifacts_map["html"] = artifact(root, directory / "source.html")
        artifacts_map["spec"] = artifact(root, directory / "motion-spec.json")
        t_final = time.perf_counter()
        result["render"] = render(context, origin, root, directory, final_html, metadata)
        timings["finalExportMs"] = round((time.perf_counter() - t_final) * 1000)
        # P0: Zero-paid production piece-integrity check on QualityLoop=OFF default creation path.
        int_body = run_default_path_integrity_check(
            context, origin, api, root, final_html, metadata, request, result.get("render"),
        )
        apply_default_path_integrity_result(result, int_body)

    timings["sampleTotalMs"] = round((time.perf_counter() - sample_start) * 1000)
    return result


def run(args, suite, root):
    commit = suite["baselineCommit"]
    report_path = root / "report.json"
    checkout_sha = command("git", "rev-parse", "HEAD").decode().strip()
    effective_mode = getattr(args, "mode", None) or suite["mode"]
    model_override = getattr(args, "model", None)
    effective_model = model_override.strip() if isinstance(model_override, str) and model_override.strip() else suite["model"]
    visual_refs_enabled = bool(getattr(args, "enable_visual_references", False) and not getattr(args, "disable_visual_references", False))
    q5_primitives_enabled = bool(getattr(args, "enable_q5_primitives", False) and not getattr(args, "disable_q5_primitives", False))
    q6_narrative_enabled = bool(getattr(args, "enable_narrative_director", False) and not getattr(args, "disable_narrative_director", False))
    q6_spec_v2_enabled = bool(getattr(args, "enable_motion_spec_v2", False) and not getattr(args, "disable_motion_spec_v2", False))
    q6_local_patch_enabled = bool(getattr(args, "enable_local_patch_edit", False) and not getattr(args, "disable_local_patch_edit", False))
    q6_ql2_enabled = bool(getattr(args, "enable_quality_loop_v2", False) and not getattr(args, "disable_quality_loop_v2", False))
    runtime_sha256 = compute_local_runtime_sha256()
    run_config = {
        "checkoutCommit": checkout_sha,
        "model": effective_model,
        "modelOverride": model_override.strip() if isinstance(model_override, str) and model_override.strip() else None,
        "mode": effective_mode,
        "qualityLoopEnabled": bool(args.quality_loop and not args.disable_quality_loop),
        "taskRoutingEnabled": bool(getattr(args, "enable_task_routing", False) and not getattr(args, "disable_task_routing", False)),
        "creativeDesignEnabled": bool(getattr(args, "enable_creative_design", False) and not getattr(args, "disable_creative_design", False)),
        "visualReferencesEnabled": visual_refs_enabled,
        "q5PrimitivesEnabled": q5_primitives_enabled,
        "q6NarrativeDirectorEnabled": q6_narrative_enabled,
        "q6MotionSpecV2Enabled": q6_spec_v2_enabled,
        "q6LocalPatchEditEnabled": q6_local_patch_enabled,
        "q6QualityLoopV2Enabled": q6_ql2_enabled,
        "referenceDigests": compute_admitted_reference_digests() if visual_refs_enabled else {},
        "runtimeSha256": runtime_sha256,
        "visionDisabled": bool(getattr(args, "disable_vision", False)),
        "providerId": args.provider,
        "channelId": args.channel,
    }
    if args.resume and report_path.exists():
        report = read_json(report_path)
        prev_cfg = report.get("runConfig")
        if args.track == "live" and isinstance(prev_cfg, dict):
            mismatches = [
                f"{k}: {prev_cfg.get(k)!r} -> {v!r}"
                for k, v in run_config.items()
                if prev_cfg.get(k) != v
            ]
            if mismatches:
                raise ValueError("resume configuration drift detected: " + "; ".join(mismatches))
        report["resumedAtUtc"] = datetime.now(timezone.utc).isoformat()
    else:
        report = {"schemaVersion": "1.0", "commit": commit, "track": args.track,
                  "checkoutCommit": checkout_sha, "runConfig": run_config,
                  "startedAtUtc": datetime.now(timezone.utc).isoformat(), "samples": [],
                  "renderInput": "archived_inline_runtime" if args.archive_screenshot else "original_html",
                  "frameCapture": "chromium_screenshot" if args.archive_screenshot else "motion_exporter"}
    if args.track == "archive":
        manifest, report["sourceArchive"] = archive(commit, root)
    write_json(report_path, report)

    api_base = getattr(args, "api_base", None) or args.origin
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(headless=True, chromium_sandbox=(os.environ.get("CI", "").lower() != "true"))
        context = browser.new_context(base_url=args.origin, service_workers="block",
                                      viewport={"width": 960, "height": 540})
        api_ctx = playwright.request.new_context(base_url=api_base) if api_base != args.origin else None
        with context:
            api = api_ctx if api_ctx is not None else context.request
            capabilities = api.get("/api/v1/motion/capabilities")
            if not capabilities.ok or not capabilities.json().get("ffmpegAvailable"):
                raise ValueError("Canvloom MP4 export unavailable")
            report["environment"] = {
                "python": sys.version.split()[0], "playwright": version("playwright"),
                "chromium": browser.version, "platform": sys.platform,
                "ffmpeg": command("ffmpeg", "-version").decode().splitlines()[0],
                "profile": "540p24", "capabilities": capabilities.json(),
                "canvloomVersion": api.get("/api/v1/health").json()["version"],
                "renderOrigin": args.origin,
                "apiBase": api_base,
            }
            runtime_matches = {}
            served_runtime_sha256 = {}
            for name in RUNTIME_FILES:
                response = context.request.get("/motion/" + name)
                body_norm = response.body().replace(b"\r\n", b"\n") if response.ok else b""
                served_runtime_sha256[name] = hashlib.sha256(body_norm).hexdigest() if response.ok else None
                matches = response.ok and body_norm == git_blob(
                    commit, PUBLIC + name
                )
                runtime_matches[name] = matches
                if not matches and not args.allow_runtime_drift:
                    raise ValueError(f"served runtime differs from baseline: {name}")
            report["environment"] = {**report.get("environment", {}),
                                     "baselineRuntimeMatch": runtime_matches,
                                     "servedRuntimeSha256": served_runtime_sha256}
            report["runConfig"]["servedRuntimeSha256"] = served_runtime_sha256
            if args.track == "preflight":
                ok, pf = run_environment_preflight(
                    context, api, args.origin, api_base, root,
                    draft_html_path=getattr(args, "draft_html", None),
                    repaired_html_path=getattr(args, "repaired_html", None),
                    spec_path=getattr(args, "spec_json", None),
                )
                report["preflight"] = pf
                report["summary"] = {"preflightPassed": ok, "paidModelCalls": 0}
                write_json(report_path, report)
                if api_ctx is not None:
                    api_ctx.dispose()
                browser.close()
                print(report_path)
                return 0 if ok else 1
            if args.track == "archive":
                tasks = {item.get("exampleId"): item for item in suite["tasks"]}
                for example in manifest["examples"]:
                    task = tasks[example["id"]]
                    if args.task and task["id"] != args.task:
                        continue
                    directory = root / task["id"]
                    directory.mkdir()
                    print(f"Exporting {task['id']} {example['id']}", flush=True)
                    source = root / "source/examples"
                    metadata = read_json(source / example["metadata"])
                    result = {
                        "id": task["id"], "exampleId": example["id"],
                        "provenance": {"display": "bundled_cache", "recordedGeneration": "agent",
                                       "originalPrompt": None, "generation": metadata.get("sourceKind")},
                        "generation": task_record(metadata),
                    }
                    html = (source / example["html"]).read_text(encoding="utf-8")
                    if args.archive_screenshot:
                        html = inline_archived_runtime(root / "source", html)
                    result["render"] = render(context, args.origin, root, directory, html,
                                              metadata, archived=True, screenshot=args.archive_screenshot)
                    report["samples"].append(result)
                    write_json(report_path, report)
            else:
                if args.quality_loop and not args.disable_quality_loop:
                    pf_ok, pf_checks = run_environment_preflight(context, api, args.origin, api_base, root)
                    report["preflight"] = pf_checks
                    if not pf_ok:
                        write_json(report_path, report)
                        raise ValueError(f"QualityLoop environment preflight failed before any paid call: {pf_checks}")
                report["authorizedCostCeilingUsd"] = args.approved_budget_usd
                providers = api.get("/api/v1/providers").json()["providers"]
                selected_channel = None
                for p in providers:
                    if p["id"] == args.provider and p["enabled"]:
                        for ch in p["channels"]:
                            if ch["id"] == args.channel and ch["enabled"] and ch["protocolType"] in (
                                "openai.chat", "openai.responses", "anthropic.messages", "gemini.generate"
                            ):
                                selected_channel = ch
                                break
                if selected_channel is None:
                    raise ValueError("specified enabled text provider and channel were not found")
                resolved_model_row = None
                try:
                    models_resp = api.get("/api/v1/models")
                    if models_resp.ok:
                        for m in models_resp.json().get("models") or []:
                            if m.get("providerId") == args.provider and (
                                m.get("providerModelId") == effective_model or m.get("id") == effective_model
                            ):
                                resolved_model_row = m
                                break
                except Exception:
                    pass
                report["runConfig"]["protocolType"] = selected_channel.get("protocolType")
                report["runConfig"]["channelTimeoutMs"] = selected_channel.get("timeoutMs")
                done_ids = {s["id"] for s in report.get("samples", [])}
                target_ids = None
                if args.sample_ids:
                    target_ids = {s.strip() for s in args.sample_ids.split(",") if s.strip()}
                planned_pairs = []
                for task in suite["tasks"]:
                    for attempt in range(1, task["initialSamples"] + 1):
                        sid = f"{task['id']}-{attempt:02d}"
                        if sid in done_ids:
                            continue
                        if target_ids is not None and sid not in target_ids:
                            continue
                        planned_pairs.append((task, sid))
                        if args.max_samples is not None and len(planned_pairs) >= args.max_samples:
                            break
                    if args.max_samples is not None and len(planned_pairs) >= args.max_samples:
                        break

                max_consec_upstream = getattr(args, "max_consecutive_upstream_failures", 2)
                consecutive_upstream = 0
                not_attempted = list(report.get("notAttemptedSamples") or [])

                if bool(getattr(args, "enable_visual_references", False) and not getattr(args, "disable_visual_references", False)):
                    vpf_ok, vpf_report = run_visual_reference_preflight(api, args.origin, planned_pairs)
                    report["visualReferencePreflight"] = vpf_report
                    write_json(report_path, report)
                    if not vpf_ok:
                        raise ValueError(
                            f"Strict visual reference preflight failed before any paid call: {vpf_report['errors']}"
                        )

                for idx, (task, sample_id) in enumerate(planned_pairs):
                    directory = root / sample_id
                    directory.mkdir(exist_ok=True)
                    print(f"Generating {sample_id}", flush=True)
                    request = {"prompt": task["prompt"], "durationSec": task["durationSec"],
                               "aspectRatio": suite["aspectRatio"], "language": suite["language"],
                               "mode": effective_mode, "stylePreset": task["stylePreset"],
                               "routeMode": "manual", "providerId": args.provider,
                               "channelId": args.channel, "model": effective_model,
                               "disableQualityLoop": bool(args.disable_quality_loop),
                               "enableTaskRouting": bool(getattr(args, "enable_task_routing", False)),
                               "disableTaskRouting": bool(getattr(args, "disable_task_routing", False)),
                               "enableCreativeDesign": bool(getattr(args, "enable_creative_design", False) and not getattr(args, "disable_creative_design", False)),
                               "enableVisualReferences": bool(getattr(args, "enable_visual_references", False) and not getattr(args, "disable_visual_references", False)),
                               "disableVisualReferences": bool(getattr(args, "disable_visual_references", False)),
                               "enableQ5Primitives": bool(getattr(args, "enable_q5_primitives", False) and not getattr(args, "disable_q5_primitives", False)),
                               "disableQ5Primitives": bool(getattr(args, "disable_q5_primitives", False)),
                               "enableNarrativeDirector": q6_narrative_enabled,
                               "disableNarrativeDirector": bool(getattr(args, "disable_narrative_director", False)),
                               "enableMotionSpecV2": q6_spec_v2_enabled,
                               "disableMotionSpecV2": bool(getattr(args, "disable_motion_spec_v2", False)),
                               "enableLocalPatchEdit": q6_local_patch_enabled,
                               "disableLocalPatchEdit": bool(getattr(args, "disable_local_patch_edit", False)),
                               "enableQualityLoopV2": q6_ql2_enabled,
                               "disableQualityLoopV2": bool(getattr(args, "disable_quality_loop_v2", False))}
                    if getattr(args, "disable_vision", False):
                        request["visionEnabled"] = False
                    try:
                        reuse_dir = getattr(args, "reuse_draft_dir", None)
                        if reuse_dir is not None:
                            cand_a = reuse_dir / "samples" / sample_id / "response.json"
                            cand_b = reuse_dir / sample_id / "response.json"
                            draft_path = cand_a if cand_a.exists() else cand_b
                            if not draft_path.exists():
                                raise ValueError(f"--reuse-draft-dir missing fixed draft for {sample_id}: {cand_a}")
                            fixed_draft = read_json(draft_path)
                            fixed_html = fixed_draft.get("html") or ""
                            if not fixed_html:
                                raise ValueError(f"fixed draft {draft_path} has empty html")
                            fixed_sha = hashlib.sha256(fixed_html.encode("utf-8")).hexdigest()
                            directory.mkdir(parents=True, exist_ok=True)
                            (directory / "index.html").write_text(fixed_html, encoding="utf-8")
                            audit_req = {
                                "currentHtml": fixed_html,
                                "prompt": request["prompt"],
                                "spec": fixed_draft.get("spec"),
                                "aspectRatio": request["aspectRatio"],
                                "durationSec": request["durationSec"],
                                "language": request["language"],
                                "mode": request["mode"],
                                "routeMode": request["routeMode"],
                                "providerId": request["providerId"],
                                "channelId": request["channelId"],
                                "model": request["model"],
                                "enableTaskRouting": request["enableTaskRouting"],
                                "disableTaskRouting": request["disableTaskRouting"],
                                "enableNarrativeDirector": request["enableNarrativeDirector"],
                                "disableNarrativeDirector": request["disableNarrativeDirector"],
                                "enableMotionSpecV2": request["enableMotionSpecV2"],
                                "disableMotionSpecV2": request["disableMotionSpecV2"],
                                "enableLocalPatchEdit": request["enableLocalPatchEdit"],
                                "disableLocalPatchEdit": request["disableLocalPatchEdit"],
                                "enableQualityLoopV2": request["enableQualityLoopV2"],
                                "disableQualityLoopV2": request["disableQualityLoopV2"],
                            }
                            if "visionEnabled" in request:
                                audit_req["visionEnabled"] = request["visionEnabled"]
                            audit_status, audit_resp = api.json_request("POST", "/api/v1/motion/runs/audit", audit_req)
                            if audit_status != 200 or not isinstance(audit_resp, dict):
                                raise ValueError(f"audit run creation failed for fixed draft ({audit_status}): {audit_resp}")
                            # Build THIS run's authoritative metadata from audit_resp (NEVER copy historical q6Flags/runReport!)
                            current_run_meta = {
                                "runId": audit_resp.get("runId"),
                                "revisionId": audit_resp.get("revisionId", "rev-000"),
                                "html": fixed_html,
                                "htmlSha256": audit_resp.get("htmlSha256", fixed_sha),
                                "spec": fixed_draft.get("spec"),
                                "specSha256": audit_resp.get("specSha256"),
                                "durationSec": request["durationSec"],
                                "aspectRatio": request["aspectRatio"],
                                "mode": request["mode"],
                                "model": request["model"],
                                "routeMode": request["routeMode"],
                                "samplingPlan": audit_resp.get("samplingPlan"),
                                "qualityLoop": audit_resp.get("qualityLoop"),
                                "q6Flags": audit_resp.get("q6Flags"),
                                "objectBindingReport": audit_resp.get("objectBindingReport"),
                                "reusedDraftPath": str(draft_path),
                                "reusedDraftSha256": fixed_sha,
                            }
                            write_json(directory / "response.json", current_run_meta)
                            ql_enabled_now = bool(args.quality_loop and not args.disable_quality_loop)
                            ql_summary = None
                            final_html = fixed_html
                            gen_rec = task_record({
                                "status": "reused_fixed_draft",
                                "reusedDraftPath": str(draft_path),
                                "reusedDraftSha256": fixed_sha,
                                "auditRunId": audit_resp.get("runId"),
                            })
                            if ql_enabled_now:
                                ql_summary, ql_final_html = run_quality_loop_for_sample(
                                    context, args.origin, root, directory, current_run_meta,
                                    mode=request["mode"], api_request=api,
                                )
                                if ql_final_html:
                                    final_html = ql_final_html
                                    (directory / "index.html").write_text(final_html, encoding="utf-8")
                                if isinstance(ql_summary, dict) and isinstance(ql_summary.get("runReport"), dict):
                                    apply_run_report_usage(gen_rec, ql_summary["runReport"], report_complete=True)
                            render_res = render_html(context, args.origin, root, directory, final_html, request["durationSec"], request["aspectRatio"])
                            sample = {
                                "generation": gen_rec,
                                "http": {"generateRequests": 0, "auditRequests": 1},
                                "render": render_res,
                                "qualityLoop": ql_summary,
                            }
                        elif request["enableCreativeDesign"]:
                            sample = live_sample_q4(context, args.origin, root, directory, request,
                                                    enable_quality_loop=bool(args.quality_loop and not args.disable_quality_loop),
                                                    api_request=api)
                        else:
                            sample = live_sample(context, args.origin, root, directory, request,
                                                 enable_quality_loop=bool(args.quality_loop and not args.disable_quality_loop),
                                                 api_request=api)
                    except Exception as sample_err:
                        # Isolate per-sample failures while preserving any already-persisted usage/diagnostics on disk.
                        recovered_gen = task_record({"status": "failed", "errorSummary": sanitize_diagnostic_text(str(sample_err))[:240]})
                        ql_path = directory / "quality-loop.json"
                        resp_path = directory / "response.json"
                        if ql_path.exists():
                            ql_disk = read_json(ql_path)
                            if isinstance(ql_disk.get("runReport"), dict):
                                apply_run_report_usage(recovered_gen, ql_disk["runReport"], report_complete=False)
                        elif resp_path.exists():
                            resp_disk = read_json(resp_path)
                            if isinstance(resp_disk.get("runReport"), dict):
                                apply_run_report_usage(recovered_gen, resp_disk["runReport"], report_complete=False)
                        sample = {
                            "generation": recovered_gen,
                            "http": {"generateRequests": 1, "failureReason": sanitize_diagnostic_text(str(sample_err))[:240]},
                            "render": {"status": "not_run", "failureReason": "sample execution raised exception"},
                        }
                    resp_disk_meta = read_json(directory / "response.json") if (directory / "response.json").exists() else {}
                    ql_disk_meta = read_json(directory / "quality-loop.json") if (directory / "quality-loop.json").exists() else {}
                    sample["modelRouting"] = build_model_routing_audit(request, resp_disk_meta, selected_channel, resolved_model_row)
                    sample["primitiveAudit"] = build_sample_primitive_audit(resp_disk_meta, sample.get("render"), q5_primitives_enabled)
                    sample["q6Audit"] = {
                        "requestedFlags": {
                            "narrativeDirector": q6_narrative_enabled,
                            "motionSpecV2": q6_spec_v2_enabled,
                            "localPatchEdit": q6_local_patch_enabled,
                            "qualityLoopV2": q6_ql2_enabled,
                        },
                        "serverEffectiveFlags": resp_disk_meta.get("q6Flags"),
                        "specSha256": resp_disk_meta.get("specSha256"),
                        "specSchemaVersion": (resp_disk_meta.get("spec") or {}).get("schemaVersion") if isinstance(resp_disk_meta.get("spec"), dict) else None,
                        "narrativePresent": isinstance((resp_disk_meta.get("spec") or {}).get("narrative"), dict) if isinstance(resp_disk_meta.get("spec"), dict) else False,
                        "objectBindingReport": resp_disk_meta.get("objectBindingReport"),
                        "ql2Status": ql_disk_meta.get("ql2Status"),
                        "ql2Decision": ql_disk_meta.get("ql2Decision"),
                        "reuseDraftDir": str(args.reuse_draft_dir) if getattr(args, "reuse_draft_dir", None) else None,
                    }
                    report["samples"].append({"id": sample_id, "taskId": task["id"], **sample})

                    is_up_fail, up_reason = is_systematic_upstream_failure(sample)
                    if is_up_fail:
                        consecutive_upstream += 1
                    else:
                        consecutive_upstream = 0

                    if max_consec_upstream and max_consec_upstream > 0 and consecutive_upstream >= max_consec_upstream:
                        report["batchStopped"] = {
                            "reason": "consecutive_systematic_upstream_failures",
                            "threshold": max_consec_upstream,
                            "consecutiveFailures": consecutive_upstream,
                            "stoppedAfterSampleId": sample_id,
                            "lastFailure": up_reason,
                        }
                        for rem_task, rem_sid in planned_pairs[idx + 1:]:
                            not_attempted.append({
                                "id": rem_sid,
                                "taskId": rem_task["id"],
                                "status": "not_attempted_batch_stopped",
                                "reason": f"batch stopped after {consecutive_upstream} consecutive systematic upstream failures ({up_reason})",
                            })
                        report["notAttemptedSamples"] = not_attempted
                        write_json(report_path, report)
                        break

                    write_json(report_path, report)
            known_costs = [
                s["generation"]["usage"]["estimatedCostUsd"]
                for s in report["samples"]
                if isinstance((s.get("generation") or {}).get("usage"), dict)
                and s["generation"]["usage"].get("estimatedCostUsd") is not None
            ]
            has_unknown_cost = any(
                (s.get("generation") or {}).get("usage", {}).get("costCompleteness") in (None, "unknown", "partial_unknown_usage", "partial_unknown_pricing")
                for s in report["samples"]
            )
            not_attempted_list = report.get("notAttemptedSamples") or []
            report["summary"] = {
                "attempts": len(report["samples"]),
                "movies": sum(s["render"]["status"] == "succeeded" for s in report["samples"]),
                "succeeded": sum((s.get("generation") or {}).get("status") == "succeeded" for s in report["samples"]),
                "degraded": sum((s.get("generation") or {}).get("status") == "degraded" for s in report["samples"]),
                "failed": sum((s.get("generation") or {}).get("status") == "failed" for s in report["samples"]),
                "notAttemptedBatchStopped": len(not_attempted_list),
            }
            if args.track == "live":
                report["budgetSummary"] = {
                    "authorizedProviderCeilingUsd": args.approved_budget_usd,
                    "knownCumulativeCostUsd": round(sum(known_costs), 6) if known_costs else None,
                    "hasUnknownCostSamples": has_unknown_cost,
                    "localStopRules": "per-run BudgetTracker (MaxCalls/MaxWallTimeSeconds/post-call MaxCostUSD) + provider-side account ceiling",
                }
            write_json(report_path, report)
        if api_ctx is not None:
            api_ctx.dispose()
        browser.close()
    print(report_path)
    return 0 if all(s["render"]["status"] == "succeeded" for s in report["samples"]) else 1


def infer_benchmark_work_type(task_id: str) -> str:
    tid = (task_id or "").upper()
    if tid.startswith("B01"):
        return "industrial-breakdown"
    if tid.startswith("B02"):
        return "knowledge-explainer"
    if tid.startswith("B03"):
        return "brand-narrative"
    return ""


def run_visual_reference_preflight(api, origin: str, planned_pairs: list) -> tuple[bool, dict]:
    """Strict preflight for --enable-visual-references before any paid LLM call.

    Verifies that the LIVE Go server actually loaded production-admitted curated
    references (6-gate + disk SHA-256 verified), that every planned benchmark task
    has at least one relevant admitted reference, and that keyframe images are
    actually served with HTTP 200 and non-empty bytes.
    """
    result = {
        "passed": False,
        "admittedCount": 0,
        "matchedByTask": {},
        "errors": [],
    }
    try:
        resp = api.get("/api/v1/motion/resources")
        if not resp.ok:
            result["errors"].append(f"GET /api/v1/motion/resources failed: HTTP {resp.status}")
            return False, result
        payload = resp.json()
    except Exception as exc:
        result["errors"].append(f"GET /api/v1/motion/resources exception: {exc}")
        return False, result

    admitted = payload.get("visualReferences") or []
    result["admittedCount"] = len(admitted)
    if not admitted:
        result["errors"].append(
            "Live server returned 0 production-admitted visualReferences "
            "(check that frontend/dist is freshly built and manifest contentSha256 matches disk)."
        )
        return False, result

    for task, sample_id in planned_pairs:
        wt = infer_benchmark_work_type(task.get("id", ""))
        matches = []
        for ref in admitted:
            if not isinstance(ref, dict):
                continue
            if ref.get("productionAdmitted") is not True or ref.get("maturity") != "curated_approved":
                continue
            if not ref.get("contentSha256") or not ref.get("version"):
                continue
            work_types = [str(w).lower() for w in (ref.get("workTypes") or [])]
            if not wt or wt in work_types:
                matches.append(ref)
        if not matches:
            result["errors"].append(
                f"No production-admitted curated_approved visual reference matches {sample_id} (workType={wt})."
            )
            continue

        top = matches[0]
        keyframes = top.get("keyframes") or []
        if not keyframes:
            result["errors"].append(f"Matched reference {top.get('id')} has no keyframes.")
            continue

        kf_path = keyframes[0].get("path") or ""
        if not kf_path:
            result["errors"].append(f"Matched reference {top.get('id')} keyframe[0] missing path.")
            continue

        ref_id = top.get("id")
        preview_url = str(top.get("previewVideoPath") or top.get("thumbnailPath") or "")
        if preview_url.startswith("/"):
            base_prefix = preview_url.rsplit("/", 1)[0]
            kf_url = f"{origin.rstrip('/')}{base_prefix}/{kf_path.lstrip('/')}"
        else:
            kf_url = f"{origin.rstrip('/')}/motion/references/{ref_id}/{kf_path.lstrip('/')}"

        try:
            img_resp = api.get(kf_url)
            img_bytes = img_resp.body() if img_resp.ok else b""
            if not img_resp.ok or len(img_bytes) < 500:
                result["errors"].append(
                    f"Served keyframe fetch failed for {ref_id}: {kf_url} (HTTP {img_resp.status}, {len(img_bytes)} bytes)"
                )
                continue
        except Exception as exc:
            result["errors"].append(f"Served keyframe fetch exception for {ref_id} ({kf_url}): {exc}")
            continue

        result["matchedByTask"][sample_id] = {
            "workType": wt,
            "referenceId": ref_id,
            "version": top.get("version"),
            "contentSha256": top.get("contentSha256"),
            "verifiedKeyframeUrl": kf_url,
            "verifiedKeyframeBytes": len(img_bytes),
        }

    result["passed"] = len(result["errors"]) == 0 and len(result["matchedByTask"]) == len(planned_pairs)
    return result["passed"], result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("track", choices=["archive", "live", "preflight"])
    parser.add_argument("--out", required=True, type=Path)
    parser.add_argument("--origin", default="http://127.0.0.1:5173",
                        help="Vite frontend render origin serving /src/utils/motionCapture.ts")
    parser.add_argument("--api-base", default=None,
                        help="Optional Go backend API base URL (defaults to --origin via Vite proxy)")
    parser.add_argument("--draft-html", type=Path, help="Preflight draft HTML path")
    parser.add_argument("--repaired-html", type=Path, help="Preflight repaired HTML path")
    parser.add_argument("--spec-json", type=Path, help="Preflight MotionSpec JSON path")
    parser.add_argument("--task", help="render one bundled task during diagnostics")
    parser.add_argument("--archive-screenshot", action="store_true",
                        help="capture bundled examples with the pinned runtime using Chromium screenshots")
    parser.add_argument("--allow-runtime-drift", action="store_true",
                        help="record current runtime changes while testing the workbench path")
    parser.add_argument("--provider")
    parser.add_argument("--channel")
    parser.add_argument("--approved-budget-usd", type=float,
                        help="authorized cap enforced on the provider account")
    parser.add_argument("--max-samples", type=int,
                        help="optional cap on new live samples to execute in this invocation")
    parser.add_argument("--sample-ids",
                        help="comma-separated sample IDs to run in this batch (e.g. B01-01,B02-01,B03-01)")
    parser.add_argument("--resume", action="store_true",
                        help="resume an existing live output directory, skipping already recorded samples")
    parser.add_argument("--quality-loop", action="store_true",
                        help="enable Q2 QualityLoop (capture -> critique -> repair -> re-verify -> finalize)")
    parser.add_argument("--disable-quality-loop", action="store_true",
                        help="explicitly disable Q2 QualityLoop for ablation comparisons")
    parser.add_argument("--enable-task-routing", action="store_true",
                        help="explicitly opt-in to experimental Q3 task-level knowledge routing (default is static compatibility mode)")
    parser.add_argument("--disable-task-routing", action="store_true",
                        help="explicitly force-disable Q3 task-level routing (takes precedence over --enable-task-routing)")
    parser.add_argument("--enable-creative-design", action="store_true",
                        help="explicitly opt-in to Q4 Creative Explorer / Brief / Styleframe two-phase workflow")
    parser.add_argument("--disable-creative-design", action="store_true",
                        help="explicitly force-disable Q4 Creative Design workflow")
    parser.add_argument("--enable-visual-references", action="store_true",
                        help="explicitly opt-in to Q5 curated visual reference conditioning (G1/G3, default off)")
    parser.add_argument("--disable-visual-references", action="store_true",
                        help="explicitly force-disable Q5 visual references")
    parser.add_argument("--enable-q5-primitives", action="store_true",
                        help="explicitly opt-in to Q5 composable primitive contracts (G2/G3, default off)")
    parser.add_argument("--disable-q5-primitives", action="store_true",
                        help="explicitly force-disable Q5 primitive contracts")
    parser.add_argument("--enable-narrative-director", action="store_true",
                        help="explicitly opt-in to Q6-A Narrative Director (default off)")
    parser.add_argument("--disable-narrative-director", action="store_true",
                        help="explicitly force-disable Q6-A Narrative Director")
    parser.add_argument("--enable-motion-spec-v2", action="store_true",
                        help="explicitly opt-in to Q6-B MotionSpec 2.0 object bindings (default off)")
    parser.add_argument("--disable-motion-spec-v2", action="store_true",
                        help="explicitly force-disable Q6-B MotionSpec 2.0")
    parser.add_argument("--enable-local-patch-edit", action="store_true",
                        help="explicitly opt-in to Q6-C local patch edit (default off)")
    parser.add_argument("--disable-local-patch-edit", action="store_true",
                        help="explicitly force-disable Q6-C local patch edit")
    parser.add_argument("--enable-quality-loop-v2", action="store_true",
                        help="explicitly opt-in to Q6-D QualityLoop 2.0 (default off)")
    parser.add_argument("--disable-quality-loop-v2", action="store_true",
                        help="explicitly force-disable Q6-D QualityLoop 2.0")
    parser.add_argument("--mode", choices=["fast", "standard", "pro"], default=None,
                        help="override suite mode (fast|standard|pro) for controlled Q4 Pro/Standard pairs")
    parser.add_argument("--model", default=None,
                        help="explicitly override suite model ID in API requests without mutating motion_q0.json")
    parser.add_argument("--disable-vision", action="store_true",
                        help="explicitly pass visionEnabled=false to test non-vision branch")
    parser.add_argument("--reuse-draft-dir", type=Path, default=None,
                        help="Q6 paired-experiment option: directory of fixed draft samples (response.json) for paired local-patch / QL2 evaluation without regenerating initial drafts")
    parser.add_argument("--custom-task-file", type=Path, default=None,
                        help="optional JSON file of additional tasks (e.g. textless/non-linear freeform task) merged in memory without mutating frozen motion_q0.json")
    parser.add_argument("--max-consecutive-upstream-failures", type=int, default=2,
                        help="stop live batch after N consecutive systematic upstream EOF/5xx failures (default 2, 0 disables)")
    args = parser.parse_args()
    origin = urlsplit(args.origin)
    if origin.hostname not in ("127.0.0.1", "localhost", "::1") or origin.scheme != "http" or (
        origin.path or origin.query or origin.fragment or origin.username
    ):
        parser.error("--origin must be a loopback Vite origin")
    if args.api_base:
        ab = urlsplit(args.api_base)
        if ab.hostname not in ("127.0.0.1", "localhost", "::1") or ab.scheme != "http" or (
            ab.path or ab.query or ab.fragment or ab.username
        ):
            parser.error("--api-base must be a loopback http URL")
    if args.track == "live" and not (args.provider and args.channel and
                                    0 < (args.approved_budget_usd or 0) < float("inf")):
        parser.error("live requires --provider, --channel and a positive provider-side budget cap")
    suite = read_json(SUITE)
    if getattr(args, "custom_task_file", None):
        extra = read_json(args.custom_task_file)
        extra_tasks = extra.get("tasks") if isinstance(extra, dict) else extra
        if isinstance(extra_tasks, list):
            existing_ids = {t["id"] for t in suite["tasks"]}
            for et in extra_tasks:
                if isinstance(et, dict) and et.get("id") and et["id"] not in existing_ids:
                    suite["tasks"].append(et)
                    existing_ids.add(et["id"])
    if args.task and (args.track != "archive" or args.task not in {
        task["id"] for task in suite["tasks"] if task.get("exampleId")
    }):
        parser.error("--task must identify a bundled task in archive mode")
    if args.archive_screenshot and args.track != "archive":
        parser.error("--archive-screenshot applies only to archive mode")
    if command("git", "rev-parse", TAG).decode().strip() != suite["baselineCommit"]:
        parser.error(f"{TAG} does not match benchmark configuration")
    if args.resume:
        if args.track != "live" or not (args.out / "report.json").exists():
            parser.error("--resume requires live track and an existing report.json")
    else:
        args.out.mkdir(parents=True, exist_ok=False)
    try:
        return run(args, suite, args.out.resolve())
    except (BrowserError, ValueError, OSError, subprocess.CalledProcessError) as error:
        path = args.out / "report.json"
        report = read_json(path) if path.exists() else {"samples": []}
        report["runFailure"] = str(error)
        write_json(path, report)
        print(str(error), file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
