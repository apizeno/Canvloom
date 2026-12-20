# Canvloom Motion Agent 2.5 · Q7-A S03 最小真实能力补证执行报告

- **执行日期**：2026-12-20
- **批次 ID**：`s03-reuse-verify-01`
- **研发分支 / Draft PR**：`antigravity/motion-q7-multimodal-assets` / PR #50（保持 `DRAFT`）
- **执行基线 HEAD**：`abb9e0c6eee97e7162ac23f172377aef53830508`（CI Run `50591483516` 五项全绿）
- **最终结论**：**`FAIL`**（上游 `gemini.generate` `:streamGenerateContent?alt=sse` 接口在 Planning 阶段两次均在约 `5.0s` 时返回 `EOF`，导致 HTTP `502`、`planning_failed`，未到达 Implementing 多模态附件发送阶段；严格遵守授权纪律，**未重试、未切换模型/协议、未重新生图**）
- **人工质量评价**：`humanQualityImproved = "not_evaluated"`（本轮无成片输出）
- **版本与保护基线**：`VERSION=0.5.0`、`motion-m8-quality-baseline` = `95592a3403943779755f6af807ec2935e3f146df`、`Static Compatibility`（Q3～Q7 实验开关默认关闭）、8 个 M8 示例与首轮冻结证据零修改。

---

## A. 调用与预算核验（逐阶段底层证据）

| 核验项 | 实际记录值 |
| --- | --- |
| 执行范围 | 仅 `S03`（`B03` 原始提示词：`把品牌故事画成极简几何叙事动画，用色块变形与大字标题讲清理念`） |
| 请求模型 / 供应商返回模型 | `gemini-4-neon` / `null`（上游 EOF 未返回响应体） |
| 实际路由（`resolved*`） | `resolvedProviderId = "prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d"`、`resolvedChannelId = "chan_17e16c63-2729-4742-bbf6-e0ffc77a6962"`、`resolvedProtocolType = "gemini.generate"`（与预期 100% 一致，零路由漂移） |
| 文本调用次数 | **`2 / 2`**（Planning Attempt 1 失败 `5,019 ms` + Planning Attempt 2 失败 `5,011 ms`；Implementing **`0` 次**） |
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

| 检查项 | 状态 | 说明与证据 |
| --- | --- | --- |
| 严格复用门禁 (`strictStyleframeReuse=true`) | **PASS（前置准入通过）** | 未返回 HTTP `422`；说明 `ast_f5b2b56d-3698-4559-bc2b-fa368884227f` 通过存在性、治理（`verified reference_only`）、磁盘 SHA-256（`e9cf4677e381a367cde114b5dfb2e0c82b625575c361e7aafbfbffc289ac7f82`）、像素解码、`PrepareStyleframeAttachment`（派生 `1280×720` `image/jpeg`、`145,235 B`、SHA-256 `48907447afee11e556332ec609a3b80cf87c88cbd2a92a70843d2735d2d4e636`）及临时引用建立 |
| 失败后临时引用自动清理 | **PASS** | 运行后核查 `data/canvloom.db` 中 `asset_refs`（`asset_id='ast_f5b2b56d-3698-4559-bc2b-fa368884227f'`）= `[]`（`0` 条残留引用） |
| `ImageAPICalled` / `ImageGenerated` | **PASS（均为 `false`）** | `imageCalls=0`，`imageLedger=[]` |
| `SentToTextModel` / `ProviderResponded` / `AttachedToTextModel` | **FAIL（未到达 Implementing）** | 因 Planning 阶段两次均在上游 `gemini.generate` 通道 5.0 秒断连 `EOF`，未能进入 Implementing 阶段，真实 Gemini `inlineData` 附件**未能发出**；同时观察到当前 `orchestrator.Run` 在 Planning 提前失败时未将前置 `q7Report` 挂载回失败态 `runReport`（`runReport.q7Report=null`，记录为可观测性小缺口） |

---

## C. 成片真实性与本地证据路径

- **成片状态**：**无成片产出**（Planning 阶段失败，未生成 `MotionSpec`、`motion.html`、关键帧及 `export.mp4`）。
- **本地完整原始证据目录**（位于 `.gitignore` 覆盖的 `data/`，零覆盖首轮目录）：
  - 运行清单：`data/motion-quality/q7-s03-reuse-smoke-s03-reuse-verify-01/run-manifest.json`
  - 预算账本：`data/motion-quality/q7-s03-reuse-smoke-s03-reuse-verify-01/budget-ledger.json`
  - S03 脱敏请求与原始响应：`data/motion-quality/q7-s03-reuse-smoke-s03-reuse-verify-01/S03/request.json`、`response.json`
  - 服务日志：`data/motion-quality/q7-s03-reuse-smoke-s03-reuse-verify-01/server.log`
  - 复用的原始 `reference_only` 样稿：`data/motion-quality/q7-live-smoke-20261219/S03/assets/0_ast_f5b2b56d-3698-4559-bc2b-fa368884227f_reference_only.png`

---

## D. 主要失败原因分析与尚未验证事项

1. **主要失败原因**：上游供应商的 `gemini.generate` 原生端点（`:streamGenerateContent?alt=sse`）在两次请求中均于约 `5.0s` 时主动关闭连接返回 `EOF`（属于上游代理通道可用性或协议网关超时/不支持流式 Gemini SSE 端点问题，而非本地路由漂移、非样稿门禁失败、非图片体积问题——Planning 阶段请求体为纯文本，尚未携带图片附件）。
2. **尚未验证事项**：
   - 真实远程 `gemini.generate` 多模态 `inlineData` 样稿传递与 S03 成片还原仍**未验证通过**（需维护者先核查该供应商的 `gemini.generate` 通道可用性或确认可用的视觉文本通道）。
   - S01 vs S02 人工盲评质量结论仍为 `humanQualityImproved = "not_evaluated"`。
   - M5～M7、Q8、M9 均未开始。
