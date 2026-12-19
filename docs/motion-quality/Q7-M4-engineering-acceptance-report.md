# Canvloom Motion Agent 2.5 · Q7 M4 对象级素材编辑工程验收报告（含 M3 限定补充修复）

- **研发范围**：M3 限定补充修复（P1-12～P1-16）+ Q7 M4 对象级素材编辑（`image_layer` 契约、零模型调用 `replace_asset` 与 `set_image_frame`、权威服务端引用事务、服务器 Revision ID 与本地版本映射及真实浏览器/FFmpeg 导出回归）
- **研发分支**：`antigravity/motion-q7-multimodal-assets`（Draft PR #50）
- **基准 `main` SHA**：`7560980f7b7cc2c2eeadae9f18a20797f9b9403f`（PR #49 Q6 结项合并）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（零修改）
- **产品版本**：`0.5.0`（未升级，未发布 Release/Tag）
- **付费模型调用次数**：`0`（全程零付费，仅使用 Mock HTTP、离线夹具与本地测试服务器）
- **默认策略与开关状态**：继续保持 `Static Compatibility`；Q3～Q7 全部实验开关默认 `false`
- **当前验收口径**：**已完成 M3 限定补充修复与 M4 零付费工程实现及离线/浏览器回归，真实人工审片与艺术质量收益标注 `not_evaluated`，尚未进入 M5～M7、Q8 或 M9。**

---

## 1. M3 限定补充修复矩阵（P1-12～P1-16）

| 修复编号 | 根因与修复方案 | 修改文件 | 定向测试与真实断言 |
| --- | --- | --- | --- |
| **P1-12：素材需求分类误判** | 原 `classifyQ7ProductionAssetNeed()` 英文子串匹配导致 `art` 误中 `chart`，且泛化产品/背景词先于图表词触发。修复为：① ASCII 关键词严格按词边界匹配（`containsKeyword()`）；② 优先判定纯图表/公式/流程图/纯文字任务（仅在同时包含显式写实/材质/背景图要求时转为混合任务） | [q7_multimodal.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/q7_multimodal.go) | `TestQ7P112ProductionAssetClassificationWordBoundariesAndPrecedence`（8 组中英文用例：纯柱状图、产品销量图表、纯文字、写实产品发布片、图表+大理石背景混合任务、`art` 词边界，`PASS`） |
| **P1-13：原生样稿目标画幅与实际画幅** | 原生样稿固定请求 `1024x1024`。新增 `ResolveStyleframeImageSize(ratio)`（`16:9→1792x1024`、`9:16→1024x1792`、`1:1→1024x1024`）与 `EvaluateAspectRatioMatch()`，如实记录 `targetAspectRatio`、`requestedSize`、`actualWidth`/`actualHeight`、`aspectRatioMatched` 与 `aspectDegradationNote`，绝不将正方形图片冒充 16:9/9:16 | [q7_multimodal.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/q7_multimodal.go)、[motion.go](file:///f:/Canvloom/Canvloom/internal/api/motion.go) | `TestQ7P113StyleframeAspectRatioResolutionAndMismatchDetection` + `TestQ7M3StyleframeProductionAssetsQuotaAndEvidence`（实测 `/images/generations` 请求体 `size=="1792x1024"`，方图用于 16:9 报不匹配，`PASS`） |
| **P1-14：Q7-A 附件与最终候选证据** | 区分 `attachmentPrepared`（发包前）、`sentToTextModel` 与 `providerResponded`（仅在调用成功后置 `true`）及 `finalCandidateSource`（`implementing` vs `technical_recovery_without_styleframe`）；Mock HTTP 测试直接解码 `/chat/completions` 请求体中的 `image_url` Base64 并核验内容 `SHA-256` 一致性（双开关 Pro 路径使用两张不同 PNG 区分样稿与生产素材） | [q7_multimodal.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/q7_multimodal.go)、[orchestrator.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/orchestrator.go)、[motion_q7_test.go](file:///f:/Canvloom/Canvloom/internal/api/motion_q7_test.go) | `TestQ7M3StyleframeProductionAssetsQuotaAndEvidence`（解码 HTTP `image_url` 内容 `SHA-256 == sfExpectedSHA`，且验证 OpenAI Chat 路径范围，`PASS`） |
| **P1-15：Q7-B 本次生成资产归因** | 原 `BoundInHTML` 按任意生产素材绑定数 > 0 判定。修复为严格按本次 Q7-B 生成 ID（`generatedAssetIds`）与实际绑定 ID 交集计算 `boundGeneratedAssetIds`、`unusedGeneratedAssetIds`、`boundUserAssetIds`，用户已有素材 A 已绑定绝不冒充新生成素材 B 已使用 | [q7_multimodal.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/q7_multimodal.go)、[orchestrator.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/orchestrator.go)、[motion.go](file:///f:/Canvloom/Canvloom/internal/api/motion.go) | `TestQ7M3StyleframeProductionAssetsQuotaAndEvidence` 反向用例（用户素材 A 已绑定、本次生成素材 B 未绑定 → `boundInHtml==false`、`boundUserAssetIds==[A]`、`unusedGeneratedAssetIds==[B]`，`PASS`） |
| **P1-16：`reference_only` 内联复制拦截** | 后端 `AuditHTMLAssetManifest` 与前端 `sandboxMaterializer.ts` 双重增加已知 `reference_only` 资产 `SHA-256` 集合比对：若 `<img>`/`<image>` 直接内联 `data:image/...;base64,...` 且解码内容哈希命中已知样稿，直接报 `reference_only_inline_copy_violation` 拦截；不误拦独立授权生产素材与程序化图形（动态构造/重编码等限制如实声明） | [asset_manifest_audit.go](file:///f:/Canvloom/Canvloom/internal/motion/critic/asset_manifest_audit.go)、[sandboxMaterializer.ts](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/sandboxMaterializer.ts) | `TestQ7M3StyleframeProductionAssetsQuotaAndEvidence` 用例 10（直接内联样稿 Base64 被拒绝并报 `reference_only_inline_copy_violation`，`PASS`） |

---

## 2. M4 实际生产调用链

```text
POST /api/v1/motion/runs/:runId/patch (零模型调用：llmCallsUsed=0, imageCallsUsed=0)
  → 强制三重乐观锁校验（baseRevisionId + baseHtmlSha256 + baseSpecSha256；冲突返回 409）
  → 服务端权威解析 replace_asset 目标资产（忽略客户端伪造清单）：
      h.assets.Get() → IsSupportedMotionRasterMime(PNG/JPEG) → h.assets.GetGovernance()
      (缺失→404；非 PNG/JPEG→422；DB 错误→fail-closed 500；reference_only/subject_anchor→403)
  → motionpatch.ApplyPatch() 执行声明式 DOM + <style id="cv-patch-overrides"> + MotionSpec 2.0 更新：
      - replace_asset：更新 HTML <img> src/data-cv-asset-id/object-fit 或 SVG <image> href/preserveAspectRatio
      - set_image_frame：严格范围校验 fit/zoom/posX/posY/cropInset，仅写声明式构图规则（零任意 CSS/JS）
      - verifyNonTargetIntegrity() 保证所有非目标对象（含无关标题与数据）哈希 100% 不变
  → critic.AuditHTMLAssetManifest() 核验新 HTML 与新 AssetManifest 一致性
  → h.assets.AddRef(runID, newAssetID) 事务性写入新引用（失败 fail-closed 返回 500，绝不切换 ActiveRevisionID）
      （保留旧版本引用的旧资产 ref，保障历史版本与 Undo 均受 409 删除保护）
  → 提交不可变新 CandidateRevision（携带新 AssetManifest），返回完整 html/spec/assetManifest
  → POST /api/v1/motion/runs/:runId/rollback (action="undo") 恢复旧 Revision 与对应旧 AssetManifest
```

---

## 3. `image_layer` 数据契约与能力边界

- **契约位置**：[spec.go](file:///f:/Canvloom/Canvloom/internal/motion/spec/spec.go)（`ImageFrameConfig`、`ObjectAssetBinding`）、[v2.go](file:///f:/Canvloom/Canvloom/internal/motion/spec/v2.go)（`CapabilityTierImageLayer`、`replace_asset`/`set_image_frame`）、[binding_audit.go](file:///f:/Canvloom/Canvloom/internal/motion/critic/binding_audit.go)（`isImageLayer` 能力审计）及 [orchestrator.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/orchestrator.go)（原生 V2 校验放行 `renderKind="image_layer"`）。
- **四类对象能力边界明确区分**：
  1. **HTML `<img>`（`layerKind="html_img"`）**：支持 `replace_asset`、`set_image_frame`（`fit`/`zoom`/`posX`/`posY`/`cropInset`）、`position`、`scale`、`visibility`、`zIndex`。
  2. **SVG `<image>`（`layerKind="svg_image"`）**：支持 `replace_asset`、`set_image_frame`（`preserveAspectRatio`、`zoom`、`cropInset`）及标准对象变换。
  3. **Canvas 自定义层（`canvas_custom`）**：仅作容器级识别，不支持对象级 DOM 资产替换。
  4. **单张融合位图内部像素**：`InternalPixelsEditable` 恒为 `false`，单张位图绝不冒充多个独立可编辑对象。

---

## 4. `replace_asset` / `set_image_frame` 实现、引用事务与零模型调用证明

- **后端全链路集成与故障注入测试**（`TestQ7M4ReplaceAssetAndSetImageFrameZeroLLM` in [motion_q7_test.go](file:///f:/Canvloom/Canvloom/internal/api/motion_q7_test.go)）：
  1. 合法 JPEG 替换 PNG（不同宽高比 `160x90`，`fit="cover"`）成功生成 `rev-001`，`nonTargetCheckPassed=true`，无关标题 `"Original Headline"` 零改动；
  2. `reference_only` 替换返回 `403 asset_not_authorized_for_production`；
  3. 无效 Asset ID 返回 `404 asset_not_found`；
  4. SQLite `BEFORE INSERT ON asset_refs` 故障注入强制引用提交失败 → 返回 `500 asset_ref_commit_failed` 且保留 `rev-000`；
  5. 过期 `baseRevisionId` 返回 `409 Conflict`；
  6. `set_image_frame`（`fit="cover"`, `zoom=1.25`, `posX=30`, `posY=65`, `cropInset=[5,10,5,10]`）生成 `rev-002` 并写入 `<style id="cv-patch-overrides">`，对非图像对象 `obj-headline` 执行返回 `422`；
  7. 新旧资产 A 与 B 均受 `409 Conflict` 删除保护；
  8. `rollback`（`action="undo"`）准确恢复 `rev-000` 的 HTML、Spec 与资产 A 的 `AssetManifest`；
  9. **严格零模型调用断言**：全部 M4 编辑与回退操作前后 `textCalls` 与 `imageCalls` 增量均为 **`0`**（`llmCallsUsed=0`, `imageCallsUsed=0`）。

---

## 5. 真实 Studio 版本映射、浏览器渲染与 FFmpeg 证据

- **真实 `MotionStudio` 服务器 Revision ID 映射**（[motionVersionState.ts](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/motionVersionState.ts)、[MotionStudio.tsx](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/MotionStudio.tsx)）：
  - `MotionVersionEntry` 新增 `revisionId`；`QualityLoop` 通过 `findVersionByRevisionId` 按实际修复基线继承 `AssetManifest`（不再读数组末尾）；`syncServerUndo` 按服务器 `targetRevisionId` 精确同步版本与权威 `AssetManifest`（不覆盖猜测版本）。
  - [test_motion_version_state.mjs](file:///f:/Canvloom/Canvloom/scripts/test_motion_version_state.mjs) 直接导入该生产模块并纳入 `frontend` CI，全量通过。
- **真实生产前端 + FFmpeg MP4 E2E**（[test_q7_production_frontend_e2e.py](file:///f:/Canvloom/Canvloom/scripts/test_q7_production_frontend_e2e.py)）：
  - 在真实 Chromium 中执行 `generate(rev-000, assetA) → POST /patch(replace_asset→assetB + set_image_frame) → 真实 motionExporter + FFmpeg MP4 导出 → POST /rollback(undo→rev-000, assetA)`，全程验证 `StrictCSP`、`sandbox="allow-scripts"`、无关标题不变、FFmpeg 导出成片有效及零额外模型调用（`PASS`）。

---

## 6. 预算口径说明与真实质量边界

- **预算字段语义明确**：`BudgetPlan.MaxCalls` 表示文本编排阶段调用上限（历史默认 `Fast=1`、`Standard=6`、`Pro=9` 保持不变），`BudgetPlan.ImageCallsCap` / `MaxImageCalls` 表示图像模态独立调用额度，`RunReport` 分别记录 `textCalls`/`imageCalls` 与文本/图像独立账本，不将文本 Token 冒充多模态 Token 总计。
- **真实艺术质量状态**：`not_evaluated`（本轮零付费调用，未执行真实图像模型与人工盲评）。

---

## 7. 已知限制与下一阶段建议

1. **格式与运行时边界**：首期仅支持完整像素解码的静态 `image/png`、`image/jpeg`；不支持 WebP、动态 GIF/WebP、SVG 生产图层及 Canvas 内部像素编辑。
2. **P1-16 识别边界**：已知 `reference_only` 内联拦截基于确定性字节 `SHA-256`，无法拦截模型重新编码或动态拼接生成的变体图像，不宣称具备通用视觉溯源能力。
3. **未实施范围**：M5/M6 进阶前端交互 UI、M7 真实小批量质量消融评测、Gemini 原生出图、Three.js/PixiJS/`rembg` 及 Q8/M9 尚未开始；GSAP 3.15.1 许可边界保持待核验。
4. **下一阶段建议**：经独立技术顾问复审确认 M4 通过后，按路线图推进 M5/M6 最小渐进式前端交互与 M7 真实小批量消融评测准备。
