# AI 编程工具交接说明

## 交接对象

本文面向 Antigravity、Codex 和其他 AI 编程工具。当前交接基线是 main 提交 `ba7a3cedae06a587e3e6e816a67d07e6278dc888`，产品版本为 `0.5.0`。当前工程治理分支为 `codex/engineering-readiness-e0`。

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
- E0-E8 工程治理已在本分支完成，PR #38 的五项 CI 检查已通过，等待维护者合并。
- Q1-Q8 和 Style DNA 2.0 尚未在本专项实施。

## Q0 遗留问题

- B01-B03 九次独立真实模型生成没有完成。当前仓库没有默认供应商、模型或预算授权。
- 人工盲评没有提交评分表，不能把技术检查分数当作艺术质量结论。
- 混合 SVG/HTML 场景使用不同截图策略。根 SVG 走直接 SVG 序列化，非 SVG 场景仍使用 foreignObject，后续需要继续验证复杂混合场景。
- Q0 报告的验收状态是明确的 `BLOCKED` 文本，只有真实证据改变后才允许更新。
- 需要继续检查 iframe 的事件监听、pending Promise、Blob URL 和销毁顺序，避免长时间任务产生资源泄漏。
- VLM 审片前置流程已可抽帧，但真实 VLM 审片未纳入 Q0 验收。

浏览器 E2E 当前只覆盖一个代表性示例 `3d-product-explainer`。它验证真实工作台的健康接口、示例清单、6 张关键帧、960×540 24fps MP4 导出和 FFprobe 解码。它不代表八个示例或全部混合 HTML/SVG 场景均已完成 E2E 覆盖。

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

1. 维护者审查并合并 PR #38。
2. Antigravity 阅读本交接文档和 `docs/roadmap/Canvloom_Motion_Agent_2.5_Quality_Enhancement_Roadmap.md`。
3. Antigravity 按 Q0 报告补齐供应商配置，执行 B01-B03 九次真实生成。
4. 更新匿名盲评包，由真实评审填写评分后再决定 Q0 是否 PASS。
5. 只有 Q0 达标或维护者明确批准带阻塞项并行时，开始 Q1。
6. 按 Q1、Q2、Q3、Q4 顺序推进，之后根据质量证据决定 Q5-Q8。

## 禁止事项

- 不修改 `motion-m8-quality-baseline` 标签或其提交。
- 不覆盖 `data/` 中的本地历史媒体，不把大型媒体加入 Git。
- 不把 Q0 改成 PASS，不伪造模型用量、费用、VLM 评分或人工评审。
- 不在 E 专项中修改 Motion Agent 创作逻辑、动态预算或 Style DNA。
- 不把 API Key、主密钥、私有供应商地址或生产数据库写入日志、报告或提交。
