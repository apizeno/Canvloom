# Canvloom Motion Agent 2.5 · Q1 阶段验收报告

- **阶段**：Q1（动态预算、任务复杂度分析与可靠规划）
- **状态**：**PASS（Q1-01～Q1-11 全部实现、单测与对照实验完成；盲评验证小幅正向收益且精准证明需进入 Q2 自动视觉审片）**
- **基线提交**：`c95877c`（PR #40 合并后的 `main`；不可变 M8 标签 `motion-m8-quality-baseline` 仍指向 `95592a3403943779755f6af807ec2935e3f146df`）
- **本轮分支**：`antigravity/motion-q1-budget-planner`
- **Q0 冻结对照索引**：[Q0-live-baseline-index.json](Q0-live-baseline-index.json)（124/124 SHA-256 完整保留未改动）

---

## 1. 已完成任务与实际源码改动

| 路线图任务 | 源码位置 | 核心交付 |
| --- | --- | --- |
| Q1-01 任务复杂度分析 | `internal/motion/agent/analysis.go` | 零额外模型调用的确定性 `AnalyzeTask()`，按用途、时长、对象密度、视觉难度输出 `low`/`medium`/`high` 与 0～100 复杂度评分及预估场景数。 |
| Q1-02 模型能力探测 | `internal/motion/agent/capabilities.go` | `ResolveModelCapabilities()` 保守推断模型上下文、最大输出、视觉与推理能力，支持显式覆盖；未知能力保守处理。 |
| Q1-03 协议截断识别 | `internal/protocol/types.go`、`internal/protocol/adapters/openai/responses.go` | 统一 `IsTruncatedFinishReason()` 覆盖 OpenAI/Anthropic/Gemini 截断状态；修复 OpenAI Responses 适配器忽略 `response.incomplete` 的漏判缺陷并提取 `reasoning_tokens`；截断且未通过技术硬门槛的 HTML 明确报错，绝不误报成功。 |
| Q1-04 / Q1-05 / Q1-07 动态 BudgetPlanner | `internal/motion/agent/budget.go` | 按 `(Mode, Complexity, Duration)` 动态分配 Planning/Implementing/Repair 额度并与模型能力、可选任务总预算取交集；`BudgetTracker` 提供并发安全原子 `Reserve()` 与 `Reconcile()`（未知用量保持未知）；能力不足时显式标记 `CapabilityConstrained` 与 `ConstraintNotes`；保留 `DisableDynamicBudget` / `CANVLOOM_MOTION_LEGACY_BUDGET=1` 回退开关。 |
| Q1-06 取消短 HTML 导向 | `internal/motion/agent/orchestrator.go` | 移除 `standard`/`pro` 实现与技术恢复提示词中的 `3,500-7,000` / `3,500-6,500` 字符压缩引导，改为优先保障视觉细节、安全边距、高对比度与完整可执行（仅 `fast` 或回退模式保持紧凑提示）。 |
| Q1-08 加强 MotionSpec 校验 | `internal/motion/spec/spec.go` | 新增 `ValidateDetailed()`（必填字段、时长覆盖率、引擎、原语引用）与低成本确定性清理 `SanitizeReferences()`。 |
| Q1-09 / Q1-10 / Q1-11 规划重试与 RunReport | `internal/motion/agent/orchestrator.go`、`internal/api/motion.go`、`scripts/motion_q0_benchmark.py` | 规划 JSON 解析失败/校验失败/截断时带具体错误诊断有限重试；明确区分 `planning_succeeded`/`planning_repaired`/`planning_degraded`/`planning_failed`/`skipped_fast`；新增脱敏 `RunReport` 记录计划预算、每阶段实际 Token/耗时/截断/降级原因与 `providerReturnedModel`；根据本次实测将高复杂度与 Pro 单次调用超时下限从 180s 提升至 300s。 |

---

## 2. 单测、构建与回归结果

- `go test -v ./internal/motion/agent ./internal/motion/spec ./internal/protocol/adapters/openai`：**PASS**（含 `q1_budget_test.go` 7 项动态预算/能力钳制/规划重试/截断拦截/取消/16 并发原子竞争测试及 `responses_test.go` `response.incomplete` `httptest` 测试）
- `go test ./...` / `go vet ./...` / `go build ./cmd/server`：**PASS（exit 0）**（Windows 本地无 CGO，`-race` 由 GitHub Ubuntu CI 验证）
- `cd frontend && pnpm typecheck && pnpm build`：**PASS（exit 0）**
- `python scripts/test_motion_q0.py` & `python scripts/test_engineering_readiness.py`：**PASS（exit 0）**

---

## 3. 真实模型对照实验（Q0 vs Q1）

- **实验条件**：与 Q0 严格一致（`gpt-6.2-sol` / `openai.responses`、Standard、中文、16:9、8 秒、无外部素材、相同 Q0-A 修复后渲染运行时）。
- **独立输出目录**：
  - Q1 正式九次对照：`data/motion-quality/q1-live-20261213-run2/`（7/9 成功成片；2 条失败如实保留：`B01-01` 本机 `TLS handshake timeout` 0 Token、`B01-02` 实现阶段触发旧 180s 超时下限——已在本次提交中将高复杂度超时下限放宽至 300s）。
  - 早期网络中断记录保留于 `data/motion-quality/q1-live-20261213/`（含首次验证 `B01-01` 的 `planning_repaired` 实证），未删除。
- **混合匿名盲评包**：`data/motion-quality/q1-vs-q0-blind-review-20261213/`（9 条 Q0 冻结样本 + 9 条 Q1 样本共 18 条随机打乱，维护者已完成 `reviewer/scores.csv` 并解盲汇总至 `unblinded-summary.json`）。

### Q0 vs Q1 量化与盲评对照

| 指标 | Q0 冻结基线（9 条） | Q1 候选（9 次，7 成片） | 变化与解读 |
| --- | --- | --- | --- |
| 动态预算配置 | 固定 `2,048 / 8,192` | `high`: `6,144 / 20,480`；`medium`: `4,096 / 14,336` | 动态预算真实按复杂度区分生效 |
| 成功样本一次规划通过率 | 9/9（100%） | 7/7（100%，0 降级、0 截断） | 规划稳定 |
| 单条成功样本平均输出 Token | 5,172 | **6,273**（B01: 7,640 / B02: 6,326 / B03: 5,764） | **+21.3%**（高复杂度 B01 +36.6%） |
| 单条成功样本平均耗时 | 200.6s | **230.9s** | **+15.1%** |
| 推理 Token 观测 | 未知（`null`） | 7/7 完整采集（合计 `4,720`） | 可观测性补齐 |
| 混合盲评综合均分（`overall`，1～5） | 2.80（5 条已评） | **3.17**（6 条已评） | **+0.37**（B01: 2.0→3.0，B03: 3.0→3.5，B02: 3.5→3.0） |
| 各维度盲评均分（意图/设计/动效/节奏/细节/创意） | 2.00 / 2.20 / 2.80 / 2.75 / 2.25 / 2.80 | **2.50 / 2.33 / 3.00 / 3.17 / 2.50 / 2.67** | 意图（+0.50）与节奏（+0.42）提升最明显 |
| 人工可用（`yes` / `maybe yes`） | 0 / 0（`maybe no`: 1） | 0 / **1**（`Q1 B03-02`，`maybe no`: 2） | 首次出现 `maybe yes` |
| 肉眼无技术穿帮（`technical_pass = yes`） | 0/9 | **1/9**（`Q1 B03-02`） | 首次出现肉眼零穿帮成片，但 6/7 仍有重叠穿帮 |

---

## 4. 关键质量洞察与下一阶段建议

1. **Q1 达到了其定位目标，且不应继续盲目加大 Token**：动态预算、任务分析、规划校验重试与 RunReport 已真实生效，成片内容丰富度与意图表达较 Q0 均有所改善（`overall` 2.80 → 3.17，首次出现肉眼零穿帮样本）。
2. **明确验证了进入 Q2 的紧迫性**：即便取消短 HTML 限制并将预算提升 21%，纯文本“盲写”代码依然在 6/7 条 Q1 成片中产生**文字与几何色块重叠、布局穿帮**（如 `Q1 B03-03` 设计/创意已达 4 分，但仍因色块遮字被判 `maybe no`）。
3. **下一步建议（等待维护者决定，不自动执行）**：审阅并合并 Q1 PR 后，按路线图进入 **Q2（自动视觉审片 QualityLoop、场景事件感知抽帧、定向艺术修复、复验与最佳版本自动回退）**，让 Agent 真正看到真实渲染画面并自动消除重叠遮挡与穿帮。
