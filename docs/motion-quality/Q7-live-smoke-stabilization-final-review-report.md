# Canvloom Motion Agent 2.5 · Q7 Live Smoke Stabilization 最终复审收尾报告

- **日期**：2026-12-20
- **研发分支 / Draft PR**：`antigravity/motion-q7-multimodal-assets` / PR #50（保持 `DRAFT`）
- **上一轮审查基线 HEAD**：`91497bc05337d70cc8793c0bacebe7d27abf113e`（CI Run `50578371991` 五项全绿）
- **本轮付费模型调用次数**：**`0` 次**（文本 `0` 次、图像 `0` 次；未消耗首轮剩余文本额度，未触碰或覆盖 `data/motion-quality/q7-live-smoke-20261219/` 原件）
- **人工质量评价结论**：`humanQualityImproved = "not_evaluated"`（等待维护者人工盲评）
- **版本与保护基线**：`VERSION=0.5.0`、`motion-m8-quality-baseline` = `95592a3403943779755f6af807ec2935e3f146df`、`Static Compatibility`（Q3～Q7 实验开关默认关闭）、8 个 M8 示例与历史冻结证据零修改。

---

## 1. 限定范围复审修复矩阵（P0-13～P0-15、P1-22～P1-23）

| 编号 | 问题描述与根因 | 修复方案与生产代码位置 | 回归验证与证据 |
| --- | --- | --- | --- |
| **P0-13** | `styleframeAssetId` 复用路径未校验磁盘文件真实 SHA-256、未建立本次运行的临时引用保护，且错误标记 `ImageGenerated=true` | `internal/api/motion.go`：`attachPersistedStyleframe()` 在冻结/发送前校验磁盘文件真实 SHA-256 与像素解码；复用时显式通过 `h.assets.AddRef(..., RefType: "motion_run", OwnerID: pendingRunOwnerID, UsageClass: "reference_only")` 建立独立临时引用（成功转正、失败/取消仅清理本次临时引用），并严格区分 `ImageAPICalled=false`、`ImageGenerated=false`、`ReusedExistingStyleframe=true`、`ReuseRefPinned=true`、`ReusedFromAssetID=a.ID`；复用失败绝不自动触发新图像生成 | `TestQ7Stabilization_P010_MultiChannelRoutingAndGeminiInlineData` 新增无其他永久引用的孤儿样稿复用（`409 Conflict` 保护验证）、磁盘损坏/哈希篡改拒绝且 `0` 新生图验证（**PASS**） |
| **P0-14** | 补全对象时授予了未经证明的 `position`/`scale`/`visibility`/`zIndex`；Spec 已声明对象未核验 DOM 真实绑定；`EditableImageLayerReady` 未限定本次对应生产素材；真实 S02 嵌套容器触发 `non_target_object_mutated` | `internal/motion/agent/q7_multimodal.go`：`ReconcileProductionAssetObjects()` 对 Spec 已声明对象同步核验真实 DOM 唯一 `<img>` 与场景归属；保守补全仅授予 `["replace_asset", "set_image_frame"]` 并记录 `ReconciliationDegradedNote`；`orchestrator.go` 将 `EditableImageLayerReady` 严格限定为本次对应生产素材（`EditableImageLayerObjectID`）；`internal/motion/patch/patch.go` 改进 `snapshotNonTargetSubtrees()`（`renderSubtreeMaskingTargets`）在严格哈希保护父容器自身属性、文本与非目标兄弟节点的同时，屏蔽显式目标子对象内部变更 | Go 单测覆盖 Spec-only 未绑定拒绝、真实 S02 离线副本；新增独立脚本 `scripts/test_q7_real_s02_offline_m4_e2e.py` 在真实 S02 隔离副本上完成 `reconcile → replace_asset → set_image_frame → 3 时间点 action='verify' → FFmpeg MP4 → undo → FFmpeg MP4` 全闭环（**PASS**，详见第 2 节） |
| **P0-15** | 缺少仅执行 S03 样稿复用且图像硬上限为 `0` 的独立执行模式 | `scripts/run_q7_live_smoke.py` 新增 `--s03-reuse-only` 与 `--styleframe-asset-id`（默认 `ast_f5b2b56d-3698-4559-bc2b-fa368884227f`）：仅运行 `S03`，`maxTotalImageCalls=0`、`authorizeImageGeneration=false`，`verify_live_route_config()` 零付费预检强制校验模型绑定通道（`m.channelId == channelId`）、启用状态、`gemini.generate` 协议与视觉能力，采用独立 `q7-s03-reuse-smoke-<batchId>` 目录 | `scripts/test_q7_live_smoke_guards.py`（含 `s03_reuse_only` 预检与无视觉模型拒绝）与 `python -u scripts/run_q7_live_smoke.py --mode mock --s03-reuse-only`（仅提交 1 个 S03、**`imgCalls=0`**、`proto=gemini.generate`、真实 Gemini `inlineData`、`render=VALID`、`repeatSeekDiff=0.0`）全部 **PASS** |
| **P1-22** | 已注册模型禁用、绑定通道禁用或注册表查询失败时，手动路由静默回退到 `openai.chat` | `internal/router/router.go`：注册表查询失败直接返回错误；若 `(providerId, modality, model)` 命中已注册模型但模型禁用或绑定通道禁用/不兼容，fail-closed 拒绝静默切换协议；未注册 BYOK 模型仍保留原有回退兼容 | `internal/router/router_test.go` 新增禁用模型、禁用绑定通道、显式通道覆写、注册表 `DROP TABLE` 故障注入 4 项回归测试（**PASS**） |
| **P1-23** | 派生附件此前以伪造 `a.ID + "-derived-ref"` 写入 `AssetManifest`；损坏原图未硬拒绝 | `internal/motion/agent/q7_multimodal.go`：`PrepareStyleframeAttachment()` 校验空字节、8 MiB 上限、真实 `http.DetectContentType`（仅 PNG/JPEG）与完整 `image.Decode()`，损坏文件直接返回错误；新增独立非持久化证据结构 `StyleframeDerivedAttachmentEvidence`（`PersistedInDB=false`）；`spec.MotionAssetManifestEntry.DerivedAttachmentSHA256s` 与 `critic.AuditHTMLAssetManifest` 同时拦截原图与派生图字节内联偷渡 | `TestQ7Stabilization_P010_MultiChannelRoutingAndGeminiInlineData` 与 `TestQ7Stabilization_P011_ReconcileRejectsUnsafeCasesAndRealS02Offline` 验证无伪造 `-derived-ref` 条目、派生 JPEG 内联偷渡被拦截、损坏字节返回错误（**PASS**） |

---

## 2. 严格区分五类验证口径

### 2.1 工程验证（本地 + CI）
- `go vet ./...`、`go test ./...`（含 `internal/router`、`internal/api`、`internal/motion/patch`、`internal/motion/agent` 新增回归）、`go build ./cmd/server`：**PASS**。
- `cd frontend && pnpm typecheck && pnpm build`：**PASS**。
- `test_motion_q0.py`、`test_motion_q5_references.py`、`test_engineering_readiness.py`、`check_version_consistency.py`：**PASS**。

### 2.2 Mock 自动化测试（0 付费）
- `scripts/test_q7_live_smoke_guards.py`（P0-12 / P0-15 / P1-20 故障注入）：**PASS**。
- `python -u scripts/run_q7_live_smoke.py --mode mock --s03-reuse-only`（P0-15 单样本 S03 零生图复用，实际 `textCalls=2`、`imgCalls=0`、`proto=gemini.generate`、`render=VALID`、`repeatSeekDiff=0.0`）：**PASS**。

### 2.3 真实历史作品离线验证（P0-14 真实 S02 隔离副本，0 付费）
- 执行命令：`python -u scripts/test_q7_real_s02_offline_m4_e2e.py`（严格只读 `data/motion-quality/q7-live-smoke-20261219/S02/`，零修改冻结目录；CI 中本地冻结文件缺失时显式输出 `SKIPPED_LOCAL_FROZEN_ARTIFACT_ABSENT`，绝不冒充通过）。
- **额外真实安全拦截验证**：首次使用 `zoom=1.12` 时，真实 Q6 运行时安全门禁准确捕获 `obj-hero-asset-1` 在 `t=3.20s` 对 `overflow:hidden` 父容器与右视口边界的溢出裁切，自动回退至 `rev-000` 并恢复权威清单（`verifyRolledBack=true`）。
- **合法构图全闭环实测结果**（`fit="cover", zoom=1.0, posX=55, posY=45`，3 时间点 `0.9s / 1.8s / 3.2s`，不放宽任何运行时校验）：
  - 对账结果：`plannedInSpec=false` → `reconciledIntoSpec=true` → `editableImageLayerReady=true`（`obj-hero-asset-1`，保守能力 `[replace_asset, set_image_frame]`）；
  - `action='verify'`：**PASS**（`verifyRolledBack=false`）；
  - 像素变化与撤销恢复：`pixelDiffOrigVsPatchedAt3_2s = 28.9772`、`pixelDiffOrigVsUndoAt3_2s = 0.0`；
  - MP4 完整性与哈希（均为 `960×540 @ 24fps, 8.0s` H.264，FFmpeg 零报错解码，`repeatSeekDiff=0.0`）：
    - 编辑前 `original.mp4` SHA-256：`825a2ca2ca71d56757f1989ba07e1a6fc428e9e248b6c2fa0eb79ffd5089314a`
    - 编辑后 `patched.mp4` SHA-256：`c9137e4656feb5d2e2cda15e86f1e371703dcc3e8ab30b83866e3017b4146964`
    - 撤销后 `undo_restored.mp4` SHA-256：`825a2ca2ca71d56757f1989ba07e1a6fc428e9e248b6c2fa0eb79ffd5089314a`（**与原片逐字节一致**）
  - 证据保存目录：`data/motion-quality/q7-real-s02-offline-m4-evidence/`（`real_s02_offline_m4_summary.json`）。

### 2.4 未来待执行的真实 S03 零生图补证命令（本轮未执行，等待维护者授权）

#### 真实 S03 样稿离线预检证据（0 付费，只读核验）
- **Asset ID**：`ast_f5b2b56d-3698-4559-bc2b-fa368884227f`
- **原图规格**：`1672×941`、`image/png`、`1,827,384` bytes（`1.74 MiB`），磁盘 SHA-256 = `e9cf4677e381a367cde114b5dfb2e0c82b625575c361e7aafbfbffc289ac7f82`（与数据库记录一致）；治理状态 `origin_kind="ai_generated"`、`usage_class="reference_only"`、`verified=true`；当前现有引用数为 `0`（复用时由 P0-13 建立独立临时引用并随成功提交转正）。
- **Go `PrepareStyleframeAttachment` 派生附件预检**：`derived=true`、`1280×720`、`image/jpeg`（`q=90`）、`145,235` bytes（体积缩减 `92.1%`）、派生 SHA-256 = `48907447afee11e556332ec609a3b80cf87c88cbd2a92a70843d2735d2d4e636`（非持久化，通过 `DerivedAttachmentSHA256s` 阻断内联偷渡）。

#### 两项 S03 前置执行门禁收尾（已通过零付费测试）
1. **严格样稿复用失败即停门禁（`internal/api/motion.go`）**：新增可选请求字段 `strictStyleframeReuse`（普通产品创作默认 `false` 不受影响）；开启 `strictStyleframeReuse=true` 后，若样稿缺失、治理不符、磁盘 SHA-256 缺失/不一致、解码失败、临时引用建立失败或无法构造附件，在首次文本模型调用前直接返回 `HTTP 422`（`textCallsUsed=0, imageCallsUsed=0`，`TestQ7Stabilization_P010_MultiChannelRoutingAndGeminiInlineData` 实测 **PASS**）。
2. **S03 单样本执行器最终门禁（`scripts/run_q7_live_smoke.py`）**：默认 `--max-text-calls=2`、`maxTotalImageCalls=0`、`strictStyleframeReuse=true`；`extract_call_counts` 拒绝空白/不完整/负数/矛盾 `RunReport`；`validate_resolved_route_and_caps` 强制核验非空 `resolvedProviderId`/`resolvedChannelId`/`resolvedProtocolType` 及调用上限；`evaluate_s03_reuse_verdict` 必须验证样稿真实复用并送达 Gemini 多模态请求后才输出 `Verdict=PASS`；`run-manifest.json` 仅记录 `["S03"]` 与实际单样本上限（`test_q7_live_smoke_guards.py` 与 `--mode mock --s03-reuse-only` 全部 **PASS**：`Verdict=PASS, Cumulative textCalls=2/2, imageCalls=0/0`）。

#### 最终可执行命令（等待维护者另行授权付费）
```powershell
python -u scripts/run_q7_live_smoke.py `
  --mode live `
  --s03-reuse-only `
  --max-text-calls 2 `
  --provider-id "<MAINTAINER_PROVIDER_ID>" `
  --channel-id "<MAINTAINER_GEMINI_GENERATE_CHANNEL_ID>" `
  --expected-text-protocol "gemini.generate" `
  --text-model "gemini-4-neon" `
  --styleframe-asset-id "ast_f5b2b56d-3698-4559-bc2b-fa368884227f" `
  --batch-id "s03-reuse-verify-01"
```
- **预算与调用链参数**：
  - 图像调用硬上限：**`0`**（`authorizeImageGeneration=false`，`maxImageCalls=0`）；
  - 文本调用硬上限：**`2`**（预期调用链：Planning `1` 次 + Implementing `1` 次，关闭 QualityLoop 与自动重试）；
  - 阶段输出 Token 上限（保持产品默认值，由 `BudgetPlanner` 在 `MotionSpecV2 + gemini-4-* SharedReasoningOutputCap` 下计算）：Planning `12,288`（含 `4,096` 思考预留，`ReasoningConfig{mode:"level", level:"MEDIUM"}`）、Implementing `24,576`（medium 复杂度，含 `6,144` 思考预留）；
  - 单任务绝对截止时间：**`360s`**；
  - 费用口径：`costBudgetMode="target_only"`，未知单价诚实记为 `unknown`/`null`。

### 2.5 未验证及无法验证事项
1. 真实远程 `gemini.generate` 通道上行 `inlineData`（S03 补证）：尚未执行，等待维护者单独授权。
2. 人工盲评质量收益（S01 vs S02）：`humanQualityImproved = "not_evaluated"`，等待维护者盲评评分。
3. 上游实际美元账单：`actualCostUsd = null`（本地无已核实单价）。
4. M5/M6 进阶交互 UI、M7 正式小批量质量消融、Gemini 原生出图、Three.js/PixiJS/`rembg`、Q8/M9 与 GSAP 许可核验均未在本轮实施。
