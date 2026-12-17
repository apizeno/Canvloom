# Canvloom · Q5 结项后工程维护与仓库治理报告

- **维护分支**：`antigravity/maintenance-version-deploy-governance`
- **基线 `main` SHA**：`3b0af3dcc285805ab1134952c398b77a501e95cc`（PR #47 Q5 正式结项合并提交）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动），Q0～Q5 冻结质量证据与 8 个 M8 默认示例零修改
- **产品版本**：保持 `0.5.0`（本轮不擅自提升版本号、不创建新 Tag、不发布新 Release）
- **付费调用**：**零付费模型 API 调用**

---

## 1. 维护前后的版本一致性对照表（任务 A1）

| 检查位置 | 维护前（`3b0af3dc` 实查） | 维护后 | 分类说明 |
| --- | --- | --- | --- |
| 仓库根目录 `VERSION` | *不存在* | **`0.5.0`**（唯一可信来源） | 当前正式发布版本基线 |
| `frontend/package.json` | `0.5.0`（历史曾为 `0.4.0`，`main` 实查已为 `0.5.0`） | `0.5.0`（受自动化脚本校验） | 前端包声明版本 |
| `frontend/vite.config.ts` / `main.tsx` | 无构建版本注入 | 优先读取 `../VERSION` + Git SHA 注入 `__CANVLOOM_VERSION__` / `__CANVLOOM_COMMIT__` / `__CANVLOOM_BUILD_CHANNEL__`（无 `.git` 优雅回退 `unknown`） | 前端运行时可观测版本 |
| `internal/version/version.go` | *不存在*（`internal/api/router.go` 硬编码 `const Version = "0.5.0"`） | 通过根包 `version_embed.go` (`//go:embed VERSION`) 单一来源读取，无重复硬编码；区分 `commitTime`（`vcs.time`）与真实 `buildDate`（未注入保持 `unknown`）；即便注入 `-ldflags` 仍准确读取 `vcs.modified`（`dirty`），提供 `ValidateRelease()` 校验 | 后端运行时版本 |
| `cmd/server/main.go` | 不支持 `--version` | 新增 `--version` 标志，输出完整版本/SHA/commitTime/built/channel/dirty | CLI 构建自检 |
| `GET /api/v1/health` | 仅返回 `"version": "0.5.0"` | 向后兼容保留 `"version"`，新增 `fullVersion`、`commit`、`commitTime`、`buildDate`、`buildChannel`、`isRelease`、`dirty` | API 运行时版本 |
| `deploy/Dockerfile` | 无 OCI 标签；初始版本曾默认 `ARG APP_VERSION=0.5.0` | 移除硬编码 `0.5.0`，Stage 1/2 严格校验 `APP_VERSION` 与 `/src/VERSION` 一致（不一致立即中止构建），OCI 标签绑定单一来源 | 容器镜像元数据 |
| `cmd/server` / `deploy` GitHub 列表显示 `v0.1.0` | 历史首次提交标题，非运行版本 | **保持原样（不作无意义文件修改）** | 历史提交标题 |
| Git Tags / GitHub Releases | `v0.1.0`～`v0.5.0` + `motion-m8-quality-baseline` | 保持完全不变 | 历史发布与基线标签 |
| 自动化版本一致性与 0.6.0 模拟测试 | *不存在* | `scripts/check_version_consistency.py` + `scripts/test_version_simulation.py`（隔离临时目录模拟 `0.6.0`，端到端验证 Go embed、CLI、Health API、Frontend 与 Dockerfile/OCI 一致性） | 自动化治理 |

---

## 2. 统一版本管理机制说明（任务 A2）

1. **唯一可信来源**：仓库根目录 `VERSION`（当前 `0.5.0`）。
2. **开发构建 vs 正式发布区分**：默认 `BuildChannel=dev` 时输出 `0.5.0-dev+<shortsha>`（`isRelease=false`）；发布构建通过 `-ldflags "...BuildChannel=release"` 输出 `0.5.0`（`isRelease=true`）。
3. **无 Git 元数据兼容**：Go 后端在无 `.git` 环境下通过 `-ldflags` 或回退 `unknown` 正常启动；Vite 构建在无 `.git` 环境下自动读取 `CANVLOOM_GIT_COMMIT` / `GITHUB_SHA` 或回退 `unknown`。
4. **不阻塞普通开发提交**：`scripts/check_version_consistency.py` 仅校验 `VERSION`、`frontend/package.json`、`internal/version/version.go`、`docs/development-status.md` 一致；发布标签强校验仅在显式传入 `--release-tag` 时启用。

---

## 3. Docker 依赖审计与部署修复（任务 A3 & A4）

### 3.1 实际生产代码调用路径审计

- **`ffmpeg` & `ffprobe`（必需，原 Dockerfile 缺失！）**：`internal/api/motion_export.go`（`ExportMotionMP4`）与 `internal/api/compose.go`（`ComposeStoryboardVideo`）直接调用 `ffmpeg`（`libx264` / `aac` / `yuv420p`）与 `ffprobe`。原 `deploy/Dockerfile` 仅安装了 `ca-certificates tzdata`，导致容器部署后 MP4 导出与分镜视频合成直接报错 `ffmpeg is not installed on this machine`。
- **Chromium 与中文字体（Go 后端不直接调用）**：Motion Studio 预览、中文排版渲染与逐帧截图均在**用户浏览器端**（隔离 iframe + `motionExporter.ts`）执行，后端 `compose.go` / `motion_export.go` 不使用 `drawtext` 也不拉起无头浏览器。因此不在核心生产镜像中盲目安装约 400MB+ 的 Chromium，保持镜像精简与低攻击面。
- **Reference Library 2.0 & 静态资源**：`frontend/dist` 包含 `motion/references/*`，已显式配置 `CANVLOOM_MOTION_REFERENCES_DIR=/app/web/motion/references` 与 `CANVLOOM_STATIC_DIR=/app/web`。
- **容器安全与可观测性**：从默认 `root` 切换为非特权用户 `canvloom:canvloom`，保障 `/data` 与 `/tmp` 权限，新增 `HEALTHCHECK`（`wget -qO- http://127.0.0.1:8080/api/v1/health`）与标准 OCI 标签；PID 1 直接运行 `/app/canvloom` 接收 `SIGTERM` 优雅退出。

### 3.2 容器级冒烟测试（`scripts/docker_smoke_test.py`）

- **本地 Windows 宿主环境状态（如实记录）**：本机已安装 Docker CLI `29.4.3`，但 Docker Desktop 守护进程未启动（`open //./pipe/dockerDesktopLinuxEngine: The system cannot find the file specified`），故本地未运行容器。
- **真实 Linux 容器实测（GitHub Actions `browser-e2e` 作业）**：已将 `scripts/docker_smoke_test.py` 正式纳入 `.github/workflows/ci.yml` 的 `browser-e2e` 作业，在 Ubuntu Linux 真实 Docker 守护进程下执行完整 12 项容器冒烟验证：
  - **实测镜像大小**：**`63.4 MB`**（`66,451,128 bytes`，含 Alpine 3.21 + Go 静态二进制 + React 前端 + Q5 参考库媒体 + `ffmpeg`/`ffprobe`；对比此前缺少 `ffmpeg` 的空壳基础镜像约 ~30MB 增量，完全可控）。
  - **实测启动时间**：**< 1 秒**即进入 `healthy`（非 root 用户 `canvloom`）。
  - **同步捕获并修复原有 Dockerfile 真实构建缺陷**：首次容器实测发现原有 `deploy/Dockerfile` 未复制 `frontend/pnpm-workspace.yaml`，导致 pnpm 11 拦截 `esbuild` 构建脚本；已同步修复并固定 `corepack prepare pnpm@11 --activate`。
  - **真实容器冒烟增强验证**：CI 安装 `fonts-noto-cjk` 并运行 `scripts/docker_smoke_test.py`，验证：① 镜像逻辑大小 / `docker images` 大小 / `tar.gz` 压缩大小三口径统计与 OCI 标签一致性；② 容器自身 Docker `HEALTHCHECK` 进入 **`healthy`** 状态（非仅 HTTP 200）；③ 直接加载容器 `/motion/{gsap.min.js,canvloom-runtime.js,canvloom-primitives.js}` 运行固定中文 Motion HTML、Canvas 2D 中文字形实际像素覆盖验证与确定性时间轴 seek（并上传固定截图 CI 产物 `docker-smoke-chinese-evidence`）；④ 容器 `POST /api/v1/motion/export-mp4` 导出 H.264 960×540 MP4、`ffprobe` 校验编码/分辨率/帧数/时长、`ffmpeg` 实际解码首尾帧确认非空白且存在动态变化；⑤ `docker restart` 后 `healthy` 与 SQLite 项目持久化。

---

## 4. Git 历史分支清理与自动化治理（任务 B1～B4）

### 4.1 已安全删除的已完成历史功能分支（远程 + 本地均已清理）

全部 4 条分支在删除前均核实：本地 SHA == 远程 SHA == GitHub 已合并 PR `head_sha`，无开放 PR 依赖、无活动工作树依赖、有效代码与冻结证据已全部进入 `main`。

| 分支名称 | 原始 HEAD SHA | 最后提交时间 | 对应 PR | Squash Merge 提交（`main`） | 清理结果 |
| --- | --- | --- | --- | --- | --- |
| `antigravity/motion-q0-followup` | `0c482725ad403cf57a0ef242d71bad5e45e8b3c7` | `2026-12-13 04:10:35 -0800` | PR #40（Merged） | `c95877cd5bc75bf822a6588a252bbef2a9c4311e` | 已删除（远程 HTTP 204 + 本地） |
| `antigravity/motion-q1-budget-planner` | `d0dfd3b285efcbf67b0ec0b80e84c100fb0d4eb9` | `2026-12-13 19:11:13 -0800` | PR #41（Merged） | `f9dd4013c978ddabe8d8a2f4e737bc9d0eacf880` | 已删除（远程 HTTP 204 + 本地） |
| `antigravity/motion-q2-quality-loop` | `9d552892ef48abeb8773b7c6b8135397763a8c07` | `2026-12-14 18:05:06 -0800` | PR #42（Merged） | `6c199a760658292ba6f8a8c17fb2aea2c71d3f47` | 已删除（远程 HTTP 204 + 本地） |
| `antigravity/motion-q5-references-primitives` | `2cf4a3dab57ca74827bc1b9a4e51783da9906ac8` | `2026-12-16 21:17:28 -0800` | PR #47（Merged） | `3b0af3dcc285805ab1134952c398b77a501e95cc` | 已删除（远程 HTTP 204 + 本地） |

*(注：`git fetch origin --prune` 同步时同时清理了 7 条已在远端移除的旧跟踪引用，如 `codex/engineering-readiness-e0`、`antigravity/motion-q3-task-routing`、`antigravity/motion-q4-creative-design` 等。)*

### 4.2 保留分支与标签

- **保留分支**：`main`（长期主分支）、`antigravity/maintenance-version-deploy-governance`（本次维护 PR 活动分支）。
- **绝对保护标签（未改动）**：`motion-m8-quality-baseline`（`95592a3403943779755f6af807ec2935e3f146df`）、`v0.1.0`、`v0.2.0`、`v0.3.0`、`v0.4.0`、`v0.5.0` 及全部 GitHub Releases。

### 4.3 自动化分支治理

- **GitHub 仓库设置**：已通过 GitHub API 将 `apizeno/Canvloom` 的 `delete_branch_on_merge` 从 `false` 更新为 **`true`**（PR 合并后自动删除源分支）。
- **分支与版本规范**：已写入 `CONTRIBUTING.md`。

---

## 5. 风险与已知限制

1. **镜像体积增加**：引入 Alpine `ffmpeg`（含 `libx264` / `ffprobe` 及编解码依赖）相比原先仅含 `ca-certificates tzdata` 的空壳运行时会增加镜像体积（具体数值以 CI `docker_smoke_test.py` 实测为准），属 Motion MP4 导出与视频合成的最小必需成本。
2. **本地 Windows Docker Desktop 未运行**：本机未启动 Docker Desktop，容器实测在 GitHub Actions Ubuntu Linux 真实 Docker 环境中完成。
3. **非 root 宿主机挂载卷权限**：若用户使用宿主机 bind-mount 挂载 `/data`（而非命名卷 `canvloom_data`），需确保宿主机目录对容器 `canvloom` 用户可写；`docker-compose.yml` 默认使用命名卷不受影响。
4. **历史保留事项不变**：GSAP 3.15.1 第三方商业发布许可适用性仍待维护者确认；Q3/Q4/Q5 实验开关继续保持默认关闭；C01/C06 v1.1 保持候选状态。
