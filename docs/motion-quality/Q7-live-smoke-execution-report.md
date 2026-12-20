# Canvloom Motion Agent 2.5 · Q7 首轮真实能力冒烟验证执行报告

- **执行日期**：2026-12-19
- **研发分支 / Draft PR**：`antigravity/motion-q7-multimodal-assets` / PR #50（保持 `DRAFT`）
- **基线工程 HEAD**：`6127129e648aeb7fc671d545e849e8fc5a31f901`（M1～M4 工程验收 `PASS`） / 准备基线 HEAD `1257dab33f5ee599eeacec4ca6d0ffde46fe701e`（CI Run `50458538354` 五项全绿）
- **本轮最小兼容改动**：
  - `internal/api/motion.go`：新增可选、供应商无关的 `imageSize` 请求参数与 `WxH`/`auto` 校验（缺省完全保留历史行为）；
  - `internal/api/motion_q7_test.go`：新增 `TestQ7ImageSizeOverrideAndGeminiInlineDataAttachment` Mock HTTP 回归测试；
  - `scripts/run_q7_live_smoke.py`：轻量端到端冒烟脚本（支持 `--mode mock` 零付费预演与 `--mode live` 串行真实执行，复用真实 Go API、`Q7ProductionHarness`、`MotionPlayer`、`sandboxMaterializer`、`motionExporter`、`runtimeProbe` 与 FFmpeg/FFprobe）。
- **版本与保护基线**：`VERSION=0.5.0`、`motion-m8-quality-baseline` = `95592a3403943779755f6af807ec2935e3f146df`、`Static Compatibility`（Q3～Q7 实验开关默认关闭）、8 个 M8 示例与历史冻结证据零变更。
- **人工质量评价结论**：`humanQualityImproved = "not_evaluated"`（尚未完成维护者人工盲评，不宣布 Q7 艺术质量提升或正式结项）。

---

## A. 基线、模型配置与费用门禁

| 配置项 | 实际执行值 |
| --- | --- |
| 文本模型（请求 / 实际返回） | `gemini-4-neon` / `gemini-4-neon` |
| 实际文本路由协议 | **`openai.chat`**（详见下方发现：本次调用传 `routeMode="manual"` + `providerId` + `model` 但未显式传 `channelId`，路由器选中该供应商首个文本通道 `chan_cd5fb173` 而非 `gemini.generate` 通道 `chan_17e16c63`；已在脚本中补齐 `--channel-id` 支持供后续批次使用） |
| 图像模型（请求 / 实际返回） | `gpt-image-2`（已通过官方 `POST /api/v1/models` 注册为 `mdl_47c985b7-d88e-4797-9238-961b32fb1e40`） / `gpt-image-2-codex` |
| 图像路由协议 | `openai.images.generate`（复用共享 `internal/imagegen.Service`） |
| 费用预算模式 | `costBudgetMode = "target_only"`（维护者调整 \$5.00 USD 为目标预算，不宣称存在 \$5.00 USD 绝对费用硬限制；产品级 `maxCostUsd` / `blocked_unknown_pricing` 门禁代码零改动、保持原样） |
| 严格执行的硬上限 | 累计文本调用 `≤ 16`、累计图像调用 `≤ 2`、单任务文本 `≤ 4`、单任务图像 `≤ 1`、单任务绝对 Deadline `360s`、M4 局部编辑 `0` 模型调用、串行执行、零自动重试 |
| **实际累计调用与 Token** | **文本 `8 / 16` 次**（Input `76,364` / Output `123,266` / Total `199,630` tokens）；**图像 `2 / 2` 次**（Input `191` / Output `1,030` / Total `1,221` tokens）；**M4 局部编辑 `0` 次** |
| **实际费用与未知费用说明** | 本地数据库未配置单价，且上游代理未在响应中返回美元账单字段，因此 **`actualCostUsd = null`**、**`costStatus = "unknown"`**，**是否超出 \$5.00 USD 目标预算需以供应商后台实际账单为准**（严禁伪造单价或记为 `0`）。 |

---

## B. 四个正式样本执行结果（严格串行：`S04 → S01 → S02 (+M4) → S03`）

所有原始产物均保存在本地 `.gitignore` 覆盖路径：`data/motion-quality/q7-live-smoke-20261219/`。

| 样本 | 任务与开关 | HTTP | 耗时 | 文本调用 / Token | 图像调用 / 资产 | 渲染与 MP4 完整性 | 结论摘要 |
| --- | --- | ---: | ---: | --- | --- | --- | --- |
| **S04** | `Q7-S04` 季度营收柱状图与公式；Q7-A=`OFF`，Q7-B=`ON`（`imgCap=1`，已授权生图） | `200` | `206.4s` | `2` 次（`22,974` in / `32,778` out） | **`0` 次**（`procedural_only` 主动跳过） | `VALID`：`960×540 @ 24fps`，`8.0s`，`386,764 B`，`repeatSeekDiff=0.0`，`maxMotionDiff=25.91`，FFmpeg 解码无错 | **PASS**：在非零图像额度下正确识别纯图表任务并跳过生图；HTML 包含全部准确数据（`Q1`–`Q4`、`80`/`100`/`120`/`160`、`100%`） |
| **S01** | `Q7-P01` 高端无线耳机（Q7-OFF 对照） | `200` | `238.4s` | `2` 次（`24,092` in / `43,190` out） | `0` 次 | `VALID`：`960×540 @ 24fps`，`8.0s`，`277,547 B`，`repeatSeekDiff=0.0`，`maxMotionDiff=7.20`，FFmpeg 解码无错 | **PASS**：有效基线对照成片，已纳入匿名盲评 |
| **S02** | `Q7-P01` 高端无线耳机（Q7-B 生产素材增强组，`imageSize="1024x1024"`） | `200` | `232.4s` | `2` 次（`24,949` in / `37,185` out） | `1` 次（`32.8s`，返回 `gpt-image-2-codex`，实际 `1672×941` PNG，`1.90 MB`，`ast_1aad76b7-...`，`production_asset`） | `VALID`：`960×540 @ 24fps`，`8.0s`，`537,913 B`，`repeatSeekDiff=0.0`，`maxMotionDiff=14.18`，FFmpeg 解码无错 | **PASS（Q7-B 生成与渲染） / M4 暴露真实契约缺口**：真实 `gpt-image-2` 耳机素材成功通过治理、权威清单、`<img>` 绑定、沙盒内联、运动渲染与 MP4 导出；但因 Planning 阶段未向 `spec.scenes[].objects` 注册 `obj-hero-asset-1`（进入 `unregisteredObjects`），M4 真实作品编辑诚实标记 `NOT_APPLICABLE_OR_FAIL` |
| **S03** | `B03` 品牌几何叙事（Q7-A 原生视觉样稿，`imageSize="1536x1024"`） | `502` | `102.8s` | `2` 次（Planning 成功 `4,349` in / `10,113` out；Implementing 失败） | `1` 次（`33.1s`，返回 `gpt-image-2-codex`，实际 `1672×941` PNG，`1.83 MB`，`ast_f5b2b56d-...`，`reference_only`） | `GENERATION_FAILED`（无成片 MP4） | **PARTIAL / FAIL**：`gpt-image-2` 原生样稿生成、像素解码准入与 `reference_only` 治理持久化**成功**；但因本次调用未传 `channelId` 误路由至 `openai.chat`，Implementing 携带 `1.83 MB` 原生样稿 base64 时被上游返回 `401 auth_error: Invalid API key provided`，触发诚实失败并耗尽 `2/2` 图像额度，未重试 |

### 真实持久化图像资产清单（`gpt-image-2-codex`）

| 样本 | Asset ID | Usage Class | 请求尺寸 | 实际返回尺寸 | 大小 | SHA-256 |
| --- | --- | --- | --- | --- | ---: | --- |
| **S02** | `ast_1aad76b7-f87a-4d70-bf0a-ca2c2cda6f38` | `production_asset` | `1024x1024` | `1672×941`（`image/png`，`has_alpha=1`） | `1,904,569 B` | `b32202b751651a7702679315c20bccad9b4f719276f777e0ebdef6ddf3618cee` |
| **S03** | `ast_f5b2b56d-3698-4559-bc2b-fa368884227f` | `reference_only` | `1536x1024` | `1672×941`（`image/png`，`has_alpha=1`） | `1,827,384 B` | `e9cf4677e381a367cde114b5dfb2e0c82b625575c361e7aafbfbffc289ac7f82` |

---

## C. 真实能力激活逐项判定

| 能力项 | 状态 | 真实证据与说明 |
| --- | --- | --- |
| 1. 纯图表任务主动跳过生图（S04） | **PASS** | `Q7-B=ON`、`imgCap=1`、`authorizeImageGeneration=true` 下，`PlanQ7Multimodal` 判定 `procedural_only`，实际 `imageCalls=0`，数据与公式完整准确，MP4 `VALID` |
| 2. Q7-B 生产素材真实生成与治理（S02） | **PASS** | `gpt-image-2` 通过共享 `ImageService` 返回 `1672×941` PNG，通过像素解码准入，持久化为 `production_asset` 并记录 `usage`（`125` in / `515` out） |
| 3. Q7-B 实际素材进入成片与动画（S02） | **PASS** | `assetManifestAudit.boundProductionAssetIds = ["ast_1aad76b7-..."]`，HTML 中真实生成 `<img data-cv-obj="obj-hero-asset-1" data-cv-asset-id="ast_1aad76b7-..." src="/api/v1/assets/ast_1aad76b7-.../content" />`，在 `StrictCSP + sandbox="allow-scripts"` 下由 `sandboxMaterializer` 安全内联，参与运动并导出 `VALID` MP4 |
| 4. M4 真实作品对象级替换 / 构图编辑 / 撤销 | **FAIL / NOT_APPLICABLE（真实作品缺口）** | **根因已定位**：当前 `BuildPlannerPrompt` 未将 Q7-B 权威生产素材的 `obj-hero-asset-1`（`renderKind: "image_layer"`）注入 Planning 契约，导致 Planner 生成的 `MotionSpec 2.0` 含 15 个程序化对象但未声明 `obj-hero-asset-1`，而 Implementer 在 HTML 中添加了 `data-cv-obj="obj-hero-asset-1"`，被 `ObjectBindingAudit` 归入 `unregisteredObjects`；M4 严格校验拒绝未注册对象，故未换用夹具、诚实标记失败（`textModelCalls=0, imageModelCalls=0`）。注：零付费 Mock 全链路验证（`scripts/run_q7_live_smoke.py --mode mock`）在 Spec 正确声明 `image_layer` 时 M4 `replace_asset + set_image_frame + action='verify' + undo` 全程 `PASS`（`origVsPatched=14.0942`、`origVsUndo=0.0`）。 |
| 5. Q7-A 原生样稿真实生成与 `reference_only` 治理（S03） | **PASS** | `gpt-image-2` 生成 `1672×941` PNG（`ast_f5b2b56d-...`），标记 `reference_only`、`verified=1`，已归档至 `S03/assets/0_ast_f5b2b56d-3698-4559-bc2b-fa368884227f_reference_only.png` |
| 6. Q7-A 真实多模态附件传递至 Gemini（S03） | **FAIL（本轮路由配置失误）** | 因本轮调用未显式传 `channelId`，路由器将 `gemini-4-neon` 路由到 `openai.chat` 而非 `gemini.generate`；在 `openai.chat` 上携带 `1.83 MB` 原生样稿 base64 时上游返回 `401 auth_error`（HTTP 502），导致未真实验证 `gemini.generate` `inlineData` 上行链路。因已达 `imageCalls=2/2` 硬上限，严格遵守纪律未重跑。 |
| 7. Q7-A `reference_only` 安全边界 | **PASS（服务端治理与 Mock 已验证；S03 无成片）** | `ast_f5b2b56d-...` 在 `asset_governance` 中严格标记 `reference_only`，未授权生产使用 |
| 8. 确定性渲染与 MP4 完整性（S04/S01/S02） | **PASS** | 3 个已生成样本全部输出 `960×540 @ 24fps, 8.0s` H.264 MP4，FFmpeg 全程解码零报错，重复 seek `t=3.2s` 像素差均为 **`0.0`** |

---

## D. 五维独立评估与后续优先整改建议

严格区分以下五个维度，不合并为单一 `PASS`：

1. **工程测试通过**：**PASS**（Go 全量测试/竞态/构建、前端 typecheck/构建、Q0/Q5/工程文档/版本检查、零付费 Mock 冒烟 E2E 全部通过）。
2. **真实供应商调用成功**：**PARTIAL**（`gpt-image-2` 2/2 次调用成功；`gemini-4-neon` **7/8** 次文本调用成功，S03 Planning `planning_succeeded` 而 Implementing 因误路由 `openai.chat` 携带大图返回 `401` 失败；注：首轮 4 样本实际路由为 `openai.chat` 而非 `gemini.generate`）。
3. **生产能力实际激活**：**PARTIAL**（S04 主动跳过 `PASS`、S02 真实生产素材生成→持久化→绑定→沙盒内联→MP4 导出 `PASS`、S03 原生样稿生成 `PASS`；M4 真实作品因 Planning 未声明 `image_layer` 未激活、S03 `gemini.generate` 附件因 `channelId` 省略未激活）。
4. **人工艺术质量收益**：**`NOT_EVALUATED`**（等待维护者对 `blind-review/Clip_Alpha.mp4` 与 `blind-review/Clip_Beta.mp4` 评分，解盲映射保存于本地 `blind-review/unblinding-map.json` 未公开）。
5. **成本收益**：**`NOT_EVALUATED`**（`actualCostUsd = null`，`costBudgetMode = "target_only"`）。

### 暴露出的 2 项高价值真实生产问题（建议在进入 M5/M6 前优先修复）
1. **Planning ↔ AssetManifest 对象注册脱节（阻塞真实作品 M4 编辑）**：在 `BuildPlannerPrompt` 注入已授权生产素材的强制 `image_layer` 对象契约（或在 `GenerateMotion` 创建 `QualityRun` 前将已绑定到 HTML 的授权 `AssetManifest` 对象自动与 `MotionSpec 2.0` 对账注册），确保真实 LLM 生成的带图作品立即可被 M4 `replace_asset` / `set_image_frame` 编辑。
2. **手动路由协议选择与大图附件压缩**：当调用方指定 `providerId` + `model` 但未指定 `channelId` 时，`router.Engine` 应优先匹配 `models` 表中该 `providerModelId` 绑定的专属 `channelId`（例如 `gemini-4-neon` 自动匹配 `gemini.generate` 而非首个 `openai.chat` 通道）；同时对 Q7-A 送往多模态文本模型的样稿附件可考虑安全下采样（如长边 ≤ 1024px JPEG，仅用于视觉参考，保留原图落盘），避免 1.8MB+ 原始 PNG 引发代理请求体超限或路由异常。
