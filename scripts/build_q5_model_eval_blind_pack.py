#!/usr/bin/env python3
"""
Build Q5 4-Sample Model Comparison Anonymous Blind-Review Packs (Pack A: Draft, Pack B: Final).

- Never mutates the original 4 live sample directories.
- If a generated HTML exists without a live MP4 (e.g. 02-b01-gemini draft or
  03-b02-gemini final after local Vite crash), renders a supplementary local
  960x540 24fps 8s MP4 via Canvloom's local Vite+Go capture pipeline (ZERO LLM calls).
- Deduplicates Final == Draft (04-b02-gpt rev-000).
- Hides model names, call counts, tokens, VLM scores, and group labels in the workbench.
- Outputs standalone HTML workbench + JSON/CSV export + sealed unblind key.
"""

from __future__ import annotations

import hashlib
import json
import random
import shutil
import sys
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(REPO_ROOT / "scripts"))

from playwright.sync_api import sync_playwright  # noqa: E402
import motion_q0_benchmark as bench  # noqa: E402

DATA_ROOT = REPO_ROOT / "data" / "motion-quality"
OUT_ROOT = DATA_ROOT / "q5-model-eval-blind-pack"
MEDIA_DIR = OUT_ROOT / "media"

ORIGIN = "http://127.0.0.1:15173"


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def render_supplementary_mp4(html_path: Path, out_dir: Path) -> Path | None:
    """Render an already-generated local HTML to 960x540 24fps MP4 (zero LLM calls)."""
    out_dir.mkdir(parents=True, exist_ok=True)
    html = html_path.read_text(encoding="utf-8")
    meta = {"durationSec": 8, "aspectRatio": "16:9", "technicalReport": {"passed": True}}
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        context = browser.new_context(viewport={"width": 1280, "height": 720})
        try:
            res = bench.render(context, ORIGIN, out_dir.parent, out_dir, html, meta, archived=False, screenshot=False)
        finally:
            browser.close()
    mp4 = out_dir / "video.mp4"
    if mp4.exists() and mp4.stat().st_size > 0:
        return mp4
    print(f"[warn] supplementary render for {html_path} status={res.get('status')} err={res.get('failureReason')}")
    return None


def copy_keyframes(src_dir: Path, dst_dir: Path, prefix: str) -> list[str]:
    dst_dir.mkdir(parents=True, exist_ok=True)
    rel_paths: list[str] = []
    for i in range(1, 7):
        kf = src_dir / f"keyframe-{i:02d}.jpg"
        if kf.exists():
            dst = dst_dir / f"{prefix}-kf-{i:02d}.jpg"
            shutil.copy2(kf, dst)
            rel_paths.append(f"media/{dst.name}")
    return rel_paths


def main() -> int:
    if OUT_ROOT.exists():
        shutil.rmtree(OUT_ROOT)
    MEDIA_DIR.mkdir(parents=True, exist_ok=True)

    # Load all 4 live sample reports (read-only)
    samples_info = {
        "01-b01-gpt": {
            "dir": DATA_ROOT / "q5-model-eval-01-b01-gpt" / "B01-01",
            "taskId": "B01-01",
            "taskTitle": "B01 工业产品机械拆解（高端旗舰降噪耳机）",
            "model": "gpt-6.2-sol",
            "protocol": "openai.responses",
            "failed": True,
            "failNote": "规划阶段遭遇上游 TLS handshake timeout (HTTP 502)，未生成作品",
        },
        "02-b01-gemini": {
            "dir": DATA_ROOT / "q5-model-eval-02-b01-gemini" / "B01-01",
            "taskId": "B01-01",
            "taskTitle": "B01 工业产品机械拆解（高端旗舰降噪耳机）",
            "model": "gemini-4-neon",
            "protocol": "gemini.generate",
            "failed": False,
        },
        "03-b02-gemini": {
            "dir": DATA_ROOT / "q5-model-eval-03-b02-gemini" / "B02-01",
            "taskId": "B02-01",
            "taskTitle": "B02 知识图解与因果流程（固态电池工作原理）",
            "model": "gemini-4-neon",
            "protocol": "gemini.generate",
            "failed": False,
        },
        "04-b02-gpt": {
            "dir": DATA_ROOT / "q5-model-eval-04-b02-gpt" / "B02-01",
            "taskId": "B02-01",
            "taskTitle": "B02 知识图解与因果流程（固态电池工作原理）",
            "model": "gpt-6.2-sol",
            "protocol": "openai.responses",
            "failed": False,
        },
    }

    # Supplementary local renders (ZERO LLM calls) for any generated HTML missing a live MP4
    supp_tmp = OUT_ROOT / "_supp_tmp"
    # 1. 02-b01-gemini draft.html
    g_b01_draft_mp4 = samples_info["02-b01-gemini"]["dir"] / "draft" / "video.mp4"
    g_b01_draft_supp = False
    if not g_b01_draft_mp4.exists():
        rendered = render_supplementary_mp4(samples_info["02-b01-gemini"]["dir"] / "draft.html", supp_tmp / "02-b01-draft")
        if rendered:
            g_b01_draft_mp4 = rendered
            g_b01_draft_supp = True

    # 2. 03-b02-gemini source.html (final rev-001)
    g_b02_final_mp4 = samples_info["03-b02-gemini"]["dir"] / "video.mp4"
    g_b02_final_supp = False
    if not g_b02_final_mp4.exists():
        rendered = render_supplementary_mp4(samples_info["03-b02-gemini"]["dir"] / "source.html", supp_tmp / "03-b02-final")
        if rendered:
            g_b02_final_mp4 = rendered
            g_b02_final_supp = True

    # Deterministic seeded randomization for anonymous slots (B02 Draft pair)
    rng = random.Random(20261216)
    b02_draft_candidates = [
        ("03-b02-gemini", samples_info["03-b02-gemini"]["dir"] / "draft" / "video.mp4", samples_info["03-b02-gemini"]["dir"] / "draft", samples_info["03-b02-gemini"]["dir"] / "draft.html", False),
        ("04-b02-gpt", samples_info["04-b02-gpt"]["dir"] / "draft" / "video.mp4", samples_info["04-b02-gpt"]["dir"] / "draft", samples_info["04-b02-gpt"]["dir"] / "draft.html", False),
    ]
    rng.shuffle(b02_draft_candidates)

    pack_a_items: list[dict[str, Any]] = []
    pack_b_items: list[dict[str, Any]] = []
    unblind_map: dict[str, Any] = {
        "schemaVersion": "q5-model-eval-unblind-key/v1",
        "generatedAt": datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z"),
        "warning": "DO NOT OPEN BEFORE HUMAN BLIND SCORING IS COMPLETE",
        "packA_draft": [],
        "packB_final": [],
        "deduplicated": [
            {
                "taskId": "B02-01",
                "sampleKey": "04-b02-gpt",
                "model": "gpt-6.2-sol",
                "reason": "selectedRevisionId=rev-000 (Final HTML identical to Draft HTML; deduplicated from Pack B)",
                "draftHtmlSha256": sha256_file(samples_info["04-b02-gpt"]["dir"] / "draft.html"),
                "finalHtmlSha256": sha256_file(samples_info["04-b02-gpt"]["dir"] / "source.html"),
            }
        ],
        "missingFromUpstreamFailure": [
            {
                "taskId": "B01-01",
                "sampleKey": "01-b01-gpt",
                "model": "gpt-6.2-sol",
                "reason": "HTTP 502 net/http: TLS handshake timeout at planning stage; zero retry per eval policy",
            }
        ],
    }

    # --- Pack A: Draft ---
    # A1: B01-01 single surviving draft
    slot_id = "A-B01-Clip-1"
    dst_mp4 = MEDIA_DIR / f"{slot_id}.mp4"
    has_video = False
    mp4_sha = None
    if g_b01_draft_mp4.exists():
        shutil.copy2(g_b01_draft_mp4, dst_mp4)
        has_video = True
        mp4_sha = sha256_file(dst_mp4)
    kfs = copy_keyframes(samples_info["02-b01-gemini"]["dir"] / "draft", MEDIA_DIR, slot_id)
    pack_a_items.append({
        "slotId": slot_id,
        "pack": "A",
        "taskId": "B01-01",
        "taskTitle": "B01 工业产品机械拆解（高端旗舰降噪耳机）· 初稿",
        "pairGroup": "A-B01",
        "pairNote": "注：本任务另一对比样本因上游网络故障未能生成，当前仅展示唯一有效初稿。",
        "video": f"media/{dst_mp4.name}" if has_video else None,
        "keyframes": kfs,
        "technicalNote": "（初稿存在浏览器运行时异常，若视频画面静止请结合下方关键帧判断）" if g_b01_draft_supp or not has_video else "",
    })
    unblind_map["packA_draft"].append({
        "slotId": slot_id,
        "sampleKey": "02-b01-gemini",
        "model": "gemini-4-neon",
        "stage": "draft (rev-000)",
        "htmlSha256": sha256_file(samples_info["02-b01-gemini"]["dir"] / "draft.html"),
        "mp4Sha256": mp4_sha,
        "supplementaryLocalRender": g_b01_draft_supp,
    })

    # A2 & A3: B02-01 blind pair (Option-1 vs Option-2)
    for idx, (skey, mp4_path, kf_dir, html_path, is_supp) in enumerate(b02_draft_candidates, start=1):
        slot_id = f"A-B02-Option-{idx}"
        dst_mp4 = MEDIA_DIR / f"{slot_id}.mp4"
        shutil.copy2(mp4_path, dst_mp4)
        kfs = copy_keyframes(kf_dir, MEDIA_DIR, slot_id)
        pack_a_items.append({
            "slotId": slot_id,
            "pack": "A",
            "taskId": "B02-01",
            "taskTitle": f"B02 知识图解与因果流程（固态电池）· 初稿 Option-{idx}",
            "pairGroup": "A-B02",
            "pairNote": "双盲成对初稿对照（随机排序，已隐藏模型与一切元数据）",
            "video": f"media/{dst_mp4.name}",
            "keyframes": kfs,
            "technicalNote": "",
        })
        unblind_map["packA_draft"].append({
            "slotId": slot_id,
            "sampleKey": skey,
            "model": samples_info[skey]["model"],
            "stage": "draft (rev-000)",
            "htmlSha256": sha256_file(html_path),
            "mp4Sha256": sha256_file(dst_mp4),
            "supplementaryLocalRender": is_supp,
        })

    # --- Pack B: Final (deduplicated) ---
    # B1: B01-01 Final (rev-001 != draft)
    slot_id = "B-B01-Clip-1"
    b01_final_mp4 = samples_info["02-b01-gemini"]["dir"] / "video.mp4"
    dst_mp4 = MEDIA_DIR / f"{slot_id}.mp4"
    shutil.copy2(b01_final_mp4, dst_mp4)
    kfs = copy_keyframes(samples_info["02-b01-gemini"]["dir"], MEDIA_DIR, slot_id)
    pack_b_items.append({
        "slotId": slot_id,
        "pack": "B",
        "taskId": "B01-01",
        "taskTitle": "B01 工业产品机械拆解（高端旗舰降噪耳机）· 最终成片",
        "pairGroup": "B-B01",
        "pairNote": "QualityLoop 修复后终稿（对照侧因上游故障缺失）",
        "video": f"media/{dst_mp4.name}",
        "keyframes": kfs,
        "technicalNote": "",
    })
    unblind_map["packB_final"].append({
        "slotId": slot_id,
        "sampleKey": "02-b01-gemini",
        "model": "gemini-4-neon",
        "stage": "final (rev-001)",
        "htmlSha256": sha256_file(samples_info["02-b01-gemini"]["dir"] / "source.html"),
        "mp4Sha256": sha256_file(dst_mp4),
        "supplementaryLocalRender": False,
    })

    # B2: B02-01 Final (only the one whose rev-001 != rev-000; the other is deduplicated)
    slot_id = "B-B02-Clip-1"
    dst_mp4 = MEDIA_DIR / f"{slot_id}.mp4"
    has_video = False
    mp4_sha = None
    if g_b02_final_mp4.exists():
        shutil.copy2(g_b02_final_mp4, dst_mp4)
        has_video = True
        mp4_sha = sha256_file(dst_mp4)
    kfs = copy_keyframes(samples_info["03-b02-gemini"]["dir"], MEDIA_DIR, slot_id)
    pack_b_items.append({
        "slotId": slot_id,
        "pack": "B",
        "taskId": "B02-01",
        "taskTitle": "B02 知识图解与因果流程（固态电池）· 最终成片（另一模型终稿=初稿已去重）",
        "pairGroup": "B-B02",
        "pairNote": "仅展示与初稿不同的修复终稿；另一模型因初稿与终稿完全一致，按规则去重不再重复评分。",
        "video": f"media/{dst_mp4.name}" if has_video else None,
        "keyframes": kfs,
        "technicalNote": "",
    })
    unblind_map["packB_final"].append({
        "slotId": slot_id,
        "sampleKey": "03-b02-gemini",
        "model": "gemini-4-neon",
        "stage": "final (rev-001)",
        "htmlSha256": sha256_file(samples_info["03-b02-gemini"]["dir"] / "source.html"),
        "mp4Sha256": mp4_sha,
        "supplementaryLocalRender": g_b02_final_supp,
    })

    if supp_tmp.exists():
        shutil.rmtree(supp_tmp)

    (OUT_ROOT / "unblind-key-DO-NOT-OPEN-BEFORE-SCORING.json").write_text(
        json.dumps(unblind_map, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
    )

    payload_json = json.dumps({"packA": pack_a_items, "packB": pack_b_items}, ensure_ascii=False)
    html_doc = f"""<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>Canvloom Q5 模型能力对照 · 匿名人工盲评工作台（评审 A / 评审 B）</title>
<style>
  :root {{ --bg: #0f1117; --card: #181b23; --border: #2a2f3d; --text: #e6e9f2; --muted: #9aa3b2; --accent: #5b8cff; --ok: #2ecc71; --warn: #f39c12; }}
  * {{ box-sizing: border-box; }}
  body {{ margin: 0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif; background: var(--bg); color: var(--text); padding: 24px; line-height: 1.5; }}
  .wrap {{ max-width: 1280px; margin: 0 auto; }}
  header {{ display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 16px; border-bottom: 1px solid var(--border); padding-bottom: 16px; margin-bottom: 20px; }}
  h1 {{ margin: 0; font-size: 22px; }}
  .sub {{ color: var(--muted); font-size: 13px; margin-top: 4px; }}
  .tabs {{ display: flex; gap: 10px; margin-bottom: 20px; }}
  .tab {{ padding: 10px 18px; border-radius: 8px; border: 1px solid var(--border); background: var(--card); color: var(--text); cursor: pointer; font-weight: 600; }}
  .tab.active {{ background: var(--accent); border-color: var(--accent); color: #fff; }}
  .actions {{ display: flex; gap: 10px; }}
  button.primary {{ background: var(--ok); color: #09130c; border: none; padding: 10px 16px; border-radius: 8px; font-weight: 700; cursor: pointer; }}
  button.secondary {{ background: var(--card); color: var(--text); border: 1px solid var(--border); padding: 10px 14px; border-radius: 8px; cursor: pointer; }}
  .card {{ background: var(--card); border: 1px solid var(--border); border-radius: 12px; padding: 20px; margin-bottom: 22px; }}
  .card-head {{ display: flex; justify-content: space-between; align-items: baseline; flex-wrap: wrap; gap: 8px; margin-bottom: 12px; }}
  .badge {{ background: #26314a; color: #9ec0ff; padding: 3px 10px; border-radius: 999px; font-size: 12px; font-weight: 600; }}
  .note {{ color: var(--muted); font-size: 13px; margin-bottom: 12px; }}
  .media-grid {{ display: grid; grid-template-columns: 1.3fr 1fr; gap: 16px; align-items: start; }}
  @media (max-width: 960px) {{ .media-grid {{ grid-template-columns: 1fr; }} }}
  video {{ width: 100%; border-radius: 8px; background: #000; border: 1px solid var(--border); }}
  .kfs {{ display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }}
  .kfs img {{ width: 100%; border-radius: 6px; border: 1px solid var(--border); display: block; }}
  .rubric {{ display: grid; grid-template-columns: repeat(auto-fill, minmax(210px, 1fr)); gap: 12px; margin-top: 16px; padding-top: 16px; border-top: 1px solid var(--border); }}
  label {{ display: flex; flex-direction: column; gap: 4px; font-size: 13px; color: var(--muted); }}
  select, textarea, input[type="text"] {{ background: #10131a; color: var(--text); border: 1px solid var(--border); border-radius: 6px; padding: 8px; font-size: 13px; }}
  textarea {{ width: 100%; min-height: 68px; margin-top: 10px; }}
  .pair-box {{ background: #141926; border: 1px dashed var(--accent); border-radius: 10px; padding: 16px; margin-bottom: 22px; }}
  .saved-toast {{ color: var(--ok); font-size: 13px; margin-left: 8px; }}
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div>
      <h1>Canvloom Q5 模型能力对照 · 匿名人工盲评工作台</h1>
      <div class="sub">完全隐藏模型名称、调用次数、Token、自动审片得分及组别 · 优先评价初稿（评审 A），其次评价终稿（评审 B，初稿=终稿已去重）</div>
    </div>
    <div class="actions">
      <button class="primary" onclick="exportScoresJSON()">导出评分 JSON</button>
      <button class="secondary" onclick="exportScoresCSV()">导出评分 CSV</button>
      <span id="toast" class="saved-toast"></span>
    </div>
  </header>

  <div class="tabs">
    <button class="tab active" id="tab-A" onclick="switchTab('A')">评审 A：初稿对照（3 条）</button>
    <button class="tab" id="tab-B" onclick="switchTab('B')">评审 B：最终成片对照（2 条，已去重）</button>
  </div>

  <div id="panel-A"></div>
  <div id="panel-B" style="display:none;"></div>
</div>

<script>
const DATA = {payload_json};
const DIMS = [
  ['aesthetics', '1. 整体美感与配色 (1-5)'],
  ['designQuality', '2. 专业设计感 (1-5)'],
  ['layoutTypography', '3. 构图与排版 (1-5)'],
  ['subjectIntegrity', '4. 主体结构完整性 (1-5)'],
  ['motionTiming', '5. 动画表现与时序 (1-5)'],
  ['promptFaithfulness', '6. 需求还原度 (1-5)'],
  ['overallFinish', '7. 整体完成度 (1-5)'],
];
const STORAGE_KEY = 'canvloom_q5_model_eval_blind_v1';
let state = JSON.parse(localStorage.getItem(STORAGE_KEY) || '{{"items":{{}},"pairs":{{}}}}');

function save() {{
  localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
  const t = document.getElementById('toast');
  t.textContent = '已自动暂存本地 ' + new Date().toLocaleTimeString();
}}

function setItemVal(slotId, field, val) {{
  state.items[slotId] = state.items[slotId] || {{}};
  state.items[slotId][field] = val;
  save();
}}

function setPairVal(pairId, field, val) {{
  state.pairs[pairId] = state.pairs[pairId] || {{}};
  state.pairs[pairId][field] = val;
  save();
}}

function renderItem(item) {{
  const cur = state.items[item.slotId] || {{}};
  const scoreSelects = DIMS.map(([k, label]) => `
    <label>${{label}}
      <select onchange="setItemVal('${{item.slotId}}','${{k}}', Number(this.value)||null)">
        <option value="">-- 请选择 --</option>
        ${{[1,2,3,4,5].map(v => `<option value="${{v}}" ${{cur[k]==v?'selected':''}}>${{v}} 分</option>`).join('')}}
      </select>
    </label>
  `).join('');

  const extraSelects = `
    <label>文字重叠
      <select onchange="setItemVal('${{item.slotId}}','textOverlap', this.value)">
        <option value="">-- 请选择 --</option>
        <option value="none" ${{cur.textOverlap==='none'?'selected':''}}>无 (none)</option>
        <option value="minor" ${{cur.textOverlap==='minor'?'selected':''}}>轻微 (minor)</option>
        <option value="severe" ${{cur.textOverlap==='severe'?'selected':''}}>严重 (severe)</option>
      </select>
    </label>
    <label>元素遮挡
      <select onchange="setItemVal('${{item.slotId}}','elementOcclusion', this.value)">
        <option value="">-- 请选择 --</option>
        <option value="none" ${{cur.elementOcclusion==='none'?'selected':''}}>无 (none)</option>
        <option value="minor" ${{cur.elementOcclusion==='minor'?'selected':''}}>轻微 (minor)</option>
        <option value="severe" ${{cur.elementOcclusion==='severe'?'selected':''}}>严重 (severe)</option>
      </select>
    </label>
    <label>严格可用性（可直接对外展示）
      <select onchange="setItemVal('${{item.slotId}}','strictUsable', this.value)">
        <option value="">-- 请选择 --</option>
        <option value="Y" ${{cur.strictUsable==='Y'?'selected':''}}>是 (Y)</option>
        <option value="N" ${{cur.strictUsable==='N'?'selected':''}}>否 (N)</option>
      </select>
    </label>
    ${{item.pack === 'B' ? `
    <label>相对初稿：QualityLoop 收益
      <select onchange="setItemVal('${{item.slotId}}','qlBenefit', this.value)">
        <option value="">-- 请选择 --</option>
        <option value="improved" ${{cur.qlBenefit==='improved'?'selected':''}}>明显改进 (improved)</option>
        <option value="neutral" ${{cur.qlBenefit==='neutral'?'selected':''}}>基本持平 (neutral)</option>
        <option value="regressed" ${{cur.qlBenefit==='regressed'?'selected':''}}>发生退化 (regressed)</option>
      </select>
    </label>` : ''}}
  `;

  return `
    <div class="card">
      <div class="card-head">
        <div><strong>${{item.slotId}}</strong> · ${{item.taskTitle}}</div>
        <span class="badge">${{item.taskId}}</span>
      </div>
      <div class="note">${{item.pairNote}} ${{item.technicalNote || ''}}</div>
      <div class="media-grid">
        <div>
          ${{item.video ? `<video controls loop preload="metadata" src="${{item.video}}"></video>` : `<div class="note">（无 MP4 视频，请查看右侧 6 张关键帧）</div>`}}
        </div>
        <div class="kfs">
          ${{item.keyframes.map((kf, i) => `<a href="${{kf}}" target="_blank"><img src="${{kf}}" alt="KF ${{i+1}}" /></a>`).join('')}}
        </div>
      </div>
      <div class="rubric">
        ${{scoreSelects}}
        ${{extraSelects}}
      </div>
      <textarea placeholder="请填写本条作品的原始人工评语（将原样保留，不做改写）..." oninput="setItemVal('${{item.slotId}}','comment', this.value)">${{cur.comment || ''}}</textarea>
    </div>
  `;
}}

function renderPanels() {{
  const pA = document.getElementById('panel-A');
  const pairCur = state.pairs['A-B02'] || {{}};
  pA.innerHTML = DATA.packA.map(renderItem).join('') + `
    <div class="pair-box">
      <strong>B02-01 初稿双盲偏好选择（A-B02-Option-1 vs A-B02-Option-2）</strong>
      <div class="rubric">
        <label>整体偏好
          <select onchange="setPairVal('A-B02','preference', this.value)">
            <option value="">-- 请选择 --</option>
            <option value="A-B02-Option-1" ${{pairCur.preference==='A-B02-Option-1'?'selected':''}}>更偏好 Option-1</option>
            <option value="A-B02-Option-2" ${{pairCur.preference==='A-B02-Option-2'?'selected':''}}>更偏好 Option-2</option>
            <option value="tie" ${{pairCur.preference==='tie'?'selected':''}}>打平 (tie)</option>
          </select>
        </label>
      </div>
      <textarea placeholder="B02-01 初稿对比理由..." oninput="setPairVal('A-B02','reason', this.value)">${{pairCur.reason || ''}}</textarea>
    </div>
  `;
  const pB = document.getElementById('panel-B');
  pB.innerHTML = DATA.packB.map(renderItem).join('');
}}

function switchTab(t) {{
  document.getElementById('panel-A').style.display = t === 'A' ? '' : 'none';
  document.getElementById('panel-B').style.display = t === 'B' ? '' : 'none';
  document.getElementById('tab-A').classList.toggle('active', t === 'A');
  document.getElementById('tab-B').classList.toggle('active', t === 'B');
}}

function exportScoresJSON() {{
  const blob = new Blob([JSON.stringify({{exportedAt: new Date().toISOString(), ...state}}, null, 2)], {{type: 'application/json'}});
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = 'q5-model-eval-blind-scores.json';
  a.click();
}}

function exportScoresCSV() {{
  const cols = ['slotId','aesthetics','designQuality','layoutTypography','subjectIntegrity','motionTiming','promptFaithfulness','overallFinish','textOverlap','elementOcclusion','strictUsable','qlBenefit','comment'];
  const all = [...DATA.packA, ...DATA.packB];
  const lines = [cols.join(',')];
  for (const it of all) {{
    const s = state.items[it.slotId] || {{}};
    lines.push(cols.map(c => c === 'slotId' ? it.slotId : JSON.stringify(s[c] ?? '')).join(','));
  }}
  const blob = new Blob([lines.join('\\n') + '\\n'], {{type: 'text/csv;charset=utf-8'}});
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = 'q5-model-eval-blind-scores.csv';
  a.click();
}}

renderPanels();
</script>
</body>
</html>
"""
    (OUT_ROOT / "index.html").write_text(html_doc, encoding="utf-8")
    print(f"Blind-review pack built successfully at: {OUT_ROOT / 'index.html'}")
    print(f"  Pack A items: {len(pack_a_items)} | Pack B items: {len(pack_b_items)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
