# Canvloom Motion Agent 2.5 · Q7 第一批次（M1～M2）工程验收报告（含第一轮与第二轮独立复审修复）

- **研发范围**：Q7 第一批次（M1 共享资产安全与最小 `ImageService` + M2 零付费端到端生产素材垂直切片 + 第一轮复审 P0-01～P0-05/P1 修复 + 第二轮复审 P0-06/P0-07 与 P1-06～P1-09 全项修复）
- **研发分支**：`antigravity/motion-q7-multimodal-assets`（Draft PR #50）
- **基准 `main` SHA**：`7560980f7b7cc2c2eeadae9f18a20797f9b9403f`（PR #49 Q6 结项合并）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（零修改）
- **产品版本**：`0.5.0`（未升级，未发布 Release/Tag）
- **付费模型调用次数**：`0`（全程零付费，仅使用 Mock HTTP、离线夹具与本地测试服务器）
- **默认策略与开关状态**：继续保持 `Static Compatibility`；Q3～Q7 全部实验开关默认 `false`
- **当前验收口径**：**仅完成 Q7 第一批次 M1～M2 零付费工程实现及第一、二轮独立复审问题闭环，尚未进入 M3～M6 研发及 M7 真实质量评测，等待独立技术顾问第三轮复审。**

---

## 1. 第二轮独立复审问题逐项闭环记录（P0-06、P0-07 & P1-06～P1-09）

| 复审编号 | 根因诊断 | 修复文件与实际生产调用链 | 新增测试与真实断言 |
| --- | --- | --- | --- |
| **P0-06：统一 Motion 多模态预算闭环** | 旧实现中 `GenerateMotion` 单独创建 `imgTracker`，后续 `Orchestrator.Generate` 新建独立文本 `BudgetTracker`，两套预算互不感知；`BudgetSnapshot` 缺少图像预算信息；耗时未包含生图阶段；文本失败时丢失已提交的图像账本；配置 `maxCostUsd` 硬上限时未阻断未知单价图像调用 | [budget.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/budget.go)：扩展 `BudgetPlan`（`ImageCostEnforcementStatus`）、`ImageCallLedgerEntry`、`BudgetSnapshot`（图像额度/用量/未知账本/费用执行状态）与 `BudgetTracker.ReconcileImageCall()`/`ImageLedger()`；当 `MaxCostUSD > 0` 且图像单价未知时强制 `ImageCallsCap=0` 并标记 `blocked_unknown_pricing`。<br>[orchestrator.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/orchestrator.go)：`GenerateInput.SharedTracker` 复用同一个 `BudgetTracker`，`RunReport` 汇总 `TextCalls`、`ImageCalls`、`ImageCallsCap`、`ImageUnknownUsageCalls`、`ImageLedger` 与统一总计。<br>[api/motion.go](file:///f:/Canvloom/Canvloom/internal/api/motion.go)：请求入口即记录统一 `start := time.Now()`，构建单一 `unifiedTracker` 贯穿生图与文本编排；无论成功或文本阶段失败均返回 `imageLedger` 与全链路 `durationMs`，保留历史 `Fast=1`/`Standard=6`/`Pro=9` 默认上限且失败绝不重试或退还额度 | `TestQ7M1M2EndToEndProductionSliceBudgetAndSecurityGuards`：<br>① 校验统一 `RunReport`（`textCalls=2`、`imageCalls=1`、`totalCalls=3`、`imageCallsCap=1`、`imageLedger=1`）；<br>② 校验 `maxCostUsd=1.0` 在图像单价未知时安全阻断生图（`imageCalls` 不增）；<br>③ 校验生图成功后 Mock 文本返回 502 时，错误响应仍返回 `imageLedger`（1 条）、不重试生图、自动清理临时引用使资产可删（204） |
| **P0-07：修复资产引用最终提交 fail-open** | 旧实现中 `ReassignRefsOwner` 失败仅记录日志仍返回 HTTP 200，随后 `defer` 清理临时引用，导致已返回成功作品中的图片失去删除保护 | [asset/service.go](file:///f:/Canvloom/Canvloom/internal/asset/service.go)：新增 `RemoveRefsByOwnerExceptAssets(ctx, refType, ownerID, keepAssetIDs)`。<br>[api/motion.go](file:///f:/Canvloom/Canvloom/internal/api/motion.go)：仅保留被最终 HTML 实际绑定的资产引用（先移除未使用的临时引用避免永久锁定），再执行 `ReassignRefsOwner` 绑定至正式 `runID`；若引用转移失败则保持 `runFinalized=false`（`defer` 清理临时引用）并 **fail-closed 返回 HTTP 500**（附带已发生的 `imageLedger`），绝不返回无保护的 HTTP 200 作品 | `TestQ7M1M2EndToEndProductionSliceBudgetAndSecurityGuards`：<br>注入真实 SQLite `BEFORE UPDATE ON asset_refs` 故障触发器强制 `ReassignRefsOwner` 报错，断言：① 返回 HTTP 500（非 200）；② 保留 `imageLedger`；③ 临时引用已清理，未用资产 `DELETE` 返回 `204 No Content`（不永久锁定） |
| **P1-06：SSRF 同源权限一致性补充修复** | 旧 `NewSafeOriginScopedAssetClient` URL 层按 `scheme+host+port` 判同源，但 `DialContext` 仅按 `host+port` 放行私网，同主机同端口不同协议（如 `http` 允许但跳转 `https`）存在连接层权限不一致 | [safenet.go](file:///f:/Canvloom/Canvloom/internal/protocol/safenet.go)：新增 `originScopedTransport` 与 `safeDialAuthKey` 请求级 Context，在每跳发包前按严格 `scheme+host+port` 核验后将单次授权写入 Context，`DialContext` 仅认该 Context 内的目标授权；保持云元数据 `169.254.169.254` 永久阻断、禁用环境代理、跨源剥离凭据并兼容合法本地 BYOK | `TestQ7M1SSRFProtectionAndProviderSameOriginAllowance`：<br>新增同主机同端口不同协议（`http://127.0.0.1:<port>` 放行 → `https://127.0.0.1:<port>` 阻断）与未授权 `localhost` 域名解析为私网地址阻断测试（`PASS`） |
| **P1-07：隔离正式发行构建与 Q7 测试 Harness** | 旧 `frontend/src/main.tsx` 静态导入 `Q7ProductionHarness`，正常发行包暴露 `?__q7_harness=1` 与 `window.__Q7_PROD_HARNESS__` | [main.tsx](file:///f:/Canvloom/Canvloom/frontend/src/main.tsx)：改为编译期开关 `import.meta.env.VITE_ENABLE_Q7_HARNESS === 'true'` + 动态 `import('./features/motion/Q7ProductionHarness')`，正常 `pnpm build` 将 Harness 完全 Tree-Shake。<br>[test_q7_production_frontend_e2e.py](file:///f:/Canvloom/Canvloom/scripts/test_q7_production_frontend_e2e.py)：分两段执行：① 对正常 `frontend/dist` 静态扫描与运行期访问 `/?__q7_harness=1`，断言零 `__Q7_PROD_HARNESS__`；② 在隔离临时目录以 `VITE_ENABLE_Q7_HARNESS=true` 独立构建，继续驱动真实生产组件完成全链路 E2E | `test_q7_production_frontend_e2e.py`：`releaseBuildHarnessIsolated=true`，正常生产构建 `dist/assets/index-*.js` 零 Harness 代码且运行期访问 `/?__q7_harness=1` 不暴露 `window.__Q7_PROD_HARNESS__` |
| **P1-08：修复版本与资产清单关联** | 旧 `MotionStudio.tsx` 在未命中精确版本时回退读取最后一个版本的 `assetManifest`，切换历史版本、编辑或导出时可能误用其他版本素材清单 | [MotionStudio.tsx](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/MotionStudio.tsx)：`activeVersionItem` 严格按 `version === aiVersion` 精确匹配（缺失返回空数组 `[]`，禁止静默回退至最后一个版本）；`refine`、`Local Patch` 与导出均继承当前被编辑版本的精确 `assetManifest`。<br>[Q7ProductionHarness.tsx](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/Q7ProductionHarness.tsx)：支持多版本切换与按当前选中版本导出 | `test_q7_production_frontend_e2e.py`：<br>生成包含不同 `AssetManifest` 的版本 A（`assetIdA`）与版本 B（`assetIdB`），切换到 B 再回退到 A，实测预览与 FFmpeg MP4 导出均严格使用版本 A 清单，且跨版本引用 B 资产被真实 `sandboxMaterializer` 拒绝（`dualVersionDistinctManifests=true`、`crossVersionAssetRejected=true`） |
| **P1-09：治理读取失败与哈希验证边界** | 旧逻辑未区分治理表缺失（旧资产）与数据库读取错误；`sandboxMaterializer.ts` 在 `crypto.subtle` 不可用时静默跳过哈希验证 | [api/motion.go](file:///f:/Canvloom/Canvloom/internal/api/motion.go)：明确区分 `errors.Is(gErr, asset.ErrNotFound)`（合法旧资产按 `originKind="legacy_unclassified"` 兼容）与非 `ErrNotFound` 数据库异常（fail-closed，绝不视为 `production_asset` 并记录 `degradedReasons`）；明确 `subject_anchor` 与 `reference_only` 均不自动获授生产权限。<br>[sandboxMaterializer.ts](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/sandboxMaterializer.ts)：对携带 `sha256` 的生产资产，若运行环境缺少 `crypto.subtle.digest`，fail-closed 抛出 `asset_hash_verification_unavailable` | ① `TestQ7M1M2EndToEndProductionSliceBudgetAndSecurityGuards`：实测旧资产兼容、`subject_anchor` 拒绝自动授权、以及注入损坏 `asset_governance` 触发 DB Scan 异常时 fail-closed 排除出清单并记录 `degradedReasons`；<br>② `test_q7_production_frontend_e2e.py`：实测移除 `crypto.subtle` 后真实 `materializeSandboxedMotionHtml` 返回 `asset_hash_verification_unavailable` |

---

## 2. 第一轮独立复审问题闭环摘要（P0-01～P0-05 & P1，持续保持有效）

| 复审编号 | 核心措施 | 持续验证状态 |
| --- | --- | --- |
| **P0-01：本地供应商 SSRF 重定向授权** | `NewSafeOriginScopedAssetClient` 每跳动态重验同源，跳出即撤销私网权限并剥离敏感头，禁用环境代理，永久阻断云元数据（第二轮 P1-06 进一步统一连接层与 URL 层 `scheme+host+port` 校验） | **PASS** |
| **P0-02：资产准入 fail-closed 与引用一致性** | `SaveWithGovernanceAndRef` 单事务写入并原子回滚清理孤立文件；拒绝非 PNG/JPEG 响应并保留 `usage_records` 账本 | **PASS** |
| **P0-03：Motion 图像调用预算绕过** | 强制显式 `authorizeImageGeneration=true`、Fast 模式 `imageCallsCap=0`、`unknown`/`submission_uncertain` 绝不退还预算（第二轮 P0-06 进一步收口至统一 `BudgetTracker`） | **PASS** |
| **P0-04：重做正式生产前端路径 E2E** | `test_q7_production_frontend_e2e.py` 直接执行真实 `generateMotionApi` → `sandboxMaterializer.ts` → `MotionPlayer.tsx` → `motionExporter.ts` → 后端 FFmpeg MP4 导出（第二轮 P1-07 完成发行包编译期隔离） | **PASS** |
| **P0-05：资产生命周期与历史版本清单** | 临时引用绑定至正式 `runID`、`409 Conflict` 防误删、版本级 `AssetManifest`（第二轮 P0-07 修复提交 fail-open，P1-08 修复精确版本绑定） | **PASS** |
| **P1-1～P1-5：审计严格化、格式收敛与并发锁** | `AssetManifestAudit` 仅认 `<img>`/`<image>` 并校验属性一致性、拒绝 CSS 资产引用、仅准入完整像素解码的 PNG/JPEG、Runtime 捕获期拦截缺图、`storageMu` 并发保护 | **PASS** |

---

## 3. 两类浏览器 E2E 测试的明确证明范围划分

| 测试脚本 | 定位 | 实际证明范围 | 明确不替代的内容 |
| --- | --- | --- | --- |
| [test_q7_m1_m2_e2e.py](file:///f:/Canvloom/Canvloom/scripts/test_q7_m1_m2_e2e.py) | 底层 Runtime 基础集成测试 | 验证后端 `/api/v1/motion/generate`、`ImageService`、409 引用保护、`canvloom-runtime.js` `postMessage` 桥接、确定性 `seek`、`assetStatus.failed` 上报与 `/api/v1/motion/export-mp4` FFprobe 编码 | 不替代正式前端 `sandboxMaterializer.ts`、`MotionPlayer.tsx` 与 `motionExporter.ts` 验收 |
| [test_q7_production_frontend_e2e.py](file:///f:/Canvloom/Canvloom/scripts/test_q7_production_frontend_e2e.py) | **P0-04 / P1-07 / P1-08 / P1-09 正式生产前端路径 E2E** | ① 验证正常发行包 `frontend/dist` 完全隔离测试 Harness；② 在隔离 `VITE_ENABLE_Q7_HARNESS=true` 构建中执行**真实 `generateMotionApi` → 真实 `sandboxMaterializer.ts` → 真实 `MotionPlayer.tsx` → 真实 `motionExporter.ts` → 后端 FFmpeg MP4 导出**，覆盖双版本 `AssetManifest` 切换/回退、跨版本拒绝、越权/`reference_only`/损坏图拦截、`crypto.subtle` 不可用 fail-closed 与 FFprobe 24fps 核验 | 不代表真实付费模型美学质量（留待 M7） |

---

## 4. 格式支持边界与已知限制（诚实声明）

1. **当前受支持的 Motion 生产位图格式**：仅限后端 Go 标准库完整像素解码验证且前端支持 SHA-256 核验的静态 **`image/png`**（含透明 Alpha 通道）与 **`image/jpeg`**（单图 ≤ 8 MiB，单场景总内联内存 ≤ 24 MiB）。
2. **明确标记当前不支持的能力（显式拒绝，不静默放行）**：
   - `image/webp`（后端当前仅零依赖头部尺寸检测，非完整像素解码，故未纳入 Motion 生产准入）；
   - 动态 GIF、动态 WebP；
   - `image/svg+xml` 内联生产图层（`/api/v1/assets/:id/content` 强制 `nosniff` + `sandbox` CSP + `attachment` 隔离）；
   - CSS `background-image: url(/api/v1/assets/...)` 资产引用（前后端均显式报 `unsupported_css_asset_reference` 拒绝）；
   - 非安全上下文（缺少 `crypto.subtle`）下跳过哈希校验的弱降级放行（当前明确 fail-closed 报错 `asset_hash_verification_unavailable`）；
   - 运行时动态按需拉取远程或本地资产。
3. **阶段边界**：尚未实施 M3（Q7-A 原生视觉样稿与完整 `AssetPlanner`）、M4（`replace_asset`/`set_image_frame` 对象级局部编辑）、M5/M6 完整进阶 UI 与 M7 真实质量评测；Three.js、PixiJS、音频增强、Gemini 原生出图与 `rembg` 按计划暂缓；GSAP 3.15.1 许可边界保留为独立待核验事项；真实供应商图像商业计费表尚未接入（当用户配置 `maxCostUsd` 硬上限且图像单价未知时，当前按安全阻断策略处理）。

---

## 5. 真实测试命令与结果汇总

| 检查项 | 命令 | 结果 |
| --- | --- | --- |
| Go 静态检查 | `go vet ./...` | **PASS** |
| Go 全量单测与构建 | `go test ./...` & `go build ./cmd/server`（`-race` 由 Linux GitHub Actions `backend` 执行） | **PASS** |
| 前端类型检查与发行构建 | `cd frontend && pnpm typecheck && pnpm build`（零 Harness 泄漏） | **PASS** |
| Motion Q0 交付物检查 | `python scripts/test_motion_q0.py` | **PASS** |
| Q5 参考库完整性与许可 | `python scripts/test_motion_q5_references.py` | **PASS** |
| 工程文档与边界检查 | `python scripts/test_engineering_readiness.py` | **PASS** |
| 单一真源版本一致性 | `python scripts/check_version_consistency.py`（`VERSION=0.5.0`） | **PASS** |
| 底层 Runtime 基础集成 E2E | `python scripts/test_q7_m1_m2_e2e.py`（FFprobe `960x540` / `12fps` / `3.00s` / `46478B`，`SHA-256: f4830d0037b4a5b1`） | **PASS** |
| **正式生产前端路径 E2E** | `python scripts/test_q7_production_frontend_e2e.py`（FFprobe `960x540` / `24fps` / `2.00s` / `21452B`，`SHA-256: 4f14d7ea08ae786a`，含 Harness 隔离、双版本回退、跨版本拒绝与 `crypto.subtle` fail-closed） | **PASS** |
| M8 代表示例浏览器冒烟回归 | `python scripts/e2e_smoke.py` | **PASS** |
| GitHub Actions 五项 CI | 见 PR #50 最新 HEAD 实时全绿链接 | 推送后核验 |
