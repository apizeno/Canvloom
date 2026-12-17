# AI 编程工具交接说明

## 交接对象

本文面向 Antigravity、Codex 和其他 AI 编程工具。当前已合并 `main` 基线为 `6f044eed2a49caab43ae8f2ed9db27662eb1f58f`（包含 PR #37 Q0 基线、PR #38 E0-E8 工程治理及 PR #39 安全报告通道确认），产品版本为 `0.5.0`。当前 Q0 收尾开发分支为 `antigravity/motion-q0-followup`。完整交接入口见 `docs/engineering/Canvloom_Antigravity_Development_Handoff.md`。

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
- Q6-Q8 和 Style DNA 2.0 尚未实施。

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

1. 维护者合并 PR #40（Q0 PASS 收尾）。
2. Antigravity 基于最新 `main` 创建独立分支 `antigravity/motion-q1-budget-planner`，实施 Q1-01～Q1-11。
3. Q1 完成后在另行获得预算授权的前提下执行 9 次真实对照生成，并与冻结的 Q0 对照组（`docs/motion-quality/Q0-live-baseline-index.json`）混合盲评。
4. 按 Q1、Q2、Q3、Q4 顺序推进，之后根据质量证据决定 Q5-Q8。

## 禁止事项

- 不修改 `motion-m8-quality-baseline` 标签或其提交。
- 不覆盖 `data/` 中的本地历史媒体与 Q0 冻结对照组，不把大型媒体加入 Git。
- 不在缺乏真实证据时更改阶段状态，不伪造模型用量、费用、VLM 评分或人工评审。
- 不在未获授权时提前实施后续阶段或扩大工程专项范围。
- 不把 API Key、主密钥、私有供应商地址或生产数据库写入日志、报告或提交。

## 中文 PR 提交规范（强制）

后续所有由 Antigravity 或其他 AI 助手创建与更新的 PR 均须遵守：

- **PR 标题与正文统一使用简体中文**，清晰覆盖：功能变更说明、架构与工作流、工程修复说明、测试验证结果、风险及已知限制、真实质量评测状态。
- Conventional Commits 前缀（如 `feat(motion):`、`fix(api):`）、代码标识符、技术术语与文件路径允许保留英文。
- 默认保持 Draft PR 状态，未经维护者明确指令不得自动合并。
