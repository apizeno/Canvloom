#!/usr/bin/env python3
"""Canvloom Local Audio Audition & A/B Comparison Workbench (Port 8766).

Provides an interactive local browser audition studio for the two user HTML templates'
MIT-licensed original audio replacement:
  - `tpl-star-rain-newyear`  (16.05s)
  - `tpl-christmas-code-letter` (22.00s)

Capabilities:
  - Separate audition tabs/sections for both templates
  - Candidate A vs Candidate B BGM comparison
  - Solo BGM playback, Solo SFX playback, and Full Mixed MP4 playback (16:9 & 9:16)
  - Timeline anchor table synced with visual cue timestamps
  - Loudness & volume info (`meanVolumeDb`, `maxVolumeDb`, 48kHz stereo)
  - Explicit visible License Status (MIT commercial & open-source redistribution allowed)
  - Text notes, local JSON auto-persistence, standalone Export JSON, reload recovery
"""

from __future__ import annotations

import argparse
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
AUDIO_ROOT = REPO_ROOT / "frontend" / "public" / "motion" / "audio" / "user_templates"
DEFAULT_BATCH = "q8-user-templates-licensed-audio-20261231"
DATA_ROOT = REPO_ROOT / "data" / "motion-quality" / DEFAULT_BATCH

HTML = r"""<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>Canvloom · 用户模板正式音频试听与 A/B 对比工作台</title>
<style>
  :root { --bg:#0d1017; --card:#161b26; --panel:#1e2536; --border:#2b3449; --text:#eef2f8; --muted:#9aa5b8; --accent:#4f8cff; --ok:#22c55e; --warn:#f59e0b; }
  * { box-sizing:border-box; }
  body { margin:0; background:var(--bg); color:var(--text); font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif; line-height:1.5; }
  header { position:sticky; top:0; z-index:10; display:flex; flex-wrap:wrap; align-items:center; justify-content:space-between; gap:12px; padding:14px 24px; background:rgba(13,16,23,.94); border-bottom:1px solid var(--border); backdrop-filter:blur(10px); }
  h1 { margin:0; font-size:16px; }
  .sub { font-size:12px; color:var(--muted); }
  .actions { display:flex; gap:8px; align-items:center; flex-wrap:wrap; }
  .btn { padding:7px 12px; border-radius:8px; border:1px solid var(--border); background:var(--panel); color:var(--text); cursor:pointer; font-size:12.5px; font-weight:500; }
  .btn:hover { border-color:var(--accent); }
  .btn.primary { background:var(--ok); border-color:var(--ok); color:#07140b; font-weight:650; }
  .badge { display:inline-block; padding:2px 8px; border-radius:999px; font-size:11px; font-weight:600; background:rgba(34,197,94,.16); color:#4ade80; border:1px solid rgba(34,197,94,.38); }
  .badge.warn { background:rgba(245,158,11,.16); color:#fbbf24; border-color:rgba(245,158,11,.38); }
  main { max-width:1360px; margin:0 auto; padding:20px 24px 60px; display:grid; gap:22px; }
  .tpl-card { background:var(--card); border:1px solid var(--border); border-radius:14px; padding:18px 20px; display:grid; gap:14px; }
  .head { display:flex; flex-wrap:wrap; align-items:center; justify-content:space-between; gap:10px; border-bottom:1px solid var(--border); padding-bottom:10px; }
  .grid-2 { display:grid; grid-template-columns:1fr 1fr; gap:14px; }
  @media (max-width:920px) { .grid-2 { grid-template-columns:1fr; } }
  .box { background:var(--panel); border:1px solid var(--border); border-radius:10px; padding:12px 14px; display:grid; gap:8px; }
  .box h3 { margin:0; font-size:13.5px; }
  video { width:100%; max-height:320px; background:#000; border-radius:8px; }
  audio { width:100%; height:36px; }
  table { width:100%; border-collapse:collapse; font-size:12px; }
  th, td { text-align:left; padding:6px 8px; border-bottom:1px solid var(--border); }
  th { color:var(--muted); font-weight:600; }
  textarea { width:100%; min-height:70px; background:var(--bg); color:var(--text); border:1px solid var(--border); border-radius:8px; padding:8px 10px; font-family:inherit; font-size:13px; }
  .stars { display:flex; gap:6px; }
  .star { padding:5px 12px; border-radius:6px; border:1px solid var(--border); background:var(--bg); color:var(--muted); cursor:pointer; font-weight:600; }
  .star.sel { background:var(--accent); color:#fff; border-color:var(--accent); }
  .status { font-size:12px; color:#4ade80; }
</style>
</head>
<body>
<header>
  <div>
    <h1>Canvloom · 两个用户 HTML 模板正式音频试听与 A/B 对比工作台</h1>
    <div class="sub">所有可选音频均已通过 MIT 商业与开源再分发许可证审查 · 严禁列出 license_unknown 资产</div>
  </div>
  <div class="actions">
    <span id="save-status" class="status"></span>
    <button class="btn" onclick="exportScores()">⬇ 导出评分 JSON</button>
    <button class="btn primary" onclick="saveScores(false)">💾 保存听感评审</button>
  </div>
</header>
<main id="app"></main>
<script>
const state = {
  schemaVersion: "1.0",
  batchId: "q8-user-templates-licensed-audio-20261231",
  templates: {
    "tpl-star-rain-newyear": { preferredCandidate: "A", score: null, note: "" },
    "tpl-christmas-code-letter": { preferredCandidate: "A", score: null, note: "" }
  },
  manifests: {}
};

function setStatus(msg) {
  document.getElementById('save-status').textContent = msg;
}

async function init() {
  try {
    const [mRes, sRes] = await Promise.all([fetch('/api/manifests'), fetch('/api/scores')]);
    if (mRes.ok) state.manifests = await mRes.json();
    if (sRes.ok) {
      const saved = await sRes.json();
      if (saved && saved.templates) {
        Object.keys(state.templates).forEach(k => {
          if (saved.templates[k]) Object.assign(state.templates[k], saved.templates[k]);
        });
      }
    }
  } catch (e) {}
  render();
}

function seekVideo(vidId, sec) {
  const v = document.getElementById(vidId);
  if (v) { v.currentTime = sec; v.play().catch(() => {}); }
}

function render() {
  const root = document.getElementById('app');
  root.innerHTML = '';
  const defs = [
    {
      id: "tpl-star-rain-newyear",
      dir: "star_rain_newyear",
      title: "星雨迎新 2027 (tpl-star-rain-newyear · 16.05s)",
      mp4_16_9: "/mp4/star_rain_16_9_licensed.mp4",
      mp4_9_16: "/mp4/star_rain_9_16_licensed.mp4",
      sfx: [
        ["countdown.wav", "倒计时滴答与低音脉冲 (0.0–3.0s)"],
        ["particle_air.wav", "粒子文字柔和气流提示 (3.0/5.2/8.0/10.7s)"],
        ["midnight_chime.wav", "零点钟声与高频光亮 (12.8s)"]
      ],
      fontNote: "系统字体，无许可证限制"
    },
    {
      id: "tpl-christmas-code-letter",
      dir: "christmas_code_letter",
      title: "代码信笺圣诞贺卡 (tpl-christmas-code-letter · 22.00s)",
      mp4_16_9: "/mp4/christmas_16_9_licensed.mp4",
      mp4_9_16: "/mp4/christmas_9_16_licensed.mp4",
      sfx: [
        ["star_drop.wav", "星光落水提示音 (2.0s)"],
        ["ripple.wav", "水面涟漪水滴音 (2.05s)"],
        ["gift_open.wav", "礼物出现/打开与 Merry Christmas 收束音 (15.3/17.0/19.1s)"]
      ],
      fontNote: "原始内嵌 OTF 字体为 license_unknown 已排除（当前使用回退字体）；音频已替换为 MIT 原创正式音频"
    }
  ];

  defs.forEach(def => {
    const man = state.manifests[def.id] || { tracks: [], events: [] };
    const st = state.templates[def.id];
    const sec = document.createElement('section');
    sec.className = 'tpl-card';
    sec.innerHTML = `
      <div class="head">
        <div>
          <strong>${def.title}</strong>
          <div class="sub">${def.fontNote}</div>
        </div>
        <div class="actions">
          <span class="badge">License: MIT · 商用与开源再分发已确认</span>
          <span class="badge">CONFIGURED_WITH_LICENSED_AUDIO</span>
        </div>
      </div>

      <div class="grid-2">
        <div class="box">
          <h3>完整混音成片试听（16:9 · H.264 + AAC 48kHz）</h3>
          <video id="vid-${def.id}" src="${def.mp4_16_9}" controls playsinline></video>
          <div class="sub">点击下方时间轴锚点可同步跳转并核验音画同步（目标误差 ≤ 80ms）</div>
        </div>
        <div class="box">
          <h3>9:16 竖屏混音成片试听（H.264 + AAC 48kHz）</h3>
          <video src="${def.mp4_9_16}" controls playsinline></video>
        </div>
      </div>

      <div class="grid-2">
        <div class="box">
          <h3>BGM 候选 A / B 单独对比</h3>
          <div><span class="sub">候选 A（主选 · 温暖钢琴与弦乐铺底 · bgm.wav）</span><audio controls src="/audio/${def.dir}/bgm.wav"></audio></div>
          <div><span class="sub">候选 B（备选 · 钢片琴与空灵弦乐 · bgm_candidate_b.wav）</span><audio controls src="/audio/${def.dir}/bgm_candidate_b.wav"></audio></div>
          <div class="actions">
            <span class="sub">偏好候选：</span>
            <button class="btn pref-btn ${st.preferredCandidate==='A'?'primary':''}" data-tpl="${def.id}" data-cand="A" onclick="setPref('${def.id}','A')">选择候选 A</button>
            <button class="btn pref-btn ${st.preferredCandidate==='B'?'primary':''}" data-tpl="${def.id}" data-cand="B" onclick="setPref('${def.id}','B')">选择候选 B</button>
          </div>
        </div>
        <div class="box">
          <h3>SFX 独立分轨试听</h3>
          ${def.sfx.map(([fn, lbl]) => `<div><span class="sub">${lbl} (${fn})</span><audio controls src="/audio/${def.dir}/${fn}"></audio></div>`).join('')}
        </div>
      </div>

      <div class="grid-2">
        <div class="box">
          <h3>音画同步时间轴锚点（点击跳转试听）</h3>
          <table>
            <thead><tr><th>时间</th><th>事件</th><th>音轨</th><th>操作</th></tr></thead>
            <tbody>
              ${(man.events || []).map(ev => `<tr><td>${ev.timeSec.toFixed(2)}s</td><td>${ev.event}</td><td>${ev.track}</td><td><button class="btn" style="padding:2px 8px;font-size:11px" onclick="seekVideo('vid-${def.id}', ${ev.timeSec})">▶ 跳转</button></td></tr>`).join('')}
            </tbody>
          </table>
        </div>
        <div class="box">
          <h3>音量响度、许可证清单与听感评分</h3>
          <table>
            <thead><tr><th>文件</th><th>均值/峰值 dB</th><th>格式</th><th>许可证</th></tr></thead>
            <tbody>
              ${(man.tracks || []).map(tr => `<tr><td>${tr.fileName}</td><td>${tr.meanVolumeDb} / ${tr.maxVolumeDb} dB</td><td>${tr.sampleRate}Hz ${tr.channels}ch</td><td><span class="badge">${tr.license}</span></td></tr>`).join('')}
            </tbody>
          </table>
          <div style="margin-top:8px">
            <div class="sub" style="margin-bottom:4px">听感综合评分 (1~5)：</div>
            <div class="stars">${[1,2,3,4,5].map(n => `<button class="star score-btn ${st.score===n?'sel':''}" data-tpl="${def.id}" data-val="${n}" onclick="setScore('${def.id}',${n})">${n}</button>`).join('')}</div>
          </div>
          <textarea placeholder="填写听感评价、音画同步体验或替换意见..." oninput="setNote('${def.id}', this.value)">${st.note || ''}</textarea>
        </div>
      </div>
    `;
    root.appendChild(sec);
  });
}

function updateSelectionStyles(id) {
  const st = state.templates[id];
  document.querySelectorAll(`.pref-btn[data-tpl="${id}"]`).forEach(btn => {
    btn.classList.toggle('primary', btn.dataset.cand === st.preferredCandidate);
  });
  document.querySelectorAll(`.score-btn[data-tpl="${id}"]`).forEach(btn => {
    btn.classList.toggle('sel', Number(btn.dataset.val) === st.score);
  });
}

function setPref(id, cand) { state.templates[id].preferredCandidate = cand; updateSelectionStyles(id); saveScores(true); }
function setScore(id, val) { state.templates[id].score = val; updateSelectionStyles(id); saveScores(true); }
function setNote(id, txt) { state.templates[id].note = txt; saveScores(true); }

async function saveScores(silent) {
  const payload = { schemaVersion: state.schemaVersion, batchId: state.batchId, templates: state.templates, updatedAtUtc: new Date().toISOString() };
  try {
    const r = await fetch('/api/scores', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload) });
    if (!r.ok) throw new Error('HTTP ' + r.status);
    setStatus(silent ? '已自动保存 ' + new Date().toLocaleTimeString() : '✅ 听感评分已保存');
  } catch (e) { setStatus('❌ 保存失败: ' + e.message); }
}

function exportScores() {
  const payload = { schemaVersion: state.schemaVersion, batchId: state.batchId, templates: state.templates, updatedAtUtc: new Date().toISOString() };
  const a = document.createElement('a');
  a.href = URL.createObjectURL(new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' }));
  a.download = 'user-template-audio-audition-scores.json';
  a.click();
  setStatus('⬇ 已导出评分 JSON');
}

init();
</script>
</body>
</html>
"""


def make_handler(data_dir: Path):
    scores_file = data_dir / "user-template-audio-audition-scores.json"
    write_lock = threading.Lock()

    class Handler(http.server.BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            pass

        def _send_file(self, fp: Path):
            if not fp.exists() or not fp.is_file():
                self.send_error(404)
                return
            size = fp.stat().st_size
            ctype, _ = mimetypes.guess_type(str(fp))
            ctype = ctype or "application/octet-stream"
            rng = self.headers.get("Range")
            if rng and rng.startswith("bytes="):
                spec = rng[6:].split(",")[0]
                s0, s1 = spec.split("-")
                start = int(s0) if s0 else 0
                end = min(int(s1) if s1 else size - 1, size - 1)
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

        def do_GET(self):
            p = urlparse(self.path).path
            if p in ("/", "/index.html"):
                raw = HTML.encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "text/html; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return
            if p == "/api/manifests":
                out = {}
                for tid, sub in (("tpl-star-rain-newyear", "star_rain_newyear"), ("tpl-christmas-code-letter", "christmas_code_letter")):
                    mp = AUDIO_ROOT / sub / "manifest.json"
                    if mp.exists():
                        out[tid] = json.loads(mp.read_text(encoding="utf-8"))
                raw = json.dumps(out, ensure_ascii=False).encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return
            if p == "/api/scores":
                raw = scores_file.read_bytes() if scores_file.exists() else b"{}"
                self.send_response(200)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return
            if p.startswith("/audio/"):
                rel = p[len("/audio/"):]
                if ".." in rel:
                    self.send_error(400)
                    return
                self._send_file(AUDIO_ROOT / rel)
                return
            if p.startswith("/mp4/"):
                rel = p[len("/mp4/"):]
                if ".." in rel or "/" in rel:
                    self.send_error(400)
                    return
                self._send_file(data_dir / rel)
                return
            self.send_error(404)

        def do_POST(self):
            p = urlparse(self.path).path
            if p == "/api/scores":
                n = int(self.headers.get("Content-Length", "0"))
                body = self.rfile.read(n)
                obj = json.loads(body.decode("utf-8"))
                data_dir.mkdir(parents=True, exist_ok=True)
                with write_lock:
                    fd, tmp = tempfile.mkstemp(prefix=".aud_", suffix=".tmp", dir=str(data_dir))
                    with os.fdopen(fd, "wb") as f:
                        f.write(json.dumps(obj, ensure_ascii=False, indent=2).encode("utf-8"))
                        f.flush()
                        os.fsync(f.fileno())
                    os.replace(tmp, scores_file)
                resp = b'{"ok":true}'
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(resp)))
                self.end_headers()
                self.wfile.write(resp)
                return
            self.send_error(404)

    return Handler


class ThreadingHTTPServer(socketserver.ThreadingMixIn, http.server.HTTPServer):
    daemon_threads = True


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--port", type=int, default=8766)
    parser.add_argument("--data-dir", type=Path, default=DATA_ROOT)
    args = parser.parse_args()
    srv = ThreadingHTTPServer(("127.0.0.1", args.port), make_handler(args.data_dir))
    print(f"Canvloom Audio Audition Workbench listening on http://127.0.0.1:{args.port}/", flush=True)
    srv.serve_forever()


if __name__ == "__main__":
    main()
