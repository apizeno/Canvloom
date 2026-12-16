# Canvloom Motion Agent 2.5 · Q4 Creative Explorer 与 Styleframe 工程实施与离线验收报告

- **阶段**：Q4（Creative Explorer、Creative Brief & Prompt Builder、轻量 Asset Planner、Styleframe 真实隔离渲染与审片、ArtDirection 冻结与一致性验证）
- **开发分支**：`antigravity/motion-q4-creative-design`
- **基线提交**：`main` = `e686b306c39f1c61f014da1d645eecdfe8cf3699`（PR #45 Q3 结项合并提交）
- **保护基线**：`motion-m8-quality-baseline` = `95592a3403943779755f6af807ec2935e3f146df`（未改动）
- **当前验收状态（Q4 正式工程结项口径）**：
  - **Q4 Offline Engineering Acceptance**：**`PASS`**（Q4-01～Q4-14 + PR #46 五项复审收尾 + 最终三项定向收尾修复全部通过离线回归与 5/5 CI）
  - **Q4 Batch 1 Quality Improvement Target**：**`NOT ACHIEVED`**（固定评测版本 `668b223779795ae2ce941f375a60e2292788e0c3`，4/4 成片、23/30 次调用、168,339 tokens、0 EOF；CTRL 均分 `3.643/5` vs Q4 `2.571/5`，详见 [Q4-batch1-live-eval-report.md](Q4-batch1-live-eval-report.md) 与冻结索引 [Q4-live-baseline-index.json](Q4-live-baseline-index.json)）
  - **Styleframe Conditioning Mechanism**：**`PARTIALLY VALIDATED`**（B01 Pro Q4 实际附带 2 张样稿进入 Implementer，人工评审 C 还原度与运动保留均为 `4/5`；B02 属 Brief-only 降级）
  - **Q4.4 Full Live Acceptance**：**`INCOMPLETE`**（B03 真实对照与真实纯文本模型配置验证明确暂缓，不伪造通过、不降低 Q4.4 / Q8.4 原有门槛）
  - **Default Strategy**：保持 **`Static Compatibility`**（`enableCreativeDesign` 默认 `false`，Q4 保持 **`Experimental Opt-in`**）
  - **相关归档**：正面与失败案例分析见 [cases/q4-batch1-case-studies.md](cases/q4-batch1-case-studies.md)；Q0～Q4 整体复盘与 Q5～Q7 重点建议见 [Q0-Q4-quality-retrospective.md](Q0-Q4-quality-retrospective.md)。

---

## 1. Q4-01～Q4-14 逐项工程实现清单

| 编号 | 能力项 | 实际源码位置 | 离线验证结论 |
| --- | --- | --- | --- |
| **Q4-01** | Creative Explorer（1～3 实质差异概念） | `internal/motion/agent/creative_explorer.go` | `PASS`（Pro 中/高复杂度支持 2～3 候选；Standard 融合规划 0 额外调用；Fast/低复杂度跳过） |
| **Q4-02** | 候选简明设计 Brief | `internal/motion/agent/creative_explorer.go` | `PASS`（无伪造数值评分） |
| **Q4-03** | 确定性硬门禁筛选 | `ValidateConceptFeasibility` / `EvaluateAndSelectCandidate` | `PASS`（不轻信模型自报 `feasibility`；校验用户硬约束、否定词、本地引擎与预算；全不通过返回 `failed_hard_constraints`） |
| **Q4-04** | 默认自动选择 / 高级手动选择与持久化 | `internal/api/motion_design.go`（`/select-concept`）+ `asset.Service` | `PASS`（完整 `DesignEvidenceAssetID` 独立持久化） |
| **Q4-05** | Styleframe 描述与产物协议 | `internal/motion/agent/styleframe.go` | `PASS`（含 `candidateId`/`sceneId`/`targetTimeSec`/`assetId`/`imageSha256`/`usage`） |
| **Q4-06** | HTML/SVG/Canvas 隔离真实渲染与服务端防空白 | `frontend/src/features/motion/motionExporter.ts` + `critic.RunStyleframeTechnicalCheck` + `critic.ValidateAndDecodeStyleframeImage` | `PASS`（零 `allow-same-origin`；服务端独立像素方差验空白；真实 Chromium 6 类样稿 + CSP 零外联） |
| **Q4-07** | 按复杂度与预算控量生成关键样稿 | `TargetStyleframeCount` + `PlanStyleframeSpecs` | `PASS`（先选方案再出样稿，严保 Implementing 预留额度） |
| **Q4-08** | VLM 样稿审片、不可变版本修正与无 VLM 诚实跳过 | `ParseStyleframeCritique` + `SubmitStyleframeRender` | `PASS`（无 VLM 标 `not_evaluated_no_vision`；阻塞缺陷不伪装通过；修正追加全新不可变 V2 保留 V1 完整产物；校验图片纵横比与持久化状态） |
| **Q4-09** | `FrozenArtDirection` 规范哈希冻结、严格门禁与端到端传递 | `FreezeArtDirection` + `ImplementMotionRun` + `PromptBuilder` + `RepairPlanner` | `PASS`（pending 样稿阻断冻结 `409`；阻塞缺陷样稿剔除并显式降级；冻结后迟到回调拒绝 `409`；附带给 Implementer 前二次校验磁盘资产 SHA-256） |
| **Q4-10** | 条件性图片生成样稿预留 | `StyleframeSpec.RenderMethod` / `Usage` | `PASS`（仅保留协议字段，不提前实现 Q7） |
| **Q4-11** | Styleframe → 成片同时间锚点与一致性验证 | `critic.BuildSamplingPlanWithAnchors` + `prepareStyleframeConsistencyLocked` | `PASS`（Priority-0 `styleframe_anchor` 注入；VLM 在图像/字节上限内配对校验；不足时诚实标 `not_evaluated_budget`/`not_evaluated_no_vision`） |
| **Q4-12** | 不可实现/空白/预算变化显式更新与降级 | `DesignRevisionEvent` + `DegradedWithoutVisual` | `PASS`（绝不静默替换） |
| **Q4-13** | `CreativeBrief` 与 `PromptBuilder` | `creative_brief.go` + `prompt_builder.go` | `PASS`（区分用户硬约束与 Agent 建议；记录完整序列化 `PromptFootprint`；清理 `seal` 套路词；VLM 附真实样稿图，纯文本供紧凑结构/受控 SVG 片段） |
| **Q4-14** | 轻量 `AssetPlanner` | `internal/motion/agent/asset_planner.go` | `PASS`（4 类资产分类；无 `LogoURL` 时禁止伪造 `user_provided`；能力缺口诚实降级） |

---

## 2. 统一预算与兼容边界核查

- **未提高全局默认 `MaxCalls`**：Fast=`1`、Standard+QL=`6`、Pro+QL=`9` 全部保持不变。
- **全阶段共享 `BudgetTracker`**：`exploration` / `fused_planning` / `styleframe_gen` / `styleframe_critique` / `implementing` / `visual-critique` / `visual-repair` 共用同一个 `QualityRun` 与 `BudgetTracker`。
- **关键预算保护（P1 #5 集中收尾强化）**：
  - 引入 `MandatoryDownstreamCalls(qlEnabled, visionCapable)` 统一核算必选下游额度（Implementing 1 次 + 启用 QualityLoop 且具视觉能力时成片初审 1 次 = 2 次）；
  - 可选设计阶段（多候选探索、Styleframe 数量规划、Styleframe 审片、Styleframe V2 修正）执行前强制预留必选下游额度；Standard (`MaxCalls=6`) 在 V1 遇阻塞缺陷时优先跳过可选 V2 修正，确保成片生成与成片审片不被耗尽；
  - 自动视觉修复前强制 `CanAffordCalls(2)`（1 次修复 + 1 次复验），仅剩 1 次调用时不启动无复验修复；
  - 尚无成片前调用 `finalize(action="accept_draft")` 返回 `409 Conflict` 且不误触发取消。
- **两段式 API 原子幂等与并发门禁（P0 #4）**：
  - `QualityRunStore` 实现原子 `AcquireCreateIdempotency` / `CompleteCreateIdempotency` / `AbortCreateIdempotency`；同键同载荷 5 路并发仅触发 1 次运行与精确 2 次上游调用（0 重复扣费）；同键异载荷返回 `409 Conflict` 且 0 新增调用；`Create` 禁止覆盖同名活跃 `QualityRun`；
  - 已处理的 `(styleframeId, version)` 即使更换 `idempotencyKey` 再次提交也返回 `409 Conflict` 且不重复触发 VLM 审片。
- **默认兼容与开关**：`ResolveCreativeDesignEnabled` 默认 `false`（4 级优先级：`CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN=1` > `disableCreativeDesign` > `enableCreativeDesign` / `CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN=1` > 默认 `false`）；未开启时 `POST /api/v1/motion/generate` 保持 Q3 Static Compatibility 路径完全不变。

---

## 2.5 PR #46 独立代码复审五项集中收尾摘要

| 审查项 | 修复前问题 | 修复后状态与验证 |
| --- | --- | --- |
| **1. Q4 Benchmark 真实执行路径（P0）** | `live_sample_q4()` 调用未定义 `render_html()`、与 `run_quality_loop_for_sample()` 签名不匹配、样稿提交失败未阻断/显式降级、Batch 1 共用目录 | 重写 `live_sample_q4()` 复用 `render()` / `run_quality_loop_for_sample()` / `persist_rolled_back_candidate_renders()`；HTML 采用显式 LF 落盘 (`write_text_lf`)；保存全版本 Styleframe HTML/JPG/review/SHA-256；通过 Scenario 19 真实 Mock LLM + Go API + Chromium + FFmpeg 完整跑通 `Design -> Styleframe -> Implement -> MP4 -> Critique -> Finalize -> Report`（`movies=1`, `calls=5`, `attached=1`） |
| **2. Styleframe 不可变版本与证据完整性（P0）** | `SubmitStyleframeRender` 修正 V2 时原地覆盖 V1 字段，且未校验图片纵横比与资产保存失败 | 修正时追加全新不可变 V2（`RenderStatus="pending"`，清空资产/审片字段），完整保留 V1 原产物与审片记录；校验图片纵横比与计划尺寸一致；记录 `PersistenceStatus` 并在 `SaveFromBytes` 失败时诚实返回错误 |
| **3. ArtDirection 冻结门禁强化（P0）** | `pending` 样稿、未渲染 V2、阻塞缺陷样稿或迟到回调未被严格门禁阻断，附带图片未二次核验磁盘 SHA-256 | `/implement` 遇任一 `pending` 样稿返回 `409`；`FreezeArtDirection` 剔除阻塞缺陷/失败样稿并显式进入 `DegradedWithoutVisual`；冻结后迟到回调返回 `409`；附带给 Implementer 前核验磁盘字节 `SHA-256 == ref.ImageSHA256`，损坏/缺失返回 `409` 并回滚冻结状态 |
| **4. 两段式 API 原子幂等与状态转换（P0）** | `CreateMotionDesignRun` 存在先查后建并发窗口；已处理样稿换 key 可重入 | 原子占位 `AcquireCreateIdempotency`（并发共享同一响应，异载荷 `409`）；已处理 `(sfId, version)` 换 key 返回 `409` 且 0 次 VLM 调用；`TestQ4_ConcurrentCreateIdempotencyCountsExactUpstreamCalls` 5 路并发实测精确上游计数 |
| **5. 统一预算预留与成片质量闭环保护（P1）** | 仅预留 1 次 Implementing，未把启用 QL 时的成片初审计入必选下游保护 | 新增 `MandatoryDownstreamCalls`（保护 Implementing + 成片初审）；`TestQ4_StandardBudgetProtectsFinalCritiqueAndExcludesBlockingStyleframe` 验证 Standard `MaxCalls=6` 跳过可选 V2 修正并留足成片与复审额度 |

---

## 3. 离线工程测试与真实 Chromium 回归结果（零付费调用）

| 测试项 | 命令 | 结果 |
| --- | --- | --- |
| Go 全量单元与 HTTP 集成测试 | `go test -race ./internal/... ./cmd/...`（含 `q4_creative_design_test.go`、`motion_q4_test.go`） | **PASS（exit 0）** |
| Go 静态检查与二进制构建 | `go vet ./internal/... ./cmd/...` & `go build ./cmd/server` | **PASS（exit 0）** |
| 前端 TypeScript 与生产构建 | `cd frontend && pnpm typecheck && pnpm build` | **PASS（exit 0）** |
| Q0/Q4 交付物与安全静态校验 | `python scripts/test_motion_q0.py` | **PASS（exit 0）** |
| 工程规范与基线保护检查 | `python scripts/test_engineering_readiness.py` | **PASS（exit 0）** |
| 真实 Chromium 19 场景渲染与 Q4 Benchmark 全链路 | `python scripts/test_motion_render_scenarios.py`（含 `q4-benchmark-full-pipeline-e2e`） | **PASS（19/19）** |
| 真实浏览器 E2E 冒烟与 Style DNA 15 项响应式回归 | `python scripts/e2e_smoke.py` | **PASS（exit 0）** |

---

## 4. 待维护者单独授权的第一批 4 样本真实评测方案（本轮未执行）

待本 PR 通过独立最终复审、5/5 CI 全绿并获维护者单独授权预算后，建议按以下固定交叉配置执行第一批 4 样本（同模型、同线路、同画幅 `16:9` / `8s` / `zh`、同 `QualityLoop` 设置；**四个样本使用四个独立输出目录，不混用 `--resume`**；提前在供应商控制台设置真实硬上限，跨目录由执行脚本或维护者人工统一核算累计费用与连续上游故障熔断）：

1. **B01-01 工业拆解（Pro CTRL vs Pro Q4，各独立目录）**：
   - `B01 CTRL`：`python scripts/motion_q0_benchmark.py live --out data/motion-quality/q4-batch1-b01-ctrl --provider <PROV> --channel <CHAN> --approved-budget-usd <CAP_B01_CTRL> --mode pro --quality-loop --sample-ids B01-01 --allow-runtime-drift`
   - `B01 Q4`：`python scripts/motion_q0_benchmark.py live --out data/motion-quality/q4-batch1-b01-q4 --provider <PROV> --channel <CHAN> --approved-budget-usd <CAP_B01_Q4> --mode pro --quality-loop --enable-creative-design --sample-ids B01-01 --allow-runtime-drift`
2. **B02-01 图解科普（Standard CTRL vs Standard Q4，各独立目录）**：
   - `B02 CTRL`：`python scripts/motion_q0_benchmark.py live --out data/motion-quality/q4-batch1-b02-ctrl --provider <PROV> --channel <CHAN> --approved-budget-usd <CAP_B02_CTRL> --mode standard --quality-loop --sample-ids B02-01 --allow-runtime-drift`
   - `B02 Q4`：`python scripts/motion_q0_benchmark.py live --out data/motion-quality/q4-batch1-b02-q4 --provider <PROV> --channel <CHAN> --approved-budget-usd <CAP_B02_Q4> --mode standard --quality-loop --enable-creative-design --sample-ids B02-01 --allow-runtime-drift`

- **跨目录累计预算与熔断建议（仅供审批估算，实际以供应商账单为准）**：
  - 4 样本调用上限账本：Pro CTRL ≤ 9 次、Pro Q4 ≤ 9 次、Standard CTRL ≤ 6 次、Standard Q4 ≤ 6 次，四条合计理论上限 ≤ 30 次（典型 20～26 次）；
  - 建议供应商账户侧累计硬上限 **\$10.00 USD**（单样本估算约 \$1.00～\$2.50，按实际账单核实，无法核实时保持 `unknown`）；
  - 跨目录统一熔断规则：任两连续样本出现上游系统性 EOF / 5xx 即停止后续目录执行；执行前先确认实验组 `design-response.json` 实际进入 Creative Explorer / Styleframe 路径（避免误将 Brief-only 当完整 Q4）。完成后汇总 Brief 质量、Styleframe 质量、初稿/终稿质量、样稿-成片一致性及新增成本，再决定是否授权 B03 两条对照样本与至少一个真实纯文本模型配置验证。
