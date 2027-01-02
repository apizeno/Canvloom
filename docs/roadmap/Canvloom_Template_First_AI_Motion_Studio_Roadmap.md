# Canvloom 模板优先 AI 动效工作室（Template-First AI Motion Studio）正式研发路线图

> **文档定位**：Canvloom 面向商业可用性的长期产品方向转型与分阶段实施规划  
> **适用项目**：[apizeno/Canvloom](https://github.com/apizeno/Canvloom)  
> **当前产品版本**：`0.5.0`（默认策略保持 `Static Compatibility`，Q3～Q7 与视觉质量诊断默认关闭）  
> **状态声明**：本文件为**已授权整理的产品路线图文档**，不代表已开始修改生产代码、不代表已启动真实付费评测、不代表 Q8-M4 历史结论改变。所有实施阶段均须在维护者逐阶段授权后方可编码推进。

---

## 1. 产品方向调整依据与核心定位

### 1.1 客观工程与评测依据（历史结论完整保留）

Q0～Q8-M4 的多轮受控真实评测已经客观证明，仅依赖通用大模型从零自由生成完整 HTML/SVG/CSS/GSAP 动效代码，难以稳定达到商业可用水准：

- **Q8-M4 历史结论不变**：`Q8.4 = NOT_ACHIEVED`、`artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL`（有效成片率 `4/8`、盲评总均分 `1.85/5`、商业可用率 `0/4`、文本调用 `15/18`、图像调用 `0`、Tokens `257,359`、费用 `unknown`）。
- **C3 历史边界不变**：Q8-M4 `C3 = VERIFIED_ENGINEERING_ONLY`（占位 4 色块 GLB 视觉 `1.00/5 FAIL`），历史 Q7 `C3 = NOT_VERIFIED` 完整保留。
- **所有 Q0～Q7 冻结证据、SHA-256 索引、`motion-m8-quality-baseline` 与 8 个 M8 默认示例保持永久只读。**

### 1.2 核心定位：模板优先的 AI 动效工作室

Canvloom 后续产品方向正式调整为**「模板优先的 AI 动效工作室（Template-First AI Motion Studio）」**，明确划分 **模板** 与 **AI** 的职责边界：

| 职责主体 | 负责范围 | 严禁越界行为 |
| --- | --- | --- |
| **精品工程模板（Template）** | 构图与安全区、镜头运动、分幕节奏、视觉风格、排版层级、动画结构、确定性时间轴与渲染稳定性 | 不硬编码用户私有业务文案；不绕过 Strict CSP 与 `sandbox="allow-scripts"` |
| **AI 编排层（AI）** | 模板选择与推荐、结构化字段填充、文案字数/语气适配、素材槽位匹配、受控局部修改（配色/局部文案/节奏微调） | 不在模板模式下从零重写模板底层 DOM/布局结构；不擅自替换未授权供应商或模型；不静默触发付费生图 |
| **Three.js 实时引擎** | 实时预览、粒子/光影/相机与对象动画、2D+3D 混编、统一时间轴确定性渲染与导出（按需加载，无 WebGL 优雅降级） | 不强依赖离线逐帧渲染替代常规实时预览 |
| **Blender 外部扩展** | 可选三维资产制作工具：建模、材质/几何预处理与标准 GLB/glTF 导出 | 严禁内置进默认安装包或基础 Docker 镜像；普通用户不强制安装；严禁执行任意未审 `bpy` 脚本 |

> 既有自由创作与专业创作能力（`Static Compatibility` 默认基线、Q6 MotionSpec 2.0 局部编辑、Q7 资产治理与扩展管理）继续保留并复用，不建设平行编排器或平行运行时。

---

## 2. `TemplateSpec` 协议定义

`TemplateSpec` 是模板优先架构的单一权威契约，复用现有 `MotionSpec 2.0` 的时间轴、对象绑定与 `AssetManifest` 安全边界：

```json
{
  "schemaVersion": "1.0",
  "templateId": "tpl-newyear-code-rain-fireworks",
  "version": "1.0.0",
  "title": { "zh": "代码雨与烟花跨年短片", "en": "Code Rain & Fireworks New Year Short" },
  "category": "festival_celebration",
  "license": "MIT",
  "renderer": {
    "engine": "hybrid-canvas-svg",
    "requiresThreeJS": false,
    "optionalThreeJS": true,
    "optionalBlenderAssets": false,
    "supportedAspectRatios": ["16:9", "9:16", "1:1"],
    "defaultFPS": 24,
    "durationRangeSec": [6, 15],
    "defaultDurationSec": 10
  },
  "slots": [
    {
      "slotId": "headline",
      "kind": "text",
      "required": true,
      "maxChars": 24,
      "defaultValue": "HELLO 2027",
      "sceneIds": ["s02", "s04"],
      "editableProps": ["text", "color"]
    },
    {
      "slotId": "brand_logo",
      "kind": "image_asset",
      "required": false,
      "requiredUsageClass": "production_asset",
      "requireVerifiedGovernance": true,
      "fitMode": "contain",
      "sceneIds": ["s04"]
    }
  ],
  "styleTokens": {
    "palettePresets": ["midnight_cyber", "warm_gold_gala"],
    "safeAreaMarginRatio": 0.06,
    "minContrastRatio": 4.5
  },
  "scenes": [
    {
      "sceneId": "s01",
      "startSec": 0.0,
      "endSec": 2.5,
      "role": "opening_atmosphere",
      "cameraPreset": "slow_push_in",
      "lockedLayout": true
    }
  ],
  "audioPlan": {
    "bgmSlot": {
      "required": false,
      "defaultTrackId": "none_until_licensed",
      "fadeInSec": 0.8,
      "fadeOutSec": 1.2,
      "volumeDb": -14
    },
    "sfxCues": [
      { "cueId": "firework_burst_1", "timeSec": 5.2, "event": "firework_peak", "volumeDb": -6 }
    ]
  },
  "security": {
    "strictCSP": true,
    "sandbox": "allow-scripts",
    "externalNetworkForbidden": true,
    "deterministicSeedRequired": true
  }
}
```

### 2.1 `TemplateSpec` 强约束规则

1. **严格类型与长度边界**：每个文本槽位声明 `maxChars` 与安全区边距，防止长文本溢出或遮挡主体。
2. **资产治理 fail-closed**：所有图片/GLB 槽位必须校验 SQLite `asset_governance`（`usageClass=production_asset` 且 `verified=true`）；`reference_only` 与占位测试资产严禁自动绑定为生产素材。
3. **确定性可复现**：模板动画必须使用 `window.CanvloomMotion.createRng(seed)` 与 GSAP 暂停时间轴，确保任意 `seek(t)` 画面一致、MP4 导出无帧漂移。
4. **版本与许可登记**：每个内置模板及其纹理/字体/音频素材必须登记明确开源/商用许可证与 SHA-256，严禁引入未知许可证素材。

---

## 3. 核心流水线规划：选择、参数化、运行时与局部编辑

```mermaid
flowchart LR
    U["用户意图 / 表单"] --> S["1. 模板选择<br/>(显式选择优先 / AI 推荐)"]
    S --> P["2. 内容参数化<br/>(AI 填槽 + Schema 校验 + 默认回退)"]
    P --> R["3. 模板运行时<br/>(canvloom-runtime.js + GSAP / Three.js)"]
    R --> E["4. 局部编辑与撤销<br/>(Q6 Local Patch + Undo)"]
    R --> X["5. 确定性导出与混音<br/>(SVG/Canvas 抽帧 + FFmpeg 音视频合成)"]
```

1. **模板选择（Template Selection）**：
   - 用户可直接从模板库显式选择，或在自由输入时由 AI 从可信 `TemplateRegistry` 中排序推荐 Top-K 模板并附带理由。
   - 显式选择始终高于自动匹配；任何降级或回退均记录至 `RetrievalTrace` 与 `RunReport`。
2. **内容参数化（Content Parameterization）**：
   - AI 仅输出符合 `TemplateSpec.slots` 的结构化 JSON 参数（标题、副标题、关键词列表、配色预设、可选素材映射），不直接生成自由 HTML。
   - 服务端执行确定性校验（字符上限、色板 WCAG 对比度、合法素材 ID、必填槽位回退默认值），单次参数化目标控制在 `1` 次轻量文本调用以内（离线表单模式 `0` 模型调用）。
3. **模板运行时（Template Runtime）**：
   - 完全复用现有 `frontend/public/motion/canvloom-runtime.js`、GSAP 3、Strict CSP 与 `sandbox="allow-scripts"` 隔离 iframe，以及可选按需加载的 Three.js。
   - 支持实时预览、确定性 `seek(t)`、`canvloom-inspect-objects` 探针、`canvloom-capture-frame` 抽帧和 `POST /api/v1/motion/export-mp4`。
4. **局部编辑（Localized Editing）**：
   - 复用 Q6 声明式对象绑定与 Local Patch 机制：用户可在不重新生成整片的情况下修改单个文本槽位、替换图片槽位、切换配色预设、微调单幕停留时长，并完整保留版本历史与 Undo/回退能力。

---

## 4. 首批两个精品模板计划

首批聚焦**两个高辨识度、强情绪价值且视觉结构迥异的精品模板**，优先打磨商业级观感与确定性工程稳定性，不追求模板数量堆砌。

### 4.1 精品模板 A：代码雨与烟花跨年短片（`tpl-newyear-code-rain-fireworks`）

- **定位场景**：开发者/科技团队跨年祝福、年度回顾开场、开源项目发布倒计时。
- **分幕结构（默认 10s，24/30fps，支持 16:9 / 9:16）**：
  1. `0.0s–2.5s`（`s01_code_rain`）：深空代码雨粒子瀑布入场，局部字符高亮汇聚成光束；
  2. `2.5s–5.0s`（`s02_countdown_keywords`）：节奏型倒计时与 3 组年度关键词矩阵切换，强排版层级与安全区锁定；
  3. `5.0s–8.0s`（`s03_fireworks_climax`）：确定性物理轨迹烟花升空与多层次光晕绽放（Canvas 2D / 可选 Three.js 粒子），年份大字光效揭晓；
  4. `8.0s–10.0s`（`s04_closing_lockup`）：余烬缓落、跨年主祝福语与可选品牌 Logo 定格落版。
- **可参数化字段**：目标年份（如 `2027`）、主标题、副标题/寄语、3 个年度关键词、配色主题（极客青蓝 / 鎏金深空）、可选 Logo 资产槽位、随机种子 `seed`。
- **音画同步锚点**：`0.2s` 数字脉冲渐入、`2.5s/3.3s/4.1s` 倒计时节拍 SFX、`5.0s` 烟花升空啸叫、`5.4s/6.3s/7.1s` 烟花绽放重低音 SFX、贯穿全片的跨年电子氛围 BGM（尾部 `1.2s` 淡出）。

### 4.2 精品模板 B：海边生日明信片短片（`tpl-seaside-birthday-postcard`）

- **定位场景**：个人/亲友/社群温馨生日祝福明信片短片，兼顾情绪温度与高可读性。
- **分幕结构（默认 10s，24/30fps，支持 16:9 / 9:16）**：
  1. `0.0s–2.5s`（`s01_seaside_horizon`）：柔和海浪多层 SVG 视差、暖色落日/海风渐变与明信片纸质边框滑入；
  2. `2.5s–5.5s`（`s02_postcard_greeting`）：寿星称呼、生日主题标题与手写风格祝福语分段显现，图文区严格不重叠；
  3. `5.5s–8.2s`（`s03_photo_memory`）：可选个人照片/插画槽位（经 `production_asset` 治理校验）以明信片拍立得视差卡片呈现，无照片时优雅回退至内置海边插画构图；
  4. `8.2s–10.0s`（`s04_postmark_signoff`）：海边邮戳盖章动效（日期/地点）、寄件人落款定格。
- **可参数化字段**：寿星称呼、年龄或纪念年份、核心祝福语、寄件人落款、邮戳日期/地点、可选照片素材槽位、配色主题（蔚蓝晴空 / 暖橘落日）。
- **音画同步锚点**：`0.0s` 轻柔海浪环境底噪渐入、`2.4s` 纸张轻翻 SFX、`5.5s` 照片卡片轻落 SFX、`8.3s` 邮戳盖章 SFX、温暖轻快原声 BGM（头尾淡入淡出）。

---

## 5. 音频系统规划（复用独立音频专项原则）

严格遵守仓库长期红线：**不内置本地大型 AI 音频推理模型或 PyTorch/CUDA 环境**，与 [Canvloom_Motion_Audio_and_Sound_Design_Roadmap.md](Canvloom_Motion_Audio_and_Sound_Design_Roadmap.md) 保持一致：

1. **背景音乐（BGM）**：支持模板级默认 BGM 槽位与用户替换，优先使用经许可核验的本地精选音频库（CC0 / 明确可商用开源许可，逐条记录来源、许可与 SHA-256；**本阶段不下载任何未知许可证音频**）。
2. **事件级音效（SFX）**：按 `TemplateSpec.audioPlan.sfxCues` 的确定性时间点 `timeSec` 绑定至动画关键事件（倒计时、烟花绽放、翻页、邮戳盖章）。
3. **音画同步**：所有 BGM/SFX 偏移严格按时间轴毫秒级 `adelay` 对齐，不依赖浏览器实时回放时钟。
4. **淡入淡出与响度控制**：支持 `fadeInSec`、`fadeOutSec`、BGM 相对 SFX 的自动闪避（ducking）与峰值限幅（limiter），避免爆音和截断。
5. **FFmpeg 确定性混音**：扩展现有服务端 `ffmpeg` 导出管线（`internal/api/motion_export.go`），通过声明式 `filter_complex`（`adelay`、`afade`、`volume`、`amix`、`alimiter`）将 BGM + SFX 混音为 AAC 音轨并与 H.264 视频封装为标准 MP4，输出由 `ffprobe` 验证音视频流时长与采样率一致性。

---

## 6. 分阶段实施路线（全部待维护者逐阶段授权）

| 阶段 | 名称 | 核心交付 | 付费调用 |
| --- | --- | --- | --- |
| **T1** | 模板原型（Template Prototypes） | **已完成零付费原型与 14 变体实测（待复审）**：实现 `internal/motion/templates`（`TemplateSpec` v1.0 + `tpl-newyear-code-rain-fireworks` + `tpl-seaside-birthday-postcard`），通过 14 组变体 Go 单测与 `scripts/test_q8_t1_templates_e2e.py`（隔离沙盒 0 JS 报错、确定性 `seek(t)`、安全区/零裁切探针、缺省素材零破洞回退、4 组 H.264+AAC 合成测试音 MP4 FFmpeg/FFprobe 校验） | `0` |
| **T2** | 模板运行时与音频混音（Template Runtime & Audio Mix） | **已完成零付费工程整合（待复审）**：建立权威 `TemplateRegistry`（`internal/motion/templates/registry.go`）、真实 Strict CSP 注入、SQLite fail-closed 资产治理、`GET /api/v1/motion/templates` & `POST /api/v1/motion/templates/instantiate`、MotionStudio 模板入口实验加载、Local Patch/Verify/Undo/项目持久化、FFmpeg `filter_complex` 混音（显式标记 `synthetic_test_fixture`）与 `ffprobe` 双流时长校验；详见 `docs/motion-quality/Q8-T2-template-runtime-acceptance-report.md` | `0` |
| **T3** | AI 参数化与模板选择（AI Parameterization） | 确定性 T3 基座已随 PR #51 合入；真实 AI 参数化零付费工程延伸（`RAI-E0`～`RAI-E6`）已落地默认关闭的 `POST /api/v1/motion/templates/parameterize`、严格 JSON 解析、商业事实守卫与 Motion Studio 可选入口（本地 HTTP 模拟供应商验证 `1` 次调用 `0` 重试，真实模型效果 `NOT_RUN / NOT_VERIFIED`，详见 `docs/motion-quality/Real-AI-Parameterization-Engineering-Report.md`） | `0`（零付费工程验收） |
| **T4** | 零付费全链路验证与受控人工审片（Verification & Review） | **已完成历史受控评测与归档**：批次 `q8-t4-live-20261228`（7/8 有效成片，总均分 `3.63/5`，单样本积极信号，未证明普遍增益）；详见 `docs/motion-quality/Q8-T4-live-evaluation-report.md` | 历史受控评测已结束 |
| **T5～T7** | 双模板重制、高潮原型与模块化跨年模板（历史阶段） | **已完成历史工程与评测冻结**：T5 双模板盲评 `FAIL`（`2.75/5`，商用 `0/7`）；T6-B0 三原型盲评 `FAIL`（`1.61/5`）；T7 跨年模块化模板由 `v3.0.0-t7` 演进至 `v3.1.0-reference-rebuild`（8 镜头 + 7 特效模块），工程验证 `PASS`，人工艺术质量 `NOT_RUN / PENDING_REVIEW` | 历史阶段已结项（T7 为 `0`） |
| **T8-A** | 模板生产基座整改与精品模板生产准入（已合入 `main`） | 已随 PR #52 合入 `main`（`48cfc689`，合并后 CI Run `53079704401` 5/5 全绿）；详见 `docs/motion-quality/T8-A-template-production-readiness-report.md` | `0`（严格零付费） |
| **T8-B** | 首款产品发布精品模板生产集成与准入（已合入 `main`） | 已随 PR #54 合入 `main`（`9377c635`，合并后 CI Run `53306260414` 5/5 全绿）；Stage 4 五条静音成片维护者视觉验收 `PASS`（5.00/5.00），Stage 5 全 390 帧等价性核验与 10 项准入档案完成，保持显式可选隔离；详见 `docs/motion-quality/T8-B-stage5-curated-template-admission-report.md` | `0`（严格零付费） |

---

## 7. 模板质量门槛与停止条件

### 7.1 模板质量门槛（发布前必须同时满足）

1. **安全与隔离门禁**：Strict CSP、`sandbox="allow-scripts"`（无 `allow-same-origin`）、零外链网络请求、SQLite 资产治理 fail-closed。
2. **确定性与导出门禁**：多时间点 `seek(t)` 一致、0 未捕获 JS 报错、非空白帧、主体多时间点持续可见、`ExportIntegrityContract.evidenceStatus == "verified_passed"`、FFmpeg/FFprobe 音视频时长偏差 `<= 0.15s`。
3. **参数边界门禁**：超长文本截断/自适应不溢出安全区、缺省可选素材（Logo/照片）优雅回退不留空白破洞、WCAG 对比度达标。
4. **人工商业可用性门禁**（复用 `scripts/motion_review_workbench.py` 独立盲评批次）：
   - 两个精品模板在标准参数与边界参数下的成片有效率 `100%`；
   - 人工审片均分与商业可用性达到维护者批准的发布门槛；**未达标即如实记录 `NOT_ACHIEVED`，严禁事后降低门槛**。

### 7.2 停止条件（Stop Conditions）

遇到以下任一情况必须立即暂停并回报维护者：

- 完成任一规划阶段（T1 / T2 / T3 / T4）的零付费验收，等待独立技术复审；
- 需要引入新的第三方依赖、字体或外部音视频素材，须先提交许可证、体积与安全审查；
- 需要执行任何真实付费模型调用或真实人工付费评测，须先获得维护者对供应商、模型、调用上限与费用上限的明确书面授权；
- 发现任何与 `Static Compatibility` 默认基线、Q0～Q8 冻结证据或仓库安全边界冲突的需求。
