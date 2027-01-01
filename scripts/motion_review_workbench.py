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


def build_media_map(root: Path, m7_batch_id: str = "q7-m7-live-20261221", t4_batch_id: str = "q8-t4-live-pending", t5_bday_batch_id: str = "q8-t5-dual-remake-20261229", t6a_batch_id: str = "q8-t6a-newyear-storyboards-20261229", t6b0_batch_id: str = "q8-t6b0-climax-prototypes-20261229", t7_batch_id: str = "q8-t7-v31-reference-rebuild-20261229", t8b_s4_batch_id: str = "t8b-stage4-production-integration") -> dict[str, Path]:
    m45a = root / "q7-m45a-offline-defect-evidence"
    m45c1 = root / "q7-m45c1-prod-6s-evidence"
    m45c2 = root / "q7-m45c2-glb-6s-evidence"
    m45c2_real = root / "q7-m45c2-real-blender-6s-evidence"
    m7_blind = root / m7_batch_id / "blind-review"
    m7_live = root / m7_batch_id
    m7_rec = root / "q7-m7-render-recovery"
    t4_blind = root / t4_batch_id / "blind-review"
    t5_blind = root / t5_bday_batch_id / "blind-review"
    t6a_dir = root / t6a_batch_id
    t6b0_blind = root / t6b0_batch_id / "blind-review"
    t7_dir = root / t7_batch_id
    t8b_s4_dir = root / t8b_s4_batch_id
    t8b_s4_blind = t8b_s4_dir / "blind-review"
    t8b_s4_fixes = t8b_s4_dir / "fix-comparisons"
    m = {
        "m7_a_1.mp4": m7_blind / "M7_A_1.mp4",
        "m7_a_2.mp4": m7_blind / "M7_A_2.mp4",
        "m7_b_1.mp4": m7_blind / "M7_B_1.mp4",
        "m7_b_2.mp4": m7_blind / "M7_B_2.mp4",
        "m7_c_1.mp4": m7_blind / "M7_C_1.mp4",
        "m7_c_2.mp4": m7_blind / "M7_C_2.mp4",
        "m7_c_3.mp4": m7_blind / "M7_C_3.mp4",
        "rec_orig_A1.mp4": m7_live / "A1" / "export.mp4",
        "rec_new_A1.mp4": m7_rec / "A1" / "recovered.mp4",
        "rec_orig_A2.mp4": m7_live / "A2" / "export.mp4",
        "rec_new_A2.mp4": m7_rec / "A2" / "recovered.mp4",
        "rec_orig_B1.mp4": m7_live / "B1" / "export.mp4",
        "rec_new_B1.mp4": m7_rec / "B1" / "recovered.mp4",
        "rec_orig_B2.mp4": m7_live / "B2" / "export.mp4",
        "rec_new_B2.mp4": m7_rec / "B2" / "recovered.mp4",
        "rec_orig_C1.mp4": m7_live / "C1" / "export.mp4",
        "rec_new_C1.mp4": m7_rec / "C1" / "recovered.mp4",
        "rec_orig_C2.mp4": m7_live / "C2" / "export.mp4",
        "rec_new_C2.mp4": m7_rec / "C2" / "recovered.mp4",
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
    for i in range(1, 9):
        m[f"t4_c0{i}.mp4"] = t4_blind / f"T4-C0{i}.mp4"
    for i in range(1, 5):
        m[f"t5_b0{i}.mp4"] = t5_blind / f"T5-B0{i}.mp4"
        m[f"t5_n0{i}.mp4"] = t5_blind / f"T5-N0{i}.mp4"
    for concept in ("A", "B", "C"):
        m[f"t6a_overview_{concept}.png"] = t6a_dir / f"overview_{concept}.png"
        for i in range(1, 7):
            m[f"t6a_{concept}_0{i}.png"] = t6a_dir / "storyboards" / f"{concept}-0{i}.png"
    for i in range(1, 4):
        m[f"t6b0_p0{i}.mp4"] = t6b0_blind / f"T6B0-P0{i}.mp4"
    m["t7_16_9.mp4"] = (t7_dir / "t7_v31_newyear_16_9_default_1080p.mp4") if (t7_dir / "t7_v31_newyear_16_9_default_1080p.mp4").exists() else (t7_dir / "t7_newyear_16_9_default_1080p.mp4")
    m["t7_9_16.mp4"] = (t7_dir / "t7_v31_newyear_9_16_portrait.mp4") if (t7_dir / "t7_v31_newyear_9_16_portrait.mp4").exists() else (t7_dir / "t7_newyear_9_16_portrait.mp4")
    m["t8b_s4_l01.mp4"] = (t8b_s4_blind / "T8B4-L01.mp4") if (t8b_s4_blind / "T8B4-L01.mp4").exists() else (t8b_s4_dir / "solis_a1_16x9_prod_1080p30.mp4")
    m["t8b_s4_l02.mp4"] = (t8b_s4_blind / "T8B4-L02.mp4") if (t8b_s4_blind / "T8B4-L02.mp4").exists() else (t8b_s4_dir / "krono_m1_16x9_prod_1080p30.mp4")
    m["t8b_s4_p01.mp4"] = (t8b_s4_blind / "T8B4-P01.mp4") if (t8b_s4_blind / "T8B4-P01.mp4").exists() else (t8b_s4_dir / "solis_a1_9x16_prod_1080p30.mp4")
    m["t8b_s4_p02.mp4"] = (t8b_s4_blind / "T8B4-P02.mp4") if (t8b_s4_blind / "T8B4-P02.mp4").exists() else (t8b_s4_dir / "krono_m1_9x16_prod_1080p30.mp4")
    m["t8b_s4_r01.mp4"] = (t8b_s4_blind / "T8B4-R01.mp4") if (t8b_s4_blind / "T8B4-R01.mp4").exists() else (t8b_s4_dir / "vela_t1_replaced_9x16_prod_1080p30.mp4")
    for idx in (1, 2, 3):
        m[f"t8b_s4_fix{idx}_before.png"] = t8b_s4_fixes / f"fix{idx}_before.png"
        m[f"t8b_s4_fix{idx}_after.png"] = t8b_s4_fixes / f"fix{idx}_after.png"
    return m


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
  .card { background: var(--panel); border: 1px solid var(--border); border-radius: 12px; overflow: hidden; min-width: 0; }
  .card-body { padding: 12px 14px; }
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
  .t6a-thumb { cursor: zoom-in; transition: transform .15s ease; }
  .t6a-thumb:hover { transform: scale(1.01); }
  .t6a-subnav { display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 14px; }
  .t6a-subview { display: none; }
  .t6a-subview.active { display: block; }
  .t6a-meta-list { font-size: 12px; color: var(--muted); margin: 6px 0 10px; line-height: 1.55; }
  .t6a-meta-list strong { color: var(--text); font-weight: 600; }
  .t6a-curve-box { background: #10141e; border: 1px solid var(--border); border-radius: 10px; padding: 10px 12px; margin-top: 10px; }
  .t6a-lightbox { position: fixed; inset: 0; z-index: 100; background: rgba(5, 7, 12, 0.92); display: none; align-items: center; justify-content: center; padding: 24px; }
  .t6a-lightbox.open { display: flex; }
  .t6a-lightbox-inner { max-width: 1280px; width: 100%; background: var(--panel); border: 1px solid var(--border); border-radius: 14px; overflow: hidden; }
  .t6a-lightbox-media { background: #000; max-height: 72vh; display: flex; align-items: center; justify-content: center; }
  .t6a-lightbox-media img { max-width: 100%; max-height: 72vh; object-fit: contain; display: block; }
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
    <button class="tab" onclick="switchTab('m45c2', this)">6. M4.5-C2 真实 Blender GLB 对比</button>
    <button class="tab" onclick="switchTab('m7', this)">7. M7 原始盲评（只读留档）</button>
    <button class="tab active" onclick="switchTab('m7rec', this)">8. M7 渲染恢复对照复评（非盲评）</button>
    <button class="tab" id="tab-btn-q8t4" onclick="switchTab('q8t4', this)">9. Q8-T4 匿名盲评</button>
    <button class="tab" id="tab-btn-t5bday" onclick="switchTab('t5bday', this)">10. T5 生日模板盲评</button>
    <button class="tab" id="tab-btn-t6a" onclick="switchTab('t6a', this)">11. T6-A 跨年分镜评审</button>
    <button class="tab" id="tab-btn-t6b0" onclick="switchTab('t6b0', this)">12. T6-B0 五秒高潮原型匿名对比</button>
    <button class="tab" id="tab-btn-t7" onclick="switchTab('t7', this)">13. T7 跨年专业模板人工审片</button>
    <button class="tab" id="tab-btn-t8bs4" onclick="switchTab('t8bs4', this)">14. T8-B Stage 4 生产复核</button>
  </div>
  <div class="actions">
    <span class="status-pill" id="saveStatus"></span>
    <button class="btn" id="topCopyBtn" onclick="copyMarkdown()">复制评分汇总</button>
    <button class="btn" id="topExportBtn" onclick="exportScoresJson()">导出评分 JSON</button>
    <button class="btn primary" id="topSaveBtn" onclick="saveScores(false)">保存评分</button>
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

  <section id="tab-m45c2" class="section">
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

  <section id="tab-m7" class="section">
    <div class="toolbar">
      <div class="toolbar-left">
        <strong style="font-size:13px">M7 正式盲评工作台（严格匿名 · 解盲前不显示任何实验组身份）</strong>
        <span style="font-size:12px;color:var(--muted)">批次：q7-m7-live-20261221 · 独立保存至 q7-m7-human-blind-scores.json</span>
      </div>
      <div class="toolbar-left">
        <button class="btn" onclick="copyM7Markdown()">复制 M7 评分汇总</button>
        <button class="btn" onclick="exportM7Json()">导出 M7 评分 JSON</button>
        <button class="btn primary" onclick="saveM7Scores(false)">保存 M7 盲评</button>
      </div>
    </div>

    <div class="score-box" style="margin-top:0;margin-bottom:18px">
      <h3>组 A：品牌极简几何叙事（B03 · 双路匿名对照）</h3>
      <div class="toolbar" style="margin-top:10px">
        <div class="toolbar-left">
          <button class="btn" onclick="syncPlay(['v-m7-a1','v-m7-a2'])">▶ 同步播放 A 组</button>
          <button class="btn" onclick="syncPause(['v-m7-a1','v-m7-a2'])">⏸ 暂停</button>
          <button class="btn" onclick="syncReset(['v-m7-a1','v-m7-a2'])">⏮ 回到 0.0s</button>
          <input type="range" min="0" max="8" step="0.1" value="0" oninput="syncSeek(['v-m7-a1','v-m7-a2'], this.value)" />
          <span style="font-size:12px;color:var(--muted)">统一 8s · 16:9 · 960×540 · 24fps</span>
        </div>
      </div>
      <div class="grid-2">
        <div class="card"><div class="card-head"><span>匿名样本 M7_A_1</span><span class="badge">Blind A-1</span></div><div class="media-wrap"><video id="v-m7-a1" src="/media/m7_a_1.mp4" controls loop playsinline></video></div></div>
        <div class="card"><div class="card-head"><span>匿名样本 M7_A_2</span><span class="badge">Blind A-2</span></div><div class="media-wrap"><video id="v-m7-a2" src="/media/m7_a_2.mp4" controls loop playsinline></video></div></div>
      </div>
      <div class="grid-2" style="margin-top:12px" id="m7-group-a-scores"></div>
      <div style="margin-top:12px;display:flex;gap:10px;align-items:center;flex-wrap:wrap">
        <span style="font-size:13px;color:var(--muted)">组 A 综合偏好：</span>
        <button class="btn m7-pref" data-group="groupA" data-val="M7_A_1" onclick="setM7Pref('groupA','M7_A_1')">偏好 M7_A_1</button>
        <button class="btn m7-pref" data-group="groupA" data-val="M7_A_2" onclick="setM7Pref('groupA','M7_A_2')">偏好 M7_A_2</button>
        <button class="btn m7-pref" data-group="groupA" data-val="tie" onclick="setM7Pref('groupA','tie')">平局 (Tie)</button>
      </div>
      <textarea id="note-m7-groupA" placeholder="填写组 A 盲评审片评语..." oninput="m7State.notes.groupA=this.value;saveM7Scores(true)"></textarea>
    </div>

    <div class="score-box" style="margin-bottom:18px">
      <h3>组 B：高端耳机产品宣传（Q7-P01 · 双路匿名对照）</h3>
      <div class="toolbar" style="margin-top:10px">
        <div class="toolbar-left">
          <button class="btn" onclick="syncPlay(['v-m7-b1','v-m7-b2'])">▶ 同步播放 B 组</button>
          <button class="btn" onclick="syncPause(['v-m7-b1','v-m7-b2'])">⏸ 暂停</button>
          <button class="btn" onclick="syncReset(['v-m7-b1','v-m7-b2'])">⏮ 回到 0.0s</button>
          <input type="range" min="0" max="8" step="0.1" value="0" oninput="syncSeek(['v-m7-b1','v-m7-b2'], this.value)" />
          <span style="font-size:12px;color:var(--muted)">统一 8s · 16:9 · 960×540 · 24fps</span>
        </div>
      </div>
      <div class="grid-2">
        <div class="card"><div class="card-head"><span>匿名样本 M7_B_1</span><span class="badge">Blind B-1</span></div><div class="media-wrap"><video id="v-m7-b1" src="/media/m7_b_1.mp4" controls loop playsinline></video></div></div>
        <div class="card"><div class="card-head"><span>匿名样本 M7_B_2</span><span class="badge">Blind B-2</span></div><div class="media-wrap"><video id="v-m7-b2" src="/media/m7_b_2.mp4" controls loop playsinline></video></div></div>
      </div>
      <div class="grid-2" style="margin-top:12px" id="m7-group-b-scores"></div>
      <div style="margin-top:12px;display:flex;gap:10px;align-items:center;flex-wrap:wrap">
        <span style="font-size:13px;color:var(--muted)">组 B 综合偏好：</span>
        <button class="btn m7-pref" data-group="groupB" data-val="M7_B_1" onclick="setM7Pref('groupB','M7_B_1')">偏好 M7_B_1</button>
        <button class="btn m7-pref" data-group="groupB" data-val="M7_B_2" onclick="setM7Pref('groupB','M7_B_2')">偏好 M7_B_2</button>
        <button class="btn m7-pref" data-group="groupB" data-val="tie" onclick="setM7Pref('groupB','tie')">平局 (Tie)</button>
      </div>
      <textarea id="note-m7-groupB" placeholder="填写组 B 盲评审片评语..." oninput="m7State.notes.groupB=this.value;saveM7Scores(true)"></textarea>
    </div>

    <div class="score-box">
      <h3>组 C：智能硬件结构拆解（B01 · 三路匿名对照 · 含三维专项维度）</h3>
      <div class="toolbar" style="margin-top:10px">
        <div class="toolbar-left">
          <button class="btn" onclick="syncPlay(['v-m7-c1','v-m7-c2','v-m7-c3'])">▶ 三路同步播放 C 组</button>
          <button class="btn" onclick="syncPause(['v-m7-c1','v-m7-c2','v-m7-c3'])">⏸ 暂停</button>
          <button class="btn" onclick="syncReset(['v-m7-c1','v-m7-c2','v-m7-c3'])">⏮ 回到 0.0s</button>
          <input type="range" min="0" max="8" step="0.1" value="0" oninput="syncSeek(['v-m7-c1','v-m7-c2','v-m7-c3'], this.value)" />
          <span style="font-size:12px;color:var(--muted)">统一 8s · 16:9 · 960×540 · 24fps</span>
        </div>
      </div>
      <div class="grid-3">
        <div class="card"><div class="card-head"><span>匿名样本 M7_C_1</span><span class="badge">Blind C-1</span></div><div class="media-wrap"><video id="v-m7-c1" src="/media/m7_c_1.mp4" controls loop playsinline></video></div></div>
        <div class="card"><div class="card-head"><span>匿名样本 M7_C_2</span><span class="badge">Blind C-2</span></div><div class="media-wrap"><video id="v-m7-c2" src="/media/m7_c_2.mp4" controls loop playsinline></video></div></div>
        <div class="card"><div class="card-head"><span>匿名样本 M7_C_3</span><span class="badge">Blind C-3</span></div><div class="media-wrap"><video id="v-m7-c3" src="/media/m7_c_3.mp4" controls loop playsinline></video></div></div>
      </div>
      <div class="grid-3" style="margin-top:12px" id="m7-group-c-scores"></div>
      <div style="margin-top:12px;display:flex;gap:10px;align-items:center;flex-wrap:wrap">
        <span style="font-size:13px;color:var(--muted)">组 C 综合偏好：</span>
        <button class="btn m7-pref" data-group="groupC" data-val="M7_C_1" onclick="setM7Pref('groupC','M7_C_1')">偏好 M7_C_1</button>
        <button class="btn m7-pref" data-group="groupC" data-val="M7_C_2" onclick="setM7Pref('groupC','M7_C_2')">偏好 M7_C_2</button>
        <button class="btn m7-pref" data-group="groupC" data-val="M7_C_3" onclick="setM7Pref('groupC','M7_C_3')">偏好 M7_C_3</button>
        <button class="btn m7-pref" data-group="groupC" data-val="tie" onclick="setM7Pref('groupC','tie')">平局 (Tie)</button>
      </div>
      <textarea id="note-m7-groupC" placeholder="填写组 C 盲评审片评语（含三维空间/拆解/镜头评价）..." oninput="m7State.notes.groupC=this.value;saveM7Scores(true)"></textarea>
    </div>
  </section>

  <section id="tab-m7rec" class="section active">
    <div class="toolbar">
      <div class="toolbar-left">
        <strong style="font-size:13px">M7 离线渲染恢复对照复评（非盲评 · 维护者已知原实验分组，绝不冒充全新独立盲评）</strong>
        <span style="font-size:12px;color:var(--muted)">P0-29 视口适配修复后零付费重渲染（冻结原稿 0 修改） · 独立保存至 q7-m7-recovery-rereview-scores.json</span>
      </div>
      <div class="toolbar-left">
        <button class="btn" onclick="copyRecMarkdown()">复制复评汇总</button>
        <button class="btn" onclick="exportRecJson()">导出复评 JSON</button>
        <button class="btn primary" onclick="saveRecScores(false)">保存复评</button>
      </div>
    </div>
    <div id="m7-recovery-list"></div>
  </section>

  <section id="tab-q8t4" class="section">
    <div class="toolbar">
      <div class="toolbar-left">
        <strong style="font-size:13px">Q8-T4 独立匿名盲评工作台（完成全部打分前严格隐藏组别、模型、供应商与模板身份）</strong>
        <span id="t4BatchBadge" style="font-size:12px;color:var(--muted)">独立保存至 q8-t4-blind-scores.json（绝不覆盖 Q0～Q8 历史冻结评分）</span>
      </div>
      <div class="toolbar-left">
        <button class="btn" id="t4CopySummaryBtn" onclick="copyT4Summary()">复制评分汇总</button>
        <button class="btn" id="t4ExportJsonBtn" onclick="exportT4Json()">导出评分 JSON</button>
        <button class="btn primary" id="t4SaveBtn" onclick="saveT4Scores(false)">保存 T4 盲评</button>
      </div>
    </div>
    <div id="q8-t4-sets"></div>
  </section>

  <section id="tab-t5bday" class="section">
    <div class="toolbar">
      <div class="toolbar-left">
        <strong style="font-size:13px">T5 生日模板专用匿名盲评（完成全部打分前严格隐藏变体、实现方式、模型与实验组身份）</strong>
        <span style="font-size:12px;color:var(--muted)">独立保存至 q8-t5-birthday-blind-scores.json（绝不覆盖 Q0～Q8 历史冻结评分）</span>
      </div>
      <div class="toolbar-left">
        <button class="btn" id="t5CopySummaryBtn" onclick="copyT5Summary()">复制评分汇总</button>
        <button class="btn" id="t5ExportJsonBtn" onclick="exportT5Json()">导出评分 JSON</button>
        <button class="btn primary" id="t5SaveBtn" onclick="saveT5Scores(false)">保存 T5 盲评</button>
      </div>
    </div>
    <div id="t5-bday-sets"></div>
  </section>

  <section id="tab-t6a" class="section">
    <div class="toolbar">
      <div class="toolbar-left">
        <strong style="font-size:13px">T6-A 跨年代码雨与烟花 · 三套独立创意分镜评审（A / B / C · 共 18 张高清分镜）</strong>
        <span style="font-size:12px;color:var(--muted)">独立保存至 q8-t6a-storyboard-review-scores.json（点击任意分镜可高清放大）</span>
      </div>
      <div class="toolbar-left">
        <button class="btn" id="t6aCopySummaryBtn" onclick="copyT6ASummary()">复制分镜评审汇总</button>
        <button class="btn" id="t6aExportJsonBtn" onclick="exportT6AJson()">导出分镜评分 JSON</button>
        <button class="btn primary" id="t6aSaveBtn" onclick="saveT6AScores(false)">保存 T6-A 评审</button>
      </div>
    </div>
    <div class="score-box" style="margin-top:0;margin-bottom:16px">
      <h3>维护者最终方向拍板（选定前不进入 T6-B 正式视频制作）</h3>
      <div style="display:flex;gap:8px;flex-wrap:wrap;margin-bottom:10px" id="t6a-decision-btns">
        <button type="button" class="btn t6a-dec-btn" data-val="concept_A" onclick="setT6ADecision('concept_A')">选定方案 A：数字宇宙 · 星辰重启</button>
        <button type="button" class="btn t6a-dec-btn" data-val="concept_B" onclick="setT6ADecision('concept_B')">选定方案 B：未来城市 · 零点觉醒</button>
        <button type="button" class="btn t6a-dec-btn" data-val="concept_C" onclick="setT6ADecision('concept_C')">选定方案 C：时间档案馆 · 记忆绽放</button>
        <button type="button" class="btn t6a-dec-btn" data-val="hybrid" onclick="setT6ADecision('hybrid')">混合方案（请在下方注明融合点）</button>
        <button type="button" class="btn t6a-dec-btn" data-val="reject_all" onclick="setT6ADecision('reject_all')">全部否决（需重做创意方向）</button>
      </div>
      <textarea id="t6a-final-note" placeholder="填写最终拍板意见、需要保留的镜头、音乐节奏偏好或修改建议..." oninput="setT6AFinalNote(this.value)"></textarea>
    </div>
    <div class="t6a-subnav">
      <button type="button" class="tab active" id="t6a-nav-overview" onclick="switchT6AView('overview', this)">1. 三方案总览对比</button>
      <button type="button" class="tab" id="t6a-nav-strips" onclick="switchT6AView('strips', this)">2. 按方案逐镜浏览 (18 镜)</button>
      <button type="button" class="tab" id="t6a-nav-beats" onclick="switchT6AView('beats', this)">3. 按叙事阶段横向对照 (Beat 1~6)</button>
      <button type="button" class="tab" id="t6a-nav-climax" onclick="switchT6AView('climax', this)">4. 高潮镜头专项对照 (A-05 vs B-05 vs C-05)</button>
    </div>
    <div id="t6a-view-overview" class="t6a-subview active"></div>
    <div id="t6a-view-strips" class="t6a-subview"></div>
    <div id="t6a-view-beats" class="t6a-subview"></div>
    <div id="t6a-view-climax" class="t6a-subview"></div>
  </section>

  <section id="tab-t6b0" class="section">
    <div class="toolbar">
      <div class="toolbar-left">
        <strong style="font-size:13px">T6-B0 三套真实五秒高潮原型匿名对比（评分完成前严格隐藏方案身份）</strong>
        <span style="font-size:12px;color:var(--muted)">960×540 · 24fps · 5.0s · 独立保存至 q8-t6b0-prototype-blind-scores.json（绝不覆盖历史冻结评分）</span>
      </div>
      <div class="toolbar-left">
        <button class="btn" id="t6b0CopySummaryBtn" onclick="copyT6B0Summary()">复制评分汇总</button>
        <button class="btn" id="t6b0ExportJsonBtn" onclick="exportT6B0Json()">导出评分 JSON</button>
        <button class="btn primary" id="t6b0SaveBtn" onclick="saveT6B0Scores(false)">保存 T6-B0 盲评</button>
      </div>
    </div>
    <div class="score-box" style="margin-top:0;margin-bottom:16px">
      <h3>最终原型拍板（观看三条真实 5 秒动效原型后决定）</h3>
      <div style="display:flex;gap:8px;flex-wrap:wrap;margin-bottom:10px" id="t6b0-decision-btns">
        <button type="button" class="btn t6b0-dec-btn" data-val="T6B0-P01" onclick="setT6B0Decision('T6B0-P01')">选定匿名原型 T6B0-P01</button>
        <button type="button" class="btn t6b0-dec-btn" data-val="T6B0-P02" onclick="setT6B0Decision('T6B0-P02')">选定匿名原型 T6B0-P02</button>
        <button type="button" class="btn t6b0-dec-btn" data-val="T6B0-P03" onclick="setT6B0Decision('T6B0-P03')">选定匿名原型 T6B0-P03</button>
        <button type="button" class="btn t6b0-dec-btn" data-val="hybrid" onclick="setT6B0Decision('hybrid')">混合方案（请在下方注明融合点）</button>
        <button type="button" class="btn t6b0-dec-btn" data-val="reject_all" onclick="setT6B0Decision('reject_all')">全部否决</button>
      </div>
      <textarea id="t6b0-final-note" placeholder="填写三条真实五秒高潮原型的整体对比结论、动效质感评价与下一步修改建议..." oninput="setT6B0FinalNote(this.value)"></textarea>
    </div>
    <div id="t6b0-stage"></div>
  </section>

  <section id="tab-t7" class="section">
    <div class="toolbar">
      <div class="toolbar-left">
        <strong style="font-size:13px">T7 跨年代码雨与烟花专业预制动效模板（批次 q8-t7-v31-reference-rebuild-20261229 · 20s · 24fps）</strong>
        <span style="font-size:12px;color:var(--muted)">同源单创意双画幅分组（16:9 &amp; 9:16 不计作两个独立创意样本）· 匿名样本 T7-V31-A · 解盲映射独立封存 · 独立保存至 q8-t7-template-review-scores.json</span>
      </div>
      <div class="toolbar-left">
        <button class="btn" id="t7MuteAllBtn" onclick="muteAllT7()">🔇 全部静音审片</button>
        <button class="btn" id="t7CopySummaryBtn" onclick="copyT7Summary()">复制评分汇总</button>
        <button class="btn" id="t7ExportJsonBtn" onclick="exportT7Json()">导出评分 JSON</button>
        <button class="btn primary" id="t7SaveBtn" onclick="saveT7Scores(false)">保存 T7 审片评分</button>
      </div>
    </div>
    <div style="margin-bottom:10px;padding:8px 12px;border-radius:8px;border:1px solid var(--border);background:var(--panel);font-size:12px;color:var(--muted)">
      ⚠️ <strong>音画分离提示</strong>：当前成片附带历史 MIT 原型合成配乐（既有质量限制，非商业配乐库）。建议先使用默认静音模式评估视觉质感、动效表现、镜头构图、叙事推进与情绪张力，再点击「单独试听音轨」独立评估音画效果，避免音频质量混淆视觉结论。
    </div>
    <div id="t7-stage"></div>
  </section>

  <section id="tab-t8bs4" class="section">
    <div class="toolbar">
      <div class="toolbar-left">
        <strong style="font-size:13px">T8-B Stage 4 生产链路成片复核与三项视觉整改对照（13.0s · 30fps · 静音）</strong>
        <span style="font-size:12px;color:var(--muted)">独立保存至 t8b-stage4-blind-scores.json · 严格保护 Stage 1～3 历史评分与原始视频</span>
      </div>
      <div class="toolbar-left">
        <button class="btn" id="t8bs4CopySummaryBtn" onclick="copyT8BS4Summary()">复制评分汇总</button>
        <button class="btn" id="t8bs4ExportJsonBtn" onclick="exportT8BS4Json()">导出评分 JSON</button>
        <button class="btn primary" id="t8bs4SaveBtn" onclick="saveT8BS4Scores(false)">保存 Stage 4 复核</button>
      </div>
    </div>
    <div style="margin-bottom:12px;padding:8px 12px;border-radius:8px;border:1px solid var(--border);background:var(--panel);font-size:12px;color:var(--muted)">
      ⚠️ <strong>诚实范围边界</strong>：本批次成片经由正式 Go 后端模板实例化与受治理本地素材链路渲染导出，保持静音状态（音频质量 = NOT_EVALUATED）。通过维护者审片前，不自动继承 Stage 3 原型评分，也不标记为已通过 Stage 5 精品准入。
    </div>
    <div id="t8bs4-stage"></div>
  </section>
</main>

<div id="t6a-lightbox" class="t6a-lightbox" onclick="if(event.target===this) closeT6ALightbox()">
  <div class="t6a-lightbox-inner">
    <div class="card-head">
      <strong id="t6a-lb-title">分镜大图</strong>
      <div style="display:flex;gap:8px">
        <button type="button" class="btn" onclick="stepT6ALightbox(-1)">← 上一张</button>
        <button type="button" class="btn" onclick="stepT6ALightbox(1)">下一张 →</button>
        <button type="button" class="btn" onclick="closeT6ALightbox()">✕ 关闭 (ESC)</button>
      </div>
    </div>
    <div class="t6a-lightbox-media"><img id="t6a-lb-img" src="" alt="Storyboard HD" /></div>
    <div class="card-body" id="t6a-lb-caption" style="font-size:13px;color:var(--muted)"></div>
  </div>
</div>

<script>
const state = { scores: {}, notes: { m45a: "", m45c1: "", m45c2: "" }, artifactMeta: {} };
const M7_BASE_DIMS = [
  ["visual", "视觉质感"],
  ["motion", "动效流畅与编排"],
  ["narrative", "叙事与节奏"],
  ["consistency", "画面与文字一致性"],
  ["craft", "整体工艺完成度"],
  ["overall", "综合表现"]
];
const M7_3D_DIMS = [
  ["space", "空间透视与立体感"],
  ["teardown", "部件拆解清晰度"],
  ["camera", "镜头运动表现"]
];
const M7_SAMPLES = [
  { id: "M7_A_1", group: "A", mediaKey: "m7_a_1.mp4", dims: M7_BASE_DIMS },
  { id: "M7_A_2", group: "A", mediaKey: "m7_a_2.mp4", dims: M7_BASE_DIMS },
  { id: "M7_B_1", group: "B", mediaKey: "m7_b_1.mp4", dims: M7_BASE_DIMS },
  { id: "M7_B_2", group: "B", mediaKey: "m7_b_2.mp4", dims: M7_BASE_DIMS },
  { id: "M7_C_1", group: "C", mediaKey: "m7_c_1.mp4", dims: [...M7_BASE_DIMS, ...M7_3D_DIMS] },
  { id: "M7_C_2", group: "C", mediaKey: "m7_c_2.mp4", dims: [...M7_BASE_DIMS, ...M7_3D_DIMS] },
  { id: "M7_C_3", group: "C", mediaKey: "m7_c_3.mp4", dims: [...M7_BASE_DIMS, ...M7_3D_DIMS] }
];
const m7State = {
  scores: {},
  preferences: { groupA: null, groupB: null, groupC: null },
  notes: { groupA: "", groupB: "", groupC: "" }
};

function renderM7Controls() {
  const containers = { A: document.getElementById('m7-group-a-scores'), B: document.getElementById('m7-group-b-scores'), C: document.getElementById('m7-group-c-scores') };
  Object.values(containers).forEach(c => { if (c) c.innerHTML = ''; });
  M7_SAMPLES.forEach(s => {
    const host = containers[s.group];
    if (!host) return;
    const panel = document.createElement('div');
    panel.className = 'metric';
    const title = document.createElement('div');
    title.style.cssText = 'font-weight:650;font-size:13px;margin-bottom:10px;color:#93b8ff';
    title.textContent = s.id + ' 评分（1～5 分）';
    panel.appendChild(title);
    const sScores = m7State.scores[s.id] || {};
    s.dims.forEach(([dk, label]) => {
      const row = document.createElement('div');
      row.style.marginBottom = '8px';
      const lbl = document.createElement('label');
      lbl.innerHTML = `<span>${label}</span><strong>${sScores[dk] ? sScores[dk] + ' / 5' : '-'}</strong>`;
      row.appendChild(lbl);
      const stars = document.createElement('div');
      stars.className = 'stars m7-stars';
      for (let i = 1; i <= 5; i++) {
        const b = document.createElement('button');
        b.className = 'star-btn' + (sScores[dk] === i ? ' selected' : '');
        b.textContent = i;
        b.onclick = () => {
          m7State.scores[s.id] = m7State.scores[s.id] || {};
          m7State.scores[s.id][dk] = i;
          renderM7Controls();
          saveM7Scores(true);
        };
        stars.appendChild(b);
      }
      row.appendChild(stars);
      panel.appendChild(row);
    });
    host.appendChild(panel);
  });
  document.querySelectorAll('.m7-pref').forEach(btn => {
    const g = btn.dataset.group, v = btn.dataset.val;
    btn.classList.toggle('primary', m7State.preferences[g] === v);
  });
  ['groupA', 'groupB', 'groupC'].forEach(g => {
    const ta = document.getElementById('note-m7-' + g);
    if (ta) ta.value = m7State.notes[g] || '';
  });
}

function setM7Pref(group, val) {
  m7State.preferences[group] = val;
  renderM7Controls();
  saveM7Scores(true);
}

function buildM7StructuredPayload() {
  const samples = M7_SAMPLES.map(s => {
    const dims = {};
    s.dims.forEach(([dk]) => { dims[dk] = (m7State.scores[s.id] && m7State.scores[s.id][dk]) || null; });
    return {
      anonymousId: s.id,
      group: s.group,
      dimensions: dims,
      artifact: { file: s.id + ".mp4", sha256: state.artifactMeta[s.mediaKey] || null }
    };
  });
  const completed = samples
    .filter(s => Boolean(state.artifactMeta[s.mediaKey]))
    .every(s => Object.values(s.dimensions).every(v => typeof v === 'number' && v >= 1 && v <= 5));
  return {
    schemaVersion: "1.0",
    batchId: "q7-m7-live-20261221",
    blindMode: true,
    samples,
    preferences: { ...m7State.preferences },
    notes: { ...m7State.notes },
    completed,
    ratedAtUtc: new Date().toISOString()
  };
}

async function postScoreJson(endpoint, payload) {
  const res = await fetch(endpoint, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload)
  });
  if (!res.ok) {
    throw new Error(`HTTP ${res.status}`);
  }
  let data = null;
  try {
    data = await res.json();
  } catch (_) {
    throw new Error('响应非有效 JSON');
  }
  if (!data || data.ok !== true) {
    throw new Error('服务端未确认持久化成功');
  }
  return data;
}

function setSaveStatus(msg, isError) {
  const el = document.getElementById('saveStatus');
  if (!el) return;
  el.textContent = msg;
  el.style.color = isError ? '#f87171' : 'var(--accent-2)';
}

function downloadJsonFile(filename, payload) {
  const blob = new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

async function saveM7Scores(silent) {
  try {
    await postScoreJson('/api/m7-scores', buildM7StructuredPayload());
    setSaveStatus(silent ? 'M7 盲评已自动保存 ' + new Date().toLocaleTimeString() : '✅ M7 盲评已保存至 q7-m7-human-blind-scores.json', false);
  } catch (err) {
    setSaveStatus('❌ M7 盲评保存失败（' + err.message + '）', true);
  }
}

function exportM7Json() {
  downloadJsonFile('q7-m7-human-blind-scores.json', buildM7StructuredPayload());
  setSaveStatus('⬇ 已导出 M7 评分 JSON', false);
}

function copyM7Markdown() {
  const p = buildM7StructuredPayload();
  const lines = ["### Q7 M7 正式人工盲评汇总（匿名 ID）"];
  p.samples.forEach(s => {
    const dStr = Object.entries(s.dimensions).map(([k, v]) => `${k}=${v ?? '-'}`).join(', ');
    lines.push(`- ${s.anonymousId} (组 ${s.group}): ${dStr}`);
  });
  lines.push(`- 偏好：组 A=${p.preferences.groupA || '-'}，组 B=${p.preferences.groupB || '-'}，组 C=${p.preferences.groupC || '-'}`);
  lines.push(`- 评语 A：${p.notes.groupA || '无'}`);
  lines.push(`- 评语 B：${p.notes.groupB || '无'}`);
  lines.push(`- 评语 C：${p.notes.groupC || '无'}`);
  navigator.clipboard.writeText(lines.join("\n")).then(() => {
    document.getElementById('saveStatus').textContent = '📋 已复制 M7 盲评汇总';
  });
}

const REC_ITEMS = [
  { id: "B2", anonCode: "REC_01", title: "B2 · Q7-P01 耳机（Q7-B 生产素材 · 原 1920x1080 裁切重点修复）", origKey: "rec_orig_B2.mp4", newKey: "rec_new_B2.mp4" },
  { id: "C2", anonCode: "REC_02", title: "C2 · B01 硬件拆解（M4.5-C1 自主 Three.js · 原 1920x1080 裁切重点修复）", origKey: "rec_orig_C2.mp4", newKey: "rec_new_C2.mp4" },
  { id: "B1", anonCode: "REC_03", title: "B1 · Q7-P01 耳机（Q7-OFF 纯程序化对照）", origKey: "rec_orig_B1.mp4", newKey: "rec_new_B1.mp4" },
  { id: "A2", anonCode: "REC_04", title: "A2 · B03 品牌叙事（Q7-A 原生样稿复用）", origKey: "rec_orig_A2.mp4", newKey: "rec_new_A2.mp4" },
  { id: "A1", anonCode: "REC_05", title: "A1 · B03 品牌叙事（Q7-OFF 纯程序化对照）", origKey: "rec_orig_A1.mp4", newKey: "rec_new_A1.mp4" },
  { id: "C1", anonCode: "REC_06", title: "C1 · B01 硬件拆解（Q7-OFF 纯程序化 2D 对照）", origKey: "rec_orig_C1.mp4", newKey: "rec_new_C1.mp4" }
];
const REC_DIMS = [
  ["framing", "构图完整性与视口适配"],
  ["visual", "视觉质感"],
  ["motion", "动效与节奏"],
  ["overall", "恢复后综合表现"]
];
const recState = { scores: {}, notes: {} };

function updateRecScoresUI() {
  REC_ITEMS.forEach(item => {
    const curScores = recState.scores[item.id] || {};
    REC_DIMS.forEach(([dk]) => {
      const val = curScores[dk];
      const lbl = document.getElementById(`rec-val-${item.id}-${dk}`);
      if (lbl) lbl.textContent = val ? `${val} / 5` : '-';
      const stars = document.getElementById(`rec-stars-${item.id}-${dk}`);
      if (stars) {
        Array.from(stars.children).forEach((btn, idx) => {
          btn.classList.toggle('selected', val === idx + 1);
        });
      }
    });
    const ta = document.getElementById(`rec-note-${item.id}`);
    if (ta && document.activeElement !== ta) {
      ta.value = recState.notes[item.id] || '';
    }
  });
}

function renderRecControls() {
  const host = document.getElementById('m7-recovery-list');
  if (!host) return;
  if (host.childElementCount > 0) {
    updateRecScoresUI();
    return;
  }
  REC_ITEMS.forEach(item => {
    const box = document.createElement('div');
    box.className = 'score-box';
    box.style.marginBottom = '18px';
    const vOrig = 'v-rec-o-' + item.id;
    const vNew = 'v-rec-n-' + item.id;
    box.innerHTML = `
      <h3>${item.title}</h3>
      <div class="toolbar" style="margin-top:10px">
        <div class="toolbar-left">
          <button class="btn" type="button" onclick="syncPlay(['${vOrig}','${vNew}'])">▶ 修复前后同步播放</button>
          <button class="btn" type="button" onclick="syncPause(['${vOrig}','${vNew}'])">⏸ 暂停</button>
          <button class="btn" type="button" onclick="syncReset(['${vOrig}','${vNew}'])">⏮ 回到 0.0s</button>
          <input type="range" min="0" max="8" step="0.1" value="0" oninput="syncSeek(['${vOrig}','${vNew}'], this.value)" />
        </div>
      </div>
      <div class="grid-2">
        <div class="card"><div class="card-head"><span>修复前原片（q7-m7-live-20261221）</span><span class="badge">Before</span></div><div class="media-wrap"><video id="${vOrig}" src="/media/${item.origKey}" controls loop playsinline></video></div></div>
        <div class="card"><div class="card-head"><span>P0-29 修复后重渲染（q7-m7-render-recovery）</span><span class="badge">After (0 修改原稿)</span></div><div class="media-wrap"><video id="${vNew}" src="/media/${item.newKey}" controls loop playsinline></video></div></div>
      </div>
    `;
    const grid = document.createElement('div');
    grid.className = 'score-grid';
    grid.style.marginTop = '12px';
    REC_DIMS.forEach(([dk, label]) => {
      const m = document.createElement('div');
      m.className = 'metric';
      const lbl = document.createElement('label');
      lbl.innerHTML = `<span>${label}</span><strong id="rec-val-${item.id}-${dk}">-</strong>`;
      m.appendChild(lbl);
      const stars = document.createElement('div');
      stars.className = 'stars rec-stars';
      stars.id = `rec-stars-${item.id}-${dk}`;
      for (let i = 1; i <= 5; i++) {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = 'star-btn';
        b.textContent = i;
        b.onclick = () => {
          recState.scores[item.id] = recState.scores[item.id] || {};
          recState.scores[item.id][dk] = i;
          updateRecScoresUI();
          saveRecScores(true);
        };
        stars.appendChild(b);
      }
      m.appendChild(stars);
      grid.appendChild(m);
    });
    box.appendChild(grid);
    const ta = document.createElement('textarea');
    ta.id = `rec-note-${item.id}`;
    ta.placeholder = `填写 ${item.id} 渲染恢复前后对照评语...`;
    ta.value = recState.notes[item.id] || '';
    ta.oninput = (e) => { recState.notes[item.id] = e.target.value; saveRecScores(true); };
    box.appendChild(ta);
    host.appendChild(box);
  });
  updateRecScoresUI();
}

function buildRecStructuredPayload() {
  const samples = REC_ITEMS.map(item => {
    const dims = {};
    REC_DIMS.forEach(([dk]) => { dims[dk] = (recState.scores[item.id] && recState.scores[item.id][dk]) || null; });
    return {
      sampleId: item.id,
      anonymousRefId: item.anonCode,
      dimensions: dims,
      note: recState.notes[item.id] || "",
      artifacts: {
        before: { file: item.id + "/export.mp4", sha256: state.artifactMeta[item.origKey] || null },
        after: { file: item.id + "/recovered.mp4", sha256: state.artifactMeta[item.newKey] || null }
      }
    };
  });
  const completed = samples.every(s => Object.values(s.dimensions).every(v => typeof v === 'number' && v >= 1 && v <= 5));
  return {
    schemaVersion: "1.0",
    batchId: "q7-m7-render-recovery",
    reviewType: "offline_render_recovery_rereview_non_blind",
    blindMode: false,
    samples,
    completed,
    ratedAtUtc: new Date().toISOString()
  };
}

async function saveRecScores(silent) {
  try {
    await postScoreJson('/api/m7-recovery-scores', buildRecStructuredPayload());
    setSaveStatus(silent ? '渲染恢复复评已自动保存 ' + new Date().toLocaleTimeString() : '✅ 复评已保存至 q7-m7-recovery-rereview-scores.json', false);
  } catch (err) {
    setSaveStatus('❌ 复评保存失败（' + err.message + '）', true);
  }
}

function exportRecJson() {
  downloadJsonFile('q7-m7-recovery-rereview-scores.json', buildRecStructuredPayload());
  setSaveStatus('⬇ 已导出渲染恢复复评 JSON', false);
}

function copyRecMarkdown() {
  const p = buildRecStructuredPayload();
  const lines = ["### Q7 M7 离线渲染恢复对照复评汇总（非盲评）"];
  p.samples.forEach(s => {
    const dStr = Object.entries(s.dimensions).map(([k, v]) => `${k}=${v ?? '-'}`).join(', ');
    lines.push(`- ${s.sampleId} (${s.anonymousRefId}): ${dStr} | 评语: ${s.note || '无'}`);
  });
  lines.push(`- 完成状态：completed=${p.completed}`);
  navigator.clipboard.writeText(lines.join("\n")).then(() => {
    document.getElementById('saveStatus').textContent = '📋 已复制复评汇总';
  });
}

let activeTab = 'm7rec';

function switchTab(id, btn) {
  const sec = document.getElementById('tab-' + id);
  if (!sec) return;
  activeTab = id;
  document.querySelectorAll('.section').forEach(s => s.classList.remove('active'));
  document.querySelectorAll('header .tab').forEach(t => t.classList.remove('active'));
  sec.classList.add('active');
  if (btn) {
    btn.classList.add('active');
  } else {
    const autoBtn = document.getElementById('tab-btn-' + id);
    if (autoBtn) autoBtn.classList.add('active');
  }
}
function syncPlay(ids) {
  const vids = ids.map(id => document.getElementById(id)).filter(Boolean);
  if (vids.length === 0) return;
  let anchorTime = Number(vids[0].currentTime || 0);
  const dur = Number(vids[0].duration || 0);
  if (vids[0].ended || (dur > 0 && anchorTime >= dur - 0.05)) anchorTime = 0;
  vids.forEach(v => {
    try { v.currentTime = anchorTime; } catch (_) {}
  });
  Promise.all(vids.map(v => v.play().catch(() => {})));
}
function syncPause(ids) { ids.forEach(id => { const v = document.getElementById(id); if (v) v.pause(); }); }
function syncReset(ids) { ids.forEach(id => { const v = document.getElementById(id); if (v) { v.pause(); try { v.currentTime = 0; } catch (_) {} } }); }
function syncSeek(ids, t) {
  const target = Math.max(0, Number(t) || 0);
  ids.forEach(id => {
    const v = document.getElementById(id);
    if (!v) return;
    const applySeek = () => {
      const dur = Number.isFinite(v.duration) && v.duration > 0 ? v.duration : target;
      const clamped = Math.min(target, Math.max(0, dur - 0.001));
      try { v.currentTime = clamped; } catch (_) {}
    };
    if (v.readyState >= 1) {
      applySeek();
    } else {
      v.addEventListener('loadedmetadata', applySeek, { once: true });
      try { v.load(); } catch (_) {}
    }
  });
}
function syncPlaybackRate(ids, rate) {
  const r = Number(rate) || 1.0;
  ids.forEach(id => { const v = document.getElementById(id); if (v) v.playbackRate = r; });
}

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
  document.querySelectorAll('.stars[data-key]').forEach(el => {
    const key = el.dataset.key;
    el.innerHTML = '';
    for (let i = 1; i <= 5; i++) {
      const b = document.createElement('button');
      b.className = 'star-btn' + (state.scores[key] === i ? ' selected' : '');
      b.textContent = i;
      b.onclick = () => { state.scores[key] = i; renderControls(); saveM45AScores(true); };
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
    const m7Res = await fetch('/api/m7-scores');
    if (m7Res.ok) {
      const m7d = await m7Res.json();
      if (m7d && Array.isArray(m7d.samples)) {
        m7d.samples.forEach(s => { if (s.anonymousId && s.dimensions) m7State.scores[s.anonymousId] = s.dimensions; });
      }
      if (m7d && m7d.preferences) Object.assign(m7State.preferences, m7d.preferences);
      if (m7d && m7d.notes) Object.assign(m7State.notes, m7d.notes);
    }
    const recRes = await fetch('/api/m7-recovery-scores');
    if (recRes.ok) {
      const rd = await recRes.json();
      if (rd && Array.isArray(rd.samples)) {
        rd.samples.forEach(s => {
          if (s.sampleId && s.dimensions) recState.scores[s.sampleId] = s.dimensions;
          if (s.sampleId && typeof s.note === 'string') recState.notes[s.sampleId] = s.note;
        });
      }
    }
  } catch (e) {}
  renderControls();
  renderM7Controls();
  renderRecControls();
  M7_SAMPLES.forEach(s => {
    if (!state.artifactMeta[s.mediaKey]) {
      const vidMap = { "m7_a_1.mp4": "v-m7-a1", "m7_a_2.mp4": "v-m7-a2", "m7_b_1.mp4": "v-m7-b1", "m7_b_2.mp4": "v-m7-b2", "m7_c_1.mp4": "v-m7-c1", "m7_c_2.mp4": "v-m7-c2", "m7_c_3.mp4": "v-m7-c3" };
      const vid = document.getElementById(vidMap[s.mediaKey]);
      if (vid && vid.parentElement) {
        vid.parentElement.innerHTML = '<div style="padding:24px;text-align:center;color:#98a2b3;font-size:13px">该匿名样本本轮未生成有效视频产物（无需评分）</div>';
      }
    }
  });
}

async function saveM45AScores(silent) {
  try {
    await postScoreJson('/api/m45a-scores', buildStructuredPayload());
    setSaveStatus(silent ? '已自动保存 ' + new Date().toLocaleTimeString() : '✅ 评分已保存（历史冻结评分未改动）', false);
  } catch (err) {
    setSaveStatus('❌ 保存失败（' + err.message + '）', true);
  }
}

function exportM45AJson() {
  downloadJsonFile('q7-m45a-defect-review-scores.json', buildStructuredPayload());
  setSaveStatus('⬇ 已导出 M4.5-A 评分 JSON', false);
}

function copyM45AMarkdown() {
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
  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(md).catch(() => {});
  }
  setSaveStatus('📋 已复制评分汇总', false);
}

async function saveScores(silent) {
  if (activeTab === 't8bs4') return saveT8BS4Scores(silent);
  if (activeTab === 't7') return saveT7Scores(silent);
  if (activeTab === 't6b0') return saveT6B0Scores(silent);
  if (activeTab === 't6a') return saveT6AScores(silent);
  if (activeTab === 't5bday') return saveT5Scores(silent);
  if (activeTab === 'q8t4') return saveT4Scores(silent);
  if (activeTab === 'm7rec') return saveRecScores(silent);
  if (activeTab === 'm7') return saveM7Scores(silent);
  return saveM45AScores(silent);
}

function exportScoresJson() {
  if (activeTab === 't8bs4') return exportT8BS4Json();
  if (activeTab === 't7') return exportT7Json();
  if (activeTab === 't6b0') return exportT6B0Json();
  if (activeTab === 't6a') return exportT6AJson();
  if (activeTab === 't5bday') return exportT5Json();
  if (activeTab === 'q8t4') return exportT4Json();
  if (activeTab === 'm7rec') return exportRecJson();
  if (activeTab === 'm7') return exportM7Json();
  return exportM45AJson();
}

function copyMarkdown() {
  if (activeTab === 't8bs4') return copyT8BS4Summary();
  if (activeTab === 't7') return copyT7Summary();
  if (activeTab === 't6b0') return copyT6B0Summary();
  if (activeTab === 't6a') return copyT6ASummary();
  if (activeTab === 't5bday') return copyT5Summary();
  if (activeTab === 'q8t4') return copyT4Summary();
  if (activeTab === 'm7rec') return copyRecMarkdown();
  if (activeTab === 'm7') return copyM7Markdown();
  return copyM45AMarkdown();
}

const T4_SETS = [
  { id: "Set-1", title: "匿名对照集 1（3 条样本）", clips: ["T4-C01", "T4-C02", "T4-C03"] },
  { id: "Set-2", title: "匿名对照集 2（2 条样本）", clips: ["T4-C04", "T4-C05"] },
  { id: "Set-3", title: "匿名对照集 3（1 条样本）", clips: ["T4-C06"] },
  { id: "Set-4", title: "匿名对照集 4（2 条样本）", clips: ["T4-C07", "T4-C08"] }
];
const T4_DIMS = [
  ["visual", "视觉质量"],
  ["motion", "动效节奏"],
  ["layout", "构图与安全区"],
  ["narrative", "叙事表达"],
  ["overall", "综合评分"]
];
const t4State = { batchId: "q8-t4-live-pending", samples: {} };

function renderT4Workbench() {
  const host = document.getElementById('q8-t4-sets');
  if (!host || host.dataset.built === '1') {
    updateT4Controls();
    return;
  }
  host.dataset.built = '1';
  host.innerHTML = '';
  T4_SETS.forEach(setObj => {
    const wrap = document.createElement('div');
    wrap.style.marginBottom = '20px';
    const vids = setObj.clips.map(c => 'v-' + c);
    const bar = document.createElement('div');
    bar.className = 'toolbar';
    const left = document.createElement('div');
    left.className = 'toolbar-left';
    const titleEl = document.createElement('strong');
    titleEl.style.fontSize = '13px';
    titleEl.textContent = setObj.title;
    left.appendChild(titleEl);

    const playBtn = document.createElement('button');
    playBtn.type = 'button';
    playBtn.className = 'btn';
    playBtn.textContent = '▶ 同步播放';
    playBtn.addEventListener('click', () => syncPlay(vids));
    left.appendChild(playBtn);

    const pauseBtn = document.createElement('button');
    pauseBtn.type = 'button';
    pauseBtn.className = 'btn';
    pauseBtn.textContent = '⏸ 暂停';
    pauseBtn.addEventListener('click', () => syncPause(vids));
    left.appendChild(pauseBtn);

    const resetBtn = document.createElement('button');
    resetBtn.type = 'button';
    resetBtn.className = 'btn';
    resetBtn.textContent = '⏮ 0.0s';
    resetBtn.addEventListener('click', () => syncReset(vids));
    left.appendChild(resetBtn);

    const scrubber = document.createElement('input');
    scrubber.type = 'range';
    scrubber.min = '0';
    scrubber.max = '8';
    scrubber.step = '0.1';
    scrubber.value = '0';
    scrubber.setAttribute('aria-label', `${setObj.id} seek`);
    scrubber.addEventListener('input', () => syncSeek(vids, parseFloat(scrubber.value)));
    left.appendChild(scrubber);

    bar.appendChild(left);
    wrap.appendChild(bar);
    const grid = document.createElement('div');
    grid.className = setObj.clips.length >= 3 ? 'grid-3' : (setObj.clips.length === 2 ? 'grid-2' : 'grid-2');
    setObj.clips.forEach(cid => {
      const mediaKey = cid.toLowerCase().replace('-', '_') + '.mp4';
      const card = document.createElement('div');
      card.className = 'card';
      card.dataset.clipId = cid;
      card.innerHTML = `
        <div class="card-head">
          <strong>${cid}</strong>
          <span style="font-size:11px;color:var(--muted)">匿名盲评样本</span>
        </div>
        <div class="media-wrap"><video id="v-${cid}" src="/media/${mediaKey}" controls muted playsinline preload="metadata"></video></div>
        <div class="card-body">
          ${T4_DIMS.map(([dk, lbl]) => `
            <div class="metric" style="margin-bottom:8px">
              <label><span>${lbl}</span><strong id="t4-val-${cid}-${dk}">-</strong></label>
              <div class="stars" id="t4-stars-${cid}-${dk}">
                ${[1,2,3,4,5].map(n => `<button type="button" class="star-btn" onclick="setT4Score('${cid}','${dk}',${n})">${n}</button>`).join('')}
              </div>
            </div>
          `).join('')}
          <div style="display:flex;gap:8px;align-items:center;margin:8px 0">
            <span style="font-size:12px;color:var(--muted)">商业可用：</span>
            <button type="button" class="btn" id="t4-comm-yes-${cid}" onclick="setT4Commercial('${cid}', true)">可用</button>
            <button type="button" class="btn" id="t4-comm-no-${cid}" onclick="setT4Commercial('${cid}', false)">不可用</button>
          </div>
          <textarea id="t4-note-${cid}" placeholder="${cid} 盲评文字评价（构图、清晰度、节奏、瑕疵等）" oninput="setT4Note('${cid}', this.value)"></textarea>
        </div>`;
      grid.appendChild(card);
    });
    wrap.appendChild(grid);
    host.appendChild(wrap);
  });
  updateT4Controls();
}

function syncSeek(ids, sec) {
  ids.forEach(id => { const v = document.getElementById(id); if (v) v.currentTime = sec; });
}

function ensureT4Entry(cid) {
  if (!t4State.samples[cid]) {
    t4State.samples[cid] = { anonymousId: cid, scores: {}, commercialUsable: null, note: "", ratedAtUtc: null };
  }
  return t4State.samples[cid];
}

function setT4Score(cid, dim, val) {
  const e = ensureT4Entry(cid);
  e.scores[dim] = val;
  e.ratedAtUtc = new Date().toISOString();
  updateT4Controls();
  saveT4Scores(true);
}

function setT4Commercial(cid, usable) {
  const e = ensureT4Entry(cid);
  e.commercialUsable = usable;
  e.ratedAtUtc = new Date().toISOString();
  updateT4Controls();
  saveT4Scores(true);
}

function setT4Note(cid, text) {
  const e = ensureT4Entry(cid);
  e.note = text;
  e.ratedAtUtc = new Date().toISOString();
  saveT4Scores(true);
}

function isT4Completed() {
  return T4_SETS.flatMap(s => s.clips).every(cid => {
    const e = t4State.samples[cid];
    return e && T4_DIMS.every(([dk]) => Number.isInteger(e.scores[dk]));
  });
}

function buildT4Payload() {
  const samples = T4_SETS.flatMap(s => s.clips).map(cid => {
    const e = ensureT4Entry(cid);
    const mediaKey = cid.toLowerCase().replace('-', '_') + '.mp4';
    return {
      anonymousId: cid,
      scores: e.scores,
      commercialUsable: e.commercialUsable,
      note: e.note || "",
      ratedAtUtc: e.ratedAtUtc,
      videoSha256: (state.artifactMeta && state.artifactMeta[mediaKey]) || null
    };
  });
  return {
    schemaVersion: "1.0",
    batchId: t4State.batchId,
    blindAnonymous: true,
    completed: isT4Completed(),
    updatedAtUtc: new Date().toISOString(),
    samples
  };
}

function updateT4Controls() {
  T4_SETS.flatMap(s => s.clips).forEach(cid => {
    const e = ensureT4Entry(cid);
    T4_DIMS.forEach(([dk]) => {
      const vEl = document.getElementById(`t4-val-${cid}-${dk}`);
      if (vEl) vEl.textContent = e.scores[dk] ? `${e.scores[dk]} / 5` : '-';
      const sEl = document.getElementById(`t4-stars-${cid}-${dk}`);
      if (sEl) {
        Array.from(sEl.children).forEach((btn, idx) => {
          btn.classList.toggle('selected', e.scores[dk] === idx + 1);
        });
      }
    });
    const yBtn = document.getElementById(`t4-comm-yes-${cid}`);
    const nBtn = document.getElementById(`t4-comm-no-${cid}`);
    if (yBtn) yBtn.classList.toggle('primary', e.commercialUsable === true);
    if (nBtn) nBtn.classList.toggle('primary', e.commercialUsable === false);
    const ta = document.getElementById(`t4-note-${cid}`);
    if (ta && document.activeElement !== ta && ta.value !== (e.note || '')) ta.value = e.note || '';
  });
}

async function saveT4Scores(silent) {
  const payload = buildT4Payload();
  try {
    await postScoreJson('/api/q8-t4-scores', payload);
    setSaveStatus(silent ? 'T4 盲评已自动保存 ' + new Date().toLocaleTimeString() : '✅ 已保存 T4 匿名盲评', false);
  } catch (err) {
    setSaveStatus('❌ T4 保存失败（' + err.message + '）', true);
  }
}

function copyT4Summary() {
  const p = buildT4Payload();
  const lines = [`### Q8-T4 匿名盲评汇总（batchId=${p.batchId}，completed=${p.completed}）`];
  p.samples.forEach(s => {
    const sc = T4_DIMS.map(([dk, lbl]) => `${lbl}:${s.scores[dk] || '-'}`).join(' / ');
    lines.push(`- ${s.anonymousId} | ${sc} | 商业可用:${s.commercialUsable === null ? '未选' : (s.commercialUsable ? '是' : '否')} | 评语:${s.note || '无'}`);
  });
  const text = lines.join('\n');
  window.__lastT4Summary = text;
  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(text).catch(() => {});
  }
  document.getElementById('saveStatus').textContent = '📋 已复制 T4 盲评汇总';
}

function exportT4Json() {
  const p = buildT4Payload();
  const blob = new Blob([JSON.stringify(p, null, 2)], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = `q8-t4-blind-scores-${p.batchId}.json`;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
  document.getElementById('saveStatus').textContent = '⬇ 已导出 T4 评分 JSON';
}

async function initT4() {
  try {
    const r = await fetch('/api/q8-t4-scores');
    if (r.ok) {
      const data = await r.json();
      if (data.batchId) t4State.batchId = data.batchId;
      (data.samples || []).forEach(s => {
        if (s && s.anonymousId) t4State.samples[s.anonymousId] = s;
      });
    }
  } catch (_) {}
  renderT4Workbench();
}

const T5_GROUPS = [
  { id: "birthday", title: "匿名盲评对照组 A（海边生日祝福 · 4 条样本：T5-B01 ~ T5-B04）", clips: ["T5-B01", "T5-B02", "T5-B03", "T5-B04"] },
  { id: "newyear", title: "匿名盲评对照组 B（代码雨与烟花跨年 · 4 条样本：T5-N01 ~ T5-N04）", clips: ["T5-N01", "T5-N02", "T5-N03", "T5-N04"] }
];
const T5_BDAY_CLIPS = T5_GROUPS.flatMap(g => g.clips);
const T5_DIMS = [
  ["visual", "视觉设计"],
  ["motion", "动效表现"],
  ["layout", "构图层级"],
  ["narrative", "叙事情感"],
  ["av_sync", "音画同步"],
  ["wow", "整体惊艳程度"]
];
const t5State = { batchId: "q8-t5-dual-remake-20261229", samples: {}, soloClip: null, unplayable: {} };

function ensureT5Entry(cid) {
  if (!t5State.samples[cid]) {
    t5State.samples[cid] = { anonymousId: cid, scores: {}, commercialUsable: null, note: "", ratedAtUtc: null };
  }
  return t5State.samples[cid];
}

function toggleSoloAudio(cid) {
  const next = t5State.soloClip === cid ? null : cid;
  t5State.soloClip = next;
  T5_BDAY_CLIPS.forEach(id => {
    const v = document.getElementById('v-' + id);
    if (v) v.muted = (id !== next);
    const btn = document.getElementById('t5-solo-' + id);
    if (btn) {
      btn.classList.toggle('primary', id === next);
      btn.textContent = id === next ? '🔊 正在单独试听' : '🔇 单独试听音轨';
    }
  });
}

function markT5Unplayable(cid, reason) {
  t5State.unplayable[cid] = reason || '视频缺失或无法解码';
  const wrap = document.getElementById('t5-media-' + cid);
  if (wrap) {
    wrap.innerHTML = `<div class="t5-missing-err" style="padding:20px;text-align:center;color:#f87171;font-size:12px;font-weight:600">❌ ${cid} 不可播放（${reason}），禁止纳入正常评分</div>`;
  }
  const body = document.getElementById('t5-body-' + cid);
  if (body) {
    body.querySelectorAll('button, textarea').forEach(el => { el.disabled = true; });
    body.style.opacity = '0.45';
  }
}

function renderT5Workbench() {
  const host = document.getElementById('t5-bday-sets');
  if (!host || host.dataset.built === '1') {
    updateT5Controls();
    return;
  }
  host.dataset.built = '1';
  host.innerHTML = '';

  T5_GROUPS.forEach(grp => {
    const wrap = document.createElement('div');
    wrap.style.marginBottom = '26px';
    const vids = grp.clips.map(c => 'v-' + c);
    const bar = document.createElement('div');
    bar.className = 'toolbar';
    const left = document.createElement('div');
    left.className = 'toolbar-left';
    const titleEl = document.createElement('strong');
    titleEl.style.fontSize = '13px';
    titleEl.textContent = grp.title;
    left.appendChild(titleEl);

    const playBtn = document.createElement('button');
    playBtn.type = 'button';
    playBtn.className = 'btn';
    playBtn.textContent = '▶ 同步播放';
    playBtn.addEventListener('click', () => syncPlay(vids));
    left.appendChild(playBtn);

    const pauseBtn = document.createElement('button');
    pauseBtn.type = 'button';
    pauseBtn.className = 'btn';
    pauseBtn.textContent = '⏸ 暂停';
    pauseBtn.addEventListener('click', () => syncPause(vids));
    left.appendChild(pauseBtn);

    const resetBtn = document.createElement('button');
    resetBtn.type = 'button';
    resetBtn.className = 'btn';
    resetBtn.textContent = '⏮ 0.0s';
    resetBtn.addEventListener('click', () => syncReset(vids));
    left.appendChild(resetBtn);

    const scrubber = document.createElement('input');
    scrubber.type = 'range';
    scrubber.min = '0';
    scrubber.max = '20';
    scrubber.step = '0.1';
    scrubber.value = '0';
    scrubber.setAttribute('aria-label', `${grp.id} seek`);
    const timeLbl = document.createElement('span');
    timeLbl.style.cssText = 'font-size:12px;color:var(--muted);font-family:monospace';
    timeLbl.textContent = '0.0s / 20.0s';
    scrubber.addEventListener('input', () => {
      const sec = parseFloat(scrubber.value);
      syncSeek(vids, sec);
      timeLbl.textContent = `${sec.toFixed(1)}s / ${parseFloat(scrubber.max).toFixed(1)}s`;
    });
    left.appendChild(scrubber);
    left.appendChild(timeLbl);

    bar.appendChild(left);
    wrap.appendChild(bar);

    const grid = document.createElement('div');
    grid.className = 'grid-2';
    grp.clips.forEach(cid => {
      const mediaKey = cid.toLowerCase().replace('-', '_') + '.mp4';
      const card = document.createElement('div');
      card.className = 'card';
      card.dataset.clipId = cid;
      card.innerHTML = `
        <div class="card-head">
          <strong>${cid}</strong>
          <div style="display:flex;gap:8px;align-items:center">
            <button type="button" class="btn" style="padding:3px 8px;font-size:11px" id="t5-solo-${cid}">🔇 单独试听音轨</button>
            <span style="font-size:11px;color:var(--muted)">匿名盲评样本</span>
          </div>
        </div>
        <div class="media-wrap" id="t5-media-${cid}"><video id="v-${cid}" src="/media/${mediaKey}" controls muted playsinline preload="metadata"></video></div>
        <div class="card-body" id="t5-body-${cid}">
          ${T5_DIMS.map(([dk, lbl]) => `
            <div class="metric" style="margin-bottom:6px">
              <label><span>${lbl}</span><strong id="t5-val-${cid}-${dk}">-</strong></label>
              <div class="stars" id="t5-stars-${cid}-${dk}">
                ${[1,2,3,4,5].map(n => `<button type="button" class="star-btn" onclick="setT5Score('${cid}','${dk}',${n})">${n}</button>`).join('')}
              </div>
            </div>
          `).join('')}
          <div style="display:flex;gap:8px;align-items:center;margin:8px 0">
            <span style="font-size:12px;color:var(--muted)">商业可用：</span>
            <button type="button" class="btn" id="t5-comm-yes-${cid}" onclick="setT5Commercial('${cid}', true)">可用</button>
            <button type="button" class="btn" id="t5-comm-no-${cid}" onclick="setT5Commercial('${cid}', false)">不可用</button>
          </div>
          <textarea id="t5-note-${cid}" placeholder="${cid} 盲评文字评价（视觉质感、节奏、构图、音画同步、惊艳度与瑕疵）" oninput="setT5Note('${cid}', this.value)"></textarea>
        </div>`;
      grid.appendChild(card);

      const soloBtn = card.querySelector('#t5-solo-' + cid);
      if (soloBtn) soloBtn.addEventListener('click', () => toggleSoloAudio(cid));
      const vid = card.querySelector('#v-' + cid);
      if (vid) {
        vid.addEventListener('loadedmetadata', () => {
          if (vid.duration && isFinite(vid.duration) && vid.duration > parseFloat(scrubber.max)) {
            scrubber.max = vid.duration.toFixed(1);
            timeLbl.textContent = `0.0s / ${parseFloat(scrubber.max).toFixed(1)}s`;
          }
        });
        vid.addEventListener('error', () => markT5Unplayable(cid, '视频文件缺失或解码失败'));
      }
      if (state.artifactMeta && Object.prototype.hasOwnProperty.call(state.artifactMeta, mediaKey) && !state.artifactMeta[mediaKey]) {
        markT5Unplayable(cid, '文件不存在');
      }
    });
    wrap.appendChild(grid);
    host.appendChild(wrap);
  });
  updateT5Controls();
}

function setT5Score(cid, dim, val) {
  const e = ensureT5Entry(cid);
  e.scores[dim] = val;
  e.ratedAtUtc = new Date().toISOString();
  updateT5Controls();
  saveT5Scores(true);
}

function setT5Commercial(cid, usable) {
  const e = ensureT5Entry(cid);
  e.commercialUsable = usable;
  e.ratedAtUtc = new Date().toISOString();
  updateT5Controls();
  saveT5Scores(true);
}

function setT5Note(cid, text) {
  const e = ensureT5Entry(cid);
  e.note = text;
  e.ratedAtUtc = new Date().toISOString();
  saveT5Scores(true);
}

function isT5Completed() {
  return T5_BDAY_CLIPS.every(cid => {
    const e = t5State.samples[cid];
    return e && T5_DIMS.every(([dk]) => Number.isInteger(e.scores[dk]));
  });
}

function buildT5Payload() {
  const samples = T5_BDAY_CLIPS.map(cid => {
    const e = ensureT5Entry(cid);
    const mediaKey = cid.toLowerCase().replace('-', '_') + '.mp4';
    return {
      anonymousId: cid,
      scores: e.scores,
      commercialUsable: e.commercialUsable,
      note: e.note || "",
      ratedAtUtc: e.ratedAtUtc,
      videoSha256: (state.artifactMeta && state.artifactMeta[mediaKey]) || null
    };
  });
  return {
    schemaVersion: "1.0",
    batchId: t5State.batchId,
    blindAnonymous: true,
    completed: isT5Completed(),
    updatedAtUtc: new Date().toISOString(),
    samples
  };
}

function updateT5Controls() {
  T5_BDAY_CLIPS.forEach(cid => {
    const e = ensureT5Entry(cid);
    T5_DIMS.forEach(([dk]) => {
      const vEl = document.getElementById(`t5-val-${cid}-${dk}`);
      if (vEl) vEl.textContent = e.scores[dk] ? `${e.scores[dk]} / 5` : '-';
      const sEl = document.getElementById(`t5-stars-${cid}-${dk}`);
      if (sEl) {
        Array.from(sEl.children).forEach((btn, idx) => {
          btn.classList.toggle('selected', e.scores[dk] === idx + 1);
        });
      }
    });
    const yBtn = document.getElementById(`t5-comm-yes-${cid}`);
    const nBtn = document.getElementById(`t5-comm-no-${cid}`);
    if (yBtn) yBtn.classList.toggle('primary', e.commercialUsable === true);
    if (nBtn) nBtn.classList.toggle('primary', e.commercialUsable === false);
    const ta = document.getElementById(`t5-note-${cid}`);
    if (ta && document.activeElement !== ta && ta.value !== (e.note || '')) ta.value = e.note || '';
  });
}

async function saveT5Scores(silent) {
  const payload = buildT5Payload();
  try {
    await postScoreJson('/api/t5-birthday-scores', payload);
    setSaveStatus(silent ? 'T5 盲评已自动保存 ' + new Date().toLocaleTimeString() : '✅ 已保存 T5 生日模板匿名盲评', false);
  } catch (err) {
    setSaveStatus('❌ T5 生日模板保存失败（' + err.message + '）', true);
  }
}

function copyT5Summary() {
  const p = buildT5Payload();
  const lines = [`### T5 生日模板匿名盲评汇总（batchId=${p.batchId}，completed=${p.completed}）`];
  p.samples.forEach(s => {
    const sc = T5_DIMS.map(([dk, lbl]) => `${lbl}:${s.scores[dk] || '-'}`).join(' / ');
    lines.push(`- ${s.anonymousId} | ${sc} | 商业可用:${s.commercialUsable === null ? '未选' : (s.commercialUsable ? '是' : '否')} | 评语:${s.note || '无'}`);
  });
  const text = lines.join('\n');
  window.__lastT5Summary = text;
  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(text).catch(() => {});
  }
  document.getElementById('saveStatus').textContent = '📋 已复制 T5 生日模板盲评汇总';
}

function exportT5Json() {
  const p = buildT5Payload();
  const blob = new Blob([JSON.stringify(p, null, 2)], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = `q8-t5-birthday-blind-scores-${p.batchId}.json`;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
  document.getElementById('saveStatus').textContent = '⬇ 已导出 T5 生日模板评分 JSON';
}

async function initT5() {
  try {
    const r = await fetch('/api/t5-birthday-scores');
    if (r.ok) {
      const data = await r.json();
      if (data.batchId) t5State.batchId = data.batchId;
      (data.samples || []).forEach(s => {
        if (s && s.anonymousId) t5State.samples[s.anonymousId] = s;
      });
    }
  } catch (_) {}
  renderT5Workbench();
}

const T6A_CONCEPTS = [
  {
    id: "A",
    title: "方案 A：数字宇宙 · 星辰重启",
    subtitle: "COSMIC REBOOT · 28s · 126 BPM · 科幻宇宙 × 生命演化 × 超新星烟花",
    world: "深空星渊 → 轨道光环星云 → 宇宙能量奇点 → 行星地平线黎明",
    musicSummary: "Electronic Orchestral + Ambient Sci-Fi · 126 BPM · 前奏深空 Sub 呼吸，00:00 前 1.2s 全轨骤停真空呼吸，00:00 零点铜管/合成器重低音 Drop + 空间感高频粒子炸裂",
    curvePoints: "10,62 60,55 115,44 165,30 205,22 218,64 232,8 265,16 300,34 340,48",
    shots: [
      { id: "A-01", beat: 1, time: "00:00–00:04", title: "星渊唤醒 · 微观代码星尘", camera: "超微距极慢推近，浅景深光斑呼吸", director: "深空虚空中青蓝/暖金微光代码星尘由暗渐亮，如生命最初的脉冲被唤醒", audio: "深空低频 Sub 脉冲 + 晶莹星尘高频滴答" },
      { id: "A-02", beat: 2, time: "00:04–00:09", title: "年度星轨 · 记忆光带编织", camera: "360° 轨道弧线穿行，视差穿越星带", director: "代码星尘汇聚为环绕银河的双螺旋光流，承载年度关键词与高光节点", audio: "脉冲合成器 Arpeggio 渐强 + 柔和弦乐铺底" },
      { id: "A-03", beat: 3, time: "00:09–00:14", title: "引力汇聚 · 3-2-1 能量坍缩", camera: "高速螺旋推进至奇点中心，镜头微震", director: "全部星轨光流向奇点急剧坍缩，中心浮现能量立体倒计时数字 3→2→1", audio: "Taiko 战鼓心跳加速 + Riser 气压攀升" },
      { id: "A-04", beat: 4, time: "00:14–00:17", title: "星流升空 · 零点前一瞬呼吸", camera: "极速垂直仰拍追踪，冲破云顶入宇宙", director: "奇点迸发纯白金光束冲破宇宙大气层，零点前 1 秒画面凝固屏息", audio: "全轨骤停 0.8s 真空呼吸 + 极轻高频共鸣" },
      { id: "A-05", beat: 5, time: "00:17–00:23", title: "超新星烟花 · 2027 宇宙诞辰高潮", camera: "广角急速拉远 + 史诗冲击波微震", director: "零点超新星级金青紫星尘烟花席卷全屏，冲击波星环中央绽放立体 2027", audio: "00:00 史诗 Drop + 三层烟花音爆（低频胸腔感+中频绽放+高频星尘尾韵）" },
      { id: "A-06", beat: 6, time: "00:23–00:28", title: "新世界黎明 · 祝福与品牌落版", camera: "平稳滑轨拉升，俯瞰行星黎明金边", director: "烟花星尘温柔沉降为行星黎明地平线，中心澄净呈现新年祝福、日期与品牌位", audio: "温暖弦乐与钢琴尾奏渐弱，星尘余韵自然淡出" }
    ]
  },
  {
    id: "B",
    title: "方案 B：未来城市 · 零点觉醒",
    subtitle: "MIDNIGHT AWAKENING · 28s · 128 BPM · 现实感未来都会 × 航拍穿行 × 全城跨年",
    world: "雨夜霓虹街角倒影 → 摩天楼幕墙航拍 → 海湾跨年人潮 → 全城 IMAX 烟花穹顶",
    musicSummary: "Modern Festival Electronic + Cinematic Brass · 128 BPM · 电影级低音脉冲与城市环境声交织，00:00 前万人屏息心跳鼓点，零点全频段盛典 Drop + 远近空间分层烟花炮响",
    curvePoints: "10,58 60,48 115,36 165,24 205,18 218,62 232,6 265,12 300,32 340,46",
    shots: [
      { id: "B-01", beat: 1, time: "00:00–00:04", title: "雨夜街角 · 光影苏醒", camera: "低机位贴地推轨，透过湿润路面倒影抬头", director: "跨年夜细雨初歇，霓虹与代码流光在城市柏油水面苏醒并倒映整座都会", audio: "城市雨夜空间环境底噪 + 温暖模拟合成器铺垫" },
      { id: "B-02", beat: 2, time: "00:04–00:09", title: "摩天幕墙 · 城市年度光影穿行", camera: "无人机第一视角穿梭玻璃幕墙峡谷", director: "数十栋摩天楼巨幅 LED 同步点亮年度关键词流光，形成宏大纵深都市画廊", audio: "128 BPM 电子律动切入 + 呼啸空气穿行音" },
      { id: "B-03", beat: 3, time: "00:09–00:14", title: "海湾沸腾 · 探照灯与欢呼前奏", camera: "海湾长焦慢摇后仰拍探照灯矩阵", director: "滨海广场跨年人群剪影举起光点，金色探照灯光束穿透薄雾指向地标塔尖", audio: "铜管长音爬升 + 远处人群期待感氛围 + 军鼓滚奏" },
      { id: "B-04", beat: 4, time: "00:14–00:17", title: "地标塔尖 · 全城倒计时冲刺", camera: "高速垂直爬升至地标塔尖与高空代码束齐飞", director: "地标高塔巨幅 3-2-1 倒计时点亮全城，金色能量流直冲夜空引爆前一瞬", audio: "全城时钟滴答重击 + 1 秒静音吸气张力" },
      { id: "B-05", beat: 5, time: "00:17–00:23", title: "全城烟花 · IMAX 级跨年盛典高潮", camera: "IMAX 广角航拍环绕，水面倒映双倍烟花", director: "地标与海湾上空百束巨型礼花与无人机立体 2027 同框盛放，全城灯火辉煌", audio: "00:00 盛典 Drop + 真实远近分层礼花炮响与空气混响" },
      { id: "B-06", beat: 6, time: "00:23–00:28", title: "余温海湾 · 祝福与品牌落版", camera: "高空缓缓拉升定格，烟火余烬随风轻落", director: "璀璨烟火余烬映照宁静海湾天际线，画面中上方清晰落版新年祝福、日期与品牌位", audio: "大提琴与钢琴暖色调尾声，海风与零星远景烟花余音" }
    ]
  },
  {
    id: "C",
    title: "方案 C：时间档案馆 · 记忆绽放",
    subtitle: "ARCHIVE OF TOMORROW · 28s · 108→120 BPM · 东方诗意 × 黄金机械美学 × 记忆花雨",
    world: "黄铜玻璃时间档案馆 → 悬浮记忆灯笼走廊 → 穹顶星轨漩涡 → 镜湖花雨与灯海",
    musicSummary: "Neo-Classical Piano & Strings + Delicate Electronic · 108→120 BPM · 钢片琴与大提琴诉说回忆，机械怀表齿轮精准卡点倒计时，零点交响弦乐华彩盛放 + 丝绒质感金色烟花",
    curvePoints: "10,64 60,56 115,46 165,34 205,26 218,65 232,10 265,18 300,38 340,54",
    shots: [
      { id: "C-01", beat: 1, time: "00:00–00:04", title: "时间档案馆 · 温暖记忆苏醒", camera: "平稳推轨进入拱形穹顶长廊，丁达尔光束流动", director: "宏伟的黄铜与玻璃时间档案馆内，金色时光代码从古老书架与光柱中苏醒", audio: "温暖独奏钢琴 + 轻柔机械齿轮滴答声" },
      { id: "C-02", beat: 2, time: "00:04–00:09", title: "记忆灯笼 · 年度片刻悬浮长廊", camera: "优雅漂浮跟拍，穿梭于发光记忆玻璃灯笼间", director: "金色代码化作半透明水晶灯笼与浮雕关键词，承载过去一年的温暖与珍藏", audio: "大提琴温柔拉奏 + 晶莹风铃与光点微响" },
      { id: "C-03", beat: 3, time: "00:09–00:14", title: "穹顶开启 · 记忆光流冲向夜空", camera: "仰拍旋转拉升，玻璃穹顶徐徐向两侧开启", director: "所有记忆灯笼汇成金色螺旋光河，穿透开启的黄铜玻璃穹顶飞向午夜繁星", audio: "弦乐群层层叠加至 120 BPM + 穹顶机械开启宏大低鸣" },
      { id: "C-04", beat: 4, time: "00:14–00:17", title: "天文钟楼 · 零点前屏息瞬间", camera: "特写缓慢推进至金色天文钟指针重合瞬间", director: "巨型天文钟指针逼近 XII，金色星环与倒计时 3-2-1 交织，钟声敲响前一秒屏息", audio: "古老钟摆最后三声重击 + 1 秒静谧空气呼吸" },
      { id: "C-05", beat: 5, time: "00:17–00:23", title: "镜湖花雨 · 记忆绽放 2027 高潮", camera: "镜面湖岸大广角慢推，天水镜像对称盛放", director: "所有记忆化作漫天柳叶金与樱绯花雨烟花，镜湖完美倒映星空与 2027 璀璨字样", audio: "00:00 交响弦乐华彩 Drop + 丝绒质地礼花绽放与流金沙沙声" },
      { id: "C-06", beat: 6, time: "00:23–00:28", title: "星灯映湖 · 温暖祝福落版", camera: "低空水平轻移，水面漂浮温暖河灯与星屑", director: "满湖星灯与花雨余光映照宁静夜色，画面中央雅致呈现新年祝福、日期与品牌位", audio: "钢琴高音区清澈收尾，余韵悠长温柔渐隐" }
    ]
  }
];
const T6A_ALL_SHOTS = T6A_CONCEPTS.flatMap(c => c.shots.map(s => ({ ...s, concept: c.id, conceptTitle: c.title })));
const t6aState = {
  batchId: "q8-t6a-newyear-storyboards-20261229",
  finalDecision: null,
  finalNote: "",
  concepts: { A: { score: null, note: "" }, B: { score: null, note: "" }, C: { score: null, note: "" } },
  shots: {},
  lightboxItems: [],
  lightboxIdx: 0
};

function ensureT6AShot(sid) {
  if (!t6aState.shots[sid]) {
    t6aState.shots[sid] = { score: null, note: "", ratedAtUtc: null };
  }
  return t6aState.shots[sid];
}

function renderCurveSvg(points, color) {
  return `<svg viewBox="0 0 350 74" style="width:100%;height:74px;display:block">
    <line x1="10" y1="66" x2="340" y2="66" stroke="#2a3142" stroke-width="1"/>
    <line x1="218" y1="6" x2="218" y2="66" stroke="#f59e0b" stroke-dasharray="3,3" stroke-width="1"/>
    <line x1="232" y1="6" x2="232" y2="66" stroke="#ef4444" stroke-dasharray="3,3" stroke-width="1"/>
    <polyline fill="none" stroke="${color}" stroke-width="2.5" stroke-linejoin="round" points="${points}"/>
    <text x="12" y="13" fill="#98a2b3" font-size="9">0s 开场</text>
    <text x="155" y="13" fill="#98a2b3" font-size="9">倒计时</text>
    <text x="200" y="72" fill="#f59e0b" font-size="8.5">屏息</text>
    <text x="234" y="13" fill="#f87171" font-size="9">00:00 Drop</text>
    <text x="308" y="13" fill="#98a2b3" font-size="9">28s 尾声</text>
  </svg>`;
}

function openT6ALightbox(items, idx) {
  t6aState.lightboxItems = items;
  t6aState.lightboxIdx = Math.max(0, Math.min(idx, items.length - 1));
  updateT6ALightbox();
  const lb = document.getElementById('t6a-lightbox');
  if (lb) lb.classList.add('open');
}

function closeT6ALightbox() {
  const lb = document.getElementById('t6a-lightbox');
  if (lb) lb.classList.remove('open');
}

function stepT6ALightbox(delta) {
  if (!t6aState.lightboxItems.length) return;
  t6aState.lightboxIdx = (t6aState.lightboxIdx + delta + t6aState.lightboxItems.length) % t6aState.lightboxItems.length;
  updateT6ALightbox();
}

function updateT6ALightbox() {
  const item = t6aState.lightboxItems[t6aState.lightboxIdx];
  if (!item) return;
  document.getElementById('t6a-lb-title').textContent = `${item.title}（${t6aState.lightboxIdx + 1} / ${t6aState.lightboxItems.length}）`;
  document.getElementById('t6a-lb-img').src = item.src;
  document.getElementById('t6a-lb-caption').innerHTML = item.caption || '';
}

document.addEventListener('keydown', (e) => {
  const lb = document.getElementById('t6a-lightbox');
  if (!lb || !lb.classList.contains('open')) return;
  if (e.key === 'Escape') closeT6ALightbox();
  if (e.key === 'ArrowLeft') stepT6ALightbox(-1);
  if (e.key === 'ArrowRight') stepT6ALightbox(1);
});

function switchT6AView(viewId, btn) {
  document.querySelectorAll('.t6a-subview').forEach(el => el.classList.remove('active'));
  document.querySelectorAll('.t6a-subnav .tab').forEach(el => el.classList.remove('active'));
  const target = document.getElementById('t6a-view-' + viewId);
  if (target) target.classList.add('active');
  if (btn) btn.classList.add('active');
}

function setT6ADecision(val) {
  t6aState.finalDecision = val;
  updateT6AControls();
  saveT6AScores(true);
}

function setT6AFinalNote(val) {
  t6aState.finalNote = val;
  saveT6AScores(true);
}

function setT6AConceptScore(cid, val) {
  t6aState.concepts[cid].score = val;
  updateT6AControls();
  saveT6AScores(true);
}

function setT6AConceptNote(cid, val) {
  t6aState.concepts[cid].note = val;
  saveT6AScores(true);
}

function setT6AShotScore(sid, val) {
  const e = ensureT6AShot(sid);
  e.score = val;
  e.ratedAtUtc = new Date().toISOString();
  updateT6AControls();
  saveT6AScores(true);
}

function setT6AShotNote(sid, val) {
  const e = ensureT6AShot(sid);
  e.note = val;
  e.ratedAtUtc = new Date().toISOString();
  saveT6AScores(true);
}

function t6aShotMediaKey(sid) {
  return 't6a_' + sid.replace('-', '_') + '.png';
}

function attachT6AImgFallback(imgEl, sid) {
  if (!imgEl) return;
  imgEl.addEventListener('error', () => {
    const p = imgEl.parentElement;
    if (p) {
      p.innerHTML = `<div style="padding:20px;text-align:center;color:#f87171;font-size:12px;line-height:1.6">⚠️ ${sid} 本轮未出图（上游临时 502，已达调用上限并严格停止）</div>`;
    }
  });
}

function renderT6AWorkbench() {
  const ovHost = document.getElementById('t6a-view-overview');
  const stHost = document.getElementById('t6a-view-strips');
  const btHost = document.getElementById('t6a-view-beats');
  const clHost = document.getElementById('t6a-view-climax');
  if (!ovHost || ovHost.dataset.built === '1') {
    updateT6AControls();
    return;
  }
  ovHost.dataset.built = '1';

  const allLightboxShots = T6A_ALL_SHOTS.map(s => ({
    title: `${s.id} · ${s.title} (${s.time})`,
    src: `/media/${t6aShotMediaKey(s.id)}`,
    caption: `<strong>所属方案：</strong>${s.conceptTitle}<br><strong>镜头调度：</strong>${s.camera}<br><strong>导演说明：</strong>${s.director}<br><strong>音乐/音效锚点：</strong>${s.audio}`
  }));
  const overviewItems = T6A_CONCEPTS.map(c => ({
    title: `${c.title} · 六镜分镜总览图`,
    src: `/media/t6a_overview_${c.id}.png`,
    caption: `<strong>世界观：</strong>${c.world}<br><strong>音乐方案：</strong>${c.musicSummary}`
  }));

  // 1. Overview View
  const ovGrid = document.createElement('div');
  ovGrid.className = 'grid-3';
  const colors = { A: '#38bdf8', B: '#f59e0b', C: '#f472b6' };
  T6A_CONCEPTS.forEach((c, cIdx) => {
    const card = document.createElement('div');
    card.className = 'card';
    card.innerHTML = `
      <div class="card-head"><strong>${c.title}</strong><span class="badge">6 镜 · 28s</span></div>
      <div class="media-wrap"><img class="t6a-thumb" src="/media/t6a_overview_${c.id}.png" alt="${c.title} 总览图" /></div>
      <div class="card-body">
        <div class="t6a-meta-list">
          <div><strong>风格定位：</strong>${c.subtitle}</div>
          <div><strong>空间场景演进：</strong>${c.world}</div>
          <div><strong>原创音乐设计：</strong>${c.musicSummary}</div>
        </div>
        <div class="t6a-curve-box">
          <div style="font-size:11px;color:var(--muted);margin-bottom:4px">音乐情绪能量曲线（0s → 28s）</div>
          ${renderCurveSvg(c.curvePoints, colors[c.id])}
        </div>
        <div class="metric" style="margin-top:10px">
          <label><span>整套方案综合评分（1～5 分）</span><strong id="t6a-concept-val-${c.id}">-</strong></label>
          <div class="stars" id="t6a-concept-stars-${c.id}">
            ${[1,2,3,4,5].map(n => `<button type="button" class="star-btn" onclick="setT6AConceptScore('${c.id}',${n})">${n}</button>`).join('')}
          </div>
        </div>
        <textarea id="t6a-concept-note-${c.id}" placeholder="填写对方案 ${c.id} 整体世界观、视觉冲击力、音乐节奏和可落地性的评价..." oninput="setT6AConceptNote('${c.id}', this.value)"></textarea>
      </div>`;
    card.querySelector('img').addEventListener('click', () => openT6ALightbox(overviewItems, cIdx));
    ovGrid.appendChild(card);
  });
  ovHost.appendChild(ovGrid);

  // 2. Chronological Strips View (18 shots grouped by A / B / C)
  T6A_CONCEPTS.forEach((c) => {
    const box = document.createElement('div');
    box.className = 'score-box';
    box.style.marginBottom = '18px';
    box.innerHTML = `<h3>${c.title} · 6 镜时间线逐镜评审（${c.subtitle}）</h3>`;
    const grid = document.createElement('div');
    grid.className = 'grid-3';
    c.shots.forEach((s) => {
      const globalIdx = T6A_ALL_SHOTS.findIndex(x => x.id === s.id);
      const card = document.createElement('div');
      card.className = 'card';
      card.innerHTML = `
        <div class="card-head"><strong>${s.id} · ${s.title}</strong><span class="badge">${s.time}</span></div>
        <div class="media-wrap"><img class="t6a-thumb" src="/media/${t6aShotMediaKey(s.id)}" alt="${s.id}" /></div>
        <div class="card-body">
          <div class="t6a-meta-list">
            <div><strong>镜头运动：</strong>${s.camera}</div>
            <div><strong>导演说明：</strong>${s.director}</div>
            <div><strong>声画锚点：</strong>${s.audio}</div>
          </div>
          <div class="metric">
            <label><span>单镜评分</span><strong id="t6a-shot-val-${s.id}">-</strong></label>
            <div class="stars" id="t6a-shot-stars-${s.id}">
              ${[1,2,3,4,5].map(n => `<button type="button" class="star-btn" onclick="setT6AShotScore('${s.id}',${n})">${n}</button>`).join('')}
            </div>
          </div>
          <textarea id="t6a-shot-note-${s.id}" style="min-height:52px" placeholder="${s.id} 单镜评语..." oninput="setT6AShotNote('${s.id}', this.value)"></textarea>
        </div>`;
      const imgEl = card.querySelector('img');
      attachT6AImgFallback(imgEl, s.id);
      imgEl.addEventListener('click', () => openT6ALightbox(allLightboxShots, globalIdx));
      grid.appendChild(card);
    });
    box.appendChild(grid);
    stHost.appendChild(box);
  });

  // 3. Cross-Concept Comparison by Narrative Stage (Beats 1..6)
  const beatLabels = [
    "Beat 1 · 00:00–00:04 · 世界观建立与视觉钩子",
    "Beat 2 · 00:04–00:09 · 代码光影与年度记忆展开",
    "Beat 3 · 00:09–00:14 · 情绪蓄势与倒计时前奏",
    "Beat 4 · 00:14–00:17 · 零点前屏息与冲顶瞬间",
    "Beat 5 · 00:17–00:23 · 零点高潮烟花与 2027 揭晓",
    "Beat 6 · 00:23–00:28 · 余温祝福、日期与品牌落版"
  ];
  for (let b = 1; b <= 6; b++) {
    const box = document.createElement('div');
    box.className = 'score-box';
    box.style.marginBottom = '16px';
    box.innerHTML = `<h3>${beatLabels[b - 1]}</h3>`;
    const grid = document.createElement('div');
    grid.className = 'grid-3';
    T6A_CONCEPTS.forEach(c => {
      const s = c.shots[b - 1];
      const globalIdx = T6A_ALL_SHOTS.findIndex(x => x.id === s.id);
      const card = document.createElement('div');
      card.className = 'card';
      card.innerHTML = `
        <div class="card-head"><strong>${s.id} · ${s.title}</strong><span class="badge">方案 ${c.id}</span></div>
        <div class="media-wrap"><img class="t6a-thumb" src="/media/${t6aShotMediaKey(s.id)}" alt="${s.id}" /></div>
        <div class="card-body"><div class="t6a-meta-list"><strong>镜头：</strong>${s.camera}<br><strong>说明：</strong>${s.director}</div></div>`;
      const imgEl = card.querySelector('img');
      attachT6AImgFallback(imgEl, s.id);
      imgEl.addEventListener('click', () => openT6ALightbox(allLightboxShots, globalIdx));
      grid.appendChild(card);
    });
    box.appendChild(grid);
    btHost.appendChild(box);
  }

  // 4. Dedicated Climax Comparison (A-05 vs B-05 vs C-05)
  const clBox = document.createElement('div');
  clBox.className = 'score-box';
  clBox.innerHTML = `<h3>高潮镜头专项对照（00:17–00:23 · 00:00 零点烟花 + 2027 揭晓）</h3>`;
  const clGrid = document.createElement('div');
  clGrid.className = 'grid-3';
  T6A_CONCEPTS.forEach(c => {
    const s = c.shots[4];
    const globalIdx = T6A_ALL_SHOTS.findIndex(x => x.id === s.id);
    const card = document.createElement('div');
    card.className = 'card';
    card.innerHTML = `
      <div class="card-head"><strong>${s.id} · ${s.title}</strong><span class="badge">${c.title}</span></div>
      <div class="media-wrap"><img class="t6a-thumb" src="/media/${t6aShotMediaKey(s.id)}" alt="${s.id}" /></div>
      <div class="card-body">
        <div class="t6a-meta-list">
          <div><strong>镜头调度：</strong>${s.camera}</div>
          <div><strong>高潮设计：</strong>${s.director}</div>
          <div><strong>00:00 音乐 Drop & 烟花声效：</strong>${s.audio}</div>
        </div>
      </div>`;
    const imgEl = card.querySelector('img');
    attachT6AImgFallback(imgEl, s.id);
    imgEl.addEventListener('click', () => openT6ALightbox(allLightboxShots, globalIdx));
    clGrid.appendChild(card);
  });
  clBox.appendChild(clGrid);
  clHost.appendChild(clBox);

  updateT6AControls();
}

function updateT6AControls() {
  document.querySelectorAll('.t6a-dec-btn').forEach(btn => {
    btn.classList.toggle('primary', t6aState.finalDecision === btn.dataset.val);
  });
  const fNote = document.getElementById('t6a-final-note');
  if (fNote && document.activeElement !== fNote && fNote.value !== (t6aState.finalNote || '')) {
    fNote.value = t6aState.finalNote || '';
  }
  ['A', 'B', 'C'].forEach(cid => {
    const ce = t6aState.concepts[cid];
    const vEl = document.getElementById(`t6a-concept-val-${cid}`);
    if (vEl) vEl.textContent = ce.score ? `${ce.score} / 5` : '-';
    const sEl = document.getElementById(`t6a-concept-stars-${cid}`);
    if (sEl) {
      Array.from(sEl.children).forEach((btn, idx) => btn.classList.toggle('selected', ce.score === idx + 1));
    }
    const ta = document.getElementById(`t6a-concept-note-${cid}`);
    if (ta && document.activeElement !== ta && ta.value !== (ce.note || '')) ta.value = ce.note || '';
  });
  T6A_ALL_SHOTS.forEach(s => {
    const e = ensureT6AShot(s.id);
    const vEl = document.getElementById(`t6a-shot-val-${s.id}`);
    if (vEl) vEl.textContent = e.score ? `${e.score} / 5` : '-';
    const sEl = document.getElementById(`t6a-shot-stars-${s.id}`);
    if (sEl) {
      Array.from(sEl.children).forEach((btn, idx) => btn.classList.toggle('selected', e.score === idx + 1));
    }
    const ta = document.getElementById(`t6a-shot-note-${s.id}`);
    if (ta && document.activeElement !== ta && ta.value !== (e.note || '')) ta.value = e.note || '';
  });
}

function buildT6APayload() {
  const concepts = {};
  ['A', 'B', 'C'].forEach(cid => {
    concepts[cid] = {
      score: t6aState.concepts[cid].score || null,
      note: t6aState.concepts[cid].note || "",
      overviewSha256: (state.artifactMeta && state.artifactMeta[`t6a_overview_${cid}.png`]) || null
    };
  });
  const shots = T6A_ALL_SHOTS.map(s => {
    const e = ensureT6AShot(s.id);
    return {
      shotId: s.id,
      concept: s.concept,
      beat: s.beat,
      score: e.score || null,
      note: e.note || "",
      ratedAtUtc: e.ratedAtUtc,
      sha256: (state.artifactMeta && state.artifactMeta[t6aShotMediaKey(s.id)]) || null
    };
  });
  const completed = Boolean(t6aState.finalDecision) && ['A', 'B', 'C'].every(cid => Number.isInteger(concepts[cid].score));
  return {
    schemaVersion: "1.0",
    batchId: t6aState.batchId,
    reviewType: "t6a_creative_storyboard_selection",
    finalDecision: t6aState.finalDecision,
    finalNote: t6aState.finalNote || "",
    concepts,
    shots,
    completed,
    updatedAtUtc: new Date().toISOString()
  };
}

async function saveT6AScores(silent) {
  const payload = buildT6APayload();
  try {
    await postScoreJson('/api/t6a-scores', payload);
    setSaveStatus(silent ? 'T6-A 分镜评审已自动保存 ' + new Date().toLocaleTimeString() : '✅ 已保存 T6-A 分镜评审', false);
  } catch (err) {
    setSaveStatus('❌ T6-A 分镜评审保存失败（' + err.message + '）', true);
  }
}

function copyT6ASummary() {
  const p = buildT6APayload();
  const lines = [
    `### T6-A 跨年代码雨与烟花 · 三套创意分镜评审汇总（batchId=${p.batchId}）`,
    `- 最终方向拍板：${p.finalDecision || '未选定'}`,
    `- 总体意见：${p.finalNote || '无'}`,
    `- 方案 A（数字宇宙 · 星辰重启）：${p.concepts.A.score || '-'}/5 | 评语：${p.concepts.A.note || '无'}`,
    `- 方案 B（未来城市 · 零点觉醒）：${p.concepts.B.score || '-'}/5 | 评语：${p.concepts.B.note || '无'}`,
    `- 方案 C（时间档案馆 · 记忆绽放）：${p.concepts.C.score || '-'}/5 | 评语：${p.concepts.C.note || '无'}`
  ];
  const ratedShots = p.shots.filter(s => s.score || s.note);
  if (ratedShots.length) {
    lines.push('#### 单镜评分与备注');
    ratedShots.forEach(s => lines.push(`- ${s.shotId}: ${s.score || '-'}/5 | ${s.note || '无'}`));
  }
  const text = lines.join('\n');
  window.__lastT6ASummary = text;
  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(text).catch(() => {});
  }
  setSaveStatus('📋 已复制 T6-A 分镜评审汇总', false);
}

function exportT6AJson() {
  const p = buildT6APayload();
  downloadJsonFile(`q8-t6a-storyboard-review-scores-${p.batchId}.json`, p);
  setSaveStatus('⬇ 已导出 T6-A 分镜评分 JSON', false);
}

async function initT6A() {
  try {
    const r = await fetch('/api/t6a-scores');
    if (r.ok) {
      const data = await r.json();
      if (data.batchId) t6aState.batchId = data.batchId;
      if (data.finalDecision) t6aState.finalDecision = data.finalDecision;
      if (typeof data.finalNote === 'string') t6aState.finalNote = data.finalNote;
      if (data.concepts) {
        ['A', 'B', 'C'].forEach(cid => {
          if (data.concepts[cid]) {
            t6aState.concepts[cid].score = data.concepts[cid].score || null;
            t6aState.concepts[cid].note = data.concepts[cid].note || "";
          }
        });
      }
      (data.shots || []).forEach(s => {
        if (s && s.shotId) t6aState.shots[s.shotId] = { score: s.score || null, note: s.note || "", ratedAtUtc: s.ratedAtUtc || null };
      });
    }
  } catch (_) {}
  renderT6AWorkbench();
}

const T6B0_CLIPS = ["T6B0-P01", "T6B0-P02", "T6B0-P03"];
const T6B0_DIMS = [
  ["visual_impact", "视觉冲击"],
  ["motion_continuity", "动效连续性"],
  ["spatial_depth", "空间感"],
  ["climax_intensity", "高潮强度"],
  ["narrative_causality", "叙事因果"],
  ["tech_credibility", "技术可信度"]
];
const T6B0_JUMP_TIMES = [
  [0.0, "0.0s 建立空间"],
  [1.0, "1.0s 累积运动"],
  [2.5, "2.5s 倒计时临界"],
  [3.2, "3.2s 高潮爆发"],
  [4.5, "4.5s 余韵落点"],
  [5.0, "5.0s 尾帧"]
];
const t6b0State = {
  batchId: "q8-t6b0-climax-prototypes-20261229",
  finalDecision: null,
  finalNote: "",
  samples: {},
  soloClip: null
};

function ensureT6B0Entry(cid) {
  if (!t6b0State.samples[cid]) {
    t6b0State.samples[cid] = { anonymousId: cid, scores: {}, note: "", ratedAtUtc: null };
  }
  return t6b0State.samples[cid];
}

function toggleT6B0Solo(cid) {
  const next = t6b0State.soloClip === cid ? null : cid;
  t6b0State.soloClip = next;
  T6B0_CLIPS.forEach(id => {
    const v = document.getElementById('v-' + id);
    if (v) v.muted = (id !== next);
    const btn = document.getElementById('t6b0-solo-' + id);
    if (btn) {
      btn.classList.toggle('primary', id === next);
      btn.textContent = id === next ? '🔊 正在单独试听' : '🔇 单独试听音轨';
    }
  });
}

function renderT6B0Workbench() {
  const host = document.getElementById('t6b0-stage');
  if (!host || host.dataset.built === '1') {
    updateT6B0Controls();
    return;
  }
  host.dataset.built = '1';
  host.innerHTML = '';

  const vids = T6B0_CLIPS.map(c => 'v-' + c);
  const bar = document.createElement('div');
  bar.className = 'toolbar';
  const left = document.createElement('div');
  left.className = 'toolbar-left';

  const playBtn = document.createElement('button');
  playBtn.type = 'button'; playBtn.className = 'btn'; playBtn.textContent = '▶ 三路同步播放';
  playBtn.addEventListener('click', () => syncPlay(vids));
  left.appendChild(playBtn);

  const pauseBtn = document.createElement('button');
  pauseBtn.type = 'button'; pauseBtn.className = 'btn'; pauseBtn.textContent = '⏸ 同步暂停';
  pauseBtn.addEventListener('click', () => syncPause(vids));
  left.appendChild(pauseBtn);

  const resetBtn = document.createElement('button');
  resetBtn.type = 'button'; resetBtn.className = 'btn'; resetBtn.textContent = '⏮ 回到 0.0s';
  resetBtn.addEventListener('click', () => { syncReset(vids); scrubber.value = '0'; timeLbl.textContent = '0.0s / 5.0s'; });
  left.appendChild(resetBtn);

  const scrubber = document.createElement('input');
  scrubber.type = 'range'; scrubber.min = '0'; scrubber.max = '5'; scrubber.step = '0.05'; scrubber.value = '0';
  scrubber.setAttribute('aria-label', 't6b0 seek');
  const timeLbl = document.createElement('span');
  timeLbl.style.cssText = 'font-size:12px;color:var(--muted);font-family:monospace';
  timeLbl.textContent = '0.0s / 5.0s';
  scrubber.addEventListener('input', () => {
    const sec = parseFloat(scrubber.value);
    syncSeek(vids, sec);
    timeLbl.textContent = `${sec.toFixed(1)}s / 5.0s`;
  });
  left.appendChild(scrubber);
  left.appendChild(timeLbl);

  bar.appendChild(left);
  host.appendChild(bar);

  // Quick key-timestamp jump bar
  const jumpBar = document.createElement('div');
  jumpBar.className = 'toolbar';
  const jumpLeft = document.createElement('div');
  jumpLeft.className = 'toolbar-left';
  const jLabel = document.createElement('span');
  jLabel.style.cssText = 'font-size:12px;color:var(--muted)';
  jLabel.textContent = '关键时间点快速跳转：';
  jumpLeft.appendChild(jLabel);
  T6B0_JUMP_TIMES.forEach(([sec, label]) => {
    const jb = document.createElement('button');
    jb.type = 'button'; jb.className = 'btn'; jb.style.cssText = 'padding:4px 9px;font-size:12px';
    jb.textContent = label;
    jb.addEventListener('click', () => {
      syncPause(vids);
      syncSeek(vids, sec);
      scrubber.value = String(sec);
      timeLbl.textContent = `${sec.toFixed(1)}s / 5.0s`;
    });
    jumpLeft.appendChild(jb);
  });
  jumpBar.appendChild(jumpLeft);
  host.appendChild(jumpBar);

  const grid = document.createElement('div');
  grid.className = 'grid-3';
  T6B0_CLIPS.forEach(cid => {
    const mediaKey = cid.toLowerCase().replace('-', '_') + '.mp4';
    const card = document.createElement('div');
    card.className = 'card';
    card.dataset.clipId = cid;
    card.innerHTML = `
      <div class="card-head">
        <strong>${cid}</strong>
        <div style="display:flex;gap:8px;align-items:center">
          <button type="button" class="btn" style="padding:3px 8px;font-size:11px" id="t6b0-solo-${cid}">🔇 单独试听音轨</button>
          <span class="badge">匿名 5s 原型</span>
        </div>
      </div>
      <div class="media-wrap"><video id="v-${cid}" src="/media/${mediaKey}" controls muted loop playsinline preload="metadata"></video></div>
      <div class="card-body">
        ${T6B0_DIMS.map(([dk, lbl]) => `
          <div class="metric" style="margin-bottom:6px">
            <label><span>${lbl}</span><strong id="t6b0-val-${cid}-${dk}">-</strong></label>
            <div class="stars" id="t6b0-stars-${cid}-${dk}">
              ${[1,2,3,4,5].map(n => `<button type="button" class="star-btn" onclick="setT6B0Score('${cid}','${dk}',${n})">${n}</button>`).join('')}
            </div>
          </div>
        `).join('')}
        <textarea id="t6b0-note-${cid}" placeholder="${cid} 匿名评价（是否像真实连续动效、镜头/粒子因果、高潮震撼度、瑕玷）" oninput="setT6B0Note('${cid}', this.value)"></textarea>
      </div>`;
    grid.appendChild(card);
    const soloBtn = card.querySelector('#t6b0-solo-' + cid);
    if (soloBtn) soloBtn.addEventListener('click', () => toggleT6B0Solo(cid));
  });
  host.appendChild(grid);
  updateT6B0Controls();
}

function setT6B0Decision(val) {
  t6b0State.finalDecision = val;
  updateT6B0Controls();
  saveT6B0Scores(true);
}

function setT6B0FinalNote(val) {
  t6b0State.finalNote = val;
  saveT6B0Scores(true);
}

function setT6B0Score(cid, dim, val) {
  const e = ensureT6B0Entry(cid);
  e.scores[dim] = val;
  e.ratedAtUtc = new Date().toISOString();
  updateT6B0Controls();
  saveT6B0Scores(true);
}

function setT6B0Note(cid, val) {
  const e = ensureT6B0Entry(cid);
  e.note = val;
  e.ratedAtUtc = new Date().toISOString();
  saveT6B0Scores(true);
}

function updateT6B0Controls() {
  document.querySelectorAll('.t6b0-dec-btn').forEach(btn => {
    btn.classList.toggle('primary', t6b0State.finalDecision === btn.dataset.val);
  });
  const fNote = document.getElementById('t6b0-final-note');
  if (fNote && document.activeElement !== fNote && fNote.value !== (t6b0State.finalNote || '')) {
    fNote.value = t6b0State.finalNote || '';
  }
  T6B0_CLIPS.forEach(cid => {
    const e = ensureT6B0Entry(cid);
    T6B0_DIMS.forEach(([dk]) => {
      const vEl = document.getElementById(`t6b0-val-${cid}-${dk}`);
      if (vEl) vEl.textContent = e.scores[dk] ? `${e.scores[dk]} / 5` : '-';
      const sEl = document.getElementById(`t6b0-stars-${cid}-${dk}`);
      if (sEl) {
        Array.from(sEl.children).forEach((btn, idx) => btn.classList.toggle('selected', e.scores[dk] === idx + 1));
      }
    });
    const ta = document.getElementById(`t6b0-note-${cid}`);
    if (ta && document.activeElement !== ta && ta.value !== (e.note || '')) ta.value = e.note || '';
  });
}

function buildT6B0Payload() {
  const samples = T6B0_CLIPS.map(cid => {
    const e = ensureT6B0Entry(cid);
    const mediaKey = cid.toLowerCase().replace('-', '_') + '.mp4';
    return {
      anonymousId: cid,
      scores: e.scores,
      note: e.note || "",
      ratedAtUtc: e.ratedAtUtc,
      videoSha256: (state.artifactMeta && state.artifactMeta[mediaKey]) || null
    };
  });
  const allRated = samples.every(s => T6B0_DIMS.every(([dk]) => Number.isInteger(s.scores[dk])));
  return {
    schemaVersion: "1.0",
    batchId: t6b0State.batchId,
    reviewType: "t6b0_5s_climax_prototype_blind_review",
    blindAnonymous: true,
    finalDecision: t6b0State.finalDecision,
    finalNote: t6b0State.finalNote || "",
    samples,
    completed: Boolean(t6b0State.finalDecision) && allRated,
    updatedAtUtc: new Date().toISOString()
  };
}

async function saveT6B0Scores(silent) {
  try {
    await postScoreJson('/api/t6b0-scores', buildT6B0Payload());
    setSaveStatus(silent ? 'T6-B0 盲评已自动保存 ' + new Date().toLocaleTimeString() : '✅ 已保存 T6-B0 五秒原型匿名盲评', false);
  } catch (err) {
    setSaveStatus('❌ T6-B0 盲评保存失败（' + err.message + '）', true);
  }
}

function copyT6B0Summary() {
  const p = buildT6B0Payload();
  const lines = [
    `### T6-B0 三套五秒高潮原型匿名盲评汇总（batchId=${p.batchId}，completed=${p.completed}）`,
    `- 最终拍板：${p.finalDecision || '未选定'}`,
    `- 总体意见：${p.finalNote || '无'}`
  ];
  p.samples.forEach(s => {
    const sc = T6B0_DIMS.map(([dk, lbl]) => `${lbl}:${s.scores[dk] || '-'}`).join(' / ');
    lines.push(`- ${s.anonymousId} | ${sc} | 评语:${s.note || '无'}`);
  });
  const text = lines.join('\n');
  window.__lastT6B0Summary = text;
  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(text).catch(() => {});
  }
  setSaveStatus('📋 已复制 T6-B0 匿名盲评汇总', false);
}

function exportT6B0Json() {
  const p = buildT6B0Payload();
  downloadJsonFile(`q8-t6b0-prototype-blind-scores-${p.batchId}.json`, p);
  setSaveStatus('⬇ 已导出 T6-B0 盲评评分 JSON', false);
}

async function initT6B0() {
  try {
    const r = await fetch('/api/t6b0-scores');
    if (r.ok) {
      const data = await r.json();
      if (data.batchId) t6b0State.batchId = data.batchId;
      if (data.finalDecision) t6b0State.finalDecision = data.finalDecision;
      if (typeof data.finalNote === 'string') t6b0State.finalNote = data.finalNote;
      (data.samples || []).forEach(s => {
        if (s && s.anonymousId) t6b0State.samples[s.anonymousId] = s;
      });
    }
  } catch (_) {}
  renderT6B0Workbench();
}

const T7_DIMS = [
  ["visual_texture", "视觉质感（门槛 ≥ 4/5）"],
  ["motion_craft", "动效表现（门槛 ≥ 4/5）"],
  ["camera_composition", "镜头与构图（门槛 ≥ 4/5）"],
  ["narrative_progression", "叙事推进（门槛 ≥ 4/5）"],
  ["emotional_tension", "情绪张力（门槛 ≥ 4/5）"],
  ["av_sync", "音画效果（门槛 ≥ 4/5）"]
];
const T7_SHOT_JUMPS = [
  [0.0, "0.0s S01 代码雨与打字"],
  [2.5, "2.5s S02 星光坠落"],
  [3.2, "3.2s S02 涟漪撞击"],
  [5.0, "5.0s S03 年度关键词"],
  [8.6, "8.6s S04 倒计时 1"],
  [10.0, "10.0s S05 粒子升空"],
  [14.4, "14.4s S06 烟花主高潮"],
  [16.8, "16.8s S07 粒子 2027"],
  [19.5, "19.5s S08 多祝福落版"]
];
const t7State = {
  batchId: "q8-t7-v31-reference-rebuild-20261229",
  scores: {},
  commercialUsable: null,
  note: "",
  soloClip: null
};

function toggleT7Solo(id) {
  const next = t7State.soloClip === id ? null : id;
  t7State.soloClip = next;
  ['v-t7-16-9', 'v-t7-9-16'].forEach(vid => {
    const el = document.getElementById(vid);
    if (el) el.muted = (vid !== next);
    const btn = document.getElementById('solo-' + vid);
    if (btn) {
      btn.classList.toggle('primary', vid === next);
      btn.textContent = vid === next ? '🔊 正在试听音轨' : '🔇 单独试听音轨';
    }
  });
}

function muteAllT7() {
  t7State.soloClip = null;
  ['v-t7-16-9', 'v-t7-9-16'].forEach(vid => {
    const el = document.getElementById(vid);
    if (el) el.muted = true;
    const btn = document.getElementById('solo-' + vid);
    if (btn) {
      btn.classList.remove('primary');
      btn.textContent = '🔇 单独试听音轨';
    }
  });
  setSaveStatus('🔇 已切换为全部静音审片模式（隔离音频仅看视觉）', false);
}

function renderT7Workbench() {
  const host = document.getElementById('t7-stage');
  if (!host || host.dataset.built === '1') {
    updateT7Controls();
    return;
  }
  host.dataset.built = '1';
  host.innerHTML = '';

  const vids = ['v-t7-16-9', 'v-t7-9-16'];
  const bar = document.createElement('div');
  bar.className = 'toolbar';
  const left = document.createElement('div');
  left.className = 'toolbar-left';

  const pBtn = document.createElement('button');
  pBtn.type = 'button'; pBtn.className = 'btn'; pBtn.textContent = '▶ 横竖屏同步播放';
  pBtn.addEventListener('click', () => syncPlay(vids));
  left.appendChild(pBtn);

  const paBtn = document.createElement('button');
  paBtn.type = 'button'; paBtn.className = 'btn'; paBtn.textContent = '⏸ 同步暂停';
  paBtn.addEventListener('click', () => syncPause(vids));
  left.appendChild(paBtn);

  const rBtn = document.createElement('button');
  rBtn.type = 'button'; rBtn.className = 'btn'; rBtn.textContent = '⏮ 0.0s';
  rBtn.addEventListener('click', () => { syncReset(vids); scrubber.value = '0'; tLbl.textContent = '0.0s / 20.0s'; });
  left.appendChild(rBtn);

  const scrubber = document.createElement('input');
  scrubber.type = 'range'; scrubber.min = '0'; scrubber.max = '20'; scrubber.step = '0.1'; scrubber.value = '0';
  const tLbl = document.createElement('span');
  tLbl.style.cssText = 'font-size:12px;color:var(--muted);font-family:monospace';
  tLbl.textContent = '0.0s / 20.0s';
  scrubber.addEventListener('input', () => {
    const s = parseFloat(scrubber.value);
    syncSeek(vids, s);
    tLbl.textContent = `${s.toFixed(1)}s / 20.0s`;
  });
  left.appendChild(scrubber);
  left.appendChild(tLbl);
  bar.appendChild(left);
  host.appendChild(bar);

  const jBar = document.createElement('div');
  jBar.className = 'toolbar';
  const jLeft = document.createElement('div');
  jLeft.className = 'toolbar-left';
  T7_SHOT_JUMPS.forEach(([sec, lbl]) => {
    const b = document.createElement('button');
    b.type = 'button'; b.className = 'btn'; b.style.cssText = 'padding:4px 8px;font-size:12px';
    b.textContent = lbl;
    b.addEventListener('click', () => {
      syncPause(vids);
      syncSeek(vids, sec);
      scrubber.value = String(sec);
      tLbl.textContent = `${sec.toFixed(1)}s / 20.0s`;
    });
    jLeft.appendChild(b);
  });
  jBar.appendChild(jLeft);
  host.appendChild(jBar);

  const grid = document.createElement('div');
  grid.className = 'grid-2';
  grid.innerHTML = `
    <div class="card">
      <div class="card-head">
        <strong>匿名样本 T7-V31-A · 16:9 横屏交付（1920×1080 · 24fps · 20.0s）</strong>
        <button type="button" class="btn" style="padding:3px 8px;font-size:11px" id="solo-v-t7-16-9" onclick="toggleT7Solo('v-t7-16-9')">🔇 单独试听音轨</button>
      </div>
      <div class="media-wrap"><video id="v-t7-16-9" src="/media/t7_16_9.mp4" controls muted loop playsinline preload="metadata"></video></div>
    </div>
    <div class="card">
      <div class="card-head">
        <strong>匿名样本 T7-V31-A · 9:16 同源竖屏交付（540×960 · 24fps · 20.0s · 同创意双画幅）</strong>
        <button type="button" class="btn" style="padding:3px 8px;font-size:11px" id="solo-v-t7-9-16" onclick="toggleT7Solo('v-t7-9-16')">🔇 单独试听音轨</button>
      </div>
      <div class="media-wrap"><video id="v-t7-9-16" src="/media/t7_9_16.mp4" controls muted loop playsinline preload="metadata"></video></div>
    </div>`;
  host.appendChild(grid);

  const scoreBox = document.createElement('div');
  scoreBox.className = 'score-box';
  scoreBox.innerHTML = `
    <h3>T7 跨年专业模板人工验收评分（全部 6 项 ≥ 4/5 且商业可用 ≥ 1/1 方可进入产品化） <span id="t7-gate-badge" class="badge">待打分</span></h3>
    <div class="score-grid">
      ${T7_DIMS.map(([dk, lbl]) => `
        <div class="metric">
          <label><span>${lbl}</span><strong id="t7-val-${dk}">-</strong></label>
          <div class="stars" id="t7-stars-${dk}">
            ${[1,2,3,4,5].map(n => `<button type="button" class="star-btn" onclick="setT7Score('${dk}',${n})">${n}</button>`).join('')}
          </div>
        </div>
      `).join('')}
    </div>
    <div style="display:flex;gap:10px;align-items:center;margin:12px 0">
      <span style="font-size:13px;color:var(--muted)">商业可用：</span>
      <button type="button" class="btn" id="t7-comm-yes" onclick="setT7Commercial(true)">可用 (1/1)</button>
      <button type="button" class="btn" id="t7-comm-no" onclick="setT7Commercial(false)">不可用 (0/1)</button>
    </div>
    <textarea id="t7-note" placeholder="填写 T7 跨年模板人工审片评语（镜头运动、代码→粒子→烟花→2027 因果、高潮震撼度、音乐同步、横竖屏适配与可复用价值）..." oninput="setT7Note(this.value)"></textarea>`;
  host.appendChild(scoreBox);
  updateT7Controls();
}

function setT7Score(dk, val) {
  t7State.scores[dk] = val;
  updateT7Controls();
  saveT7Scores(true);
}
function setT7Commercial(v) {
  t7State.commercialUsable = v;
  updateT7Controls();
  saveT7Scores(true);
}
function setT7Note(v) {
  t7State.note = v;
  saveT7Scores(true);
}

function updateT7Controls() {
  T7_DIMS.forEach(([dk]) => {
    const vEl = document.getElementById(`t7-val-${dk}`);
    if (vEl) vEl.textContent = t7State.scores[dk] ? `${t7State.scores[dk]} / 5` : '-';
    const sEl = document.getElementById(`t7-stars-${dk}`);
    if (sEl) Array.from(sEl.children).forEach((b, i) => b.classList.toggle('selected', t7State.scores[dk] === i + 1));
  });
  const y = document.getElementById('t7-comm-yes');
  const n = document.getElementById('t7-comm-no');
  if (y) y.classList.toggle('primary', t7State.commercialUsable === true);
  if (n) n.classList.toggle('primary', t7State.commercialUsable === false);
  const ta = document.getElementById('t7-note');
  if (ta && document.activeElement !== ta && ta.value !== (t7State.note || '')) ta.value = t7State.note || '';
  const badge = document.getElementById('t7-gate-badge');
  if (badge) {
    const allRated = T7_DIMS.every(([dk]) => Number.isInteger(t7State.scores[dk])) && t7State.commercialUsable !== null;
    const passed = allRated && T7_DIMS.every(([dk]) => t7State.scores[dk] >= 4) && t7State.commercialUsable === true;
    badge.textContent = !allRated ? '待打分' : (passed ? 'PASS（达到 T7 门槛）' : 'FAIL（未达 T7 门槛）');
  }
}

function buildT7Payload() {
  const allRated = T7_DIMS.every(([dk]) => Number.isInteger(t7State.scores[dk])) && t7State.commercialUsable !== null;
  const thresholdPassed = allRated && T7_DIMS.every(([dk]) => t7State.scores[dk] >= 4) && t7State.commercialUsable === true;
  return {
    schemaVersion: "1.0",
    batchId: t7State.batchId,
    anonymousSampleGroupId: "T7-V31-A",
    anonymousSampleIds: ["T7-V31-A-16x9", "T7-V31-A-9x16"],
    groupingNote: "same_creative_dual_aspect_ratio_not_independent_samples",
    unblindingMapRef: "t7-v31-unblinding-map.json",
    audioCaveat: "historical_mit_prototype_audio_not_commercial_music",
    scores: { ...t7State.scores },
    commercialUsable: t7State.commercialUsable,
    thresholdPassed,
    note: t7State.note || "",
    artifacts: {
      landscape16_9: { file: "t7_v31_newyear_16_9_default_1080p.mp4", sha256: (state.artifactMeta && state.artifactMeta["t7_16_9.mp4"]) || null },
      portrait9_16: { file: "t7_v31_newyear_9_16_portrait.mp4", sha256: (state.artifactMeta && state.artifactMeta["t7_9_16.mp4"]) || null }
    },
    completed: allRated,
    updatedAtUtc: new Date().toISOString()
  };
}

async function saveT7Scores(silent) {
  try {
    await postScoreJson('/api/t7-scores', buildT7Payload());
    setSaveStatus(silent ? 'T7 审片评分已自动保存 ' + new Date().toLocaleTimeString() : '✅ 已保存 T7 模板审片评分', false);
  } catch (err) {
    setSaveStatus('❌ T7 评分保存失败（' + err.message + '）', true);
  }
}

function copyT7Summary() {
  const p = buildT7Payload();
  const sc = T7_DIMS.map(([dk, lbl]) => `${lbl}:${p.scores[dk] || '-'}`).join(' / ');
  const text = `### T7 人工审片汇总 (${p.anonymousSampleGroupId} · 批次 ${p.batchId})\n- ${sc}\n- 商业可用: ${p.commercialUsable === null ? '未选' : (p.commercialUsable ? '可用' : '不可用')} | 门槛通过: ${p.thresholdPassed}\n- 评语: ${p.note || '无'}`;
  window.__lastT7Summary = text;
  if (navigator.clipboard && navigator.clipboard.writeText) navigator.clipboard.writeText(text).catch(() => {});
  setSaveStatus('📋 已复制 T7 审片汇总', false);
}

function exportT7Json() {
  const p = buildT7Payload();
  downloadJsonFile(`q8-t7-template-review-scores-${p.batchId}.json`, p);
  setSaveStatus('⬇ 已导出 T7 评分 JSON', false);
}

async function initT7() {
  try {
    const r = await fetch('/api/t7-scores');
    if (r.ok) {
      const d = await r.json();
      if (d.batchId) t7State.batchId = d.batchId;
      if (d.scores) Object.assign(t7State.scores, d.scores);
      if (typeof d.commercialUsable === 'boolean') t7State.commercialUsable = d.commercialUsable;
      if (typeof d.note === 'string') t7State.note = d.note;
    }
  } catch (_) {}
  renderT7Workbench();
}

const T8BS4_SAMPLES = [
  { id: "T8B4-L01", group: "16:9 横屏对照", mediaKey: "t8b_s4_l01.mp4", aspect: "16:9", spec: "1920×1080 · 30fps · 13.0s" },
  { id: "T8B4-L02", group: "16:9 横屏对照", mediaKey: "t8b_s4_l02.mp4", aspect: "16:9", spec: "1920×1080 · 30fps · 13.0s" },
  { id: "T8B4-P01", group: "9:16 竖屏对照", mediaKey: "t8b_s4_p01.mp4", aspect: "9:16", spec: "1080×1920 · 30fps · 13.0s" },
  { id: "T8B4-P02", group: "9:16 竖屏对照", mediaKey: "t8b_s4_p02.mp4", aspect: "9:16", spec: "1080×1920 · 30fps · 13.0s" },
  { id: "T8B4-R01", group: "受治理素材与文案替换实测", mediaKey: "t8b_s4_r01.mp4", aspect: "9:16", spec: "1080×1920 · 30fps · 13.0s" }
];
const T8BS4_DIMS = [
  ["design", "美术设计与构图"],
  ["material", "材质与光影质感"],
  ["camera", "镜头语言与纵深"],
  ["motion", "动作自然度"],
  ["climax", "核心高潮冲击力"],
  ["clarity", "信息清晰度与安全区"],
  ["continuity", "跨镜头节奏与连续性"],
  ["prod_readiness", "生产模板使用意愿"]
];
const t8bs4State = { batchId: "t8b-stage4-production-integration", samples: {}, globalNote: "" };

function ensureT8BS4Entry(sid) {
  if (!t8bs4State.samples[sid]) {
    t8bs4State.samples[sid] = { anonymousId: sid, scores: {}, note: "", ratedAtUtc: null };
  }
  return t8bs4State.samples[sid];
}

function renderT8BS4Workbench() {
  const host = document.getElementById('t8bs4-stage');
  if (!host || host.dataset.built === '1') { updateT8BS4Controls(); return; }
  host.dataset.built = '1';

  const makePairBlock = (title, vids, samples, isPortrait) => {
    const idList = JSON.stringify(vids).replace(/"/g, "'");
    const box = document.createElement('div');
    box.className = 'score-box';
    box.style.marginTop = '0';
    box.style.marginBottom = '16px';
    box.innerHTML = `
      <h3>${title}</h3>
      <div class="toolbar" style="margin-top:8px">
        <div class="toolbar-left">
          <button type="button" class="btn" onclick="syncPlay(${idList})">▶ 同步播放</button>
          <button type="button" class="btn" onclick="syncPause(${idList})">⏸ 暂停</button>
          <button type="button" class="btn" onclick="syncReset(${idList})">⏮ 回到 0.00s</button>
          <button type="button" class="btn" onclick="syncSeek(${idList}, 0.00)">0.00s 首帧</button>
          <button type="button" class="btn" onclick="syncSeek(${idList}, 5.50)">🎯 5.50s 核心高潮</button>
          <button type="button" class="btn" onclick="syncSeek(${idList}, 12.20)">12.20s 品牌落版</button>
          <button type="button" class="btn" onclick="syncPlaybackRate(${idList}, 0.5)">0.5× 慢放</button>
          <button type="button" class="btn" onclick="syncPlaybackRate(${idList}, 1.0)">1.0× 常速</button>
          <input type="range" min="0" max="13" step="0.05" value="0" oninput="syncSeek(${idList}, this.value)" />
        </div>
      </div>
      <div class="${samples.length > 1 ? 'grid-2' : ''}">
        ${samples.map(s => `
          <div class="card">
            <div class="card-head"><strong>匿名样本 ${s.id}</strong><span class="badge">${s.spec}</span></div>
            <div class="media-wrap" style="${isPortrait ? 'aspect-ratio:9/16;max-height:560px;' : ''}">
              <video id="v-${s.id}" src="/media/${s.mediaKey}" controls playsinline preload="metadata"></video>
            </div>
          </div>
        `).join('')}
      </div>`;
    samples.forEach(s => {
      const sBox = document.createElement('div');
      sBox.style.marginTop = '12px';
      sBox.innerHTML = `
        <h4 style="margin:8px 0;font-size:13px;color:var(--muted)">匿名样本 ${s.id} 评分（1～5 分）</h4>
        <div class="score-grid">
          ${T8BS4_DIMS.map(([dk, lbl]) => `
            <div class="metric">
              <label><span>${lbl}</span><strong id="t8bs4-val-${s.id}-${dk}">-</strong></label>
              <div class="stars" id="t8bs4-stars-${s.id}-${dk}">
                ${[1,2,3,4,5].map(n => `<button type="button" class="star-btn" onclick="setT8BS4Score('${s.id}','${dk}',${n})">${n}</button>`).join('')}
              </div>
            </div>
          `).join('')}
        </div>
        <textarea id="t8bs4-note-${s.id}" placeholder="填写 ${s.id} 视觉复核评语与修改建议..." oninput="setT8BS4Note('${s.id}', this.value)"></textarea>`;
      box.appendChild(sBox);
    });
    return box;
  };

  host.appendChild(makePairBlock('组 1：16:9 横屏生产链路成片对照', ['v-T8B4-L01', 'v-T8B4-L02'], T8BS4_SAMPLES.slice(0, 2), false));
  host.appendChild(makePairBlock('组 2：9:16 竖屏生产链路成片对照', ['v-T8B4-P01', 'v-T8B4-P02'], T8BS4_SAMPLES.slice(2, 4), true));
  host.appendChild(makePairBlock('组 3：受治理素材与文案替换完整成片实测', ['v-T8B4-R01'], T8BS4_SAMPLES.slice(4, 5), true));

  const fixBox = document.createElement('div');
  fixBox.className = 'score-box';
  fixBox.innerHTML = `
    <h3>Stage 3 三项视觉问题精准整改前后对照（Stage 3 原型 vs Stage 4 生产成片）</h3>
    <div class="grid-2" style="margin-bottom:12px">
      <div class="card"><div class="card-head"><span>整改 1 · 修复前（模式 A 16:9 03 引出线深底断层）</span><span class="badge">Stage 3 Before</span></div><div class="media-wrap"><img src="/media/t8b_s4_fix1_before.png" alt="Fix 1 Before" /></div></div>
      <div class="card"><div class="card-head"><span>整改 1 · 修复后（外移亮金边缘，连续清晰）</span><span class="badge">Stage 4 After</span></div><div class="media-wrap"><img src="/media/t8b_s4_fix1_after.png" alt="Fix 1 After" /></div></div>
    </div>
    <div class="grid-2" style="margin-bottom:12px">
      <div class="card"><div class="card-head"><span>整改 2 · 修复前（模式 A 9:16 首帧 0.00s 裁切）</span><span class="badge">Stage 3 Before</span></div><div class="media-wrap" style="aspect-ratio:9/16;max-height:460px"><img src="/media/t8b_s4_fix2_before.png" alt="Fix 2 Before" /></div></div>
      <div class="card"><div class="card-head"><span>整改 2 · 修复后（首帧完整展示，随后推进微距）</span><span class="badge">Stage 4 After</span></div><div class="media-wrap" style="aspect-ratio:9/16;max-height:460px"><img src="/media/t8b_s4_fix2_after.png" alt="Fix 2 After" /></div></div>
    </div>
    <div class="grid-2">
      <div class="card"><div class="card-head"><span>整改 3 · 修复前（模式 B 9:16 首帧 0.00s 左右贴边）</span><span class="badge">Stage 3 Before</span></div><div class="media-wrap" style="aspect-ratio:9/16;max-height:460px"><img src="/media/t8b_s4_fix3_before.png" alt="Fix 3 Before" /></div></div>
      <div class="card"><div class="card-head"><span>整改 3 · 修复后（按素材真实尺寸动态留白）</span><span class="badge">Stage 4 After</span></div><div class="media-wrap" style="aspect-ratio:9/16;max-height:460px"><img src="/media/t8b_s4_fix3_after.png" alt="Fix 3 After" /></div></div>
    </div>`;
  host.appendChild(fixBox);
  updateT8BS4Controls();
}

function setT8BS4Score(sid, dk, val) {
  const e = ensureT8BS4Entry(sid);
  e.scores[dk] = val;
  e.ratedAtUtc = new Date().toISOString();
  updateT8BS4Controls();
  saveT8BS4Scores(true);
}
function setT8BS4Note(sid, val) {
  const e = ensureT8BS4Entry(sid);
  e.note = val;
  e.ratedAtUtc = new Date().toISOString();
  saveT8BS4Scores(true);
}
function updateT8BS4Controls() {
  T8BS4_SAMPLES.forEach(s => {
    const e = ensureT8BS4Entry(s.id);
    T8BS4_DIMS.forEach(([dk]) => {
      const vEl = document.getElementById(`t8bs4-val-${s.id}-${dk}`);
      if (vEl) vEl.textContent = e.scores[dk] ? `${e.scores[dk]} / 5` : '-';
      const sEl = document.getElementById(`t8bs4-stars-${s.id}-${dk}`);
      if (sEl) Array.from(sEl.children).forEach((b, i) => b.classList.toggle('selected', e.scores[dk] === i + 1));
    });
    const ta = document.getElementById(`t8bs4-note-${s.id}`);
    if (ta && document.activeElement !== ta && ta.value !== (e.note || '')) ta.value = e.note || '';
  });
}
function buildT8BS4Payload() {
  const samples = T8BS4_SAMPLES.map(s => {
    const e = ensureT8BS4Entry(s.id);
    const dims = {};
    T8BS4_DIMS.forEach(([dk]) => { dims[dk] = e.scores[dk] || null; });
    return {
      anonymousId: s.id,
      group: s.group,
      aspect: s.aspect,
      dimensions: dims,
      note: e.note || "",
      ratedAtUtc: e.ratedAtUtc,
      artifactSha256: (state.artifactMeta && state.artifactMeta[s.mediaKey]) || null
    };
  });
  const completed = samples.every(s => Object.values(s.dimensions).every(v => Number.isInteger(v)));
  return {
    schemaVersion: "1.0",
    batchId: t8bs4State.batchId,
    reviewType: "t8b_stage4_production_integration_review",
    blindAnonymous: true,
    audioQualityStatus: "NOT_EVALUATED",
    samples,
    completed,
    updatedAtUtc: new Date().toISOString()
  };
}
async function saveT8BS4Scores(silent) {
  try {
    await postScoreJson('/api/t8b-stage4-scores', buildT8BS4Payload());
    setSaveStatus(silent ? 'T8-B Stage 4 复核已自动保存 ' + new Date().toLocaleTimeString() : '✅ 已保存 T8-B Stage 4 复核评分', false);
  } catch (err) {
    setSaveStatus('❌ Stage 4 评分保存失败（' + err.message + '）', true);
  }
}
function copyT8BS4Summary() {
  const p = buildT8BS4Payload();
  const lines = [`### T8-B Stage 4 生产成片视觉复核汇总（batchId=${p.batchId}）`];
  p.samples.forEach(s => {
    const sc = T8BS4_DIMS.map(([dk, lbl]) => `${lbl}:${s.dimensions[dk] || '-'}`).join(' / ');
    lines.push(`- ${s.anonymousId} (${s.aspect}): ${sc} | 评语: ${s.note || '无'}`);
  });
  const text = lines.join('\n');
  window.__lastT8BS4Summary = text;
  if (navigator.clipboard && navigator.clipboard.writeText) navigator.clipboard.writeText(text).catch(() => {});
  setSaveStatus('📋 已复制 T8-B Stage 4 复核汇总', false);
}
function exportT8BS4Json() {
  const p = buildT8BS4Payload();
  downloadJsonFile(`t8b-stage4-blind-scores-${p.batchId}.json`, p);
  setSaveStatus('⬇ 已导出 T8-B Stage 4 评分 JSON', false);
}
async function initT8BS4() {
  try {
    const r = await fetch('/api/t8b-stage4-scores');
    if (r.ok) {
      const d = await r.json();
      if (d.batchId) t8bs4State.batchId = d.batchId;
      (d.samples || []).forEach(s => {
        if (s && s.anonymousId) {
          t8bs4State.samples[s.anonymousId] = {
            anonymousId: s.anonymousId,
            scores: s.dimensions || {},
            note: s.note || "",
            ratedAtUtc: s.ratedAtUtc || null
          };
        }
      });
    }
  } catch (_) {}
  renderT8BS4Workbench();
}

init();
initT4();
initT5();
initT6A();
initT6B0();
initT7();
initT8BS4();
(function applyInitialTabFromUrl() {
  const tabParam = new URLSearchParams(window.location.search).get('tab');
  if (tabParam && document.getElementById('tab-' + tabParam)) {
    switchTab(tabParam, document.getElementById('tab-btn-' + tabParam));
  }
})();
</script>
</body>
</html>
"""


def make_handler(root: Path, m7_batch_id: str = "q7-m7-live-20261221", t4_batch_id: str = "q8-t4-live-pending", t5_bday_batch_id: str = "q8-t5-dual-remake-20261229", t6a_batch_id: str = "q8-t6a-newyear-storyboards-20261229", t6b0_batch_id: str = "q8-t6b0-climax-prototypes-20261229", t7_batch_id: str = "q8-t7-v31-reference-rebuild-20261229", t8b_s4_batch_id: str = "t8b-stage4-production-integration"):
    media_map = build_media_map(root, m7_batch_id=m7_batch_id, t4_batch_id=t4_batch_id, t5_bday_batch_id=t5_bday_batch_id, t6a_batch_id=t6a_batch_id, t6b0_batch_id=t6b0_batch_id, t7_batch_id=t7_batch_id, t8b_s4_batch_id=t8b_s4_batch_id)
    m45a_scores_file = root / "q7-m45a-defect-review-scores.json"
    m7_scores_file = root / "q7-m7-human-blind-scores.json"
    m7_rec_scores_file = root / "q7-m7-recovery-rereview-scores.json"
    q8_t4_scores_file = root / t4_batch_id / "q8-t4-blind-scores.json"
    t5_bday_scores_file = root / t5_bday_batch_id / "q8-t5-birthday-blind-scores.json"
    t6a_scores_file = root / t6a_batch_id / "q8-t6a-storyboard-review-scores.json"
    t6b0_scores_file = root / t6b0_batch_id / "q8-t6b0-prototype-blind-scores.json"
    t7_scores_file = root / t7_batch_id / "q8-t7-template-review-scores.json"
    t8b_s4_scores_file = root / t8b_s4_batch_id / "t8b-stage4-blind-scores.json"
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
                meta = {k: sha256_or_missing(v) for k, v in media_map.items() if k.startswith(("m45a_", "m45c1_", "m45c2_", "m7_", "rec_", "t4_", "t5_", "t6a_", "t6b0_", "t7_", "t8b_s4_"))}
                raw = json.dumps(meta).encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return

            if parsed.path == "/api/t8b-stage4-scores":
                default_s4 = json.dumps({"schemaVersion": "1.0", "batchId": t8b_s4_batch_id, "reviewType": "t8b_stage4_production_integration_review", "blindAnonymous": True, "audioQualityStatus": "NOT_EVALUATED", "samples": [], "completed": False}).encode("utf-8")
                raw = t8b_s4_scores_file.read_bytes() if t8b_s4_scores_file.exists() else default_s4
                self.send_response(200)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return

            if parsed.path == "/api/t7-scores":
                default_t7 = json.dumps({"schemaVersion": "1.0", "batchId": t7_batch_id, "templateId": "tpl-newyear-code-rain-fireworks", "templateVersion": "3.1.0-reference-rebuild", "scores": {}, "commercialUsable": None, "thresholdPassed": False, "note": "", "completed": False}).encode("utf-8")
                raw = t7_scores_file.read_bytes() if t7_scores_file.exists() else default_t7
                self.send_response(200)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return

            if parsed.path == "/api/t6b0-scores":
                default_t6b0 = json.dumps({"schemaVersion": "1.0", "batchId": t6b0_batch_id, "reviewType": "t6b0_5s_climax_prototype_blind_review", "blindAnonymous": True, "finalDecision": None, "finalNote": "", "samples": [], "completed": False}).encode("utf-8")
                raw = t6b0_scores_file.read_bytes() if t6b0_scores_file.exists() else default_t6b0
                self.send_response(200)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return

            if parsed.path == "/api/t6a-scores":
                default_t6a = json.dumps({"schemaVersion": "1.0", "batchId": t6a_batch_id, "reviewType": "t6a_creative_storyboard_selection", "finalDecision": None, "finalNote": "", "concepts": {}, "shots": [], "completed": False}).encode("utf-8")
                raw = t6a_scores_file.read_bytes() if t6a_scores_file.exists() else default_t6a
                self.send_response(200)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return

            if parsed.path == "/api/t5-birthday-scores":
                default_t5 = json.dumps({"schemaVersion": "1.0", "batchId": t5_bday_batch_id, "blindAnonymous": True, "completed": False, "samples": []}).encode("utf-8")
                raw = t5_bday_scores_file.read_bytes() if t5_bday_scores_file.exists() else default_t5
                self.send_response(200)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return

            if parsed.path == "/api/q8-t4-scores":
                default_t4 = json.dumps({"schemaVersion": "1.0", "batchId": t4_batch_id, "blindAnonymous": True, "completed": False, "samples": []}).encode("utf-8")
                raw = q8_t4_scores_file.read_bytes() if q8_t4_scores_file.exists() else default_t4
                self.send_response(200)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return

            if parsed.path == "/api/m7-scores":
                raw = m7_scores_file.read_bytes() if m7_scores_file.exists() else b'{"samples":[],"preferences":{},"notes":{}}'
                self.send_response(200)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return

            if parsed.path == "/api/m7-recovery-scores":
                raw = m7_rec_scores_file.read_bytes() if m7_rec_scores_file.exists() else b'{"samples":[],"completed":false}'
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
                self._serve_media(parsed.path[len("/media/"):], head_only=False)
                return
            self.send_error(404)

        def do_HEAD(self):
            parsed = urlparse(self.path)
            if parsed.path.startswith("/media/"):
                self._serve_media(parsed.path[len("/media/"):], head_only=True)
                return
            self.send_error(404)

        def _serve_media(self, key: str, head_only: bool = False):
            fp = media_map.get(key)
            if not fp or not fp.exists():
                self.send_error(404)
                return
            size = fp.stat().st_size
            ctype, _ = mimetypes.guess_type(str(fp))
            ctype = ctype or "application/octet-stream"
            rng = self.headers.get("Range")
            if rng and rng.startswith("bytes="):
                spec = rng[6:].split(",")[0].strip()
                if "-" not in spec:
                    self.send_response(416)
                    self.send_header("Content-Range", f"bytes */{size}")
                    self.end_headers()
                    return
                start_s, end_s = spec.split("-", 1)
                try:
                    if start_s == "":
                        suffix = int(end_s)
                        if suffix <= 0:
                            raise ValueError("invalid suffix")
                        start = max(0, size - suffix)
                        end = size - 1
                    else:
                        start = int(start_s)
                        end = int(end_s) if end_s else size - 1
                except ValueError:
                    self.send_response(416)
                    self.send_header("Content-Range", f"bytes */{size}")
                    self.end_headers()
                    return
                if start < 0 or start >= size or end < start:
                    self.send_response(416)
                    self.send_header("Content-Range", f"bytes */{size}")
                    self.end_headers()
                    return
                end = min(end, size - 1)
                length = end - start + 1
                self.send_response(206)
                self.send_header("Content-Type", ctype)
                self.send_header("Accept-Ranges", "bytes")
                self.send_header("Content-Range", f"bytes {start}-{end}/{size}")
                self.send_header("Content-Length", str(length))
                self.send_header("Cache-Control", "no-store")
                self.end_headers()
                if head_only:
                    return
                try:
                    with fp.open("rb") as f:
                        f.seek(start)
                        remaining = length
                        while remaining > 0:
                            chunk = f.read(min(65536, remaining))
                            if not chunk:
                                break
                            self.wfile.write(chunk)
                            remaining -= len(chunk)
                except (BrokenPipeError, ConnectionResetError, ConnectionAbortedError):
                    return
                return
            self.send_response(200)
            self.send_header("Content-Type", ctype)
            self.send_header("Accept-Ranges", "bytes")
            self.send_header("Content-Length", str(size))
            self.send_header("Cache-Control", "no-store")
            self.end_headers()
            if head_only:
                return
            try:
                with fp.open("rb") as f:
                    while True:
                        chunk = f.read(65536)
                        if not chunk:
                            break
                        self.wfile.write(chunk)
            except (BrokenPipeError, ConnectionResetError, ConnectionAbortedError):
                return

        def do_POST(self):
            parsed = urlparse(self.path)
            if parsed.path == "/api/t8b-stage4-scores":
                length = int(self.headers.get("Content-Length", "0"))
                body = self.rfile.read(length)
                try:
                    obj = json.loads(body.decode("utf-8"))
                    atomic_write_json(t8b_s4_scores_file, obj)
                    resp = b'{"ok":true}'
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(resp)))
                    self.end_headers()
                    self.wfile.write(resp)
                except Exception as e:
                    self.send_error(400, str(e))
                return
            if parsed.path == "/api/t7-scores":
                length = int(self.headers.get("Content-Length", "0"))
                body = self.rfile.read(length)
                try:
                    obj = json.loads(body.decode("utf-8"))
                    atomic_write_json(t7_scores_file, obj)
                    resp = b'{"ok":true}'
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(resp)))
                    self.end_headers()
                    self.wfile.write(resp)
                except Exception as e:
                    self.send_error(400, str(e))
                return
            if parsed.path == "/api/t6b0-scores":
                length = int(self.headers.get("Content-Length", "0"))
                body = self.rfile.read(length)
                try:
                    obj = json.loads(body.decode("utf-8"))
                    atomic_write_json(t6b0_scores_file, obj)
                    resp = b'{"ok":true}'
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(resp)))
                    self.end_headers()
                    self.wfile.write(resp)
                except Exception as e:
                    self.send_error(400, str(e))
                return
            if parsed.path == "/api/t6a-scores":
                length = int(self.headers.get("Content-Length", "0"))
                body = self.rfile.read(length)
                try:
                    obj = json.loads(body.decode("utf-8"))
                    atomic_write_json(t6a_scores_file, obj)
                    resp = b'{"ok":true}'
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(resp)))
                    self.end_headers()
                    self.wfile.write(resp)
                except Exception as e:
                    self.send_error(400, str(e))
                return
            if parsed.path == "/api/t5-birthday-scores":
                length = int(self.headers.get("Content-Length", "0"))
                body = self.rfile.read(length)
                try:
                    obj = json.loads(body.decode("utf-8"))
                    atomic_write_json(t5_bday_scores_file, obj)
                    resp = b'{"ok":true}'
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(resp)))
                    self.end_headers()
                    self.wfile.write(resp)
                except Exception as e:
                    self.send_error(400, str(e))
                return
            if parsed.path == "/api/q8-t4-scores":
                length = int(self.headers.get("Content-Length", "0"))
                body = self.rfile.read(length)
                try:
                    obj = json.loads(body.decode("utf-8"))
                    atomic_write_json(q8_t4_scores_file, obj)
                    resp = b'{"ok":true}'
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(resp)))
                    self.end_headers()
                    self.wfile.write(resp)
                except Exception as e:
                    self.send_error(400, str(e))
                return
            if parsed.path == "/api/m7-recovery-scores":
                length = int(self.headers.get("Content-Length", "0"))
                body = self.rfile.read(length)
                try:
                    obj = json.loads(body.decode("utf-8"))
                    atomic_write_json(m7_rec_scores_file, obj)
                    resp = b'{"ok":true}'
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(resp)))
                    self.end_headers()
                    self.wfile.write(resp)
                except Exception as e:
                    self.send_error(400, str(e))
                return
            if parsed.path == "/api/m7-scores":
                length = int(self.headers.get("Content-Length", "0"))
                body = self.rfile.read(length)
                try:
                    obj = json.loads(body.decode("utf-8"))
                    atomic_write_json(m7_scores_file, obj)
                    resp = b'{"ok":true}'
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(resp)))
                    self.end_headers()
                    self.wfile.write(resp)
                except Exception as e:
                    self.send_error(400, str(e))
                return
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
    parser.add_argument("--m7-batch-id", default="q7-m7-live-20261221")
    parser.add_argument("--t4-batch-id", default="q8-t4-live-pending")
    parser.add_argument("--t5-birthday-batch-id", default="q8-t5-dual-remake-20261229")
    parser.add_argument("--t6a-batch-id", default="q8-t6a-newyear-storyboards-20261229")
    parser.add_argument("--t6b0-batch-id", default="q8-t6b0-climax-prototypes-20261229")
    parser.add_argument("--t7-batch-id", default="q8-t7-v31-reference-rebuild-20261229")
    parser.add_argument("--t8b-stage4-batch-id", default="t8b-stage4-production-integration")
    args = parser.parse_args()
    srv = ThreadingHTTPServer(("127.0.0.1", args.port), make_handler(args.data_dir, m7_batch_id=args.m7_batch_id, t4_batch_id=args.t4_batch_id, t5_bday_batch_id=args.t5_birthday_batch_id, t6a_batch_id=args.t6a_batch_id, t6b0_batch_id=args.t6b0_batch_id, t7_batch_id=args.t7_batch_id, t8b_s4_batch_id=args.t8b_stage4_batch_id))
    print(f"Canvloom Motion Review Workbench listening on http://127.0.0.1:{args.port}/ (data={args.data_dir})", flush=True)
    srv.serve_forever()


if __name__ == "__main__":
    main()
