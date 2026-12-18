# Canvloom Motion Agent 2.5 · Q7 第一批次（M1～M2）工程验收报告

- **研发范围**：Q7 第一批次（M1 共享资产安全与最小 `ImageService` + M2 零付费端到端生产素材垂直切片 + 开发前局部契约修订 + 长期 PR/分支治理规范持久化）
- **研发分支**：`antigravity/motion-q7-multimodal-assets`
- **基准 `main` SHA**：`7560980f7b7cc2c2eeadae9f18a20797f9b9403f`（PR #49 Q6 结项合并）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（零修改）
- **产品版本**：`0.5.0`（未升级，未发布 Release/Tag）
- **付费模型调用次数**：`0`（全程零付费，仅使用 Mock HTTP、离线夹具与本地测试服务器）
- **默认策略与开关状态**：继续保持 `Static Compatibility`；Q3～Q7 全部实验开关默认 `false`
- **当前验收口径**：**仅完成 Q7 第一批次 M1～M2 零付费工程实现与回归验证，尚未完成 Q7 整体研发（M3～M6）及真实质量评测（M7），等待独立技术顾问复审。**

---

## 1. 实际基线与具体改动范围

1. **基线核验**：建分支前实测核验 `HEAD == 7560980f7b7cc2c2eeadae9f18a20797f9b9403f`、`motion-m8-quality-baseline == 95592a3403943779755f6af807ec2935e3f146df`、`VERSION == 0.5.0`、工作树干净。
2. **开发前局部契约修订与长期规范持久化**：
   - 新增 [Q7-architecture-contract-addendum.md](file:///f:/Canvloom/Canvloom/docs/motion-quality/Q7-architecture-contract-addendum.md)（固化 9 项契约修订：权威服务端 `AssetManifest`、四层资产元数据解耦、禁止 `reference_only` 生产绑定、`subject_anchor` 显式授权禁止伪造 `user_verified`、扩展已有 `asset_refs` 实现 409 事务性引用保护、Q7-B 独立契约 vs 对象级编辑依赖、`unknown`/`submission_uncertain` 账本状态、样稿与生产素材分链真实性证据）。
   - 补齐并刷新 [CONTRIBUTING.md](file:///f:/Canvloom/Canvloom/CONTRIBUTING.md)、[AGENTS.md](file:///f:/Canvloom/Canvloom/AGENTS.md)、[agent-handoff.md](file:///f:/Canvloom/Canvloom/docs/engineering/agent-handoff.md) 与 [development-status.md](file:///f:/Canvloom/Canvloom/docs/development-status.md)。
3. **M1 改动范围**：
   - [safenet.go](file:///f:/Canvloom/Canvloom/internal/protocol/safenet.go)：新增 `NewSafeAssetHTTPClient` 与 `SameOrigin`，禁用环境代理绕过、校验 DNS 实际连接 IP、每跳重定向校验与跨域剥离敏感头。
   - [00009_q7_asset_governance.sql](file:///f:/Canvloom/Canvloom/migrations/00009_q7_asset_governance.sql)：扩展已有 `asset_refs`（`ref_type`, `owner_id`, `usage_class`，`ON DELETE RESTRICT`）并新增 1:1 `asset_governance` 表。
   - [governance.go](file:///f:/Canvloom/Canvloom/internal/asset/governance.go) & [service.go](file:///f:/Canvloom/Canvloom/internal/asset/service.go)：接入 SSRF 安全下载、静态位图真实 MIME/解码/尺寸/像素炸弹/Alpha 校验（不破坏音频/视频，不误杀纯色/透明合法图片）、事务性 `Delete` 活跃引用保护（返回 `ErrAssetInUse`）。
   - [types.go](file:///f:/Canvloom/Canvloom/internal/protocol/types.go) & [image.go](file:///f:/Canvloom/Canvloom/internal/protocol/adapters/openai/image.go)：新增 `ImageUsage` 与 `ImageResult.Model/OutputFormat/Usage` 真实解析（缺失保持 `unknown` 不伪造）。
   - [service.go](file:///f:/Canvloom/Canvloom/internal/imagegen/service.go)：抽离共享 `imagegen.Service`，复用于 Canvas `RunImageNode` 与 Motion Q7。
   - [handlers.go](file:///f:/Canvloom/Canvloom/internal/api/handlers.go) & [scheduler.go](file:///f:/Canvloom/Canvloom/internal/scheduler/scheduler.go)：`GetAssetContent` 增加 `nosniff` 与 SVG/HTML 沙盒下载隔离头；`DeleteAsset` 返回 `409 Conflict`；`RunImageNode` 复用共享 `ImageService`；`scheduler` 视频落盘改用 `SaveFromURLForProvider` 保留本地 BYOK 兼容。
4. **M2 改动范围**：
   - [spec.go](file:///f:/Canvloom/Canvloom/internal/motion/spec/spec.go) & [v2.go](file:///f:/Canvloom/Canvloom/internal/motion/spec/v2.go)：新增 `MotionAssetManifestEntry`、`ObjectAssetBinding`、`image_layer` 能力层。
   - [q7_flags.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/q7_flags.go)：Q7 双独立开关（默认全 `false`、4 级优先级、4 维状态）。
   - [asset_manifest_audit.go](file:///f:/Canvloom/Canvloom/internal/motion/critic/asset_manifest_audit.go)：后端权威 `AssetManifest` HTML 静态审计（拦截越权资产、拦截 `reference_only` 生产绑定、拦截外部 URL）。
   - [orchestrator.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/orchestrator.go) & [motion.go](file:///f:/Canvloom/Canvloom/internal/api/motion.go)：在正式 `GenerateMotion` 生产路径中打通 `ImageService → asset.Service → asset_refs → 权威 AssetManifest → Implementer → AssetManifestAudit`。
   - [sandboxMaterializer.ts](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/sandboxMaterializer.ts)、[canvloom-runtime.js](file:///f:/Canvloom/Canvloom/frontend/public/motion/canvloom-runtime.js)、[MotionPlayer.tsx](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/MotionPlayer.tsx)、[motionExporter.ts](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/motionExporter.ts)、[MotionStudio.tsx](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/MotionStudio.tsx)、[client.ts](file:///f:/Canvloom/Canvloom/frontend/src/api/client.ts)：保持 `StrictCSP` 与 `sandbox="allow-scripts"` 不放宽，依据权威 `AssetManifest` 可信内联 PNG/JPEG/WebP，运行时显式上报 `assetStatus.failed` 并硬拦截缺图 MP4 导出。

---

## 2. 安全问题、实施方案及攻击面回归测试

| 安全风险 | 实施方案 | 回归测试证据 |
| --- | --- | --- |
| `SaveFromURL` 绕过 SSRF / 代理 / 重定向 | `NewSafeAssetHTTPClient` 禁用 `HTTP_PROXY`、校验实际连接 IP、最多 5 跳且每跳重验、跨域剥离 `Authorization`/`Cookie`/`API-Key`；同源本地 BYOK 通过 `SaveFromURLForProvider` 精确白名单保留，云元数据 IP 永远阻断 | `TestQ7M1SSRFProtectionAndProviderSameOriginAllowance` (`PASS`) |
| 损坏图、伪装 HTML、超大像素炸弹 | `InspectImageBytes` 校验真实魔数 MIME、宽高上限 `8192`、像素上限 `33.5M` 与完整解码；合法纯色/透明图放行，音频/视频等非位图资产无回归 | `TestQ7M1ImageValidationAndNonRasterCompatibility` (`PASS`) |
| 恶意 SVG 同源 XSS | `GetAssetContent` 强制 `X-Content-Type-Options: nosniff`，对 `image/svg+xml` / `text/html` 等主动内容附加 `Content-Security-Policy: default-src 'none'; sandbox` 与 `Content-Disposition: attachment` | `TestQ7M1M2EndToEndProductionSliceAndSecurityGuards` (`PASS`) |
| 资产删除破坏历史作品 | 扩展 `asset_refs` 外键为 `ON DELETE RESTRICT` + 事务内检查 `asset_refs` 与 `subjects.asset_id`，活跃引用返回 `ErrAssetInUse`（HTTP `409 Conflict`），无强制绕过 | `TestQ7M1TransactionalReferenceProtection` & `test_q7_m1_m2_e2e.py` (`409` `PASS`) |
| 模型伪造资产 ID / `reference_only` 偷渡 / 外部图片 URL | 后端 `AuditHTMLAssetManifest` + 前端 `sandboxMaterializer.ts` 双重对照权威 `AssetManifest` 强拦截 | `TestQ7M2AssetManifestAuditBlocksUnauthorizedAndReferenceOnly` (`PASS`) |

---

## 3. 共享 `ImageService` 真实调用链

```text
Canvas Image Node (POST /projects/:id/nodes/:nodeId/image) ──┐
                                                             ├──> imagegen.Service.Generate()
Motion Q7-B (POST /motion/generate, opt-in) ─────────────────┘
  -> router.Engine.Resolve(modality="image")
  -> openai.ImageAdapter / fal.QueueAdapter (真实解析 modelReturned & usage, 缺失标 unknown)
  -> asset.Service.SaveFromBytes / SaveFromURLForProvider (SSRF + 解码 + 尺寸 + Alpha)
  -> asset.Service.SetGovernance + AddRef (事务性锁定 asset_refs)
  -> usage.Service.Log (succeeded / failed / rejected_by_gate / canceled / submission_uncertain)
```

验证：`TestSharedImageServiceGeneratePersistAndUsage`（Mock HTTP 实测验证 Authorization、modelRequested/modelReturned、usage tokens、64×36 持久化、`asset_governance` 写入及删除阻断）。

---

## 4. 最小生产素材闭环、MP4、抽帧、确定性 Seek 与运行时证据

由 [test_q7_m1_m2_e2e.py](file:///f:/Canvloom/Canvloom/scripts/test_q7_m1_m2_e2e.py) 经真实编译 Go Server + Mock HTTP + 真实 Chromium + FFmpeg + FFprobe 实测验证：

- **正式编排路径**：`POST /api/v1/motion/generate`（`enableMultimodalAssets=true`）触发 `1` 次 Mock 图像调用 + 文本模型生成，返回权威 `assetManifest`（`authorizedForProduction=true`）、`assetManifestAudit.passed=true`、`q7Flags.activeInRun.multimodalAssets=true`。
- **409 引用保护**：对生成的生产素材执行 `DELETE /api/v1/assets/<id>` 返回 HTTP `409 Conflict`。
- **严格隔离播放**：`sandbox="allow-scripts"`（无 `allow-same-origin`）+ `StrictCSP` 未放宽；`canvloom-ready` 回报 `hasBridge=true`、`assetStatus={total:1, loaded:1, failed:[]}`。
- **确定性 Seek 与真实运动**：同一时间点 `t=1.5s` 连续两次 `seek` 抽帧像素完全一致（`deterministicSeek=true`）；首尾帧产生明确像素变化（绑定图片沿路径位移/缩放/旋转）。
- **负向缺图诊断**：注入损坏图片数据后，`canvloom-runtime.js` 明确在 `assetStatus.failed` 上报失败（`brokenImageDetected=true`），`motionExporter.ts` 硬拦截阻止假成功导出。
- **FFmpeg MP4 与 FFprobe 核验**：经正式 `/api/v1/motion/export-mp4` 导出真实 H.264 MP4，FFprobe 实测 `960x540`、`fps=12/1`、`duration=3.00s`、`bytes=46478`（`SHA-256: f4830d0037b4a5b1...`）。

---

## 5. 旧功能兼容与历史保护验证

- `motion-m8-quality-baseline` 保持 `95592a3403943779755f6af807ec2935e3f146df` 未改动。
- `VERSION` 保持 `0.5.0`；`python scripts/check_version_consistency.py` **PASS**。
- `python scripts/test_motion_q0.py` **PASS**（保留 8 个 M8 示例与 Q0 全部契约断言）。
- `python scripts/test_motion_q5_references.py` **PASS**（6 个正式参考案例哈希与许可零漂移）。
- `python scripts/test_engineering_readiness.py` **PASS**。
- `python scripts/e2e_smoke.py`（既有工作台烟雾回归与 MP4 导出）**PASS**。
- 默认 `enableMultimodalAssets=false` 时实测 `imageCalls == 0`，历史 `Static Compatibility` 与 Fast/Standard/Pro 预算零变化。

---

## 6. 已知限制、尚未完成事项与后续建议

1. **当前阶段边界**：本批次仅完成 M1～M2 最小工程切片，**尚未实施** M3（Q7-A 原生视觉样稿与完整 `AssetPlanner` 闭环）、M4（`replace_asset`/`set_image_frame` 对象级局部编辑）、M5/M6 完整前端进阶控制面板，亦**未执行** M7 真实付费质量消融评测。
2. **资产格式边界**：当前可信宿主 `sandboxMaterializer.ts` 仅支持静态 `image/png`、`image/jpeg`、`image/webp`（单图 ≤ 8 MiB，单场景总计 ≤ 24 MiB）；动态 GIF、SVG 内联生产图层、CSS `background-image: url(...)` 资产替换与运行时动态加载均明确标记为**当前不支持**，需在后续阶段专项评估后再扩展。
3. **暂缓事项**：Three.js 真实 3D 切片、PixiJS、音频增强、Gemini 原生出图协议与 `rembg` 均按批准计划暂缓；GSAP 3.15.1 许可适用性继续保留为独立待核验事项。

---

## 7. 真实测试命令与结果汇总

| 命令 | 结果 | 说明 |
| --- | --- | --- |
| `go vet ./...` | **PASS** | 零静态告警 |
| `go test ./...` | **PASS** | 含 `asset` / `imagegen` / `api` / `project` / `scheduler` 全部既有与 Q7 新增用例（注：本地 Windows 无 CGO，`-race` 由 Linux GitHub Actions `backend` CI 执行） |
| `go build ./cmd/server` | **PASS** | 二进制编译通过 |
| `cd frontend && pnpm typecheck && pnpm build` | **PASS** | TypeScript 零报错，生产包构建通过 |
| `python scripts/test_motion_q0.py` | **PASS** | Q0 交付物与契约检查通过 |
| `python scripts/test_motion_q5_references.py` | **PASS** | Q5 参考库完整性与许可通过 |
| `python scripts/test_engineering_readiness.py` | **PASS** | 工程交接与边界检查通过 |
| `python scripts/check_version_consistency.py` | **PASS** | 单一真源 `VERSION=0.5.0` 通过 |
| `python scripts/test_q7_m1_m2_e2e.py` | **PASS** | Q7 M1-M2 真实生产路径 Chromium + FFmpeg + FFprobe 端到端通过 |
| `python scripts/e2e_smoke.py` | **PASS** | 既有工作台基线 E2E 零回归 |
| GitHub Actions 5 项 CI | 见 Draft PR 实时检查链接 | 推送后核验 `backend` (`-race`) / `frontend` / `motion-q0` / `engineering-docs` / `browser-e2e` 全绿 |
