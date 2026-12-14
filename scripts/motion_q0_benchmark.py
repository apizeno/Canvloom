#!/usr/bin/env python3
"""Run the Motion Q0 benchmark through the existing Canvloom API and exporter."""

import argparse
import base64
import hashlib
import json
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
            ack != {"origin": "null", "sandbox": "allow-scripts",
                    "hasBridge": True, "durationSec": duration} for ack in evidence["runtime"]
        ):
            raise ValueError("missing frame evidence or runtime bridge acknowledgement")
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


def run_quality_loop_for_sample(context, origin, directory, metadata, mode="standard"):
    """Drives the unified production Q2 QualityLoop APIs for a generated draft."""
    api = context.request
    run_id = metadata.get("runId")
    ql_meta = metadata.get("qualityLoop") or {}
    if not run_id or not ql_meta.get("enabled"):
        return None

    current_rev = metadata.get("revisionId") or "rev-000"
    current_html = metadata.get("html") or ""
    current_sha = metadata.get("htmlSha256")
    current_plan = metadata.get("samplingPlan")
    max_rounds = int(ql_meta.get("maxRepairRounds") or 0)
    round_logs = []

    for rnd in range(max_rounds + 1):
        cap = capture_event_aware(context, origin, current_html, {
            **metadata, "samplingPlan": current_plan
        }, mode=mode)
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
        crit_body = {}
        try:
            crit_body = crit_resp.json()
        except Exception:
            crit_body = {"status": "failed"}
        round_logs.append({
            "round": rnd,
            "revisionId": current_rev,
            "captureStatus": cap.get("status"),
            "capturedFrames": len(cap.get("frames") or []),
            "blankFrames": cap.get("blankFrames", 0),
            "critiqueHttpStatus": crit_resp.status,
            "critiqueStatus": (crit_body.get("critique") or {}).get("evaluationStatus"),
            "shouldRepair": bool(crit_body.get("shouldRepair")),
            "rolledBack": bool(crit_body.get("rolledBack")),
            "stopReason": crit_body.get("stopReason"),
        })
        if not crit_resp.ok or not crit_body.get("shouldRepair") or rnd >= max_rounds:
            break

        rep_resp = api.post(
            f"/api/v1/motion/runs/{run_id}/repair",
            data={
                "parentRevisionId": current_rev,
                "idempotencyKey": f"bench-rep-r{rnd + 1}",
            },
            timeout=600_000,
            max_redirects=0,
        )
        rep_body = {}
        try:
            rep_body = rep_resp.json()
        except Exception:
            rep_body = {"eligible": False}
        round_logs[-1]["repairHttpStatus"] = rep_resp.status
        round_logs[-1]["repairRevisionId"] = rep_body.get("revisionId")
        round_logs[-1]["repairEligible"] = bool(rep_body.get("eligible"))
        if not rep_resp.ok or not rep_body.get("eligible") or not rep_body.get("shouldRecapture") or not rep_body.get("html"):
            break
        current_rev = rep_body["revisionId"]
        current_html = rep_body["html"]
        current_sha = rep_body.get("htmlSha256")
        if rep_body.get("samplingPlan"):
            current_plan = rep_body["samplingPlan"]

    fin_resp = api.post(
        f"/api/v1/motion/runs/{run_id}/finalize",
        data={"action": "finalize"},
        timeout=60_000,
        max_redirects=0,
    )
    fin_body = {}
    try:
        fin_body = fin_resp.json()
    except Exception:
        fin_body = {"status": "failed"}

    ql_summary = {
        "runId": run_id,
        "finalizeHttpStatus": fin_resp.status,
        "status": fin_body.get("status") or "failed",
        "selectedRevisionId": fin_body.get("selectedRevisionId"),
        "rolledBack": bool(fin_body.get("rolledBack")),
        "selectionReason": fin_body.get("selectionReason"),
        "stopReason": fin_body.get("stopReason"),
        "rounds": round_logs,
    }
    if fin_body.get("runReport"):
        ql_summary["runReport"] = sanitize_diagnostic_value(fin_body["runReport"])
    write_json(directory / "quality-loop.json", ql_summary)
    return ql_summary, fin_resp.ok, fin_body


def live_sample(context, origin, root, directory, request, enable_quality_loop=False):
    api = context.request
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
            # Upstream error bodies may contain local/provider details; keep only whitelisted
            # sanitized structured diagnostic fields, and never persist raw error payloads.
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
    except (BrowserError, ValueError):
        http_record["failureReason"] = "generation request or response decoding failed"
        metadata = {"status": "failed"}
    http_record["latencyMs"] = round((time.perf_counter() - start) * 1000)
    write_json(directory / "http.json", http_record)
    result = {
        "generation": task_record(metadata),
        "http": {**http_record, "generateRequests": 1},
        "artifacts": {
            key: artifact(root, directory / name)
            for key, name in (("request", "request.json"), ("http", "http.json"))
        },
    }
    if failure_diag_written:
        result["artifacts"]["failureDiagnostics"] = artifact(root, directory / "failure-diagnostics.json")
    if prior is not None:
        usage = collect_usage(api, request, prior)
        if usage:
            existing_reasoning = result["generation"]["usage"].get("reasoningTokens")
            if usage.get("reasoningTokens") is None and existing_reasoning is not None:
                usage["reasoningTokens"] = existing_reasoning
            result["generation"]["usage"] = usage
    if request_succeeded and metadata.get("html") and result["generation"].get("status") != "failed":
        final_html = metadata["html"]
        if enable_quality_loop and metadata.get("runId") and (metadata.get("qualityLoop") or {}).get("enabled"):
            # Preserve immutable initial draft for Q2 paired blind review (draft vs final).
            (directory / "draft.html").write_text(metadata["html"], encoding="utf-8")
            result["artifacts"]["draftHtml"] = artifact(root, directory / "draft.html")
            ql_outcome = run_quality_loop_for_sample(context, origin, directory, metadata, mode=request.get("mode", "standard"))
            if ql_outcome is not None:
                ql_summary, fin_ok, fin_body = ql_outcome
                result["qualityLoop"] = ql_summary
                result["artifacts"]["qualityLoop"] = artifact(root, directory / "quality-loop.json")
                if ql_summary.get("runReport"):
                    result["generation"]["runReport"] = ql_summary["runReport"]
                result["generation"]["status"] = ql_summary.get("status") or result["generation"].get("status")
                if not fin_ok or ql_summary.get("status") == "failed" or not fin_body.get("html"):
                    result["render"] = {
                        "status": "not_run",
                        "failureReason": ql_summary.get("stopReason") or "quality loop finalized with no eligible candidate",
                    }
                    return result
                final_html = fin_body["html"]

        (directory / "source.html").write_text(final_html, encoding="utf-8")
        write_json(directory / "motion-spec.json", metadata.get("spec"))
        result["artifacts"].update({
            key: artifact(root, directory / name) for key, name in (
                ("response", "response.json"), ("html", "source.html"), ("spec", "motion-spec.json"))
        })
        result["render"] = render(context, origin, root, directory, final_html, metadata)
    else:
        result["render"] = {
            "status": "not_run",
            "failureReason": http_record.get("failureReason") or "generation produced no renderable HTML",
        }
    return result


def run(args, suite, root):
    commit = suite["baselineCommit"]
    report_path = root / "report.json"
    if args.resume and report_path.exists():
        report = read_json(report_path)
        report["resumedAtUtc"] = datetime.now(timezone.utc).isoformat()
    else:
        report = {"schemaVersion": "1.0", "commit": commit, "track": args.track,
                  "checkoutCommit": command("git", "rev-parse", "HEAD").decode().strip(),
                  "startedAtUtc": datetime.now(timezone.utc).isoformat(), "samples": [],
                  "renderInput": "archived_inline_runtime" if args.archive_screenshot else "original_html",
                  "frameCapture": "chromium_screenshot" if args.archive_screenshot else "motion_exporter"}
    if args.track == "archive":
        manifest, report["sourceArchive"] = archive(commit, root)
    write_json(report_path, report)

    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(headless=True, chromium_sandbox=True)
        context = browser.new_context(base_url=args.origin, service_workers="block",
                                      viewport={"width": 960, "height": 540})
        with context:
            api = context.request
            capabilities = api.get("/api/v1/motion/capabilities")
            if not capabilities.ok or not capabilities.json().get("ffmpegAvailable"):
                raise ValueError("Canvloom MP4 export unavailable")
            report["environment"] = {
                "python": sys.version.split()[0], "playwright": version("playwright"),
                "chromium": browser.version, "platform": sys.platform,
                "ffmpeg": command("ffmpeg", "-version").decode().splitlines()[0],
                "profile": "540p24", "capabilities": capabilities.json(),
                "canvloomVersion": api.get("/api/v1/health").json()["version"],
            }
            runtime_matches = {}
            for name in RUNTIME_FILES:
                response = api.get("/motion/" + name)
                matches = response.ok and response.body().replace(b"\r\n", b"\n") == git_blob(
                    commit, PUBLIC + name
                )
                runtime_matches[name] = matches
                if not matches and not args.allow_runtime_drift:
                    raise ValueError(f"served runtime differs from baseline: {name}")
            report["environment"] = {**report.get("environment", {}),
                                     "baselineRuntimeMatch": runtime_matches}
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
                report["authorizedCostCeilingUsd"] = args.approved_budget_usd
                providers = api.get("/api/v1/providers").json()["providers"]
                if not any(p["id"] == args.provider and p["enabled"] and any(
                    ch["id"] == args.channel and ch["enabled"] and ch["protocolType"] in (
                        "openai.chat", "openai.responses", "anthropic.messages", "gemini.generate"
                    ) for ch in p["channels"]) for p in providers):
                    raise ValueError("specified enabled text provider and channel were not found")
                done_ids = {s["id"] for s in report.get("samples", [])}
                executed = 0
                for task in suite["tasks"]:
                    for attempt in range(1, task["initialSamples"] + 1):
                        sample_id = f"{task['id']}-{attempt:02d}"
                        if sample_id in done_ids:
                            continue
                        if args.max_samples is not None and executed >= args.max_samples:
                            break
                        directory = root / sample_id
                        directory.mkdir()
                        print(f"Generating {sample_id}", flush=True)
                        request = {"prompt": task["prompt"], "durationSec": task["durationSec"],
                                   "aspectRatio": suite["aspectRatio"], "language": suite["language"],
                                   "mode": suite["mode"], "stylePreset": task["stylePreset"],
                                   "routeMode": "manual", "providerId": args.provider,
                                   "channelId": args.channel, "model": suite["model"],
                                   "disableQualityLoop": bool(args.disable_quality_loop)}
                        sample = live_sample(context, args.origin, root, directory, request,
                                             enable_quality_loop=bool(args.quality_loop and not args.disable_quality_loop))
                        report["samples"].append({"id": sample_id, "taskId": task["id"], **sample})
                        executed += 1
                        write_json(report_path, report)
                    if args.max_samples is not None and executed >= args.max_samples:
                        break
            report["summary"] = {
                "attempts": len(report["samples"]),
                "movies": sum(s["render"]["status"] == "succeeded" for s in report["samples"]),
            }
            write_json(report_path, report)
        browser.close()
    print(report_path)
    return 0 if all(s["render"]["status"] == "succeeded" for s in report["samples"]) else 1


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("track", choices=["archive", "live"])
    parser.add_argument("--out", required=True, type=Path)
    parser.add_argument("--origin", default="http://127.0.0.1:5173")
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
    parser.add_argument("--resume", action="store_true",
                        help="resume an existing live output directory, skipping already recorded samples")
    parser.add_argument("--quality-loop", action="store_true",
                        help="enable Q2 QualityLoop (capture -> critique -> repair -> re-verify -> finalize)")
    parser.add_argument("--disable-quality-loop", action="store_true",
                        help="explicitly disable Q2 QualityLoop for ablation comparisons")
    args = parser.parse_args()
    origin = urlsplit(args.origin)
    if origin.hostname not in ("127.0.0.1", "localhost", "::1") or origin.scheme != "http" or (
        origin.path or origin.query or origin.fragment or origin.username
    ):
        parser.error("--origin must be a loopback Vite origin")
    if args.track == "live" and not (args.provider and args.channel and
                                    0 < (args.approved_budget_usd or 0) < float("inf")):
        parser.error("live requires --provider, --channel and a positive provider-side budget cap")
    suite = read_json(SUITE)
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
