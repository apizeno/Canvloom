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
- Motion Agent 2.5 Q0 的工程基础设施已合并，但 Q0 报告仍为 `BLOCKED`。
- PR #37 的工作台抽帧故障修复已合并，主分支 CI 已通过。
- E0-E8 工程治理（PR #38）与安全报告通道确认（PR #39）已合并到 main，主分支 CI 已通过。
- `antigravity/motion-q0-followup`（PR #40）已完成 Q0-A、Q0-B、Q0-C 与 Q0-D（多场景抽帧与生命周期修复并纳入 CI `browser-e2e`，B01-B03 九次独立真实模型生成完成，维护者已完成 9 条成片的人工盲评与解盲汇总，Q0 正式验收状态为 `PASS`，人工可用率 0/9、综合均分 2.78/5.0）。
- Q1-Q8 和 Style DNA 2.0 尚未实施。

## Q0 遗留问题

- B01-B03 九次独立真实模型生成已在本地完成（`gpt-6.2-sol` / `openai.responses`，9/9 成片保存于 `data/motion-quality/q0-live-20261213-responses/`，匿名看片包与解盲汇总位于 `data/motion-quality/q0-blind-review-live-20261213/`）。
- 维护者已完成 9 条成片的人工盲评：技术检查 9/9 为 100 分，但人工可用率 0/9、综合均分 2.78/5.0；Q0 报告已据此更新为 `PASS`（基线建设通过，成片质量亟待 Q1-Q8 强化）。
- Q0-A 已在 `antigravity/motion-q0-followup` 修复混合 SVG/HTML、纯 HTML/CSS、Canvas 2D 位图、内联图片抽帧以及 RAF 与 iframe 初始化/取消清理问题，并通过 11 项真实 Chromium 行为测试与 8 示例工作台 MP4 内容回归。
- Q0 报告的验收状态保持 `BLOCKED`，只有真实生成与人工盲评证据齐备后才允许更新。
- VLM 审片前置流程已可抽帧，但真实 VLM 审片未纳入 Q0 验收。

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

1. 维护者配置可用供应商/文本模型并授权 Q0-C 预算。
2. Antigravity 执行 B01-B03 九次独立真实生成，并打包匿名盲评包。
3. 维护者及评审人员在匿名看片包填写人工评分表，依据真实证据决定 Q0 是否 PASS。
4. 只有 Q0 达标或维护者明确批准带阻塞项并行时，开始 Q1。
5. 按 Q1、Q2、Q3、Q4 顺序推进，之后根据质量证据决定 Q5-Q8。

## 禁止事项

- 不修改 `motion-m8-quality-baseline` 标签或其提交。
- 不覆盖 `data/` 中的本地历史媒体，不把大型媒体加入 Git。
- 不把 Q0 改成 PASS，不伪造模型用量、费用、VLM 评分或人工评审。
- 不在 E 专项中修改 Motion Agent 创作逻辑、动态预算或 Style DNA。
- 不把 API Key、主密钥、私有供应商地址或生产数据库写入日志、报告或提交。
