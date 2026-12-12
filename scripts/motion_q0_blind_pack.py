#!/usr/bin/env python3
"""Create an anonymous playback packet and keep its identity key separately."""

import argparse
import csv
import hashlib
import html
import json
import random
import shutil
from pathlib import Path

SUITE = Path(__file__).resolve().parents[1] / "docs/benchmarks/motion_q0.json"


def make_packet(report_path, output, seed):
    report = json.loads(report_path.read_text(encoding="utf-8"))
    suite = json.loads(SUITE.read_text(encoding="utf-8"))
    tasks = {item["id"]: item for item in suite["tasks"]}
    samples = list(report["samples"])
    if not samples:
        raise ValueError("report contains no attempted samples")
    random.Random(seed).shuffle(samples)
    output.mkdir(parents=True, exist_ok=False)
    reviewer = output / "reviewer"
    reviewer.mkdir()
    entries = []
    key = {}
    for index, sample in enumerate(samples, 1):
        anonymous = f"clip-{index:02d}"
        task_id = sample.get("taskId", sample["id"])
        render = sample["render"]
        video = render.get("video")
        media = "<p>生成或导出失败，无可播放成片。请记录技术失败。</p>"
        if render["status"] == "succeeded" and video:
            source = report_path.parent / video["path"]
            if hashlib.sha256(source.read_bytes()).hexdigest() != video["sha256"]:
                raise ValueError(f"video hash mismatch for {sample['id']}")
            name = anonymous + ".mp4"
            shutil.copyfile(source, reviewer / name)
            media = f'<video controls preload="metadata" src="{name}"></video>'
        prompt = html.escape(tasks[task_id]["prompt"])
        entries.append(f"<section><h2>{anonymous} · {task_id}</h2><p>{prompt}</p>{media}</section>")
        key[anonymous] = {"sampleId": sample["id"], "taskId": task_id,
                          "status": render["status"], "report": report_path.name}
    page = """<!doctype html><html lang="zh-CN"><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Motion 成片盲评</title>
<style>
body{margin:2rem auto;max-width:62rem;padding:0 1rem;font:16px system-ui,sans-serif}
section{margin:2rem 0}video{display:block;width:100%;max-width:960px;background:#181818}
</style><h1>Motion 成片盲评</h1>
<p>按页面顺序以正常速度完整观看。使用 <a href="scores.csv">评分表</a> 并提交给主持人。
1 分为明显不合格，2 分为需重做，3 分为可用，4 分为专业，5 分为精品。
逐条记录具体画面和时间点。同一题有多个样本时，记录偏好作品编号或平局及理由。
无片样本保留，艺术项留空。旁边的题目为固定评测提示词。</p>
"""
    (reviewer / "index.html").write_text(page + "\n".join(entries), encoding="utf-8")
    with (reviewer / "scores.csv").open("w", encoding="utf-8-sig", newline="") as handle:
        writer = csv.writer(handle)
        writer.writerow(["reviewer_id", "clip_id", "task_id", "intent_1_5", "design_1_5",
                         "motion_1_5", "rhythm_1_5", "craft_1_5", "creativity_1_5",
                         "overall_1_5", "usable", "technical_pass", "evidence_with_time",
                         "compared_clip_id", "preferred_clip_id_or_tie", "preference_reason"])
        writer.writerows(["", clip, item["taskId"]] for clip, item in key.items())
    (output / "coordinator-key.json").write_text(
        json.dumps({"seed": seed, "clips": key}, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("report", type=Path)
    parser.add_argument("out", type=Path)
    parser.add_argument("--seed", type=int, required=True)
    args = parser.parse_args()
    make_packet(args.report, args.out, args.seed)
