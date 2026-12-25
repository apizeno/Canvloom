# Canvloom Motion Agent 2.5 · Q7 Live Smoke Stabilization 专项修复报告

- **日期**：2026-12-19
- **研发分支 / Draft PR**：`antigravity/motion-q7-multimodal-assets` / PR #50（保持 `DRAFT`）
- **修复前基线 HEAD**：`bb89357a52730a42c7f99835b935ff3823fa4af8`（CI Run `50472506786` 五项全绿）
- **本轮付费模型调用次数**：**`0` 次**（文本 `0` 次、图像 `0` 次；首轮真实实验证据目录 `data/motion-quality/q7-live-smoke-20261219/` 完整只读保护、零覆盖）
- **人工质量结论**：`humanQualityImproved = "not_evaluated"`（等待维护者人工盲评）
- **版本与保护基线**：`VERSION=0.5.0`、`motion-m8-quality-baseline` = `95592a3403943779755f6af807ec2935e3f146df`、`Static Compatibility`（Q3～Q7 实验开关默认关闭）、8 个 M8 示例与历史冻结证据零变更。

---

## 1. 专项修复矩阵（P0-10～P0-12、P1-20～P1-21）

| 编号 | 根因定位 | 修复方案与生产代码位置 | 回归测试与验证结果 |
| --- | --- | --- | --- |
| **P0-10** | `router.Engine.Resolve` 在 `manual` 模式省略 `channelId` 时未查询 `models` 注册表绑定通道，直接回落默认 `openai.chat`；且 `Decision.ChannelID` 仅透传原始请求值而非实际解析通道 | `internal/provider/service.go` 新增 `ResolveChannelWithID()`；`internal/router/router.go` 优先按显式 `channelId`（校验归属/启用/模态兼容）→ 同供应商同模态已启用注册模型绑定通道（同优先级跨协议冲突时返回 `ErrAmbiguousRoute` fail-closed）→ 未注册 BYOK 回退，并在 `Decision.ChannelID` 与 `internal/api/motion.go`（`resolvedProviderId` / `resolvedChannelId` / `resolvedProtocolType`）记录真实解析结果；零供应商/模型硬编码 | `internal/router/router_test.go`（`TestManualRoutingHonorsModelRegistryChannelAndBoundaries`）与 `internal/api/motion_q7_stabilization_test.go`（`TestQ7Stabilization_P010_MultiChannelRoutingAndGeminiInlineData`，验证多通道网关省略 `channelId` 实际命中 Gemini 路径与 `inlineData`）全部 **PASS** |
| **P0-11** | `orchestrator.go` 仅在 Implementing 注入权威生产素材清单，Planning 未获知素材契约，导致真实 S02 中 `obj-hero-asset-1` 出现在 HTML 却未注册入 `MotionSpec 2.0` | `internal/motion/agent/q7_multimodal.go` 新增 `BuildPlanningAuthorizedAssetManifestBlock()` 与保守确定性对账器 `ReconcileProductionAssetObjects()`（仅在授权 `production_asset`、权威 `objectId`、唯一 `<img>` 匹配 `data-cv-obj` + `data-cv-asset-id` + `src` 且位于已声明有效 `data-cv-scene` 时补全，严禁晋升 `reference_only` 或从任意 `<img>` 伪造）；`orchestrator.go` 在 Planning 注入契约，并在 `Q7BProductionAssetEvidence` 明确区分 `plannedInSpec`、`reconciledIntoSpec`、`boundInHtml`、`editableImageLayerReady`、`specMismatches` | `TestQ7Stabilization_P011_PlanningContractReconciliationAndM4`（验证 Planning/Implementing 双阶段请求体、Planner 遗漏场景保守对账及随后零调用 M4 `replace_asset` + `set_image_frame`）与 `TestQ7Stabilization_P011_ReconcileRejectsUnsafeCasesAndRealS02Offline`（覆盖 `reference_only` 拒绝、重复 ID、未声明场景拒绝与真实 S02 离线副本回归）全部 **PASS** |
| **P0-12** | `run_q7_live_smoke.py` 存在本地 `providerId` 默认值、未强制校验预期协议、未在请求前持久化预留额度、异常/缺 `runReport` 时未保守扣减、未阻止复用已有输出目录 | 全面整改 `scripts/run_q7_live_smoke.py`：移除本地默认 `providerId`，Live 模式强制要求 `--provider-id` / `--channel-id` / `--image-channel-id` 并在首跳前执行零付费 `verify_live_route_config()`；`ensure_clean_output_dir()` 阻止覆盖已有实验目录并采用唯一 `batchId`；每样本开始前调用 `reserve_sample_in_ledger()` 原子落盘，超时/异常/缺 `runReport` 时调用 `reconcile_uncertain_sample_in_ledger()` 保守扣减并终止；实际解析协议不符即停；盲评包仅收录本批次新鲜 `VALID` 的 S01/S02 | `scripts/test_q7_live_smoke_guards.py`（5 项故障注入单测）与 `scripts/run_q7_live_smoke.py --mode mock` 零付费全链路 E2E 全部 **PASS** |
| **P1-20** | 评测脚本误读 `thinkingTokens` 而非 `StageExecutionReport.reasoningTokens`；首轮报告将 S03 Planning 误算为失败（写成 `6/8` 而非 `7/8`）；未说明高输出 Token 原因 | 修正 `extract_call_counts()` 映射 `reasoningTokens` 且不重复计入 `billableOutputTokens`；复核首轮 4 样本逐阶段 `stageReports` 并更正执行报告口径为 **`7/8` 文本调用成功**（详见第 2 节分析） | `test_extract_call_counts_reasoning_tokens_and_missing_report` **PASS**；已同步修正 `Q7-live-smoke-execution-report.md` |
| **P1-21** | Q7-B 证据缺少实际模型/尺寸/字节记录；`1.83 MB` 原生 PNG 样稿直传过大；缺乏复用已持久化 `reference_only` 样稿的零生图能力 | `Q7BProductionAssetEvidence` 补齐 `modelReturned`/`requestedSize`/`actualWidth`/`actualHeight`/`mimeType`/`sizeBytes`；`q7_multimodal.go` 新增基于 Go 标准库（零新依赖）的条件附件下采样 `PrepareStyleframeAttachment()`（仅当 `> 1.2 MiB` 或长边 `> 1280px` 时转高质量 JPEG `q=90`，保留原始持久化 PNG 与 SHA-256，派生字节 SHA-256 同样写入 `reference_only` 防护清单）；`GenerateMotion` 支持安全复用已验证 `reference_only` 的 `styleframeAssetId`（0 次新图像调用） | `TestQ7Stabilization_P010_MultiChannelRoutingAndGeminiInlineData` 验证 `1672×941` (>1.2 MiB) PNG 触发 JPEG 派生下采样（核验 Gemini `inlineData` 实际字节 SHA-256），并验证 `styleframeAssetId` 复用 0 新增生图调用 **PASS** |

---

## 2. 首轮真实样本逐阶段 Token 与成功计数复核（P1-20）

逐条核对 `data/motion-quality/q7-live-smoke-20261219/*/response.json` 中 `runReport.stageReports`（注：首轮 4 样本实际路由至 **`openai.chat`** 而非 `gemini.generate`，因此首轮**不能**称为 Gemini 原生协议实验）：

| 样本 | Stage | Status | `plannedOutputTokens` | `inputTokens` | `outputTokens` | `reasoningTokens` | `billableOutputTokens` |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| **S04** | `planning` (1) | `planning_succeeded` | `12,288` | `4,536` | `9,195` | `None` | `9,195` |
| **S04** | `implementing` (1) | `succeeded` | `32,768` | `18,438` | `23,583` | `None` | `23,583` |
| **S01** | `planning` (1) | `planning_succeeded` | `12,288` | `4,459` | `11,082` | `None` | `11,082` |
| **S01** | `implementing` (1) | `succeeded` | `32,768` | `19,633` | `32,108` | `None` | `32,108` |
| **S02** | `planning` (1) | `planning_succeeded` | `12,288` | `4,459` | `9,932` | `None` | `9,932` |
| **S02** | `implementing` (1) | `succeeded` | `32,768` | `20,490` | `27,253` | `None` | `27,253` |
| **S03** | `planning` (1) | `planning_succeeded` | `12,288` | `4,349` | `10,113` | `None` | `10,113` |
| **S03** | `implementing` (1) | `failed` (HTTP 401) | `24,576` | `None` | `None` | `None` | `None` |

- **成功计数更正**：总计 8 次文本调用中 **7 次成功、1 次失败**（`7/8`，S03 Planning 成功而 Implementing 返回 401）。
- **为何 2 次调用样本的 `outputTokens` 达 3.2 万～4.3 万**：
  1. `BudgetPlanner` 在启用 `MotionSpecV2` 且识别到 `gemini-4-*` 具备 `SharedReasoningOutputCap=true` 时，按 Q6 既定策略将 Planning / Implementing 输出上限设为 `12,288` / `32,768`（为共享思考 + 可见输出预留空间）。
  2. 首轮因 P0-10 误路由至 `openai.chat`（`internal/protocol/adapters/openai/chat.go`），该适配器**不发送** Gemini 原生 `thinkingConfig`（`ReasoningConfig` 未下发），且**未解析** OpenAI 兼容扩展字段 `completion_tokens_details.reasoning_tokens`；上游代理对 `gemini-4-neon` 在 `/chat/completions` 接口上的思考 Token 极可能直接合并计入 `completion_tokens`（具体计费归并语义因上游未提供官方字段说明，**诚实标记为未确认**）。
- **关于 S03 401 的独立区分**：路由错误（`openai.chat` vs `gemini.generate`）、上游认证错误（`401 auth_error`）与大体积附件（`1.83 MB` PNG）为三个独立问题；P1-21 下采样**不宣称**已解决该 401 问题。

---

## 3. 首轮真实失败产物的零付费离线回归（第 7 节）

严格保护 `data/motion-quality/q7-live-smoke-20261219/` 原件（零篡改）：
- **S02 真实失败作品离线回归（`PASS`）**：`TestQ7Stabilization_P011_ReconcileRejectsUnsafeCasesAndRealS02Offline` 在内存中只读加载真实 `S02/motion.html`、`S02/spec.json` 与 `S02/asset_manifest.json`，确认原始 Spec 确实未规划 `obj-hero-asset-1`（`PlannedInSpec=false`），并在满足全部可信契约不变量（授权 `production_asset`、唯一 `<img>` 匹配权威 `objectId`/`assetId`/`src`、位于已声明有效场景内）的独立内存副本中成功完成确定性对账（`ReconciledIntoSpec=true`, `ReconciledObjectIDs=["obj-hero-asset-1"]`）。
- **S03 既有 `reference_only` 样稿零生图复用可行性（`PASS` Mock 验证）**：`GenerateMotion` 新增 `styleframeAssetId` 安全复用路径（严格校验本地 `asset_governance` 为已验证 `reference_only`），`TestQ7Stabilization_P010_MultiChannelRoutingAndGeminiInlineData` 已在零付费 Mock 下证实：复用已有样稿时新增图像调用为 **`0`**，且真实通过 `gemini.generate` 发送 `inlineData` 附件。

---

## 4. 下一轮最小范围真实补证建议（本轮未执行，等待维护者授权）

仅需 **0 次新图像调用**、最多 **4 次文本调用**（单任务上限 4，实际预期 2 次）：
1. **补证 S03（复用既有样稿 `ast_f5b2b56d-3698-4559-bc2b-fa368884227f`）**：显式指定 `gemini.generate` 通道（`--channel-id`）与 `styleframeAssetId="ast_f5b2b56d-3698-4559-bc2b-fa368884227f"`，验证真实 `gemini.generate` `inlineData` 传递与 `reference_only` 成片还原（**0 次付费生图**，2～4 次文本调用）。
2. 如需额外验证 P0-11 真实 LLM Planning 阶段原生声明 `image_layer` + 真实作品 M4 编辑，可另行申请 1 次 `S02` 补证（复用已有 `ast_1aad76b7-...` 通过 `authorizedAssetIds` 亦可实现 **0 次付费生图**）。
