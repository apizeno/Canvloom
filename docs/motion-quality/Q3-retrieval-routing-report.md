# Canvloom Motion Agent 2.5 · Q3 任务级 Skills 路由与知识检索最终结项报告

- **阶段**：Q3（任务级 Skills 路由、轻量 Motion Recipe 路由、双语词法知识检索与 M8 经验入库修复）
- **最终验收结论**：
  - **Q3 Engineering Acceptance**：**`PASS`**
  - **Q3 Quality Improvement Target**：**`NOT ACHIEVED`**
  - **Default Routing Strategy**：**`Static Compatibility`**（默认保留 F01 正确运行时契约、Q1 动态预算、Q2 QualityLoop、M8 安全修复与可观测 `RetrievalTrace`，不默认启用 Q3 重文本专业资源注入）
  - **Task-Level Knowledge Routing**：**`Experimental Opt-in`**（仅在显式 `enableTaskRouting: true` 或 `CANVLOOM_MOTION_ENABLE_TASK_ROUTING=1` 且未被禁用时启用）
- **正式评测 Commit**：`3d13e20138bf10565fe1fe610280cdc8a78664b4`
- **冻结证据索引**：[Q3-live-baseline-index.json](Q3-live-baseline-index.json)
- **高质量正面研究案例**：[cases/q3-b01-ctrl-reference-study.md](cases/q3-b01-ctrl-reference-study.md)
- **保护基线**：`motion-m8-quality-baseline` 仍指向 `95592a3403943779755f6af807ec2935e3f146df`（未改动）

---

## 1. 工程交付与离线验收（Engineering Acceptance: PASS）

1. **Q3-01～Q3-11 工程基础全部交付并通过 5/5 CI（含 `-race` 与 `browser-e2e`）**：
   - 修复 **F01** 运行时契约冲突（`kb-technical-implementation` 与 `canvloom-runtime.js` / `canvloom-primitives.js` 100% 对齐，新增 `TestRuntimeContractConsistency`）。
   - 建成 `TaskContext` 任务级 Skills 路由、3 个领域 Skills（`industrial-breakdown`、`editorial-explainer`、`brand-typography`）、5 条高复用专业知识、10 条轻量 `MotionRecipe`、零依赖中英文双语词法检索（含中英文否定词）、序列化后统一阶段预算裁剪与跨类别去重、以及严格区分 `Selected`/`Injected`/`RecipeInjected`/`LLMInvoked`/`ReferenceSemantics` 的 `RetrievalTrace`。
   - 完成 M8 可回滚 SQLite 迁移 `00008_motion_knowledge_metadata.sql`、单调版本守卫 `NextApprovedSyncGen` + `SetApprovedKnowledgeVersioned`、辅助安全清洗与真实 HTTP 审批/回滚生命周期测试。
   - 修复评测工具两项遗留缺陷：被回退修复候选 HTML/MP4/关键帧/SHA-256 完整落盘 + 连续上游系统性 EOF 故障熔断；并将 Style DNA 15 项 UI 回归接入既有 `browser-e2e`。
2. **离线检索测试结果（仅代表预设离线检索验证，不代表真实成片质量）**：
   - `TestQ3_B01ToB10AndHoldoutRetrievalMatrix`（14 用例）：用例通过率 `100.0%`（14/14）、预设资源命中检查 `45/45`、测试标签口径 Precision `143/143`、禁止资源误召回 `0/12`、无关任务可选噪声 `0`、能力缺口识别 `14/14`、资源 ID 重复注入 `0/225`。

---

## 2. 四样本受控真实评测与人工盲评结论（Quality Improvement Target: NOT ACHIEVED）

在固定配置（`gpt-6.2-sol` / `openai.responses` / `timeoutMs=360000` / `standard` / `QualityLoop` / `16:9 8s` / `APPROVED_M8=0` / 同一 `3d13e20` 二进制与 Runtime 哈希）下，按固定交叉顺序（`B01-01 对照 → B01-01 Q3 → B02-01 Q3 → B02-01 对照`）完成 4 条真实受控生成，**4/4 全部成片、0 次上游 EOF、累计调用 19/24 次、累计 171,426 tokens（费用因本地未配置单价记为 `unknown`，以供应商账单为准）**。

| 任务 | 组别 | 初稿盲评均分（/5） | 文字重叠 | 元素遮挡 | 原始严格可用 | 初稿偏好 | Implementing 估算资源 Token |
| --- | --- | ---: | --- | --- | --- | --- | ---: |
| `B01-01` | **对照组（静态兼容）** | **4.286** | 无 | 无 | **Y**（评语注：未达商业水准） | **胜** | `924` |
| `B01-01` | Q3 实验组 | 1.000 | 严重 | 严重 | N | 负 | `1,972` |
| `B02-01` | **对照组（静态兼容）** | **3.143** | 轻微 | 轻微 | N | **胜** | `924` |
| `B02-01` | Q3 实验组 | 2.571 | 严重 | 严重 | N | 负 | `1,916` |
| **汇总** | **对照组 vs Q3** | **3.714 vs 1.786** | **0/2 vs 2/2 严重** | **0/2 vs 2/2 严重** | **1/2 vs 0/2** | **2/2 vs 0/2** | **924 vs 1916～1972** |

> **严谨口径说明**：
> 1. 样本量为每组 2 条，仅构成初步受控证据，不扩大解释为所有任务的普遍结论，但 2/2 一致负向表现已足以否决将当前重文本注入作为默认路径。
> 2. 保留 B01 对照组原始 `Y` 评分与“还没到可商用水准”原始评语，明确区分基础可用与商业级发布门槛。
> 3. F01 运行时契约纠错可能与对照组表现优于历史 Q0～Q2 有关，但本轮未对 F01 单独做因果消融验证，不作过度归因。

---

## 3. 默认策略调整（结项落地）

- 通过 `ResolveTaskRoutingEnabled(enableParam, disableParam)`（`internal/motion/agent/retrieval_trace.go`）将默认生成策略调整为 **Static Compatibility Mode**，严格执行以下优先级并覆盖 Fast / Standard / Pro / Planning / Implementing / Targeted Repair 与手动审片后修复全入口：
  1. `CANVLOOM_MOTION_DISABLE_TASK_ROUTING=1`（全局强制禁用）→ `false`
  2. 请求参数 `disableTaskRouting: true` → `false`
  3. 请求参数 `enableTaskRouting: true` 或 `CANVLOOM_MOTION_ENABLE_TASK_ROUTING=1` → `true`（实验性启用）
  4. 默认未指定参数 → `false`（静态兼容模式，保留 F01 契约、Q1 动态预算、Q2 QualityLoop、M8 安全修复与可观测追踪）
- 同步更新 `scripts/motion_q0_benchmark.py` 新增 `--enable-task-routing` 显式实验参数（与 `--disable-task-routing` 语义清晰分离）。

---

## 4. 登记的已知限制（留待 Q4/Q5 解决，不在 Q3 反复付费调优）

1. `recipe-knowledge-explainer` 中的 `seal` 表达与 `case-editorial-kinetic-type` 中的 `stamp` 表达在真实生成中诱导了用户未要求的模板化盖章元素。
2. 任务级长文本资源在 `Implementing` 阶段翻倍堆叠（`1,916～1,972` vs `924` tokens）反而干扰了模型对主体几何与空间的注意力分配，导致严重文字重叠（2/2）与遮挡（2/2）。
3. 后续应在创意/简报阶段把专业知识转化为具体制作要求，Implementer 仅消费简洁制作简报、视觉方案与必要技术契约，不再无条件重复注入全部原文。
