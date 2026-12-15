# Canvloom Motion Agent 2.5 · Q2 QualityLoop 工程实施报告

- **阶段**：Q2（QualityLoop 自动视觉审片、定向修复、复验与最佳版本回退）
- **当前状态**：**IN PROGRESS — 工程实现与零付费离线验收已完成（待独立代码审查及维护者另行授权真实付费模型对照评测）**
- **基线提交**：`f9dd401`（PR #41 合并后的 `main`；不可变 M8 标签 `motion-m8-quality-baseline` 仍指向 `95592a3403943779755f6af807ec2935e3f146df`）
- **本轮分支**：`antigravity/motion-q2-quality-loop`
- **冻结对照索引（完整未改动）**：
  - Q0：[Q0-live-baseline-index.json](Q0-live-baseline-index.json)
  - Q1：[Q1-live-baseline-index.json](Q1-live-baseline-index.json)

---

## 1. 工程交付与架构摘要

本轮严格按独立技术顾问审查修订后的 Q2 实施方案，完成以下六步交付：

| 模块 | 源码位置 | 核心交付 |
| --- | --- | --- |
| 1. 权威 QualityRun 与跨请求预算 | `internal/motion/agent/quality_run.go`、`internal/motion/agent/budget.go`、`internal/motion/agent/capabilities.go`、`internal/motion/agent/orchestrator.go` | 引入轻量内存有界 `QualityRunStore`（容量 128 + 30min TTL 自动清理）与每任务 `RunID` 互斥锁、幂等缓存；`GenerateMotion` 创建 `QualityRun` 并直接延续 `Orchestrator.Generate` 的实时 `BudgetTracker` 与墙钟 `Deadline`，跨 `Generate`/`Critique`/`Repair`/`Finalize` 共享累计调用次数、Token 与费用结算；新增 `BudgetTracker.ReconcileWithPricing()` 实现多模型独立单价结算（绝不将生成模型单价套用于不同审片模型，未知单价记入 `UnknownPricingCalls` 并标 `post_call_partial_unknown_pricing`）；支持 `VisionEnabled *bool` 显式禁用视觉输入；保留 `CANVLOOM_MOTION_DISABLE_QUALITY_LOOP=1` / `disableQualityLoop` 独立消融开关；严格保留 Q1 既有 `PriorDegradedReasons`。 |
| 2. 场景/事件感知抽帧与 VisualCritic | `internal/motion/critic/visual_critic.go`、`frontend/src/features/motion/motionExporter.ts` | 新增 `BuildSamplingPlan()` 与前端 `planEventAwareKeyframes()` / `captureEventAwareKeyframes()`（Standard ≤ 8 帧、Pro ≤ 12 帧、长边 ≤ 768px、总解码/Base64 体积硬上限、开场/场景进入/中点/转场前后/高运动片段/结尾覆盖、未覆盖场景追踪、像素方差空白帧检测，保持 `sandbox="allow-scripts"` 无 `allow-same-origin` 与严格 CSP）；新增 `ParseVisualCritique()`，将技术硬门槛与 7 维可空艺术评分彻底分离（缺失维度保持 `null`、`ArtisticScore` 保持 `nil`，绝不补默认分），后端权威计算 `Passed` 并脱敏 URL/密钥/`<script>`。 |
| 3. RepairPlanner 与 CandidateSelector | `internal/motion/agent/repair_planner.go`、`internal/motion/agent/quality_run.go` | `RepairPlanner` 按 `critical > major 视觉缺陷 > major 主观建议 > minor` 生成最小范围定向修复计划并保留原有叙事与有效场景；`CandidateSelector` 区分静态技术门槛、实际浏览器渲染（`render_failed` 不可交付）、截图获取失败（`capture_failed` 允许交付 `degraded` 技术合格草稿）及艺术审片状态，强制要求同模型/同协议/覆盖率与帧数不缩水且有重叠时间戳才可晋升，遇截断/技术回归/新增严重缺陷/意图偏离/质量退化自动回退至最佳合格版本；所有候选不合格时明确返回 `failed`。 |
| 4. 统一生产 QualityLoop API 与前端自动触发 | `internal/api/motion_quality_loop.go`、`internal/api/motion.go`、`internal/api/router.go`、`frontend/src/features/motion/qualityLoop.ts`、`frontend/src/features/motion/MotionStudio.tsx`、`frontend/src/api/client.ts` | 新增统一服务端权威接口 `POST /api/v1/motion/runs/:runId/critique`、`POST /api/v1/motion/runs/:runId/repair`、`POST /api/v1/motion/runs/:runId/finalize`；`MotionStudio.tsx` 在 `standard`/`pro` 且模型具备视觉能力时自动触发 `runMotionQualityLoop()`，明确标注初稿“尚未完成艺术审片”，无视觉能力时诚实展示 `not_evaluated` 不静默换模型。 |
| 5. Python 评测 runner 与浏览器安全回归 | `scripts/motion_q0_benchmark.py`、`scripts/test_motion_q0.py`、`scripts/test_motion_render_scenarios.py` | 评测脚本新增 `--quality-loop` / `--disable-quality-loop`，调用与前端完全一致的生产 QualityLoop API，独立保存不可变 `draft.html`（初稿）与 `source.html`（最终版）以支持 Q2 匿名配对盲评；`test_motion_render_scenarios.py` 新增真实 Chromium 事件感知抽帧、空白帧检测及恶意外部请求零放行（`external_requests=[]`）回归测试（共 14/14 场景）。 |

---

## 2. 第一轮独立代码审查修复记录（PR #42）

针对独立技术顾问对 `e92189a` 的四组审查意见，已在原 PR #42 内完成最小范围修复：

| 审查分组 | 问题与根因 | 实际修复位置 | 回归测试与验证 |
| --- | --- | --- | --- |
| 1. P0 前端审片路径与异步生命周期 | `MotionStudio.tsx` 的 `onRunCritique` 仍走旧 `runBoundedAuditLoop` + `critiqueMotionApi` 且含 `res.passed ? 88 : 65` 默认补分；缺少可操作的取消/跳过接受初稿控件及旧任务回调隔离。 | `internal/api/motion_quality_loop.go`（新增独立有界 `POST /api/v1/motion/runs/audit`）、`internal/api/router.go`、`frontend/src/api/client.ts`、`frontend/src/features/motion/MotionStudio.tsx`、`frontend/src/features/motion/MotionPlayer.tsx`、`frontend/src/i18n/index.ts` | 彻底移除旧循环与 88/65 补分；手动与自动审片统一走 `startUnifiedQualityLoop` -> 后端权威状态机；以 `qualityRunTokenRef` 隔离旧任务回调；在 `MotionPlayer` 审片横幅中提供真实可点击「跳过优化·接受初稿 / 取消」按钮；`render_failed` 明确显示失败；无视觉能力走后端真实产出 `degraded_no_vision` / `not_evaluated`；由 `test_motion_render_scenarios.py` 场景 15 在真实 Chromium + Go 后端验证通过。 |
| 2. P0 评测 runner 与配对盲评证据链 | `motion_q0_benchmark.py` 未把最终 `RunReport` 累计统计映射到顶层 `generation`，未独立渲染初稿与最终版双成片，缺少分阶段耗时、丰富缺陷证据、异常捕获与预算区分。 | `scripts/motion_q0_benchmark.py`、`scripts/test_motion_q0.py` | 新增 `apply_run_report_usage()` 映射累计调用/Token/费用并显式标注 `costCompleteness`（`complete` / `partial_unknown_usage` / `partial_unknown_pricing` / `unknown`）；记录分阶段 `timingsMs`；初稿与最终版独立导出真实 MP4（零额外模型调用）且在回退相同时记录 `draftAndFinalIdentical=true` 与一致 SHA-256；每轮保留脱敏缺陷列表/采样时间戳/覆盖场景/回退依据；所有阶段异常捕获且单样本失败不丢失整份报告；区分 `authorizedProviderCeilingUsd` 与 `knownCumulativeCostUsd`；由 `test_motion_q0.py` 离线模拟回归验证通过。 |
| 3. P1 视觉通过条件与证据真实性 | 重大客观视觉缺陷（如 `major text_overlap`）可能被高分掩盖；`partial` 抽帧未阻断完整通过；仅信客户端 `Width`/`Height`；复验可比性未校验原缺陷时间窗覆盖。 | `internal/motion/critic/visual_critic.go`、`internal/motion/agent/quality_run.go`、`internal/motion/critic/visual_critic_test.go` | 新增 `IsBlockingVisualDefect()` 阻断 `critical` 与 `major` 客观视觉缺陷；`partial` 抽帧或未覆盖场景强制 `evaluationStatus=partial` 与 `Passed=false`；`ValidateAndDecodeCapture()` 从实际图片字节解码校验 JPEG/PNG/WebP 格式与真实像素尺寸并校验帧索引唯一性与时间戳范围；过滤无效 `EvidenceFrames`；`hasComparableEvaluation()` 要求覆盖半数以上基准时间戳且覆盖全部原有阻断缺陷时间窗。 |
| 4. P1 `QualityRun` 状态转换、幂等与实时取消 | 需强制当前待处理 `RevisionID` + `HTMLSHA256` 绑定、防历史重评、幂等保留状态码并拒绝同键异载荷、锁外立即取消在途调用、自动路由换模型按实际单价结算。 | `internal/motion/agent/quality_run.go`、`internal/api/motion_quality_loop.go`、`internal/api/motion_quality_loop_test.go` | 强制匹配 `ActiveRevisionID` + `HTMLSHA256` 且拒绝已评价版本重评与禁用态调用（409）；`CachedHTTPResponse` 保留原状态码与请求摘要（同键异载荷 409）；`CancelImmediately()` 在获取互斥锁前通过 `runCtx` 立即中断在途调用；`FinalizeMotionRun` 终态幂等缓存；`RepairMotionRun` 校验实际解析模型身份并查其真实单价。 |
| 5. 第二轮终态控制、异常累计统计与分批评测准备 | `handleStopQualityLoop` 与 `qualityLoop.ts` 存在 `accept_draft` 与自动 `cancel` 竞争；`finalize` 异常时未保留先前 `critique`/`repair` 累计 `RunReport` 与独立审片证据帧；缺少按样本 ID 分批执行与续跑防漂移。 | `internal/motion/agent/quality_run.go`、`internal/api/motion_quality_loop.go`、`frontend/src/features/motion/qualityLoop.ts`、`frontend/src/features/motion/MotionStudio.tsx`、`scripts/motion_q0_benchmark.py`、`scripts/test_motion_q0.py`、`scripts/test_motion_render_scenarios.py` | 后端引入 `CancelWithIntent("accept_draft"|"cancel")` 与 `qualityLoopStatus` 返回，前端经 `qualityStopIntentRef` 确保唯一权威终态提交并严格依据后端返回更新界面；`run_quality_loop_for_sample` 持续保留最新累计 `RunReport`、`finalize` 失败时标注 `incomplete_finalize_failed` 且不丢失已知消耗，并将每轮实际审片截图落盘至 `critique-frames/` 记录 SHA-256（日志零 Base64）；新增 `--sample-ids` 分批筛选与 `--resume` 配置漂移检查；已由 Go 在途 `accept_draft` 测试、`test_motion_q0.py` `finalize` 网络异常测试及真实 Chromium 场景 16 验证通过。 |

---

## 3. 离线自动化测试与回归结果（零付费调用）

| 检查项 | 命令 | 结果 |
| --- | --- | --- |
| Go 全量单测与跨 API 集成测试 | `go test ./...`（含 `visual_critic_test.go`、`quality_loop_test.go`、`motion_quality_loop_test.go`） | **PASS（exit 0）**（`-race` 由 GitHub Ubuntu CI `backend` 验证） |
| Go 静态检查与服务端构建 | `go vet ./...` & `go build ./cmd/server` | **PASS（exit 0）** |
| 前端类型检查与生产构建 | `cd frontend && pnpm typecheck && pnpm build` | **PASS（exit 0）** |
| Q0/Q2 离线交付物与 runner 模拟回归 | `python scripts/test_motion_q0.py` | **PASS（exit 0）** |
| 工程规范检查 | `python scripts/test_engineering_readiness.py` | **PASS（exit 0）** |
| 真实 Chromium 16 场景渲染、CSP 安全与生产 API 回归 | `python scripts/test_motion_render_scenarios.py` | **PASS（16/16）** |
| 真实浏览器端到端冒烟测试 | `python scripts/e2e_smoke.py` | **PASS（exit 0）** |

> **说明**：本轮未执行任何真实付费模型调用；所有视觉审片与修复闭环测试均基于本地 `httptest` 模拟桩与真实 Chromium 离线渲染完成，**绝不将模拟测试结果视为真实视觉质量提升的证据**。

---

## 4. 待维护者单独授权的 Q2 真实质量对照评测准备方案（本轮零付费调用）

待 PR #42 通过独立复审并获维护者单独授权评测预算后，按以下固定配置分两批执行（不修改 Q0/Q1 冻结产物与索引）：

### 4.1 固定评测配置与约束

- **代码基线**：PR #42 最终审查通过的 Commit SHA（运行命令由 `motion_q0_benchmark.py` 自动写入 `report.json` 的 `runConfig.checkoutCommit`，`--resume` 续跑时强制校验零漂移）。
- **任务与提示词**：严格沿用 `docs/benchmarks/motion_q0.json` 中 B01（3D 产品原理拆解）、B02（墨印知识科普）、B03（极简品牌叙事）原始中文提示词，画幅 `16:9`，时长 `8s`，无外部素材。
- **模式与质量闭环**：`mode = standard`，启用 `--quality-loop`，每任务 `maxRepairRounds = 1`（初审最多 8 帧、长边 ≤ 768px；如需修复最多 1 轮定向修复 + 1 轮复验）。
- **模型与路由**：与 Q0/Q1 同源文本+多模态模型 `gpt-6.2-sol`（或维护者另行指定的生成模型 + 独立视觉审片模型），固定 `providerId`、`channelId`、`openai.responses` 协议及参数（写入 `runConfig` 供续跑核验）。
- **单任务本地约束**：`BudgetTracker` 默认 `MaxCalls = 6`（plan + impl + tech-repair + critique0 + visual-repair1 + re-verify1），高复杂度单次调用超时下限 `300s`，可选配置单任务 `MaxWallTimeSeconds` 与 `MaxCostUSD`（调用后结算约束）。
- **重要说明**：`--approved-budget-usd` 仅为本地报告记录的维护者授权金额元数据，**不是**供应商侧硬限额；执行前须由维护者在供应商控制台手动设置并确认真实账户/Key 消费硬上限。

### 4.2 分批执行命令与预计费用区间（仅供审批估算，非承诺）

- **第一批（3 条代表样本：`B01-01`、`B02-01`、`B03-01`）**：
  ```powershell
  python scripts/motion_q0_benchmark.py live --out data/motion-quality/q2-live-20261214 --provider <PROVIDER_ID> --channel <CHANNEL_ID> --approved-budget-usd <CAP_USD> --quality-loop --sample-ids B01-01,B02-01,B03-01 --allow-runtime-drift
  ```
  - 预计调用：9～15 次（每条 3～5 次）；预计区间约 **\$1.5 ～ \$6.0**（视供应商实际单价、视觉 Token 计费及是否触发修复而定；第一批完成后先核对实际单条成本与成片，再决定是否继续第二批）。
- **第二批（续跑剩余 6 条：`B01-02,B01-03,B02-02,B02-03,B03-02,B03-03`）**：
  ```powershell
  python scripts/motion_q0_benchmark.py live --out data/motion-quality/q2-live-20261214 --resume --provider <PROVIDER_ID> --channel <CHANNEL_ID> --approved-budget-usd <CAP_USD> --quality-loop --sample-ids B01-02,B01-03,B02-02,B02-03,B03-02,B03-03 --allow-runtime-drift
  ```
  - 完整 9 条预计调用：27～45 次；预计总费用区间约 **\$4.5 ～ \$18.0**（实际以供应商账单与 `report.json` 累计已知消耗为准；续跑时自动核验代码 Commit SHA、模型、模式、QualityLoop 开关与路由零漂移）。

### 4.3 双对照盲评与诚实统计口径

1. **Q2 初稿 vs Q2 最终版匿名配对盲评**：直接利用每条样本独立导出的 `draft/video.mp4` 与 `video.mp4`（回退相同时明确记录 `draftAndFinalIdentical=true` 与一致 SHA-256），量化实际修复改善/持平/退化数、修复成功率与回退率。
2. **Q2 最终版 vs Q1 冻结对照组混合盲评**：对比重大视觉缺陷率（Q1 为 6/7）、人工技术通过率、严格人工可用率（Q1 为 0/9）及累计调用次数、Token、已知成本与分阶段耗时。
## 5. Q2 Batch 1 — Production Integration Failure Cohort 与生产故障修复

### 5.1 历史批次定性与证据保护

- **批次标识**：**Q2 Batch 1 — Production Integration Failure Cohort**（目录 `data/motion-quality/q2-live-20261214/`，盲评包 `data/motion-quality/q2-batch1-blind-review-20261214/`，完整保留未删除、未覆盖）。
- **实测结果**：Commit `4116100bc59df3e437aa5bfd43d4b49837d95fd5` 上执行 `B01-01`、`B02-01`、`B03-01`（`gpt-6.2-sol` / `openai.responses`，`standard` + `--quality-loop`），3/3 初稿规划/实现/MP4 导出成功（960×540 24fps 8s）、24 张审片证据帧完整落盘，但 **3/3 `visual-critique` 均因返回非 JSON 触发 `degraded_critique_error`**（0 次实际视觉修复，均安全降级保留初稿，未伪造分数）。

### 5.2 零付费根因调查结论（区分已证实事实与未验证假设）

- **已证实事实（源码与落盘产物直接核验）**：
  1. `ResponsesAdapter` 已正确提取 `system` 消息至顶层 `instructions`，并按时间顺序将 8 张 JPEG 截图序列化为 `input_image`（`data:image/jpeg;base64,...`）。
  2. `protocol.ChatRequest` 与 `openAIResponsesRequest` **缺少协议层结构化输出配置（`text.format`）**，此前完全依赖提示词要求 JSON。
  3. `BuildVisualCritiquePrompts` 示例中存在非合法 JSON 语法 `"passed": true or false`。
  4. `ResponsesAdapter` 的 SSE 解析仅处理 `response.output_text.delta`，未提取 `response.refusal.delta` / `refusal` 内容块类型。
  5. Batch 1 失败时的原始非 JSON 响应正文未保存（仅记录了 `json.Unmarshal` 首字符错误 `'æ'` / `'*'`），**诚实记录为无法事后恢复，不虚构原文**。
- **未验证假设（需待授权探针验证）**：
  - `gpt-6.2-sol` 在 `api-zeno` 的 `openai.responses` 通道下，是否真正读取了 `input_image` 仅因缺少 `text.format` 而输出 Markdown/中文正文，还是网关/模型对多图返回了无法查看图片的拒答正文（不凭 `inputTokens` 增加或 HTTP 200 提前下结论）。

### 5.3 最小范围修复（PR #42 内）

- `internal/protocol/types.go` & `internal/protocol/adapters/openai/responses.go`：新增通用 `ResponseFormat`（`json_schema` / `json_object`）与 `ChatResult.Refusal` / `ContentTypes`；`ResponsesAdapter` 映射 `text.format` 并提取 `response.refusal.delta` 及 `response.output` 内容类型；其他协议保持原样兼容（诚实标记 `structuredOutputApplied: false`）。
- `internal/motion/critic/visual_critic.go`：修正提示词 JSON 示例；新增严格 `VisualCritiqueJSONSchema()`（可空 7 维评分、`additionalProperties: false`）；新增 `DetectImageInabilityOrRefusal()` 与 `CritiqueDiagnostics`（记录协议/模型/帧数与尺寸/结构化模式/响应类型/字符数/脱敏 ≤240 字符摘要/失败分类，零密钥零 Base64），确保即使返回合法 JSON 但声称无法看图也一律拒判为 `cannot_access_images` 失败。
- `internal/api/motion_quality_loop.go`：`CritiqueMotionRun` 在 `openai.responses` 下启用 `json_schema` 严格约束，在所有失败路径持久化脱敏 `CritiqueDiagnostics`，不盲目自动重试。
- 离线回归：`responses_test.go`、`visual_critic_test.go`、`motion_quality_loop_test.go` 新增 `httptest` 捕获与全分类降级单测，验证普通规划/实现与其他协议不受影响。

### 5.4 待授权的低成本两步真实探针方案（本轮零付费调用）

在批准任何批量评测前，建议维护者先授权 **最多 3 次模型调用** 的低成本探针（结果独立存放于 `data/motion-quality/q2-probe-<date>/`，**绝不混入正式 9 样本评测**）：

- **探针 A（视觉能力探针，1 次调用）**：发送 1 张本地合成图片（含随机文字、颜色色块、几何形状与相对位置，答案绝不出现在文本提示词中），经 `gpt-6.2-sol` / `openai.responses` + `text.format: json_schema`（`max_output_tokens = 512`），验证模型能否真实读图并返回合法严格 JSON。
- **探针 B（实际审片探针，1～2 次调用）**：**零重新生成**，直接复用 Batch 1 `B01-01` 已落盘的 8 张截图、MotionSpec 与原始需求调用 `VisualCritic`（`max_output_tokens = 2048`），验证能否返回合法结构化缺陷报告且证据与真实截图一致（若因 `text.format` 报错或拒答，立刻凭脱敏 `CritiqueDiagnostics` 定位并停止）。
- **费用与停止规则**：总计 ≤ 3 次调用、预计费用约 **\$0.15 ～ \$0.60**；执行前须由维护者在 `api-zeno` 侧确认小额独立限额或余额上限生效；任意一步出现拒答/无法读图/`unsupported_structured_output` 立即停止并报告。探针 A+B 全部通过后，再另行申请复用已有初稿进行 1 次完整手动 `QualityLoop`（审片→修复→复验）验证。

## 6. 探针验证、`B02-01` 人工盲评解盲与正式评测前收尾

### 6.1 探针 A+B 与 `B02-01` 单样本定向修复（独立探针实验已正式结束）

- **探针 A + B（`data/motion-quality/q2-probe-20261214/`，2 次调用，8,082 tokens）**：
  - 探针 A 对随机合成图 8/8 字段 100% 精准识别且严格满足 `json_schema`；探针 B 对 Batch 1 `B01-01` 8 帧截图输出合法结构化缺陷报告且 3/3 缺陷与真实截图一致，证实 `gpt-6.2-sol` / `openai.responses` 具备真实视觉理解与结构化输出能力。
- **`B02-01` 独立修复探针与传输链路定位**：
  - 首次尝试在旧网关路由 126.3s 处触发 Cloudflare HTTP 524；经零付费 `httptest` 线缆抓包证实 `CritiqueMotionRun` 与 `RepairMotionRun` 均已发出 `stream: true` + `Accept: text/event-stream`，问题属上游代理超时而非 Canvloom 协议层缺陷。
  - 维护者切换至 `apiway.top` 通道并将通道 `timeout_ms` 调至 `360000` 后，最终复测（`data/motion-quality/q2-repair-probe-final-20261214/`，2 次调用，24,045 tokens：审片 147.2s / 12,298 tokens + 定向修复 153.4s / 11,747 tokens）成功产出 `rev-001`（`technical = 100`，`eligible = true`，仅局部修改 `+48/-29` 行）。
  - 在线重抽帧因独立脚本指向静态 Go 端口（`127.0.0.1:8080`）而非 Vite 渲染端口（`127.0.0.1:5173`）报错 `capture_failed`，在线模型复验未执行，`CandidateSelector` 安全保留 `rev-000`。随后对同一 `rev-001` 零模型调用离线 Chromium 渲染成片并构建匿名配对盲评包。
- **`B02-01` 人工配对盲评解盲证据（已冻结于 `data/motion-quality/q2-repair-probe-final-20261214/human-blind-review-result.json`）**：
  - 维护者在全部 5 项单样本检查维度均选择 **Candidate A**；解盲映射确认 **`Candidate A = rev-001`（定向修复版）**、**`Candidate B = rev-000`（原始初稿）**。
  - 冻结产物哈希：
    - `rev-000` 初稿：HTML `6e11ecad069121cef0ea7f55449a46cb137a87f4726315deffd0fe4a821bd629`（后端规范化 `1c617ee8555de834499ce34f93332164080a4664b8f3658294d37e1c7dce2dad`），MP4 `d839e9a7e7c35a1c101cafa8b27000f40601b2ca26822b1eb62d1d0db8410ebc`。
    - `rev-001` 修复版：HTML `25b179ba455cad8334618b5660cb339e5d5267b1bd030e1cf604c532b085a810`（后端规范化 `b432cb9fd98695da213c60f36f5bb8a940251ed20c9c38ec4c079f3813179bef`），MP4 `e51c245548242932038c2ac0b7fe5c8e39270b393d674b8499c731b4fd139b80`，差异 `+48/-29` 行。
  - **严格状态边界（不得混淆）**：
    - 真实定向修复成功：`PASS`（单样本 `B02-01`）
    - 单样本人工质量改善通过：`PASS`（5 项评价维度均选择修复版，属 **1 条独立样本**，不得描述为 5 条样本通过或严格人工可用率 100%）
    - 在线模型复验完成：`NOT RUN`（待正式批次验证）
    - 正式九样本质量验收：`NOT RUN`（待维护者另行授权执行）

### 6.2 评测前最终工程收尾（零付费改动，PR #42 内）

1. **评测环境预检与前后端地址分离（`scripts/motion_q0_benchmark.py` + `scripts/test_motion_q0.py`）**：
   - 新增 `--api-base` 显式区分 Go 后端 API 地址与 `--origin` Vite 前端渲染源；新增 `preflight` 轨道及 `live --quality-loop` 启动前自动预检（验证 `/src/features/motion/motionExporter.ts` 动态导入、`/api/v1/health`、`/api/v1/motion/runs/audit` -> `/finalize` 零付费连通，预检失败立即退出且 0 付费调用）。
   - 已使用真实 `B02-01` 初稿与修复版执行零付费预检（`--origin http://127.0.0.1:5173 --api-base http://127.0.0.1:8080`）：双版本 8/8 帧无空白、时间点完全一致（`timestampsComparable = true`）、MP4 均导出成功、`paidModelCalls = 0`；负向测试（`--origin http://127.0.0.1:8080`）返回退出码 1 且 0 付费调用。
2. **`VisualCritic` 评分契约加固（`internal/motion/critic/visual_critic.go` + `internal/motion/agent/quality_run.go`）**：
   - 新增 `VisualCritiqueProtocolVersion = "2.1"` 与 `ScoreScale`（`0-100` / `ambiguous_low_scale` / `unknown`），在提示词与严格 JSON Schema 中显式声明百分制锚点（90–100 / 82–89 / 60–81 / 0–59），严禁将 `<= 10` 分自动乘以 10，保留原始低分、可空维度与结构化缺陷；不修改 82 分门槛与严重缺陷优先策略。
   - `CandidateSelector` 新增 `ProtocolVersion` 一致性校验与 `hasComparableScoreScale`：当任一侧为 `ambiguous_low_scale` / `unknown` 时禁止凭借艺术分数值差晋升（防 0–10 -> 0–100 尺度漂移造成虚假质量提升），同时保留严重/重大缺陷消除的优先晋升逻辑。
3. **超时诊断最小归因修复（`internal/api/motion_quality_loop.go`）**：
   - 新增 `classifyQualityLoopInvokeError`，在不改动预算算法、默认超时与无自动重试的前提下，区分单次通道超时（`channel_timeout`）、任务总墙钟超时（`run_wall_time_timeout`）、用户取消/接受初稿（`canceled` / `user_accepted_draft`）与上游网关超时（`upstream_gateway_timeout`，HTTP 504/524），无法归因时保留 `upstream_error`。

### 6.3 正式九样本（3+6）评测锁定方案（本轮不启动付费调用）

- **锁定配置**：本轮收尾最新 Commit、`apiway.top` 通道（`prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d` / `chan_c85d0eee-33c0-4032-a453-0343d4b21c55`，`timeout_ms = 360000`）、`gpt-6.2-sol`、`openai.responses`、`Standard` 模式、最多 1 轮视觉修复、每轮最多 8 帧、原始 B01～B03、16:9 / 8 秒 / 中文 / 无外部素材。
- **预算核对**：`Standard` 模式启用 `QualityLoop` 时，`BudgetPlanner` 授予 `maxCalls = 6`（规划 1～2 + 实现 1 + 首轮审片 1 + 定向修复 1 + 复验 1 = 5～6 次，不会因初稿耗尽复验额度），单阶段输出上限规划 `4096/6144`、实现 `14336/20480`、审片 `3072`、修复 `14336/16384`，独立输出目录 `data/motion-quality/q2-formal-live-20261214/`。
- **分批执行（先 3 后 6，第一批优先包含 `B02-01` 验证完整生产闭环，不再额外增加探针）**：
  - 启动前先跑零付费 `preflight`；通过后经维护者单独预算授权再执行：
  - 第一批（3 条）：`--sample-ids B02-01,B01-01,B03-01`
  - 第二批（6 条，`--resume`）：`--sample-ids B01-02,B01-03,B02-02,B02-03,B03-02,B03-03`
- **更新后的实测校准估算**（基于 Batch 1 初稿 ~22k tokens + 本轮 `B02-01` 审片 ~12.3k + 修复 ~11.7k + 复验预估 ~12k）：
  - **单条触发修复完整闭环（5 次调用）**：约 **55,000 ～ 65,000 tokens**，耗时约 **8 ～ 12 分钟**（未触发修复 3 次调用约 34,000 tokens / ~4.5 分钟）。
  - **第一批（3 条，9～15 次调用）**：约 **140k ～ 195k tokens**，墙钟约 **25 ～ 35 分钟**；具体 USD 费用需结合 `apiway.top` 实际单价核定（建议第一批授权上限按供应商单价核算后单独确认，预估区间约 **\$2.0 ～ \$6.0**）。
  - **完整九样本（9 条，27～45 次调用）**：约 **420k ～ 585k tokens**，墙钟约 **75 ～ 105 分钟**；预估区间约 **\$6.0 ～ \$18.0**（以第一批实测账单校准后再授权第二批）。

## 7. Q2 最终结项、正式九样本冻结结果与已知限制归档

### 7.1 最终验收结论（独立区分工程验收与质量目标）

- **Q2 Engineering Acceptance：`PASS`**（服务端权威 `QualityRun`、跨请求共享预算、严格结构化 `VisualCritic` 契约 2.1、`RepairPlanner`、`CandidateSelector` 防退化回退、超时归因、零付费环境预检、Motion Studio 响应式工具栏与画布优先工作区及 5/5 GitHub CI 均已实证通过）。
- **Q2 Quality Improvement Target：`NOT ACHIEVED`**（正式九样本批次中未证实稳定质量提升；后续 Q8 发布验收前不得宣称自动修复具备稳定质量提升收益）。
- **版本区分**：
  - 正式九样本评测锁定 Commit：`02182fa3f59b68a4329008786a391f1f45f70ee4`（第一批 3 条 + 第二批 6 条通过独立 Git worktree 100% 同版本执行）。
  - 最终 UI 修复 Commit：`aad81c08f434730426842fc1871674381e96e901`（纯前端工作区响应式布局与 Playwright 19/19 回归测试，已通过 5/5 GitHub CI 及独立零付费抽帧/渲染/导出预检，未修改核心生成与审片逻辑）。
- **冻结证据索引**：`docs/motion-quality/Q2-live-baseline-index.json`（含全部 9 次尝试及两轮人工盲评的 SHA-256 摘要，不含密钥、Base64 或未脱敏上游响应）。

### 7.2 正式九样本冻结统计（`data/motion-quality/q2-formal-live-20261214/`）

- 正式尝试：**9 次**（全部保留，不补跑、不替换、不删除 4 次失败）
- 实际成片：**5 / 9** | 完整 5 阶段生产闭环：**5 / 9**
- 状态分布：**5 条降级（`degraded`）/ 4 条失败（`failed`，`apiway.top` 上游连接 `EOF` 中断）**
- 修复候选晋升率：**0 / 5**（5 条完成样本均由 `CandidateSelector` 自动回退至 `rev-000`）
- 累计模型调用：**33 次**（第一批 15 + 第二批 18）
- 已知 Token 用量：**Input `145,810` / Output `82,550` / Total `228,360` / Reasoning `12,718`**（正式更正中间汇总曾出现的 `13,718` 笔误）
- 未知用量调用：**7 次**（4 条 EOF 失败样本）
- 实际费用状态：**`unknown`（待维护者对照 `apiway.top` 账单核对，不填零、不虚构）**

### 7.3 双组匿名人工盲评解盲结果

- **评审 A（最终成片绝对质量，Q2 5 条 + Q1 冻结对照 7 条随机混合匿名盲评，`q2-formal-review-A-final-clips-20261214/`）**：
  - Q2 人工综合均分：**`2.600 / 5.0`** | Q1 本轮混合对照均分：**`2.530 / 5.0`**
  - Q2 明显遮挡及重叠率（成片内）：**`2 / 5`（40.0%）** | Q1 明显遮挡及重叠率（成片内）：**`4 / 7`（57.1%）**
  - Q2 严格人工可用率（9 尝试总分母）：**`0 / 9`** | Q1 严格人工可用率（9 尝试总分母）：**`0 / 9`**
  - 实验条件说明：Q1 冻结对照走 `api-zeno.com`，Q2 正式批次走 `apiway.top`（同模型 `gpt-6.2-sol` 与 `openai.responses` 协议）；不同评分批次与供应商条件独立记录，不覆盖原始 Q0/Q1 基线。
- **评审 B（初稿 `rev-000` vs 被回退修复候选 `rev-001` 匿名配对，`q2-formal-review-B-rolled-back-pairs-20261214/`）**：
  - **证据类型限制**：因被回退的原始 `rev-001` HTML/MP4 未落盘且不可恢复，评审 B **仅使用真实落盘的 8 帧同时间点 Chromium 证据截图**，不能视为完整 24fps 运动质量验证。
  - 解盲结果：**初稿胜出 `1 / 5`**（`B01-03`，确认 `rev-001` 存在明显新退化，验证回退保护有效）、**平手 `4 / 5`**（`B03-01`、`B02-01`、`B01-01`、`B01-02`）、**修复版胜出 `0 / 5`**。
- **独立 `B02-01` 修复探针**：另行保留 **1 / 1** 人工盲评认可改善证据（`q2-repair-probe-final-20261214/`），与正式九样本独立归档、不混入正式统计。

### 7.4 Q2 已知限制归档（登记为 Q3～Q8 正式改进事项，本轮不再重构 Q2）

1. **正式修复净收益不足**：正式批次 0/5 晋升、评审 B 0/5 人工严格偏好修复版。
2. **自动修复额外消耗较高但全部回退**：5 条完成样本各多消耗 3 次调用（审片+修复+复验）却均回退至初稿。
3. **单轮通用全量 HTML 修改易引入新布局缺陷**：复杂 3D/SVG 场景整页改写易破坏坐标或锚点（如 `B01-03` 组件整体漂移、`B02-01` 卡片裁切）。
4. **视觉评分与评价覆盖度存在波动**：如 `B01-01` 复验 `rhythm` 置空触发 `coverage shrank (7 -> 6)`，`B03-01` 消除 `critical` 缺陷但因 `cMajVis > bMajVis` 排序前置被回退。
5. **被回退修复候选的持久化证据不完整**：`motion_q0_benchmark.py` 未将回退前的 `rev-001` HTML/MP4 落盘。
6. **连续上游 `EOF` 后评测批次未及时熔断**：`B02-02`/`B02-03` 连续 `EOF` 后仍继续提交了 `B03-02`/`B03-03`。
7. **初稿艺术表现、专业排版及视觉细节不足**：源头初稿处于 2.5～3.0 分草稿水平，难以仅靠单轮事后修补跃迁至 4+ 分严格可用。
8. **缺少结构化制作简报、素材规划及成熟创作配方**：需在 Q3～Q7 系统性引入 Creative Brief、Asset Intelligence 与 Motion Recipes。

保留现有 `QualityLoop` 开关、降级机制与 `Fast` 模式等替代路径；不再追加 Q2 付费评测。

