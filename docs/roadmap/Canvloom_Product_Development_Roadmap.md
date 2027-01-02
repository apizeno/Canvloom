# Canvloom 产品级后续研发总览路线图

> **文档定位：** Canvloom 产品级长期研发顺序、阶段边界、范围收敛与专项治理总览
> **适用项目：** [apizeno/Canvloom](https://github.com/apizeno/Canvloom)
> **当前产品版本：** `0.5.0`（默认策略保持 `Static Compatibility`，Q3～Q7 实验能力默认关闭）
> **编制日期：** 2026-12-21（最近更新：2026-12-27，补充「模板优先 AI 动效工作室」产品方向调整）
> **状态声明：** 本文件用于确立长期研发顺序与架构决策，严格区分「已完成」「正在收敛验收」「已批准规划（待授权实施）」与「研究候选」；规划内容**不代表**已开始编码或已完成实现。

---

## 1. 正式阶段体系与当前真实状态

| 阶段 / 专项 | 正式编号与版本归属 | 当前状态 | 说明与权威索引 |
|---|---|---|---|
| **Motion Agent 2.0** | `M0`～`M8`（已合并至 `main`） | **已完成并归档** | 基线标签 `motion-m8-quality-baseline`（`95592a3403943779755f6af807ec2935e3f146df`）与 8 个 M8 默认示例永久保护 |
| **工程治理与开源就绪** | `E0`～`E8`（PR #38/#39 已合并） | **已完成并归档** | 安全边界、CI 门禁与漏洞报告通道长期生效 |
| **Motion Agent 2.5 前期阶段** | `Q0`～`Q6`（PR #40～#49 已合并） | **已完成并归档** | `main` 基线 `7560980f7b7cc2c2eeadae9f18a20797f9b9403f`，所有冻结 SHA-256 索引完整保留 |
| **Motion Agent 2.5 · Q7** | `Q7`（PR #50 已 Squash Merge 至 `main` `483447d9`） | **已完成实验性工程结项并归档** | 合并后 `main` CI Run `51753723959` 五项全绿；总体艺术质量 `NOT_PROVEN`、C3 真实自主 GLB `NOT_VERIFIED`、原 M7 费用 `unknown` 永久保留 |
| **Motion Agent 2.5 · Q8** | `Q8`（PR #51 已 Squash Merge 至 `main`） | **已完成实验性工程结项并归档** | 详见 `docs/motion-quality/Q8-final-closeout-report.md`：工程整合、隐私门禁、零付费诊断、T1～T3、双用户 HTML 模板适配、MIT 音频治理链路、Motion Studio IA 重构与 Style DNA 展示更新均工程 `PASS` 并合入 `main`；艺术质量与商业可用性诚实冻结为 `Q8.4=NOT_ACHIEVED`、`artisticQuality=NOT_PROVEN`、`commercialUsability=FAIL`、T5/T6-B0 `FAIL`、音频 `AUDIO_QUALITY_FAIL / ENGINEERING_ONLY (2/5)`、C3 真实自主 GLB `NOT_VERIFIED`、T7 人工评审 `NOT_RUN`、`VERSION=0.5.0` |
| **模板优先 AI 动效工作室（历史阶段）** | `T1`～`T7`（工程基座已随 PR #51 合入） | **T1～T3/双用户模板工程已合入；T5/T6-B0 盲评冻结 `FAIL`；T7 v3.1 待人工审片** | 详见 `Canvloom_Template_First_AI_Motion_Studio_Roadmap.md`、`Q8-T7-newyear-modular-template-acceptance-report.md`（v3.0 历史）与 `Q8-T7-reference-rebuild-v31-report.md`（v3.1 当前） |
| **模板生产基座整改与准入** | `T8-A`（PR #52 已合入 `main` `48cfc689`） | **已完成限定范围工程验收并归档** | 合并后 CI Run `53079704401` 五项全绿；详见 `docs/motion-quality/T8-A-template-production-readiness-report.md` |
| **精品模板生产体系（首款产品发布标杆）** | `T8-B`（PR #54 已合入 `main` `9377c635`） | **已合入 `main`（合并后 CI Run `53306260414` 5/5 全绿）** | 首款模板 `tpl-product-launch-showcase`（13s · 16:9/9:16 · 单图通用 / 分层演示）Stage 4 五条静音生产成片维护者视觉验收 `PASS`（5.00/5.00，200/200），Stage 5 全 390 帧解码视觉等价性核验与 10 项准入档案已合入；保持显式可选隔离不自动推荐；音频 `NOT_EVALUATED`，真实复杂摄影图泛化 `NOT_VERIFIED`；详见 `docs/motion-quality/T8-B-stage5-curated-template-admission-report.md` |
| **真实 AI 参数化（零付费工程基座）** | 路线图第 3 步（内部工作编号 `RAI-E0`～`RAI-E6`，Draft PR 待复审） | **零付费工程验收完成待复审；真实外部模型评测 `NOT_RUN / NOT_VERIFIED`** | 复用既有 BYOK 路由、文本协议与 SQLite 素材治理落地默认关闭的 `POST /api/v1/motion/templates/parameterize`、严格 JSON 解析、商业事实守卫与 Motion Studio 可选 AI 填参入口；0 外部调用、$0 费用；详见 `docs/motion-quality/Real-AI-Parameterization-Engineering-Report.md` |
| **Style DNA 2.0** | `M9`（原规划归属 `v0.6.0`） | **已批准规划（待授权实施）** | 与模板优先工作室协同演进的风格基因协议与工作台探索体验专项（见本文第 4 节） |
| **Motion Audio & Sound Design** | 独立音频专项（暂不强行指定 `Q9`/`Q10`/`M10` 编号） | **已批准规划（待授权实施）** | 详见 `Canvloom_Motion_Audio_and_Sound_Design_Roadmap.md`，与模板优先路线图中的 BGM/SFX/音画同步/淡入淡出/FFmpeg 混音对齐 |
| **Advanced AI 3D Production** | 高级 AI 三维制作专项（暂不强行指定编号） | **研究与立项规划（待授权实施）** | 详见 `Canvloom_Advanced_AI_3D_Production_Roadmap.md`（Three.js 实时编排 + Blender 可选外部建模） |
| **Local AI Runtime（本地 AI 推理与混合创作）** | `L0`～`L6`（独立 AI 推理基础设施专项，不占 `Q`/`M` 编号） | **规划完成 / 待实施授权** | 详见 `Canvloom_Local_AI_Runtime_Roadmap.md`（L0 规划合入不代表 L1 已授权；完全本地 / 云端 API / 混合创作、已有环境优先复用、共享/独占边界与许可治理；不重开 Q7/Q8，不改变既有优先级） |

> **编号约束**：`Q9`、`Q10`、`M10` 并非当前已正式立项的阶段编号，任何文档或 PR 不得假定其存在；音频专项与高级 AI 三维专项的具体版本号与阶段编号由维护者后续决定。

---

## 2. 维护者确立的后续研发顺序

经维护者确认（2026-12-31 Q8 结项后战略校准），以**精品模板生产体系为重要主线，保留自由创作及专业创作能力，以真实作品质量而非架构复杂度作为核心研发目标**，后续研发按以下六步依次推进（**工程维护、安全修复与必要性能优化贯穿所有阶段**）：

```mermaid
flowchart LR
    S1["1. T8-A 模板生产基座整改<br/>与精品模板生产准入"] --> S2["2. 精品模板生产体系<br/>(待授权)"]
    S2 --> S3["3. 真实 AI 参数化<br/>(待授权)"]
    S3 --> S4["4. M9: Style DNA 2.0<br/>(待授权)"]
    S4 --> S5["5. Motion Audio &amp;<br/>Sound Design 专项"]
    S5 --> S6["6. Advanced AI 3D<br/>Production 专项"]
```

1. **T8-A（模板生产基座整改与精品模板生产准入，当前已授权）**：修复 Q8 结项后源码审查发现的生产资产治理、运行时状态真实性、0.15s 导出门槛一致性及 CI 覆盖问题，盘点 T7 v3.1 成果并完成审片准备。
2. **精品模板生产体系（待授权）**：建立视觉设计 → 核心镜头原型 → 成片 → 参数化 → 人工验收的逐级生产流程与受验证特效组件库，避免 PPT 轮播感。
3. **真实 AI 参数化（待授权）**：在精品模板确定性基座之上接入真实 AI 意图理解、模板推荐、结构化填槽与受控局部修改。
4. **M9（Style DNA 2.0，待授权）**：建设多维度 Style DNA 协议、风格注册表、精品 Motion Recipes 生态与可扩展层叠卡片探索交互。
5. **Motion Audio & Sound Design 独立音频专项（待授权）**：以零额外模型成本的精选授权音频库与 Audio Director 起步，支持事件级音效绑定、可控音轨编辑与确定性有声 MP4 导出，并复用现有 BYOK 协议按需接入外部音乐/音效/TTS API。
6. **Advanced AI 3D Production 高级 AI 三维制作专项（待授权）**：在 Q7 最小三维闭环（Three.js + 外部可选 Blender GLB）之上，独立开展文本/图像到可分解三维网格、参数化工业建模与成熟开源三维生态复用研究。

---

## 3. Q7 范围冻结与结项原则

Q7 正式进入**范围收敛与结项阶段**，不得因后续新增规划延长当前 Q7 开发周期：

1. **禁止无限扩张**：除当前已授权任务及必要的安全、正确性与生产闭环阻塞修复外，不再在 Q7 中新增任何子里程碑。
2. **五维度严格分离结论**：Q7 最终结项报告与评审结论必须独立区分并如实报告以下五项，严禁混为一谈：
   - **工程验收完成**（安全边界、资产治理、确定性 Runtime、导出与测试覆盖）；
   - **实际生产能力激活**（实验开关、附件实传、契约注入、Three.js/GLB 真实链路）；
   - **真实模型自主使用能力**（非手工夹具条件下，真实模型能否自主遵循契约输出合法产物）；
   - **人工艺术质量收益**（严格以维护者盲评结果为准，未盲评前必须标为 `not_evaluated`，严禁代评）；
   - **成本与收益**（真实调用次数、Token、耗时与已核实/未知费用）。
3. **诚实的实验性结项机制**：若某项实验功能工程闭环可靠但真实质量收益尚未充分证明（或个别条件如 C3 自主 GLB 绑定存在失败），允许如实标记为**实验性结项**、保持默认关闭（`Static Compatibility`），并将定向改进登记至 Q8 或对应独立专项，而不应无限期拖延 Q7。

---

## 4. M9：Style DNA 2.0 正式实施规划（已批准规划，待授权实施）

M9 保持为**独立于 Motion Agent 2.5** 的后续产品专项（原规划归属 `v0.6.0`），核心原则是**以真实美学质量与可用性为准，绝不以风格数量替代质量**。

### 4.1 核心建设内容

1. **多维度 Style DNA 风格协议**：将风格从单一预设名升级为可组合、可校验的结构化风格基因（视觉语言、配色与光影、排版层级、节奏与缓动曲线、镜头与空间语言、材质质感）。
2. **智能艺术指导与风格组合**：允许用户按意图组合或微调风格基因，并由系统自动校验组合冲突与可读性底线。
3. **可扩展的风格基因注册表**：支持版本化注册、检索、禁用、回滚与兼容性声明，复用既有资源注册与元数据机制。
4. **自定义风格、精品 Motion Recipes 与社区生态**：支持用户保存/导入自定义 Style DNA 与高质量 Motion Recipes；社区扩展建立在许可、安全与质量审核机制成熟之后。
5. **与 Q4～Q7 能力的深度协同**：
   - 复用 **Q4 Creative Brief** 传递艺术方向；
   - 复用 **Q5 Reference Library** 提供经渲染验证的真实视觉参考；
   - 复用 **Q6 MotionSpec 2.0** 约束场景、对象与局部编辑；
   - 复用 **Q7 多模态素材与三维能力**（原生样稿、生产素材、Three.js 材质/灯光风格一致）。
6. **风格与成片一致性验证**：确保所选 Style DNA 真正贯彻至专业动效原语、视觉样稿与最终渲染成片，而非仅停留在提示词标签。
7. **资源来源、许可证、版本与质量审核**：所有内置风格示例、纹理、字体与 Recipe 均须记录来源、许可证、SHA-256 与渲染验证状态。此前规划的「24 种视觉风格」作为长期建设方向，不得为了凑足数量引入未经渲染验证或低质量的风格预设。

### 4.2 Motion Studio 风格探索长期产品交互要求（规划留档，本轮不得修改生产 UI）

正式登记维护者已明确的 Motion Studio 风格探索交互方向，作为 M9 前端 UI 的设计基线：

- **可扩展的层叠卡片交互**：采用可流畅扩展的层叠卡片切换体验，避免无限垂直堆叠或割裂的简单分页。
- **顶部实时风格标题**：滑动或切换风格卡片时，顶部区域实时显示当前选中的风格名称。
- **三类独立核心卡片**：主交互区域清晰划分为 **风格基因（Style DNA）**、**示例视频（Example Video）**、**生成配置（Generation Config）** 三类独立卡片。
- **示例视频为核心视觉区**：保证充足的展示面积与清晰预览体验，使风格视觉差异一目了然。
- **风格与模型配置解耦**：风格基因选择与底层模型/供应商/预算配置保持合理独立，互不干扰。
- **面向大规模风格的扩展与检索**：支持分类筛选、关键词检索与按需加载，适应后续持续扩充的风格与 Recipe 库。

---

## 5. 长期人工评测与盲评工作台规范

所有后续专项（Q8、M9、音频专项、高级 AI 三维专项）涉及人工审片或质量盲评时，必须遵循以下长期规范并优先复用现有 `scripts/motion_review_workbench.py`：

- **必备交互能力**：多视频/多音轨同步对照、同步播放/暂停与时间轴 Seek、逐维度交互评分、文字评语、本地独立 JSON 自动持久化、一键复制评分汇总、独立的「导出评分 JSON」文件下载按钮。
- **严格盲评纪律**：盲评完成前界面与介质 URL 严禁暴露实验组身份（解盲映射独立封印保存）。
- **冻结证据保护**：任何新一轮评测必须使用独立批次目录与独立评分 JSON 文件，严禁覆盖或改写历史冻结评分与原始产物。

---

## 6. 关联正式路线图索引

- 模板优先 AI 动效工作室（后续主线方向）：[Canvloom_Template_First_AI_Motion_Studio_Roadmap.md](Canvloom_Template_First_AI_Motion_Studio_Roadmap.md)
- Motion Agent 2.0 基础架构：[Canvloom_v5.0_Motion_Agent_Roadmap.md](Canvloom_v5.0_Motion_Agent_Roadmap.md)
- Motion Agent 2.5 质量强化（Q0～Q8）：[Canvloom_Motion_Agent_2.5_Quality_Enhancement_Roadmap.md](Canvloom_Motion_Agent_2.5_Quality_Enhancement_Roadmap.md)
- 工程治理与开源就绪（E0～E8）：[Canvloom_Engineering_and_Open_Source_Readiness_Roadmap.md](Canvloom_Engineering_and_Open_Source_Readiness_Roadmap.md)
- 独立音频专项：[Canvloom_Motion_Audio_and_Sound_Design_Roadmap.md](Canvloom_Motion_Audio_and_Sound_Design_Roadmap.md)
- 高级 AI 三维制作专项：[Canvloom_Advanced_AI_3D_Production_Roadmap.md](Canvloom_Advanced_AI_3D_Production_Roadmap.md)
- 本地 AI 推理与混合创作专项（L0～L6，规划完成 / 待实施授权）：[Canvloom_Local_AI_Runtime_Roadmap.md](Canvloom_Local_AI_Runtime_Roadmap.md)
