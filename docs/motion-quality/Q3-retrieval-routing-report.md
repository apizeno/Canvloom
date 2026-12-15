# Canvloom Motion Agent 2.5 · Q3 任务级 Skills 路由与知识检索工程报告

- **阶段**：Q3（任务级 Skills 路由、轻量 Motion Recipe 路由、双语词法知识检索与 M8 经验入库修复）
- **当前状态**：**IN PROGRESS — 零付费工程实现与离线验收已完成（待独立技术顾问审查及维护者单独授权受控真实成片对照评测）**
- **基线提交**：`61ea766953905bc36105a5a906780560ffbad974`（PR #44 风格基因 UI 修复合并后的 `main`；冻结标签 `motion-m8-quality-baseline` 仍指向 `95592a3403943779755f6af807ec2935e3f146df`）
- **开发分支**：`antigravity/motion-q3-task-routing`
- **本轮付费模型调用**：`0`

---

## 1. Q3-01～Q3-11 逐项实施摘要

| 任务 | 状态 | 核心实现与源码位置 |
| --- | --- | --- |
| **Q3-01** | DONE（离线验收 PASS） | 保留 `skills.Registry.SelectForStage()` 兼容旧调用；新增 `TaskContext` 与 `SelectForTask(ctx)`（[internal/motion/skills/registry.go](../../internal/motion/skills/registry.go)），综合阶段、作品类型、次级类型、配方、风格、否定词、可用工具与上下文预算选排，零额外模型调用 |
| **Q3-02** | DONE（离线验收 PASS） | 升级 4 个核心 `SKILL.md` 元数据（`version/priority/required/legacy_baseline/license/tools`）；彻底修复 **F01**（`kb-technical-implementation` 中过时的 `window.__canvloomTimeline` 与不存在原语名 `maskWipeReveal`/`explodedLayers`/`cameraPushPull`/`svgPathDraw`），新增契约一致性回归测试 `TestRuntimeContractConsistency` |
| **Q3-03** | DONE（离线验收 PASS） | 输出结构化 `SkillDecision`、`ResourceDecision` 与 `RetrievalTrace`（[internal/motion/agent/retrieval_trace.go](../../internal/motion/agent/retrieval_trace.go)），区分 `selected`、`injected`、`referencedInOutput` 与 `actualQualityBenefit`（离线固定标为 `not_evaluated_offline`）；按内容指纹去重避免重复注入 |
| **Q3-04** | DONE（离线验收 PASS） | 新增首批 3 个领域专精 Skills：`industrial-breakdown`、`editorial-explainer`、`brand-typography`（`internal/motion/skills/builtin/*/SKILL.md`）；缺少真实音频频谱分析或 WebGL 3D 引擎时在 `CapabilityGaps` / `RetrievalTrace.Gaps` 显式声明缺口，绝不编造命中 |
| **Q3-05** | DONE（离线验收 PASS） | 新增可回滚 SQLite 迁移 [migrations/00008_motion_knowledge_metadata.sql](../../migrations/00008_motion_knowledge_metadata.sql)（补充 `tags/language/topic/applicable_tasks/applicable_styles`）；升级 `knowledge.Store` 支持创建/查询/更新/审批/回滚全链路，对历史空标签记录提供确定性 `DeriveDeterministicTags()` 回填，通过真实旧库 v7->v8->v7->v8 迁移回滚复升测试 |
| **Q3-06** | DONE（离线验收 PASS） | 新增零依赖中英文双语词法检索器 [internal/motion/resources/lexical.go](../../internal/motion/resources/lexical.go)，覆盖标题、摘要、正文、标签与适用任务/风格全字段检索，支持中英文同义词映射、中英文否定词识别（`不要卡片` / `no cards`）与 CJK 二元词重叠，未引入向量库或付费 embedding |
| **Q3-07** | DONE（离线验收 PASS） | 废弃固定 3/2/6 强塞策略；`SelectForTaskStage()`（[internal/motion/resources/registry.go](../../internal/motion/resources/registry.go)）实行阶段共享序列化 Token 预算（Skills + Recipe + Knowledge + Cases + Primitives 统一记账）、相关性最低阈值与单类配额；核心强制契约（`Required=true`）永不静默丢弃并在超限时显式标记 `BudgetOverflow`/`BudgetWarning` |
| **Q3-08** | DONE（离线验收 PASS） | `RunReport.RetrievalTrace` 记录每阶段实际注入资源、版本、来源、估算 Token 占用、配方决策及输出代码/Spec 可验证引用（`ExtractReferencedResources`），不含敏感凭据或完整私有正文 |
| **Q3-09** | DONE（离线验收 PASS） | 严格维持 M8 仅 `status="approved"` 入库边界；新增辅助防御清洗 `SanitizeExternalText()` 与只读非权威边界封装，不自动执行外部脚本，同步失败/禁用/回滚立即清空或刷新缓存，并发 `sync.RWMutex` 快照隔离零串话 |
| **Q3-10** | DONE（离线验收 PASS） | 扩展 `AnalyzeTask()`（[internal/motion/agent/analysis.go](../../internal/motion/agent/analysis.go)）支持主/次作品类型、否定词、真实工具能力与能力缺口；新增轻量 `MotionRecipe` 路由（[internal/motion/resources/recipes.go](../../internal/motion/resources/recipes.go)），无匹配或工具缺口时显式 `fallback_general`；前端仅向后兼容展示 `recipe:<id>` 徽章 |
| **Q3-11** | DONE（离线验收 PASS） | 针对 Q2 真实视觉缺陷新增 5 条高复用可执行知识：`kb-layout-safe-margins`、`kb-typography-hierarchy`、`kb-camera-choreography`、`kb-defect-repair-layout`、`kb-defect-repair-motion`，并完整接入 Planning、Implementing、Fast 与 `RepairMotionRun` 生产链路 |

---

## 2. 评测工具遗留修复（F08）

- **被回退修复候选证据持久化**（[scripts/motion_q0_benchmark.py](../../scripts/motion_q0_benchmark.py)）：每轮 `repair` 返回 HTML 后立即落盘 `revisions/<revId>/source.html` 与真实 SHA-256；`finalize` 回退后对可渲染候选零额外模型调用离线导出关键帧与 MP4，并在 `quality-loop.json` 明确记录 `repairCandidates` 及导出状态/失败原因。
- **连续上游故障批次熔断**：新增 `--max-consecutive-upstream-failures`（默认 `2`）与 `--disable-task-routing` 消融开关；连续出现明确系统性 EOF/连接重置/502-504 故障时停止后续付费样本，保留已尝试样本并单列 `notAttemptedSamples`（`not_attempted_batch_stopped`），不伪装为已完成或已失败。

---

## 3. 离线验收指标（零付费模型调用）

- **F01 运行时契约一致性**：`TestRuntimeContractConsistency` — **PASS**（0 过时/虚构 API，12/12 原语全部校验通过）
- **B01～B10 + 否定词 + 留出（Holdout）+ 无关任务检索矩阵**（`TestQ3_B01ToB10AndHoldoutRetrievalMatrix`，14 个预设用例）：
  - 相关资源召回率：**100.0%（14/14）**（目标 ≥ 85%）
  - 无关任务强制可选噪声数：**0**（0%）
  - 跨任务技能组合多样性：**4 种不同组合**（告别固定 4 Skills）
  - 重复注入率：**0%**
- **生产 `ChatRequest` 真实提示词捕获与消融开关一致性**（`TestQ3_ProductionPromptCaptureAndAblationSwitch`）：**PASS**（覆盖 Planning / Implementing / Fast / Targeted Repair 全部阶段，`DisableTaskRouting=true` 精确回退至 Q2 静态路由兼容对照）
- **M8 旧库迁移/回滚/复升、安全清洗与并发隔离**（`TestMigration00008_*`、`TestSanitizeExternalText_*`、`TestQ3_M8ApprovedKnowledgeRecallIsolationAndConcurrency`）：**PASS**

> **声明**：以上均为离线确定性检索与工程验证结果，**不代表真实成片质量已经提升**；真实质量收益须待下方受控评测获得授权并完成人工盲评后方可判定。

---

## 4. 待维护者单独授权的 Q3 受控真实评测方案（2 类任务 · 4 条样本起步）

- **对照设计**：同模型、同供应商、同通道、同 `mode=standard`、同 `16:9 / 8s`、同 `--quality-loop`，唯一变量为 `--disable-task-routing`（对照组：Q2 静态路由兼容对照）vs 默认启用 Q3 任务级路由（实验组）。
- **首批起步规模（4 条样本）**：选取差异最显著的 2 类任务（`B01-01` 3D 硬件拆解 + `B02-01` 墨印知识科普），对照组 2 条 + 实验组 2 条。
- **预计调用与费用区间（估算，非承诺）**：每条 3～5 次调用，4 条共约 **12～20 次调用**，预计约 **\$2.0 ～ \$8.0**（以供应商实际计费为准；执行前须在供应商控制台配置独立硬限额）。
- **停止规则**：启用 `--max-consecutive-upstream-failures 2`；首批 4 条完成后先核对检索命中、Token 占用、技术通过率与匿名盲评结果，确认具备正向趋势且成本可控后再申请扩展至 B01～B03（各 3 条）。
