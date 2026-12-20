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

## C. 零付费供应商通道诊断（严格区分已确认事实与假设）

### 已确认事实（基于本地源码、`data/canvloom.db` 与本次原始日志，0 远程探测）
1. **Base URL 与端点拼接**：`base_url_mode="root"` + `protocol.GeminiStreamEndpoint` 拼接为 `<provider-base-url>/v1beta/models/gemini-4-neon:streamGenerateContent?alt=sse`，与历史 Q5 `final-g1` 及 Q6 `round1`/`round2` 在同一供应商（`prov_0bbca7e1`）同一通道（`chan_17e16c63`）上成功调用的端点完全一致。
2. **模型与通道绑定**：`gemini-4-neon` 已启用并唯一绑定 `chan_17e16c63`（`gemini.generate`，`timeout_ms=360000`）。
3. **HTTP Client 与超时配置**：`internal/api/handlers.go:92` 使用 `gemini.NewGenerateAdapter(nil)`（Go 默认 `&http.Client{}`，无 5s 客户端硬超时；单次请求上下文超时为 `cfg.TimeoutMs=360s`；默认 `Transport` `TLSHandshakeTimeout=10s`、`IdleConnTimeout=90s`、`ProxyFromEnvironment`，本地未设置 `HTTP_PROXY`/`HTTPS_PROXY`）。
4. **两次请求上下文与时间**：位于 `2026-12-20T02:32:42`–`02:32:52`（UTC `10:32:42Z`–`10:32:52Z`），均为 Planning 纯文本请求（**尚未携带图像附件**），携带 `generationConfig: { maxOutputTokens: 12288, responseMimeType: "application/json", thinkingConfig: { thinkingLevel: "MEDIUM" } }`、`Accept: text/event-stream`、`x-goog-api-key: <redacted>`；两次均在 `a.client.Do(httpReq)` 收到 HTTP 响应头之前约 **`5.0s`**（`5,019 ms` / `5,011 ms`）收到连接 `EOF`。

### 待核实假设（上游具体故障层尚未完全定位）
1. **假设 1（最可能）**：上游供应商代理网关或边缘节点在当时对 `:streamGenerateContent?alt=sse` 路由存在 `~5s` 上游建连/反代超时或瞬时故障，直接断开 TCP 连接返回 `EOF`。
2. **假设 2**：上游代理近期变更了 Gemini 原生 SSE 路由可用性、HTTP/2 流处理或鉴权异常行为（静默断连替代 HTTP 4xx/5xx）。
3. **假设 3**：本地网络链路在当时发生偶发连接中断。

- **最小探测建议（未执行，等待维护者确认与单独授权）**：建议先由维护者在供应商后台确认 `gemini.generate` 通道状态；如确需最小探测，可在已启用 **P0-16 `disableRetries=true`** 的条件下执行单次 `--s03-reuse-only --max-text-calls 2`（遇错最多仅消耗 **1 次** Planning 请求，图像调用固定 **`0` 次**）。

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
