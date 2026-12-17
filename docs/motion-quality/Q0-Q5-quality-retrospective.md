# Canvloom Motion Agent 2.5 · Q0～Q5 质量演进回顾

- **覆盖阶段**：Q0（可信渲染基线）～ Q5（Reference Library 2.0 与专业动效原语）
- **历史基线引用**：Q0～Q4 详细复盘保持原样归档于 [Q0-Q4-quality-retrospective.md](Q0-Q4-quality-retrospective.md)，本文件在其基础上追加 Q5 完整工程与三轮真实评测演进结论。
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动），Q0～Q4 冻结索引及 8 个默认展示示例零修改。

---

## 1. Q0～Q5 各阶段结项口径总览

| 阶段 | 核心建设内容 | 工程验收 | 质量提升结论 | 默认策略 | 冻结证据索引 |
| --- | --- | --- | --- | --- | --- |
| **Q0** | 抽帧修复、Chromium 渲染验证、B01～B03 九样本基线 | `PASS` | 基线均分 `2.78/5.0`，严格可用 `0/9` | `Static Compatibility` | `Q0-live-baseline-index.json` |
| **Q1** | 动态 `BudgetPlanner`、规划可靠性与用量审计 | `PASS` | 稳定艺术质量收益未充分证明 | `Static Compatibility` | `Q1-live-baseline-index.json` |
| **Q2** | 生产 `QualityLoop`（VLM 审片 + 修复 + 安全回退） | `PASS` | `NOT ACHIEVED`（修复收益不稳定） | `Static Compatibility` | `Q2-live-baseline-index.json` |
| **Q3** | M8 知识审批、词法检索、Task Routing、F01 修复 | `PASS` | `NOT ACHIEVED`（CTRL `3.714` vs Q3 `1.786`，重文本堆叠负向） | `Static Compatibility`（Q3 Opt-in） | `Q3-live-baseline-index.json` |
| **Q4** | Creative Explorer、Brief、Styleframe 渲染与冻结 | `PASS` | `NOT ACHIEVED`（CTRL `3.643` vs Q4 `2.571`）；Styleframe 机制 `PARTIALLY VALIDATED` | `Static Compatibility`（Q4 Opt-in） | `Q4-live-baseline-index.json` |
| **Q5** | Reference Library 2.0（6 门禁 + 6 正式精品案例）、6 类 Recipes、4 基础原语修复、6 新增专业原语、双独立开关、轻前端参考库、严格预检 | **`PASS`** | Visual Reference **`PRELIMINARY POSITIVE`**（`n=1` 有效对 `4.857 vs 4.000`）；Primitives **`UNPROVEN`**（`0/4` 采用）；整体稳定提升 **尚未充分证明** | **`Static Compatibility`**（Q5 双开关 `Experimental Opt-in`） | **`Q5-live-baseline-index.json`** |

---

## 2. Q5 三轮真实评测的关键演进洞察（合计 `27` 次调用、`697,323` 已计量 tokens，费用保持 `unknown`）

1. **第一轮（模型能力对照，4 样本 / `16` 调用 / `491,907` tok）**：
   - 在纯 G0 静态兼容下，`gemini-4-neon` 终稿两题均达 `4.000～4.143/5` 且 `2/2` 严格可用（`B02-01` 成对初稿 `4.000 vs 2.286` 明显胜出 `gpt-6.2-sol`）。
   - 证明**基座模型的视觉美学与前端代码能力**是决定初稿下限的核心杠杆之一；同时暴露 `gemini.generate` 原生图像帧计费高（`~215K～255K` tok/样本）。
2. **第二轮（`B02-01` G1/G2 消融，2 样本 / `7` 调用 / `106,530` tok）**：
   - `G1` 因陈旧 `frontend/dist` 触发 6 门禁哈希守卫诚实降级为 `no_admitted_reference_fallback`（0 图附带），推动补齐了严格视觉参考预检（`run_visual_reference_preflight`）与 Gemini `inlineData` 真实资产单测。
   - `G2` 精确注入 4 项 Q5 原语契约（仅 `+387` res tok），但 `gemini-4-neon` 自主采用率 `0/4`，维持 **`UNPROVEN`**。
   - 三作品均获美感/排版/动效 `5/5` 与 `3/3` 严格可用，但全部 4 条人工评语一致指出新瓶颈已从“画面重叠/遮挡”转向**“科普叙事深度、受众可理解性与起承转合”**。
3. **第三轮（最终有效 `G1` 验证，1 样本 / `4` 调用 / `98,886` tok）**：
   - 经严格预检后，`ref-b02-diagram-mechanism`（`v1.0.0`）2 张 Planning + 1 张 Implementing 960×540 JPEG 关键帧真实进入 `gemini.generate` 请求（`visualReferenceMode = vision_images`）。
   - 同对探索性盲评中，`G1-valid` 获 **`4.857/5`** vs 冻结 `G0` **`4.000/5`**（`+0.857`，均严格可用、零重叠零遮挡），且主题明确、普通观众可理解性、信息实用价值 3/5 项诊断提升，仅局部借鉴无机械照搬；但仅 `n=1` 探索性样本对且历史 G0 曾被观看，不宣称普遍稳定增益。
4. **贯穿 Q2～Q5 的 QualityLoop 效率观察**：
   - 当基座模型已产出 `4.0+` 高可用初稿时，无条件触发完整多模态审片与整页 HTML 重生成在多轮出现高开销低/零收益或回退（如 Q5 最终 G1 与 G2 均因修复产物未过 Layer-1 门禁安全回退至 `rev-000`）。

---

## 3. 通往 Q6 的明确工程输入

基于 Q0～Q5 实证演进，[Q6-roadmap-revision-recommendations.md](Q6-roadmap-revision-recommendations.md) 已将六项重点纳入 Q6 研发依据（MotionSpec 2.0 对象级结构与局部编辑、受众导向内容组织、核心主题与叙事分镜递进、术语可理解性与科普准确性、QualityLoop 按需触发与局部修复、生成效率与成本控制），坚持复用现有 Planner、不默认增加调用次数、不强制创作表单或固定叙事模板。
