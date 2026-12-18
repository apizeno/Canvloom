# Canvloom Q6 · 推理预算与协议适配阻塞专项修复报告

> **执行性质**：零付费专项工程修复（0 次付费模型调用）；第二轮真实评测历史结果维持 `FAIL / BLOCKED` 零修改。

---

## 1. 修复前后核心源码差异

| 文件路径 | 修复前问题 | 修复后实现 |
|---|---|---|
| `internal/protocol/types.go` | `ChatRequest` 缺少供应商无关的思考控制契约；`Usage` 未区分可见输出 Token 与计费输出 Token | 新增可选 `ReasoningConfig`（`mode: "level" \| "budget" \| ""`、`level`、`budget`）；`Usage` 新增 `ReasoningTokensObserved`、`BillableOutputTokens` 与 `EffectiveBillableOutputTokens()` |
| `internal/protocol/adapters/gemini/generate.go` | 未映射 `generationConfig.thinkingConfig`；未解析 `usageMetadata.thoughtsTokenCount` | 按 `req.Reasoning.Mode` 互斥映射 `thinkingLevel` 或 `thinkingBudget`（绝不同时发送，不支持时省略）；解析 `thoughtsTokenCount` 至 `ReasoningTokens`，并将 `BillableOutputTokens = CompletionTokens + ReasoningTokens` |
| `internal/motion/agent/capabilities.go` | 仅记录 `SupportsReasoning`，未区分 `level` / `budget` 与共享输出上限语义 | 新增 `ReasoningControlMode`（Gemini 3/4 -> `level`，Gemini 2.5 -> `budget`，非推理模型为空）与 `SharedReasoningOutputCap`（支持显式覆盖，不硬编码特定供应商） |
| `internal/motion/agent/budget.go` | `BudgetPlanner` 对 Q6 开关无感知（Planning 仅 4096/6144）；`EstimateCostForPricing` 漏计 Gemini 思考 Token | Q6 开启时按模型能力与共享上限提升 Planning/Implementing 预算并映射合理思考控制（Q3～Q6 全关零回归）；费用核算改用 `EffectiveBillableOutputTokens()`（Gemini 计入思考、OpenAI 防重复计费、无单价保持 `nil/unknown`） |
| `internal/motion/agent/orchestrator.go` | `MAX_TOKENS` 截断后用相同预算无收益重试；严格 V2 规划失败后仍继续执行 Implementing 浪费预算 | 明确区分 `truncated_zero_visible_output` / `truncated_planning_json` / `truncated_html`；无预算或思考调整余地时立即停止禁止无收益重试；`StrictMotionSpecV2=true` 在 V2 规划失败时直接停止并标记 `planning_v2_failed`；普通用户降级时诚实将 `ActiveInRun["motionSpecV2"]=false` |
| `internal/motion/agent/narrative_director.go` | MotionSpec 2.0 提示词存在 `semanticBindings` 重复描述且允许每场景声明多达 12 个（总计 48 个）对象 | 精简冗余说明，推荐每场景仅注册 3～6 个关键可编辑对象（总计 ≤16），保留全部对象级编辑生产契约 |
| `internal/api/motion.go` | 未透传 `strictMotionSpecV2` 选项 | 透传可选 `strictMotionSpecV2` 字段至 `GenerateInput`（默认 `false`） |

---

## 2. 脱敏实际出站 HTTP JSON 与 Mock 响应证据

由 `internal/protocol/adapters/gemini/generate_test.go`（`TestGeminiStreamChatReasoningConfigMappingAndThoughtsTokenCount`）实测验证：

1. **Level 模式模型（如 Gemini 3/4 家族）实际出站 JSON**：
   ```json
   {
     "generationConfig": {
       "maxOutputTokens": 12288,
       "thinkingConfig": { "thinkingLevel": "MEDIUM" }
     }
   }
   ```
   （已断言出站 JSON **不含** `thinkingBudget`，即使请求结构同时携带也会被忽略。）
2. **Budget 模式模型（如 Gemini 2.5 家族）实际出站 JSON**：
   ```json
   {
     "generationConfig": {
       "maxOutputTokens": 24576,
       "thinkingConfig": { "thinkingBudget": 4096 }
     }
   }
   ```
   （已断言出站 JSON **不含** `thinkingLevel`。）
3. **不支持思考控制的模型（如 `gemini-2.0-flash`、`gpt-4o`）实际出站 JSON**：
   - `generationConfig` 中**完全省略** `thinkingConfig` 字段。
4. **复现第二轮 `B02-01` Planning Attempt 1 零可见输出响应**：
   - Mock SSE：`{"candidates":[{"content":{"parts":[]},"finishReason":"MAX_TOKENS"}],"usageMetadata":{"promptTokenCount":3040,"candidatesTokenCount":0,"thoughtsTokenCount":4096,"totalTokenCount":7136}}`
   - 解析结果：`PromptTokens=3040`、`CompletionTokens=0`、`ReasoningTokens=4096`、`ReasoningTokensObserved=true`、`BillableOutputTokens=4096`、`TotalTokens=7136`。

---

## 3. 各阶段旧预算、新预算与思考控制矩阵（`standard` 模式）

| 场景 / 模型家族 | Planning 旧 → 新 | Implementing 旧 → 新 | 思考控制映射 | 调整理由 |
|---|---|---|---|---|
| **Q3～Q6 全关（任何模型）** | `4096` → **`4096`（不变）** | `14336` → **`14336`（不变）** | `nil`（省略） | 严格保持历史 M8/Q1/Q2 默认路径零回归 |
| **Q6 V2 ON · Gemini 3/4（medium）** | `4096` → **`12288`** | `14336` → **`24576`** | `thinkingLevel: "MEDIUM"` | 共享 `maxOutputTokens` 下为思考预留空间，避免 JSON/HTML 截断且保留合理推理质量 |
| **Q6 V2 ON · Gemini 3/4（high）** | `6144` → **`12288`** | `20480` → **`32768`** | `thinkingLevel: "MEDIUM"` | 复杂 3D 分层爆炸作品同时容纳推理与完整对象标注 HTML，严守模型 `32768` 上限 |
| **Q6 V2 ON · Gemini 2.5（medium）** | `4096` → **`12288`** | `14336` → **`24576`** | `thinkingBudget: 4096 / 6144` | 仅映射 `thinkingBudget`，绝不同时发送 `thinkingLevel` |
| **Q6 V2 ON · `gpt-4o`（非推理）** | `4096` → **`6144`** | `14336` → **`16384`（模型上限）** | `nil`（省略） | 不发送思考参数，严格服从 `modelCap=16384` |

所有阶段预算均严格服从 `caps.MaxOutputTokens`、`MaxTotalTokens`、`MaxCalls` 与 `MaxCostUSD` 约束，不可绕过。

---

## 4. Token 使用量、费用核算与截断停止测试结果

由 `internal/motion/agent/q6_reasoning_budget_test.go` 全部验证通过：

- **Gemini 零可见输出思考计费**：`B02-01` Attempt 1（`input=3040, visible=0, thinking=4096, billableOut=4096`）在 `$2/$12 per 1M` 示例单价下准确计费 `$0.055232`（不再漏算为 `$0`）。
- **OpenAI 防重复计费**：`input=3040, completion=4096 (含 1200 reasoning), billableOut=0` 仅按 `4096` 计费，零重复计算。
- **未知单价保守处理**：缺少输入或输出单价时 `EstimateCostForPricing` 返回 `nil`（`unknown`），不伪造为零。
- **第二轮 6 次真实失败脱敏轨迹汇总**：`UsedInputTokens=15765`、`UsedOutputTokens=27227`、`UsedReasoningTokens=28069`、`UsedBillableOutputTokens=55296`、`UsedTotalTokens=71061`，精确核对通过。
- **截断停止与严格 V2 门禁**：无预算/思考调整余地时 1 次 `MAX_TOKENS` 即停止（禁止无收益重试）；`StrictMotionSpecV2=true` 在 V2 规划失败时直接停止，不进入 Implementing；普通用户保留降级路径并诚实标记 `ActiveInRun["motionSpecV2"]=false`。

---

## 5. 本地与 GitHub Actions CI 验证

- `go vet ./...`：**PASS**
- `go test ./...`（含 `gemini`、`agent`、`critic`、`api` 全部新增回归）：**PASS**
- `cd frontend && pnpm typecheck && pnpm build`：**PASS**
- `python scripts/test_motion_q0.py` & `python scripts/check_version_consistency.py`：**PASS**（`VERSION=0.5.0`）
- 五项 GitHub Actions CI：待本次提交推送后在 PR #49 正文及交付回复中附完整 Run 链接。

---

## 6. 下一轮单样本 `B02-01` 冒烟验证方案（待授权）

经独立技术顾问复审且维护者确认供应商单价及供应商侧硬预算上限后，建议仅执行单样本冒烟验证：

- **样本**：仅 `B02-01`（冻结科普提示词）
- **模型 / 协议**：`gemini-4-neon` / `gemini.generate`（Standard / 16:9 / 8s）
- **开关**：`NarrativeDirector=ON`、`MotionSpecV2=ON`、`LocalPatchEdit=ON`、`StrictMotionSpecV2=true`；Q3/Q4/Q5/QualityLoop 全关
- **调用预算**：预计 **2 次**（Planning + Implementing），硬上限 **3 次**（禁止自动补跑、禁止切换模型）
- **验证目标**：确认新预算（`12288 / 24576`）与 `thinkingLevel=MEDIUM` 能以 `finishReason=STOP` 产出完整合法 MotionSpec 2.0 + 可编辑对象标注 HTML + 24fps MP4，再执行零付费局部编辑验收。
