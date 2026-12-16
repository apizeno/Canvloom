# Canvloom Motion Agent 2.5 · Q5 模型能力专项对照评测方案与预算申请（零付费预检版）

- **文档状态**：评测方案与预算申请（**本轮零付费调用**，待维护者与独立技术顾问审批授权后执行）
- **调整依据**：维护者确认 Q5 M3 精品候选案例由 Gemini 4 Neon 制作且 `api-zeno` 已提供对应模型接口，故原 B01/B02 × G0/G1/G2 六样本消融实验暂缓，优先执行 **4 条 G0 模型能力专项对照实验**（`gpt-6.2-sol` vs `Gemini 4 Neon`）。
- **严格声明**：本实验仅作为小样本探索性信号（`n=2/模型`），**不得据此直接宣称某个模型在全部动效任务上更强**；同时不得假设 `api-zeno` 提供的同名模型与 Antigravity 内部系统配置/推理参数完全相同。

---

## 1. 零付费本地预检：双模型脱敏配置与能力对比

通过只读查询本地 `data/canvloom.db`（严格脱敏，不含任何 API Key 或私有 URL）与核查 `internal/motion/agent/capabilities.go`，两模型当前实测配置如下：

| 配置维度 | `gpt-6.2-sol`（本地已配置） | `Gemini 4 Neon`（待确认上游 API Model ID） | 实验混杂因素与核查说明 |
| --- | --- | --- | --- |
| **Provider（脱敏）** | `api-zeno`（`prov_0bbca7e1-...`） | `api-zeno`（同供应商，待在工作台注册模型） | 优先同供应商，避免跨代理网络差异 |
| **本地已配置模型 ID** | `gpt-6.2-sol`（`mdl_83ba6978-...`） | **尚未注册（严禁猜测；须以 `api-zeno` 控制台/拉取列表确认精确 ID，占位 `<GEMINI_4_NEON_MODEL_ID>`）** | 执行前须由维护者确认精确 API Model ID |
| **协议通道与超时** | `openai.responses`（`chan_c85d0eee-...`，`timeout_ms = 360000`）；另有 `openai.chat`（`120000ms`） | `gemini.generate`（`chan_17e16c63-...`，当前 `timeout_ms = 120000`）或 `openai.chat`（`chan_cd5fb173-...`，`120000ms`） | **重要混杂因素**：不得为强行统一协议而将 Gemini 误映射到不支持的 `openai.responses`；若选用 `gemini.generate` 或 `openai.chat`，建议执行前将通道 `timeout_ms` 统一调至 `360000ms` 并在评测报告中如实记录协议差异 |
| **视觉输入能力** | `SupportsVision = true`（`inferred`） | `SupportsVision = true`、`SupportsVideoInput = true`（`inferred`） | 均支持 QualityLoop VLM 审片 |
| **上下文 / 最大输出** | `200,000` / `32,768` tokens（`inferred`） | `1,000,000` / `32,768` tokens（`inferred`） | 输出上限一致（`32,768`），均受 Q1 `BudgetPlanner` 统一约束 |
| **推理参数支持** | `SupportsReasoning = true` | `SupportsReasoning = true` | 上游默认推理档位可能不同，记为实验混杂因素 |
| **本地已知单价** | `input = 0.0`、`output = 0.0`（**未配置 → `unknown`**） | **未配置 → `unknown`** | 本地不伪造 `0` 费用，以 `api-zeno` 控制台账单为准 |
| **供应商预算控制** | 依赖 `api-zeno` 账户侧硬上限 + Canvloom 单任务 `MaxCalls = 6` | 同左 | 须在 `api-zeno` 控制台提前设置累计硬上限 |

---

## 2. 固定一致控制变量（全部 G0 静态兼容基线）

四条样本严格固定：
- 同一 Canvloom 提交与本地二进制、同一 Runtime（`gsap.min.js`、`canvloom-runtime.js`、`canvloom-primitives.js` SHA-256 锁定）、同一原始 B01/B02 提示词；
- 全部显式关闭：**Q3 Task Routing**（`--disable-task-routing`）、**Q4 Creative Design**（`--disable-creative-design`）、**Q5 Visual References**（`--disable-visual-references`）、**Q5 Primitives**（`--disable-q5-primitives`）；
- 全部开启 **Q2 QualityLoop**（`--quality-loop`），共享基础安全与原语契约修复，`approvedM8KnowledgeCount = 0`；
- 统一规格：`mode = standard`、`16:9`、`8s`、`zh`、`960×540`、`24fps`、无外部素材；
- 若任意 G0 样本意外调用了 Q5 新增原语，由 `primitiveAudit.q5PrimitiveContamination = true` 自动标红，绝不计为干净对照；
- 四条样本采用**四个独立输出目录**、**不自动重试**、**交叉执行顺序**。

---

## 3. 四条样本完整执行命令（交叉顺序，待授权后填入 `<GEMINI_4_NEON_MODEL_ID>` 与通道 ID）

```bash
# 1. B01-01 Standard · GPT-6.2-sol · G0
python scripts/motion_q0_benchmark.py live \
  --out data/motion-quality/q5-model-eval-01-b01-gpt \
  --provider prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d \
  --channel chan_c85d0eee-33c0-4032-a453-0343d4b21c55 \
  --model gpt-6.2-sol \
  --mode standard --quality-loop \
  --disable-task-routing --disable-creative-design \
  --disable-visual-references --disable-q5-primitives \
  --sample-ids B01-01 --approved-budget-usd 2.5 --allow-runtime-drift

# 2. B01-01 Standard · Gemini 4 Neon · G0
python scripts/motion_q0_benchmark.py live \
  --out data/motion-quality/q5-model-eval-02-b01-gemini \
  --provider prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d \
  --channel <CONFIRMED_GEMINI_CHANNEL_ID> \
  --model <GEMINI_4_NEON_MODEL_ID> \
  --mode standard --quality-loop \
  --disable-task-routing --disable-creative-design \
  --disable-visual-references --disable-q5-primitives \
  --sample-ids B01-01 --approved-budget-usd 2.5 --allow-runtime-drift

# 3. B02-01 Standard · Gemini 4 Neon · G0
python scripts/motion_q0_benchmark.py live \
  --out data/motion-quality/q5-model-eval-03-b02-gemini \
  --provider prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d \
  --channel <CONFIRMED_GEMINI_CHANNEL_ID> \
  --model <GEMINI_4_NEON_MODEL_ID> \
  --mode standard --quality-loop \
  --disable-task-routing --disable-creative-design \
  --disable-visual-references --disable-q5-primitives \
  --sample-ids B02-01 --approved-budget-usd 2.5 --allow-runtime-drift

# 4. B02-01 Standard · GPT-6.2-sol · G0
python scripts/motion_q0_benchmark.py live \
  --out data/motion-quality/q5-model-eval-04-b02-gpt \
  --provider prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d \
  --channel chan_c85d0eee-33c0-4032-a453-0343d4b21c55 \
  --model gpt-6.2-sol \
  --mode standard --quality-loop \
  --disable-task-routing --disable-creative-design \
  --disable-visual-references --disable-q5-primitives \
  --sample-ids B02-01 --approved-budget-usd 2.5 --allow-runtime-drift
```

---

## 4. 最大调用次数与累计费用预算申请

| 项目 | 申请上限 | 依据与隔离措施 |
| --- | --- | --- |
| **理论最大模型调用数** | **24 次**（4 样本 × Standard+QL `MaxCalls=6`） | 典型实际消耗约 `14～20` 次；不提高全局 `MaxCalls`，无额外 Q5 调用 |
| **单样本建议硬上限** | **\$2.50 USD / 样本** | 参考 Q3/Q4 实测每条 Standard+QL 样本消耗约 `39K～50K` tokens |
| **四样本累计硬上限** | **\$10.00 USD**（在 `api-zeno` 供应商控制台设置硬上限） | 本地无单价时记录 `cost = unknown`，以 `api-zeno` 真实账单核验；连续 2 条上游 EOF/5xx 立即熔断 |

---

## 5. 人工盲评材料规划

- 复用 `scripts/motion_q0_blind_pack.py` 生成匿名看片包（隐藏模型名与顺序随机打乱），优先评价 **初稿（Draft）**，其次评价 **QualityLoop 后终稿（Final）**（初稿与终稿完全相同时去重，不重复计分）。
- 沿用统一 **7 维 1～5 分盲评体系**，并额外记录：文字重叠、元素遮挡、主体结构、动画时序、严格可用性、整体偏好、初稿到终稿的改进或退化，完整保留所有失败、修复与回退候选证据。
