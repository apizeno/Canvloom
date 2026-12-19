# Canvloom Motion Agent 2.5 · Q7 M3 专项工程验收报告（含 M1～M2 前置门禁收尾）

- **研发范围**：M3 前置门禁（P0-08、P1-10、P1-11）+ Q7 M3 正式工程实施（Q7-A 原生视觉样稿、Q7-B 多模态生产素材闭环、共享预算仲裁与双链证据体系）
- **研发分支**：`antigravity/motion-q7-multimodal-assets`（Draft PR #50）
- **基准 `main` SHA**：`7560980f7b7cc2c2eeadae9f18a20797f9b9403f`（PR #49 Q6 结项合并）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（零修改）
- **产品版本**：`0.5.0`（未升级，未发布 Release/Tag）
- **付费模型调用次数**：`0`（全程零付费，仅使用 Mock HTTP、离线夹具与本地测试服务器）
- **默认策略与开关状态**：继续保持 `Static Compatibility`；Q3～Q7 全部实验开关默认 `false`
- **当前验收口径**：**已完成 M3 前置门禁与 M3 零付费工程实现及离线全量回归，真实人工审片与艺术质量收益均标注 `not_evaluated`，尚未进入 M4～M7、Q8 或 M9。**

---

## 1. M3 前置门禁三个问题的修复结果与具体测试

| 前置门禁编号 | 根因与修复方案 | 修改文件 | 定向测试与真实断言 |
| --- | --- | --- | --- |
| **P0-08：旧预算环境变量兼容回归** | API 层提前创建 `unifiedTracker` 时未读取 `CANVLOOM_MOTION_LEGACY_BUDGET`。新增导出 `IsLegacyBudgetEnvEnabled()`，使 `unifiedBudgetReq` 完整继承历史环境变量与请求级 `DisableDynamicBudget` / `DisableQualityLoop`，保证 Q7-OFF 与历史预算语义完全一致，且显式 `maxCalls` 绝不静默增加 `ImageCallsCap` | [orchestrator.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/orchestrator.go)、[motion.go](file:///f:/Canvloom/Canvloom/internal/api/motion.go) | `TestQ7PreGateP008LegacyBudgetEnvAndP110SharedDeadline`：设置 `CANVLOOM_MOTION_LEGACY_BUDGET=1` + `maxCalls=10` 调用真实 `/api/v1/motion/generate`，断言 `budgetPlan.dynamicEnabled == false` 且 `imageCallsCap == 0`、`imageCalls == 0`（`PASS`） |
| **P1-10：统一任务绝对截止时间** | 原实现中图片调用使用原始 Request Context，Orchestrator 进入文本阶段时重新按 `time.Now().Add(...)` 计算完整时长。修复为请求入口统一按 `start.Add(MaxWallTimeSeconds)` 计算唯一绝对 `jobDeadline` 与 `runCtx`，图像调用与文本编排严格共享同一 `runCtx` 与 `GenerateInput.JobDeadline`，文本阶段不再获得新时长；超时图像保留账本且不自动重试 | [motion.go](file:///f:/Canvloom/Canvloom/internal/api/motion.go)、[orchestrator.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/orchestrator.go) | `TestQ7PreGateP008LegacyBudgetEnvAndP110SharedDeadline`：延迟 Mock Provider（图片耗时 `1.2s` + 文本耗时 `1.5s`，总上限 `maxWallTimeSeconds=2`），实测任务在约 `2.0s` 处终止（非 `200`、未超过 `2.6s`）、图片仅调用 `1` 次无重试、错误响应保留 `imageLedger`（1 条）（`PASS`） |
| **P1-11：真实 MotionStudio 版本完整性** | 原 `MotionStudio.tsx` 中 `refine` / `Local Patch` 使用 `aiVersion + 1`（回退历史版本后再编辑产生重复版本号），`onUndo` 未同步 `aiVersion`，`QualityLoop` 未继承 `AssetManifest`。抽取真实生产纯状态模块 [motionVersionState.ts](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/motionVersionState.ts)（单调递增唯一版本 ID、按 `baseVersion` 精确继承 `AssetManifest`、`undoLatestVersion` 同步 `activeVersion`/HTML/Spec/Model、精确查找绝不回退最后一个版本），并将 `MotionStudio.tsx` 全链路接入 | [motionVersionState.ts](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/motionVersionState.ts)、[MotionStudio.tsx](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/MotionStudio.tsx)、[.github/workflows/ci.yml](file:///f:/Canvloom/Canvloom/.github/workflows/ci.yml) | [test_motion_version_state.mjs](file:///f:/Canvloom/Canvloom/scripts/test_motion_version_state.mjs)（直接编译导入真实 `motionVersionState.ts` 并纳入 `frontend` CI）：完整覆盖 `v1(ast_A) → v2(ast_B) → 选中 v1 → 编辑生成唯一 v3(继承 ast_A，无 v2 冲突) → QualityLoop v4(继承 ast_A) → Undo 恢复 v3 并同步 activeVersion=3 → 不存在版本返回 []`（`PASS`） |

---

## 2. Q7-A 与 Q7-B 实际生产调用链

### 2.1 Q7-A 原生视觉样稿（`enableNativeStyleframe`，默认关闭，独立于 Q7-B）

```text
POST /api/v1/motion/generate (enableNativeStyleframe=true, authorizeImageGeneration=true)
  → ResolveQ7Flags() 独立解析 Requested / Configured / Available / ActiveInRun
  → PlanQ7Multimodal() 校验文本模型 SupportsVision + 共享 ImageCallsCap 仲裁
      ├─ 若 !SupportsVision：跳过生图（不浪费费用），记录 attachedToTextModel=false 与降级原因
      └─ 若具备视觉能力且获得共享额度：
          → unifiedTracker.ReserveImageCall()（共享预算原子预留，共用绝对 runCtx/jobDeadline）
          → h.imageGen.Generate(runCtx, UsageClass="reference_only", Source="motion_q7_styleframe")
              → 像素解码准入 + 原子写 assets + asset_governance + asset_refs(pendingRunOwnerID)
          → BuildQ7NativeStyleframeArtifact() 复用 StyleframeSpec / StyleframeArtifact / FrozenArtDirection（计算确定性 Hash）
          → 写入 AssetManifest（UsageClass="reference_only", AuthorizedForProduction=false，禁止 HTML 嵌入）
          → 从本地资产库读取持久化字节，经 protocol.ImageInput 注入 Orchestrator Implementing Stage
          → OpenAI/Gemini/Anthropic 适配器序列化为真实多模态 HTTP 载荷（如 image_url: data:image/png;base64,...）
          → 冻结引用 ReassignRefsOwner(pendingRunOwnerID → runID)（失败 fail-closed 返回 HTTP 500）
          → 返回 q7Report.styleframeEvidence（完整 6 步链 + humanQualityImproved="not_evaluated"）
```

### 2.2 Q7-B 多模态生产素材闭环（`enableMultimodalAssets`，默认关闭，独立于 Q7-A）

```text
POST /api/v1/motion/generate (enableMultimodalAssets=true, authorizeImageGeneration=true)
  → PlanQ7Multimodal() 结合 Prompt、TaskAnalysis 与 AssetPlan 判断原生位图必要性与视觉角色
      ├─ 柱状图/折线图/数学公式/流程图等数据图表任务 → procedural_only，主动跳过生图，优先 HTML/SVG 精确实现
      └─ 写实产品/材质/背景/氛围/显式 imagePrompt → 分类为 hero_subject / background_texture，保持文字与标签程序化实现
  → 共享 unifiedTracker.ReserveImageCall() + h.imageGen.Generate(runCtx, UsageClass="production_asset")
  → 原子持久化 + 权威 AssetManifest（AuthorizedForProduction=true）
  → AssetManifestAudit 严格校验 <img>/<image> 绑定、属性一致与禁止 reference_only/CSS 资产引用
  → RemoveRefsByOwnerExceptAssets() 清理未用临时引用 + ReassignRefsOwner() 绑定至正式 runID（fail-closed）
  → 前端 sandboxMaterializer.ts（PNG/JPEG + SHA-256 + StrictCSP）→ MotionPlayer.tsx → motionExporter.ts → FFmpeg MP4
  → 返回 q7Report.productionAssetEvidence（后端链 + 浏览器 E2E 链 + humanQualityImproved="not_evaluated"）
```

---

## 3. 新增数据契约与现有架构复用情况

- **新增模块**：[q7_multimodal.go](file:///f:/Canvloom/Canvloom/internal/motion/agent/q7_multimodal.go) 定义 `Q7AStyleframeEvidence`、`Q7BProductionAssetEvidence`、`Q7MultimodalReport`、`PlanQ7Multimodal()` 与 `BuildQ7NativeStyleframeArtifact()`。
- **零平行重建，100% 复用既有基础设施**：
  - 复用既有 `internal/imagegen.Service`、现有模型路由与 `internal/asset.Service`（含 `asset_governance` 与 `asset_refs`）；
  - 复用既有 Q4 `AssetPlan` / `PlannedAsset`、`StyleframeSpec` / `StyleframeArtifact`、`FrozenArtDirection`（及 `ComputeHash()`）；
  - 复用既有 Q5 `protocol.ImageInput` 与各协议适配器多模态序列化通道；
  - 复用既有 Q1/Q6 `BudgetTracker`、`RunReport`、`PromptFootprint`、`ObjectBindingReport` 与 Local Patch 体系。

---

## 4. 文本模型实际 HTTP 多模态载荷证据

`TestQ7M3StyleframeProductionAssetsQuotaAndEvidence` 在 Mock `/chat/completions` 服务端直接解析原始 HTTP JSON 请求体（而非仅检查 Go 内部结构体）：
- **Q7-OFF**：`imageCalls = 0`，HTTP 请求体中 `type == "image_url"` 且前缀为 `data:image/png;base64,` 的分片数 = **`0`**。
- **Q7-A 独立开启（`visionEnabled=true`）**：`imageCalls = 1`，HTTP `/chat/completions` 原始请求体中真实接收到 **`1` 个 `image_url` (`data:image/png;base64,...`)**，`q7Report.styleframeEvidence` 全部 6 步为 `true`（`attachedProtocol="openai.chat"`, `attachedImageCount=1`），`q7Flags.activeInRun.nativeStyleframe = true`。
- **不支持视觉的文本模型（`visionEnabled=false`）**：跳过生图（`imageCalls` 不增），HTTP 请求体中 `image_url` 分片数 = **`0`**，如实记录降级原因。

---

## 5. 资产治理、用途隔离、引用与生命周期证据

- **严格用途隔离**：Q7-A 生成的样稿强制写入 `UsageClass="reference_only"` 且 `AuthorizedForProduction=false`。在 `TestQ7M3StyleframeProductionAssetsQuotaAndEvidence` 中，若 Mock 文本模型尝试将该样稿 ID 嵌入 `<img>`，服务端 `AssetManifestAudit` 直接拦截并报错 `reference_only_production_violation`（非 200）。
- **引用保护与生命周期**：Q7-A 冻结在 `FrozenArtDirection` 中的 `reference_only` 样稿与 Q7-B 实际绑定在 HTML 中的 `production_asset` 均在最终提交时经 `ReassignRefsOwner` 绑定至正式 `runID`，`DELETE /api/v1/assets/:id` 返回 `409 Conflict`；未使用的临时资产经 `RemoveRefsByOwnerExceptAssets` 释放，不会永久锁定。

---

## 6. 预算消耗、共享额度仲裁与失败状态证据

- **共享 `BudgetTracker` 无双倍领额**：
  - **Standard 模式（`ImageCallsCap=1`）双开关同开（Q7-A + Q7-B）**：总计仅发起 **`1` 次**生图调用，按确定性策略 `production_asset_priority_when_cap_is_1` 优先分配给 Q7-B 生产素材，Q7-A 如实记录 `quota_arbitration` 跳过原因，不超额。
  - **Pro 模式（`ImageCallsCap=2`）双开关同开（Q7-A + Q7-B）**：总计发起 **`2` 次**生图调用（`dual_quota_both_styleframe_and_asset`），同一 `ImageLedger` 记录 2 条完整账本，Q7-A 样稿真实送达 HTTP 载荷且 Q7-B 素材真实绑定 HTML。
- **纯程序化任务零浪费**：Q7-B 开启时对柱状图/公式任务（`"绘制一个柱状图展示季度增长公式与数据图表"`）判定 `procedural_only`，生图调用次数 = **`0`**。
- **失败与超时保护**：Mock 图片接口返回 500 时，仅记录 1 条失败账本、零自动重试、优雅降级至 Static Compatibility 文本成片（HTTP 200）；超时/取消保留 `submission_uncertain` 账本且不退还额度；`maxCostUsd` 硬上限配未知图像单价保持安全阻断。

---

## 7. 真实浏览器、Runtime、FFmpeg 与回归验证结果

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| Go 静态检查 | `go vet ./...` | **PASS** |
| Go 全量单测与构建 | `go test ./...` & `go build ./cmd/server`（`-race` 由 Linux GitHub Actions `backend` 执行） | **PASS** |
| 前端类型检查与正常发行构建 | `cd frontend && pnpm typecheck && pnpm build` | **PASS** |
| P1-11 真实 `MotionStudio` 版本状态单测 | `node scripts/test_motion_version_state.mjs` | **PASS** |
| Motion Q0 交付物检查 | `python scripts/test_motion_q0.py` | **PASS** |
| Q5 参考库完整性与许可 | `python scripts/test_motion_q5_references.py` | **PASS** |
| 工程文档与单一真源版本一致性 | `python scripts/test_engineering_readiness.py` & `python scripts/check_version_consistency.py` | **PASS** |
| **Q7 正式生产前端路径 E2E** | `python scripts/test_q7_production_frontend_e2e.py`（Harness 发行隔离、双版本回退、跨版本拒绝、StrictCSP、`crypto.subtle` fail-closed、FFprobe MP4 `960x540`/`24fps`/`2.00s`） | **PASS** |
| Q7 底层 Runtime 基础集成 E2E | `python scripts/test_q7_m1_m2_e2e.py`（FFprobe `960x540`/`12fps`/`3.00s`） | **PASS** |
| Q6 浏览器、Runtime 与 Local Patch 回归 | `python scripts/test_q6_m4_m6_e2e.py`（本地及 CI `browser-e2e` 覆盖） | **PASS** |
| M8 默认示例冒烟回归 | `python scripts/e2e_smoke.py` | **PASS** |

---

## 8. 默认关闭条件下的回归结果

- Q3～Q7 全部开关默认保持 `false`（`Static Compatibility`）。
- 默认路径调用 `POST /api/v1/motion/generate` 时：`imageCalls == 0`、`chatHTTPImageParts == 0`、`q7Report == nil`、历史 `Fast=1`/`Standard=6`/`Pro=9` 与 `CANVLOOM_MOTION_LEGACY_BUDGET` 行为完全兼容，8 个 M8 默认示例与保护标签 `motion-m8-quality-baseline`（`95592a3403943779755f6af807ec2935e3f146df`）零修改。

---

## 9. 工程完成、能力激活与真实质量收益的明确区分

| 维度 | 当前状态 | 说明 |
| --- | --- | --- |
| **M3 工程完成（Engineering Completion）** | **PASS（离线/Mock）** | 前置门禁 P0-08/P1-10/P1-11 与 Q7-A/Q7-B 调用链、共享预算仲裁、真实 HTTP 多模态载荷与双链证据已完成并通过离线及浏览器回归 |
| **默认能力激活（Default Activation）** | **OFF（Experimental Opt-in）** | `enableNativeStyleframe` 与 `enableMultimodalAssets` 默认关闭，且必须配合显式 `authorizeImageGeneration=true` |
| **真实质量收益（Real Aesthetic Quality Benefit）** | **`not_evaluated`** | 本轮零付费调用，未执行真实图像模型与人工盲评；严禁使用 Mock 图片冒充真实质量提升结论 |

---

## 10. 已知限制与下一阶段建议

1. **格式与运行时边界**：首期仍仅准入完整像素解码的静态 `image/png`、`image/jpeg`；`image/webp`、动态 GIF/WebP、SVG 生产图层、CSS `url(/api/v1/assets/...)` 与运行时动态加载均显式拒绝/暂不支持。
2. **明确未实施范围**：M4（零模型调用 `replace_asset`/`set_image_frame` 对象级局部编辑）、M5/M6 进阶前端交互 UI、M7 真实小批量消融质量评测、Gemini 原生出图、动态商业计费表、Three.js/PixiJS/`rembg` 及 Q8/M9 均未开始；GSAP 3.15.1 许可边界保留为独立待核验事项。
3. **下一阶段建议**：经独立技术顾问复审确认 M3 通过后，按路线图推进 M4（`MotionSpec 2.0` 对象级素材绑定与 Local Patch 兼容）或先完成小批量 M7 离线评测准备。
