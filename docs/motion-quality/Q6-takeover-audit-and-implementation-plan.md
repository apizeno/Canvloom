# Canvloom Motion Agent 2.5 · Q6 源码接管审计与研发实施方案

- **研发主题**：`MotionSpec 2.0 · 智能叙事导演与对象级制作控制`
- **审计基线**：`main` HEAD `ec7869aa35b0c84805c341523bb06578a33ba2bd`（Maintenance PR #48 已合并，CI Run `#49993750392` 5/5 绿灯）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（不可变更）；产品版本保持 `0.5.0`；Q0～Q5 冻结质量证据与 8 个 M8 默认示例零改动
- **文档状态**：**本轮仅完成源码接管审计与方案设计，未编写任何 Q6 功能代码、未创建功能分支/PR、未调用任何付费模型 API、未修改默认策略或版本号；等待独立技术顾问审查及正式实施授权。**
- **事实口径约定**：本文严格区分四类标注——
  - **`[现有能力]`**：已在 `ec7869aa` 源码中实证存在且运行的行为；
  - **`[确认存在的问题]`**：经源码逐行核验或 Q0～Q5 冻结评测证实的真实缺陷或瓶颈；
  - **`[待验证假设]`**：基于 Q5 探索性信号或工程推演提出、尚待受控消融验证的假设；
  - **`[拟新增能力]`**：Q6 计划新增或改造的协议、模块与交互设计。

---

## 1. 接管基线与 Q5 核心实证依据

### 1.1 仓库与文档基线核验

1. **`[现有能力]` Git 与工程基线一致**：当前位于 `main`（`ec7869aa`），工作树干净；`VERSION` 为 `0.5.0`；`motion-m8-quality-baseline` 仍指向 `95592a34`；Q0～Q5 全部冻结索引（`Q0～Q5-live-baseline-index.json`）及三轮 Q5 原始盲评文件完整保留。
2. **`[确认存在的问题]` 文档小幅滞后**：`docs/development-status.md` 顶部元数据仍停留在 PR #47 合并前状态（注：本轮审计不修改该文件，待 Q6 正式开发启动或结项时按规范同步更新）。

### 1.2 重新校准 Q6 研发优先级的 Q5 实证信号

综合 `Q0-Q5-quality-retrospective.md`、`Q5-model-comparison-live-eval-report.md`、`Q5-round2-ablation-eval-report.md`、`Q5-final-g1-eval-report.md` 及原始盲评评语，Q6 **不得沿用旧路线图“单纯做多场景拆分编译器”的单一思路**，必须基于以下实证重新定位优先级：

| 实证信号 | 证据来源与边界 | 对 Q6 设计的直接约束 |
| --- | --- | --- |
| 强基座模型（`gemini-4-neon`）在纯 G0 静态兼容下即可稳定产出高美感、零重叠初稿 | Q5 第一轮终稿 `4.000～4.143/5`（`2/2` 严格可用）；第二轮三组美感/排版/动效均 `5/5`（`3/3` 严格可用） | Q6 不应以牺牲自由视觉创作力为代价引入僵化场景编译器 |
| 主要瓶颈已转移至**内容理解、叙事结构、术语门槛与视觉-内容语义对齐** | Q5 第二轮全部 4 条人工盲评评语一致指出“不知道具体在说什么/没有主体性主题/用词过于学术/没有起承转合”；第三轮 `G1-valid` 即使获 `4.857/5`，仍被指出“图像过于抽象，与洞察/拆解/观察不符” | **Q6-A（智能叙事导演）与视觉-语义映射必须成为第一优先级** |
| 有效视觉参考呈正向探索信号，但不可过度泛化 | Q5 第三轮 `n=1` 探索性样本对 `G1-valid 4.857` vs 冻结 `G0 4.000`（`+0.857`，3/5 内容诊断提升，无机械照搬；历史 G0 曾被观看） | 视觉参考保持 `Experimental Opt-in`，不宣称普遍结论 |
| Q5 专业原语契约注入未证明收益 | Q5 第二轮 G2 精确注入 4 项原语契约（`+387` res tok），模型自主采用率 `0/4`（`UNPROVEN`） | Q6 严禁通过继续堆叠提示词或强制使用原语来解决问题 |
| QualityLoop 在高分初稿上 ROI 严重失衡 | G0 额外耗 `180,269` tok 人工 `4.0→4.0` 无提分；G1 审片 `111.6s` JSON 截断失败；G2 额外耗 `≥54,955` tok / `229.9s` 后修复未过 L1 门禁回退；Gemini 8 帧审片单次达 `~54.5K` tok（为 GPT `~9.8K` 的 `5.4×`） | **Q6-C（局部编辑与修复）与 Q6-D（QualityLoop 2.0 按需审片+多模态成本控制）必须联动落地** |

---

## 2. 当前源码架构与真实调用链审计

### 2.1 后端真实调用链（`ec7869aa` 实查）

```mermaid
flowchart TD
    UI["MotionStudio.tsx / MotionPlayer.tsx"] --> API_GEN["POST /api/v1/motion/generate<br/>internal/api/motion.go:GenerateMotion"]
    UI --> API_DES["POST /api/v1/motion/runs/design<br/>internal/api/motion_design.go (Q4 Opt-in)"]
    UI --> API_REF["POST /api/v1/motion/refine<br/>internal/api/motion.go:RefineMotion"]
    UI --> API_QL["POST /api/v1/motion/runs/:runId/{critique,repair,finalize}<br/>internal/api/motion_quality_loop.go"]

    API_GEN --> ORCH["Orchestrator.Generate<br/>internal/motion/agent/orchestrator.go"]
    ORCH --> TA["AnalyzeTask (零调用启发式)<br/>analysis.go"]
    ORCH --> CAP["ResolveModelCapabilities<br/>capabilities.go"]
    ORCH --> BP["BudgetPlanner.Resolve + BudgetTracker<br/>budget.go"]
    ORCH --> ST1["Stage 1: Planning (Standard/Pro)<br/>buildPlanningSystemPrompt -> ParseSpecJSON (v1.0)"]
    ST1 --> ST2["Stage 2: Implementing<br/>buildImplementingSystemPrompt + MotionSpec JSON -> SanitizeAndWrapHTML"]
    ST2 --> L1["Layer 1: critic.RunTechnicalCheck<br/>critic/techcheck.go"]
    L1 --> ST25["Stage 2.5: Tech Recovery (截断/L1失败时整页重写)"]
    ST25 --> QRUN["创建内存态 QualityRun (rev-000)<br/>quality_run.go"]

    QRUN --> CLIENT_QL["frontend/src/features/motion/qualityLoop.ts"]
    CLIENT_QL --> CAP_FRAME["captureEventAwareKeyframes<br/>motionExporter.ts -> canvloom-runtime.js (sandbox)"]
    CAP_FRAME --> CRIT["CritiqueMotionRun<br/>visual_critic.go -> VLM (8~12帧)"]
    CRIT --> RPLAN["RepairPlanner.BuildPlan<br/>repair_planner.go"]
    RPLAN --> REP["RepairMotionRun<br/>整页 currentHTML 重写 -> rev-001"]
    REP --> SEL["CandidateSelector.ShouldPromoteCandidate<br/>同口径比较 / 回归自动回退"]
    SEL --> FIN["FinalizeMotionRun -> 返回 SelectedRevision"]
```

### 2.2 关键模块现状与确认问题清单

| 模块与源码路径 | `[现有能力]` | `[确认存在的问题]` |
| --- | --- | --- |
| **MotionSpec**<br/>`internal/motion/spec/spec.go` | v1.0 结构含 `Title`、`Intent`、`Canvas`、`Seed`、`ArtDirection`、`Scenes[]`（含 `ID/Start/End/Purpose/Visual/Camera/Engine/Primitives/Transition`）、Q4 `StyleframeRefs`；支持 `Normalize` / `SanitizeReferences` / `ValidateDetailed` / `ParseSpecJSON`。 | 1. 仅停留在“场景级自然语言描述”，**无对象列表、无稳定 `objectId`、无图层/父子关系、无文案与元素绑定、无语义角色与因果/装配映射**。<br/>2. 在 `Implementing` 阶段仅作为整段 JSON 参考文本拼入 `userPrompt`，模型产出 HTML 与 `MotionSpec` 之间**零结构绑定、零一致性核验**。<br/>3. `Scenes` 仅被 `BuildSamplingPlan` 用于决定抽帧时间点，不参与 DOM 定位或局部修复。 |
| **Orchestrator & Planner**<br/>`internal/motion/agent/orchestrator.go`<br/>`analysis.go` / `prompt_builder.go` | `AnalyzeTask` 零调用识别 11 种 `WorkType`、否定词、复杂度与 `EstimatedScenes`；`BudgetPlanner` 按模式/复杂度动态分配 `Planning/Implementing/Repair/Critique` 额度并维持 Fast≤1 / Standard≤6 / Pro≤9 共享调用上限。 | 1. `buildPlanningSystemPrompt`（`orchestrator.go:1029`）只要求简短 `objective/audience/concept/visual`，**缺少受众知识层级推断、核心主题（One Big Idea）、术语可理解性约束、事实边界守卫、以及“内容-视觉语义映射”规划**。<br/>2. `PromptBuilder`（`prompt_builder.go`）与 `CreativeBrief`（`creative_brief.go`）仅在 Q4 开关开启时使用，主干 `Orchestrator` 与 Q4 规划存在两套略微分离的提示词装配路径。 |
| **Refine & Repair**<br/>`internal/api/motion.go:458`<br/>`internal/api/motion_quality_loop.go:986`<br/>`internal/motion/agent/repair_planner.go` | `RefineMotion` 支持传入 `sceneId`/`timeRange`；`RepairPlanner` 将缺陷归类为 `scope = param | scene | global`；`QualityRun` 维护不可变 `CandidateRevision` 历史与自动回退。 | 1. **两处修复/精修均为 100% 整页 HTML 重写**：即便 `scope="param"` 或指定了 `sceneId`，仍将整段 `currentHtml` 发给 LLM 并要求输出完整 HTML5 文档，极易破坏正常区域并消耗 `70K~101K` tok。<br/>2. `RefineMotion` 仍使用旧版 `buildMotionSystemPrompt` 且硬编码 `maxTok = 8192`（`motion.go:506`），对 `gemini-4-neon` 长 HTML 存在高截断风险，且未走 `QualityRun` 不可变版本治理。 |
| **VisualCritic & Gemini 协议**<br/>`internal/motion/critic/visual_critic.go`<br/>`internal/protocol/adapters/gemini/generate.go`<br/>`internal/api/motion_quality_loop.go:688` | 层级化区分 Layer 1 技术硬门禁与 Layer 2 VLM 7 维艺术评定；`CandidateSelector` 严禁缩减覆盖率或尺度漂移；`openai.responses` 启用严格 `json_schema`。 | 1. **无条件触发完整 8/12 帧 VLM 审片**：高分初稿也强制全量审片 + 触发单缺陷整页修复。<br/>2. **缺少本地运行时几何/DOM 确定性检测**（如文本重叠、视口裁切、不可见节点、空白帧比例），把确定性布局问题也推给昂贵 VLM。<br/>3. **Gemini 协议结构化输出与多模态成本短板**：`gemini.GenerateAdapter` 未发送 `responseMimeType: "application/json"`（`motion_quality_loop.go:693` 仅对 `openai.responses` 设 `ResponseFormat`），导致 Gemini 审片退回 `prompt_only` 易在 `3072` output cap 下发生 JSON 截断（Q5 R2 G1 实证）；且 8 帧 `768px` 无去重发送消耗 `~54.5K` tok。 |
| **Trusted Runtime**<br/>`internal/motion/runtime/wrapper.go`<br/>`frontend/public/motion/canvloom-runtime.js` | `SanitizeAndWrapHTML` 强制注入 `StrictCSP` 与本地 GSAP/Runtime/Primitives；iframe 严格使用 `sandbox="allow-scripts"`（无 `allow-same-origin`）；支持 `canvloom-ping`、`canvloom-seek`、`canvloom-capture-frame` 及原语执行证据回报。 | 1. 尚无只读 DOM/对象探测消息（无法获取已标注对象的 bounding box、计算样式、文本内容、越界或重叠诊断）。<br/>2. 尚无场景时间锚点注册或对象高亮覆盖层（用于前端轻量选中反馈，不破坏安全边界）。 |
| **Frontend Motion Studio**<br/>`frontend/src/features/motion/MotionStudio.tsx`<br/>`MotionPlayer.tsx` / `MotionNode.tsx` | 保持一句话自由创作入口；支持响应式工具栏、时间轴拖动、已生成 `aiSpec.scenes` 展示与点击选中 `targetScene`、内存态 `versionHistory` 切换、以及 `MotionNode` 嵌入无限画布。 | 1. 仅支持 `scene` 级选中并触发整页对话精修，**无核心主题/叙事大纲预览修改、无对象/图层列表、无属性直调、无局部重新生成、无修复前后对比、无结构化撤销/回退**。<br/>2. `versionHistory` 仅存前端 React state，刷新即失，且未与服务端 `QualityRun` / 局部补丁版本哈希闭环对齐。 |

---

## 3. Q6-A：智能叙事导演（Narrative Director）与 Planner 融合方案

### 3.1 设计原则：融合复用，零新增默认调用

- **`[拟新增能力]`**：在现有 `Orchestrator` Stage 1（Planning）内部融合 **Narrative Director 能力层**，**不新增独立 LLM 轮次**（Fast 保持 1 次、Standard 保持最多 6 次、Pro 保持最多 9 次）。
- **一句话零门槛**：普通用户仍只需输入一句自然语言即可创作，**绝不新增强制表单**。所有受众、核心主题、叙事结构推断均以结构化字段输出在 `MotionSpec 2.0` 的 `narrative` 块中，并明确区分 `source: "user_explicit" | "director_inferred"`，支持用户在高级/渐进视图中覆盖后重新生成或局部编辑，**绝不将模型推断冒充用户明确要求**。

### 3.2 零调用前置分析扩展（`analysis.go`）

扩展现有 `AnalyzeTask`（确定性、0 Token），在 `TaskAnalysis` 中增加轻量叙事提示信号（仅作软引导，允许 LLM 在 Planning 阶段结合语义细化）：

- `ContentCategory`：`explainer_science`（科普解释）| `product_showcase`（产品展示）| `industrial_breakdown`（工业结构拆解）| `data_story`（数据故事）| `brand_narrative`（品牌宣传）| `emotional_mood`（情绪表达）| `abstract_visual`（抽象视觉艺术）| `festive_ceremonial`（节庆与仪式）| `general`
- `NarrativeMode`：`progressive_explanation`（递进讲解）| `structural_reveal`（结构拆解）| `data_progression`（数据演进）| `emotional_montage`（情绪/意象蒙太奇）| `non_linear_visual`（非线性/纯视觉自由创作）
- `ExplicitUserConstraints`：从用户输入中提取的确定性约束（画幅、时长、语言、Logo、明确否定词、用户显式指定的风格/术语/数字）。

### 3.3 Narrative Director 规划契约（融入 Planning 单次输出）

当 `enableNarrativeDirector` 开启时，Stage 1 Planning 输出的 `MotionSpec 2.0` 包含精简、可执行、高信息密度的 `narrative` 区块（严格控制 JSON 体积 ≤ 900 tokens，避免重演 Q3 上下文膨胀）：

1. **创作意图与受众理解（`intent` + `audienceProfile`）**：
   - `userExplicitGoals`（来自用户原话，不可篡改）vs `inferredAudience`（如 `大众非专业读者` / `工程师` / `潜在消费者`，标明 `inferred: true`）
   - `assumedPriorKnowledge`：`novice` | `general` | `domain_familiar` | `expert`
   - `communicationPurpose`：`inform_mechanism` | `persuade_product` | `evoke_emotion` | `celebrate_ritual` | `aesthetic_exploration`
   - `viewerTakeaway`：一句话明确“观众看完后带走什么具体理解、感受或行动”。
2. **核心主题与信息价值守卫（`coreThesis` + `factGuardrails`）**：
   - **单核心主题（One Big Idea）**：每部作品必须有且仅有一句清晰主旨（科普类须回答“具体是什么机制/为什么成立”，而非空泛口号）。
   - **反空洞与反术语堆砌规则**：
     - 科普/技术任务中，首次出现非日常术语必须在 `terminologyGloss` 中给出直观类比或视觉实体对应（禁止“默认每个人都懂你的名词”）；
     - 禁止相邻场景复述同一概念或为填满画面生成无意义装饰文案；
     - **事实边界（`factGuardrails`）**：明确禁止虚构未在用户提示词中出现的产品规格参数、实验百分比、研究结论或第三方机构背书（需要示意数值时必须明确标注为“示意/概念机制”，不可伪造精确参数）。
   - **非说教豁免**：当 `NarrativeMode` 为 `emotional_montage` 或 `non_linear_visual`（品牌、节庆、情绪、抽象艺术）时，**允许 `coreThesis` 为情绪/氛围/意象目标，`terminologyGloss` 为空，绝不强制套用“问题→机制→拆解→结论”科普模板**。
3. **自适应叙事结构（`beats` 融入 `scenes`）**：
   - 科普/技术类可采用 `hook_question → intuitive_analogy → mechanism_breakdown → concrete_takeaway`；
   - 工业拆解类可采用 `whole_establish → layered_explosion → functional_focus → reassembly_summary`；
   - 品牌/节庆/抽象类可自由采用 `atmosphere → motif_variation → climax_bloom → lingering_resonance` 或非线性视觉节奏。
4. **内容与视觉语义映射（`semanticBindings` — Q6 核心杠杆）**：
   - 强制要求规划阶段为每个关键概念/表达单元指定**对应的具象视觉实体与动画行为**，直接对治 Q5 第三轮 `G1-valid` 暴露的“图形美观但过于抽象、与洞察/拆解/观察脱节”问题：
     - 机械拆解 → 零件实体 + 装配层级/爆炸位移向量 + 真实因果联动；
     - 因果机制 → 输入源对象 → 作用过程动画（流动/过滤/转换）→ 结果状态变化；
     - 数据变化 → 图形比例/高度/路径曲率与数据趋势严格对应；
     - 信息筛选 → 原始噪点/条目进入筛选器 → 识别高亮 → 归类分流；
     - 抽象表达允许存在，但必须在 `visualRationale` 中说明其创作意图，禁止用“与主题无关的漂亮几何圈”充数。

---

## 4. Q6-B：MotionSpec 2.0 候选 Schema 与自由代码共存方案

### 4.1 架构判断：为什么选择 `Hybrid Object-Annotated Canvas` 而非强制场景编译器

- **`[现有能力]`**：Canvloom 现有可信运行时（`gsap.min.js` + `canvloom-runtime.js` + `canvloom-primitives.js`）能够让强基座模型自由组合 SVG、HTML/CSS 与 Canvas 2D 产出 `4.857/5` 的高美感动效。
- **`[确认存在的问题]`**：旧路线图 Q6 曾设想将所有作品拆分为独立 JS 模块编译器（`scenes/scene-01.js` + `SceneComposer`）。结合 Q5 实证，**如果强制所有作品经由固定 JSON→DOM 编译器生成，会直接扼杀模型的自由图形与动效创造力，且增加多场景调用次数与跨场景风格割裂风险**。
- **`[拟新增能力]` 共存架构（`Hybrid Object-Annotated Canvas`）**：
  1. **保留现有单文件自包含 HTML/SVG/Canvas/GSAP 自由实现能力**，不强制固定场景编译器；
  2. **升级 `MotionSpec` 至 `schemaVersion: "2.0"`**，在场景下声明**轻量具名对象表（`objects`）与时间/语义契约**；
  3. **通过标准 `data-cv-*` 属性协议**，将模型自由编写的 HTML/SVG 容器与 `MotionSpec 2.0` 的 `sceneId` / `objectId` 建立可验证绑定；
  4. 对于 Canvas 2D 或高度程序化的自定义图层，标记 `renderKind: "canvas-custom"` 与 `editability: "scene_regen_only"`——与可局部编辑的 SVG/HTML 对象**合法共存**，不强行拆解 Canvas 像素。

### 4.2 MotionSpec 2.0 核心协议 vs 可选扩展边界

为防止 Schema 膨胀与“悬空字段（生成了但不参与实现或编辑）”，字段严格分层：

| 层级 | 字段组 | 是否进入核心协议 | 实际消费者（验证非悬空） |
| --- | --- | --- | --- |
| **核心（保留 v1 兼容）** | `schemaVersion` (`"2.0"`), `title`, `intent`, `canvas`, `seed`, `artDirection`, `scenes[]` | 是 | Orchestrator、Implementer、SamplingPlan、MotionStudio |
| **核心（Q6-A 叙事层）** | `narrative` (`narrativeMode`, `audience`, `coreThesis`, `viewerTakeaway`, `terminologyGloss[]`, `factGuardrails[]`, `source`) | 是（Q6-A 开启时） | Planning 校验、Implementing 提示、前端可选大纲预览/覆盖 |
| **核心（Q6-B 对象层）** | `scenes[].objects[]` (`id`, `label`, `role`, `renderKind`, `parentId`, `zIndex`, `lifecycle: [start, end]`, `copyText`, `semanticMeaning`, `editableProps[]`, `motionAnchors[]`) | 是（Q6-B 开启时） | Implementing `data-cv-obj` 绑定校验、Runtime 探针、局部编辑引擎、前端对象列表 |
| **可选扩展（按需填充）** | `scenes[].relations[]`（`spatial` / `causal` / `assembly` 对象间关系）、`scenes[].objects[].dependsOn[]`（显隐/时序依赖，防“整机未现、零件先出”）、`repairTargets[]`（仅由 QualityLoop 写入） | 可选（`omitempty`） | Layer 1.5 确定性时序/结构检查、局部修复定位 |
| **延后至 Q7/M9** | 外部多模态资产全量注册表、3D 摄像机矩阵、完整关键帧贝塞尔曲线轨道 | **不进入 Q6** | 避免范围蔓延与上下文膨胀 |

### 4.3 MotionSpec 2.0 候选 Schema 精简示例

```json
{
  "schemaVersion": "2.0",
  "title": "芯片如何筛选并放大有效信号",
  "intent": {
    "type": "knowledge-explainer",
    "objective": "让非专业观众在 8 秒内看懂滤波与放大的核心机制",
    "audience": "对科技感兴趣的普通大众",
    "audienceKnowledgeLevel": "general",
    "inferredFields": ["audience", "audienceKnowledgeLevel"],
    "constraints": ["aspectRatio=16:9", "durationSec=8", "language=zh"]
  },
  "narrative": {
    "contentCategory": "explainer_science",
    "narrativeMode": "progressive_explanation",
    "coreThesis": "芯片先用滤波器筛掉杂波，再对干净信号做精准放大。",
    "viewerTakeaway": "理解“先筛噪、再放大”两步顺序，明白为何不能直接放大原始信号。",
    "terminologyGloss": [
      { "term": "带通滤波", "plainAnalogy": "只让特定频率通过的筛网", "visualEntityId": "obj-filter-gate" }
    ],
    "factGuardrails": ["仅做原理示意，不虚构具体芯片型号、频率数值或增益倍数"]
  },
  "canvas": { "width": 1920, "height": 1080, "fps": 60, "duration": 8 },
  "seed": 2026,
  "artDirection": {
    "concept": "纸墨科学图解：左到右的信号净化通道",
    "palette": ["#F4F2EB", "#182A34", "#0F766E", "#C2410C"],
    "typography": "无衬线主标题 + 等宽短标签，高对比",
    "composition": "顶部标题区，中部水平机制主通道，底部短注区，安全边距 >=6%",
    "motionLanguage": "清晰停顿与因果驱动过渡"
  },
  "scenes": [
    {
      "id": "s01",
      "start": 0,
      "end": 3.0,
      "purpose": "hook_question",
      "narrativeBeat": "原始信号混杂大量噪声，直接放大只会让噪声一起变大",
      "visual": "左侧输入混杂锯齿波，进入中心通道前抖动不稳定",
      "camera": "static-wide",
      "engine": "gsap-svg",
      "transition": "continuous",
      "objects": [
        {
          "id": "obj-s01-title",
          "label": "开场主标题",
          "role": "headline",
          "renderKind": "html",
          "zIndex": 30,
          "lifecycle": [0.1, 2.8],
          "copyText": "为什么信号不能直接放大？",
          "semanticMeaning": "提出观众一眼能懂的核心问题",
          "editableProps": ["text", "position", "color", "visibility", "timing"],
          "motionAnchors": [{ "t": 0.1, "action": "enter" }, { "t": 2.6, "action": "exit" }]
        },
        {
          "id": "obj-raw-wave",
          "label": "混杂噪声的原始波形",
          "role": "hero_subject",
          "renderKind": "svg",
          "zIndex": 10,
          "lifecycle": [0.2, 3.0],
          "semanticMeaning": "具象展示有效波形被杂波淹没的状态",
          "editableProps": ["position", "scale", "color", "visibility", "timing"],
          "motionAnchors": [{ "t": 0.2, "action": "draw" }, { "t": 1.6, "action": "highlight_noise" }]
        }
      ],
      "relations": [
        { "from": "obj-s01-title", "to": "obj-raw-wave", "kind": "spatial_above", "note": "标题与波形间距 >=48px，禁止重叠" }
      ]
    }
  ],
  "qualityRequirements": ["零文字重叠", "安全边距>=6%", "视觉元素与因果机制一致"]
}
```

### 4.4 体积与校验约束（`internal/motion/spec/v2.go`）

- **硬上限防膨胀**：单作品 `scenes` ≤ 8，单场景 `objects` ≤ 12（总对象 ≤ 48），`copyText` 与 `semanticMeaning` 设字符上限；`ValidateDetailed` 检查：
  1. `scene.id` 与 `object.id` 全局唯一（正则 `^[a-zA-Z0-9_-]{2,48}$`）；
  2. `object.lifecycle` 必须落在该场景 `[start, end]` 或合法跨场景延续范围内；
  3. `parentId` / `dependsOn` 不存在悬空引用或环依赖；
  4. 存在 `dependsOn` 时，子对象入场时间不得早于其前置依赖对象的可见时间（直接治理 Q4 B01“整机轮廓未现、内部零件先出”缺陷）。

---

## 5. 对象 ID 与实际渲染对象绑定机制

### 5.1 HTML/SVG 声明式绑定契约（`data-cv-*`）

在 `enableMotionSpecV2` 开启时，Implementing 阶段要求模型对 `MotionSpec 2.0` 中声明的场景和对象容器附加确定性数据属性（**不限制模型内部的 SVG path、CSS 渐变、滤镜或自定义 GSAP 编排**）：

- **场景根容器**：`data-cv-scene="<sceneId>"`
- **对象根容器**：`data-cv-obj="<objectId>"`（可选附加 `data-cv-role="<role>"`、`data-cv-editable="text,position,scale,color,visibility,zIndex,timing"`）
- **文本子槽（文案对象）**：`data-cv-text="<objectId>"`（保证纯文本替换只改 `textContent`，不破坏包裹 DOM/样式）
- **时间轴锚点（轻量约定）**：对可调时序的对象，优先通过集中声明的常量表（如 `const CV_TIMINGS = { "obj-s01-title": { start: 0.1, end: 2.8 } };`）或可解析的标注片段绑定至 `tl`，使局部时间修改可确定性生效。

### 5.2 静态绑定核验 + 运行时沙盒探针（零安全降级）

1. **后端静态绑定审计（Layer 1 扩展，确定性、0 调用）**：
   - 使用标准 HTML 解析器（`golang.org/x/net/html`，已在 Go 生态广泛使用或轻量标准库解析）扫描生成 HTML 中的 `data-cv-scene` 与 `data-cv-obj`；
   - 计算 `objectBindingCoverage = matchedSpecObjects / totalSpecObjects`，记录 `missingObjectIds` 与 `unregisteredObjectIds`；
   - **关键保护**：绑定不完整时**不直接把高分视觉作品判死刑**，而是如实标注该对象的 `editability = "unbound_fallback_full_regen"`，确保局部编辑只对**已验证绑定的对象**启用。
2. **运行时只读探针（`canvloom-runtime.js` 扩展，严格保持 `sandbox="allow-scripts"`）**：
   - 新增消息 `canvloom-inspect-objects`（入参 `{ requestId, timeSec }`）：先 `seek(timeSec)` + `twoFrames()`，再遍历所有 `[data-cv-obj]` 与关键文本节点，计算并回传：
     - `objectId`, `sceneId`, `role`, `visible`（基于 `computedStyle.opacity > 0.01 && display !== 'none' && visibility !== 'hidden'`）, `bbox: { x, y, w, h }`（归一化至画布视口比例）, `textContent`（截断预览）, `clipped`（是否超出视口安全区）, `textOverlapPairs[]`（确定性 AABB 文本包围盒碰撞检测！）, `subjectOcclusionPairs[]`（文本与非父级 `hero_subject` 的显著重叠检测）。
   - **安全不变量**：全部计算在 null-origin iframe 内通过 `postMessage` 回传纯 JSON 数值，**零 `allow-same-origin`、零宿主 DOM 访问、零外链请求**。

---

## 6. Q6-C：可验证的局部编辑与修复协议

### 6.1 协议设计：受控声明式 Patch（`MotionPatchRequest`）

严禁执行不受约束的模型自由 diff 或注入任意 JavaScript。局部编辑统一采用**类型化、参数白名单化的声明式操作列表（`MotionPatchOp[]`）**：

```json
{
  "baseRevisionId": "rev-000",
  "baseHtmlSha256": "e3b0c442...",
  "baseSpecSha256": "9f86d081...",
  "source": "user_direct | user_nl_local | quality_loop_local",
  "targetSceneId": "s01",
  "targetObjectIds": ["obj-s01-title"],
  "ops": [
    { "op": "set_text", "objectId": "obj-s01-title", "value": "先去噪，再放大" },
    { "op": "set_transform", "objectId": "obj-s01-title", "dx": 0, "dy": -24, "scale": 1.05 },
    { "op": "set_style", "objectId": "obj-s01-title", "color": "#182A34", "backgroundColor": null },
    { "op": "set_z_index", "objectId": "obj-s01-title", "zIndex": 40 },
    { "op": "set_visibility", "objectId": "obj-s01-title", "visible": true },
    { "op": "set_timing", "objectId": "obj-s01-title", "startSec": 0.15, "endSec": 2.9 }
  ]
}
```

### 6.2 七类优先操作与确定性执行机制（技术顾问审查修正：统一为 7 类，不为凑数虚构第 8 类）

| 操作类型 | 执行路径 | 是否需要 LLM | 参数合法性与安全校验 |
| --- | --- | --- | --- |
| `set_text`（文案替换） | 后端 HTML DOM 节点纯文本替换（HTML 转义，仅改 `[data-cv-text]` 或叶子文本节点）+ 同步更新 `MotionSpec.copyText` | **0 次（用户直调）** / 轻量 JSON（自然语言/QL） | 禁止 HTML 标签/脚本字符；长度上限校验 |
| `set_transform`（位置/尺寸微调） | 写入受控内联覆写（或专属 `<style id="cv-patch-overrides">` CSS 变量 `--cv-tx/--cv-ty/--cv-scale`） | **0 次（用户直调）** / 轻量 JSON | `dx/dy` 限制在 `[-50%, +50%]` 画布内；`scale ∈ [0.1, 4.0]` |
| `set_style`（颜色调整） | 受控样式覆写（`color`、`fill`、`stroke`、`background-color`、`opacity`） | **0 次（用户直调）** / 轻量 JSON | 严格正则校验 `#RGB/#RRGGBB/rgba(...)`；禁止 `url()` / `expression()` |
| `set_z_index`（图层顺序） | 更新目标元素 `z-index`（HTML）或同父级 SVG 子节点顺序 + 同步 `MotionSpec.zIndex` | **0 次** | `zIndex ∈ [0, 999]` 整数 |
| `set_visibility`（对象显隐） | 受控覆写 `display:none !important` / 移除覆写 | **0 次** | 布尔值 |
| `set_timing`（动画起止时间） | 仅当 HTML 存在可解析的 `CV_TIMINGS["<objectId>"]` 声明块时，确定性更新 `start/end` 数值并同步 `MotionSpec.lifecycle` | **0 次（命中时）**；未命中则明确报错或降级 | `0 <= start < end <= durationSec`；不破坏 `dependsOn` 依赖顺序 |
| `replace_object_subtree`（局部对象重新生成/替换） | 仅向 LLM 发送目标对象当前 HTML 片段 + 所在场景 `MotionSpec` + `FrozenArtDirection`/配色约束，要求仅输出替换该 `[data-cv-obj]` 的**纯静态 HTML/SVG 片段（严禁 `<script>`）** | **1 次轻量 LLM 调用**（上下文极小） | 严格 HTML/SVG 消毒：禁止 `<script>`、禁止 `on*=` 事件属性、禁止 `javascript:` URI、禁止外链 `http(s)://`、根元素必须保持原 `data-cv-obj` ID |

### 6.3 原子应用、影响范围校验与显式降级（M4 修正锁定）

1. **乐观锁防并发错改**：应用前强制校验 `baseRevisionId`、`baseHtmlSha256` 与 `baseSpecSha256`；不匹配返回 `409 Conflict`。
2. **原子事务与多维验证**：在内存副本上应用全部 `ops` → 同时校验 HTML 与 Spec 哈希、非目标对象源码结构、CSS/父子关系/GSAP 选择器与时间轴引用影响，以及关键时刻实际渲染行为（不仅仅依赖非目标对象子树哈希）；明确界定目标对象的合法间接影响范围（如父容器尺寸联动），不将所有间接变化一概判为失败。
3. **不可变版本记录与回滚**：每次成功的局部编辑均追加一条不可变 `CandidateRevision`（记录 `parentId`、`editMode: "local_patch" | "full_regen"`、`patchOps`、`targetObjectIds`、`htmlSha256`、`specSha256`），支持单步撤销与任意历史版本回滚。
4. **安全失败与禁止静默付费降级**：无法安全局部编辑时，保留原作品并返回明确原因（`localPatchFallbackReason`）。**用户直调属性失败绝不未经确认自动触发付费整页重生成。**

---

## 7. Q6-D：QualityLoop 2.0 设计

### 7.1 分层质量门禁（禁止混为一谈）

| 层级 | 检查内容 | 执行方式与成本 | 能否冒充艺术分 |
| --- | --- | --- | --- |
| **Layer 1（静态技术硬门禁）** | HTML 完整、`<script>` 平衡、GSAP 时间轴注册、CSP/沙盒隔离、无外部网络、MotionSpec 2.0 校验、`data-cv-obj` 绑定覆盖率 | 后端 Go 确定性检查（`0` 调用，`<5ms`） | **否**（硬门禁） |
| **Layer 1.5（运行时几何与渲染确定性探针）** `[拟新增能力]` | 真实沙盒渲染首/中/尾关键时刻：是否有未捕获 JS 异常、`hasBridge`、空白帧数、基于 `canvloom-inspect-objects` 的**文本 AABB 重叠检测、视口越界/裁切检测、零尺寸/不可见主体检测** | 浏览器沙盒确定性计算（`0` LLM 调用，`~1-2s`） | **否**（客观技术/布局事实） |
| **Layer 2（多模态视觉与内容审片）** | 视觉美感、排版、动效、细节、节奏、**内容清晰度与视觉-语义一致性**（VLM 按需抽帧评估） | VLM 模型调用（受预算与按需门控约束） | 仅作辅助评估，不替代人工盲评 |

### 7.2 按需审片策略与诚实状态分类

针对 Q5 暴露的“高分初稿无条件全量审片 + 整页重生成高开销低收益”问题，设计**按需分层审片决策树**（受 `enableQualityLoopV2` 控制）：

1. **Fast 模式**：保持最多 1 次调用，跳过 VLM 审片，状态明确记为 `not_visually_evaluated`（`reason: "fast_mode"`）。
2. **Layer 1.5 发现确定性缺陷（如 JS 异常、空白帧、明确文本重叠/裁切）**：
   - 若缺陷已通过 `canvloom-inspect-objects` 精确定位到具体 `objectId`（如标题越界或两文本盒重叠），**优先直接执行 Layer 1.5 → 确定性/轻量局部修复（无需先花 54K tok 调 VLM 才发现重叠）**，修复后重跑 Layer 1.5 验证！
   - 若无法定位到绑定对象（如 `hasBridge=false` 或 JS 异常），进入现有审片/修复链路（复现 Q5 R1 `02-b01-gemini` 成功救回崩溃初稿的正向价值）。
3. **Standard / Pro 按需审片触发**：
   - 当 Layer 1 + Layer 1.5 全部通过、且预算/能力允许时，**Standard 模式默认执行 1 次精简轻量 VLM 审片（4～6 帧低冗余采样）**，**绝不因为技术通过就跳过审片并宣称视觉合格**；
   - **修复门控收紧**：若初审未检出 `critical` 缺陷，且客观视觉缺陷（`text_overlap / clipping / occlusion / blank / semantic_mismatch`）为 0、综合分已达高可用阈值（如 `≥ 82` 或仅余 `minor / subjective_aesthetic` 建议），**立即停止、不触发重生成**（直接消除 Q5 G0 `180K` tok 无收益修复）；
   - 当确有可定位的 `critical / major` 缺陷时，**优先走 Q6-C 局部修复**（仅改目标对象/场景），修复后仅对受影响时间窗 + 1～2 个全局锚点做复验；若局部修复未改善或破坏非目标对象，安全回退至 `rev-000`。
4. **严格解耦三类正交状态（M5 修正锁定，不混成单一终态）**：
   - **视觉评估状态**（`visualEvaluationStatus`）：`visually_passed` | `visually_failed` | `not_visually_evaluated` | `evaluation_failed` | `skipped_budget`
   - **修复执行状态**（`repairStatus`）：`not_needed` | `local_repaired` | `full_repaired` | `repair_failed` | `skipped_budget`
   - **候选选择状态**（`selectionStatus`）：`kept_initial` | `promoted_repaired` | `rolled_back_to_best`
   - **硬规则**：不允许仅因几何探针通过就宣称艺术质量合格；修复前后审片必须保留可比较的公共采样锚点；去重帧算法严禁删除短暂但关键的文字重叠、转场或异常帧。

### 7.3 多模态成本控制与协议差异适配（Gemini vs OpenAI，M5 修正锁定）

基于 Q5 实测（`gemini-4-neon` 8 帧审片 `~54.5K` tok vs `gpt-6.2-sol` `~9.8K` tok，且 Gemini 发生审片 JSON 截断）：

1. **协议感知自适应采样（`SamplingPlan` 升级）**：
   - **安全重复帧消除**：仅在相邻两帧像素差分极低且不属于场景转场/已知缺陷时间窗时合并重复帧，保留时间戳日志且确保不删掉短暂重叠或转场关键帧；
   - **分辨率分级**：对 `gemini.generate` 等高图像 Token 计费协议采用更紧凑默认分辨率与帧数（所有成本降幅数值均为 **`[待验证假设]`**，须实测验证）。
2. **Gemini 结构化输出与截断治理**：
   - `responseMimeType: "application/json"` **不等于严格 JSON Schema 保证，也不能单独解决输出截断**；必须同时检查实际 `finish_reason`、JSON 完整性、输出预算、能力支持及供应商兼容性；
   - 任何协议降级重试都必须计入现有共享 `BudgetTracker` 调用上限（Fast ≤ 1、Standard ≤ 6、Pro ≤ 9），不突破预算；
   - Token 数绝不直接等同于实际费用；未知费用严格保持 `nil` / `unknown`。

---

## 8. Q6-E：前端最小必要交互与边界划分

### 8.1 保持零门槛 + 渐进式披露

- **默认态（普通用户）**：打开 Motion Studio 仍是一句话输入框 + 一键生成，**零新增必填项、零强制表单、零工具栏拥挤**。
- **渐进式专业面板（仅在已有 `MotionSpec 2.0` 生成结果或用户主动展开“导演/对象控制”抽屉时显示）**：

| 交互能力 | Q6 最小必要实现 | 后端支撑 |
| --- | --- | --- |
| **叙事大纲与核心主题预览/覆盖** | 在现有 `aiSpec` 折叠卡片顶部展示“核心主题 / 推断受众（带 `AI 推断` 徽章）/ 叙事模式”；点击可内联修改主旨或受众，一键触发“按修改后的大纲重规划/重生成”。 | `MotionSpec 2.0` `narrative` 字段 + `GenerateMotion` 可选 `narrativeOverride` |
| **对象/图层列表与时间定位** | 在现有 `aiSpec.scenes` 展开项下，展示该场景的 `objects[]`（图标区分 `headline`/`hero_subject`/`callout`/`canvas-custom`，显示 `[start–end]s`）；点击对象自动 `seek` 播放器到该对象入场中点，并向 iframe 发 `canvloom-highlight-object` 绘制轻量只读高亮框。 | `MotionSpec 2.0` `scenes[].objects` + `canvloom-runtime.js` 高亮消息 |
| **轻量属性直调（0 LLM 调用）** | 选中已绑定对象后，提供最小属性表单：文案（若支持 `text`）、X/Y 微调与缩放滑块、主色拾色器、显隐开关、图层上移/下移、起止时间微调（若支持 `timing`）。点击“应用”即调用局部 Patch API 原子更新并刷新预览。 | `POST /api/v1/motion/runs/:runId/patch`（或独立 `/api/v1/motion/patch`） |
| **局部对象重新生成** | 选中对象后，在现有精修输入框上方显示 `目标对象: <label> (<objectId>)` 徽章，输入一句修改要求，仅替换该对象子树（无法安全局部替换时给出“已安全降级为整页微调”提示）。 | `replace_object_subtree` Patch Op + 自动降级 |
| **修复前后对比与撤销/回退** | 复用并增强现有 `versionHistory` 条目：标明版本来源（`初稿 / 局部修改 / 审片修复 / 回退`）、提供“撤销（回到上一版本）”、一键“按住对比修复前”切换预览，并与服务端 `QualityRun` 不可变版本对齐。 | `QualityRun.Revisions` + `MotionStudio` 版本指针 |

### 8.2 明确边界：Q6 不做什么

- **不建设完整 After Effects 类编辑器**：不做多轨道关键帧时间轴拖拽、不做贝塞尔曲线编辑器、不做画布内自由拖拽矢量锚点编辑、不做粒子/着色器节点图、不做多项目协同。
- 所有新增 UI 文案严格遵循 `frontend/src/i18n/index.ts` 中英文双语规范与 `--cv-*` 语义 CSS 变量（兼容深色与 Apple Gray 浅色主题）。

---

## 9. 安全边界、向后兼容与实验开关策略

### 9.1 安全不变量（零退化红线）

1. **隔离渲染不变**：`MotionPlayer.tsx`、`MotionNode.tsx` 与 `motionExporter.ts` 中的 iframe 必须继续严格使用 `sandbox="allow-scripts"`，**绝不增加 `allow-same-origin`**；`StrictCSP` 维持 `connect-src 'none'; frame-src 'none'; object-src 'none'`。
2. **局部补丁零脚本执行**：`MotionPatchOp` 禁止任何 JS 代码片段；`replace_object_subtree` 经服务端白名单 HTML/SVG 消毒器剥离 `<script>`、`on*` 属性、`javascript:`、`data:text/html` 与外部 URL。
3. **凭据与日志脱敏**：API Key、主密钥、私有 URL、完整用户 HTML 不进入错误日志、公开报告或 CI 产物。

### 9.2 向后兼容与零破坏迁移

1. **MotionSpec v1.0 ↔ v2.0 兼容**：
   - `spec.ParseSpecJSON` 与结构体反序列化同时兼容 `schemaVersion: "1.0"` 与 `"2.0"`；v1.0 文档缺失 `narrative` / `objects` 时保持 `nil`/空切片，所有现有验证、抽帧、播放与导出路径 100% 正常工作；
   - 旧项目与 8 个 M8 默认示例零修改、可正常打开/播放/导出/转入画布。
2. **数据库零破坏变更**：
   - Q6 核心状态均随现有项目 JSON（`MotionNode` 数据）与内存权威 `QualityRun` 流转，**不修改已发布 SQLite 迁移文件**；若后续确需持久化局部版本索引，严格按规范新增独立 Goose 迁移文件。

### 9.3 实验开关与四级配置优先级

严格继承 Q3/Q4/Q5 已验证的**四级优先级**（默认全部关闭，保持 `Static Compatibility` 为默认生产路径，直至 Q6 受控盲评验收通过）：

1. 全局强制禁用环境变量（最高优先级，`CANVLOOM_MOTION_DISABLE_<FEATURE>=1` → `false`）
2. 请求参数显式禁用（`disable<Feature>: true` → `false`）
3. 显式 Opt-in（请求参数 `enable<Feature>: true` 或环境变量 `CANVLOOM_MOTION_ENABLE_<FEATURE>=1` → `true`）
4. 默认值 → **`false`**

**Q6 独立单因子开关清单**（确保每个子模块均可单独消融验证）：
- `enableNarrativeDirector` / `disableNarrativeDirector`（环境变量 `CANVLOOM_MOTION_*_NARRATIVE_DIRECTOR`）
- `enableMotionSpecV2` / `disableMotionSpecV2`（环境变量 `CANVLOOM_MOTION_*_SPEC_V2`）
- `enableLocalPatchEdit` / `disableLocalPatchEdit`（环境变量 `CANVLOOM_MOTION_*_LOCAL_PATCH`）
- `enableQualityLoopV2` / `disableQualityLoopV2`（环境变量 `CANVLOOM_MOTION_*_QUALITY_LOOP_V2`）

Q3（`enableTaskRouting`）、Q4（`enableCreativeDesign`）、Q5（`enableVisualReferences` / `enableQ5Primitives`）保持默认关闭不变。

---

## 10. 调用预算与上下文预算设计

| 阶段 | Fast | Standard | Pro | Q6 上下文与体积约束 |
| --- | --- | --- | --- | --- |
| **共享总调用上限** | **≤ 1**（不变） | **≤ 6**（不变） | **≤ 9**（不变） | 复用 `BudgetTracker` 原子预留，不增加默认调用 |
| **Stage 1 Planning（含 Narrative Director + Spec 2.0）** | 跳过 | 1 次（失败最多重试 1 次） | 1 次（失败最多重试 2 次） | `narrative` + `objects` 增量目标 ≤ 1,200 output tokens；Planning 输入资源仍严控 ≤ 2,200 est tokens |
| **Stage 2 Implementing** | 1 次 | 1 次 | 1 次 | 不重复注入长文本 Skills/Knowledge；`Implementing` 系统资源目标维持 `≤ 1,100` est tokens；仅附带精简 `MotionSpec 2.0` |
| **Layer 1.5 运行时探针** | 可选本地 | 本地 0 调用 | 本地 0 调用 | 浏览器沙盒耗时目标 ≤ 2s |
| **Stage 3 VLM Critique（QL 2.0）** | 跳过 | 1 次（仅高收益必要时复验 1 次） | 1～2 次 | 去重帧 + Gemini 512px 5～8 帧，目标单次审片输入 Token 降幅 ≥ 40% |
| **Stage 4 Local Patch / Repair** | 0 次 | 0～1 次（用户直调属性 0 次） | 0～2 次（用户直调属性 0 次） | 局部对象替换仅发目标子树（通常 < 1,500 chars），避免发送整页 15K+ HTML |

---

## 11. Q6-F：评测、测试方案与验收标准

### 11.1 离线工程测试（零付费，CI 必过）

1. **Go 单元测试（`go test -race ./...`）**：
   - `spec/v2_test.go`：v1.0/v2.0 双向解析、round-trip、对象 ID 唯一性、生命周期边界、`dependsOn` 环与时序违例校验、上限截断保护；
   - `agent/narrative_director_test.go`：科普/工业/品牌/节庆/抽象等 8 类任务的 `AnalyzeTask` 分类、`inferredFields` 标记与用户覆盖、非科普任务不强制科普模板、事实边界提示注入；
   - `patch/patch_engine_test.go`：8 类 Patch Op 原子应用、乐观锁哈希冲突（409）、非目标对象子树哈希不变性拦截、XSS/`<script>`/`on*`/`javascript:`/`url()` 安全拒绝、无法安全局部编辑时显式降级并记录原因；
   - `critic/ql2_test.go`：Layer 1.5 AABB 重叠/裁切判定、按需审片门控、5 类终态区分、重复帧消除、Gemini `responseMimeType` 降级与截断处理；
   - `api/motion_q6_test.go`：四级实验开关优先级、`/patch` 端点幂等/回滚、旧版 `RefineMotion` 与 v1.0 Spec 回归。
2. **前端与浏览器 E2E 测试**：
   - `pnpm typecheck && pnpm build`；
   - 扩展 `scripts/e2e_smoke.py`：在无真实模型下使用固定 `MotionSpec 2.0` HTML 验证 `canvloom-inspect-objects` 探针（检测故意注入的文本重叠）、`canvloom-highlight-object`、前端零门槛默认视图、渐进展开对象列表、属性直调（0 LLM 调用）与撤销回退；
   - 运行 `python scripts/test_motion_q0.py` 与 `python scripts/check_version_consistency.py` 确认基线与版本零回归。

### 11.2 真实质量单因子消融评测设计（需另行申请付费预算与授权）

**严禁一次性打开 Q6 全部四个开关后仅看一个总分下结论。** 后续申请真实评测预算时，严格采用同模型（优先 `gemini-4-neon`，但不硬编码为唯一模型）、同协议、同运行时、同预算（`Standard` ≤ 6 calls）的单因子受控消融：

| 评测组 | `NarrativeDirector` | `SpecV2` | `LocalPatch` | `QualityLoopV2` | 核心验证目标 |
| --- | :---: | :---: | :---: | :---: | --- |
| **C0（控制基线）** | OFF | OFF | OFF | OFF | 复现/对照 `Static Compatibility` |
| **E1（叙事单因子）** | **ON** | OFF | OFF | OFF | 验证智能叙事导演对主题明确性、受众可理解性、信息价值与起承转合的独立收益 |
| **E2（对象协议单因子）** | ON | **ON** | OFF | OFF | 验证 `MotionSpec 2.0` + `data-cv-obj` 绑定覆盖率、视觉-语义一致性及是否损伤视觉美感 |
| **E3（局部修复验证）** | ON | ON | **ON** | OFF | 在固定缺陷/修改指令下，对比局部 Patch vs 整页重写在 Token、耗时、目标改善率与非目标对象零破坏率上的差异 |
| **E4（QL 2.0 成本优化）** | ON | ON | ON | **ON** | 验证按需审片 + 去重帧/分辨率分级 + Gemini JSON 防截断的 Token 降幅、截断率与人工质量保持率 |

- **任务集覆盖**：`B01`（工业产品拆解）、`B02`（科普知识解释）、`B03`（品牌叙事），**外加至少 1 项不适合固定科普叙事模板的自由创作任务**（如 `F01` 抽象情绪视觉艺术或节庆仪式表达），专门检验 Q6-A 不会扼杀自由创意。
- **双轨评分口径（严禁追溯修改历史分）**：
  1. **完整保留历史七维人工盲评口径**（美感/专业设计/构图排版/主体完整/动效时序/需求还原/完成度 + 文字重叠/元素遮挡/严格可用）；
  2. **新增 6 项独立内容质量诊断**（独立记录，不混入七维均分，不回改 Q0～Q5 历史数据）：
     - `coreThemeClarity`（核心主题明确性）
     - `generalAudienceUnderstandability`（普通观众可理解性）
     - `informationValue`（内容实际信息价值）
     - `narrativeProgression`（叙事递进合理性；对非叙事自由艺术任务标为 `N/A`）
     - `visualSemanticAlignment`（视觉与内容语义一致性）
     - `factualSafetyRisk`（事实准确性及无依据断言风险：`none | minor_unverified | fabricated_claim`）

---

## 12. 研发里程碑、依赖关系与实施顺序

实施授权通过后，从最新 `main` 创建分支 `antigravity/motion-q6-narrative-object-control`，按以下 6 个可独立验证的小步里程碑推进：

```mermaid
flowchart LR
    M1["M1: MotionSpec 2.0<br/>与 v1 兼容校验"] --> M2["M2: Narrative Director<br/>融入 Planning + 开关"]
    M1 --> M3["M3: data-cv-obj 绑定<br/>与 Runtime 探针 (L1.5)"]
    M3 --> M4["M4: 声明式局部 Patch<br/>安全消毒与回滚"]
    M3 --> M5["M5: QualityLoop 2.0<br/>按需审片与 Gemini 优化"]
    M4 --> M5
    M2 --> M6["M6: 前端最小必要交互<br/>+ 全量回归与离线验收"]
    M4 --> M6
    M5 --> M6
```

1. **M1（契约底座）**：落地 `MotionSpec 2.0` Schema、v1/v2 双向兼容解析、对象/依赖确定性校验与单测。
2. **M2（Q6-A 叙事导演）**：扩展 `AnalyzeTask` 与 Planning 融合提示词、`narrativeOverride` 支持、四级开关与单测。
3. **M3（绑定与探针）**：Implementing `data-cv-*` 绑定引导、后端静态绑定覆盖率审计、`canvloom-runtime.js` `canvloom-inspect-objects` / `canvloom-highlight-object` 与 Layer 1.5 重叠/裁切检测。
4. **M4（Q6-C 局部编辑与安全回滚）**：实现 `internal/motion/patch` 引擎（8 类 Patch Op、乐观锁、非目标子树哈希守卫、HTML/SVG 消毒、`replace_object_subtree`、降级记录）与 `/api/v1/motion/runs/:runId/patch` 接口。
5. **M5（Q6-D QualityLoop 2.0）**：按需审片决策器、5 类诚实终态、局部修复优先路由、重复帧消除、Gemini 分辨率/帧数自适应与 `responseMimeType` 适配。
6. **M6（Q6-E 前端交互与工程验收）**：Motion Studio 渐进式叙事大纲/对象列表/直调属性/局部重生成/对比与撤销 UI、双语 i18n、CI 5 项全绿与离线工程验收报告（之后另行申请付费消融评测授权）。

---

## 13. 可能失败的设计及替代方案（风险前置评估）

| 高风险设计假设 `[待验证假设]` | 可能失败的表现 | 提前准备的降级/替代方案 |
| --- | --- | --- |
| **1. 模型未能完整标注 `data-cv-obj`** | 生成的 HTML 美观可用，但遗漏部分或全部 `data-cv-obj` 属性，导致对象无法局部定位。 | 后端静态审计如实将未绑定对象标为 `unbound_fallback_full_regen`，前端置灰属性直调并提示可走“整页/场景微调”；同时对顶层主要场景容器提供基于 `data-cv-scene` 的粗粒度兜底。 |
| **2. `set_timing` 与复杂 GSAP 代码耦合** | 模型未按 `CV_TIMINGS` 表编写时间轴，而是把时间数字硬编码在 `tl.to(..., 1.4)` 中，导致确定性时间改写无法生效。 | 仅对经正则/AST 唯一匹配到 `CV_TIMINGS["<id>"]` 的对象开放 0 调用时间直调；未命中时诚实返回 `timing_not_deterministically_editable`，由用户选择局部重生成或整页微调，**绝不做脆弱的全局数字正则替换**。 |
| **3. `replace_object_subtree` 破坏原有动画引用** | 替换后的局部 SVG 内部子元素 ID/class 变化，导致原 `<script>` 里的 GSAP 选择器失效（对象静止）。 | 在请求局部替换时提取原 `<script>` 中引用该对象内部选择器的清单作为保留契约；替换后运行 Layer 1.5 探针验证该对象在起止时刻可见且无 JS 报错；失败则自动回滚并降级至整页修复。 |
| **4. Narrative Director 过度说教压制自由艺术** | 在品牌、节庆或抽象视觉任务中，模型因叙事字段而强行塞入解释性旁白或教科书结构，拉低美感。 | 通过 `NarrativeMode` 硬分流：情绪/节庆/抽象类任务显式清空 `terminologyGloss` 并注入“视觉氛围优先、禁止多余说教文案”约束；在消融实验中专门纳入自由创作任务检验。 |
| **5. Layer 1.5 AABB 重叠检测产生误报** | 合法的“背景大字水印 + 前景主体”或“装饰底纹 + 标题”被误判为元素遮挡。 | Layer 1.5 仅对 `role ∈ {headline, subtitle, callout, label}` 之间的**文本-文本重叠**与**文本视口裁切**作强确定性告警；文本与背景/装饰层的重叠默认豁免，主体遮挡仅作提示信号交由按需 VLM 确认。 |
| **6. Gemini 上游网关不兼容 `responseMimeType`** | 第三方中转网关（如 `api-zeno`）在部分通道上拒绝 `responseMimeType` 返回 400。 | 将其实现为可选探测：若首次返回协议参数不支持错误，记录诊断并自动回退至 `prompt_only` + 精简字段上限 + `4096` 输出预算，绝不导致审片链路不可用。 |

---

## 14. 预计修改与新增的实际文件路径清单

> 以下清单供技术顾问预审范围边界；本轮未修改任何下列代码文件。

### 后端（Go）
- **新增**：
  - `internal/motion/spec/v2.go` & `internal/motion/spec/v2_test.go`（MotionSpec 2.0 结构体扩展、v1/v2 兼容、对象与依赖校验）
  - `internal/motion/agent/narrative_director.go` & `internal/motion/agent/narrative_director_test.go`（Q6-A 叙事导演提示词、受众/主题约束、开关优先级）
  - `internal/motion/patch/patch.go`、`internal/motion/patch/sanitize.go` & `internal/motion/patch/patch_test.go`（Q6-C 声明式局部补丁引擎、DOM/SVG 消毒、非目标对象哈希守卫）
  - `internal/motion/critic/ql2_policy.go` & `internal/motion/critic/ql2_policy_test.go`（Q6-D Layer 1.5 几何探针校验、按需审片决策树、5 类终态与去重采样策略）
  - `internal/api/motion_patch.go` & `internal/api/motion_q6_test.go`（局部编辑 API、版本回滚与集成测试）
- **修改**：
  - `internal/motion/spec/spec.go`（兼容 `"2.0"` 版本号及可选 `Narrative`/`Objects` 字段挂载）
  - `internal/motion/agent/analysis.go`（扩展 `ContentCategory`、`NarrativeMode` 零调用识别）
  - `internal/motion/agent/orchestrator.go`（融合 Narrative Director、Spec 2.0 规划与 `data-cv-*` 实现引导、接入 Q6 独立开关）
  - `internal/motion/agent/quality_run.go`（扩展 `CandidateRevision` 记录 `EditMode`/`PatchOps`/`SpecSHA256` 与 5 类评估状态）
  - `internal/motion/agent/repair_planner.go`（支持优先路由至局部对象补丁，无法定位时记录降级原因）
  - `internal/motion/critic/techcheck.go` & `internal/motion/critic/visual_critic.go`（静态绑定覆盖率统计、协议感知采样参数、精简输出上限）
  - `internal/protocol/adapters/gemini/generate.go`（按需支持 `responseMimeType` 及兼容回退测试）
  - `internal/api/motion.go`、`internal/api/motion_quality_loop.go`、`internal/api/router.go`（注册 `/motion/runs/:runId/patch`、透传 Q6 实验开关与 `narrativeOverride`、修复 `RefineMotion` 局部路径与安全降级）

### 可信运行时与前端（JS / React / TypeScript）
- **修改**：
  - `frontend/public/motion/canvloom-runtime.js`（新增只读 `canvloom-inspect-objects` 探针与 `canvloom-highlight-object` 轻量高亮，严格保持 `sandbox="allow-scripts"`）
  - `frontend/src/api/client.ts`（扩展 `MotionSpec` 2.0 可选字段、`patchMotionRunApi` 与 Q6 开关类型）
  - `frontend/src/features/motion/motionExporter.ts`（支持调用 `canvloom-inspect-objects` 与相邻重复帧去重）
  - `frontend/src/features/motion/qualityLoop.ts`（对接 Layer 1.5 探针上报、按需审片与 5 类状态展示）
  - `frontend/src/features/motion/MotionStudio.tsx`（渐进式叙事大纲预览/覆盖、对象列表、轻量属性直调、局部重新生成、修复前后对比与撤销回退）
  - `frontend/src/features/motion/MotionPlayer.tsx`（支持外部触发对象高亮与时间点定位联动）
  - `frontend/src/i18n/index.ts`（补齐中英文双语文案）

### 脚本与文档
- **修改/新增**：
  - `scripts/e2e_smoke.py`（增加 Q6 探针、局部属性直调与回滚无付费浏览器回归）
  - `docs/development-status.md`（仅在 Q6 正式开发与结项时更新）
  - `docs/motion-quality/Q6-engineering-acceptance-report.md`（Q6 工程验收阶段新增）
