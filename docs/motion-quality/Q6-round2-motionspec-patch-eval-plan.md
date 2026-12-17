# Canvloom Q6 · 第二轮 MotionSpec 2.0 与 Local Patch 专项评测方案

> [!IMPORTANT]
> 本轮仅提交评测方案、零付费历史作品复用审计结果与最小预算申请，**不执行任何付费模型调用**，等待独立技术顾问复审与维护者预算授权。

---

## 1. 零付费历史作品复用审计（诚实边界）

按要求优先对第一轮 `B02-ON`、`F01-ON` 及本地 Q5 冻结作品执行零付费静态绑定审计（详见 `docs/motion-quality/Q6-round1-narrative-eval-index.json`）：

| 历史样本 | 生成时 `MotionSpecV2` 开关 | 静态 `data-cv-obj` 绑定数 | 能否用于 Local Patch 测试 |
| --- | :---: | ---: | --- |
| 第一轮 `B02-ON` | `OFF` | `0` | 仅可验证无绑定降级路径（`403` / `full_repair_fallback`），**不可伪造对象绑定覆盖率** |
| 第一轮 `F01-ON` | `OFF` | `0` | 同上（且为纯视觉无文字抽象样本） |
| Q5 本地 6 份冻结作品 | N/A（Q5 阶段） | `0`（6/6 均为 `0`） | 仅可作为向后兼容与零绑定保护基线 |

**结论**：由于历史冻结作品均未在 `MotionSpecV2=ON` 下生成，无法在不伪造的前提下衡量真实模型生成的对象绑定覆盖率与局部编辑成功率，因此需要极小规模生成 2 条真实 `MotionSpec 2.0` 样本。

---

## 2. 第二轮最小规模真实评测矩阵

### 2.1 真实生成阶段（仅 2 条样本）
- **模型与协议**：`gemini-4-neon` · `gemini.generate` · `Standard` 模式 · `16:9` · `8s` · `zh`
- **开关配置**：`NarrativeDirector=ON` + `MotionSpecV2=ON` + `LocalPatchEdit=ON`；**Q3/Q4/Q5/QualityLoopV2/QualityLoop 全部关闭**（优先隔离对象契约与局部编辑能力）。
- **2 条样本**：
  1. `B01`（工业产品/结构拆解，`docs/benchmarks/motion_q0.json` 原始冻结任务）— 验证多图层 SVG/HTML 混合对象绑定与结构保护；
  2. `B02`（科普解释 `ink-knowledge`，原始冻结任务）— 验证文案槽归属、排版对象绑定与与第一轮 `B02-ON` 的可比性。

### 2.2 零付费局部制作控制评测电池与严格统计口径（在 2 条真实生成初稿上执行，**0 次额外模型调用**）
对每条成功生成的 `MotionSpec 2.0` 作品，按以下顺序执行完整预检并记录真实 Chromium 渲染与 24fps MP4 前后对比：
1. **初稿成片完整性预检（`EvaluatePieceIntegrity`）**：先检验 2 条真实初稿是否通过确定性完整性检查（非 `INVALID_RENDER`、非 `PIECE_INTEGRITY_FAILED`、无长时间空白/全片静止/JS 异常）。
2. **对象绑定覆盖率与有效可编辑对象比例**：记录声明对象数、唯一匹配数、HTML/SVG/Canvas 分级、缺失/重复/未注册对象、实际有效绑定覆盖率及有效可编辑对象占比。
3. **多时间点对象状态探测**：按实际画幅与时长，在入场边界、中段/缺陷时刻、关键转场/退场边界与结尾（至少 3～4 个时间点）记录全部声明对象的运行时存在性、可见性与坐标。
4. **五类 0 调用局部修改验证**（每次均走完整三重锁 `/patch` → 多时间点前后探针 `/patch/verify`）：
   - `set_text`（修改标题/说明文案，验证不破坏子元素与非目标文本）；
   - `set_transform`（微调 `dx/dy/scale`，验证与 GSAP 动画安全叠加）；
   - `set_style`（修改前景色/透明度，验证白名单校验）；
   - `set_visibility` / `set_z_index`（显隐切换与图层顺序调整）；
   - `set_timing`（若绑定 `CV_TIMINGS` 则验证真实入/退场时间偏移；若未消费则诚实记录 `timing_not_deterministically_editable`）。
5. **诚实分母统计纪律**：
   - 分别统计并公开：`attemptedOps`、`succeededOps`、`unsupportedOps`、`failedOps`、`rolledBackOps`、`rejectedOps`；
   - **严禁将不支持的操作（如未消费 `CV_TIMINGS` 的 `set_timing` 或 `canvas-custom` 对象）从实际修改成功率的分母中剔除**；
   - **原始生成初稿质量与局部修改后成片质量严格分别记录**，对比修改前后 24fps MP4 与关键帧，核验非目标对象多时间点零意外位移、显隐异常或画风破坏。
6. **失败、拒绝、撤销与版本恢复**：构造故意失败（非法参数、哈希冲突 `409`、缺探针/非首个时间点非目标偏移回退）与合法 `Reject` / `Undo`，核验前后端 HTML/Spec/哈希/绑定报告一致恢复。

---

## 3. 最小预算申请与硬停止条件

| 项目 | 申请上限 |
| --- | --- |
| **样本数** | **2 条**（`B01` + `B02`） |
| **预计调用次数** | **4 次**（每样本 1 Planning + 1 Implementing，全部局部编辑测试为 0 调用） |
| **累计调用硬上限** | **≤ 6 次** |
| **供应商侧费用硬上限** | **≤ \$1.50 USD**（本地费用保持 `unknown`，以供应商账单为准） |
| **硬停止条件** | 连续 2 次系统性上游故障、模型身份非 `gemini-4-neon` 或触及 6 次调用立即中止；不自动重跑失败样本 |
