# Canvloom Motion Agent 2.5 · Q4 Creative Explorer 与 Styleframe 工程实施与离线验收报告

- **阶段**：Q4（Creative Explorer、Creative Brief & Prompt Builder、轻量 Asset Planner、Styleframe 真实隔离渲染与审片、ArtDirection 冻结与一致性验证）
- **开发分支**：`antigravity/motion-q4-creative-design`
- **基线提交**：`main` = `e686b306c39f1c61f014da1d645eecdfe8cf3699`（PR #45 Q3 结项合并提交）
- **保护基线**：`motion-m8-quality-baseline` = `95592a3403943779755f6af807ec2935e3f146df`（未改动）
- **当前验收状态**：
  - **Q4 Offline Engineering Acceptance**：**`PASS`**（待 GitHub 5/5 CI 与独立代码复审确认）
  - **Q4 Quality Improvement Target**：**`NOT RUN`**（本轮零付费模型调用；真实质量改善结论必须等待后续另行授权的 B01～B03 受控对照评测与人工盲评，绝不以离线测试替代真实质量验收）
  - **Default Strategy**：保持 Q3 结项的 **`Static Compatibility`** 默认路径（`enableCreativeDesign` 默认 `false`，仅通过显式开关启用 Q4）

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
| **Q4-08** | VLM 样稿审片、有界修正与无 VLM 诚实跳过 | `ParseStyleframeCritique` + `SubmitStyleframeRender` | `PASS`（无 VLM 标 `not_evaluated_no_vision`；阻塞缺陷不伪装通过；最多 1 轮受预算约束修正） |
| **Q4-09** | `FrozenArtDirection` 规范哈希冻结与端到端传递 | `FreezeArtDirection` + `ApplyFrozenArtDirectionToSpec` + `PromptBuilder` + `RepairPlanner` | `PASS`（排除 `Hash` 与 `FrozenAt` 计算确定性 SHA-256；传递至 `MotionSpec`/Implementer/`QualityRun`/`VisualCritic`/`RepairPlanner`） |
| **Q4-10** | 条件性图片生成样稿预留 | `StyleframeSpec.RenderMethod` / `Usage` | `PASS`（仅保留协议字段，不提前实现 Q7） |
| **Q4-11** | Styleframe → 成片同时间锚点与一致性验证 | `critic.BuildSamplingPlanWithAnchors` + `prepareStyleframeConsistencyLocked` | `PASS`（Priority-0 `styleframe_anchor` 注入；VLM 在图像/字节上限内配对校验；不足时诚实标 `not_evaluated_budget`/`not_evaluated_no_vision`） |
| **Q4-12** | 不可实现/空白/预算变化显式更新与降级 | `DesignRevisionEvent` + `DegradedWithoutVisual` | `PASS`（绝不静默替换） |
| **Q4-13** | `CreativeBrief` 与 `PromptBuilder` | `creative_brief.go` + `prompt_builder.go` | `PASS`（区分用户硬约束与 Agent 建议；记录完整序列化 `PromptFootprint`；清理 `seal` 套路词；VLM 附真实样稿图，纯文本供紧凑结构/受控 SVG 片段） |
| **Q4-14** | 轻量 `AssetPlanner` | `internal/motion/agent/asset_planner.go` | `PASS`（4 类资产分类；无 `LogoURL` 时禁止伪造 `user_provided`；能力缺口诚实降级） |

---

## 2. 统一预算与兼容边界核查

- **未提高全局默认 `MaxCalls`**：Fast=`1`、Standard+QL=`6`、Pro+QL=`9` 全部保持不变。
- **全阶段共享 `BudgetTracker`**：`exploration` / `fused_planning` / `styleframe_gen` / `styleframe_critique` / `implementing` / `visual-critique` / `visual-repair` 共用同一个 `QualityRun` 与 `BudgetTracker`。
- **关键预算保护**：
  - 可选设计阶段前通过 `CanAffordCalls` 预留必选 `implementing` 额度；
  - 自动视觉修复前强制 `CanAffordCalls(2)`（1 次修复 + 1 次复验），仅剩 1 次调用时不启动无复验修复；
  - 尚无成片前调用 `finalize(action="accept_draft")` 返回 `409 Conflict` 且不误触发取消。
- **默认兼容与开关**：`ResolveCreativeDesignEnabled` 默认 `false`（4 级优先级：`CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN=1` > `disableCreativeDesign` > `enableCreativeDesign` / `CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN=1` > 默认 `false`）；未开启时 `POST /api/v1/motion/generate` 保持 Q3 Static Compatibility 路径完全不变。

---

## 3. 离线工程测试与真实 Chromium 回归结果（零付费调用）

| 测试项 | 命令 | 结果 |
| --- | --- | --- |
| Go 全量单元与 HTTP 集成测试 | `go test ./internal/... ./cmd/...`（含 `q4_creative_design_test.go`、`motion_q4_test.go`） | **PASS（exit 0）** |
| Go 静态检查与二进制构建 | `go vet ./internal/... ./cmd/...` & `go build ./cmd/server` | **PASS（exit 0）** |
| 前端 TypeScript 与生产构建 | `cd frontend && pnpm typecheck && pnpm build` | **PASS（exit 0）** |
| Q0/Q4 交付物与安全静态校验 | `python scripts/test_motion_q0.py` | **PASS（exit 0）** |
| 工程规范与基线保护检查 | `python scripts/test_engineering_readiness.py` | **PASS（exit 0）** |
| 真实 Chromium 18 场景渲染与 Q4 Styleframe 矩阵 | `python scripts/test_motion_render_scenarios.py` | **PASS（18/18）** |
| 真实浏览器 E2E 冒烟与 Style DNA 15 项响应式回归 | `python scripts/e2e_smoke.py` | **PASS（exit 0）** |

---

## 4. 待维护者单独授权的第一批 4 样本真实评测方案（本轮未执行）

待本 PR 通过独立代码复审、5/5 CI 全绿并获维护者单独授权预算后，建议按以下固定交叉配置执行第一批 4 样本（同模型、同线路、同画幅 `16:9` / `8s` / `zh`、同 `QualityLoop` 设置，提前在供应商控制台设置真实硬上限）：

1. **B01-01 工业拆解（Pro 对照 vs Pro Q4）**：
   - 对照组：`python scripts/motion_q0_benchmark.py live --out data/motion-quality/q4-batch1-ctrl --provider <PROV> --channel <CHAN> --approved-budget-usd <CAP> --mode pro --quality-loop --sample-ids B01-01 --allow-runtime-drift`
   - Q4 实验组：`python scripts/motion_q0_benchmark.py live --out data/motion-quality/q4-batch1-q4 --provider <PROV> --channel <CHAN> --approved-budget-usd <CAP> --mode pro --quality-loop --enable-creative-design --sample-ids B01-01 --allow-runtime-drift`
2. **B02-01 图解科普（Standard 对照 vs Standard Q4）**：
   - 对照组：`python scripts/motion_q0_benchmark.py live --out data/motion-quality/q4-batch1-ctrl --resume --provider <PROV> --channel <CHAN> --approved-budget-usd <CAP> --mode standard --quality-loop --sample-ids B02-01 --allow-runtime-drift`
   - Q4 实验组：`python scripts/motion_q0_benchmark.py live --out data/motion-quality/q4-batch1-q4 --resume --provider <PROV> --channel <CHAN> --approved-budget-usd <CAP> --mode standard --quality-loop --enable-creative-design --sample-ids B02-01 --allow-runtime-drift`

- **预计调用与费用区间（仅供审批估算，实际以供应商账单为准）**：4 样本预计累计 20～30 次调用（Pro 组单条 ≤ 9 次，Standard 组单条 ≤ 6 次），预计约 **\$4 ～ \$10**；连续 2 次上游系统性 EOF 自动熔断；完成后核对 Brief 质量、Styleframe 质量、初稿/终稿质量、样稿-成片一致性及新增成本，再决定是否授权 B03 两条对照样本与至少一个真实纯文本模型配置验证。
