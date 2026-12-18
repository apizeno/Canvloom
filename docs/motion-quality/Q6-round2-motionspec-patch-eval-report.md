# Canvloom Q6 · 第二轮 MotionSpec 2.0 + Local Patch 真实评测报告（BLOCKED / 截断失败归档）

> **结论状态**：`FAIL / BLOCKED`（两样本 `B01-01`、`B02-01` 均在 6/6 调用硬上限内因 `finish_reason=MAX_TOKENS` 发生严重截断，未产出可渲染完整成片；按纪律在 6/6 硬上限处立即停止，未自动补跑、未切换模型、未产生额外付费调用）。

---

## 1. 评测基线与前置核验

- **固定代码基线**：`b18326e98105db4e48920c3de5157dcc1a956a4e`（Draft PR #49）
- **前置五项 CI（Run `#50234327108`）**：5/5 全部通过
  - `backend`：https://github.com/apizeno/Canvloom/actions/runs/50234327108/job/154931561486
  - `frontend`：https://github.com/apizeno/Canvloom/actions/runs/50234327108/job/154931561391
  - `browser-e2e`：https://github.com/apizeno/Canvloom/actions/runs/50234327108/job/154931561399
  - `motion-q0`：https://github.com/apizeno/Canvloom/actions/runs/50234327108/job/154931561386
  - `engineering-docs`：https://github.com/apizeno/Canvloom/actions/runs/50234327108/job/154931561055
- **B02-OFF 哈希核对结论**：原始冻结 `B02-OFF/index.html` 原始字节（35,955 bytes，含 949 处 Windows CRLF）SHA-256 为 `fc682811429666664a193caa230537acdabf56c546d9ce52c8f58296acb73c47`，LF 规范化 SHA-256 为 `cf4e132996eb614bea223a0640e7c90f2fda190b41edfafa0f2edb96a12293fb`；前后报告差异完全源于 Windows CRLF 与 LF 读取口径不同，原始文件与 `1.000/5` 人工评分零改动。
- **修复后 B02-OFF MP4 核验**：`data/motion-quality/q6-b02-off-runtime-fix-verification/video-after-runtime-fix.mp4` 实测 `h264`, `960x540`, `24/1 fps`, `192 frames`, `8.000000s`，4 场景与转场全部有效，独立归档未冒充模型样本。

---

## 2. 固定实验配置与实际消耗

| 项目 | 固定配置 / 实测值 |
|---|---|
| 样本 | `B01-01`、`B02-01`（使用 `docs/benchmarks/motion_q0.json` 原始冻结提示词） |
| 模型 / 协议 | `gemini-4-neon` / `gemini.generate`（返回模型身份 100% 匹配，零切换） |
| 模式 / 规格 | `standard` / `16:9` / `8s` / `zh` |
| 生效开关 | `NarrativeDirector=ON`、`MotionSpecV2=ON`、`LocalPatchEdit=ON`；`Q3/Q4/Q5/QualityLoop/QL2=ALL OFF` |
| 累计模型调用 | **6 次**（`B01-01`: 3 次，`B02-01`: 3 次；达到 6 次硬上限后立即停止） |
| 累计 Token | 输入 `15,765` + 可见输出 `27,227` + 隐式思考（reasoning）约 `28,069` = **总计 `71,061` tokens** |
| 供应商实际费用 | `unknown`（本地未配置供应商单价，`billingObservable=false`） |

---

## 3. 逐样本实测结果（全部原始数据保存在本地 gitignored 归档）

归档路径：`data/motion-quality/q6-round2-motionspec-patch-eval/`

### 3.1 `B01-01`（3D 分层爆炸 · 智能硬件内部光学镜头、核心芯片与电池架构原理）
- **HTTP 状态**：`502`（耗时 `262,046 ms`）
- **失败原因**：`motion HTML truncated (finish_reason=MAX_TOKENS) and failed technical verification`（`score=40`, `technicalPassed=false`）
- **逐阶段 Token 与截断证据**：
  1. `planning` attempt 1：`plannedOutputTokens=6144`，`input=3043`，`output=1141`，`total=9187`（**思考消耗约 5,003 tokens**）→ `finishReason=MAX_TOKENS`（截断）
  2. `planning` attempt 2：`plannedOutputTokens=6144`，`input=3267`，`output=5022`，`total=9411`（**思考消耗约 1,122 tokens**）→ `finishReason=MAX_TOKENS`（截断，`planning_degraded`）
  3. `implementing` attempt 1：`plannedOutputTokens=20480`，`input=1646`，`output=11316`，`total=22126`（**思考消耗约 9,164 tokens**）→ `finishReason=MAX_TOKENS`（HTML 中途截断，技术门禁失败）
- **对象绑定 / 局部编辑 / MP4**：`N/A`（未生成可渲染完整 HTML，未伪造任何绑定或编辑结果）。

### 3.2 `B02-01`（极简纸墨知识科普开场）
- **HTTP 状态**：`502`（耗时 `190,385 ms`）
- **失败原因**：`motion HTML truncated (finish_reason=MAX_TOKENS) and failed technical verification`（`score=40`, `technicalPassed=false`）
- **逐阶段 Token 与截断证据**：
  1. `planning` attempt 1：`plannedOutputTokens=4096`，`input=3040`，**`output=0`**，`total=7136`（**全部 4,096 输出预算被 Gemini 内部思考耗尽**）→ `finishReason=MAX_TOKENS`
  2. `planning` attempt 2：`plannedOutputTokens=4096`，`input=3144`，`output=2974`，`total=7240`（**思考消耗约 1,122 tokens**）→ `finishReason=MAX_TOKENS`（截断，`planning_degraded`）
  3. `implementing` attempt 1：`plannedOutputTokens=14336`，`input=1625`，`output=6774`，`total=15961`（**思考消耗约 7,562 tokens**）→ `finishReason=MAX_TOKENS`（HTML 中途截断，技术门禁失败）
- **对象绑定 / 局部编辑 / MP4**：`N/A`（未生成可渲染完整 HTML，未伪造任何绑定或编辑结果）。

---

## 4. 根因分析（真实评测暴露的关键工程问题）

对比第一轮（`NarrativeDirector=ON, MotionSpecV2=OFF` 同模型 `gemini-4-neon` 一次通过 `finishReason=STOP`）与本轮（`MotionSpecV2=ON, LocalPatchEdit=ON` 6/6 次调用全部 `MAX_TOKENS`），暴露出两个明确的真实根因：

1. **Gemini 推理模型的 `maxOutputTokens` 共享思考配额（核心根因）**：
   - 在 `gemini.generate` 协议中，`generationConfig.maxOutputTokens` 同时包含 `thoughtsTokenCount`（隐式思考）与 `candidatesTokenCount`（可见输出）。
   - `B02-01` Planning Attempt 1 出现 `plannedOutputTokens=4096, outputTokens=0, totalTokens=7136`，证明模型将全部 4,096 token 预算都用于内部思考，导致 0 字节 JSON 输出；Implementing 阶段同样被思考消耗掉 `7,562 ~ 9,164` tokens，直接挤占 HTML 输出空间导致截断。
2. **`MotionSpec 2.0 + Narrative Director` 叠加进一步放大了规划与实现输出体积**：
   - 在 `BudgetPlanner` 未对 `MotionSpecV2=ON` + `supportsReasoning=true` 模型提升 `maxOutputTokens`（或为 Gemini 设置合理 `thinkingConfig.thinkingBudget` 上限）之前，`planning (4096/6144)` 与 `implementing (14336/20480)` 均不足以同时容纳 Gemini 思考链与 `MotionSpec 2.0` 完整 JSON / 对象标注 HTML。

---

## 5. 后续建议（待独立技术顾问复审与维护者决策）

1. **不扩大 Q6 范围**，仅针对上述实测根因做最小预算与协议修正：
   - 在 `BudgetPlanner` 中，当 `MotionSpecV2=ON` 且模型 `SupportsReasoning=true`（如 `gemini-4-neon`）时，提高 `planning.maxOutputTokens`（如 `10240 ~ 12288`）与 `implementing.maxOutputTokens`（如 `24576 ~ 32768`，受限于模型 `MaxOutputTokens=32768`），并精简 `MotionSpec 2.0` 提示词对冗余字段的要求；
   - 或在 `gemini.generate` 适配层支持可选 `thinkingBudget` 上限控制，防止思考链吞噬全部可见输出配额。
2. 上述最小修复经离线单测与五项 CI 验证通过后，再由维护者决定是否授权重跑第二轮两样本（`B01-01`、`B02-01`）真实评测。

本轮已立即停止所有付费调用，保持 `VERSION=0.5.0`、Q3～Q6 实验开关默认关闭、历史冻结证据与 M8 基线零改动、Draft PR #49 未合并。
