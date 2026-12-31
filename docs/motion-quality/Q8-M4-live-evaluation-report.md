# Canvloom Motion Agent 2.5 · Q8-M4 受控真实评测归档与零付费工程诊断报告

- **评测批次 ID**：`q8-m4-live-20261226`
- **归档日期（UTC）**：`2026-12-26`
- **产品版本**：`0.5.0`（未改动）
- **保护基线标签**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动）
- **默认策略**：`Static Compatibility`（Q3～Q7 实验能力、Three.js、Blender 全部保持默认关闭；Q4+Q7 统一治理与组合调用链保留）
- **历史冻结证据**：Q0～Q7 全部冻结索引、评分 JSON 与八个 M8 默认示例完整保留，零修改

---

## 一、正式验收结论（五项严格分离，绝不降门槛）

| 评估维度 | 本轮结论 | 诚实说明 |
| --- | --- | --- |
| **Q8.4 发布质量门槛** | **`NOT_ACHIEVED`** | 4 条盲评成片总均分 **`1.85 / 5.0`**，商业可用率 **`0 / 4`**，未达 Q8.4 发布门槛 |
| **整体艺术质量提升** | **`NOT_PROVEN`** | 本轮实测未证明普遍艺术质量提升；严禁将工程通过表述为艺术质量提升 |
| **商业交付可用性** | **`FAIL`** | 4 条有效成片商业可用性得分分别为 `1, 1, 1, 2`（`0/4` 可商用） |
| **C3 真实模型自主 GLB** | **`VERIFIED_ENGINEERING_ONLY`**（本轮） / 历史 Q7 仍保留 **`NOT_VERIFIED`** | `M4-B2` 首次实测真实 `gemini-4-neon` 自主输出 `Three.js + GLTFLoader` 加载真实 Blender GLB 并通过 `RENDERED_OK` / `geom=PASS`，但因测试 GLB 为 4 块占位几何体，人工视觉评分 **`1.00 / 5`**（视觉不可用） |
| **盲评纪律与费用诚实度** | **`PASS`（盲评后解盲） / `costUsd = unknown`** | 全部 4 条成片完成匿名评分并保存至独立 JSON 后才解盲；上游未返回权威单价，费用如实记录为 `unknown`（绝不填 `0`） |

---

## 二、评测源码版本、PR 与远端 CI 核验（实测查证，非凭记忆）

本节核验针对 **Q8-M4 实际执行时刻** 与 **本次归档提交前远端 PR #51 状态**：

- **远端分支**：`antigravity/motion-q8-integration`（目标分支 `main`）
- **PR #51 状态**：`OPEN` / `isDraft: true`（[PR #51](https://github.com/apizeno/Canvloom/pull/51)）
- **Q8-M4 实际执行使用的源码 commit SHA**：`4207fe9f34c82be0f393ab4ea79981f71ed548ad`
- **提交谱系说明（显式核对 `4438df0d6` 与 `4207fe9f3`）**：
  - `4438df0d62a3d6776e3683930c855132cc732d22`：`feat(brand): integrate official Canvloom SVG logos, favicons, and README dark/light banners`
  - `4207fe9f34c82be0f393ab4ea79981f71ed548ad`：`docs(readme): add bilingual api-zeno sponsor section`（仅修改 `README.md` `+14/-0`，未改动任何 Go/前端生产代码）
  - **结论**：Q8-M4 评测报告、全部 8 条样本日志与 4 条 MP4 均由 `4207fe9f34c82be0f393ab4ea79981f71ed548ad` 实际编译产生，其生产代码与 `4438df0d6` 完全一致；归档执行前 PR #51 远端 HEAD 同为 `4207fe9f34c82be0f393ab4ea79981f71ed548ad`，对应五项 GitHub Actions CI Run `51913858567` 全部 `success`（`engineering-docs` `160505104444`、`frontend` `160505104746`、`backend` `160505104762`、`motion-q0` `160505104825`、`browser-e2e` `160505104906`）。
  - 本次零付费归档与工程诊断修复将作为新提交追加于 `4207fe9f34c82be0f393ab4ea79981f71ed548ad` 之上（不重写历史），并在 PR 正文中标注最新 HEAD 与新 CI Run。

---

## 三、全部 8 个样本完整执行记录与调用账本

- **运行环境**：Windows 本地隔离 Go 后端（`CANVLOOM_ENV=development`，`CANVLOOM_STATIC_DIR=Q7ProductionHarness`）+ Headless Chromium（SwiftShader WebGL）+ 本地 FFmpeg/FFprobe，统一规格 `16:9` · `8s` · `24fps` · `960×540` · `zh`
- **总文本调用**：**`15 / 18`**（严格未超授权硬上限）
- **总图像调用**：**`0 / 0`**
- **总 Tokens**：**`257,359`**
- **实际费用**：**`unknown`**（上游未返回权威美元单价；依赖维护者上游 `api-zeno` 账户限额）
- **有效成片率**：**`4 / 8`（50.0%）**

| 样本 | 组别 | 匿名 ID | 任务 | 配置与档位 | 模型 / 协议 | HTTP | 文本/图像调用 | Tokens | 费用 | 有效视频 | 渲染与 P0-30 几何状态 | 失败阶段与真实错误 |
| --- | --- | --- | --- | --- | --- | ---: | --- | ---: | --- | --- | --- | --- |
| `M4-A1` | G1 | `Q8M4_G1_3` | B03 品牌叙事 | `Standard` · `free` · Static Compat 基线 | `gemini-4-neon` (`gemini.generate`) | 200 | 2 / 0 | 45,147 | `unknown` | 否 | `INVALID_RENDER` / `null` | 浏览器快照阶段：`SVG snapshot render failed`（实查为 LLM 输出 Markdown 链接 `xmlns`） |
| `M4-A2` | G1 | `Q8M4_G1_1` | B03 品牌叙事 | `Standard` · `template` · `recipe-brand-narrative` | `gemini-4-neon` (`gemini.generate`) | 200 | 2 / 0 | 43,985 | `unknown` | 否 | `INVALID_RENDER` / `null` | 同上（浏览器快照阶段：`SVG snapshot render failed`） |
| `M4-A3` | G1 | `Q8M4_G1_2` | B03 品牌叙事 | `Pro` · Q7-A 冻结 `reference_only` 样稿复用 | `gemini-4-neon` (`gemini.generate`) | 502 | 1 / 0 | 13,291 | `unknown` | 否 | `NOT_RENDERED` / `null` | Planning 阶段被 MotionSpec v2.0 拦截：`object "obj-s04-horizon-sun" lifecycle [5.50, 8.00] exceeds owning scene "s04" [6.00, 8.00] without persistsAcrossScenes`（`disableRetries=true`） |
| `M4-B1` | G2 | `Q8M4_G2_1` | B01 硬件拆解 | `Standard` · `free` · 2D 基线 | `gemini-4-neon` (`gemini.generate`) | 200 | 2 / 0 | 51,928 | `unknown` | **是** | **`RENDERED_OK` / `PASS`** | — |
| `M4-B2` | G2 | `Q8M4_G2_2` | B01 硬件拆解 | `Pro` · `enableThreeHybrid=true` · 真实 Blender GLB | `gemini-4-neon` (`gemini.generate`) | 200 | 2 / 0 | 52,192 | `unknown` | **是** | **`RENDERED_OK` / `PASS`** (`usesThreeJS=true`, `usesGLTFLoader=true`) | —（工程通路成功，但占位 GLB 视觉评分 `1.00/5`） |
| `M4-C1` | G3 | `Q8M4_G3_1` | B02 墨印科普 | `Standard` · QualityLoop（最多 1 轮修复） | `gemini-4-neon` (`gemini.generate`) | 502 | 2 / 0 | 11,103 | `unknown` | 否 | `NOT_RENDERED` / `null` | Implementing 阶段上游流式中断：`read gemini stream: unexpected EOF` |
| `M4-D1` | G4 | `Q8M4_G4_1` | B03 品牌叙事 | `Standard` · `free` · 跨模型基线 | `gpt-6.2-sol` (`openai.responses`) | 200 | 2 / 0 | 20,517 | `unknown` | **是** | **`RENDERED_OK` / `PASS`** | — |
| `M4-D2` | G4 | `Q8M4_G4_2` | B03 品牌叙事 | `Standard` · `template` · `recipe-brand-narrative` | `gpt-6.2-sol` (`openai.responses`) | 200 | 2 / 0 | 23,096 | `unknown` | **是** | **`RENDERED_OK` / `PASS`** | — |

---

## 四、4 条有效成片人工盲评结果（盲评完成后解盲）

盲评时间（UTC）：`2026-12-26T11:44:36Z`；独立评分文件：`data/motion-quality/q8-m4-live-20261226/q8-m4-human-review-scores.json`（SHA-256 见 `Q8-live-baseline-index.json`）。

| 组别 | 匿名 ID | 真实样本 | 模型 / 协议 | 视觉 | 排版 | 节奏 | 契合 | 商用 | 均分 | 组内偏好 | 盲评原文评语 |
| --- | --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| **G2** | `Q8M4_G2_1` | `M4-B1`（2D 基线） | `gemini-4-neon` (`gemini.generate`) | 2 | 2 | 4 | 4 | 1 | **2.60** | `tie` | 这是什么玩意？为什么看起来还是两边镂空的？这么奇怪？感觉比之前做的还差了 |
| **G2** | `Q8M4_G2_2` | `M4-B2`（Three.js + Blender GLB） | `gemini-4-neon` (`gemini.generate`) | 1 | 1 | 1 | 1 | 1 | **1.00** | `tie` | 这个是目前来说看见过最差的一段视频了，是个什么东西都看不出来，这么久以来开发了这么多东西一点成效都没有？ |
| **G4** | `Q8M4_G4_1` | `M4-D1`（基线） | `gpt-6.2-sol` (`openai.responses`) | 1 | 1 | 3 | 1 | 1 | **1.40** | `tie` | 色块挡住了文字，色块想表达的东西看不出来，没有任何的内容支撑+ |
| **G4** | `Q8M4_G4_2` | `M4-D2`（显式 Recipe） | `gpt-6.2-sol` (`openai.responses`) | 3 | 3 | 2 | 2 | 2 | **2.40** | `tie` | 完全看不出来这个视频想表达什么,又空洞，又没有文字描述 |

- **总体盲评均值**：`1.85 / 5.0`；**商业可用率**：`0 / 4`。

---

## 五、证据完整性索引（SHA-256）

完整文件、全部关键帧与盲评 JSON 的 SHA-256 已固化于 [`docs/motion-quality/Q8-live-baseline-index.json`](Q8-live-baseline-index.json)，核心成片摘要如下：

| 产物 | 字节数 | SHA-256 |
| --- | ---: | --- |
| `M4-B1/export.mp4` (`Q8M4_G2_1.mp4`) | 390,526 | `641a76c0425f736dbfa6ebf89fa70733e31b27456bcefc46ea75fffec83a355b` |
| `M4-B2/export.mp4` (`Q8M4_G2_2.mp4`) | 336,502 | `bb114ffd0df18aeca615781da7d3121e75ab58157136b233e22c300872be4e7a` |
| `M4-D1/export.mp4` (`Q8M4_G4_1.mp4`) | 174,030 | `0f2227261c891aad333dd2e04b0a6ae257760e3e52f92cceaca7e65218bde524` |
| `M4-D2/export.mp4` (`Q8M4_G4_2.mp4`) | 242,659 | `6827efbfd90dfbe99c2f1621418e3b40bf7a054231d245063bfa553a17ed29ce` |

---

## 六、零付费工程诊断与限定范围整改

### 6.1 SVG 导出兼容性（`M4-A1` / `M4-A2`）
- **生产调用链**：`motionExporter.ts`（`exportMotionVideo` → `canvloom-capture-frame`）→ `frontend/public/motion/canvloom-runtime.js`（`captureSnapshot`）→ `XMLSerializer().serializeToString(clone)` → `<svg><foreignObject width="100%" height="100%">...</foreignObject></svg>` → `data:image/svg+xml;charset=utf-8,...` → `new Image()` 栅格化（**失败发生在调用 FFmpeg 之前**）。
- **真实根因**：通过 Playwright 对 `M4-A1/motion.html` 与 `M4-A2/motion.html` 执行 `DOMParser().parseFromString(svg, 'image/svg+xml')` 实测，确认 `gemini-4-neon` 在运行时 JS 中输出了 Markdown 链接形式的命名空间 `document.createElementNS('[http://www.w3.org/2000/svg](http://www.w3.org/2000/svg)', 'circle')`，导致序列化后的 DOM 包含非法 URI `xmlns="[http://www.w3.org/2000/svg](http://www.w3.org/2000/svg)"`，被严格 XML 解析器拒收并触发 `img.onerror`。
- **零付费修复与回归**：
  - 在 `frontend/public/motion/canvloom-runtime.js` 新增 `sanitizeSerializedSvgXml`（安全修复 Markdown 链接形式的 `xmlns`）与 `diagnoseSvgXmlError`（失败时通过 `DOMParser` 提取结构化诊断：`stage=svg_snapshot_rasterize`、`mode`、`svgLength`、`parserError`）。
  - 新增零付费浏览器回归 `scripts/test_q8_m4_svg_snapshot_regression.py`（覆盖 M4-A1/A2 最小复现修复、正常正向捕获、不可恢复畸形 XML 结构化报错三类用例）。

### 6.2 MotionSpec v2.0 生命周期门禁（`M4-A3`）
- **真实根因**：`internal/motion/spec/v2.go` 原逻辑将非持久对象 `0.50s` 的局部前摇越界（`[5.50, 8.00]` 相对 `s04 [6.00, 8.00]`）与致命结构错误一视同仁直接拦截，在 `disableRetries=true` 下升级为无建议动作的 HTTP 502。
- **零付费修复与回归**：
  - 新增 `LifecycleIssue` 与 `ClassifyAndRepairV2Lifecycles(s)` 并在 `NormalizeV2()` 中调用，明确区分三类情形：① 合法进出场容差（`<=0.25s` 或 `persistsAcrossScenes=true`）；② 可安全修复的局部边界微越界（`<=1.0s` 且与所属分幕有交集，安全钳制至所属分幕时间窗并输出结构化修复记录）；③ 结构性错误（负起点、`end<=start`、超出总时长、越界 `>1.0s` 或与分幕无交集，强制拒绝并携带 `objectId`、`sceneId`、`window` 与 `suggestedAction`）。
  - 新增单元测试 `TestQ8M4LifecycleGateThreeTiersAndStructuredErrors`（`internal/motion/spec/v2_test.go`）。

### 6.3 Gemini 流式 EOF 边界（`M4-C1`）
- **真实根因**：`internal/protocol/adapters/gemini/generate.go` 遇到 `scanner.Err()` 一律返回 `fmt.Errorf("read gemini stream: %w", err)`，未区分「已收到完整 `finishReason=STOP` 后仅尾帧断流」与「部分响应中途截断」。
- **零付费修复与回归**：
  - 新增结构化 `StreamEOFError{Err, PartialBytes, FinishReason, Retryable: false}`：若上游已发送完整文本且 `finishReason == "STOP"` 后仅连接尾部出现 `io.EOF` / `io.ErrUnexpectedEOF`，直接保留完整结果（**0 次重复付费调用**）；若为部分结果或空响应中断，严格 fail-closed 返回 `StreamEOFError` 且 `Retryable=false`，绝不在适配器层静默重发付费请求，一切重试严格受任务预算、截止时间、取消机制与账本约束。
  - 新增 4 场景单元测试 `TestQ8M4GeminiStreamEOFBoundaries`（`internal/protocol/adapters/gemini/generate_test.go`，断言上游 HTTP 精确仅调用 1 次）。

### 6.4 三维资产边界明确声明
为杜绝再将工程占位资产误判为三维美术能力，明确区分四类三维资产/样本：
1. **占位几何测试资产**（如本次 `M4-B2` 使用的 `b01_real_blender.glb`）：仅含 4 个基础几何块（蓝圆柱 + 黑/绿/黄方块），仅用于验证 `GLB → Three.js/GLTFLoader` 技术通路，**不具备工业/商业美学价值**。
2. **真实 Blender 导出 GLB**：由外部可选 Blender 导出的标准 glTF 2.0 二进制文件，其视觉上限仍完全取决于建模几何精度、拓扑与 PBR 材质质量。
3. **可商用语义完整三维资产**：具备真实产品比例、精细倒角/结构件、合理 PBR 材质与命名部件层级的资产（归属未来独立「高级 AI 三维制作专项」，不纳入 Q8 强制结项范围）。
4. **仅验证工程链路的样本**：如 `M4-B2`，结论严格限定为 `C3 = VERIFIED_ENGINEERING_ONLY`（工程链路通过、视觉质量 `1.00/5 FAIL`），**不改写 Q7 历史 `C3 = NOT_VERIFIED` 结论**。

---

## 七、零付费生产链路回放证据与五项状态严格区分（绝不替代艺术质量结论）

### 7.1 三项修复的严格边界复核与生产链路回放
| 回放项 | 测试文件与类型 | 是否调用真实模型（文本/图像） | 本地 Mock / 真实路径 | 核心断言与严格边界 | 结果 |
| --- | --- | --- | --- | --- | --- |
| **SVG 快照 6 场景回放** | `scripts/test_q8_m4_svg_snapshot_regression.py`（浏览器 E2E + FFmpeg 解码） | 否（`0` 文本 / `0` 图像） | 无 Mock；真实 `captureSnapshot` + `sandbox="allow-scripts"` iframe + 真实 FFmpeg | 已完成已知 Markdown `xmlns` 故障的 6 场景零付费生产链路回放，包含真实 `captureSnapshot`、沙盒 iframe 和 FFmpeg。该结果证明已知故障模式有保护修复和回归证据，**不代表所有未来 SVG 序列化和浏览器兼容问题均已消除**。 | **PASS（6/6）** |
| **MotionSpec 生命周期 7 场景与 API 回放** | `internal/motion/spec/v2_test.go`、`internal/api/motion_q8_m4_replay_test.go`（单元 + 真实 Go API 集成） | 否（`0` 文本 / `0` 图像） | 本地 `httptest` Mock Gemini；真实 Go 路由 + SQLite + `Orchestrator` | 已完成固定 M4-A3 输入的 7 场景零付费 API 集成回放，包含真实 Go 路由、SQLite、Orchestrator 和本地 Mock Gemini。该结果证明三档生命周期门禁和结构化错误可以在本地生产调用链中工作，**不代表所有真实模型规划结果都已稳定通过**。 | **PASS** |
| **Gemini 流式 EOF 7 场景与 API 回放** | `internal/protocol/adapters/gemini/generate_test.go`、`internal/api/motion_q8_m4_replay_test.go`（单元 + 真实 Go API 集成） | 否（`0` 文本 / `0` 图像） | 本地 `RoundTripper` / `httptest` Hijack 断流；真实 Go 路由 + 适配器 | 已完成 7 场景适配器和 API 集成回放，证明 STOP 后尾帧、部分流、空流、非 STOP 结束和解析错误的预算安全边界有效。**该结果不代表所有真实供应商的流式稳定性已经证明**。 | **PASS（7/7 + API）** |

### 7.2 执行期 EOF 错误归属与调用账本澄清
- **会话执行期观测到的 `API error ... streamGenerateContent ... EOF`**：标记为 **`external_execution_environment_error`**，来源于 **Antigravity 宿主工作环境自身的模型调用链路**，并非由 Canvloom 评测脚本或零付费回放测试发起，因此**不属于 Canvloom 评测程序调用账本**。
- **Canvloom 自身调用账本区分**：
  - Q8-M4 真实评测批次（`q8-m4-live-20261226`）：文本调用 **`15/18`**、图像调用 **`0`**、Tokens **`257,359`**、费用 **`unknown`**（其中 `M4-C1` 的 `read gemini stream: unexpected EOF` 已完整计入该 `15/18` 账本中的 `2` 次文本调用，未隐藏）。
  - 零付费工程诊断与回放阶段（`77a1234a1`）：全部使用本地 `httptest` / `RoundTripper` Mock 与固定素材，Canvloom 真实模型调用为 **`0` 文本 / `0` 图像**。

### 7.3 五类事项严格区分清单
1. **根因已经定位的事项**：`M4-A1/A2`（Markdown 链接 `xmlns` 导致 `foreignObject` XML 拒收）、`M4-A3`（`0.50s` 局部前摇被无区分拦截）、`M4-C1`（Gemini 流式实现阶段 `unexpected EOF`）、`M4-B2`（测试 GLB 仅为 4 块占位几何体导致视觉 `1.00/5`）。
2. **零付费保护修复已经通过的事项**：白名单 SVG `xmlns` 清洗与结构化 `DOMParser` 报错、MotionSpec v2 三档生命周期门禁与结构化日志、Gemini 流式 EOF 分类与零重复调用保护。
3. **原始失败样本已经完成生产回放的事项**：基于 `M4-A1/A2`、`M4-A3`、`M4-C1` 真实失败结构构造的固定输入均已完成零付费生产调用链回放并通过。
4. **仍未验证的事项**：上述修复在**新一轮真实付费模型**下的端到端改善率、跨模型稳定性提升及费用收益（未经维护者授权未执行）。
5. **艺术质量未达标的事项**：**`Q8.4 = NOT_ACHIEVED`**、**`artisticQuality = NOT_PROVEN`**、**`commercialUsability = FAIL`（`0/4`）**、总均分 `1.85/5`；三项零付费诊断修复**不代表** Q8-M4 艺术质量成功。
