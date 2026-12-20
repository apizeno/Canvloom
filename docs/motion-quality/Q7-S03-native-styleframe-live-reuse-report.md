# Canvloom Motion Agent 2.5 · Q7-A S03 最小真实能力补证执行与零付费整改报告

- **执行日期**：2026-12-20
- **批次 ID**：`s03-reuse-verify-01`
- **研发分支 / Draft PR**：`antigravity/motion-q7-multimodal-assets` / PR #50（保持 `DRAFT`）
- **实测执行基线 HEAD**：`abb9e0c6eee97e7162ac23f172377aef53830508`（CI Run `50591483516` 五项全绿）
- **最终实验结论**：**`FAIL`**（上游 `gemini.generate` `:streamGenerateContent?alt=sse` 接口在 Planning 阶段两次均在约 `5.0s` 时返回 `EOF`，导致 HTTP `502`、`planning_failed`，未到达 Implementing 多模态附件发送阶段）
- **重试口径修正说明**：**本次未重新执行整个 S03 批次，也未切换模型或重新生图；但 Orchestrator 内部发生一次 Planning 自动重试，两次调用均返回 `EOF`**（总文本调用 `2/2`，未满足阶段级禁止自动重试约束，现已通过 **P0-16** 零付费整改关闭）。
- **人工质量评价**：`humanQualityImproved = "not_evaluated"`（本轮无成片输出）
- **版本与保护基线**：`VERSION=0.5.0`、`motion-m8-quality-baseline` = `95592a3403943779755f6af807ec2935e3f146df`、`Static Compatibility`（Q3～Q7 实验开关默认关闭）、8 个 M8 示例与首轮/本轮冻结证据零修改。

---

## A. 调用与预算核验（逐阶段底层证据）

| 核验项 | 实际记录值 |
| --- | --- |
| 执行范围 | 仅 `S03`（`B03` 原始提示词：`把品牌故事画成极简几何叙事动画，用色块变形与大字标题讲清理念`） |
| 请求模型 / 供应商返回模型 | `gemini-4-neon` / `null`（上游 EOF 未返回响应体） |
| 实际路由（`resolved*`） | `resolvedProviderId = "prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d"`、`resolvedChannelId = "chan_17e16c63-2729-4742-bbf6-e0ffc77a6962"`、`resolvedProtocolType = "gemini.generate"`（与预期 100% 一致，零路由漂移） |
| 文本调用次数 | **`2 / 2`**（Planning Attempt 1 失败 `5,019 ms` + Planning Attempt 2 内部自动重试失败 `5,011 ms`；Implementing **`0` 次**；阶段级禁止重试约束未满足，见 P0-16 整改） |
| 图像调用次数 | **`0 / 0`**（`authorizeImageGeneration=false`，`imageLedger = []`，零新增图像调用） |
| 阶段输出限制 (`plannedOutputTokens`) | Planning `12,288`（含 `4,096` 思考预留，`ReasoningConfig{mode:"level", level:"MEDIUM"}`）；Implementing 未进入 |
| `finishReason` | `null`（连接 `EOF`） |
| Token 用量 | 上游 EOF 未返回 `usageMetadata`；JSON 聚合为 `0`，**诚实标记为 `unknown / unconfirmed`**（绝不视为已证实零消耗） |
| 费用状态 | `costBudgetMode = "target_only"`、`actualCostUsd = null`、`costStatus = "unknown"` |
| 总耗时 / 截止时间 | `10,123 ms` / `360 s` |

### 原始逐阶段报告（`stageReports`）
1. `stage="planning"`, `attempt=1`, `status="failed"`, `plannedOutputTokens=12288`, `durationMs=5019`, `truncated=false`, `note="upstream call error"`
2. `stage="planning"`, `attempt=2`, `status="failed"`, `plannedOutputTokens=12288`, `durationMs=5011`, `truncated=false`, `note="upstream call error"`

- **脱敏错误信息**：`motion planning stage failed: upstream gemini request failed: Post "<provider-base-url>/v1beta/models/gemini-4-neon:streamGenerateContent?alt=sse": EOF`

---

## B. 样稿复用与多模态激活核验

| 阶段 | 状态 | 说明与证据 |
| --- | --- | --- |
| 样稿前置准入完成 (`strictStyleframeReuse=true`) | **PASS** | `ast_f5b2b56d-3698-4559-bc2b-fa368884227f` 通过存在性、治理（`verified reference_only`）、磁盘 SHA-256（`e9cf4677e381a367cde114b5dfb2e0c82b625575c361e7aafbfbffc289ac7f82`）、像素解码、派生附件生成（`1280×720` `image/jpeg`、`145,235 B`、SHA-256 `48907447afee11e556332ec609a3b80cf87c88cbd2a92a70843d2735d2d4e636`）与临时引用建立；失败后 `asset_refs` 自动清理为 `[]` |
| 视觉附件准备 (`AttachmentPrepared`) | **NOT REACHED（`false`）** | 发生在 Implementing 阶段；本轮在 Planning 失败停止 |
| 实际发送 (`SentToTextModel`) | **NOT REACHED（`false`）** | 样稿真实附件发送**未发生** |
| 供应商响应 (`ProviderResponded`) | **NOT REACHED（`false`）** | 未收到 Implementing 响应 |
| 成片生成与导出 | **NOT REACHED（无成片）** | 未生成 `MotionSpec`、`motion.html`、关键帧及 `export.mp4` |

---

## C. 零付费历史回归对比与通道诊断（Q6 `B02-01` vs Q7 `S03`，0 远程探测）

### C.1 Q6 `B02-01` 成功实验与 Q7 `S03` 逐项代码及配置对比

| 对比维度 | Q6 `B02-01`（成功产出完整 MP4） | Q7 `S03`（`s03-reuse-verify-01`，两次 `~5.0s` EOF） | 差异结论 |
| --- | --- | --- | --- |
| 原始证据与 Git SHA | `data/motion-quality/q6-round2-b02-smoke-verify/`；SHA `444eead546f4249510c9cab1cedf5cecc1f7cefa`（合并 `main` `7560980f`） | `data/motion-quality/q7-s03-reuse-smoke-s03-reuse-verify-01/`；SHA `abb9e0c6`（当前整改 `17ee5841`） | 已定位原始证据 |
| `internal/protocol/adapters/gemini/` & `url.go` | `gemini.GenerateAdapter` + `GeminiStreamEndpoint` | `git diff 7560980f..HEAD`：**`0` 行变更** | **完全一致（无回归）** |
| HTTP Client / Transport | `handlers.go:92`：`gemini.NewGenerateAdapter(nil)`（Go 默认 `&http.Client{}` 与 `http.DefaultTransport`） | `handlers.go:92`：`gemini.NewGenerateAdapter(nil)`（**未改动**；`safenet.go` 改动仅作用于 `fal`/`images`/`asset` 客户端，不作用于 `gemini`） | **完全一致（无回归）** |
| 是否新增 5s 超时或网络限制 | 无（实测 Planning 72.6s / 49.8s、Implementing 120.5s 均正常） | 全量 `git diff 7560980f..HEAD -- internal/` 检索确认：**零新增** `5s`/`5000ms` 超时、`ResponseHeaderTimeout` 或新网络/代理限制 | **无 Canvloom 引入的网络回归** |
| Provider / Channel / Model / Timeout | `prov_0bbca7e1` / `chan_17e16c63`（`gemini.generate`，`base_url_mode="root"`，`timeout_ms=360000`）/ `gemini-4-neon` | 完全相同的 `prov_0bbca7e1` / `chan_17e16c63`（`gemini.generate`，`base_url_mode="root"`，`timeout_ms=360000`）/ `gemini-4-neon` | **完全一致** |
| 流式端点与请求头 | `POST <provider-base-url>/v1beta/models/gemini-4-neon:streamGenerateContent?alt=sse`；`x-goog-api-key`、`Accept: text/event-stream`、`Content-Type: application/json` | 完全一致 | **完全一致** |
| Planning `BudgetPlan` 与 `ReasoningConfig` | `maxOutputTokens=12288`、`reasoning={mode:"level", level:"MEDIUM"}`、`reasoningHeadroomTokens=4096`、`responseMimeType="application/json"` | **逐字段完全一致**（且 Planning 为纯文本，未携带图像附件） | **完全一致** |

- **Canvloom 自身回归判断**：基于 `git diff 7560980f..HEAD` 与原始产物逐项比对，**未发现 Canvloom 在 Q7 引入任何影响 `gemini.generate` 建连、超时、Transport、路由或请求载荷的网络回归**。
- **故障归因边界**：在未获得上游网关日志或授权探测前，**不武断归责于供应商通道永久故障或 Gemini 协议不兼容**；仅客观记录“相同代码与配置在当时窗口于 `5,019 ms` / `5,011 ms` 收到 `EOF`”，具体故障层（本地网络/代理链路 vs 边缘节点 vs 网关后端）待核查网关日志确认。

### C.2 供维护者核查 `api-zeno` 网关日志的脱敏请求上下文
- **UTC 时间窗口**：`2026-12-20T10:32:40Z` ～ `2026-12-20T10:32:55Z`（PST `02:32:40` ～ `02:32:55`）
- **端点与模型**：`POST /v1beta/models/gemini-4-neon:streamGenerateContent?alt=sse`（`x-goog-api-key: <redacted>`；注：`gemini.GenerateAdapter` 当前不发送自定义 `X-Request-ID` 请求头）
- **失败请求 1**：约 `2026-12-20T10:32:42Z` → `10:32:47Z`（`durationMs=5019`，Planning Attempt 1，纯文本约 `2,587` est. input tokens，`maxOutputTokens=12288`，`thinkingLevel="MEDIUM"`，响应头前 `EOF`）
- **失败请求 2**：约 `2026-12-20T10:32:47Z` → `10:32:52Z`（`durationMs=5011`，Planning Attempt 2，同上载荷，响应头前 `EOF`）
- **最小探测建议（未执行，等待维护者确认与单独授权）**：待维护者核查上述时间窗口网关日志后，如确认通道恢复且授权复测，可在已启用 **P0-16 `disableRetries=true`** 的条件下执行单次 `--s03-reuse-only --max-text-calls 2`（遇错最多仅消耗 **1 次** Planning 请求，图像调用固定 **`0` 次**）。

---

## D. P0-16 与失败态证据完整性零付费整改结果

1. **P0-16 严格禁止自动重试控制（`budget.disableRetries`）**：
   - `internal/motion/agent/budget.go`：`BudgetRequest` 新增 `DisableRetries bool`（默认 `false`，普通创作及 Fast/Standard/Pro 默认预算零改动）；启用后 `Planning.MaxAttempts=1`、`Implementing.MaxAttempts=1`、`Repair.MaxAttempts=0`、`Critique.MaxAttempts=0`。
   - `internal/motion/agent/orchestrator.go`：`disableRetries=true` 下 Planning 失败（含 EOF 或非法 JSON）立即终止，不进入 Implementing，不触发技术修复。
   - `internal/api/motion.go` 与 `scripts/run_q7_live_smoke.py`：`motionBudgetReq` 透传 `disableRetries`，S03 单样本模式显式开启 `budget.disableRetries=true`。
2. **失败态 `q7Report` 证据完整性**：
   - `orchestrator.go` 初始化 `RunReport` 时即挂载 `in.Q7Report` 与 `in.Q7EffectiveFlags`，`motion.go` 失败返回体亦保留 `q7Report`，确保 Planning 提前失败时仍完整保留前置样稿复用证据且诚实标记 `AttachmentPrepared=false` / `SentToTextModel=false` / `AttachedToTextModel=false`。
3. **零付费 Mock 回归（`TestQ7Stabilization_P016_DisableRetriesAndFailureQ7Evidence` 全部 `PASS`）**：
   - Planning EOF（`disableRetries=true`）→ 文本调用=`1`、图像=`0`，`runReport.q7Report` 完整保留前置复用证据且发送标记为 `false`；
   - Planning 非法 JSON（`disableRetries=true`）→ 文本调用=`1`（无第二次 Planning）；
   - Planning 成功 + Implementing 损坏 HTML（`disableRetries=true`）→ 文本调用=`2`（不调用技术修复）；
   - 正常成功路径（`disableRetries=true`）→ Planning `1` + Implementing `1` = `2` 次；
   - 默认非严格模式（`disableRetries=false`）→ Planning 非法 JSON 自动重试并成功（`3` 次，无回归）。

---

## E. 本地原始证据路径索引（`.gitignore` 覆盖，零篡改）
- 运行清单与账本：`data/motion-quality/q7-s03-reuse-smoke-s03-reuse-verify-01/run-manifest.json`、`budget-ledger.json`
- S03 请求/响应与服务日志：`data/motion-quality/q7-s03-reuse-smoke-s03-reuse-verify-01/S03/request.json`、`response.json`、`server.log`
- 复用的原始 `reference_only` 样稿：`data/motion-quality/q7-live-smoke-20261219/S03/assets/0_ast_f5b2b56d-3698-4559-bc2b-fa368884227f_reference_only.png`
