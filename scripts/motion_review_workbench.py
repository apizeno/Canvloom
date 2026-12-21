#!/usr/bin/env python3
"""Canvloom Motion Agent 2.5 — Reusable Local Interactive Human Review & Blind Scoring Workbench.

Tracked, non-sensitive launcher for local side-by-side video/styleframe review and structured JSON scoring.
Reads local gitignored media under `data/motion-quality/` (never commits private videos or raw user data)
and persists new review batches to separate JSON files without ever overwriting historical frozen scores.

Usage:
    python scripts/motion_review_workbench.py --port 8765
"""

import argparse
import hashlib
import http.server
import json
import mimetypes
import os
import socketserver
import tempfile
import threading
from pathlib import Path
from urllib.parse import urlparse

REPO_ROOT = Path(__file__).resolve().parent.parent


def sha256_or_missing(fp: Path) -> str | None:
    if not fp.exists() or not fp.is_file():
        return None
    h = hashlib.sha256()
    with fp.open("rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def build_media_map(root: Path) -> dict[str, Path]:
    m45a = root / "q7-m45a-offline-defect-evidence"
    m45c1 = root / "q7-m45c1-prod-6s-evidence"
    m45c2 = root / "q7-m45c2-glb-6s-evidence"
    m45c2_real = root / "q7-m45c2-real-blender-6s-evidence"
    return {
        "alpha.mp4": root / "q7-live-smoke-20261219" / "blind-review" / "Clip_Alpha.mp4",
        "beta.mp4": root / "q7-live-smoke-20261219" / "blind-review" / "Clip_Beta.mp4",
        "s04.mp4": root / "q7-live-smoke-20261219" / "S04" / "export.mp4",
        "s03_styleframe.png": root / "q7-s03-reuse-smoke-s03-reuse-verify-02" / "S03" / "assets" / "0_ast_f5b2b56d-3698-4559-bc2b-fa368884227f_reference_only.png",
        "s03.mp4": root / "q7-s03-reuse-smoke-s03-reuse-verify-02" / "S03" / "export.mp4",
        "m4_before.mp4": root / "q7-real-s02-offline-m4-evidence" / "before_original" / "original.mp4",
        "m4_after.mp4": root / "q7-real-s02-offline-m4-evidence" / "m4_cycle" / "patched_render" / "patched.mp4",
        "m4_undo.mp4": root / "q7-real-s02-offline-m4-evidence" / "m4_cycle" / "undo_render" / "undo_restored.mp4",
        "m45a_s03_before.mp4": m45a / "s03_before.mp4",
        "m45a_s03_after.mp4": m45a / "s03_after.mp4",
        "m45a_s03_before_kf.png": m45a / "s03_before_5.0s.png",
        "m45c1_orig.mp4": m45c1 / "m45c1_prod_6s_original.mp4",
        "m45c1_patched.mp4": m45c1 / "m45c1_prod_6s_patched.mp4",
        "m45c1_undo.mp4": m45c1 / "m45c1_prod_6s_undo.mp4",
        "m45c2_orig.mp4": m45c2 / "m45c2_glb_6s_original.mp4",
        "m45c2_patched.mp4": m45c2 / "m45c2_glb_6s_patched.mp4",
        "m45c2_undo.mp4": m45c2 / "m45c2_glb_6s_undo.mp4",
        "m45c2_real_orig.mp4": m45c2_real / "m45c2_real_blender_6s_original.mp4",
        "m45c2_real_patched.mp4": m45c2_real / "m45c2_real_blender_6s_patched.mp4",
        "m45c2_real_undo.mp4": m45c2_real / "m45c2_real_blender_6s_undo.mp4",
        "m45a_s03_after_kf.png": m45a / "s03_after_5.0s.png",
        "m45a_s04_before.mp4": m45a / "s04_before.mp4",
        "m45a_s04_after.mp4": m45a / "s04_after.mp4",
        "m45a_s04_before_kf.png": m45a / "s04_before_1.85s.png",
        "m45a_s04_after_kf.png": m45a / "s04_after_1.85s.png",
    }


HTML = r"""<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>Canvloom Motion Agent 2.5 · 人工审片与评分工作台</title>
<style>
  :root {
    --bg: #0f1117; --panel: #171b24; --panel-2: #1e2430;
    --border: #2a3142; --text: #e8ecf4; --muted: #98a2b3;
    --accent: #4f8cff; --accent-2: #22c55e;
  }
  * { box-sizing: border-box; }
  body { margin: 0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif; background: var(--bg); color: var(--text); line-height: 1.5; }
  header { position: sticky; top: 0; z-index: 20; display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; padding: 14px 24px; background: rgba(15, 17, 23, 0.92); backdrop-filter: blur(10px); border-bottom: 1px solid var(--border); }
  .brand h1 { margin: 0; font-size: 16px; font-weight: 650; }
  .brand span { font-size: 12px; color: var(--muted); }
  .tabs, .actions { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; }
  .tab, .btn { padding: 7px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--panel-2); color: var(--text); cursor: pointer; font-size: 13px; font-weight: 500; }
  .tab { background: var(--panel); color: var(--muted); }
  .tab.active { background: var(--accent); color: #fff; border-color: var(--accent); }
  .btn:hover { border-color: var(--accent); }
  .btn.primary { background: var(--accent-2); border-color: var(--accent-2); color: #08120b; font-weight: 650; }
  .status-pill { font-size: 12px; color: var(--accent-2); }
  main { max-width: 1480px; margin: 0 auto; padding: 20px 24px 48px; }
  .section { display: none; }
  .section.active { display: block; }
  .toolbar { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px; padding: 12px 16px; margin-bottom: 14px; border-radius: 12px; background: var(--panel); border: 1px solid var(--border); }
  .toolbar-left { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
  .grid-2 { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
  .grid-3 { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 14px; }
  @media (max-width: 980px) { .grid-2, .grid-3 { grid-template-columns: 1fr; } }
  .card { background: var(--panel); border: 1px solid var(--border); border-radius: 12px; overflow: hidden; }
  .card-head { display: flex; align-items: center; justify-content: space-between; padding: 10px 14px; background: var(--panel-2); border-bottom: 1px solid var(--border); font-size: 13px; font-weight: 600; }
  .badge { font-size: 11px; padding: 2px 8px; border-radius: 999px; background: rgba(79, 140, 255, 0.16); color: #93b8ff; border: 1px solid rgba(79, 140, 255, 0.35); }
  .media-wrap { background: #000; aspect-ratio: 16 / 9; display: flex; align-items: center; justify-content: center; }
  .media-wrap video, .media-wrap img { width: 100%; height: 100%; object-fit: contain; display: block; }
  .score-box { margin-top: 16px; padding: 18px 20px; border-radius: 12px; background: var(--panel); border: 1px solid var(--border); }
  .score-box h3 { margin: 0 0 12px; font-size: 15px; }
  .score-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(260px, 1fr)); gap: 14px; }
  .metric { padding: 12px 14px; border-radius: 10px; background: var(--panel-2); border: 1px solid var(--border); }
  .metric label { display: flex; justify-content: space-between; font-size: 13px; margin-bottom: 8px; }
  .stars { display: flex; gap: 6px; }
  .star-btn { flex: 1; padding: 6px 0; border-radius: 6px; border: 1px solid var(--border); background: var(--panel); color: var(--muted); cursor: pointer; font-size: 13px; font-weight: 600; }
  .star-btn.selected { background: var(--accent); color: #fff; border-color: var(--accent); }
  textarea { width: 100%; min-height: 76px; margin-top: 10px; padding: 10px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--bg); color: var(--text); font-family: inherit; font-size: 13px; }
  input[type="range"] { width: 200px; accent-color: var(--accent); }
</style>
</head>
<body>
<header>
  <div class="brand">
    <h1>Canvloom Motion Agent 2.5 · 可复用本地审片与评分工作台</h1>
    <span>零付费本地预览 · 独立保存当前批次评分（绝不覆盖历史冻结评分 JSON）</span>
  </div>
  <div class="tabs">
    <button class="tab" onclick="switchTab('ab', this)">1. S01/S02 历史盲评只读</button>
    <button class="tab" onclick="switchTab('s03', this)">2. S03 样稿 vs 成片</button>
    <button class="tab" onclick="switchTab('m4', this)">3. M4 替换撤销 & S04</button>
    <button class="tab" onclick="switchTab('m45a', this)">4. M4.5-A S03/S04 离线修正对照</button>
    <button class="tab" onclick="switchTab('m45c1', this)">5. M4.5-C1 真三维拆解 (Three.js)</button>
    <button class="tab active" onclick="switchTab('m45c2', this)">6. M4.5-C2 真实 Blender GLB 对比</button>
  </div>
  <div class="actions">
    <span class="status-pill" id="saveStatus"></span>
    <button class="btn" onclick="copyMarkdown()">复制评分汇总</button>
    <button class="btn" onclick="exportScoresJson()">导出评分 JSON</button>
    <button class="btn primary" onclick="saveScores()">保存评分</button>
  </div>
</header>

<main>
  <section id="tab-ab" class="section">
    <div class="toolbar">
      <div class="toolbar-left">
        <button class="btn" onclick="syncPlay(['v-alpha','v-beta'])">▶ 同步播放</button>
        <button class="btn" onclick="syncPause(['v-alpha','v-beta'])">⏸ 暂停</button>
        <button class="btn" onclick="syncReset(['v-alpha','v-beta'])">⏮ 回到 0.0s</button>
        <span style="font-size:12px;color:var(--muted)">历史冻结盲评对照（只读参考，不覆写 q7-human-review-scores.json）</span>
      </div>
    </div>
    <div class="grid-2">
      <div class="card"><div class="card-head"><span>Clip Alpha（匿名 A）</span><span class="badge">960×540 · 24fps</span></div><div class="media-wrap"><video id="v-alpha" src="/media/alpha.mp4" controls loop playsinline></video></div></div>
      <div class="card"><div class="card-head"><span>Clip Beta（匿名 B）</span><span class="badge">960×540 · 24fps</span></div><div class="media-wrap"><video id="v-beta" src="/media/beta.mp4" controls loop playsinline></video></div></div>
    </div>
  </section>

  <section id="tab-s03" class="section">
    <div class="grid-2">
      <div class="card"><div class="card-head"><span>原始视觉样稿（reference_only）</span><span class="badge">1672×941</span></div><div class="media-wrap"><img src="/media/s03_styleframe.png" alt="S03 Styleframe" /></div></div>
      <div class="card"><div class="card-head"><span>S03 成片（s03-reuse-verify-02）</span><span class="badge">960×540 · 24fps</span></div><div class="media-wrap"><video id="v-s03" src="/media/s03.mp4" controls loop playsinline></video></div></div>
    </div>
  </section>

  <section id="tab-m4" class="section">
    <div class="toolbar">
      <div class="toolbar-left">
        <button class="btn" onclick="syncPlay(['v-m4-before','v-m4-after','v-m4-undo'])">▶ 三路同步播放</button>
        <button class="btn" onclick="syncPause(['v-m4-before','v-m4-after','v-m4-undo'])">⏸ 暂停</button>
        <button class="btn" onclick="syncReset(['v-m4-before','v-m4-after','v-m4-undo'])">⏮ 回到 0.0s</button>
      </div>
    </div>
    <div class="grid-3">
      <div class="card"><div class="card-head"><span>1. 编辑前原片（S02）</span><span class="badge">original.mp4</span></div><div class="media-wrap"><video id="v-m4-before" src="/media/m4_before.mp4" controls loop playsinline></video></div></div>
      <div class="card"><div class="card-head"><span>2. 替换素材 + 构图调整后</span><span class="badge">patched.mp4</span></div><div class="media-wrap"><video id="v-m4-after" src="/media/m4_after.mp4" controls loop playsinline></video></div></div>
      <div class="card"><div class="card-head"><span>3. Undo 撤销恢复后</span><span class="badge">SHA-256 = 原片</span></div><div class="media-wrap"><video id="v-m4-undo" src="/media/m4_undo.mp4" controls loop playsinline></video></div></div>
    </div>
  </section>

  <section id="tab-m45a" class="section">
    <div class="toolbar">
      <div class="toolbar-left">
        <button class="btn" onclick="syncPlay(['v-m45a-s03-b','v-m45a-s03-a'])">▶ S03 同步播放</button>
        <button class="btn" onclick="syncPause(['v-m45a-s03-b','v-m45a-s03-a'])">⏸ 暂停</button>
        <button class="btn" onclick="syncSeek(['v-m45a-s03-b','v-m45a-s03-a'], 5.0)">🎯 定位 5.0s</button>
        <button class="btn" onclick="syncPlay(['v-m45a-s04-b','v-m45a-s04-a'])">▶ S04 同步播放</button>
        <button class="btn" onclick="syncSeek(['v-m45a-s04-b','v-m45a-s04-a'], 1.85)">🎯 定位 1.85s</button>
      </div>
    </div>
    <div class="grid-2">
      <div class="card"><div class="card-head"><span>S03 修正前（5.1s 槽位越界）</span><span class="badge">s03_before.mp4</span></div><div class="media-wrap"><video id="v-m45a-s03-b" src="/media/m45a_s03_before.mp4" controls loop playsinline></video></div></div>
      <div class="card"><div class="card-head"><span>S03 修正后（5.1s 居中落入槽位）</span><span class="badge">s03_after.mp4</span></div><div class="media-wrap"><video id="v-m45a-s03-a" src="/media/m45a_s03_after.mp4" controls loop playsinline></video></div></div>
    </div>
    <div class="grid-2" style="margin-top:14px">
      <div class="card"><div class="card-head"><span>S04 修正前（1.80s 柱底偏离 52.75px）</span><span class="badge">s04_before.mp4</span></div><div class="media-wrap"><video id="v-m45a-s04-b" src="/media/m45a_s04_before.mp4" controls loop playsinline></video></div></div>
      <div class="card"><div class="card-head"><span>S04 修正后（Q5 barChartGrow · 0.0px 漂移）</span><span class="badge">s04_after.mp4</span></div><div class="media-wrap"><video id="v-m45a-s04-a" src="/media/m45a_s04_after.mp4" controls loop playsinline></video></div></div>
    </div>
    <div class="score-box">
      <h3>M4.5-A S03 / S04 离线缺陷修正人工核验（1～5 分）</h3>
      <div class="score-grid">
        <div class="metric"><label><span>S03 旋转锚点与槽位边界修正</span><strong id="val-m45a_s03_fix">-</strong></label><div class="stars" data-key="m45a_s03_fix"></div></div>
        <div class="metric"><label><span>S04 基准线生长动效修正</span><strong id="val-m45a_s04_fix">-</strong></label><div class="stars" data-key="m45a_s04_fix"></div></div>
      </div>
      <textarea id="note-m45a" placeholder="填写 M4.5-A S03/S04 离线缺陷修正核验评语..." oninput="state.notes.m45a=this.value"></textarea>
    </div>
  </section>

  <section id="tab-m45c1" class="section">
    <div class="toolbar">
      <div class="toolbar-left">
        <button class="btn" onclick="syncPlay(['v-c1-orig','v-c1-patched','v-c1-undo'])">▶ 三路同步播放</button>
        <button class="btn" onclick="syncPause(['v-c1-orig','v-c1-patched','v-c1-undo'])">⏸ 暂停</button>
        <button class="btn" onclick="syncReset(['v-c1-orig','v-c1-patched','v-c1-undo'])">⏮ 回到 0.0s</button>
        <button class="btn" onclick="syncSeek(['v-c1-orig','v-c1-patched','v-c1-undo'], 2.2)">🎯 定位爆炸峰值 (2.2s)</button>
        <span style="font-size:12px;color:var(--muted)">M4.5-C1 正式生产前端链路导出（6.0s · 144 帧 · 960×540 · 24fps · Three.js 0.187.0 + motionExporter.ts）</span>
      </div>
    </div>
    <div class="grid-3">
      <div class="card"><div class="card-head"><span>1. 真三维原片（B01 光学/芯片/电池拆解）</span><span class="badge">960×540 · 24fps</span></div><div class="media-wrap"><video id="v-c1-orig" src="/media/m45c1_orig.mp4" controls loop playsinline></video></div></div>
      <div class="card"><div class="card-head"><span>2. 零调用 3D 部件编辑后（set_three_part）</span><span class="badge">SoC 变色 + 爆炸偏移</span></div><div class="media-wrap"><video id="v-c1-patched" src="/media/m45c1_patched.mp4" controls loop playsinline></video></div></div>
      <div class="card"><div class="card-head"><span>3. Undo 撤销恢复后</span><span class="badge">SHA-256 = 原片</span></div><div class="media-wrap"><video id="v-c1-undo" src="/media/m45c1_undo.mp4" controls loop playsinline></video></div></div>
    </div>
    <div class="score-box">
      <h3>M4.5-C1 真三维垂直切片人工核验（1～5 分，独立记录，不覆盖历史评分）</h3>
      <div class="score-grid">
        <div class="metric"><label><span>真三维质感与爆炸拆解运动</span><strong id="val-m45c1_3d_motion">-</strong></label><div class="stars" data-key="m45c1_3d_motion"></div></div>
        <div class="metric"><label><span>3D→2D HUD 标注协同</span><strong id="val-m45c1_hud_sync">-</strong></label><div class="stars" data-key="m45c1_hud_sync"></div></div>
        <div class="metric"><label><span>零调用 3D 部件编辑与 Undo 一致性</span><strong id="val-m45c1_patch_undo">-</strong></label><div class="stars" data-key="m45c1_patch_undo"></div></div>
      </div>
      <textarea id="note-m45c1" placeholder="填写 M4.5-C1 真三维切片核验评语..." oninput="state.notes.m45c1=this.value"></textarea>
    </div>
  </section>

  <section id="tab-m45c2" class="section active">
    <div class="toolbar">
      <div class="toolbar-left">
        <button class="btn" onclick="syncPlay(['v-c2-real-orig','v-c2-real-patch','v-c2-real-undo'])">▶ 真实 Blender 三路同步播放</button>
        <button class="btn" onclick="syncPause(['v-c2-real-orig','v-c2-real-patch','v-c2-real-undo'])">⏸ 暂停</button>
        <button class="btn" onclick="syncReset(['v-c2-real-orig','v-c2-real-patch','v-c2-real-undo'])">⏮ 回到 0.0s</button>
        <input type="range" min="0" max="6" step="0.1" value="0" oninput="syncSeek(['v-c2-real-orig','v-c2-real-patch','v-c2-real-undo'], this.value)" />
        <span style="font-size:12px;color:var(--muted)">真实 Blender 4.2.23 LTS CLI → 受治理 GLB → 官方服务端 AssetManifest → Three.js GLTFLoader 6.0s / 144 帧导出（0 付费调用）</span>
      </div>
    </div>
    <div class="grid-3">
      <div class="card"><div class="card-head"><span>1. 真实 Blender 原片（4 独立节点）</span><span class="badge">Blender 4.2.23 LTS</span></div><div class="media-wrap"><video id="v-c2-real-orig" src="/media/m45c2_real_orig.mp4" controls loop playsinline></video></div></div>
      <div class="card"><div class="card-head"><span>2. set_three_part 编辑后</span><span class="badge">SoC 变色+放大</span></div><div class="media-wrap"><video id="v-c2-real-patch" src="/media/m45c2_real_patched.mp4" controls loop playsinline></video></div></div>
      <div class="card"><div class="card-head"><span>3. Undo 撤销恢复后</span><span class="badge">SHA-256 = 原片</span></div><div class="media-wrap"><video id="v-c2-real-undo" src="/media/m45c2_real_undo.mp4" controls loop playsinline></video></div></div>
    </div>
    <div class="toolbar" style="margin-top:16px">
      <div class="toolbar-left">
        <button class="btn" onclick="syncPlay(['v-c1-cmp','v-c2-cmp','v-c2-fix-cmp'])">▶ C1 程序化 vs C2 真实 Blender vs 历史夹具 同步对照</button>
        <button class="btn" onclick="syncPause(['v-c1-cmp','v-c2-cmp','v-c2-fix-cmp'])">⏸ 暂停</button>
        <button class="btn" onclick="syncReset(['v-c1-cmp','v-c2-cmp','v-c2-fix-cmp'])">⏮ 回到 0.0s</button>
      </div>
    </div>
    <div class="grid-3">
      <div class="card"><div class="card-head"><span>C1 Three.js 程序化三维</span><span class="badge">C1 对照</span></div><div class="media-wrap"><video id="v-c1-cmp" src="/media/m45c1_orig.mp4" controls loop playsinline></video></div></div>
      <div class="card"><div class="card-head"><span>C2 真实 Blender 4.2.23 GLB</span><span class="badge">真实 Blender</span></div><div class="media-wrap"><video id="v-c2-cmp" src="/media/m45c2_real_orig.mp4" controls loop playsinline></video></div></div>
      <div class="card"><div class="card-head"><span>历史 GLB 夹具产物（非 Blender）</span><span class="badge">历史夹具参考</span></div><div class="media-wrap"><video id="v-c2-fix-cmp" src="/media/m45c2_orig.mp4" controls loop playsinline></video></div></div>
    </div>
    <div class="score-box">
      <h3>M4.5-C2 真实 Blender GLB 三维垂直切片人工核验（1～5 分，独立记录，不覆盖历史评分）</h3>
      <div class="score-grid">
        <div class="metric"><label><span>真实 Blender GLB 质感与爆炸拆解</span><strong id="val-m45c2_glb_motion">-</strong></label><div class="stars" data-key="m45c2_glb_motion"></div></div>
        <div class="metric"><label><span>GLB 节点绑定与 HUD 标注协同</span><strong id="val-m45c2_hud_sync">-</strong></label><div class="stars" data-key="m45c2_hud_sync"></div></div>
        <div class="metric"><label><span>零调用 3D 编辑与 Undo 比特一致性</span><strong id="val-m45c2_patch_undo">-</strong></label><div class="stars" data-key="m45c2_patch_undo"></div></div>
      </div>
      <textarea id="note-m45c2" placeholder="填写 M4.5-C2 真实 Blender GLB 切片核验评语..." oninput="state.notes.m45c2=this.value"></textarea>
    </div>
  </section>
</main>

<script>
const state = { scores: {}, notes: { m45a: "", m45c1: "", m45c2: "" }, artifactMeta: {} };

function switchTab(id, btn) {
  document.querySelectorAll('.section').forEach(s => s.classList.remove('active'));
  document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
  document.getElementById('tab-' + id).classList.add('active');
  btn.classList.add('active');
}
function syncPlay(ids) {
  const vids = ids.map(id => document.getElementById(id)).filter(Boolean);
  if (vids.length === 0) return;
  const anchorTime = Number(vids[0].currentTime || 0);
  vids.forEach(v => { v.currentTime = anchorTime; });
  Promise.all(vids.map(v => v.play().catch(() => {})));
}
function syncPause(ids) { ids.forEach(id => { const v = document.getElementById(id); if (v) v.pause(); }); }
function syncReset(ids) { ids.forEach(id => { const v = document.getElementById(id); if (v) { v.pause(); v.currentTime = 0; } }); }
function syncSeek(ids, t) { ids.forEach(id => { const v = document.getElementById(id); if (v) v.currentTime = Number(t); }); }

function buildStructuredPayload() {
  return {
    schemaVersion: "1.1",
    batchId: "q7-m45a-offline-defect-review",
    samples: [
      {
        anonymousId: "m45a_s03_pair",
        dimensions: { fixQuality: state.scores.m45a_s03_fix || null },
        artifacts: {
          before: { file: "s03_before.mp4", sha256: state.artifactMeta["m45a_s03_before.mp4"] || null },
          after: { file: "s03_after.mp4", sha256: state.artifactMeta["m45a_s03_after.mp4"] || null }
        }
      },
      {
        anonymousId: "m45a_s04_pair",
        dimensions: { fixQuality: state.scores.m45a_s04_fix || null },
        artifacts: {
          before: { file: "s04_before.mp4", sha256: state.artifactMeta["m45a_s04_before.mp4"] || null },
          after: { file: "s04_after.mp4", sha256: state.artifactMeta["m45a_s04_after.mp4"] || null }
        }
      }
    ],
    scores: {
      m45a_s03_fix: state.scores.m45a_s03_fix || null,
      m45a_s04_fix: state.scores.m45a_s04_fix || null,
      m45c1_3d_motion: state.scores.m45c1_3d_motion || null,
      m45c1_hud_sync: state.scores.m45c1_hud_sync || null,
      m45c1_patch_undo: state.scores.m45c1_patch_undo || null,
      m45c2_glb_motion: state.scores.m45c2_glb_motion || null,
      m45c2_hud_sync: state.scores.m45c2_hud_sync || null,
      m45c2_patch_undo: state.scores.m45c2_patch_undo || null
    },
    notes: { m45a: state.notes.m45a || "", m45c1: state.notes.m45c1 || "", m45c2: state.notes.m45c2 || "" },
    completed: Boolean(state.scores.m45c2_glb_motion && state.scores.m45c2_hud_sync && state.scores.m45c2_patch_undo),
    ratedAtUtc: new Date().toISOString()
  };
}

function renderControls() {
  document.querySelectorAll('.stars').forEach(el => {
    const key = el.dataset.key;
    el.innerHTML = '';
    for (let i = 1; i <= 5; i++) {
      const b = document.createElement('button');
      b.className = 'star-btn' + (state.scores[key] === i ? ' selected' : '');
      b.textContent = i;
      b.onclick = () => { state.scores[key] = i; renderControls(); saveScores(true); };
      el.appendChild(b);
    }
    const lbl = document.getElementById('val-' + key);
    if (lbl) lbl.textContent = state.scores[key] ? state.scores[key] + ' / 5' : '-';
  });
  document.getElementById('note-m45a').value = state.notes.m45a || '';
}

async function init() {
  try {
    const mRes = await fetch('/api/meta');
    if (mRes.ok) state.artifactMeta = await mRes.json();
    const sRes = await fetch('/api/m45a-scores');
    if (sRes.ok) {
      const d = await sRes.json();
      if (d && d.scores) Object.assign(state.scores, d.scores);
      if (d && d.notes) Object.assign(state.notes, d.notes);
    }
  } catch (e) {}
  renderControls();
}

async function saveScores(silent) {
  const res = await fetch('/api/m45a-scores', {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(buildStructuredPayload())
  });
  document.getElementById('saveStatus').textContent = res.ok
    ? (silent ? '已自动保存 ' + new Date().toLocaleTimeString() : '✅ 评分已保存（历史冻结评分未改动）')
    : '❌ 保存失败';
}

function exportScoresJson() {
  const blob = new Blob([JSON.stringify(buildStructuredPayload(), null, 2)], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url; a.download = 'q7-m45a-defect-review-scores.json'; a.click();
  URL.revokeObjectURL(url);
  document.getElementById('saveStatus').textContent = '⬇ 已导出评分 JSON';
}

function copyMarkdown() {
  const md = [
    "### M4.5-A & M4.5-C1 人工核验汇总",
    `- [M4.5-A] S03 旋转锚点与槽位边界修正：${state.scores.m45a_s03_fix || '-'}/5`,
    `- [M4.5-A] S04 基准线生长动效修正：${state.scores.m45a_s04_fix || '-'}/5`,
    `- [M4.5-C1] 真三维质感与爆炸拆解运动：${state.scores.m45c1_3d_motion || '-'}/5`,
    `- [M4.5-C1] 3D→2D HUD 标注协同：${state.scores.m45c1_hud_sync || '-'}/5`,
    `- [M4.5-C1] 零调用 3D 部件编辑与 Undo：${state.scores.m45c1_patch_undo || '-'}/5`,
    `- M4.5-A 评语：${state.notes.m45a || '无'}`,
    `- M4.5-C1 评语：${state.notes.m45c1 || '无'}`
  ].join("\n");
  navigator.clipboard.writeText(md).then(() => {
    document.getElementById('saveStatus').textContent = '📋 已复制评分汇总';
  });
}

init();
</script>
</body>
</html>
"""


def make_handler(root: Path):
    media_map = build_media_map(root)
    m45a_scores_file = root / "q7-m45a-defect-review-scores.json"
    write_lock = threading.Lock()

    def atomic_write_json(target: Path, obj: dict):
        target.parent.mkdir(parents=True, exist_ok=True)
        payload = json.dumps(obj, ensure_ascii=False, indent=2).encode("utf-8")
        with write_lock:
            fd, tmp_name = tempfile.mkstemp(prefix=".scores_", suffix=".tmp", dir=str(target.parent))
            try:
                with os.fdopen(fd, "wb") as f:
                    f.write(payload)
                    f.flush()
                    os.fsync(f.fileno())
                os.replace(tmp_name, target)
            except Exception:
                if os.path.exists(tmp_name):
                    os.remove(tmp_name)
                raise

    class ReviewHandler(http.server.BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            pass

        def do_GET(self):
            parsed = urlparse(self.path)
            if parsed.path in ("/", "/index.html"):
                data = HTML.encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "text/html; charset=utf-8")
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)
                return

            if parsed.path == "/api/meta":
                meta = {k: sha256_or_missing(v) for k, v in media_map.items() if k.startswith(("m45a_", "m45c1_"))}
                raw = json.dumps(meta).encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return

            if parsed.path == "/api/m45a-scores":
                raw = m45a_scores_file.read_bytes() if m45a_scores_file.exists() else b'{"scores":{},"notes":{}}'
                self.send_response(200)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return

            if parsed.path.startswith("/media/"):
                key = parsed.path[len("/media/"):]
                fp = media_map.get(key)
                if not fp or not fp.exists():
                    self.send_error(404)
                    return
                size = fp.stat().st_size
                ctype, _ = mimetypes.guess_type(str(fp))
                ctype = ctype or "application/octet-stream"
                rng = self.headers.get("Range")
                if rng and rng.startswith("bytes="):
                    spec = rng[6:].split(",")[0]
                    start_s, end_s = spec.split("-")
                    start = int(start_s) if start_s else 0
                    end = min(int(end_s) if end_s else size - 1, size - 1)
                    length = end - start + 1
                    self.send_response(206)
                    self.send_header("Content-Type", ctype)
                    self.send_header("Accept-Ranges", "bytes")
                    self.send_header("Content-Range", f"bytes {start}-{end}/{size}")
                    self.send_header("Content-Length", str(length))
                    self.end_headers()
                    with fp.open("rb") as f:
                        f.seek(start)
                        self.wfile.write(f.read(length))
                    return
                self.send_response(200)
                self.send_header("Content-Type", ctype)
                self.send_header("Accept-Ranges", "bytes")
                self.send_header("Content-Length", str(size))
                self.end_headers()
                with fp.open("rb") as f:
                    self.wfile.write(f.read())
                return
            self.send_error(404)

        def do_POST(self):
            parsed = urlparse(self.path)
            if parsed.path == "/api/m45a-scores":
                length = int(self.headers.get("Content-Length", "0"))
                body = self.rfile.read(length)
                try:
                    obj = json.loads(body.decode("utf-8"))
                    atomic_write_json(m45a_scores_file, obj)
                    resp = b'{"ok":true}'
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(resp)))
                    self.end_headers()
                    self.wfile.write(resp)
                except Exception as e:
                    self.send_error(400, str(e))
                return
            self.send_error(404)

    return ReviewHandler


class ThreadingHTTPServer(socketserver.ThreadingMixIn, http.server.HTTPServer):
    daemon_threads = True


def main():
    parser = argparse.ArgumentParser(description="Canvloom Motion Local Interactive Review Workbench")
    parser.add_argument("--port", type=int, default=8765)
    parser.add_argument("--data-dir", type=Path, default=REPO_ROOT / "data" / "motion-quality")
    args = parser.parse_args()
    srv = ThreadingHTTPServer(("127.0.0.1", args.port), make_handler(args.data_dir))
    print(f"Canvloom Motion Review Workbench listening on http://127.0.0.1:{args.port}/ (data={args.data_dir})", flush=True)
    srv.serve_forever()


if __name__ == "__main__":
    main()
