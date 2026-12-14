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
3. **诚实口径**：保留全部 9 次尝试（含失败、截断、未知用量与未评价样本），VLM 自评分仅作内部排序与诊断，最终质量结论以维护者人工盲评为准。
