# Canvloom Motion Agent 2.5 · Q7 M5 产品交互与扩展管理工程验收报告

- **所属阶段**：Q7 · M5 渐进式产品交互与 Blender 按需扩展管理
- **研发分支 / Draft PR**：`antigravity/motion-q7-multimodal-assets` / Draft PR #50
- **产品版本 / 默认策略**：`0.5.0` / `Static Compatibility`（Q3～Q7、`enableThreeHybrid` 与 Blender 扩展默认全部关闭）
- **付费模型调用次数**：`0`

---

## 一、普通用户渐进式创作体验

- 保持「一句自然语言即可开始创作」零门槛原则：普通用户默认走标准二维程序化动效，无需理解 MotionSpec、GLB 节点结构、Three.js API、Blender Python 或 AssetManifest。
- 在 `frontend/src/features/motion/MotionStudio.tsx` 新增默认折叠的 `Q7 进阶创作与扩展管理`（`data-testid="q7-experimental-panel"`），清晰区分：
  - 标准二维程序化动效（默认开启）
  - 原生视觉样稿引导（`Q7-A`，默认关闭）
  - 多模态生产素材融合（`Q7-B`，默认关闭）
  - 实验性真三维混合动效（`Three.js`，默认关闭）
  - 可选外部三维扩展管理（`BlenderExtensionPanel`）

---

## 二、Blender 按需安装与统一扩展管理（严格遵守 P0-26 边界）

- **后端托管安装契约**（`internal/motion/blender/install.go`、`internal/api/extensions.go`、`internal/api/router.go`）：
  - 新增 `POST /api/v1/extensions/blender/install`（强制要求 `confirmed: true`、主机管理员授权 `CANVLOOM_ENABLE_BLENDER_EXTENSION=true`、支持部署模式检测；仅从 `blender.org` 官方锁定 URL 下载并强制核验官方 SHA-256 `82e791475779a7342424a480bdde9a20b43710da9264c60346125aa16cd910cb` 后防 Zip-Slip 解压至隔离目录 `data/extensions/blender/4.2.23/`）、`POST /api/v1/extensions/blender/install/cancel`、`DELETE /api/v1/extensions/blender/install`。
  - **部署模式区分**：自动区分 `local_windows`、`local_darwin`、`local_linux`、`docker_container`、`remote_server`；Docker 与远程服务端明确标为 `onlineInstallSupported: false`，返回管理员部署指引，绝不放宽浏览器权限。
  - **托管与外部安装隔离**：`ExtensionStatus.managedInstall` 明确区分 Canvloom 托管扩展目录与外部已有安装；卸载接口仅允许删除 Canvloom 托管目录，拒绝误删用户原有 Blender 安装。
- **前端扩展管理面板**（`frontend/src/features/motion/BlenderExtensionPanel.tsx` + `frontend/src/api/client.ts`）：
  - 双语（中/英）语义 CSS 变量界面，完整呈现安装状态、版本、托管/外部来源、部署模式与管理员指引、检测已有安装、受信任本地路径保存、下载体积/磁盘/SHA-256 提示与显式确认勾选、「下载并安装 Blender」、实时进度条与取消、启用/禁用、以及仅对托管副本可见的「卸载托管副本」按钮。

---

## 三、自动化验证

- `go test ./internal/motion/blender/... ./internal/api -run TestQ7M45C2`：`PASS`（覆盖未授权 `403`、未确认 `confirmed=false` 返回 `400`、远程非 loopback 返回 `403`）。
- `cd frontend && pnpm typecheck && pnpm build`：`PASS`（0 TypeScript 错误，主包稳定）。
