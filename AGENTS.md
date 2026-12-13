# Canvloom AI 开发规范

## 项目事实

Canvloom 是 MIT 许可的本地优先全模态 AI 无限画布。后端使用 Go 模块化单体和 SQLite，前端使用 React 19、TypeScript、Vite 和 React Flow。仓库支持本地源码运行与 Docker 自部署。

关键目录如下。

- `cmd/server` 提供 Go 服务入口。
- `internal/api` 提供 REST API、SSE 和静态前端挂载。
- `internal/provider`、`internal/model` 和 `internal/router` 管理供应商、模型注册和路由。
- `internal/protocol` 保存协议适配、URL 构建和出站 SSRF 防护。
- `internal/credential` 使用本地 AES-256-GCM 保存供应商凭据。
- `internal/scheduler` 保存异步任务状态、恢复和取消逻辑。
- `internal/project` 负责画布项目持久化与可移植导入导出。
- `internal/motion` 包含 MotionSpec、Skills、资源、Agent、Critic 和可信运行时。
- `frontend/src` 保存 React 工作台和 Motion Studio。
- `frontend/public/motion` 保存可信 GSAP 运行时、原语和默认展示示例。
- `migrations` 保存嵌入 Go 二进制的 Goose SQLite 迁移。
- `deploy` 保存 Dockerfile 和 Docker Compose。
- `scripts` 保存 Q0 评测工具、盲评工具、交付物检查和浏览器 E2E。
- `docs` 保存架构、路线图、质量报告和开发状态。

## 开始任务前

先阅读 `README.md`、`CONTRIBUTING.md`、`docs/design.md`、`docs/development-status.md`、`docs/roadmap/Canvloom_Engineering_and_Open_Source_Readiness_Roadmap.md`、`docs/roadmap/Canvloom_Motion_Agent_2.5_Quality_Enhancement_Roadmap.md` 和相关验收报告。确认当前分支、提交和工作树状态。优先复用已有实现，搜索现有 API、服务、测试和脚本后再新增代码。

Motion Agent 2.5 的 Q0 基线标签是 `motion-m8-quality-baseline`，它必须继续指向提交 `95592a3403943779755f6af807ec2935e3f146df`。不得覆盖历史示例、评测索引、归档或标签。

## 长期开发规范

- E 工程治理、Motion Agent 2.5 Q0～Q8 和 Style DNA 2.0 保持独立的报告与提交边界。
- 修改已有安全、渲染、数据库或协议代码前，先添加针对真实行为的测试并说明兼容性影响。
- 真实模型调用、版本发布、Release、历史重写和强推都需要维护者明确授权。
- 不以文件数量作为工程成熟度或质量完成标准。

## 本次 E 专项的临时边界

以下限制只适用于 `codex/engineering-readiness-e0` 及其 PR #38。专项合并后不约束 Antigravity 按批准路线图推进 Motion Agent。

- 本分支不得修改 Motion Agent 核心创作逻辑、模型预算、Skills 路由、质量评分策略或 MotionSpec 协议。
- 本分支不得实施 Q1～Q8 或 M9。
- 本分支不执行付费模型调用，不发布版本，不创建 Release，不重写历史，不强推分支。

后续接手者应先完成 Q0 遗留验收，再按批准顺序进入 Q1～Q8。工程规范、安全边界、测试真实性和基线保护属于长期规则。

## 常用命令

仓库根目录执行。

```bash
go test ./...
go build ./cmd/server
python scripts/test_motion_q0.py
python scripts/e2e_smoke.py
```

`frontend` 目录执行。

```bash
pnpm install --frozen-lockfile
pnpm typecheck
pnpm build
```

统一入口可使用 `make check`、`make test`、`make build` 和 `make e2e`。Windows 用户可以按 `CONTRIBUTING.md` 的 PowerShell 命令逐项执行。

CI 当前执行 Go race 测试、Go 构建、前端安装与构建、Q0 交付物检查。浏览器 E2E 需要安装 `requirements-dev.txt` 和 Chromium，默认不调用真实模型。

## 代码规范

- Go 代码必须经过 `gofmt`，错误保留上下文，长任务使用 context 取消和超时。
- TypeScript 保持现有格式、语义 CSS 变量和双语 i18n 结构。新增界面文本同时补充中文和英文。
- SQLite 变更必须新增迁移，不能直接修改已发布迁移文件。
- 外部请求使用现有协议适配器和安全 HTTP 客户端。不要绕过 URL 校验、凭据服务或模型路由。
- 测试使用本地 SQLite、`httptest`、mock 供应商和固定素材。普通测试不读取用户 `data` 目录，不触发付费 API。
- 评论、报告和日志区分 `PASS`、`FAIL`、`BLOCKED`、`NOT RUN` 和 `N/A`。未知值保持未知，不填零代替未知。

## 安全边界

- API Key、主密钥、供应商私有 URL、生产数据库、用户素材和完整模型日志不得进入 Git、公开报告或 CI 产物。
- `.env`、`data/`、媒体、归档 ZIP 和运行日志属于本地产物。只提交脱敏的 `.env.example` 和轻量索引。
- Motion HTML 必须继续使用严格 CSP 和 `sandbox="allow-scripts"`。不得增加 `allow-same-origin`，不得开放任意网络、宿主 DOM 或凭据访问。
- 生成 HTML、导入项目、外部素材和自定义供应商输入都视为不可信数据。不要执行模型返回的 shell、任意脚本或未审核资源。
- 安全问题不应公开写入普通 Issue。按 `SECURITY.md` 的实际可用渠道操作，渠道未验证时明确标记待维护者确认。

## 评测和交接

Q0 报告当前仍为 `BLOCKED`。原始抽帧故障已修复，但九次真实 B01～B03 生成和人工盲评没有完成。工程治理改动不得改写这个结论。

每次任务完成后更新 `docs/development-status.md` 或对应阶段报告，记录提交、命令、退出状态、产物路径、失败和未验证事项。交接给其他 AI 工具时优先阅读 `docs/engineering/agent-handoff.md`，不要依赖聊天上下文。

## Git 规范

使用独立分支和小范围提交。提交信息说明实际改动。提交前检查 `git diff --check`、敏感信息、测试结果和范围边界。默认 PR 使用草稿状态，未经维护者指示不合并。不要修改产品版本号或创建正式 Release。
