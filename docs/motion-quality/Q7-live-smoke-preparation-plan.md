# Canvloom Motion Agent 2.5 · Q7 真实能力冒烟验证前置准备报告

- **当前阶段状态**：**Q7 M1～M4 工程验收 `PASS`**（独立技术顾问已核验 `P0-09 PASS`、`P1-17 PASS`、`P1-18 PASS`、`P1-19 限定范围 PASS`）；**真实艺术质量收益仍为 `not_evaluated`**。
- **本轮性质**：**零付费前置准备**（真实付费调用次数 = `0`，未执行远程模型探针，未修改生产功能源码，未进入 M5～M7/Q8/M9）。

---

## 1. 已验收工程基线

| 基线项 | 实际核验值 |
| --- | --- |
| GitHub 仓库 | `https://github.com/apizeno/Canvloom` |
| Draft PR | `#50`（状态：`DRAFT`，未转 Ready、未合并、未删分支） |
| 研发分支 | `antigravity/motion-q7-multimodal-assets` |
| 已验收工程 HEAD | `6127129e648aeb7fc671d545e849e8fc5a31f901` |
| CI Run | `50457295397`（五项全绿：`backend` / `frontend` / `motion-q0` / `engineering-docs` / `browser-e2e`） |
| 产品版本 (`VERSION`) | `0.5.0`（未升级，未创建 Tag/Release） |
| 保护标签 | `motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（零修改） |
| 默认策略与实验开关 | `Static Compatibility`；Q3～Q7 实验开关默认关闭 |

---

## 2. 四次冒烟任务的原始提示词与完整配置矩阵

控制变量（四次任务完全一致）：画幅 `16:9`、时长 `8s`、语言 `zh`、模式 `standard`、`DisableQualityLoop=true`（不叠加 Q2 审片循环）、`enableMotionSpecV2=true`、`enableLocalPatchEdit=true`、Q3/Q4/Q5 实验开关关闭、Runtime 为当前 `frontend/public/motion/`、导出规格 `540p24`（`960x540`, `24fps`）。

| 样本 | 任务来源与定位 | 原始提示词（Verbatim） | Q7-A (`enableNativeStyleframe`) | Q7-B (`enableMultimodalAssets`) | `authorizeImageGeneration` | 图像额度上限 | 文本调用硬上限 (`MaxCalls`) | 预期生图次数 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **S01** | `B01`（`docs/benchmarks/motion_q0.json`），Q7-OFF 对照 | `用 3D 分层爆炸动画讲清智能硬件内部光学镜头、核心芯片与电池架构原理` | `false` | `false` | `false` | `0` | `4`（Standard 无 QL） | `0` |
| **S02** | `B01`（与 S01 完全一致），Q7-B 生产素材同任务对照 + **M4 零调用编辑冒烟** | `用 3D 分层爆炸动画讲清智能硬件内部光学镜头、核心芯片与电池架构原理` | `false` | `true` | `true` | `1` | `4`（Standard 无 QL） | `1`（`production_asset`） |
| **S03** | `B03`（`docs/benchmarks/motion_q0.json`），Q7-A 原生样稿能力冒烟 | `把品牌故事画成极简几何叙事动画，用色块变形与大字标题讲清理念` | `true` | `false` | `true` | `1` | `4`（Standard 无 QL） | `1`（`reference_only`） |
| **S04** | **Q7-S04 纯图表/公式新编任务**（说明：离线核查 `B02` 原文为「用极简纸墨风格做一段高质感知识科普开场，强调节奏感与大字排印」，含「质感」且非图表/公式，不符合 S04 跳过条件，故不误用 `B02`） | `制作一段 8 秒的季度营收增长柱状图与核心公式可视化动画，展示 Q1 到 Q4 柱状对比与增长率公式推导，强调清晰坐标轴与精确数字标注` | `false` | `true` | `true` | `1`（预算允许但分类器应跳过） | `4`（Standard 无 QL） | **`0`**（验证 `procedural_only` 跳过） |

- **对照边界声明**：仅 **S01 vs S02** 构成严格同任务对照；**S03** 与 **S04** 属于能力冒烟，不得冒充完整艺术质量消融实验。
- **M4 零调用局部编辑验证（衔接 S02）**：基于 **S02** 真实生成的 `image_layer` 作品，使用**离线准备的本地合格 PNG/JPEG 替代素材**（绝不额外调用付费生图 API）执行 `replace_asset` → `set_image_frame` → 真实浏览器 3 时间点 `action='verify'` → FFmpeg MP4 导出 → `rollback(action='undo')` 验证资产与画面恢复，全程断言 **0 文本调用、0 图像调用**。

---

## 3. 文本模型与图像模型离线兼容性预检

基于本地 `data/canvloom.db`（脱敏只读查询）与生产源码静态审计结果：

### 3.1 文本/视觉基座模型（推荐：`gemini-4-neon`）
- **本地配置现状**：`prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d` / 通道 `chan_17e16c63-2729-4742-bbf6-e0ffc77a6962`（协议 `gemini.generate`，`base_url_mode="root"`，`timeout_ms=360000`），已启用注册模型 `gemini-4-neon`（历史 Q5/Q6 已实测）。
- **多模态附件协议支持**：**已确认支持**。`internal/protocol/adapters/gemini/generate.go`（L121–L132）已将 `protocol.ChatMessage.Images` 序列化为标准 Gemini `inlineData{mimeType, data}`；`internal/motion/agent/capabilities.go`（L75–L83）自动推断 `gemini-4-*` 具备 `SupportsVision=true`、`ContextWindow=1,000,000`、`MaxOutputTokens=32,768`、`ReasoningControlMode="level"`。
- **本地单价配置**：`price_input_per_1m = 0.0`、`price_output_per_1m = 0.0`（即未填真实单价，运行时按 `unknown` 处理）。

### 3.2 图像生成模型与协议兼容性（**发现 2 项需维护者确认的前置缺口**）
- **通道现状**：同供应商 `prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d` 已配置并启用 `openai.images.generate` 通道 `chan_c989dec5-8c00-436e-8327-bf96d6e300bf`（`timeout_ms=120000`），接入共享 `internal/imagegen.Service`。
- **缺口 1（未注册图像模型）**：本地 `models` 表中**尚未注册任何 `modality='image'` 模型**。运行前需由维护者明确指定该 `openai.images.generate` 通道当前现役且未退役的图像模型 ID（不使用已退役的 `gpt-image-1`），并确认其支持的输出格式（PNG/JPEG，因首期仅准入静态 PNG/JPEG 完整解码）。
- **缺口 2（`1792x1024` 尺寸兼容性）**：当前 `ResolveStyleframeImageSize("16:9")` 返回 `"1792x1024"`（DALL-E 3 横屏规格），而部分现代 `openai.images.generate` 模型（如 `gpt-image-1.5` 等）仅接受 `"1536x1024"` / `"1024x1024"` / `"1024x1536"`。若维护者所选图像模型不支持 `1792x1024`，正式冒烟前需在 `GenerateMotion` 增加最小可选 `imageSize` 参数覆盖（或按模型能力映射），避免首跳 HTTP 400 失败。

---

## 4. 预算表与费用硬限制可执行性

### 4.1 严格调用上限表（无自动补跑）

| 维度 | S01 (Q7-OFF) | S02 (Q7-B + M4) | S03 (Q7-A) | S04 (Q7-B Skip) | **全批次硬上限** |
| --- | --- | --- | --- | --- | --- |
| 文本调用上限 (`MaxCalls`) | 4 | 4 | 4 | 4 | **≤ 16 次**（正常路径约 8 次：每任务 Plan 1 + Impl 1） |
| 图像调用上限 (`maxImageCalls`) | 0 | 1 | 1 | 1（预期实际 0） | **≤ 2 次**（跨样本总账本硬上限 2 次） |
| M4 局部编辑模型调用 | — | 0 文本 / 0 图像 | — | — | **0 次** |
| 单次输出 Token / 思考上限 | Plan ≤ 6,144；Impl ≤ 16,384（受 `BudgetPlanner` 与 `ReasoningControlMode="level"` 约束） | 同左 | 同左 | 同左 | 随真实账本如实记录 |
| 单任务绝对 Deadline | `360s`（覆盖生图 + 文本全链路） | `360s` | `360s` | `360s` | 绝不重发超时调用 |

### 4.2 费用估算与 `maxCostUsd` 可执行性诚实说明
- **费用估算**：
  - 文本端（`gemini-4-neon` 8～16 次调用，参考历史 Q5/Q6 单次约 15k–45k tokens）：预计常规区间约 \$0.15～\$0.80 USD，最坏 16 次满额重试约 \$1.50～\$2.50 USD（取决于代理真实单价，当前本地无单价表，**运行时计为 `unknown`**）。
  - 图像端（严格 ≤ 2 张，中等/高质量横屏或方图）：常规约 \$0.08～\$0.35 USD，最坏 2 次高档位约 \$0.40～\$0.80 USD（同样视所选模型实际计费单位而定）。
  - **全批次最坏情况估算**：约 **\$2.00～\$3.50 USD**（建议供应商侧硬上限设为 **\$5.00 USD**）。
- **关于 `maxCostUsd` 安全阻断的重要说明**：
  - 按 P0-06 长期安全纪律，在未提供真实图像单价时，若在请求中传入 `budget.maxCostUsd`，`BudgetPlanner` 会**主动触发 `blocked_unknown_pricing` 将 `ImageCallsCap` 置为 `0`**，从而阻断 Q7-A/B 生图。
  - **绝不伪造单价、绝不关闭安全门禁、绝不将未知费用写成 `0`**。正式冒烟时应通过**调用次数硬上限（总文本 ≤ 16、总图像 ≤ 2）+ 维护者供应商后台配额/费用硬上限**共同控制风险，账本中未知单价项诚实记录 `billingStatus="unknown"`、`costUsd=null`。

---

## 5. 复用的真实评测调用链与最小缺口

- **可复用资产**：现有 `scripts/motion_q0_benchmark.py`（Go API 调用、Vite + Playwright 渲染、FFprobe 校验、SHA-256 索引）与 `scripts/run_q5_round2_ablation_batch.py`（跨样本统一账本、健康检查、零自动补跑）可直接复用架构。
- **离线发现的 1 处复用缺口**：`motion_q0_benchmark.py` 的 `RENDER` 脚本目前调用 `captureMotionKeyframes` / `exportMotionVideo` 时未透传 `assetManifest`，且 CLI 未支持 Q7 请求参数。待维护者批准后，只需新增轻量串联脚本 `scripts/run_q7_live_smoke.py`（复用现有 Go API、`sandboxMaterializer.ts`、`MotionPlayer.tsx`、`motionExporter.ts`、`runtimeProbe.ts` 与 FFprobe，不改动任何 Q0 历史脚本）。

---

## 6. 证据保存路径（全部位于 `.gitignore` 覆盖的本地 `data/`）

正式获批运行后，所有真实产物统一落盘至 `data/motion-quality/q7-live-smoke-YYYYMMDD/`（不提交大文件与私密日志到 Git，仅提交脱敏报告与 SHA-256 索引）：
- `ledger.json`：跨 4 次运行的统一文本/图像调用账本、真实返回模型身份、Token、耗时、`costStatus`。
- `S01_B01_Q7OFF/`、`S02_B01_Q7B/`、`S03_B03_Q7A/`、`S04_CHART_Q7B/`：各自保存 `request.json`、`response.json`（含 `q7Report`、`assetManifest`、`imageLedger`、`runReport`）、`motion.html`、`spec.json`、生成的样稿/生产素材原图（含 SHA-256 与实际像素尺寸）、6 张关键帧 PNG 与 `export.mp4`（FFprobe 报告）。
- `S02_M4_EDIT/`：离线替代素材、M4 `replace_asset` + `set_image_frame` 补丁响应、3 时间点 `action='verify'` 探针与前后帧对比、`patched.mp4`、`undo_restored.mp4`。

---

## 7. 人工盲评方案与硬停止条件

- **人工盲评**：仅针对 **S01 vs S02** 生成去标识化双样本盲评包（沿用历史 7 维评分：美感、专业设计感、构图排版、主体完整性、动画与时序、意图还原、整体完成度），额外单列 Q7 诊断项（素材质量、图层融合、运动自然度、是否沦为幻灯片、M4 可编辑性），**不混入历史 7 维均分**；S03/S04 仅做客观能力证据核验与观察记录。
- **硬停止条件（触发即停，严禁自动补跑或自动切换付费模型）**：
  1. 跨样本总图像调用达到 `2` 次或总文本调用达到 `16` 次；
  2. 返回模型身份失配（`providerReturnedModel` 与请求严重不符且非合法版本别名）；
  3. 图像接口返回 HTTP 400（尺寸/参数不兼容）或非合法 PNG/JPEG 导致准入拒绝；
  4. S03 出现 `SentToTextModel=false` 或 `reference_only` 泄漏至生产 HTML；
  5. 任一样本出现 `submission_uncertain` 或连续 5xx 上游错误。

---

## 8. 尚待维护者确认的事项（批准前零付费调用）

1. **图像模型 ID 与规格**：请确认 `prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d` 的 `openai.images.generate` 通道当前可用的现役图像模型名称、支持尺寸（如是否支持 `1792x1024` 或需改为 `1536x1024`/`1024x1024`）及输出格式。
2. **文本视觉模型确认**：确认使用已注册的 `gemini-4-neon`（`gemini.generate`，`360000ms`），或指定其他主力文本视觉模型。
3. **S04 纯图表任务提示词**：确认采用上述 `Q7-S04` 季度营收柱状图与公式提示词（替代不符合跳过条件的 `B02`）。
4. **费用授权与供应商侧上限**：确认批准本轮最多 `2` 次图像调用 + 最多 `16` 次文本调用，并确认供应商侧实际费用硬上限（建议 \$5.00 USD）及授权执行最小 `imageSize` 适配（如所选图像模型不支持 `1792x1024`）。
