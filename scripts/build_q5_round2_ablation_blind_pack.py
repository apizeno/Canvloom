#!/usr/bin/env python3
"""
Build Q5 Round-2 Exploratory Ablation Blind-Review Pack (G0 frozen vs G1 vs G2 on B02-01).

- Re-randomizes G0 (frozen 03-b02-gemini draft), G1 draft, and G2 draft into 3 anonymous slots.
- Deduplicates Final == Draft (both G1 rev-000 and G2 rolledBack rev-000 are identical to Draft).
- Hides experiment group labels, token usage, call counts, and VLM critique scores.
- Explicitly discloses that maintainer previously viewed G0, so this is an exploratory comparison.
"""

from __future__ import annotations

import hashlib
import json
import random
import shutil
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parent.parent
DATA_ROOT = REPO_ROOT / "data" / "motion-quality"
OUT_ROOT = DATA_ROOT / "q5-round2-ablation-blind-pack"
MEDIA_DIR = OUT_ROOT / "media"


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def copy_keyframes(src_dir: Path, dst_dir: Path, prefix: str) -> list[str]:
    dst_dir.mkdir(parents=True, exist_ok=True)
    rels: list[str] = []
    for i in range(1, 7):
        kf = src_dir / f"keyframe-{i:02d}.jpg"
        if kf.exists():
            dst = dst_dir / f"{prefix}-kf-{i:02d}.jpg"
            shutil.copy2(kf, dst)
            rels.append(f"media/{dst.name}")
    return rels


def main() -> int:
    if OUT_ROOT.exists():
        shutil.rmtree(OUT_ROOT)
    MEDIA_DIR.mkdir(parents=True, exist_ok=True)

    g0_dir = DATA_ROOT / "q5-model-eval-03-b02-gemini" / "B02-01"
    g0_final_supp = DATA_ROOT / "q5-model-eval-blind-pack" / "media" / "B-B02-Clip-1.mp4"
    g1_dir = DATA_ROOT / "q5-round2-b02-g1-visual-ref" / "B02-01"
    g2_dir = DATA_ROOT / "q5-round2-b02-g2-primitives" / "B02-01"

    draft_candidates = [
        {
            "group": "G0",
            "label": "Frozen Round-1 G0 (Static Compatibility)",
            "mp4": g0_dir / "draft" / "video.mp4",
            "kfDir": g0_dir / "draft",
            "html": g0_dir / "draft.html",
        },
        {
            "group": "G1",
            "label": "Round-2 G1 (Visual References ON — fell back to no_admitted_reference_fallback)",
            "mp4": g1_dir / "draft" / "video.mp4",
            "kfDir": g1_dir / "draft",
            "html": g1_dir / "draft.html",
        },
        {
            "group": "G2",
            "label": "Round-2 G2 (Q5 Primitives ON — 4 contracts injected, 0/4 called by model)",
            "mp4": g2_dir / "draft" / "video.mp4",
            "kfDir": g2_dir / "draft",
            "html": g2_dir / "draft.html",
        },
    ]

    rng = random.Random(2026121602)
    rng.shuffle(draft_candidates)

    pack_a_items: list[dict[str, Any]] = []
    unblind: dict[str, Any] = {
        "schemaVersion": "q5-round2-ablation-unblind-key/v1",
        "generatedAt": datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z"),
        "warning": "DO NOT OPEN BEFORE HUMAN SCORING IS COMPLETE",
        "exploratoryNotice": "Maintainer previously viewed G0 in Round 1; this 3-way comparison is exploratory rather than strictly independent blind.",
        "packA_draft": [],
        "packB_final": [],
        "deduplicated": [
            {
                "group": "G1",
                "reason": "selectedRevisionId=rev-000 (critique JSON error degraded; Final HTML/MP4 identical to Draft)",
                "htmlSha256": sha256_file(g1_dir / "source.html"),
                "mp4Sha256": sha256_file(g1_dir / "draft" / "video.mp4"),
            },
            {
                "group": "G2",
                "reason": "rolledBack=true, selectedRevisionId=rev-000 (repair failed Layer-1 technical gate score=10; Final HTML/MP4 identical to Draft)",
                "htmlSha256": sha256_file(g2_dir / "source.html"),
                "mp4Sha256": sha256_file(g2_dir / "draft" / "video.mp4"),
            },
        ],
    }

    for idx, cand in enumerate(draft_candidates, start=1):
        slot_id = f"R2-A-Option-{idx}"
        dst_mp4 = MEDIA_DIR / f"{slot_id}.mp4"
        shutil.copy2(cand["mp4"], dst_mp4)
        kfs = copy_keyframes(cand["kfDir"], MEDIA_DIR, slot_id)
        pack_a_items.append({
            "slotId": slot_id,
            "pack": "A",
            "taskId": "B02-01",
            "taskTitle": f"B02 知识图解与因果流程（固态电池）· 初稿 Option-{idx}",
            "note": "三作品随机匿名排列（已隐藏实验组别、Token 用量与自动审片得分）",
            "video": f"media/{dst_mp4.name}",
            "keyframes": kfs,
        })
        unblind["packA_draft"].append({
            "slotId": slot_id,
            "group": cand["group"],
            "label": cand["label"],
            "htmlSha256": sha256_file(cand["html"]),
            "mp4Sha256": sha256_file(dst_mp4),
        })

    # Pack B: only G0 has rev-001 != rev-000; G1 & G2 are strictly deduplicated
    pack_b_items: list[dict[str, Any]] = []
    if g0_final_supp.exists():
        slot_id = "R2-B-Clip-1"
        dst_mp4 = MEDIA_DIR / f"{slot_id}.mp4"
        shutil.copy2(g0_final_supp, dst_mp4)
        kfs = copy_keyframes(g0_dir, MEDIA_DIR, slot_id)
        pack_b_items.append({
            "slotId": slot_id,
            "pack": "B",
            "taskId": "B02-01",
            "taskTitle": "B02 知识图解与因果流程 · 唯一与初稿不同的修复终稿（其余两组终稿=初稿已去重）",
            "note": "另两个实验组因最终选定版本与初稿源码/视频完全一致，按规则去重无需重复评分。",
            "video": f"media/{dst_mp4.name}",
            "keyframes": kfs,
        })
        unblind["packB_final"].append({
            "slotId": slot_id,
            "group": "G0",
            "label": "Frozen Round-1 G0 Final (rev-001; previously scored 4.000/5 in Round 1 Pack B)",
            "htmlSha256": sha256_file(g0_dir / "source.html"),
            "mp4Sha256": sha256_file(dst_mp4),
            "supplementaryLocalRender": True,
        })

    (OUT_ROOT / "unblind-key-DO-NOT-OPEN-BEFORE-SCORING.json").write_text(
        json.dumps(unblind, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
    )

    payload_json = json.dumps({"packA": pack_a_items, "packB": pack_b_items}, ensure_ascii=False)
    html_doc = f"""<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>Canvloom Q5 第二轮消融评测 · 探索性匿名三作品对比工作台（G0 / G1 / G2）</title>
<style>
  :root {{ --bg: #0f1117; --card: #181b23; --border: #2a2f3d; --text: #e6e9f2; --muted: #9aa3b2; --accent: #5b8cff; --ok: #2ecc71; --warn: #f39c12; }}
  * {{ box-sizing: border-box; }}
  body {{ margin: 0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif; background: var(--bg); color: var(--text); padding: 24px; line-height: 1.5; }}
  .wrap {{ max-width: 1280px; margin: 0 auto; }}
  header {{ display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 16px; border-bottom: 1px solid var(--border); padding-bottom: 16px; margin-bottom: 16px; }}
  h1 {{ margin: 0; font-size: 22px; }}
  .sub {{ color: var(--muted); font-size: 13px; margin-top: 4px; }}
  .notice {{ background: #262015; border: 1px solid #6b5323; color: #f6d38b; padding: 12px 16px; border-radius: 8px; margin-bottom: 18px; font-size: 13px; }}
  .tabs {{ display: flex; gap: 10px; margin-bottom: 18px; }}
  .tab {{ padding: 10px 18px; border-radius: 8px; border: 1px solid var(--border); background: var(--card); color: var(--text); cursor: pointer; font-weight: 600; }}
  .tab.active {{ background: var(--accent); border-color: var(--accent); color: #fff; }}
  .actions {{ display: flex; gap: 10px; align-items: center; }}
  button.primary {{ background: var(--ok); color: #09130c; border: none; padding: 10px 16px; border-radius: 8px; font-weight: 700; cursor: pointer; }}
  button.secondary {{ background: var(--card); color: var(--text); border: 1px solid var(--border); padding: 10px 14px; border-radius: 8px; cursor: pointer; }}
  .card {{ background: var(--card); border: 1px solid var(--border); border-radius: 12px; padding: 20px; margin-bottom: 22px; }}
  .card-head {{ display: flex; justify-content: space-between; align-items: baseline; flex-wrap: wrap; gap: 8px; margin-bottom: 10px; }}
  .badge {{ background: #26314a; color: #9ec0ff; padding: 3px 10px; border-radius: 999px; font-size: 12px; font-weight: 600; }}
  .note {{ color: var(--muted); font-size: 13px; margin-bottom: 12px; }}
  .media-grid {{ display: grid; grid-template-columns: 1.3fr 1fr; gap: 16px; align-items: start; }}
  @media (max-width: 960px) {{ .media-grid {{ grid-template-columns: 1fr; }} }}
  video {{ width: 100%; border-radius: 8px; background: #000; border: 1px solid var(--border); }}
  .kfs {{ display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }}
  .kfs img {{ width: 100%; border-radius: 6px; border: 1px solid var(--border); display: block; }}
  .rubric {{ display: grid; grid-template-columns: repeat(auto-fill, minmax(210px, 1fr)); gap: 12px; margin-top: 16px; padding-top: 16px; border-top: 1px solid var(--border); }}
  label {{ display: flex; flex-direction: column; gap: 4px; font-size: 13px; color: var(--muted); }}
  select, textarea {{ background: #10131a; color: var(--text); border: 1px solid var(--border); border-radius: 6px; padding: 8px; font-size: 13px; }}
  textarea {{ width: 100%; min-height: 68px; margin-top: 10px; }}
  .rank-box {{ background: #141926; border: 1px dashed var(--accent); border-radius: 10px; padding: 16px; margin-bottom: 22px; }}
  .saved-toast {{ color: var(--ok); font-size: 13px; }}
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div>
      <h1>Canvloom Q5 第二轮消融评测 · 匿名三作品对比工作台（B02-01）</h1>
      <div class="sub">完全隐藏实验组别（G0/G1/G2）、模型用量、Token 与自动审片得分</div>
    </div>
    <div class="actions">
      <button class="primary" onclick="exportJSON()">导出评分 JSON</button>
      <button class="secondary" onclick="exportCSV()">导出评分 CSV</button>
      <span id="toast" class="saved-toast"></span>
    </div>
  </header>

  <div class="notice">
    <strong>探索性盲评说明：</strong>本工作台将冻结的历史 G0 初稿与第二轮新增的两个实验组初稿重新随机匿名排列。由于维护者此前已观看过历史 G0 作品、历史作品可能被识别，因此本轮属于<strong>探索性比较</strong>，而非严格独立盲评。
  </div>

  <div class="tabs">
    <button class="tab active" id="tab-A" onclick="switchTab('A')">评审 A：三作品初稿对比（3 条）</button>
    <button class="tab" id="tab-B" onclick="switchTab('B')">评审 B：终稿对比（1 条，其余 2 组终稿=初稿已去重）</button>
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
const STORAGE_KEY = 'canvloom_q5_round2_ablation_blind_v1';
let state = JSON.parse(localStorage.getItem(STORAGE_KEY) || '{{"items":{{}},"ranking":{{}}}}');

function save() {{
  localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
  document.getElementById('toast').textContent = '已自动暂存 ' + new Date().toLocaleTimeString();
}}
function setItemVal(slotId, k, v) {{
  state.items[slotId] = state.items[slotId] || {{}};
  state.items[slotId][k] = v;
  save();
}}
function setRankVal(k, v) {{
  state.ranking[k] = v;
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
    </label>`).join('');
  return `
    <div class="card">
      <div class="card-head">
        <div><strong>${{item.slotId}}</strong> · ${{item.taskTitle}}</div>
        <span class="badge">${{item.taskId}}</span>
      </div>
      <div class="note">${{item.note}}</div>
      <div class="media-grid">
        <div><video controls loop preload="metadata" src="${{item.video}}"></video></div>
        <div class="kfs">${{item.keyframes.map((kf, i) => `<a href="${{kf}}" target="_blank"><img src="${{kf}}" alt="KF ${{i+1}}" /></a>`).join('')}}</div>
      </div>
      <div class="rubric">
        ${{scoreSelects}}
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
        <label>严格可用性
          <select onchange="setItemVal('${{item.slotId}}','strictUsable', this.value)">
            <option value="">-- 请选择 --</option>
            <option value="Y" ${{cur.strictUsable==='Y'?'selected':''}}>是 (Y)</option>
            <option value="N" ${{cur.strictUsable==='N'?'selected':''}}>否 (N)</option>
          </select>
        </label>
      </div>
      <textarea placeholder="请填写原始人工评语..." oninput="setItemVal('${{item.slotId}}','comment', this.value)">${{cur.comment || ''}}</textarea>
    </div>`;
}}
function render() {{
  const r = state.ranking || {{}};
  document.getElementById('panel-A').innerHTML = DATA.packA.map(renderItem).join('') + `
    <div class="rank-box">
      <strong>B02-01 三作品初稿整体排序偏好（Option-1 / Option-2 / Option-3）</strong>
      <div class="rubric">
        <label>最偏好作品 (第 1 名)
          <select onchange="setRankVal('best', this.value)">
            <option value="">-- 请选择 --</option>
            <option value="R2-A-Option-1" ${{r.best==='R2-A-Option-1'?'selected':''}}>R2-A-Option-1</option>
            <option value="R2-A-Option-2" ${{r.best==='R2-A-Option-2'?'selected':''}}>R2-A-Option-2</option>
            <option value="R2-A-Option-3" ${{r.best==='R2-A-Option-3'?'selected':''}}>R2-A-Option-3</option>
            <option value="tie" ${{r.best==='tie'?'selected':''}}>难分伯仲 (tie)</option>
          </select>
        </label>
        <label>最差作品 (第 3 名)
          <select onchange="setRankVal('worst', this.value)">
            <option value="">-- 请选择 --</option>
            <option value="R2-A-Option-1" ${{r.worst==='R2-A-Option-1'?'selected':''}}>R2-A-Option-1</option>
            <option value="R2-A-Option-2" ${{r.worst==='R2-A-Option-2'?'selected':''}}>R2-A-Option-2</option>
            <option value="R2-A-Option-3" ${{r.worst==='R2-A-Option-3'?'selected':''}}>R2-A-Option-3</option>
            <option value="tie" ${{r.worst==='tie'?'selected':''}}>无明显最差 (tie)</option>
          </select>
        </label>
      </div>
      <textarea placeholder="请简述三作品初稿排序理由（如是否认出历史作品也请注明）..." oninput="setRankVal('reason', this.value)">${{r.reason || ''}}</textarea>
    </div>`;
  document.getElementById('panel-B').innerHTML = DATA.packB.map(renderItem).join('');
}}
function switchTab(t) {{
  document.getElementById('panel-A').style.display = t === 'A' ? '' : 'none';
  document.getElementById('panel-B').style.display = t === 'B' ? '' : 'none';
  document.getElementById('tab-A').classList.toggle('active', t === 'A');
  document.getElementById('tab-B').classList.toggle('active', t === 'B');
}}
function exportJSON() {{
  const blob = new Blob([JSON.stringify({{exportedAt: new Date().toISOString(), ...state}}, null, 2)], {{type: 'application/json'}});
  const a = document.createElement('a'); a.href = URL.createObjectURL(blob); a.download = 'q5-round2-ablation-blind-scores.json'; a.click();
}}
function exportCSV() {{
  const cols = ['slotId','aesthetics','designQuality','layoutTypography','subjectIntegrity','motionTiming','promptFaithfulness','overallFinish','textOverlap','elementOcclusion','strictUsable','comment'];
  const all = [...DATA.packA, ...DATA.packB];
  const lines = [cols.join(',')];
  for (const it of all) {{
    const s = state.items[it.slotId] || {{}};
    lines.push(cols.map(c => c === 'slotId' ? it.slotId : JSON.stringify(s[c] ?? '')).join(','));
  }}
  const blob = new Blob([lines.join('\\n') + '\\n'], {{type: 'text/csv;charset=utf-8'}});
  const a = document.createElement('a'); a.href = URL.createObjectURL(blob); a.download = 'q5-round2-ablation-blind-scores.csv'; a.click();
}}
render();
</script>
</body>
</html>
"""
    (OUT_ROOT / "index.html").write_text(html_doc, encoding="utf-8")
    print(f"Round-2 blind-review pack built at: {OUT_ROOT / 'index.html'}")
    print(f"  Pack A items: {len(pack_a_items)} | Pack B items: {len(pack_b_items)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
