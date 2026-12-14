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

## 2. 离线自动化测试与回归结果（零付费调用）

| 检查项 | 命令 | 结果 |
| --- | --- | --- |
| Go 全量单测与跨 API 集成测试 | `go test ./...`（含 `visual_critic_test.go`、`quality_loop_test.go`、`motion_quality_loop_test.go`） | **PASS（exit 0）**（`-race` 由 GitHub Ubuntu CI `backend` 验证） |
| Go 静态检查与服务端构建 | `go vet ./...` & `go build ./cmd/server` | **PASS（exit 0）** |
| 前端类型检查与生产构建 | `cd frontend && pnpm typecheck && pnpm build` | **PASS（exit 0）** |
| Q0/Q2 离线交付物与 runner 模拟回归 | `python scripts/test_motion_q0.py` | **PASS（exit 0）** |
| 工程规范检查 | `python scripts/test_engineering_readiness.py` | **PASS（exit 0）** |
| 真实 Chromium 14 场景渲染与安全回归 | `python scripts/test_motion_render_scenarios.py` | **PASS（14/14）** |
| 真实浏览器端到端冒烟测试 | `python scripts/e2e_smoke.py` | **PASS（exit 0）** |

> **说明**：本轮未执行任何真实付费模型调用；所有视觉审片与修复闭环测试均基于本地 `httptest` 模拟桩与真实 Chromium 离线渲染完成，**绝不将模拟测试结果视为真实视觉质量提升的证据**。

---

## 3. 待维护者单独授权的 Q2 真实质量对照评测计划

待本 Draft PR 通过独立代码审查并获维护者单独授权真实评测预算后，按以下方案执行（不修改 Q0/Q1 冻结产物）：

1. **实验规模与参数**：B01～B03 各 3 次独立生成（共 9 次），与 Q0/Q1 保持同模型（如 `gpt-6.2-sol` / `openai.responses`，`standard` 模式，中文，16:9，8 秒，无外部素材），`maxRepairRounds = 1`，输出至独立目录 `data/motion-quality/q2-live-<date>/`。
2. **双对照盲评**：
   - **Q2 初稿 vs Q2 最终版配对盲评**（利用每次独立保存的 `draft.html` 与 `source.html` 渲染成片），量化真实修复改善/持平/退化数、实际修复成功率与回退率。
   - **Q2 最终版 vs Q1 冻结对照组混合盲评**，对比重大视觉缺陷率（Q1 为 6/7）、人工技术通过率、严格人工可用率（Q1 为 0/9）及累计模型调用次数、Token、成本与总耗时。
3. **诚实口径**：保留全部 9 次尝试（含失败、截断、未知用量与未评价样本），VLM 自评分仅作内部排序与诊断，最终质量结论以维护者人工盲评为准。
