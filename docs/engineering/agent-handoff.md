# AI 编程工具交接说明

## 交接对象

本文面向 Antigravity、Codex 和其他 AI 编程工具。**Q8 已完成正式收敛与诚实的实验性工程结项并经维护者授权通过 PR #51 Squash Merge 合入 `main`**（详见 `docs/motion-quality/Q8-final-closeout-report.md`），产品版本保持 `0.5.0`（不升版、不创建 Tag、不发布 Release），默认策略保持 `Static Compatibility`（Q3～Q7、Three.js 混编、Blender 外部扩展与视觉质量诊断默认关闭），保护标签 `motion-m8-quality-baseline` 保持指向 `95592a3403943779755f6af807ec2935e3f146df` 且 8 个 M8 历史冻结示例零改动。所有历史未达标质量结论永久冻结保留（`Q8.4=NOT_ACHIEVED`、`artisticQuality=NOT_PROVEN`、`commercialUsability=FAIL`、T5/T6-B0 `FAIL`、双用户模板音频 `AUDIO_QUALITY_FAIL / ENGINEERING_ONLY (2/5)`、C3 真实自主 GLB `NOT_VERIFIED`、T7 人工评审 `NOT_RUN`、费用 `unknown`）。当前项目处于**结项暂停态**，严禁自行启动 T8、M9、独立音频专项或高级 AI 三维制作专项，等待维护者与新任独立技术顾问下达下一阶段正式指令。完整交接入口见 `docs/engineering/Canvloom_Antigravity_Development_Handoff.md`。

## 先读文件

1. `README.md`
2. `CONTRIBUTING.md`
3. `AGENTS.md`
4. `docs/development-status.md`
5. `docs/motion-quality/Q0-baseline.md`
6. `docs/motion-quality/Q0-workbench-regression.json`
7. `docs/roadmap/Canvloom_Motion_Agent_2.5_Quality_Enhancement_Roadmap.md`
8. 本文档

## 架构速览

浏览器工作台位于 `frontend/src`，Vite 开发服务器通过 `/api` 代理到 Go 服务。Go 服务入口是 `cmd/server/main.go`，依赖装配在 `internal/app/app.go`，HTTP 路由在 `internal/api/router.go`。SQLite 使用 `internal/storage/sqlite` 和 `migrations`，本地素材使用 `internal/asset`，凭据使用 `internal/credential`。

供应商、协议、模型和路由分别位于 `internal/provider`、`internal/protocol`、`internal/model` 和 `internal/router`。异步任务在 `internal/scheduler` 中持久化并恢复。项目导入导出位于 `internal/project`。

Motion 相关代码位于 `internal/motion` 和 `frontend/src/features/motion`。可信 HTML 运行时和默认示例位于 `frontend/public/motion`。Motion HTML 继续使用严格 CSP、`sandbox="allow-scripts"` 和不带 `allow-same-origin` 的隔离 iframe。

## 当前真实进度

- M0-M8 已合并到 main。
- PR #37 的工作台抽帧故障修复与 Q0 工程基础设施已合并到 main（历史阶段 Q0 曾为 `BLOCKED`）。
- E0-E8 工程治理（PR #38）与安全报告通道确认（PR #39）已合并到 main，主分支 CI 已通过。
- `antigravity/motion-q0-followup`（PR #40）已完成 Q0-A、Q0-B、Q0-C 与 Q0-D 并已合并到 `main`。
- `antigravity/motion-q1-budget-planner`（PR #41）已完成 Q1-01～Q1-11、Q0 vs Q1 对照评测与三态状态分类收尾，已合并到 `main`（`f9dd401`），冻结索引位于 `docs/motion-quality/Q1-live-baseline-index.json`。
- `antigravity/motion-q2-quality-loop`（PR #42）已完成 Q2 结项并合并到 `main`（`6c199a7`），Engineering Acceptance `PASS` / Quality Improvement Target `NOT ACHIEVED`，冻结索引位于 `docs/motion-quality/Q2-live-baseline-index.json`。
- `antigravity/motion-q3-task-routing`（PR #45）已完成 Q3 结项并合并到 `main`（`e686b30`），Engineering Acceptance `PASS` / Quality Improvement Target `NOT ACHIEVED`，默认策略调整为 Static Compatibility，冻结索引位于 `docs/motion-quality/Q3-live-baseline-index.json`。
- `antigravity/motion-q4-creative-design`（PR #46）已完成 Q4 工程结项：Q4 Offline Engineering Acceptance `PASS` / Q4 Batch 1 Quality Improvement Target `NOT ACHIEVED`（CTRL `3.643/5` vs Q4 `2.571/5`，4/4 成片、23/30 次调用、168,339 tokens、0 EOF）/ Styleframe Conditioning Mechanism `PARTIALLY VALIDATED` / Q4.4 Full Live Acceptance `INCOMPLETE`（B03 与纯文本模型实测暂缓）；默认保持 `Static Compatibility`、`enableCreativeDesign` 保持 `Experimental Opt-in`；冻结索引见 `docs/motion-quality/Q4-live-baseline-index.json`，Q0～Q4 整体复盘见 `docs/motion-quality/Q0-Q4-quality-retrospective.md`。
- `antigravity/motion-q5-references-primitives`（PR #47）已完成 **Q5 正式结项**：`Q5 Engineering Acceptance: PASS` / `Visual Reference Quality: PRELIMINARY POSITIVE`（最终有效 G1 对照 `4.857 vs 4.000`，`+0.857`，`n=1` 探索性对，Planning 2 图 + Implementing 1 图真实附带）/ `Professional Primitives Quality: UNPROVEN`（`0/4` 自主采用）/ `Overall Stable Quality Improvement: 尚未充分证明` / `Paid Evaluation: CLOSED`（三轮累计 `27` 次调用、`697,323` 已计量 tokens，费用保持 `unknown`）；默认保持 `Static Compatibility`，`enableVisualReferences` 与 `enableQ5Primitives` 保持 `Experimental Opt-in`；6 个正式参考案例已准入，C01/C06 v1.1 保持候选；统一冻结索引见 `docs/motion-quality/Q5-live-baseline-index.json`，Q0～Q5 演进回顾见 `docs/motion-quality/Q0-Q5-quality-retrospective.md`，Q6 新研发依据见 `docs/motion-quality/Q6-roadmap-revision-recommendations.md`；GSAP 3.15.1 第三方商业发布许可适用性仍待维护者确认。
- `antigravity/motion-q6-narrative-object-control`（PR #49）已完成 **Q6 正式结项并 Squash Merge 至 `main`（`7560980f`）**：MotionSpec 2.0、智能叙事导演、对象级绑定审计、声明式 Local Patch、三重乐观锁、沙盒多时间点运行时探针与成片完整性检测已合并，单样本 `B02-01` 原稿 `5/5`、原生绑定 `13/13`、局部编辑修复后 `5/5`；跨任务普遍增益、`set_timing` 真实样本与 QualityLoop 2.0 真实收益尚未充分验证；默认策略保持 `Static Compatibility`，Q3～Q6 实验开关默认关闭；历史分支已安全清理。详见 `docs/motion-quality/Q6-final-closeout-acceptance-report.md`。
- `antigravity/motion-q7-multimodal-assets`（PR #50）已完成 **Q7 限定范围实验性工程结项并 Squash Merge 至 `main`（`483447d9`）**，合并后 `main` CI Run `51753723959` 五项全绿，本地与远端 Q7 分支已清理；历史结论（总体艺术质量提升 `NOT_PROVEN`、C3 真实模型自主 GLB `NOT_VERIFIED`、原 M7 费用 `unknown`）及冻结评分 JSON 保持原样未改写；默认策略保持 `Static Compatibility`。
- （历史过程归档，已随 PR #51 Squash Merge 合入 `main` `847d3cd54`）在 `antigravity/motion-q8-integration` 完成 **Q8-M1/M2/M3 零付费工程整合**、**Canvloom 官方品牌 Logo 与 README api-zeno 赞助区整合**、**Q8-M4 受控 8 样本真实评测归档（`q8-m4-live-20261226`，实测源码 `4207fe9f34c82be0f393ab4ea79981f71ed548ad`：`15/18` 文本调用、`0` 图像调用、`257,359` tokens、`costUsd=unknown`、`4/8` 有效成片、盲评均分 `1.85/5`、商用率 `0/4`，诚实记录 `Q8.4=NOT_ACHIEVED`、整体艺术质量 `NOT_PROVEN`、`C3=VERIFIED_ENGINEERING_ONLY` 且保留历史 Q7 `NOT_VERIFIED` 结论）**、三项零付费生产链路回放（`77a1234a1`，CI Run `52059411128` 5/5 全绿）、**默认关闭的零付费视觉质量诊断架构与真实浏览器→FFmpeg 闭环（`9c6ba3cb7`，CI Run `52077598887` 5/5 全绿）**、**模板优先路线图文档（`db069c599`）**、**T1 两个精品模板原型（`4eb2249e0`，CI Run `52084210811` 5/5 全绿）**，以及 **T2 零付费生产运行时整合与最终音频/门禁收尾（`b778c4b11`，CI Run `52106831550` 5/5 全绿）** 与 **T3 零付费工程收尾（`405608f00`，CI Run `52241319918` 5/5 全绿）**，并已在维护者授权下完成 **Q8-T4 8 样本受控真实评测与匿名盲评归档（批次 `q8-t4-live-20261228`，实测源码 `65a5489a6bdf189a8ec72483aa680af7cde3de56`，归档 HEAD `2ea04be0e349615df65231c472caae9d2cc61a90`，CI Run `52257578295` 5/5 全绿；`7/8` 有效成片、`18/18` 文本调用、`0` 图像调用、`233,036` tokens、`costUsd=unknown`；7 条有效成片总均分 `3.63/5`、商用率 `4/7`，其中 `gemini-4-neon` 5 条均分 `4.04/5`、商用率 `4/5`、单样本积极信号 `T4-G1-03` Pro+冻结样稿 `4.60/5`，`gpt-6.2-sol` 2 条均分 `2.60/5`、商用率 `0/2`；`T4-G2-02` 真三维上游 EOF 未成片，真三维实测保持 `INCOMPLETE / NOT_VERIFIED`；报告见 `docs/motion-quality/Q8-T4-live-evaluation-report.md`，冻结索引见 `docs/motion-quality/Q8-T4-live-baseline-index.json`）**，以及 **T5 模型路由与真实素材优先质量演进路线图（`docs/roadmap/Canvloom_T5_Model_Routing_and_Asset_First_Quality_Roadmap.md`，零付费规划，不授权新付费评测）**，并已完成 **T5 海边生日明信片精品模板产品化（零付费工程阶段）** 与 **T5 双模板人工盲评正式解盲与结论冻结（`FAIL / NOT_ACHIEVED`）**：批次 `q8-t5-dual-remake-20261229` 8/8 样本盲评均分 `2.75/5.00`、商业可用 `0/7`（1 条未选），其中生日重制 `2.44/5` vs 原型 `2.67/5`、跨年重制 `3.00/5` vs 原型 `3.00/5`；同步完成公开仓库隐私治理与 `scripts/check_public_repo_hygiene.py` CI 门禁（`P0=0 P1=0`）。原始视频、评分 JSON、解盲映射、调用账本与 SHA-256 索引完整冻结保留。
- 已冻结 **T6-B0 三套五秒高潮原型盲评结论（`FAIL / NOT_ACHIEVED`）**：18/18 项总均分 `1.61/5.00`（三条视觉冲击均为 `1/5`），验证纯基础 Canvas 圆点无法满足专业视觉质感。
- （历史过程归档，已随 PR #51 合入 `main`）**两个用户 HTML 模板音频治理链路交付与维护者实听结论冻结（0 付费调用）**：工程链路（`builtin:user_templates/` 三方 SHA-256 与 `license_unknown` fail-closed 门禁、`motion_user_templates_audio_test.go`、4 条 16:9/9:16 真实有声 MP4 导出 `mixed_licensed_bgm_with_licensed_sfx` + `verified_passed` 及试听工作台 `scripts/user_template_audio_workbench.py`）均已 `PASS`；但维护者在 `http://127.0.0.1:8766/` 实听程序化合成 MIT WAV 后给出诚实驳回结论（`tpl-star-rain-newyear` **`2/5`**、`tpl-christmas-code-letter` **`2/5`**），因此商业音频质量结论永久冻结为 **`AUDIO_QUALITY_FAIL / ENGINEERING_ONLY`**。Christmas 原始内嵌 OTF 字体仍为 `license_unknown` 已排除。详见 `docs/motion-quality/Q8-user-templates-licensed-audio-report.md`。
- （已随 PR #52 合入 `main` `48cfc689`，合并后 CI Run `53079704401` 5/5 全绿）**T8-A（模板生产基座整改与精品模板生产准入）**：统一 `asset.ClassifyImageLicense` 显式白名单、防洗白与 Local Patch `replace_asset` 治理门禁；打通生产前端自动运行时探针闭环并显式声明 `runtimeEvidenceBoundary`；落实模板 `0.15s` 音视频时长偏差门禁与 4 个模板关键链路 CI 覆盖；完成 T7 v3.1 盘点与 Tab 13 审片工作台升级。详见 `docs/motion-quality/T8-A-template-production-readiness-report.md`。
- （已随 PR #54 合入 `main` `9377c6350dd3590368e8a6b8fafd26ce3789da00`，合并后 CI Run `53306260414` 5/5 全绿）**T8-B Stage 1～5（首款产品发布精品模板限定范围工程与静音视觉验收）**：Stage 4 五条静音视觉生产成片维护者人工验收 **`PASS`**（`5/5`、`5.00/5.00`、`200/200`、40/40 项满分，`audioQualityStatus=NOT_EVALUATED`），Stage 5-A/B/C/D 全 390 帧解码视觉等价性核验与 10 项准入档案完成，`tpl-product-launch-showcase` 保持显式可选隔离不自动推荐。详见 `docs/motion-quality/T8-B-stage5-curated-template-admission-report.md`。
- **当前已执行阶段：真实 AI 参数化零付费工程建设（`RAI-E0`～`RAI-E6`，分支 `antigravity/motion-real-ai-parameterization`，Draft PR 待复审）**：在零真实外部模型调用（`$0`）前提下，基于既有 BYOK 路由、文本协议适配器、SQLite 素材治理与 `tpl-product-launch-showcase` 模板生产链，落地默认关闭的 `POST /api/v1/motion/templates/parameterize` 生产调用链、严格 JSON 解析器、用户权威状态机、确定性商业事实拦截、T8-B 3×28 卖点与双模式防污染适配及 Motion Studio 可选 AI 填参入口，并通过本地 HTTP 模拟供应商全量测试、Chromium E2E 及两条 13s 390 帧原生 1080p30 MP4 导出验证；真实外部模型参数化效果保持 `NOT_RUN / NOT_VERIFIED`，新样本艺术质量保持 `NOT_EVALUATED`。详见 `docs/motion-quality/Real-AI-Parameterization-Engineering-Report.md`。

## Q0 验收结论与边界

- B01-B03 九次独立真实模型生成已在本地完成（`gpt-6.2-sol` / `openai.responses`，9/9 成片保存于 `data/motion-quality/q0-live-20261213-responses/`，匿名看片包与解盲汇总位于 `data/motion-quality/q0-blind-review-live-20261213/`，冻结 SHA-256 索引位于 `docs/motion-quality/Q0-live-baseline-index.json`；此前 `openai.chat` 首次 502 排障记录保留于 `data/motion-quality/q0-live-20261213/`）。
- 维护者已完成 9 条成片的人工盲评：技术检查 9/9 为 100 分，但人工可用率 0/9、综合均分 2.78/5.0；Q0 报告已据此更新为 `PASS`（基线建设通过，成片质量亟待 Q1-Q8 强化）。
- Q0-A 已在 `antigravity/motion-q0-followup` 修复混合 SVG/HTML、纯 HTML/CSS、Canvas 2D 位图、内联图片抽帧以及 RAF 与 iframe 初始化/中断取消清理问题，并通过 12 项真实 Chromium 行为测试与 8 示例工作台 MP4 内容回归。
- VLM 审片前置流程已可抽帧，但真实 VLM 审片未纳入 Q0 验收（归入 Q2 实施）。

浏览器 E2E（`scripts/e2e_smoke.py`）覆盖一个代表性示例 `3d-product-explainer`（验证健康接口、示例清单、6 张关键帧、960×540 24fps MP4 导出、FFprobe 解码以及 MP4 首中尾帧非空白与动态变化）。多场景渲染与生命周期回归由 `scripts/test_motion_render_scenarios.py` 独立覆盖（纯 SVG、纯 HTML/CSS、HTML+多 SVG 混合、Canvas 2D、内联图片、B02/B05 像素完整性、MP4 内容及异常/取消清理）。

## 关键源码路径

| 领域 | 路径 |
| --- | --- |
| 配置 | `internal/config/config.go` |
| 服务装配 | `internal/app/app.go` |
| API 路由 | `internal/api/router.go` |
| 供应商与模型 | `internal/provider`, `internal/model`, `internal/router` |
| 协议与 SSRF | `internal/protocol` |
| 凭据 | `internal/credential` |
| 调度器 | `internal/scheduler` |
| 项目导入导出 | `internal/project` |
| Motion Agent | `internal/motion/agent/orchestrator.go` |
| Motion 资源和 Skills | `internal/motion/resources`, `internal/motion/skills` |
| Motion 技术审查 | `internal/motion/critic` |
| Motion 可信运行时 | `internal/motion/runtime`, `frontend/public/motion/canvloom-runtime.js` |
| Motion 导出和抽帧 | `frontend/src/features/motion/motionExporter.ts` |
| Motion 工作台 | `frontend/src/features/motion/MotionStudio.tsx` |
| Q0 runner | `scripts/motion_q0_benchmark.py` |
| 浏览器 E2E | `scripts/e2e_smoke.py` |

## 测试命令

```bash
go test ./...
go build ./cmd/server
python scripts/test_motion_q0.py
python scripts/e2e_smoke.py
cd frontend && pnpm install --frozen-lockfile && pnpm build
```

浏览器 E2E 需要 Python Playwright 和 Chromium。普通测试不得配置真实供应商，不得产生付费模型调用。Q0 真实评测使用显式的 `scripts/motion_q0_benchmark.py live`，需要维护者提供供应商、模型和预算。

## 后续开发顺序

1. **当前阶段（T8-A 模板生产基座整改与精品模板生产准入）**：已在独立分支 `antigravity/motion-t8a-template-readiness`（Draft PR #52）完成 T8-A01～T8-A06 工程整改与最终生产链路收口，等待独立技术顾问复审与维护者后续授权。`VERSION=0.5.0`，默认策略保持 `Static Compatibility`。未获维护者与独立技术顾问新一轮明确授权前，**严禁**自行进入精品模板正式生产、真实 AI 参数化、M9、独立音频专项、高级 AI 三维制作专项或 Local AI Runtime 生产实施，不得升版、创建 Tag/Release 或触发付费模型调用。
2. 经维护者与独立技术顾问复审授权后，按更新后的正式研发顺序推进：`2. 精品模板生产体系 → 3. 真实 AI 参数化 → 4. M9（Style DNA 2.0）→ 5. Motion Audio & Sound Design 独立音频专项 → 6. Advanced AI 3D Production 高级 AI 三维制作专项`（详见 `docs/roadmap/Canvloom_Product_Development_Roadmap.md`）。
3. **独立基础架构规划已登记**：**Canvloom Local AI Runtime（本地 AI 推理与混合创作系统，L0～L6）** 正式路线图已登记于 `docs/roadmap/Canvloom_Local_AI_Runtime_Roadmap.md`，状态为 **`规划完成 / 待实施授权`**（L0 规划合入不代表 L1 已授权，仅文档规划，不重开 Q7/Q8，不改变既有研发顺序，待独立技术顾问最终复审与维护者明确授权后再决定何时启动 L1）。

## 禁止事项

- 不修改 `motion-m8-quality-baseline` 标签或其提交（`95592a3403943779755f6af807ec2935e3f146df`）。
- 不覆盖 `data/` 中的本地历史媒体与 Q0～Q6 冻结对照组，不把大型媒体加入 Git。
- 不在缺乏真实证据时更改阶段状态，不伪造模型用量、费用、VLM 评分或人工评审。
- 不在未获授权时提前实施后续里程碑/阶段、扩大范围、升级版本号或发布 Release。
- 不把 API Key、主密钥、私有供应商地址或生产数据库写入日志、报告或提交。

## 中文 PR、排版、合并与分支清理规范（长期强制）

后续所有由 Antigravity 或其他 AI 助手创建与更新的 PR 均须遵守：

1. **简体中文 PR 规范**：PR 标题与正文统一使用简体中文（Conventional Commits 前缀、文件路径、代码标识符与技术术语允许保留英文），禁止全英文 PR。
2. **独立 UTF-8 Markdown 文件排版**：创建与更新 PR 必须使用独立 UTF-8 文件：`gh pr create --draft --title "feat(motion): 中文标题" --body-file pr_body.md` 与 `gh pr edit <PR编号> --body-file pr_body.md`，禁止不安全长字符串拼接破坏换行，更新后必须核验 GitHub 实际渲染效果。
3. **正式 PR 正文 7 项必备结构**：① 阶段建设目标；② 核心功能与架构改动；③ 关键工程问题及处理结果；④ 真实评测及人工验收结果（如已执行）；⑤ 自动化测试与 CI 验证；⑥ 已知限制、风险与未完成事项；⑦ 最终验收结论与相关文档索引。阶段结项时须全量整理最终 PR 正文，而非持续堆积开发日志。
4. **合并纪律**：默认 Draft PR → 本地全量测试 → 五项 GitHub Actions CI 全绿 → 独立技术顾问审查与修正 → 核验最新 HEAD CI → 经维护者明确授权转为 Ready for Review → Squash Merge → 同步本地 `main` → 核验合并后 `main` 五项 CI 全绿。未经授权严禁自动合并。
5. **安全分支清理纪律**：阶段合并且 `main` CI 全绿后，结合 PR 合并状态、提交内容及差异（不可仅凭祖先关系判断 Squash Merge）确认无未合并独有有效修改、无其他活动 PR 依赖、工作区干净，再核验 GitHub 自动删源分支、安全删除本地功能分支、清理远程追踪引用并在最终报告记录。绝对禁止删除 `main`、`motion-m8-quality-baseline`、正式版本 Tags/Releases、未合并分支或历史冻结证据。

## 全局长期产品设计规范：研发过程必须透明，用户界面必须简洁（强制继承）

本规范适用于整个 Canvloom（无限画布、动效工作室、素材库、模型管理、供应商设置及未来所有新增模块），所有接管项目的 AI Agent 必须自动继承执行：

1. **双轨分离**：研发报告、开发状态、PR 技术说明、资产治理、后端诊断与测试中必须完整诚实记录真实结论与内部枚举；普通用户默认界面必须通过文案映射层呈现简洁、清晰的产品语言，绝不直接暴露 `Q0`～`Q8`、`T1`～`T6`、测试结果、人工评分、`AUDIO_QUALITY_FAIL`、`ENGINEERING_ONLY`、`NOT_PROVEN`、`NOT_ACHIEVED`、`license_unknown`、`synthetic_test_fixture`、内部模板 ID 或工程验收说明。
2. **安全与限制红线**：必须保留真实的安全、费用、授权、许可证与导出限制，严禁通过隐藏必要限制提示或削弱后端治理来实现界面简化；当操作受限时应就地提供清晰且可执行的解决方法。
3. **UI 验收必检项**：所有涉及用户界面的任务必须验收产品化双语文案、信息架构、交互稳定性（无布局跳动）、浅/深色主题实际计算样式对比度（正文 `>= 4.5:1`，大字/控件 `>= 3:1`，字号 `>= 12px`）、重复信息清理与必要用户限制提示。

## 人工盲评与审片工作台长期规范（强制）

未来所有人工盲评与审片均须交付独立可交互的本地浏览器评分工作台（优先复用已有实现，不得重写多套体系，严禁改写已冻结的历史评分 JSON）：

1. 具备按实验任务分组切换、多视频并排与同步播放/seek、原始样稿/成片/关键帧对照、交互评分与文字评价、本地 JSON 持久化、「复制评分汇总」及独立「导出评分 JSON」下载按钮。
2. 匿名盲评完成前禁止公开实验组身份；保留原始解盲映射与冻结产物。
3. 导出 JSON 必须包含 `schemaVersion`、评测批次、匿名样本 ID、各维度评分、文字评价、完成状态、评分时间及对应产物标识。
