#!/usr/bin/env python3
"""
Build Q5 Final Valid G1 Exploratory Blind Comparison Workbench (Frozen G0 vs Valid G1 on B02-01).

- Re-randomizes frozen Round-1 G0 draft and valid Final G1 draft into 2 anonymous slots.
- Strictly deduplicates G1 Final == G1 Draft (rolledBack=true, rev-000, identical SHA-256).
- Preserves the 7-dimension 1-5 scoring rubric (unchanged historical scoring formula) AND adds
  the 5 extra diagnostic fields required by Q5 Final G1 review without altering the 7-dim average.
- Discloses that maintainer previously viewed G0 (exploratory comparison).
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
OUT_ROOT = DATA_ROOT / "q5-final-g1-blind-pack"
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
    g1_dir = DATA_ROOT / "q5-final-b02-g1-visual-ref-valid" / "B02-01"

    candidates = [
        {
            "group": "G0",
            "label": "Frozen Round-1 G0 (Static Compatibility, 0 visual refs)",
            "mp4": g0_dir / "draft" / "video.mp4",
            "kfDir": g0_dir / "draft",
            "html": g0_dir / "draft.html",
        },
        {
            "group": "G1-valid",
            "label": "Final Valid G1 (Visual References ON, ref-b02-diagram-mechanism v1.0.0: 2 images Planning + 1 image Implementing)",
            "mp4": g1_dir / "draft" / "video.mp4",
            "kfDir": g1_dir / "draft",
            "html": g1_dir / "draft.html",
        },
    ]

    rng = random.Random(2026121701)
    rng.shuffle(candidates)

    items: list[dict[str, Any]] = []
    unblind: dict[str, Any] = {
        "schemaVersion": "q5-final-g1-unblind-key/v1",
        "generatedAt": datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z"),
        "warning": "DO NOT OPEN BEFORE HUMAN SCORING IS COMPLETE",
        "exploratoryNotice": "Maintainer previously viewed G0 in Round 1/2; this comparison is exploratory rather than strictly independent blind.",
        "slots": [],
        "deduplicated": [
            {
                "group": "G1-valid",
                "reason": "rolledBack=true, selectedRevisionId=rev-000 (repair failed Layer-1 technical gate score=40; Final HTML/MP4 identical to Draft)",
                "draftHtmlSha256": sha256_file(g1_dir / "draft.html"),
                "finalHtmlSha256": sha256_file(g1_dir / "source.html"),
                "mp4Sha256": sha256_file(g1_dir / "draft" / "video.mp4"),
            }
        ],
    }

    for idx, cand in enumerate(candidates, start=1):
        slot_id = f"FG1-Option-{idx}"
        dst_mp4 = MEDIA_DIR / f"{slot_id}.mp4"
        shutil.copy2(cand["mp4"], dst_mp4)
        kfs = copy_keyframes(cand["kfDir"], MEDIA_DIR, slot_id)
        items.append({
            "slotId": slot_id,
            "taskId": "B02-01",
            "taskTitle": f"B02 知识图解与因果流程（固态电池）· Option-{idx}",
            "note": "匿名随机排列（已隐藏实验组别、参考附带状态、Token 用量与自动审片得分；G1 终稿与初稿完全一致已按规则去重）",
            "video": f"media/{dst_mp4.name}",
            "keyframes": kfs,
        })
        unblind["slots"].append({
            "slotId": slot_id,
            "group": cand["group"],
            "label": cand["label"],
            "htmlSha256": sha256_file(cand["html"]),
            "mp4Sha256": sha256_file(dst_mp4),
        })

    (OUT_ROOT / "unblind-key-DO-NOT-OPEN-BEFORE-SCORING.json").write_text(
        json.dumps(unblind, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
    )

    payload_json = json.dumps({"items": items}, ensure_ascii=False)
    html_doc = f"""<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>Canvloom Q5 最终 G1 视觉参考验证 · 探索性匿名比较工作台</title>
<style>
  :root {{ --bg: #0f1117; --card: #181b23; --border: #2a2f3d; --text: #e6e9f2; --muted: #9aa3b2; --accent: #5b8cff; --ok: #2ecc71; }}
  * {{ box-sizing: border-box; }}
  body {{ margin: 0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif; background: var(--bg); color: var(--text); padding: 24px; line-height: 1.5; }}
  .wrap {{ max-width: 1280px; margin: 0 auto; }}
  header {{ display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 16px; border-bottom: 1px solid var(--border); padding-bottom: 16px; margin-bottom: 16px; }}
  h1 {{ margin: 0; font-size: 22px; }}
  .sub {{ color: var(--muted); font-size: 13px; margin-top: 4px; }}
  .notice {{ background: #262015; border: 1px solid #6b5323; color: #f6d38b; padding: 12px 16px; border-radius: 8px; margin-bottom: 18px; font-size: 13px; }}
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
  .section-label {{ font-size: 13px; font-weight: 700; color: #9ec0ff; margin: 16px 0 8px; padding-top: 12px; border-top: 1px solid var(--border); }}
  .rubric {{ display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 12px; }}
  label {{ display: flex; flex-direction: column; gap: 4px; font-size: 13px; color: var(--muted); }}
  select, textarea {{ background: #10131a; color: var(--text); border: 1px solid var(--border); border-radius: 6px; padding: 8px; font-size: 13px; }}
  textarea {{ width: 100%; min-height: 68px; margin-top: 10px; }}
  .pair-box {{ background: #141926; border: 1px dashed var(--accent); border-radius: 10px; padding: 16px; margin-bottom: 22px; }}
  .saved-toast {{ color: var(--ok); font-size: 13px; }}
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div>
      <h1>Canvloom Q5 最终 G1 视觉参考验证 · 探索性匿名比较工作台（B02-01）</h1>
      <div class="sub">冻结历史 G0 vs 最后一条有效 G1（G1 终稿=初稿已按规则去重）· 保留原七维计分口径 + 五项内容/参考诊断项</div>
    </div>
    <div class="actions">
      <button class="primary" onclick="exportJSON()">导出评分 JSON</button>
      <button class="secondary" onclick="exportCSV()">导出评分 CSV</button>
      <span id="toast" class="saved-toast"></span>
    </div>
  </header>

  <div class="notice">
    <strong>探索性盲评说明：</strong>历史 G0 作品此前已被维护者观看过，可能被识别，因此本轮属于<strong>探索性比较</strong>，而非严格独立盲评。下方额外诊断项独立记录，不改变历史七维评分均分计算口径。
  </div>

  <div id="panel"></div>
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
const STORAGE_KEY = 'canvloom_q5_final_g1_blind_v1';
let state = JSON.parse(localStorage.getItem(STORAGE_KEY) || '{{"items":{{}},"pair":{{}}}}');

function save() {{
  localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
  document.getElementById('toast').textContent = '已自动暂存 ' + new Date().toLocaleTimeString();
}}
function setItemVal(slotId, k, v) {{
  state.items[slotId] = state.items[slotId] || {{}};
  state.items[slotId][k] = v;
  save();
}}
function setPairVal(k, v) {{
  state.pair[k] = v;
  save();
}}
function sel(slotId, k, label, opts, curVal) {{
  return `<label>${{label}}<select onchange="setItemVal('${{slotId}}','${{k}}', this.value)"><option value="">-- 请选择 --</option>${{opts.map(([v, t]) => `<option value="${{v}}" ${{curVal===v?'selected':''}}>${{t}}</option>`).join('')}}</select></label>`;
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
      <div class="section-label">一、历史统一七维评分与基础可用性（计分口径不变）</div>
      <div class="rubric">
        ${{scoreSelects}}
        ${{sel(item.slotId, 'textOverlap', '文字重叠', [['none','无 (none)'],['minor','轻微 (minor)'],['severe','严重 (severe)']], cur.textOverlap)}}
        ${{sel(item.slotId, 'elementOcclusion', '元素遮挡', [['none','无 (none)'],['minor','轻微 (minor)'],['severe','严重 (severe)']], cur.elementOcclusion)}}
        ${{sel(item.slotId, 'strictUsable', '严格可用性', [['Y','是 (Y)'],['N','否 (N)']], cur.strictUsable)}}
      </div>
      <div class="section-label">二、额外诊断项（独立记录，不计入七维均分）</div>
      <div class="rubric">
        ${{sel(item.slotId, 'clearTheme', '主题是否明确', [['clear','明确'],['partial','一般'],['unclear','不明确']], cur.clearTheme)}}
        ${{sel(item.slotId, 'audienceUnderstandable', '普通观众能否理解内容', [['yes','能理解'],['partial','部分理解'],['no','难以理解']], cur.audienceUnderstandable)}}
        ${{sel(item.slotId, 'infoPracticalValue', '信息是否具有实际价值', [['high','高价值'],['medium','一般'],['low','空洞笼统']], cur.infoPracticalValue)}}
        ${{sel(item.slotId, 'narrativeProgression', '叙事是否具有合理信息递进', [['good','清晰递进'],['partial','一般'],['poor','缺乏起承转合']], cur.narrativeProgression)}}
        ${{sel(item.slotId, 'mechanicalRefCopy', '是否机械复制参考案例设计', [['no','无机械复制'],['partial','局部借鉴'],['yes','机械照搬']], cur.mechanicalRefCopy)}}
      </div>
      <textarea placeholder="请填写原始人工评语（将原样保留）..." oninput="setItemVal('${{item.slotId}}','comment', this.value)">${{cur.comment || ''}}</textarea>
    </div>`;
}}
function render() {{
  const p = state.pair || {{}};
  document.getElementById('panel').innerHTML = DATA.items.map(renderItem).join('') + `
    <div class="pair-box">
      <strong>B02-01 最终探索性成对偏好（FG1-Option-1 vs FG1-Option-2）</strong>
      <div class="rubric" style="margin-top:10px;">
        <label>整体偏好
          <select onchange="setPairVal('preference', this.value)">
            <option value="">-- 请选择 --</option>
            <option value="FG1-Option-1" ${{p.preference==='FG1-Option-1'?'selected':''}}>更偏好 FG1-Option-1</option>
            <option value="FG1-Option-2" ${{p.preference==='FG1-Option-2'?'selected':''}}>更偏好 FG1-Option-2</option>
            <option value="tie" ${{p.preference==='tie'?'selected':''}}>打平 (tie)</option>
          </select>
        </label>
      </div>
      <textarea placeholder="请简述偏好理由及参考图是否带来可感知的设计变化..." oninput="setPairVal('reason', this.value)">${{p.reason || ''}}</textarea>
    </div>`;
}}
function exportJSON() {{
  const blob = new Blob([JSON.stringify({{exportedAt: new Date().toISOString(), ...state}}, null, 2)], {{type: 'application/json'}});
  const a = document.createElement('a'); a.href = URL.createObjectURL(blob); a.download = 'q5-final-g1-blind-scores.json'; a.click();
}}
function exportCSV() {{
  const cols = ['slotId','aesthetics','designQuality','layoutTypography','subjectIntegrity','motionTiming','promptFaithfulness','overallFinish','textOverlap','elementOcclusion','strictUsable','clearTheme','audienceUnderstandable','infoPracticalValue','narrativeProgression','mechanicalRefCopy','comment'];
  const lines = [cols.join(',')];
  for (const it of DATA.items) {{
    const s = state.items[it.slotId] || {{}};
    lines.push(cols.map(c => c === 'slotId' ? it.slotId : JSON.stringify(s[c] ?? '')).join(','));
  }}
  const blob = new Blob([lines.join('\\n') + '\\n'], {{type: 'text/csv;charset=utf-8'}});
  const a = document.createElement('a'); a.href = URL.createObjectURL(blob); a.download = 'q5-final-g1-blind-scores.csv'; a.click();
}}
render();
</script>
</body>
</html>
"""
    (OUT_ROOT / "index.html").write_text(html_doc, encoding="utf-8")
    print(f"Final G1 blind-review workbench built at: {OUT_ROOT / 'index.html'}")
    print(f"  Slots: {len(items)} (G1 final == draft strictly deduplicated)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
