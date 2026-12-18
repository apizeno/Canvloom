# Canvloom Motion Agent 2.5 · Q7 第一批次（M1～M2）工程验收报告（含第一轮独立复审修复）

- **研发范围**：Q7 第一批次（M1 共享资产安全与最小 `ImageService` + M2 零付费端到端生产素材垂直切片 + 第一轮独立技术顾问复审 P0-01～P0-05 与 P1 全项修复）
- **研发分支**：`antigravity/motion-q7-multimodal-assets`（Draft PR #50）
- **基准 `main` SHA**：`7560980f7b7cc2c2eeadae9f18a20797f9b9403f`（PR #49 Q6 结项合并）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（零修改）
- **产品版本**：`0.5.0`（未升级，未发布 Release/Tag）
- **付费模型调用次数**：`0`（全程零付费，仅使用 Mock HTTP、离线夹具与本地测试服务器）
- **默认策略与开关状态**：继续保持 `Static Compatibility`；Q3～Q7 全部实验开关默认 `false`
- **当前验收口径**：**仅完成 Q7 第一批次 M1～M2 零付费工程实现、第一轮复审问题闭环与离线回归验证，尚未完成 Q7 整体研发（M3～M6）及真实质量评测（M7），等待独立技术顾问复审。**

---

## 1. 第一轮独立复审问题逐项闭环记录（P0-01～P0-05 & P1）

| 复审编号 | 根因诊断 | 修复文件与方案 | 实际测试与证据 |
| --- | --- | --- | --- |
| **P0-01：本地供应商 SSRF 重定向授权** | 旧 `SaveFromURLForProvider` 仅在初始 URL 判定同源后即切至全局 `allowPrivate=true`，导致合法本地供应商 A 302 重定向到未授权私网服务 B 时继承私网权限 | [safenet.go](file:///f:/Canvloom/Canvloom/internal/protocol/safenet.go) 新增 `NewSafeOriginScopedAssetClient(allowedPrivateOrigin)`，在 `CheckRedirect` 每跳与 `DialContext` 实际连接均动态重验是否严格同源（scheme + host:port），跳出即撤销私网权限并剥离 `Authorization`/`Cookie`/`API-Key`，禁用环境代理，永久阻断 `169.254.169.254`；[asset/service.go](file:///f:/Canvloom/Canvloom/internal/asset/service.go) 切换接入 | `TestQ7M1SSRFProtectionAndProviderSameOriginAllowance`（实测本地供应商 A 302 到未授权本地服务 B 返回 `ErrBlockedOutboundTarget` 且服务 B 零命中，同源 A→A 正常放行） |
| **P0-02：资产准入 fail-closed 与引用一致性** | 旧 `SaveFromReader` 忽略 `asset_governance` 写入错误，`imagegen.Service.persistOne` 忽略 `SetGovernance`/`AddRef` 错误，且存在单连接 SQLite 回滚死锁隐患 | [asset/service.go](file:///f:/Canvloom/Canvloom/internal/asset/service.go) 新增原子 `SaveWithGovernanceAndRef` / `SaveFromURLForProviderWithGovernanceAndRef`（单事务写 `assets` + `asset_governance` + `asset_refs`，任一失败先 `tx.Rollback()` 再清理孤立物理文件，绝不返回可用资产）；[imagegen/service.go](file:///f:/Canvloom/Canvloom/internal/imagegen/service.go) 强制 `requireMotionRaster=true` 拒绝非 PNG/JPEG 响应并保留 `usage_records` 的 `rejected_by_gate` 账本 | `TestQ7P02FailClosedGovernanceAndConcurrentSaveDelete`、`TestSharedImageServiceRejectsNonImageAndKeepsUsageLedger`（`PASS`） |
| **P0-03：Motion 图像调用预算绕过** | 旧 `api/motion.go` 在预算体系外直接调用 `ImageService`，允许 Fast 模式发起额外图像调用，且未强制费用授权 | [budget.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/budget.go) 新增 `AuthorizeImageGeneration`、`MaxImageCalls`、`ImageCallsCap`（Fast 恒为 `0`，未显式授权恒为 `0`，Standard/Pro 显式授权默认 `1`/`2`）与 `ReserveImageCall`/`ReconcileImageCall`（`unknown`/`submission_uncertain` 绝不退还预算或重试）；[api/motion.go](file:///f:/Canvloom/Canvloom/internal/api/motion.go) 强制前置预算与授权门禁，环境变量不再等同费用授权 | `TestQ7M1M2EndToEndProductionSliceBudgetAndSecurityGuards`（全覆盖默认关闭、Fast 阻断、仅 env 无授权阻断、`maxImageCalls=0` 阻断、全局禁用阻断、Standard 合法调用 1 次成功） |
| **P0-04：重做正式生产前端路径 E2E** | 旧 `test_q7_m1_m2_e2e.py` 在测试脚本内自行内联图片与脚本，不能作为正式前端播放器与导出器的完整验收证据 | 新增零复制挂载宿主 [Q7ProductionHarness.tsx](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/Q7ProductionHarness.tsx)（`?__q7_harness=1`）+ [test_q7_production_frontend_e2e.py](file:///f:/Canvloom/Canvloom/scripts/test_q7_production_frontend_e2e.py)，直接调用**真实编译产出的 `generateMotionApi`、`sandboxMaterializer.ts`、`MotionPlayer.tsx`、`motionExporter.ts`** 与后端 FFmpeg 导出，并纳入 `.github/workflows/ci.yml` | 实测 `PASS`：FFprobe `960x540` / `24fps` / `2.00s` / `23432B`（`SHA-256: 3aec24188cb31a9b`），`sandbox="allow-scripts"`、`StrictCSP`、重复 `seek` 确定性、运动可见、越权/参考图/损坏图全部被真实模块拦截 |
| **P0-05：资产生命周期与历史版本清单** | `pendingRunOwnerID` 未绑定至正式 `runID`、失败未清理临时引用、用户已有素材未写引用保护、前端全局单一 `assetManifest` 切换版本易串台 | [api/motion.go](file:///f:/Canvloom/Canvloom/internal/api/motion.go) 增加 `defer` 失败/未使用自动清理 `RemoveRefsByOwner`、成功时 `ReassignRefsOwner` 绑定至正式 `runID`、已有 `AuthorizedAssetIDs` 事务性写 `asset_refs`；[quality_run.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/quality_run.go) `CandidateRevision` 独立存 `AssetManifest`；[MotionStudio.tsx](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/MotionStudio.tsx) 将 `assetManifest` 绑定至 `versionHistory` 每条版本项，废除全局单一状态 | `TestQ7M1M2EndToEndProductionSliceBudgetAndSecurityGuards` 验证 `refs[0].OwnerID == runID` 且 DELETE 返回 `409 Conflict`；`pnpm typecheck && pnpm build` 通过 |
| **P1-1～P1-9：审计严格化、格式收敛、SHA-256、不安全候选拒绝、捕获拦截与并发锁** | 普通 `<div>` 误计绑定、WebP 仅头部校验被混充完整解码、缺图未在捕获阶段阻断、并发保存/删除共享物理文件缺锁 | ① [asset_manifest_audit.go](file:///f:/Canvloom/Canvloom/internal/motion/critic/asset_manifest_audit.go) 仅认 `<img>`/`<image>`，校验 `data-cv-asset-id`/`src`/`data-cv-obj` 一致性，拒绝 CSS `url(/api/v1/assets/...)`，标注 `StaticOnly=true` 与 `EvidenceStage`；② [governance.go](file:///f:/Canvloom/Canvloom/internal/asset/governance.go) 与 [sandboxMaterializer.ts](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/sandboxMaterializer.ts) 统一收紧为完整像素解码的 `image/png`、`image/jpeg`，前端增加 `SHA-256` 校验与按哈希缓存；③ [MotionPlayer.tsx](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/MotionPlayer.tsx) 校验失败时拒绝加载不安全 HTML；④ [canvloom-runtime.js](file:///f:/Canvloom/Canvloom/frontend/public/motion/canvloom-runtime.js) 在 `canvloom-capture-frame` 捕获前后拦截缺图报错；⑤ [asset/service.go](file:///f:/Canvloom/Canvloom/internal/asset/service.go) 加 `storageMu` 保护并发保存/删除 | `TestQ7M2AssetManifestAuditStrictChecks`、`TestQ7P02FailClosedGovernanceAndConcurrentSaveDelete`、`test_q7_production_frontend_e2e.py` 全部 `PASS` |

---

## 2. 两类浏览器 E2E 测试的明确证明范围划分

| 测试脚本 | 定位 | 实际证明范围 | 明确不替代的内容 |
| --- | --- | --- | --- |
| [test_q7_m1_m2_e2e.py](file:///f:/Canvloom/Canvloom/scripts/test_q7_m1_m2_e2e.py) | 底层 Runtime 基础集成测试 | 验证后端 `/api/v1/motion/generate`、`ImageService`、409 引用保护、`canvloom-runtime.js` `postMessage` 桥接、确定性 `seek`、`assetStatus.failed` 上报与 `/api/v1/motion/export-mp4` FFprobe 编码 | 不替代正式前端 `sandboxMaterializer.ts`、`MotionPlayer.tsx` 与 `motionExporter.ts` 验收 |
| [test_q7_production_frontend_e2e.py](file:///f:/Canvloom/Canvloom/scripts/test_q7_production_frontend_e2e.py) | **P0-04 正式生产前端路径 E2E** | 通过编译后的 `frontend/dist` + `/?__q7_harness=1` 直接执行**真实 `generateMotionApi` → 真实 `sandboxMaterializer.ts` → 真实 `MotionPlayer.tsx` → 真实 `motionExporter.ts` → 后端 FFmpeg MP4 导出**，覆盖正向播放/运动/重复 `seek`/FFprobe 24fps 核验及越权/`reference_only`/损坏图硬拦截 | 不代表真实付费模型美学质量（留待 M7） |

---

## 3. 格式支持边界与已知限制（诚实声明）

1. **当前受支持的 Motion 生产位图格式**：仅限后端 Go 标准库完整像素解码验证且前端支持 SHA-256 核验的静态 **`image/png`**（含透明 Alpha 通道）与 **`image/jpeg`**（单图 ≤ 8 MiB，单场景总内联内存 ≤ 24 MiB）。
2. **明确标记当前不支持的能力（显式拒绝，不静默放行）**：
   - `image/webp`（后端当前仅零依赖头部尺寸检测，非完整像素解码，故未纳入 Motion 生产准入）；
   - 动态 GIF、动态 WebP；
   - `image/svg+xml` 内联生产图层（`/api/v1/assets/:id/content` 强制 `nosniff` + `sandbox` CSP + `attachment` 隔离）；
   - CSS `background-image: url(/api/v1/assets/...)` 资产引用（前后端均显式报 `unsupported_css_asset_reference` 拒绝）；
   - 运行时动态按需拉取远程或本地资产。
3. **阶段边界**：尚未实施 M3（Q7-A 原生视觉样稿与完整 `AssetPlanner`）、M4（`replace_asset`/`set_image_frame` 对象级局部编辑）、M5/M6 完整进阶 UI 与 M7 真实质量评测；Three.js、PixiJS、音频增强、Gemini 原生出图与 `rembg` 按计划暂缓；GSAP 3.15.1 许可边界保留为独立待核验事项。

---

## 4. 真实测试命令与结果汇总

| 检查项 | 命令 | 结果 |
| --- | --- | --- |
| Go 静态检查 | `go vet ./...` | **PASS** |
| Go 全量单测 | `go test ./...`（覆盖 P0-01/02/03/05 与 P1 全项；`-race` 由 Linux GitHub Actions `backend` 执行） | **PASS** |
| 前端类型检查与生产构建 | `cd frontend && pnpm typecheck && pnpm build` | **PASS** |
| Motion Q0 交付物检查 | `python scripts/test_motion_q0.py` | **PASS** |
| Q5 参考库完整性与许可 | `python scripts/test_motion_q5_references.py` | **PASS** |
| 工程文档与边界检查 | `python scripts/test_engineering_readiness.py` | **PASS** |
| 单一真源版本一致性 | `python scripts/check_version_consistency.py`（`VERSION=0.5.0`） | **PASS** |
| 底层 Runtime 基础集成 E2E | `python scripts/test_q7_m1_m2_e2e.py`（FFprobe `960x540` / `12fps` / `3.00s` / `46478B`） | **PASS** |
| **P0-04 正式生产前端路径 E2E** | `python scripts/test_q7_production_frontend_e2e.py`（FFprobe `960x540` / `24fps` / `2.00s` / `23432B`） | **PASS** |
| GitHub Actions 五项 CI | 见 PR #50 最新 HEAD 实时全绿链接 | 推送后核验 |
