# Canvloom Motion Agent 2.5 · Q7-A S03 最小真实能力补证执行报告（汇总三轮独立实验）

- **研发分支 / Draft PR**：`antigravity/motion-q7-multimodal-assets` / PR #50（保持 `DRAFT`）
- **版本与保护基线**：`VERSION=0.5.0`、`motion-m8-quality-baseline` = `95592a3403943779755f6af807ec2935e3f146df`、`Static Compatibility`（Q3～Q7 实验开关默认关闭）、8 个 M8 示例与全部三轮冻结证据零篡改。
- **人工质量评价（已归档维护者实测评分）**：`humanQualityImproved = "no_gain"`（还原度 `1/5`、视觉 `1/5`、动效 `1/5`、整体 `1/5`；**技术闭环 `PASS` 与艺术质量目标 `NOT ACHIEVED` 严格区分记录**，完整原始评价、源码根因与修订方案见 `docs/motion-quality/Q7-post-human-review-quality-improvement-plan.md`）。

---

## 总览：三轮 S03 独立实验结论对照（全部冻结保留）

| 实验轮次 | 批次 ID / 证据目录 | 执行基线 HEAD | 实际协议 | 文本/图像调用 | 工程与真实链路结论 | 核心说明 |
| --- | --- | --- | --- | --- | --- | --- |
| **首轮冒烟 S03** | `q7-live-smoke-20261219` | `1257dab3` | `openai.chat` + `openai.images.generate` | 文本 `2` / 图像 `1` | **`FAIL`** | `gpt-image-2` 生成 `reference_only` 样稿 `ast_f5b2b56d-3698-4559-bc2b-fa368884227f`（`1672×941`）；Planning 成功，Implementing 401 失败（详见 `Q7-live-smoke-execution-report.md`） |
| **第一次补证** | `s03-reuse-verify-01` | `abb9e0c6` | `gemini.generate` | 文本 `2/2` / 图像 `0/0` | **`FAIL`** | 样稿前置准入通过；Planning 两次在约 `5.0s` 遇 `EOF`（历史根因 `unconfirmed`），未进入 Implementing；触发 **P0-16**（`budget.disableRetries=true`）与失败态 `q7Report` 整改 |
| **第二次补证（最终）** | **`s03-reuse-verify-02`** | **`c3e80015`** | **`gemini.generate`** | **文本 `2/2` / 图像 `0/0`** | **`PASS`** | **10 项真实多模态闭环验收全部通过**：零新增生图、原样稿真实复用并经 Gemini `inlineData` 附带至 Implementing、`reference_only` 零偷渡、16/16 对象 DOM 绑定、`repeatSeekDiff=0.0`、960×540@24fps 8.0s H.264 MP4 实测解码通过 |

---

## 第一部分：第二次补证（`s03-reuse-verify-02`）完整实测证据（**`PASS`**）

- **执行日期 / UTC 时间窗口**：`2026-12-20T12:46:25Z` ～ `2026-12-20T12:50:18Z`（北京时间 `2026-12-20 20:46:25` ～ `20:50:18`，总耗时 `200,640 ms` / `360 s` 截止时间）
- **实测基线 HEAD**：`c3e80015786435cbdd6bf67f176c1a1446e55d50`（CI Run `50617299069` 五项全绿）
- **运行 ID / 版本 ID**：`runId = "qrun-4cce70e9-6bee-4995-b15f-3f3b7741a7a8"`、`revisionId = "rev-000"`

### 1.1 调用、路由与预算核验（逐阶段底层证据）

| 核验项 | 实际记录值 |
| --- | --- |
| 执行范围 | 仅 `S03`（`B03` 原始提示词：`把品牌故事画成极简几何叙事动画，用色块变形与大字标题讲清理念`） |
| 请求模型 / 供应商返回模型 | `gemini-4-neon` / `gemini-4-neon` |
| 实际路由（`resolved*`） | `resolvedProviderId = "prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d"`、`resolvedChannelId = "chan_17e16c63-2729-4742-bbf6-e0ffc77a6962"`、`resolvedProtocolType = "gemini.generate"`（零漂移） |
| 文本调用次数 | **`2 / 2`**（Planning `1` 次 + Implementing `1` 次，`budget.disableRetries=true`，零自动重试） |
| 图像调用次数 | **`0 / 0`**（`authorizeImageGeneration=false`，`imageLedger = []`，`quotaArbitrationPolicy = "zero_image_quota"`） |
| Token 累计用量 | `input = 26,346`、`output = 31,743`、`reasoning = 209`、`billableOutput = 31,952`、`total = 58,298` |
| 费用状态 | `costBudgetMode = "target_only"`、`actualCostUsd = null`、`costStatus = "unknown"`（`unknownPricingCalls = 2`，不伪造 `0`） |
| `runReport.status` / `technicalPassed` | `status = "degraded"`（原因仅限显式实验限制：`["job disableRetries=true: planning/implementing maxAttempts=1, technical repair disabled", "job maxCalls capped at 2"]`）；`technicalPassed = true` |

#### 逐阶段报告（`stageReports`）
1. **Planning（Attempt 1）**：`status="planning_succeeded"`、`plannedOutputTokens=12288`、`inputTokens=4348`、`outputTokens=9500`、`reasoningTokens=56`、`billableOutputTokens=9556`、`totalTokens=13904`、`durationMs=63957`、`finishReason="STOP"`、`truncated=false`
2. **Implementing（Attempt 1，含 Gemini `inlineData` 样稿附件）**：`status="succeeded"`、`plannedOutputTokens=24576`、`inputTokens=21998`、`outputTokens=22243`、`reasoningTokens=153`、`billableOutputTokens=22396`、`totalTokens=44394`、`durationMs=136589`、`finishReason="STOP"`、`truncated=false`

### 1.2 样稿真实复用与 Gemini 原生多模态附件核验

| 核验项 | 实际记录值 |
| --- | --- |
| 复用原样稿 Asset ID | `ast_f5b2b56d-3698-4559-bc2b-fa368884227f`（`usageClass="reference_only"`、`originKind="ai_generated"`、`authorizedForProduction=false`） |
| 原图尺寸 / SHA-256 | `1672×941`（`1.78:1`，`aspectRatioMatched=true`）/ `e9cf4677e381a367cde114b5dfb2e0c82b625575c361e7aafbfbffc289ac7f82` |
| 派生附件规格 / SHA-256 | `1280×720` `image/jpeg`、`145,235 B`（`persistedInDb=false`）/ `48907447afee11e556332ec609a3b80cf87c88cbd2a92a70843d2735d2d4e636` |
| 复用与发送证据链 | `reusedExistingStyleframe=true`、`imageApiCalled=false`、`imageGenerated=false`、`reuseRefPinned=true`（DB 持久化引用 `aref_9db0c011-6406-4e87-bc97-8a2f02e1509a` -> `owner_id="qrun-4cce70e9-6bee-4995-b15f-3f3b7741a7a8"`）、`gatePassed=true`、`frozenInArtDirection=true`、`attachmentPrepared=true`、`sentToTextModel=true`、`providerResponded=true`、`attachedToTextModel=true`、`attachedProtocol="gemini.generate"`、`attachedImageCount=1`、`attachedBytes=145236`、`finalCandidateSource="implementing"` |
| `reference_only` 防偷渡核验 | **PASS**：`assetManifestAudit = {passed: true, authorizedCount: 0}`；`motion.html`（`34,776 B`）中不包含样稿 Asset ID、`data:image/` 或 `/api/v1/assets/` |

### 1.3 成片、Runtime、确定性 Seek 与 FFmpeg MP4 验收

| 核验项 | 实际记录值 |
| --- | --- |
| MotionSpec 2.0 与对象绑定 | `schemaVersion = "2.0"`、4 个场景（`s01`～`s04`）、`16 / 16` 声明对象唯一匹配 DOM（`effectiveBindingCoverage = 1.0`、`editableObjectCount = 16`） |
| 沙盒与安全隔离 | `sandbox="allow-scripts"`，StrictCSP 未放宽 |
| 关键帧与运动变化 | 6 个关键帧（`0.0s` / `1.6s` / `3.2s` / `4.8s` / `6.4s` / `7.9s`），全帧非黑屏/非纯白，帧间差异 `[10.38, 19.47, 23.84, 15.83, 5.82]`（`maxInterFrameDiff = 23.84`） |
| 确定性重复 Seek（`3.2s`） | **`repeatSeekDiffAt3_2s = 0.0`**（`kf_02_3.2s.png` 与 `kf_repeat_3.2s.png` 均为 `72,583 B` 像素级一致） |
| FFmpeg MP4 导出与 FFprobe | `960×540`、`24 fps`、`8.000 s`（`192` 帧）、`h264`、`267,595 B`、`decodeOk = true`、`valid = true`、`mp4_sha256 = cc088200e0ec0e3737c02a3ee23398293216f16ad297904f9e8d9143488974e6` |

### 1.4 第二次补证本地证据路径（供维护者人工审片，`.gitignore` 覆盖）
- 原始样稿：`data/motion-quality/q7-s03-reuse-smoke-s03-reuse-verify-02/S03/assets/0_ast_f5b2b56d-3698-4559-bc2b-fa368884227f_reference_only.png`
- 最终成片 MP4：`data/motion-quality/q7-s03-reuse-smoke-s03-reuse-verify-02/S03/export.mp4`
- 关键帧（6 帧 + `3.2s` 重复 seek 帧）：`data/motion-quality/q7-s03-reuse-smoke-s03-reuse-verify-02/S03/keyframes/`
- 运行清单、账本与完整性报告：`data/motion-quality/q7-s03-reuse-smoke-s03-reuse-verify-02/run-manifest.json`、`budget-ledger.json`、`render-integrity.json`

---

## 第二部分：第一次补证（`s03-reuse-verify-01`，保留历史 `FAIL` 记录与零付费整改档案）

- **执行日期**：2026-12-20
- **批次 ID**：`s03-reuse-verify-01`
- **实测执行基线 HEAD**：`abb9e0c6eee97e7162ac23f172377aef53830508`（CI Run `50591483516` 五项全绿）
- **该轮实验结论**：**`FAIL`**（上游 `gemini.generate` `:streamGenerateContent?alt=sse` 接口在 Planning 阶段两次均在约 `5.0s` 时返回 `EOF`，导致 HTTP `502`、`planning_failed`，未到达 Implementing 多模态附件发送阶段）
- **重试口径修正说明**：**该轮未重新执行整个 S03 批次，也未切换模型或重新生图；但 Orchestrator 内部发生一次 Planning 自动重试，两次调用均返回 `EOF`**（总文本调用 `2/2`，未满足阶段级禁止自动重试约束，现已通过 **P0-16** 零付费整改关闭并在第二次补证中通过验证）。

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
- **时间窗口对照**：
  - **UTC**：`2026-12-20T10:32:40Z` ～ `2026-12-20T10:32:55Z`
  - **北京时间 (`UTC+08:00`，与后台时区一致)**：**`2026-12-20 18:32:40` ～ `2026-12-20 18:32:55`**
  - **本机系统时区 (`PST / UTC-08:00`)**：`2026-12-20 02:32:40` ～ `2026-12-20 02:32:55`
- **端点与模型**：`POST /v1beta/models/gemini-4-neon:streamGenerateContent?alt=sse`（`x-goog-api-key: <redacted>`；注：`gemini.GenerateAdapter` 当前不发送自定义 `X-Request-ID` 请求头）
- **失败请求 1**：`2026-12-20T10:32:42Z` → `10:32:47Z`（北京时间 `18:32:42` → `18:32:47`，`durationMs=5019`，Planning Attempt 1，纯文本约 `2,587` est. input tokens，`maxOutputTokens=12288`，`thinkingLevel="MEDIUM"`，响应头前 `EOF`）
- **失败请求 2**：`2026-12-20T10:32:47Z` → `10:32:52Z`（北京时间 `18:32:47` → `18:32:52`，`durationMs=5011`，Planning Attempt 2，同上载荷，响应头前 `EOF`）

### C.3 维护者后台无调用记录专项取证（6 项零付费核查 + 四态矩阵）

维护者已核查 `api-zeno` 后台调用日志：最新成功记录停留在 **`2026-12-19 17:42:14`**，未见 `2026-12-20` 两次 S03 Gemini 请求记录。经零付费本地取证，逐项核实如下：

1. **Base URL 与通道配置核验（一致，未漂移）**：
   - `data/canvloom.db` 中 `prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d`（`name="api-zeno"`，`updated_at="2026-12-14T10:35:09Z"`）下的 `chan_17e16c63-2729-4742-bbf6-e0ffc77a6962`（`gemini.generate`）配置为：`base_url_override=""`、`base_url_mode="root"`、`has_credential_override=false`、`headers_json="{}"`、`timeout_ms=360000`、`updated_at="2026-12-14T10:35:09Z"`。
   - **交叉印证（已按维护者后台日志修正模型与时间戳对应关系）**：该 `prov_0bbca7e1` 的 Base URL 与凭据，与 Q6 `B02-01`（`2026-12-18T06:54:17Z`，同一 `chan_17e16c63` 成功产出完整 MP4）以及首轮 Q7 S03（`gpt-image-2` 起始于 `2026-12-19T09:41:43Z` = 北京时间 `17:41:43`，对应后台 `17:41:40`；`gemini-4-neon` Planning 起始于 `2026-12-19T09:42:16Z` = 北京时间 `17:42:16`，对应后台最新成功记录 `17:42:14`）**完全一致**，且自 `2026-12-14` 后未修改过。本地虽存在另一条较早的 `prov_84a6b2df`（`2026-12-13`），但 Q6 与 Q7 均未使用。
2. **两次请求是否真正抵达 `api-zeno` 网关（未证实）**：
   - 两次尝试均在 Go `http.Client.Do` 等待 HTTP 状态行/响应头阶段于 `~5.0s` 收到 `EOF`，且 `api-zeno` 应用后台无记录；**当前不能证实请求已抵达 `api-zeno` 应用层**，亦不足以归责供应商。
3. **SSRF 防护 / Safe HTTP Client / `DialContext` / `Transport` 影响核验（无影响）**：
   - `internal/api/handlers.go:92` 仍为 `gemini.NewGenerateAdapter(nil)`（使用 Go 标准 `&http.Client{}` 与 `http.DefaultTransport`），**未经过** `protocol.NewSafeHTTPClient`、`NewSafeAssetHTTPClient` 或 `safenet.go` 的 `DialContext`。
   - `git diff 7560980f..HEAD -- internal/protocol/adapters/gemini/ internal/protocol/url.go` 为 **`0` 行变更**。
4. **Q6 vs Q7 网络调用链与 5 秒超时排查（无 5 秒限制）**：
   - 全量检索 `internal/**/*.go` 确认：**代码库中无任何 `5s`/`5000ms` 连接、TLS、首响应头或请求超时**；`chan_17e16c63` `timeout_ms=360000`、`motion.go` 下限 `180000ms`，Go `http.DefaultTransport` 默认 `DialTimeout=30s`、`TLSHandshakeTimeout=10s`、`IdleConnTimeout=90s`、`ResponseHeaderTimeout=0`。
5. **本地系统代理与进程环境变量核验（关键本地网络线索）**：
   - Windows **WinINET 注册表**（`HKCU:\Software\Microsoft\Windows\CurrentVersion\Internet Settings`）：**`ProxyEnable = 1`**、**`ProxyServer = 127.0.0.1:7900`**。
   - Windows **WinHTTP**：`Direct access (no proxy server)`。
   - **进程环境变量**：仅存在 `GOPROXY=https://goproxy.cn,direct`；**`HTTP_PROXY`、`HTTPS_PROXY`、`ALL_PROXY`、`NO_PROXY` 均未设置**。
   - `scripts/run_q7_live_smoke.py` 启动 `canvloom-server.exe` 时继承 `os.environ`（仅剔除 `CANVLOOM_*`），而 Go `http.DefaultTransport` 仅通过 `http.ProxyFromEnvironment` 读取环境变量，**不会读取 Windows WinINET 注册表代理 `127.0.0.1:7900`**。
   - **结论**：本机同时存在 `Mihomo` (`Meta Tunnel`, `198.18.0.2`, `RouteMetric=0`) 透明 TUN 接管，且本地代理在 Q6 与 Q7 首轮成功测试期间同样长期开启；后续零付费 Go 标准 `http.Client` 根路径实测（`GET /`，0 推理）以 `694 ms` 正常完成 DNS (`15 ms`) + TCP (`0 ms`) + TLS 1.3 (`454 ms`) + `HTTP/2.0 404`。因此**不将本地代理或未设置 `HTTP_PROXY` 认定为历史 EOF 根因**，历史 `s03-reuse-verify-01` 约 5 秒 `EOF` 根因如实保持 `unconfirmed`。
6. **后台日志时区、筛选条件与未完成请求落库核验**：
   - 由 `2026-12-19T09:42:16Z` ↔ `2026-12-19 17:42:14` 可确认 `api-zeno` 后台使用 **`UTC+08:00`（北京时间）**，故本次两次尝试对应后台查询窗口应为 **`2026-12-20 18:32:40` ～ `18:32:55` (UTC+8)**（而非 `10:32` 或 `02:32`）。
   - 同时需注意：首轮 S03 在 `2026-12-19 17:43:25 (UTC+8)` 的 `openai.chat` 401 失败同样未体现为“最新成功记录”；若后台默认筛选成功记录，或网关对未返回 HTTP 状态头的提前 `EOF` 连接不生成应用调用日志，也会表现为后台无记录（需结合失败日志与边缘/Nginx/CDN 访问日志才能彻底区分）。

#### 四态严格区分矩阵（禁止混同）

| 状态维度 | 当前核实结果 | 客观证据 |
| --- | --- | --- |
| **1. 本地调用尝试** | **已确认 2 次**（Planning Attempt 1 & 2） | `server.log`、`usage_records` (`usg_27214d82`, `10,123 ms`)、`stageReports`（`5,019 ms` + `5,011 ms`）；Implementing `0` 次、图像 `0` 次 |
| **2. 供应商实际收到请求** | **未确认 / 应用后台无记录** | 维护者核查 `api-zeno` 后台无 `2026-12-20` 对应记录（最新成功记录为 `2026-12-19 17:42:14 UTC+8`）；边缘/失败日志未核查 |
| **3. 模型实际推理** | **无推理证据** | 未收到 HTTP 状态行、SSE 块或 `finishReason`，本地记录 `0` token，后台无调用记录 |
| **4. 实际费用** | **`unknown`（后台未见对应成功扣费记录）** | 本地账本保持 `actualCostUsd = null` / `costStatus = "unknown"`（绝不伪造 `0`），同时如实记录供应商后台未见对应成功记录 |

- **最小探测建议（未执行，等待维护者确认与单独授权）**：建议先由维护者确认本机是否应经由 `127.0.0.1:7900` 代理出网（或核查 `2026-12-20 18:32:40~18:32:55 UTC+8` 的边缘/失败日志）；待确认网络链路并获单独授权后，再在已启用 **P0-16 `disableRetries=true`** 的条件下执行单次 `--s03-reuse-only --max-text-calls 2`（遇错最多仅消耗 **1 次** Planning 尝试，图像调用固定 **`0` 次**）。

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
