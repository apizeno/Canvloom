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

## 阶段边界与当前基线

- 当前主分支已合并至 Q8 实验性工程结项（PR #51，`main` 基线 `847d3cd5429ffb6243a1dcda7b1c60353ae89dc8`，合并后 CI Run `52953516814` 五项全绿，产品版本保持 `0.5.0`）。
- 历史 `codex/engineering-readiness-e0`（PR #38）与 `Q0`～`Q8` 均已完成历史结项归档；默认策略保持 `Static Compatibility`，Q3～Q7 实验增强能力、视觉质量诊断、Three.js 混编与 Blender 外部扩展默认关闭。
- 当前正式授权范围为 **T8-A（模板生产基座整改与精品模板生产准入）**；未经维护者与独立技术顾问复审不得自动跨入精品模板正式生产、真实 AI 参数化、M9、独立音频专项或高级 AI 三维制作专项。
- 工程规范、安全边界、测试真实性、冻结证据与基线保护属于长期强制规则。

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
- `.env`、`data/`、`.local/`、`docs/private/`、`data/private/`、媒体、归档 ZIP 和运行日志属于本地产物。只提交脱敏的 `.env.example` 和轻量索引。

### 公开仓库隐私治理永久规范（长期强制）

1. 公开仓库与私人研发环境严格分离；`.local/`、`docs/private/`、`data/private/` 不得纳入 Git 跟踪。
2. 不得提交维护者实际供应商配置、账号限额、余额或内部付费授权过程。
3. 不得提交真实 `providerId`、`channelId`、`modelId`（数据库 UUID）或私有 Base URL；公开示例统一使用 `example.com` 与零占位 UUID。
4. 不得提交私人调用账本、原始模型请求/响应、含私人路径的日志或未确认公开再分发权限的 AI 生成素材。
5. 架构文档、路线图与通用说明优先使用中性供应商表述（用户自定义供应商、OpenAI/Gemini 兼容供应商、Primary/Secondary Provider）。
6. 正式公开 Benchmark 仅保留必要复现信息；非正式评测原则上使用模型代号。
7. `api-zeno` 仅在维护者授权的 README 赞助区、LICENSE 版权及可选接入示例范围内展示，不得写成默认或必要依赖。
8. 新增评测报告与 PR 正文在提交/更新前必须通过 `python scripts/check_public_repo_hygiene.py` 零告警校验。
9. AI Agent 不得将本地 SQLite 查询结果或维护者私人沟通/商业决策原文直接复制进公开文档。
10. GitHub Actions CI（`engineering-docs`）强制执行公开仓库隐私与卫生检查门禁。
11. 任何历史脱敏必须先在 `.local/private-archive/` 建立只读备份与原始 SHA-256 清单，严禁借脱敏篡改历史评分、失败结论或 `motion-m8-quality-baseline`。
- Motion HTML 必须继续使用严格 CSP 和 `sandbox="allow-scripts"`。不得增加 `allow-same-origin`，不得开放任意网络、宿主 DOM 或凭据访问。
- 生成 HTML、导入项目、外部素材和自定义供应商输入都视为不可信数据。不要执行模型返回的 shell、任意脚本或未审核资源。
- 安全问题不应公开写入普通 Issue。按 `SECURITY.md` 的实际可用渠道操作，渠道未验证时明确标记待维护者确认。

### 三维制作、外部扩展与开源许可准入规范（长期强制）

- **成熟开源复用优先**：三维渲染、参数化建模与材质资产优先复用经审查的成熟开源成果（如按需加载的 Three.js、外部可选 Blender、CC0 材质等），避免从零重复造轮子；高级 AI 三维建模作为未来独立研发项目推进，不纳入 Q7 强制结项范围。
- **Blender 外部可选与按需安装边界**：严禁将完整 Blender 内置进 Canvloom 默认安装包、基础 Docker 镜像或默认生产运行依赖；普通用户使用 2D 与基础 3D 动效时不要求安装 Blender。前端仅通过统一「扩展管理」触发由可信后端/本地宿主执行、经用户明确确认、受官方白名单源与 SHA-256 校验保护的按需安装（远程服务端明确作用于服务端 Worker，浏览器绝不直接操作本地系统）。
- **职责分工与执行隔离**：Blender 仅负责建模、材质/几何预处理与标准 GLB/glTF 导出；Three.js Runtime 负责实时预览、镜头/对象动画、2D+3D 混编与统一时间轴导出（禁止默认将全部视频生成交给 Blender 离线逐帧渲染）。严禁任意 Shell、任意下载地址及任意未审 `bpy` 脚本直接执行。
- **依赖与许可红线**：严禁仅凭主仓库许可证（MIT/Apache/GPL）推断其模型权重、示例资产、纹理、字体或子依赖可自由商用再分发；**严禁将 GPL 组件无审查地复制进 Canvloom MIT 核心**；新依赖引入须经维护者明确批准并核验包体、资源成本与安全边界。

### 长期产品路线图与独立专项边界（长期强制）

- **正式后续研发顺序**：`1. Q7 正式验收及结项 → 2. Q8（Motion Agent 2.5 完整能力整合、质量回归与发布验收）→ 3. M9（Style DNA 2.0，原规划 v0.6.0）→ 4. Motion Audio & Sound Design 独立音频专项 → 5. Advanced AI 3D Production 高级 AI 三维制作专项`（详见 `docs/roadmap/Canvloom_Product_Development_Roadmap.md`）。`Q9`/`Q10`/`M10` 并非已立项编号，禁止擅自假设或编造。
- **Q7 范围冻结**：Q7 已进入范围收敛阶段，不再新增子里程碑；必须严格分离「工程验收、能力激活、模型自主使用、人工艺术质量、成本收益」五项结论，允许对未充分证明艺术收益的实验功能采用默认关闭的诚实实验性结项。
- **音频专项非本地推理红线**：Canvloom 不内置大型 AI 音频模型或本地 PyTorch/CUDA 音频推理环境；音频专项以精选授权本地素材库 + Audio Director + MotionSpec 事件级音效 + FFmpeg 有声导出为核心，AI 音乐/音效/TTS 统一走既有 BYOK 外部 API 与预算治理。
- **M9 交互规划隔离**：Style DNA 2.0 的可扩展层叠卡片探索交互属于后续 M9 规划，未经授权不得在 Q7/Q8 提前改造生产 UI。

### 全局长期产品设计与界面规范：研发过程必须透明，用户界面必须简洁（长期强制）

本规范适用于整个 Canvloom 全部前端与产品模块（包括无限画布、动效工作室、素材库、模型管理、供应商设置及未来所有新增模块），由所有后续接管项目的 AI Agent 自动继承：

1. **双轨分离原则（研发透明 × 界面简洁）**：所有真实研发过程、验收报告、历史评测分数、资产治理记录、自动化测试、后端诊断报告、PR 技术说明与内部状态枚举必须完整、诚实地保留在研发体系内；普通用户默认创作界面必须通过独立的用户文案映射层呈现简洁、易懂、可操作的产品语言。
2. **禁止在默认用户界面暴露内部研发信息**：任何研发阶段编号（如 `Q0`～`Q8`、`T1`～`T6`）、测试结果、人工评分、内部质量/音频枚举（如 `AUDIO_QUALITY_FAIL`、`ENGINEERING_ONLY`、`NOT_PROVEN`、`NOT_ACHIEVED`、`license_unknown`、`synthetic_test_fixture`、`Static Compatibility`）、内部模板 ID/adapter 版本号、测试夹具说明及工程验收过程，均不得直接作为默认用户界面文案；仅允许保留在 `data-*` 属性、日志、API、开发者折叠区（默认关闭）及研发文档中。
3. **保留真实限制与后端治理红线**：严禁通过隐藏必要用户提示、伪造授权、删除历史验收结论或削弱后端 fail-closed 资产治理/费用门禁来实现界面简化；当安全、费用、授权或导出确实存在限制时，必须在对应操作位置以简洁产品语言提示原因及可执行解决方法。
4. **全量界面验收必备门槛**：今后所有涉及用户界面的研发任务，必须将以下六项纳入验收与回归范围：① 产品化文案（中英文同步映射）；② 清晰信息架构与单一权威状态源；③ 交互稳定性（无布局跳动、展开折叠无副作用）；④ 浅/深色主题实际计算样式对比度（正文 `>= 4.5:1`，大字/控件 `>= 3:1`，字号 `>= 12px`，保留清晰键盘焦点）；⑤ 重复信息与冗余入口清理；⑥ 必要的安全/费用/授权/导出限制提示。

## 评测和交接

Q0～Q6 均已完成历史结项归档（Q0 基线验收 `PASS`、Q1～Q6 工程验收 `PASS`，历史质量结论与冻结 SHA-256 索引均完整保留，严禁覆盖或改写）。

每次任务完成后更新 `docs/development-status.md` 或对应阶段报告，记录提交、命令、退出状态、产物路径、失败和未验证事项。交接给其他 AI 工具时优先阅读 `docs/engineering/agent-handoff.md`，不要依赖聊天上下文。

### 人工盲评与审片工作台规范（长期强制）

未来所有涉及人工盲评与成片审片的评测任务，必须交付**独立可交互的本地浏览器评分工作台**（优先复用已有实现，不得反复从零开发多套互不兼容体系，且严禁修改已冻结的历史评分 JSON）：

- **必备界面能力**：按实验任务分组及切换；多视频并排与同步播放/暂停/进度 seek；原始样稿、成片与关键帧对照；逐维度交互评分与文字评价；本地 JSON 自动持久化；一键「复制评分汇总」；独立的「导出评分 JSON」文件下载按钮。
- **盲评纪律**：匿名盲评完成前**禁止**在界面或旁白中公开实验组身份（解盲按钮或解盲说明须在完成打分后才可显式查看），不得以重新评分覆盖历史冻结结论。
- **结构化导出 Schema**：本地持久化与导出下载的 JSON 必须包含 `schemaVersion`、评测批次 `batchId`、匿名样本 ID、各维度评分、文字评价、完成状态、评分时间戳（ISO-8601 UTC）及对应产物标识（如 MP4/样稿 SHA-256 或相对路径索引）。

## Git、PR 与分支治理规范（长期强制）

- **独立分支**：基于最新已验证 `main` 创建独立研发分支（如 `antigravity/motion-q7-multimodal-assets`），不在 `main` 直接开发，按里程碑小范围提交；未经授权不强推、不重写历史、不升级版本号、不创建正式 Release。
- **简体中文 PR 规范**：所有 PR 的标题、正文、变更说明、实测证据、风险和限制必须使用简体中文（Conventional Commits 前缀、文件路径、代码标识符和技术术语可保留英文），禁止全英文 PR。
- **独立 UTF-8 Markdown 正文文件**：创建与更新 PR 必须使用独立 UTF-8 文件：`gh pr create --draft --title "feat(motion): 中文标题" --body-file pr_body.md` 与 `gh pr edit <PR编号> --body-file pr_body.md`，禁止不安全长字符串拼接破坏换行，更新后必须核验 GitHub 实际渲染排版。
- **正式 PR 正文 7 项必备结构**：① 阶段建设目标；② 核心功能与架构改动；③ 关键工程问题及处理结果；④ 真实评测及人工验收结果（如已执行）；⑤ 自动化测试与 CI 验证；⑥ 已知限制、风险与未完成事项；⑦ 最终验收结论与文档索引。阶段结项时须全量整理最终 PR 正文，不持续堆积零散日志。
- **PR 合并流程**：Draft PR → 本地全量自动化测试 → 五项 GitHub Actions CI 全绿 → 独立技术顾问代码审查与修正 → 核验最新 HEAD 对应 CI → 经维护者明确授权转为 Ready for Review → Squash Merge → 同步本地 `main` → 核验合并后 `main` 五项 CI 全绿。未经授权严禁自动合并。
- **阶段结项安全分支清理**：仅在 PR 已合并、`main` CI 全绿、结合 PR 状态与差异确认无未合并独有有效修改、无其他活动 PR 依赖且工作区干净后，核验 GitHub 自动删除源分支状态、删除对应本地功能分支、清理远程追踪引用并在最终报告中记录。绝对禁止删除 `main`、`motion-m8-quality-baseline`、正式版本 Tags/Releases、未合并研发分支或历史冻结证据。
