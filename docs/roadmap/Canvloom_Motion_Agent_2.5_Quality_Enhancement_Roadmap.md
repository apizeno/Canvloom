# Canvloom Motion Agent 2.5 — 创作质量强化开发路线图

> **专项定位：** Motion Agent Quality Enhancement / 精品动效生产能力建设  
> **适用项目：** [apizeno/Canvloom](https://github.com/apizeno/Canvloom)  
> **基线：** M0～M8 完成后的 Motion Agent 2.0，以及仓库内置的八个 AI 生成示例  
> **建议发布归属：** v0.5.x 质量强化专项（具体版本号由维护者决定）  
> **后续版本：** M9 / v0.6.0 — Style DNA 2.0 独立推进  
> **文档状态：** 待实施；所有复选框默认未完成  
> **编制日期：** 2026-12-12

---

## 0. 文档用途与开发约定

本路线图承接《Canvloom_v5.0_Motion_Agent_Roadmap.md》的 M0～M8，以及此前关于 Motion Agent 创作质量瓶颈的源码审查和改造讨论。它不是另一套从零开发的 Motion Studio，也不是 M9 风格库扩容方案。

本次目标是：**保留现有 Agent Harness、Skills、资源注册库、MotionSpec、可信运行时、审片和知识积累机制，将它们从“已经实现功能”推进到“能够稳定提升真实成片质量”。**

用户已完成 M8，并使用新 Agent 重新生成八个默认展示示例。用户反馈实际效果相较早期明显改善，但仍缺少即梦动效工作室的惊艳感和专业水准。本文针对这个差距制定逐步验证的工程任务。

### 0.1 证据范围

- 本文依据此前对公开仓库 Motion 核心源码、示例元数据、部分 HTML 的静态审查和用户反馈整理；本次编写未重新拉取最新提交、运行项目或播放全部示例。
- 下文列出的旧代码行为、文件路径、预算和字段属于此前审查结果。实施者必须在 Q0 锁定当前提交、逐项复核；若已修复，记录实证并复用，不得重复建设。
- 即梦的完整内部模型、Agent、素材库及渲染技术没有得到验证。本方案是独立的工程优化路径，不是对其内部实现的还原，也不承诺必然达到同等质量。
- 文中目录、接口、阈值、资源数量和预算为建议设计；以当前仓库的实际架构、供应商协议、测量数据和维护者批准的预算为准。

### 0.2 实施纪律（适用于所有 Q 阶段）

- [ ] 每次只实施当前批准的阶段；先核对已有代码与测试，再决定扩展点。
- [ ] 复用 Go 后端、React/TypeScript 前端、模型路由、GSAP 运行时、现有数据库与项目资源系统。
- [ ] 新功能通过可回退的功能开关或配置接入；保留旧项目读取、修改、播放、导出和纯文本模型创作能力。
- [ ] 不以增加模型调用、文件数量、代码行数、复杂架构或主观 VLM 高分作为完成依据。
- [ ] 不提交占位组件、虚构模型输出、虚假 benchmark、未经渲染的“高质量示例”或假通过的审片结果。
- [ ] 所有运行成本、失败、降级、未评估项均如实记录，敏感凭据和私有素材不得进入日志或默认公开资源。
- [ ] 每阶段完成后：更新任务复选框、测试报告、改动记录、回归结果；未通过质量门槛不得宣称该阶段完成。

## 1. 本次专项解决什么问题

### 1.1 已有能力与质量瓶颈

| 层级 | M8 已建设的基础 | 本次强化目标 |
| --- | --- | --- |
| 模型接入 | 多供应商文本及其他模态接入 | 能力探测、真实预算、完整返回与截断处理 |
| Agent | 创意规划、实现、技术修复 | 按复杂度编排、多候选创意、视觉样稿、主动质量控制 |
| Skills | Registry 与阶段级选择 | 任务级、风格级、技术级精准路由 |
| 知识库 | 专业知识与经验候选入库 | 标签补全、中英文检索、重排序、实际贡献验证 |
| 案例库 | 文本创意蓝图 | 真实关键帧、预览、可执行源码、分析和许可证 |
| MotionSpec | 结构化分镜与艺术方向 | 对象、素材、镜头、动作、转场及局部修改 |
| 工程实现 | 整体 HTML/GSAP 生成 | 按需分场景、统一编译、独立渲染与修复 |
| 渲染 | 现有 HTML/SVG/Canvas 运行时 | 按需多模态素材、专业组件和真实三维能力 |
| VLM 审片 | 七维度检查、修复与复验 | 默认自动触发、连续画面分析、明确未评估状态 |
| 产品体验 | Motion Studio、Fast/Standard/Pro | 保持一句话生成，Pro 具备实质质量差异 |

### 1.2 此前静态审查的重点复核清单

| 编号 | 观察到的问题或限制 | 重点检查位置（以实际分支为准） | 对应任务 |
| --- | --- | --- | --- |
| D01 | Planning 约 2,048 输出 Token，Implementing/Repair 约 8,192 | `internal/motion/agent/orchestrator.go` | Q1 |
| D02 | 实现提示词引导整部 HTML 约 3,500～7,000 字符，技术修复约 3,500～6,500 | 同上；所有相关 prompt builder | Q1 |
| D03 | 规划失败可直接降级，部分 Standard 示例 `spec: null` | Orchestrator、示例元数据、spec 校验 | Q1 |
| D04 | `SelectForStage()` 主要按阶段匹配；八个示例主要使用相同四个核心 Skills | `internal/motion/skills/registry.go` | Q3 |
| D05 | 知识主要按标签排序且固定少量召回；审核知识同步可能未填 `Tags` | `internal/motion/resources/registry.go`、`internal/api/motion.go` | Q3 |
| D06 | 案例主要是文字蓝图，真实视觉参考与可执行场景不足 | `internal/motion/resources/cases.go` | Q5 |
| D07 | 正常生成返回后展示作品；完整审片循环位于手动 `onRunCritique()` | `frontend/src/features/motion/MotionStudio.tsx` | Q2 |
| D08 | 四至六张静态抽帧限制运动评价；评分缺失时可能使用默认值 | 审片 API、评分解析器、抽帧及导出模块 | Q2 |
| D09 | Standard 与 Pro 初次生成预算、规划和工程方式接近 | Orchestrator、前端模式配置 | Q1、Q4、Q8 |
| D10 | MotionSpec 多为文字场景说明；3D 示例采用 SVG 模拟空间 | `internal/motion/spec/`、示例 HTML | Q6、Q7 |
| D11 | Motion 主流程主要使用文本模型，其他模态工具未充分联动 | `internal/api/motion.go`、模型路由和资产模块 | Q7 |
| D12 | 示例技术检查高分不代表通过完整艺术审片 | `frontend/public/motion/examples/manifest.json` 及其引用文件 | Q0、Q2、Q8 |

以上是待复核的诊断，不是当前提交已确认存在的缺陷清单。对每项应记录：提交 SHA、文件与行号、触发条件、复现结果、是否已解决和计划任务。

### 1.3 产品原则

1. **质量优先，复杂度按需。** 简单 Logo 动效不需要完整电影级流水线，极简作品也不需要堆叠特效。
2. **视觉先于实现。** 明确创意、视觉样稿和质量目标，再决定代码、资产及引擎。
3. **默认主动优化。** Standard/Pro 不能把发现质量问题和主动审片的责任完全交给用户。
4. **模型无关而非模型能力相同。** 尊重供应商能力差异；文本模型、VLM、图片、音频等能力分别探测。
5. **保持低门槛。** 普通用户只输入一句话即可创作；预算和高级设置可选，不增加必填操作。
6. **可评估、可恢复。** 保留最好的已验证版本；每次修复可以回滚；成本及质量结果透明。
7. **安全不退化。** M1 建设的隔离渲染、资源权限等安全约束不可因质量优化而绕过。

## 2. 目标架构与模式定义

### 2.1 目标工作流

```mermaid
flowchart TD
    A[用户需求 / 素材 / 可选风格] --> B[任务分析与 BudgetPlanner]
    B --> C[任务级 Skills 与资源检索]
    C --> D[Creative Explorer 与艺术指导]
    D --> E[按需生成 Styleframe / 低成本预览]
    E --> F[创意筛选与 MotionSpec]
    F --> G[整体实现或分场景实现]
    G --> H[隔离渲染与技术检查]
    H --> I{技术检查通过?}
    I -- 否 --> J[有限技术修复或安全失败]
    J --> H
    I -- 是 --> K[自动视觉审片]
    K --> L{达到目标或停止条件?}
    L -- 否 --> M[定向艺术修复]
    M --> H
    L -- 是 --> N[选择最佳已验证版本]
    N --> O[播放 / 导出 / 继续修改]
```

说明：此图表示 Standard/Pro 的目标链路；Fast 可以走简化路径。若 VLM 不可用、预算不足或用户取消，必须走显式降级或停止状态，不能伪造审片通过。

### 2.2 模式能力矩阵（建议起点，Q0 校准后调整）

| 能力 | Fast | Standard（推荐默认） | Pro（质量优先） |
| --- | --- | --- | --- |
| 使用目标 | 快速创作或预览 | 稳定可用的完整作品 | 追求精品、细节与原创性 |
| 任务分析 | 轻量 | 完整 | 深度 |
| 创意候选 | 1 | 1，复杂任务可 2 | 2～3，按复杂度 |
| 规划输出预算 | 按需 | 4K～8K | 8K～16K |
| 实现输出预算 | 起点 8K | 16K～32K | 32K～64K 或拆分 |
| 视觉样稿 | 跳过 | 高视觉难度时启用 | 默认启用，可因任务简单跳过 |
| 工程实现 | 整体 | 按复杂度拆分 | 支持场景级及对象级修改 |
| 专业资源 | 精简 | 任务级检索 | 任务级检索 + 视觉参考对照 |
| 自动视觉审片 | 可选 | 默认启用（能力和预算允许） | 默认启用，深度采样 |
| 艺术修复轮次上限 | 0 | 1～2 | 2～4 |
| 多模态素材 | 可选 | 按需且已授权 | 按需且已授权 |
| 结果 | 标明技术/艺术验证状态 | 最佳已验证版本 | 最佳已验证版本与质量报告 |

预算是每阶段建议输出额度，不是实际消费量，不应硬编码为所有模型都支持的固定数值。Pro 不等于一定要执行三候选、四轮修复或长代码；任务简单时允许提前退出。模型思考预算、输出 Token 上限、总上下文限制及供应商返回的真实用量需分别处理。

### 2.3 现有 M8 基础设施的复用边界

| 模块 | 改造策略 |
| --- | --- |
| 模型路由 | 扩展能力与预算适配，不新建平行路由系统 |
| Agent Orchestrator | 扩展任务状态机与编排，不重写整个 Agent |
| Skills Registry | 增加任务选择与解释信息，保留已有阶段过滤 |
| Resources Registry | 扩展索引、标签、真实视觉案例，不重复建设数据库 |
| MotionSpec | 向后兼容演进，不删除 v1 |
| 渲染与导出 | 复用可信运行时，逐步增加场景编译与引擎能力 |
| Critic / Repair | 扩展自动触发、采样、评价、局部修复与最佳版本管理 |
| M8 Memory | 复用候选审核流程，禁止未验证自产内容自动进入生产库 |
| 前端工作台 | 保持现有布局，增加必要状态展示与可选高级功能 |

## 3. 总开发计划（Q0～Q8）

| 阶段 | 任务 | 优先级 | 依赖 | 核心交付 |
| --- | --- | --- | --- | --- |
| Q0 | M8 基线冻结与真实质量评测 | P0 | M8 | 可复现基线、质量评测集、源码复核 |
| Q1 | 动态预算、复杂度判断、规划可靠性 | P0 | Q0 | BudgetPlanner、截断处理、生成计划 |
| Q2 | 自动审片与自主质量闭环 | P0 | Q0、Q1 | 默认审片、定向修复、复验、回退 |
| Q3 | 任务级 Skills 与知识检索 | P0 | Q0 | 动态路由、知识标签、检索评测 |
| Q4 | 创意探索与 Styleframe | P0 | Q1～Q3 | 候选创意、样稿、筛选及交付约束 |
| Q5 | Reference Library 2.0 与专业动效原语 | P1 | Q3、Q4 | 真实参考、精选案例、组件与许可审查 |
| Q6 | MotionSpec 2.0 与模块化工程实现 | P1 | Q1、Q2、Q4 | 分场景生成、统一合成、局部修复 |
| Q7 | 多模态工具、素材及高级渲染 | P1 | Q1、Q5、Q6（部分可提前） | Asset Registry、图片/音频工具、按需引擎 |
| Q8 | Pro 完整集成、质量回归与发布 | P0 | 已批准阶段 | 消融实验、兼容性、质量验收、示例更新 |

**第一轮建议先验证 Q0～Q4。** 只有实际盲评显示质量提升，且成本与成功率可接受，再投入完整 Q5～Q7。可按评测结果调整后续范围，但不能跳过 Q0 基线和 Q8 发布验收。

与上一轮讨论的能力编号对应关系：旧 Q01 → 本文 Q1；旧 Q02 → Q3；旧 Q03/Q04 → Q4；旧 Q05/Q06 → Q6；旧 Q07 → Q5；旧 Q08 → Q7；旧 Q09/Q10 → Q2。本文以 Q0～Q8 为唯一执行顺序，避免任务编号冲突。

---

## Q0 — 冻结 M8 基线与建立真实成片评测（P0）

### Q0.1 基线源码与默认示例归档

- [x] **Q0-01** 锁定 M8 完成后的实际提交 SHA，记录当前版本、依赖、模型配置和渲染环境；创建可回退分支或标签。
- [x] **Q0-02** 逐项复核 D01～D12。检查工作台默认风格、生成、规划、修复、审片、导出、资源路由及 M8 经验入库真实行为，记录源码依据。
- [x] **Q0-03** 归档八个当前默认展示示例的原始需求、HTML、MotionSpec（允许为空）、模式、模型、资源命中记录、技术报告和已有艺术报告；渲染并保留真实 MP4 与关键帧。缺失信息记为 `unknown`，不得补造。
- [x] **Q0-04** 确认所有示例是否真正调用 Agent，区分本地预设、缓存示例、模型生成及失败降级；生成结果元数据标记明确来源。

八个示例的 manifest 与原始文件优先保留为固定基线，不要被新版本生成脚本直接覆盖。维护者确认 Q8 新示例更优秀后才更新默认展示。

### Q0.2 评测集

先用三个代表性任务进行快速实验，再覆盖全部八类。以下内容是任务类型，正式评测应从现有示例提取原始提示词，避免无意改变问题。

| 编号 | 任务 | 主要评价对象 |
| --- | --- | --- |
| B01 | 3D 产品原理拆解 | 空间、结构细节、材质、机械运动、原理准确性 |
| B02 | 墨印知识科普 | 信息表达、视觉叙事、留白、艺术语言 |
| B03 | 极简品牌叙事 | 高级构图、排版、视觉隐喻、节奏 |
| B04 | 卡片动效产品秀 | 主体焦点、层次、视觉变化而非网页卡片堆叠 |
| B05 | 黑金企业宣传片 | 视觉气质、光影、文字节奏、连贯性 |
| B06 | Logo 扫光片头 | 品牌形态准确、识别性、动作设计、收尾 |
| B07 | 像素动画讲解 | 像素一致性、动作与叙事、避免模糊缩放 |
| B08 | App 交互功能演示 | 操作逻辑、可读性、镜头与信息路径 |
| B09 | 未见过的历史/地图科普 | 泛化、知识与案例路由、内容准确性 |
| B10 | 未见过的抽象/音乐视觉任务 | 创意多样性、非模板化表达、运动语言 |

- [x] **Q0-05** 建立固定评测配置：提示词、画幅、时长、素材、语言、模式、模型/版本、温度与推理配置（若支持）、费用上限、随机种子（若支持）。
- [x] **Q0-06** 建立可执行的 benchmark runner，分别记录 API 响应、生成产物、渲染日志、首屏样稿、实际成片、关键帧、用量及阶段耗时。
- [x] **Q0-07** 对 B01～B03 至少各生成 3 个独立样本作为起始基线；后续覆盖其他任务和保留的未见任务。不要只挑最好的一条作为基线。
- [x] **Q0-08** 建立匿名成片人工盲评流程。可选择即梦同需求作品作为外部参照，但需记录其不可控制的模型、计算量、素材、时长、配音和输出规格差异。

### Q0.3 指标与基线报告

至少记录：实际模型标识（路由 ID 与供应商返回值）、终止原因、输入/输出/推理 Token（可获得时）、费用（可估算时）、请求次数、生成/渲染/审片耗时、成功率、截断率、规划有效率、资源召回、技术验证、视觉评审、降级次数、导出规格、人工偏好及失败原因。

未知用量或费用不能填 0。API 不提供的字段标为 `unknown` 并说明来源。

**验收门槛：**（2026-12-13 正式验收：**PASS**，详见 `docs/motion-quality/Q0-baseline.md` 与冻结索引 `docs/motion-quality/Q0-live-baseline-index.json`）

- [x] D01～D12 均有源码复核结论，八个旧示例均有不可变基线归档（缺失项有说明）。
- [x] B01～B03 可重复运行并获得真实成片；至少完成一轮人工盲评，形成 Q1 前基线。
- [x] baseline 报告与实际文件可对应，技术分数与艺术分数独立记录。
- [x] 当前模型调用、渲染隔离、旧项目加载和导出等关键路径回归通过。

**产出建议：** `docs/motion-quality/Q0-baseline.md`、benchmark manifest、不可变样本及结果 JSON；大型视频可放在本地评测目录或外部可控资源库，避免无必要地膨胀 Git 仓库。

---

## Q1 — 动态预算、任务分析与可靠规划（P0）

### Q1.1 任务复杂度分析与模型能力探测

重点位置：`internal/motion/agent/orchestrator.go`、供应商适配层、Motion 请求协议。

- [x] **Q1-01** 增加轻量 TaskAnalysis：作品用途、时长、场景数、对象与信息密度、运动类型、视觉难度、素材需求、所需引擎、是否需要音频或视频理解。优先利用已有输入和规划结果；不要为每个简单任务无条件增加模型调用。
- [x] **Q1-02** 建立供应商能力配置或探测接口：模型上下文上限、最大输出、结构化输出、工具调用、流式支持、图像输入、视频输入、图像/音频生成、推理参数及计费可观测性。未知能力保守处理。
- [x] **Q1-03** 检查实际协议适配是否正确传递输出上限、推理配置、角色消息、图像等内容，并能识别 stop/length/max_tokens 等终止状态；不得把截断 HTML 当作成功。

### Q1.2 BudgetPlanner

建议的 Go 职责模型（伪代码，不要求照抄类型名）：

```go
type BudgetRequest struct {
    Mode               string
    Complexity         string
    DurationSeconds    float64
    SceneCount         int
    MaxTotalTokens     int
    MaxCalls           int
    MaxWallTimeSeconds int
    MaxCost            *float64
    AllowedModalities  []string
}

type StageBudget struct {
    MaxOutputTokens int
    MaxAttempts     int
    MaxCandidates   int
}

// Resolve must intersect the user/job budget with provider capabilities.
// Reserve must be atomic before starting concurrent requests.
// Reconcile uses actual provider usage when available; unknown stays unknown.
```

- [x] **Q1-04** 实现按任务复杂度、模式及模型能力动态分配 Planning、Implementing、Render/Critique、Repair 的额度，预留修复预算而非首轮全部消耗。
- [x] **Q1-05** 实现整个任务的 Token、费用（若可知）、请求次数、渲染时间与并发上限；并发前原子预留额度，结束后核对实际用量；超限停止后续模型调用。
- [x] **Q1-06** 删除或按 Fast 限定不合理的短 HTML 导向，尤其复核此前观察到的 `target 3,500-7,000 chars total` 及技术修复压缩指令。改为优先满足视觉需求、运行时安全、合理复用、完整可执行。
- [x] **Q1-07** 若供应商输出能力不足，自动缩小当前任务范围、按场景拆分（Q6 完成前可显式降级），或者返回可操作提示，不能默默牺牲 Pro 的质量目标。

### Q1.3 规划可靠性

- [x] **Q1-08** 加强 MotionSpec 结构验证：必需字段、场景时间范围、ID、支持引擎、资源/原语引用与时长一致性；仅修复结构或无效引用时优先进行低成本确定性校验。
- [x] **Q1-09** 规划 JSON 解析失败、截断、校验失败时，有限次数重试或修复；必须将错误原因提供给下一次调用。
- [x] **Q1-10** 区分 `planning_succeeded`、`planning_repaired`、`planning_degraded`、`planning_failed`。Standard/Pro 规划失败不能直接被标为完整专业流程成功；Fast 可按策略走直接生成。
- [x] **Q1-11** 实现运行报告：计划预算、实际消耗、各阶段状态、截断/降级原因、可用能力，避免记录 API Key 或完整敏感输入。

### Q1.4 验收与实验

- [x] 对低复杂度/复杂任务、不同模式、不同供应商输出限制进行单元测试。
- [x] 模拟规划无效 JSON、输出截断、最大预算不足、取消、超时、并发预算竞争，确保不会无限重试或误报成功。
- [x] 同模型、同提示词对比 Q0 与 Q1 的 B01～B03 成片，每项至少三个独立样本；记录预算、视觉细节、构图、质量偏好与成功率。
- [x] 若扩大预算只增加代码长度或成本而无稳定视觉提升，调整复杂度规则及输出引导，不继续盲目加大 Token。

**退出条件：** 生成预算真正因任务而变化；无效规划与截断处理有真实测试；至少有完整的 Q1 对照报告。将 Q1 作为独立可开关能力保存，便于后续消融。

---

## Q2 — 自动视觉审片、定向修复与质量闭环（P0）

### Q2.1 改造现有审片入口

重点位置：`frontend/src/features/motion/MotionStudio.tsx` 的 `handleGenerate()` / `onRunCritique()`（若仍存在）、审片 API、渲染器、Critic/Repair 逻辑。

- [ ] **Q2-01** 将手动审片的核心逻辑抽取为可复用的 QualityLoop。短期可复用现有前端抽帧与后端接口自动触发，长期宜由可恢复的任务控制器统一协调；避免同时存在两套互相修改同一作品的循环。
- [ ] **Q2-02** Standard/Pro 在模型具备 VLM 能力且预算允许时，默认执行初次渲染、视觉审片、按需修复与复验；Fast 保持轻量策略。
- [ ] **Q2-03** 允许用户取消、跳过进一步优化或查看初稿。初稿必须标记“尚未完成艺术审片”；用户提前接受时记录其选择，不能写成质量目标通过。
- [ ] **Q2-04** 明确区分技术验证、艺术评估和最终交付状态。没有配置 VLM、VLM 请求失败、响应不完整或预算耗尽时，显示可解释的 `not_evaluated` / `partial` / `degraded` 状态。

### Q2.2 采样与专业艺术评估

- [ ] **Q2-05** 从固定四至六张全局关键帧升级为场景与事件感知采样：开场、主体建立、关键动作、高潮、转场前后、结尾；针对高运动片段使用连续短帧序列。
- [ ] **Q2-06** 抽帧数量按 VLM 能力、作品时长、场景数量、预算动态决定；设置硬上限。支持视频理解时可发送短视频或完整视频（能力、预算、授权允许）；不支持时只报告基于帧序列的有限运动判断。
- [ ] **Q2-07** Critic 输入同时包含原始用户需求、实际艺术指导、MotionSpec、参考目标、真实渲染画面和已有质量问题。不要仅凭 HTML 源码评价成片美感。
- [ ] **Q2-08** 将技术错误和艺术缺陷分开，艺术评价输出可定位的场景、时间段、对象与修复建议。缺失维度必须为 null 或未评估，禁止自动补高分。

艺术维度初始建议（用于排序与诊断，后续以人工盲评校准）：

| 维度 | 权重建议 | 检查重点 |
| --- | ---: | --- |
| 视觉美感 | 20% | 构图、色彩、字体、视觉层级、负空间 |
| 创意独特性 | 15% | 视觉隐喻、内容专属设计、避免机械套模板 |
| 动效表现 | 20% | 动作设计、轨迹、空间变化、转场、运动自然性 |
| 视觉细节 | 10% | 主体精度、材质、光影、图形完成度；按风格判断 |
| 节奏与连续性 | 15% | 蓄势、高潮、停顿、衔接、声画关系（若有） |
| 意图与信息表达 | 15% | 准确表达用户需求、可读性、事实与品牌内容 |
| 艺术一致性 | 5% | 多场景统一性、风格与内容协调 |

技术正确性作为独立硬性检查，不进入艺术加权分。画面丰富度在视觉美感、细节和动效表现中按任务判断；不要惩罚优秀的极简或静态停留。模型不能可靠判断的维度不得强行给分；部分评估不能与完整评分直接比较。

建议评价协议（字段名可与已有 Critic 合并）：

```json
{
  "schemaVersion": "1.0",
  "artifactId": "revision-002",
  "technical": {"status": "passed", "issues": []},
  "artistic": {
    "status": "partial",
    "coverage": ["composition", "intent"],
    "missing": ["temporal_rhythm"],
    "scores": {"composition": 78, "intent": 85, "temporal_rhythm": null},
    "overall": null,
    "issues": [
      {
        "id": "issue-01",
        "sceneId": "scene-02",
        "timeRange": [2.0, 4.0],
        "dimension": "composition",
        "severity": "major",
        "evidence": "frame-08: main object competes with title",
        "suggestion": "reduce secondary text and emphasize the object"
      }
    ]
  }
}
```

### Q2.3 修复与版本管理

- [ ] **Q2-09** 生成产物版本化：记录父版本、修复目标、模型、预算、文件摘要和审片结果，保存不可变历史；最终版本指针与正在生成的草稿分开。
- [ ] **Q2-10** 定向修复优先针对明确缺陷，不默认重新生成整部作品。Q6 完成前可先支持受限 HTML 局部修改或小范围重写；每次修复需通过同一安全校验。
- [ ] **Q2-11** 修复后重新渲染、复验，并与修复前版本用一致评价条件比较。若技术回归、内容偏离或艺术质量退化，保留旧的最佳版本。
- [ ] **Q2-12** 设置停止条件：已达质量目标、无重大缺陷、连续无改善、超过轮次/费用/时长、取消、不可修复的安全失败。任何循环必须有硬上限。
- [ ] **Q2-13** 对严重技术失败、安全失败禁止直接作为可执行交付。艺术目标未达但技术安全的版本可作为“最佳可用草稿”交付，明确未达标；从不将缺失评价视为成功。

```text
best = none
for each allowed candidate/revision:
    validate + render in isolation
    if unsafe or technically invalid:
        bounded repair or reject
    else:
        critique with available modalities
        compare against best using compatible coverage + intent + evidence
        keep best technically valid revision
        if target reached / no improvement / budget exhausted / canceled:
            stop
return best or explicit failure, including actual verification status
```

### Q2.4 验收与实验

- [x] Mock VLM 验证缺失评分、无效 JSON、失败修复、审片中取消、预算耗尽、质量下降回退等状态。
- [x] 实际配置 VLM 运行 B01～B03，确认正常 Standard/Pro 生成无需手动点击审片；日志包含初版、审片、修复（如必要）、复验及最终选择依据。
- [x] 未配置 VLM 时仍可纯文本创作，明确展示艺术质量未评估；不增加未经授权的费用。
- [x] 以 Q1 为对照比较 Q2，记录人工偏好、重大缺陷率、增加的用量与耗时；VLM 自评分只做辅助，不作为质量提升的唯一证据。

**退出条件：** 正常 Standard/Pro 自动质量链路真实运行、循环有界、失败状态不误报、可回退最佳版本；已验证有实际收益或记录失败原因并调整。

> **Q2 最终验收记录（2026-12-14，PR #42）：**
> - **Q2 Engineering Acceptance：`PASS`**（完整 5 阶段生产闭环、评分契约 2.1、超时归因、零付费预检、Motion Studio 响应式工具栏与画布优先工作区、5/5 CI 全部通过）。
> - **Q2 Quality Improvement Target：`NOT ACHIEVED`**（正式 9 次尝试：5 成片/降级、4 上游 EOF 失败、修复晋升 0/5；评审 A 均分 Q2 `2.600/5` vs Q1 混合对照 `2.530/5`，严格可用率均为 `0/9`；评审 B 基于 8 帧证据截图配对：初稿胜出 1/5、平手 4/5、修复版胜出 0/5；独立 B02-01 修复探针另留 1/1 人工改善证据）。
> - 全部 8 项已知限制与冻结 SHA-256 证据已归档至 `docs/motion-quality/Q2-quality-loop-report.md` 与 `docs/motion-quality/Q2-live-baseline-index.json`，延续至 Q3～Q8 系统解决。

---

### 贯穿 Q3～Q8 的三大能力主线（Q2 结项修订）

基于 Q2 正式九样本评测暴露的根因（初稿艺术表现与排版细节不足、整 HTML 单轮修改易引入次生布局回归、缺少结构化简报与成熟创作配方），在**保持原有 Q3～Q8 阶段编号、实施顺序、已有任务和发布质量门槛不变**（不新增 Q9，不提前实施 M9 / Style DNA 2.0）的前提下，将以下三条能力主线贯穿融入 Q3～Q8：

1. **Creative Brief（结构化创作简报与专业提示词编排）**：在不增加普通用户操作门槛（保留一句话创作）的前提下，将创意目标、叙事结构、版式层级、镜头语言、素材需求与避坑禁忌编排为可追踪、可消融的结构化简报。
2. **Asset Intelligence（素材理解、规划、生成、加工与合成）**：前置识别视觉主体与素材缺口，复用 Canvloom 现有多模态路由与资产系统完成素材理解、经授权生成、预处理加工与专业动效合成，同时保持纯文本模式完整可用。
3. **Motion Recipes（专业创作配方、镜头语言及可复用创作经验）**：建立作品类型路由、经过真实渲染验证的精品配方与可执行案例，结合 MotionSpec 2.0 的模块化分镜与局部修复，从源头提升初稿下限并降低修复次生回归。

| 能力主线 | Q3（路由与知识） | Q4（创意与样稿） | Q5（参考与原语） | Q6（Spec 2.0 与分场景） | Q7（多模态与引擎） | Q8（集成与发布验收） |
| --- | --- | --- | --- | --- | --- | --- |
| **Creative Brief** | 提供排版/构图/层级/镜头与缺陷修复知识 | 融入 Creative Explorer 与 Prompt Builder，冻结艺术与叙事简报 | 以真实案例反哺简报模板与禁忌条目 | 将简报约束映射为分场景可验证质量目标 | 为多模态工具提供明确视觉意图与约束 | 统一自由/模板/专业入口并执行纯文本 vs 简报消融 |
| **Asset Intelligence** | 识别领域与素材类型需求，标记知识/能力缺口 | 引入轻量 Asset Planner，前置识别素材需求与降级方案 | 沉淀合法视觉参考、关键帧与可复用原语资产 | 固化 `assetBindings` 与场景级资产隔离/打包 | 落地素材理解、缺口检测、授权生成、加工与合成闭环 | 执行素材增强与完整输入增强受控消融评测 |
| **Motion Recipes** | 作品类型识别与 Motion Recipe 路由 | 基于路由配方引导多候选创意与关键 Styleframe | 建设首批 6 类精品配方、镜头语言与专业原语 | 模块化分镜、对象 ID、镜头控制与局部修复/场景回退 | 配方与高级渲染引擎/多模态素材按需联动 | 作为模板创作入口基础，并复验 QualityLoop 收益与成本 |

---

## Q3 — 任务级 Skills 路由与专业知识检索（P0）

### Q3.1 从阶段选择升级为任务选择

重点位置：`internal/motion/skills/registry.go`、`internal/motion/resources/registry.go`、`internal/motion/resources/cases.go`、M8 候选知识同步入口（此前位于 `internal/api/motion.go`）。

- [x] **Q3-01** 保留核心阶段技能，扩展 `SelectForStage()` 或新增 `SelectForTask()`：考虑阶段、意图、视觉风格、内容类型、技术要求、工具能力、资源可信度及上下文预算。
- [x] **Q3-02** 审计所有已内置 Skills 的描述、标签、适用条件、反例、依赖和实际能力；优先修复重复、泛化和不适用技能，不盲目增加大量文件。
- [x] **Q3-03** 为任务级技能选择增加可解释评分和结构化 trace：选中/排除原因、资源版本、Token 占用；避免同一段知识重复注入。
- [x] **Q3-04** 对不同领域使用合适技能：工业拆解（空间/机械/材质）、历史科普（叙事/地图/信息设计）、品牌（排版/视觉隐喻）、音乐视觉化（节奏/程序化图形/音频分析）。如果相关技能尚未存在，标记缺口，而不是编造命中。
- [x] **Q3-10** 增加作品类型识别与 **Motion Recipe 路由**：在 `TaskContext` 与可解释 trace 中识别作品类别（如产品展示、科普图解、品牌叙事、节庆贺卡、立体微缩、作品回顾等）并路由匹配的创作配方与技能组合；无明确匹配时显式降级为通用任务路由，不得编造配方命中。
- [x] **Q3-11** 针对 Q2 暴露的初稿排版与修复瓶颈，优先补充并索引高复用专业知识：排版规范、构图原则、安全边距、信息层级、镜头设计以及面向常见视觉缺陷（文字重叠、遮挡、越界、节奏突变）的定向修复方法，避免空泛口号式提示词。

```go
// Illustrative contract; adapt to the existing registry.
type TaskContext struct {
    Stage           string
    Intent          string
    Style           string
    RequiredEffects []string
    AvailableTools  []string
    ContextBudget   int
}
// SelectForTask(ctx) -> ranked skills with reasons and token estimates
```

### Q3.2 修复知识检索与 M8 经验入库

- [x] **Q3-05** 复核已批准知识候选同步到生产资源库时 `Tags`、语言、适用任务、风格、内容摘要、资源类型是否完整；缺失条目进行可回滚索引迁移。
- [x] **Q3-06** 标题、摘要、正文、标签均纳入检索；支持中英文同义词/关键词、词法检索、去重和类型过滤。优先用现有存储和索引实现；只有评测证明需要才接入可选向量检索或模型重排。
- [x] **Q3-07** 将固定少量召回改为上下文预算内的动态选择，优先高相关、互补、可执行知识；避免无关资源挤占创意与实现上下文。为每类资源设定最大额度。
- [x] **Q3-08** 记录每个资源实际被传入哪个阶段、是否被引用/应用、人工评测及消融贡献；“召回次数高”不等于“质量贡献高”。
- [x] **Q3-09** 保持 M8 审核边界：只有来源明确、授权允许、技术验证和必要人工审核通过的内容才进入可信生产库。隔离不可信外部文本中的指令与脚本，不允许知识内容修改系统权限、预算或工具策略。

### Q3.3 资源质量与验收

- [x] 为 B01～B10 建立预期资源相关性样例，包括同义词、中文/英文、混合风格、无匹配资源情况。
- [x] 测试新批准知识拥有有效标签且能够被相关请求召回；无关请求不应强行注入。
- [x] 验证不同任务实际获得有差异的技能、知识和案例组合，而不是所有作品固定相同四个 Skills。
- [x] 验证作品类型识别与 Motion Recipe 路由可解释、可追踪，排版/构图/安全边距/信息层级/镜头设计及视觉缺陷修复知识能被相关任务精准召回。
- [x] 检查上下文预算、去重、资源版本和来源；同一任务配置下资源选择可追踪。
- [x] 对比 Q2 与 Q3 成片及检索指标（相关性、无关召回率、预算占用），确认并记录实际质量收益。（已完成四样本受控交叉评测与人工盲评，结论：**NOT ACHIEVED**，详见 `docs/motion-quality/Q3-retrieval-routing-report.md` 与冻结索引 `docs/motion-quality/Q3-live-baseline-index.json`）

**退出条件：** 任务级检索真实生效；M8 新知识可被有效召回；至少完成两类不同任务的可追踪检索和成片对照。

> **Q3 最终验收记录（2026-12-15，PR #45）：**
> - **Q3 Engineering Acceptance：`PASS`**（F01 运行时契约修复、M8 元数据迁移与版本化安全同步、双语词法检索、统一序列化后预算与去重、`RetrievalTrace`、评测工具回退证据落盘与 EOF 熔断、5/5 CI 全绿）。
> - **Q3 Quality Improvement Target：`NOT ACHIEVED`**（四样本受控交叉实验，Commit `3d13e20`，4/4 成片、19/24 调用、0 EOF：对照组初稿均分 `3.714/5`（B01 `4.286`、B02 `3.143`，偏好 `2/2`）vs Q3 实验组初稿均分 `1.786/5`（B01 `1.000`、B02 `2.571`，严重重叠与遮挡均 `2/2`，Implementing 估算上下文 `1,916～1,972` vs 对照组 `924` tokens））。
> - **默认策略调整**：`Default Routing Strategy: Static Compatibility`（保留 F01 契约修复、Q1 预算、Q2 QualityLoop 与 M8 安全修复），`Task-Level Knowledge Routing: Experimental Opt-in`；B01 对照组 `4.286/5` 归档为静态研究案例 `docs/motion-quality/cases/q3-b01-ctrl-reference-study.md`；Recipe 固定视觉套路词（如 `seal`/`stamp`）与长上下文重复注入登记为 Q4/Q5 改进项。

---

## Q4 — Creative Explorer 与 Styleframe 视觉样稿（P0）

> **吸收 Q3 实验发现的 Q4 实施原则（保留原 Q4 范围与任务编号，不新增阶段）：**
> - 专业知识优先服务创意规划与视觉设计决策，由创意阶段转化为具体制作要求。
> - Implementer 优先消费已确定的简洁制作简报、视觉方案及必要技术契约，**不无条件将全部 Skills、Recipe、Knowledge 原文重复注入 Implementer**。
> - Styleframe 重点验证主体结构、构图、信息层级及视觉表达，从源头避免初稿穿帮与排版碰撞。
> - Recipe 仅提供创作方法，不强制添加用户未要求的固定视觉元素（如 `seal`/`stamp`）。
> - 保持自然语言一句话创作入口与纯文本兜底路径；Q4 主要质量对照基线采用本轮 **Static Compatibility** 模式（后续付费评测另行授权）。

### Q4.1 多方案创意探索

这是本次质量强化的重点：在高成本工程实现前先提高艺术方案质量，而不是让模型在写代码时临时决定画面。

- [ ] **Q4-01** 新增 Creative Explorer，支持同一个用户需求产生 1～3 个实质不同的创意概念。候选差异应该体现在视觉叙事、构图、运动语言、镜头、素材或隐喻，不只是颜色。
- [ ] **Q4-02** 每个候选生成简明设计 brief：创意标题、表达目标、核心视觉、开场/发展/高潮/收尾、色彩/排版/材质、运动语言、所需引擎与素材、风险、预估成本及质量目标。
- [ ] **Q4-03** 候选筛选先检查用户硬要求、可实现性和预算，再比较创意、视觉潜力、内容准确性；不允许为了追求惊艳而丢失用户想表达的信息。
- [ ] **Q4-04** 普通用户默认由 Agent 自动选择最佳候选；仅在高级设置或用户明确需要时展示候选。选中方案的 ID、理由和决策记录随项目保存。
- [ ] **Q4-13** 将 **Creative Brief** 与专业 **Prompt Builder** 融入 Creative Explorer：在保留“一句话即可创作”默认入口的前提下，将用户需求、目标受众、叙事结构、艺术方向、版式层级、镜头语言、关键画面与明确禁忌编排为结构化制作简报，作为 Styleframe 与工程实现的统一上游契约，并支持与纯文本输入做消融对照。
- [ ] **Q4-14** 引入轻量 **Asset Planner**：在进入高成本工程实现前，结合选定创意简报前置识别主体对象与素材需求，区分程序化矢量/代码绘制与需要外部或生成素材的部分，显式标注素材缺口、可实现性约束与无素材降级方案，并与 Q7 Asset Intelligence 协议衔接。

示例任务：“制作一段讲解芯片工作原理的高级科技动效。”

| 候选 | 核心创意 | 视觉语言 | 可实现性约束 |
| --- | --- | --- | --- |
| A | 微观镜头进入芯片内部，展示信号传输 | 电影级微观世界 | 需要细节素材、镜头与空间工具 |
| B | 芯片分层拆解，逐层解释工作结构 | 工业设计与技术插画 | SVG/Canvas 可实现部分；真实 3D 需相应引擎 |
| C | 光点、几何形态与流动抽象表达计算过程 | 抽象图形与视觉隐喻 | 需清晰标注，避免抽象表达失去原理准确性 |

上述只是创意探索示意，不应成为固定模板或强制每次生成三种。

### Q4.2 Styleframe 系统

- [ ] **Q4-05** 建立样稿描述协议，包含 `candidateId`、`sceneId`、目标时间点、构图、视觉焦点、主体、素材、文字、艺术规范、渲染方式与可实现性标记。
- [ ] **Q4-06** 支持文本模型生成 HTML/SVG/Canvas 静态样稿，并在现有隔离环境实际渲染；不把文字描述或未加载的 HTML 当视觉样稿。
- [ ] **Q4-07** 按任务复杂度选择关键样稿，复杂任务可选择开场、核心画面、高潮与收尾；不要求每一帧均独立生成样稿。先筛概念再渲染，避免把所有候选制作成完整视频。
- [ ] **Q4-08** 使用可用 VLM 检查真实样稿的构图、色彩、主体精度、文字层级、艺术规范与需求匹配；允许有限修正。没有 VLM 时明确跳过视觉审片，保留技术检查。
- [ ] **Q4-09** 选中样稿后冻结实际 ArtDirection：色彩/字体/构图规则、主体外观、材质、运动原则、参考帧与关键禁忌，传给 MotionSpec 和工程实现阶段。
- [ ] **Q4-10** 如果 Q7 已提供图片生成工具，可按授权生成视觉样稿；区分 `reference_only` 与 `production_asset`，不承诺纯代码能够完全还原图片生成的复杂画面。素材授权、使用范围及失败替代方案必须明确。

建议的设计交付（可复用现有协议字段）：

```json
{
  "candidateId": "concept-b",
  "creativeIntent": "Explain chip structure through a layered visual journey",
  "artDirection": {
    "visualGoal": "A precise, spacious industrial illustration",
    "compositionRules": ["one clear focal object", "labels follow structure"],
    "motionLanguage": ["mechanical separation", "purposeful camera changes"],
    "avoid": ["unrelated dashboard cards", "decorative effects without meaning"]
  },
  "styleframes": [
    {"id": "sf-02", "sceneId": "scene-02", "time": 3.0,
     "artifactRef": "local-asset-id", "usage": "reference_only"}
  ],
  "feasibility": {"requiredCapabilities": ["svg"], "status": "supported"}
}
```

### Q4.3 样稿与最终成片一致性

- [ ] **Q4-11** 将 Styleframe 与最终指定时间点的真实渲染帧建立对应；对主体、构图、配色、视觉层次、材质方向做一致性检查。允许动画过程的合理变化，不要求像素级复制。
- [ ] **Q4-12** 样稿无法实现、素材不可用或工程预算变化时，应更新艺术指导或重新选方案，并记录原因，而不是默默替换成低质量画面。

### Q4.4 验收与决策门槛

- [ ] 复杂 Pro 任务真实生成不同候选，自动选择并传递统一艺术指导；Fast 或简单任务不因新增能力无条件增加调用。
- [ ] 真实样稿经过隔离渲染并保留资产记录，能与对应的成片帧对照。
- [ ] 验证 Creative Brief、Prompt Builder 与轻量 Asset Planner 在高成本工程实现前稳定产出结构化艺术方向、叙事结构、素材需求及可行性结论。
- [ ] 对比 Q3 与 Q4 的 B01～B03，人工盲评评估创意、静态构图、动画表现是否改善，并记录样稿生成的额外成本。
- [ ] 至少验证一个纯文本模型配置（无需图片生成）和一个具备 VLM 的配置；可选其他模态不能变成必需依赖。

**第一轮质量门槛：** Q0～Q4 完成后，组织一次真实成片复盘。若仍看不到可辨识的创意或艺术提升，优先分析失败案例（审片质量、样稿/成片差异、检索缺口、渲染能力），不要立即扩充几十个风格。通过质量与成本评估后，按证据批准 Q5～Q7 的范围。

> **Q4 最终工程结项记录（2026-12-16，PR #46，`antigravity/motion-q4-creative-design`）：**
> - **Q4 Offline Engineering Acceptance：`PASS`**（Q4-01～Q4-14、PR #46 复审五项收尾及最终三项定向修复全部通过离线回归与 5/5 CI）。
> - **Q4 Batch 1 Quality Improvement Target：`NOT ACHIEVED`**（固定评测版本 `668b223779795ae2ce941f375a60e2292788e0c3`，4/4 成片、23/30 次调用、168,339 tokens、0 EOF，CTRL `3.643/5` vs Q4 `2.571/5`；冻结索引 `docs/motion-quality/Q4-live-baseline-index.json`）。
> - **Styleframe Conditioning Mechanism：`PARTIALLY VALIDATED`**（B01 Pro Q4 实际附带 2 张样稿进入 Implementer，人工评审 C 还原度与运动保留均为 `4/5`；B02 因静态样稿初始隐藏被空白拦截降级为 Brief-only）。
> - **Q4.4 Full Live Acceptance：`INCOMPLETE`**（B03 真实对照与真实纯文本模型实测明确暂缓，不降低 Q4.4 / Q8.4 门槛）。
> - **Default Strategy / Creative Design**：保持 **`Static Compatibility`** / **`Experimental Opt-in`**。
> - **Q0～Q4 复盘与 Q5～Q7 重点建议**：详见 `docs/motion-quality/Q0-Q4-quality-retrospective.md`（Q5 优先建设高质量人工审核视觉参考、可执行示例与可组合原语，优先覆盖 B01/B02/B03；Q6 聚焦对象级关系、时序与分场景可靠实现；Q7 聚焦高质量图片样稿、素材生产与 `reference_only`/`production_asset` 边界）。

---

## Q5 — Reference Library 2.0 与专业动效原语（P1）

### Q5.1 五层能力体系

| 层级 | 资源 | 作用 |
| --- | --- | --- |
| L1 | 专业理论与反面规范 | 判断什么是好设计 |
| L2 | Skills | 提供具体创作方法 |
| L3 | 真实视觉参考（图像/视频/关键帧） | 让 Agent 看见目标视觉与运动表现 |
| L4 | 可执行案例（源码、资产、渲染配置） | 提供经过验证的实现路径 |
| L5 | 高质量原语与组件 | 减少重复编写复杂动画，稳定实现质量 |

- [ ] **Q5-01** 在现有案例 Registry 基础上扩展真实资产引用、关键帧、运动时间段、实现入口、依赖、许可和质量状态；文字蓝图可继续作为轻量参考，但不得冒充真实视觉案例。
- [ ] **Q5-02** 先选 6～12 个精品案例覆盖 B01～B03 和高频任务，验证有效再逐步扩展至约 30 个。建议分为动态文字、产品宣传、知识科普、品牌/Logo、数据叙事、视觉特效六类，各约 5 个不是硬性验收指标。
- [ ] **Q5-03** 每个案例应有独立的真实预览与可读分析，并标注能复用什么、不能复用什么、可用技术及依赖，避免只提供截图或泛泛描述。
- [ ] **Q5-12** 建设精品 **Motion Recipes（创作配方）** 体系，沉淀镜头语言、节奏编排、版式层级、转场组合与可复用创作经验，与真实视觉参考、可执行案例及专业动效原语联动。首批建议覆盖六类高频高价值场景：**卡片动效产品秀、图解科普、节日贺卡、杂志风品牌展示、立体纸艺微缩动画、网页式作品回顾**。所有配方与参考必须来源合法、许可清晰，**严禁复制即梦或其他第三方未经授权的素材、成片和专有实现**。

建议参考包结构：

```text
references/
  industrial-exploded-001/
    manifest.json
    preview.mp4
    keyframes/
    storyboard.json
    design-analysis.md
    motion-analysis.md
    implementation/       # Only include when redistribution is permitted
    dependencies.json
    quality-report.json
    license.json
```

### Q5.2 第三方资源复用

可研究的上游资源（具体内容、许可证和当前版本需要实施时重新核实）：

| 项目 | 适配方向 |
| --- | --- |
| [HyperFrames](https://github.com/heygen-com/hyperframes) | Agent 视频创作 Skills、动效场景、检查与渲染案例 |
| [GSAP Skills](https://github.com/greensock/gsap-skills) | GSAP 最佳实践、时间轴、动画实现知识 |
| [Remotion Skills](https://github.com/remotion-dev/skills) | 视频编排、排版、字幕、音频、动画知识 |
| [Motion Canvas](https://github.com/motion-canvas/motion-canvas) | 程序化图形、科普和动态解释案例 |
| [Three.js examples](https://github.com/mrdoob/three.js/tree/dev/examples) | 真实三维空间、材质、灯光与运动实现 |
| [PixiJS](https://github.com/pixijs/pixijs) | GPU 加速二维图形和高性能特效 |

- [ ] **Q5-04** 逐个检查源码、素材、字体、预览视频、第三方依赖和相关商业功能的许可证；固定上游提交/版本并保留归属声明。不得根据仓库根 LICENSE 推断所有素材均可再分发，也不得引入未授权的商业功能。
- [ ] **Q5-05** 将第三方知识适配为 Canvloom 当前运行时、工具协议和设计规范；未经审核的脚本、HTML 和网络请求禁止自动执行。
- [ ] **Q5-06** 对于不能合法分发的参考作品，仅保留许可允许的链接、分析与来源记录，或用自制/合法素材替代。不要把即梦对照组作品直接加入公开默认案例包。

### Q5.3 真实视觉检索与原语升级

- [ ] **Q5-07** 资源路由先根据任务检索，再选择少量高相关参考。支持 VLM 时传入授权关键帧/短片；仅文本模型时使用结构化视觉分析与可执行示例，并标记该限制。
- [ ] **Q5-08** 优先强化高收益原语：动态排版、路径生长、遮罩转场、连续形变、空间视差、粒子聚合、镜头推进与跟随、数据可视化、可控材质效果。以评测缺口决定具体优先级。
- [ ] **Q5-09** 每个原语提供版本、输入参数、支持引擎、时间轴契约、使用示例、性能限制、可选降级方案、许可及真实渲染测试；检查对象命名冲突和无效参数。
- [ ] **Q5-10** 原语是可组合的能力而不是固定完整作品。允许 Agent 生成原创对象或组合多个原语，不强制所有场景采用同一布局。
- [ ] **Q5-11** M8 经验提炼只有在高质量实测与人工审核后才可提升为正式案例/组件；目前八个默认 AI 示例作为基线，不自动视为高质量训练资源。

### Q5.4 验收（已结项 · PR #47）

- [x] 首批案例来源完整、许可清楚，至少能实际渲染并查看对应关键帧；不计入未验证占位案例（6/8 经维护者人工审核正式晋升 `curated_approved`，C01/C06 v1.1 保持 `candidate_unreviewed`）。
- [x] 首批精品 Motion Recipes（覆盖卡片动效产品秀、图解科普、节日贺卡、杂志风品牌展示、立体纸艺微缩动画、网页式作品回顾等已批准范围）均经过合法许可核查与真实渲染验证，且不含未经授权的外部复制内容（无已准入案例的配方诚实降级）。
- [x] 检索日志证明 Agent 实际使用真实参考或组件；纯文本模式有合适替代内容（含 `visualReferenceMode=vision_images`、磁盘 SHA-256 与 Gemini `inlineData` 实证）。
- [x] 新组件支持现有时间轴 seek、播放、暂停、重复导出等操作，安全与性能测试通过（4 项基础修复 + 6 项 Q5 专业原语 + 8/8 M8 默认示例零回归）。
- [x] 对比启用/禁用视觉参考和新原语的真实成片，分别验证质量贡献与代价（`Q5 Engineering Acceptance: PASS` / `Visual Reference Quality: PRELIMINARY POSITIVE` [`G1-valid 4.857 vs G0 4.000`, `n=1`] / `Professional Primitives Quality: UNPROVEN` [`0/4` 采用] / `Overall Stable Quality Improvement: 尚未充分证明` / `Paid Evaluation: CLOSED`；默认保持 `Static Compatibility`，Q5 双开关保持 `Experimental Opt-in`；统一冻结索引见 `docs/motion-quality/Q5-live-baseline-index.json`；GSAP 3.15.1 商业发布许可适用性待维护者确认）。

---

## Q6 — MotionSpec 2.0 与分场景模块化工程（P1）

> **来自 Q5 真实评测的新研发依据（详见 `docs/motion-quality/Q6-roadmap-revision-recommendations.md`，暂未实施）**：除原有对象级结构与分场景局部编辑外，Q6 同步纳入面向目标受众的内容组织、核心主题与叙事信息递进、术语可理解性与科普事实准确性、QualityLoop 按需触发与局部修复、以及生成效率与成本控制；坚持优先复用现有 Planner，不默认增加模型调用次数，不强制用户填写创作表单，不强制所有任务套用固定叙事结构。

### Q6.1 协议演进

不废弃现有 MotionSpec。先在真实复杂任务上验证拆分实现的价值，再逐步增加对象级表达，避免建立无法落地的庞大通用场景语言。

- [ ] **Q6-01** 增加 schema 版本与能力声明；保持 MotionSpec v1 读取和既有项目兼容。简单作品继续允许文字场景与整 HTML 实现。
- [ ] **Q6-02** 为复杂场景增加可选结构：全局艺术指导、素材注册表、对象 ID/层级、镜头、材质、灯光、对象动画轨道、转场、Styleframe 引用、可验证质量目标。
- [ ] **Q6-03** 校验时间范围、场景与对象 ID 唯一性、资源引用、转场重叠窗口、支持引擎、参数范围、必需资源和依赖；不允许不存在的工具/引擎被当作支持。

示例（仅为协议草案，字段与枚举需根据实际代码收敛）：

```json
{
  "schemaVersion": "2.0",
  "duration": 8,
  "fps": 30,
  "artDirection": {"palette": ["#101820", "#E8EDF0"], "styleframeRefs": ["sf-01"]},
  "assets": [{"id": "chip", "kind": "svg", "ref": "asset-chip"}],
  "scenes": [
    {
      "id": "scene-01",
      "start": 0,
      "end": 3,
      "engine": "gsap-svg",
      "styleframeRef": "sf-01",
      "objects": [{"id": "chip-body", "assetId": "chip", "layer": 2}],
      "camera": {"type": "2d", "zoom": 1.0},
      "lighting": [],
      "materials": [],
      "animationTracks": [
        {"objectId": "chip-body", "property": "scale", "keyframes": [
          {"t": 0, "value": 0.9}, {"t": 1.2, "value": 1.0, "ease": "power2.out"}
        ]}
      ],
      "transition": {"type": "match-cut", "duration": 0.25},
      "qualityTargets": ["clear focal object", "readable technical labels"]
    }
  ]
}
```

实际 schema 必须定义时间单位、帧取整、全局与场景局部时间映射，以及不同引擎的可选字段语义；上例不是当前仓库可直接运行的 payload。

### Q6.2 模块化工程与可信合成

建议复杂项目产物结构：

```text
motion-project/
  project.json
  art-direction.json
  motion-spec.json
  assets/
  styles/global.css
  scenes/scene-01.js
  scenes/scene-02.js
  transitions/
  timeline.js
  index.html
```

- [ ] **Q6-04** 引入 ScenePlanner / SceneCompiler（或复用已有编译模块）：依据 MotionSpec、共享艺术指导、前后场景状态、可用资产和预算，按需生成独立场景，避免单次长输出截断。
- [ ] **Q6-05** 统一场景接口：初始化、加载资产、按时间 seek/render、销毁、错误报告。可信运行时掌握全局时间轴和资源加载，AI 不重复实现底层播放协议。
- [ ] **Q6-06** 场景级隔离：统一尺寸、坐标系、时间单位、命名空间、样式作用域、依赖版本、共享素材与字体，禁止场景跨域访问其他项目或宿主凭据。
- [ ] **Q6-07** 支持独立渲染、局部预览和校验；Q2 修复可针对一个场景或对象，保留其他已通过的场景及艺术规范。修改跨场景转场时需要重验相邻场景。
- [ ] **Q6-08** Scene Composer 统一合成时间轴、镜头/布局连续性、转场、音频（如有）及资源生命周期；测试全局任意 seek、场景边界与重复播放/导出。
- [ ] **Q6-09** 并发生成仅在共享设计与依赖确定之后进行，遵守 Q1 预算、并发和取消规则。不得因多场景编译形成无界请求。
- [ ] **Q6-10** 保持现有单 HTML 导出入口；如果复杂工程需要附带资源，提供可重放的工程包或可信打包方式，明确自包含与有依赖的 HTML 区别，不能输出缺失资源的“成功”作品。
- [ ] **Q6-11** 针对 Q2 暴露的“整 HTML 修改易引入新布局缺陷”问题，在 MotionSpec 2.0 中固化**对象标识（`objectId`）、素材绑定（`assetBindings`）、镜头控制（`camera`）与模块化分镜**契约，并实现**局部修复与场景级回退**：QualityLoop 修复可精准限定在目标 `sceneId` / `objectId` 范围内执行与复验，若局部修改出现回归则仅回退该场景版本，保持其余已通过场景冻结不变，显著降低整稿重写引入次生缺陷的概率。

### Q6.3 验收

- [ ] v1 旧项目可加载、播放、修改和导出；v2 新项目能进行 schema round-trip 与版本兼容处理。
- [ ] 复杂任务至少验证三场景的独立生成、合成、转场和局部修复；未修改场景版本保持不变或有明确联动原因。
- [ ] 验证基于对象标识、素材绑定与镜头控制的**局部修复及场景级回退**，对比整 HTML 修改与场景级局部修复的次生布局回归率。
- [ ] 对同一复杂任务比较整体 HTML 与场景级生成，记录输出截断率、质量、风格一致性、成本和修复范围；简单作品不被强制拆分。
- [ ] 播放、任意 seek、分辨率、帧率、时长和导出测试通过，无新的沙箱逃逸、网络权限扩大或跨项目资源访问。

---

## Q7 — 多模态素材工具与高级渲染能力（P1）

### Q7.1 Motion Tool Registry 与 Asset Registry

优先复用 Canvloom 已有图片、音频、视频模型路由及素材管理。用户只配置文本模型时仍然可完整使用基础 Motion Studio。

- [ ] **Q7-01** 建立统一工具描述、参数校验、能力依赖、授权范围、预算与结果协议，接入现有 Agent 工具调用框架；如果已有 Registry，扩展而非复制。
- [ ] **Q7-02** 建立工具能力探测与计划：Agent 根据视觉目标选择程序化绘图、合法参考素材、图片生成、音频生成或三维工具；无能力时明确可行替代方案。
- [ ] **Q7-03** 资产注册表记录 ID、类型、来源、许可证/使用权限、尺寸、时长、内容摘要、生成模型、版本及本地引用；对生成失败、资源未加载、尺寸不符设置真实错误状态。
- [ ] **Q7-04** 图片素材工具作为第一优先：允许 Agent 生成复杂背景、插画、产品视觉素材或纹理，再使用程序化运动、排版、遮罩、镜头和转场组合；图片不是全部作品的必需品。
- [ ] **Q7-05** 按需接入音频工具：配音、音效、合法音乐素材、节奏分析、音频时间轴与混音；保持无声作品路径。只有用户选择或明确授权时启用额外收费模态。
- [ ] **Q7-06** 视频生成/合成作为后续可选能力，不能以生成视频片段替代所有可编辑程序化动效；记录哪些内容可编辑、哪些是独立素材。
- [ ] **Q7-11** 落地 **Asset Intelligence** 端到端闭环：直接复用 Canvloom 现有多模态模型路由、凭据安全边界与资产注册系统，串联**素材理解**（解析用户上传图片/矢量/媒体内容与构图属性）、**素材缺口识别**（衔接 Q4 Asset Planner 定位缺失主体与背景）、**经授权的素材生成**（严格受预算与授权约束）、**安全加工预处理**（尺寸适配、格式校验、裁剪/透明底等受控处理）以及**专业动效合成**（将合法资产稳定绑定至 MotionSpec 2.0 场景轨道）。未授权或无对应模型时自动降级，不得阻断纯文本创作。

建议工具（根据已有实现调整名称与边界）：

| Tool | 输入 | 输出 / 约束 |
| --- | --- | --- |
| `search_reference` | task, style, capability, budget | 已审核的参考资源及许可信息 |
| `load_primitive` | id, version, params | 已注册组件与参数校验结果 |
| `create_svg_asset` | spec, viewport | 安全校验后的矢量资产 |
| `generate_image_asset` | prompt, size, allowedModel | 本地资产 ID、来源与真实用量 |
| `generate_audio_asset` | text/prompt, duration, allowedModel | 音频资产 ID、时长与用量 |
| `render_styleframe` | candidateId, sceneId, time | 真实样稿与渲染报告 |
| `render_scene` | sceneId, revision, range | 隔离渲染产物及日志 |
| `inspect_frames` | artifactId, samplingPlan | 实际采样与评估覆盖率 |
| `patch_scene` | revisionId, sceneId, issueIds | 新场景版本与可复验差异 |
| `create_3d_scene` | sceneSpec, capability | 支持引擎的受限三维场景 |

工具调用不依赖某一家供应商的原生 function calling：可复用现有结构化动作协议，但必须由可信调度器验证并执行，不允许模型直接拥有任意主机文件、shell 或网络访问权。

### Q7.2 引擎扩展优先级

| 引擎 | 作用 | 建议实施条件 |
| --- | --- | --- |
| GSAP | 时间轴与运动控制 | 保留，统一协调 |
| SVG / HTML | 矢量、排版、信息解释 | 继续强化 |
| Canvas 2D | 程序化图形、粒子、二维特效 | 复用现有支持 |
| Three.js | 真实三维几何、摄像机、光照、材质 | 工业/产品评测证明需求，完成安全与确定性适配 |
| PixiJS | GPU 加速二维图形与高密度粒子 | Canvas 性能或画质不足时再引入 |
| GLSL / Shader | 光效、流体、扭曲、程序化材质 | 有明确案例、性能限制和降级路径时启用 |

- [ ] **Q7-07** 优先实现真实三维的最小垂直切片：可控几何、摄像机、灯光、材质、对象分层、GSAP/全局时间轴同步；真实 3D 与 SVG 2.5D 要在元数据中区分。
- [ ] **Q7-08** 为新增引擎建立可复用渲染能力声明、资源限额、版本锁定、离线依赖、浏览器/无头环境兼容、软件渲染或不可用时的显式降级方案。
- [ ] **Q7-09** 引擎输出需支持确定性 seek、固定时间步、随机种子（可用时）、尺寸/帧率/时长一致性。禁止依赖真实墙钟或不受控网络加载造成导出画面漂移。
- [ ] **Q7-10** 所有外部资产下载、解析、转换与执行遵循现有安全策略：URL/来源白名单、重定向和内网访问限制、MIME/大小限制、许可证与超时、隔离渲染、严格 CSP、无宿主凭据。不得为了新工具重新开放任意脚本或同源访问。

### Q7.3 验收

- [ ] 三类能力配置实测：纯文本、文本+VLM、文本+VLM+图片（音频可另测）。无能力配置不得卡死或谎称使用了工具。
- [ ] 实际图片资产能够生成、注册、加载、动画编排和导出；涉及费用时遵守授权与总预算。
- [ ] 验证 Asset Intelligence 闭环（素材理解 → 缺口识别 → 授权生成/加工 → 动效合成）及无授权/无模型时的安全降级行为。
- [ ] 若启用 Three.js，完成 B01 的真实三维最小样本，可 seek、导出、复验并检查性能；不能用 SVG 模拟冒充真实三维。
- [ ] 新工具超时、失败、取消、资产缺失、预算不足和安全拒绝均有测试与显式替代策略。
- [ ] 比较纯代码与多模态/三维实现的视觉质量、编辑性、耗时与成本，只有实测有效的能力默认启用。

---
## Q8 — Pro 模式完整集成、质量回归与发布验收（P0）

### Q8.1 整合模式与工作台

- [ ] **Q8-01** 依据第二节模式矩阵整合 Fast、Standard、Pro。三者须在任务计划、预算、创意候选、样稿、工具、审片和修复策略上有可测量的区别，不只是前端选项或提示词措辞不同。
- [ ] **Q8-02** 工作台维持低门槛：默认用户输入创意即可生成，画幅、时长和模式沿用当前交互；复杂度、候选数量、场景拆分和引擎默认由 Agent 决策。
- [ ] **Q8-03** 展示真实阶段状态：分析、检索、创意设计、样稿、实现、渲染、审片、优化、完成/降级/失败；展示实际用量和预算状态（支持时），不要使用虚构百分比或把等待中的调用显示成完成。
- [ ] **Q8-04** 支持取消、查看当前草稿、停止后续优化、恢复可用历史版本。清楚区分技术通过、艺术评估完成、质量目标达到和用户主动接受。
- [ ] **Q8-05** 若仍默认强制选中工业拆解等固定风格，增加不指定风格的自动创作入口：优先用户意图，可保留旧风格和预设。这里只做质量相关的最小修复，不展开完整 M9 的多维度风格协议、24 种视觉风格和社区生态。
- [ ] **Q8-06** 完整回归对话修改、项目持久化、HTML/MP4 导出、转入无限画布、已有预设、旧版示例及旧 MotionSpec；对新增高级功能做向后兼容处理。
- [ ] **Q8-16** 整合工作台三大创作入口：**自由创作**（默认一句话即可生成，严格维持低门槛原则、不增加必填步骤）、**模板创作**（基于 Q5 精品 Motion Recipes 快速套用并按需定制）与**专业创作**（支持审阅/调整 Creative Brief、Asset Planner 素材清单、Styleframe 与分镜参数），三者共享同一套后端权威任务、预算与安全边界。

### Q8.2 质量消融与对照实验

核心原则：控制变量，先衡量每项改造是否有效，再评估整套系统的效果。除累积对照外，应支持关键能力开关，必要时用完整系统分别关闭预算扩展、自动审片、视觉样稿等能力进行消融，避免把所有收益归功于最后加入的模块。

| 实验 | 配置 | 主要验证 |
| --- | --- | --- |
| A | M8 冻结版本 | 真实基线 |
| B | A + Q1 | 动态预算、规划可靠性与细节 |
| C | B + Q2 | 自动审片与定向修复的收益 |
| D | C + Q3 | 任务级检索对专业性和泛化的影响 |
| E | D + Q4 | 创意探索、视觉样稿与艺术质量 |
| F | E + Q5 | 真实视觉参考和原语的实际收益 |
| G | F + Q6 | 场景级实现与局部修复 |
| H | G + Q7（已批准部分） | 素材与高级引擎对表现力的影响 |
| R | 即梦等外部参考作品（可获取时） | 产品质量差距，不用于归因内部架构 |

- [ ] **Q8-07** 每一阶段至少在 B01～B03 上运行受控对照，起始建议各 3 个独立样本；最终评测覆盖 B01～B10 与可获得的真实用户任务。跨模型兼容性至少覆盖两家实际可用供应商，模型能力差异单独记录。
- [ ] **Q8-08** 进行人工盲评：随机打乱播放顺序和作品编号，隐藏模型与版本、统一播放规格。优先两位以上评审；人力不足时如实记录单人评审局限。对每组记录胜/平/负、可用性、具体优缺点及重大缺陷。所有独立样本都要计入，失败样本不得删除。
- [ ] **Q8-09** 区分同规格/同模型对照与同成本对照。若 Pro 使用更多调用、素材或引擎，质量与成本收益分别报告；不得直接将不同预算的差异归因于 Skills 或模型优劣。
- [ ] **Q8-10** 对比自动审片前后真实成片，计算艺术修复改善率、回退率、无改善退出率，并统计评价覆盖率。VLM 自评不能替代人工结论；参考评分冲突时保留分歧与证据。
- [ ] **Q8-17** 增补**输入增强受控消融评测与 QualityLoop 发布前再验收**：
  - 在既有 A～H 阶段消融基础上，增加四组同模型/同预算受控消融对照：**纯文本输入**、**结构化简报（Creative Brief）**、**素材增强（Asset Intelligence）**与**完整输入增强（Brief + Asset + Recipe）**，量化各输入层对人工质量与成本的真实贡献。
  - 结合 Q3～Q7 升级后的初稿质量与局部修复能力，**重新验证 QualityLoop 的真实人工改善率、误回退率、调用成本、耗时及默认启用策略**（同时验证 Q2 遗留的被回退候选持久化证据与连续上游 EOF 批次熔断）。
  - 发布前必须严格按照 Q8.4 原定质量门槛执行完整验收，**绝不因 Q2 阶段结项或历史未达标记录而降低任何质量目标**。

### Q8.3 人工评测表

评分使用 1～5 级，建议锚点：1 = 明显不合格；2 = 需要较多重做；3 = 可用但普通；4 = 专业且有明确创意；5 = 精品、表现成熟且完整。评审以具体任务为准，不以特效数量评判极简作品。

| 评测项 | 分数（1～5） | 必填观察记录 |
| --- | --- | --- |
| 用户意图与信息表达 |  | 内容是否正确、可读、完整 |
| 静态画面设计 |  | 构图、配色、字体、视觉焦点 |
| 动态表现 |  | 主体运动、镜头、形变、空间、转场 |
| 节奏与连贯性 |  | 铺垫、高潮、停留、衔接 |
| 细节及制作完成度 |  | 主体精度、材质、边缘、光影、统一性 |
| 创意与风格 |  | 内容专属视觉设计，避免机械模板 |
| 整体满意度 |  | 是否愿意直接使用或展示 |
| 技术/安全缺陷 | 通过 / 失败 | 空白、裁切、闪烁、卡死、资源失败等 |
| 配对偏好 | A / B / 平 | 哪个作品更专业，为什么 |

### Q8.4 建议发布门槛（Q0 冻结后锁定）

以下数字不是已测得的结果，也不是即梦的评分标准。实施者应在 Q0 完成后与维护者确定正式验收阈值；不能在看完实验结果后随意降低标准。小样本偏好率只作方向性信号，不声称统计显著。

| 指标 | 建议初始目标 | 说明 |
| --- | --- | --- |
| 重大安全与兼容回归 | 0 项未解决 | 硬性门槛 |
| 技术通过率 | 不低于 M8；目标 ≥95% | 记录全部运行尝试，不能仅计成功样本 |
| 规划/输出误报成功 | 0 | 无效 spec、截断、未审片不得伪造通过 |
| 人工配对偏好 | 新版胜率 ≥65%（同时报告平局与分母） | 先用 B01～B03 决策，再扩大样本 |
| 人工艺术总评 | 相比 M8 提升，建议平均 +0.5/5 | 不以 VLM 自评分替代 |
| 重大艺术缺陷率 | 低于 M8 | 重点是构图、运动、内容表达、视觉一致性 |
| 审片覆盖率 | 配置能力且预算允许的 Standard/Pro 任务均真实触发 | 未完成原因单列 |
| 预算遵守 | 预设额度内有界执行，禁止未经授权调用其他模态 | 供应商计费未知或预估误差需明确说明 |
| 普通用户操作 | 不增加必填步骤 | 一句话生成仍然可用 |
| 生成耗时、费用 | 由 Q0 确定可接受区间 | 分模式报告 p50/p95、调用数和失败率 |

若未达到艺术质量目标，允许明确标记为实验版或关闭无收益能力，但不要宣称已达到精品动效水准。若额外预算带来显著视觉收益但成本超出默认可接受区间，可把该策略保留为用户主动选择的 Pro 能力。

### Q8.5 发布与默认示例

- [ ] **Q8-11** 完成 Go 后端、前端、集成、渲染和安全回归测试；执行仓库现有 lint、类型检查、单测和构建命令。未配置真实模型的环境明确区分 mock 测试和实际生成测试。
- [ ] **Q8-12** 使用发布候选版本重新生成八种默认示例。每个候选均保留真实模型、模式、MotionSpec、资源命中、渲染参数、技术及艺术审片、历史版本、许可与盲评记录。
- [ ] **Q8-13** 仅替换确实优于 M8 且通过安全/技术检查的默认示例；旧示例基线永不覆盖。未改善的示例继续保留旧版本，并记录问题，不为凑齐八个而替换。
- [ ] **Q8-14** 生成发布说明、迁移说明、已知限制、支持的模型能力与配置说明、费用和隐私说明、功能开关与回退手册；若有新资源包，附许可证与第三方归属。
- [ ] **Q8-15** 维护者签署发布门槛与质量复盘结论。保留未达标问题及建议的下一步，之后再决定是否进入 M9 / v0.6.0。

**最终退出条件：** 实际成片对比表明整体质量提升，且安全、用户体验、成功率与成本均满足约定；或者明确记录本次实验没有实现预期提升，并停止无收益功能的扩张。不得以完成全部文件或 checkbox 数量替代真实质量证明。

---

## 4. 建议工程落点（优先复用真实目录）

以下路径是职责划分建议，不要求每个文件必须新增。Q0 复核实际项目后，优先在已有模块内扩展。如果已有同等能力，应合并，不产生两个 Registry、两个 Orchestrator 或两套 QualityLoop。

```text
internal/motion/
  agent/
    orchestrator.go         # Existing entry and stage orchestration
    budget.go               # Q1: provider-aware budget planning
    task_analysis.go        # Q1: task complexity and requirements
    quality_loop.go         # Q2: bounded critique/repair/revision selection
    creative_explorer.go    # Q4: candidate exploration
  skills/
    registry.go             # Existing registry
    router.go               # Q3: task-aware selection
  resources/
    registry.go             # Q3: indexing and retrieval
    cases.go                # Existing cases
    references.go           # Q5: actual visual references
  artdirection/
    director.go             # Q4: art direction and feasibility
    styleframe.go           # Q4: rendered design frames
  spec/
    spec.go                 # Existing v1 compatibility
    v2.go                   # Q6: optional structured scenes
  compiler/
    scene_compiler.go       # Q6: scene generation and verification
    project_compiler.go     # Q6: trusted composition
  renderer/
    frame_sampler.go        # Q2: temporal sampling
    scene_renderer.go       # Q6/Q7: scene render adapter
  tools/
    registry.go             # Q7: capability-aware tools
    image.go
    audio.go
    render.go
  critic/
    visual.go               # Q2: evidence-based visual assessment
    comparison.go           # Q2/Q8: comparable revision review
    repair.go               # Q2/Q6: targeted repair
  benchmark/                # Q0/Q8: use existing benchmark location if present

internal/api/
  motion.go                 # Existing API integration, thin handler
  motion_critique.go        # Existing critique API, extend as needed

frontend/src/features/motion/
  MotionStudio.tsx          # Existing UX; actual stage status and mode policy
  MotionPlayer.tsx          # Existing player; compatible project artifacts
  motionExporter.ts        # Existing export; verify output contract

frontend/public/motion/examples/
  manifest.json             # Update only after validated examples pass Q8

docs/
  roadmap/
    Canvloom_Motion_Agent_2.5_Quality_Enhancement_Roadmap.md
  motion-quality/
    Q0-baseline.md
    Q1-budget-report.md
    Q2-quality-loop-report.md
    Q3-retrieval-report.md
    Q4-styleframe-report.md
    Q5-reference-report.md
    Q6-scene-compiler-report.md
    Q7-tools-report.md
    Q8-release-report.md
```

### 4.1 状态、配置和 API 设计约束

- 继续使用现有 Motion 生成/修改/审片/导出接口，优先扩展可选字段和已有任务状态；只有现有同步 API 无法安全表达长任务和取消时，才引入可恢复任务 API，并保留旧调用方兼容适配。
- 所有新能力由服务端可信配置约束。前端可以请求模式与预算，但不能绕过服务端安全和资源上限。
- 为旧项目缺失的新增字段提供明确默认值；未知、未评估、失败与不适用状态互不混淆。
- 持久化每次任务的实际模式、模型能力、资源版本、艺术指导、MotionSpec、资产、产物版本、审片状态和用量，便于后续复现与修改。
- 配置变更、数据库迁移和新增资源应有回滚策略。无需为本次质量专项迁移到新的数据库或重构整个画布应用。

建议的配置项示例（非当前真实配置键）：

```yaml
motion_quality:
  enabled: false                 # rollout via explicit configuration initially
  default_mode: standard
  dynamic_budget: true
  task_aware_retrieval: true
  auto_critique:
    standard: true
    pro: true
  creative_exploration:
    standard: adaptive
    pro: adaptive
  styleframe: adaptive
  scene_compilation: adaptive
  multimodal_tools: authorized_only
  max_repair_rounds:
    fast: 0
    standard: 1
    pro: 2
```

所有涉及额度的配置应在 Q0/Q1 依据实际模型能力、价格及用户授权确定。配置示例不是可直接部署的完整配置，不能直接照抄后将新功能默认为所有用户启用。

### 4.2 任务元数据最小合同

```json
{
  "jobId": "motion-job-id",
  "baselineCommit": "git-sha",
  "requestedMode": "pro",
  "effectiveMode": "pro",
  "capabilities": {"vision": true, "videoUnderstanding": false},
  "budget": {"maxCalls": 10, "actualCalls": 6, "actualCost": null},
  "stages": [
    {"id": "planning", "status": "succeeded"},
    {"id": "styleframe", "status": "succeeded"},
    {"id": "critique", "status": "partial"}
  ],
  "selectedResources": [],
  "artifactRevisions": [],
  "finalArtifactId": "revision-002",
  "technicalStatus": "passed",
  "artisticStatus": "partial",
  "degradedReasons": ["video understanding unavailable"]
}
```

此示例展示字段语义，不是运行结果。正式模型中应沿用现有命名与序列化约定，并确保敏感信息不出现在公开示例或共享 benchmark 报告中。

## 5. 测试与实施记录模板

### 5.1 每阶段测试清单

- [ ] 单元测试：边界条件、错误输入、协议解析、预算、权限、版本兼容。
- [ ] 集成测试：真实生成入口、Agent 编排、资源加载、渲染、审片与取消。
- [ ] Mock 测试：模型超时、限流、错误格式、截断、缺失能力、无效工具调用、回退。
- [ ] 安全测试：不可信生成代码、资源下载、网络访问、第三方组件、跨项目访问、日志脱敏。
- [ ] 真实成片实验：至少一个目标任务在修改前后实际生成、播放、导出并人工比较；Q0/Q8 按完整方案执行。
- [ ] 回归测试：其他已有功能不受影响；未配置新增模态的用户仍然可以创作。

建议运行命令（先检查仓库实际脚本及依赖要求）：

```bash
git status --short
git rev-parse HEAD
go test ./...
# In the frontend directory, run existing package scripts for typecheck,
# lint, tests and production build using the repository's package manager.
```

不得将上述命令示例写成已经通过的测试结果。真实模型测试必须由有可用供应商凭据和已授权预算的运行环境执行；无法运行时记录具体阻塞项。

### 5.2 阶段完成报告模板

```markdown
# Qx Completion Report

- Commit / branch:
- Date:
- Scope and task IDs:
- Source findings confirmed or superseded:
- Files changed:
- Compatibility and security impact:
- Feature flags / rollback:
- Tests executed (exact commands and exit results):
- Real models and capability configurations tested:
- Benchmark artifacts / manifest references:
- Before vs after quality metrics:
- Before vs after usage, latency, cost:
- Blind-review conclusions and sample counts:
- Failed attempts / unavailable tests:
- Remaining risks and known limits:
- Acceptance decision: PASS / FAIL / BLOCKED / EXPERIMENTAL
- Maintainer approval / follow-up:
```

### 5.3 实际成片评测记录模板

```json
{
  "experimentId": "Q1-B01-run-001",
  "variant": "B",
  "promptId": "B01",
  "commit": "git-sha",
  "modelRequested": "provider-model-id",
  "modelReturned": null,
  "mode": "standard",
  "seed": null,
  "ratio": "16:9",
  "durationSeconds": 8,
  "status": "not_run",
  "artifacts": {"video": null, "spec": null, "report": null},
  "metrics": {"latencyMs": null, "inputTokens": null, "outputTokens": null,
    "reasoningTokens": null, "cost": null, "calls": null},
  "technical": {"status": "not_evaluated"},
  "artistic": {"status": "not_evaluated", "score": null},
  "humanReview": {"reviewers": 0, "preference": null, "notes": []},
  "failureReason": null
}
```

上述模板只提供结构，正式评测结果由 runner 和人工审核生成。

## 6. 开发管理与发布边界

### 6.1 建议 Git 工作方式

完成 M8 后先保存基线，再从该提交创建质量强化分支；分支名仅为示例，不应覆盖已存在的分支或未提交工作。

```bash
git status
git rev-parse HEAD
# After checking that the working tree and baseline are correct:
git tag motion-m8-quality-baseline
git switch -c develop/motion-agent-2.5
```

建议每阶段单独提交，保留功能开关，尽量做到可单独关闭/回退。不要直接将所有 Q 阶段的大规模修改混在一个不可追踪的提交中。

### 6.2 发布范围与 M9 的关系

| 专项 | 核心目的 | 范围 |
| --- | --- | --- |
| Motion Agent 2.0 / M0～M8 | 建立专业创作基础设施 | 用户报告已完成，本专项 Q0 实际复核 |
| Motion Agent 2.5 / Q0～Q8 | 提升创意、视觉、工程实现与主动质量控制 | 当前专项；建议 v0.5.x，按效果分批交付 |
| Style DNA 2.0 / M9 / v0.6.0 | 智能艺术指导、多维度风格组合、开放风格生态 | 后续独立推进 |

本次允许修复默认风格干扰、艺术方向传递和样稿一致性，但不要求先完成完整 M9，也不以风格数量增长作为质量指标。Q4 的实际艺术指导、Q5 的参考库、Q6 的结构化协议和 Q2 的风格/艺术评价可供 M9 复用，不再重复建设。

### 6.3 推荐实际开发节奏

1. **先 Q0**：没有基线就无法判断质量提升。
2. **先验证 Q1、Q2**：释放不合理的输出约束，保证正常生成真的执行审片和优化。
3. **完成 Q3、Q4**：让 Agent 获得任务专属知识，先设计好看的画面，再实现完整动画。
4. **第一轮复盘**：优先做 3 个具有代表性的真正精品，而不是让 8 个示例都勉强通过。
5. **按缺口批准 Q5～Q7**：专业参考、组件、分场景和多模态能力按真实质量瓶颈投入。
6. **Q8**：整合、盲评、回归、更新经验证的新示例、发布。
7. 再决定 M9 的启动范围，避免因不断新增风格而掩盖底层质量不足。

## 7. 可直接交给 Codex 的执行指令

### 7.1 首次执行（只做 Q0）

```text
请完整阅读 docs/roadmap/Canvloom_Motion_Agent_2.5_Quality_Enhancement_Roadmap.md。

当前 Canvloom 已按原路线图完成 M0～M8。本次是 Motion Agent 2.5 创作质量强化专项，不是重写整个 Motion Studio，也不是实施 M9 风格基因升级。

本轮仅实施 Q0。先检查实际 Git 提交、工作树、M8 完成后的代码、已有测试、八个默认展示示例，以及此前源码诊断 D01～D12 是否仍然成立。所有结论必须对应当前提交、实际源码、测试或生成产物。

保留八个旧示例作为不可覆盖的质量基线。建立至少三个代表性任务的真实评测配置和基线报告。区分模型生成、本地预设和失败降级；区分技术检查和艺术审片；记录真实模型、预算、耗时、失败原因及能力限制。

复用已有 benchmark、Skills、资源系统、MotionSpec 和渲染设施，不重复开发。不要提前进行 Q1～Q8，不修改无关模块，不引入未经许可的第三方素材。真实模型调用需要现有可用凭据和授权预算，不能生成虚假测试结果。

完成后运行相关测试，提交 Q0 基线报告、源码问题核对表、真实评测产物索引、未解决问题与下一阶段建议。仅勾选已完成且有验收证据的任务。如果缺少真实模型或无法渲染，明确报告 BLOCKED，不允许把 mock 测试当成实际质量验收。
```

### 7.2 后续每阶段通用执行指令

```text
读取 Motion Agent 2.5 质量强化路线图、上一个阶段的完成报告和当前源码。

本轮仅实施 Qx（替换为批准的阶段），先确认依赖阶段的验收结论。核对文档假设与实际仓库，如果功能已经实现，先验证并复用；如果方案与源码冲突，选择最小兼容改造并记录原因。

按该阶段的任务编号逐项实现，并添加覆盖成功、失败、超时、取消、预算及权限边界的测试。不得绕过现有可信渲染运行时、模型路由与安全限制，不得降低旧项目兼容性，不添加未经授权的付费工具调用。

完成代码后，使用相同基线任务、相同模型和约定的预算条件开展真实成片对照，保留完整生成与审片记录。以人工视觉评测为核心，技术检测和 VLM 自评为辅助。额外模型调用只有在质量收益与成本符合目标时才默认启用。

输出阶段完成报告：实际改造文件、任务编号、测试命令和真实结果、成片索引、对照指标、已知不足、回滚方式及下一阶段建议。未通过验收则标记 FAIL、BLOCKED 或 EXPERIMENTAL，不勾选完成。不要提前实施下一个阶段。
```

## 8. 最终验收总清单

- [x] Q0：M8 基线可复现；原八个示例与实际质量评价留档。（已正式验收并合并）
- [x] Q1：预算按任务动态分配；没有不合理的专业模式短代码导向；截断和规划失败不误报成功。（PR #41 已正式验收并合并）
- [ ] Q2：Standard/Pro 在能力和预算允许时默认执行真实审片；修复有界、复验有效、最佳版本可回退。（PR #42 工程验收 `PASS` 并已合并；质量改善目标 `NOT ACHIEVED`，延续至 Q3～Q8 改造并在 Q8 重新验收）
- [ ] Q3：Skills、知识、案例根据任务有效召回，M8 已审核经验真正参与相关创作。
- [ ] Q4：复杂任务能探索不同创意、生成实际样稿、选择可实现方案并维持视觉一致性。
- [ ] Q5（批准范围）：真实视觉参考与原语经过渲染及许可验证，实际贡献有对照证据。
- [ ] Q6（批准范围）：复杂任务可分场景生成及局部修改；旧 HTML 和 MotionSpec v1 兼容。
- [ ] Q7（批准范围）：多模态素材与新引擎按需调用，纯文本模式仍可用，资源隔离与预算不退化。
- [ ] Q8：真实成片盲评达到预定质量门槛，成功率、成本、耗时、可用性和安全符合发布要求。
- [ ] 默认示例只采用真实验证的优秀作品，未验证或未达标的作品不冒充精品。
- [ ] 普通用户操作步骤没有增加，所有复杂创作决策默认由 Agent 完成。
- [ ] 未完成的能力和质量差距有明确记录，M9 范围继续独立管理。

---

## 9. 项目最终方向

Canvloom Motion Agent 2.5 的成功，不是拥有最多的 Skills、最长的 HTML、最高的模型自评分或者最多的风格，而是在可接受的成本下，持续产出令人愿意观看、使用和分享的动效作品。

将 M8 已建设的专业能力真正投入创作：让 Agent 观察参考、探索创意、设计视觉样稿、选择可实现的制作技术、完成真实渲染、主动发现缺陷并有针对性地改进。

**目标：从“具备专业创作框架”迈向“经过真实评测证明能够稳定创作高质量作品”。**

---

## 10. Q7 后续路线修订与三维制作长期架构决策（维护者正式批准，未实施能力均标为规划中）

基于 Q7 M1～M4 工程验收、首轮真实冒烟与维护者人工盲评及 M4.5-A / M4.5-B 零付费工程闭环，维护者正式批准 Q7 后续演进顺序与三维架构红线（详案见 `docs/motion-quality/Q7-M4.5-C-3D-architecture-and-open-source-reuse-plan.md`）：

1. **Q7 后续有序子阶段（均待独立授权后分批实施，当前尚未开发）**：
   - **M4.5-C1（Three.js 最小原生三维制作闭环，规划中）**：按需加载 `three`（MIT），以 B01 智能硬件光学镜头、芯片与电池结构爆炸拆解为首个原创真三维垂直切片，统一接入既有 MotionSpec 2.0 稳定对象 ID、全局 GSAP 确定性 Seek、HTML/SVG 精确 HUD 协同、无头 Chromium / SwiftShader 渲染验证与 FFmpeg 动态 MP4 导出；不放宽 StrictCSP / 沙盒隔离；无 WebGL 或渲染失败时诚实报能力不可用，严禁静态假成片。
   - **M4.5-C2（外部专业建模工具与成熟开源能力复用，规划中）**：坚持**成熟开源复用优先、避免重复造轮子**原则；以标准 **GLB/glTF 2.0** 资产交换为桥梁，复用外部可选 Blender（按需安装）与 CC0 材质/HDRI（如 Poly Haven），并按需评估参数化工业建模工具（如 `build123d` / `CadQuery`，须遵循 OCCT LGPL 动态链接与 NOTICE 义务）。
   - **M5 / M6（渐进式产品交互与基础扩展管理，规划中）**：在前端提供统一「扩展管理」入口及面向普通用户与专业用户的渐进式创作控制。
   - **M7（真实能力、艺术质量与成本收益验证，规划中）**：通过独立交互式盲评工作台开展受控小批量真实模型评测与人工盲评。
2. **高级 AI 三维建模独立立项**：文本/图像到可分解三维网格与 PBR 资产生成（如 TRELLIS 系列、PartCrafter、Infinigen 等研究储备）作为**未来独立研发项目**推进，不纳入 Q7 强制结项范围，且暂不擅自指定 Q8/Q9 编号。
3. **Blender 外部可选与按需安装红线**：
   - Blender **绝不内置**于 Canvloom 默认安装包或基础 Docker 镜像；普通用户创作 2D 与基础 Three.js 3D 动效时不要求安装 Blender。
   - 浏览器页面禁止直接操作本地系统安装软件；安装必须由可信后端或本地宿主经用户明确确认，通过官方可信白名单源与 SHA-256 校验执行；远程服务端须明确作用于服务端 Worker 而非客户端设备。
   - 严禁任意 Shell 命令执行、任意下载地址及直接运行未审 `bpy` Python 脚本；Blender 仅负责建模、材质/几何预处理与 GLB/glTF 导出，Three.js Runtime 负责实时预览、镜头/对象动画、2D+3D 混编与统一时间轴导出（禁止默认将所有视频生成交给 Blender 离线逐帧渲染）。
4. **依赖、许可、资源成本与安全准入**：不得仅依据仓库主许可证（MIT/Apache/GPL）推断其模型权重、示例资产、纹理、字体或子依赖可自由商用再分发；**严禁将 GPL 组件无审查地复制进 Canvloom MIT 核心**；所有新引入依赖须明确版本、许可、包体/显存/磁盘成本与安全隔离边界并经维护者批准。
