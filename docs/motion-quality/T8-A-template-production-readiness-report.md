# Canvloom · T8-A 模板生产基座整改与精品模板生产准入工程验收报告

- **阶段编号**：`T8-A`（模板生产基座整改与精品模板生产准入）
- **研发分支**：`antigravity/motion-t8a-template-readiness`（基于已核实 `main` 基线 `847d3cd5429ffb6243a1dcda7b1c60353ae89dc8`）
- **产品版本**：`0.5.0`（本次不升版、不创建 Tag、不发布 Release）
- **默认运行策略**：`Static Compatibility`（Q3～Q7 实验能力、Three.js 混编、Blender 外部扩展、视觉质量诊断与付费生图授权继续默认关闭）
- **保护基线**：`motion-m8-quality-baseline` 保持指向 `95592a3403943779755f6af807ec2935e3f146df`，8 个 M8 冻结示例及 `manifest.json` 零改动
- **历史质量结论声明（永久冻结，严禁改写）**：`Q8.4 = NOT_ACHIEVED`、`artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL`、Q8-M4（4/8 有效、`1.85/5`、商用 `0/4`）、T4（整体 `3.63/5`，单样本积极信号未证明普遍增益）、T5（`FAIL / NOT_ACHIEVED`，`2.75/5`，商用 `0/7`）、T6-B0（`FAIL / NOT_ACHIEVED`，`1.61/5`）、双用户模板音频（`AUDIO_QUALITY_FAIL / ENGINEERING_ONLY`，`2/5`）、C3 真实自主 GLB（`NOT_VERIFIED`）、T7 人工审片（`NOT_RUN / PENDING_REVIEW`）、历史真实评测费用（`unknown`）。本报告的工程测试通过与 CI 全绿**绝不代表**人工艺术质量或商业可用性已达标。

---

## 一、新对话接管与基线核验摘要

| 核验项 | 预期值 | 实际核验结果 | 结论 |
| --- | --- | --- | --- |
| `main` HEAD | `847d3cd5429ffb6243a1dcda7b1c60353ae89dc8` | `847d3cd5429ffb6243a1dcda7b1c60353ae89dc8` | `PASS` |
| `motion-m8-quality-baseline` | `95592a3403943779755f6af807ec2935e3f146df` | `95592a3403943779755f6af807ec2935e3f146df` | `PASS` |
| 根目录 `VERSION` | `0.5.0` | `0.5.0` | `PASS` |
| 最近已合并 PR & CI | PR #51 / Run `52953516814` 五项通过 | PR #51 `MERGED` / Run `52953516814` `success` | `PASS` |
| 初始工作区状态 | 干净 | 干净（`main...origin/main`） | `PASS` |

---

## 二、P0 / P1 / P2 实际问题复现与整改结果

### 2.1 T8-A01（P0）：模板生产资产治理整改

#### 整改前真实负向复现证据

在修改任何生产代码前，基于真实 Gin 路由 + 内存 SQLite + 本地 `asset.Service` 编写并运行 `TestT8A01TemplateProductionAssetGovernanceMatrix`，真实复现出独立技术顾问源码审查指出的全部 4 类缺陷：

1. **内联 Base64 绕过**：`negative_inline_base64_png`、`negative_inline_base64_svg` 在 `/templates/select` 与直接 `/templates/instantiate` 均返回 `200` 放行，绕过 SQLite 权威资产治理（根因：`spec.go` `sanitizeLocalAssetURL` 放行 `data:image/*;base64,`）。
2. **许可证未校验**：`negative_unknown_license`、`negative_license_unknown` 均返回 `200` 放行（根因：`verifyTemplateImageAssetGovernance` 未检查 `gov.License`）。
3. **图片 MIME 与内容一致性未校验**：`negative_mime_content_mismatch`（DB 声明 `image/png`，磁盘为 JPEG 字节）返回 `200` 放行（根因：未调用 `asset.InspectImageBytes` 校验魔数、解码与 MIME 一致性）。
4. **空 SHA-256 跳过哈希校验 & 直接调用 `/instantiate` 门禁缺失**：`negative_empty_sha256` 在 DB `sha256=''` 时返回 `200` 放行；`negative_malformed_traversal_path` / `negative_malformed_nested_path` / `negative_malformed_scheme` 在直接请求 `/instantiate` (`strictAssetGovernance=true`) 时返回 `200` 静默回退而非 `422` 拒绝。

#### 整改实现

- **`internal/motion/templates/spec.go`**：收紧 `sanitizeLocalAssetURL`，仅允许经 `extractLocalAssetID` 验证的受治理路径 `/api/v1/assets/<id>[/content]`，彻底禁止用户请求传入 `data:image/*` 绕过；在 `VerifiedAssetEvidence` 中显式增加 `License` 与 `PublicRedistributionAllow` 字段；在 `RenderParams` 中增加 `StrictAssetGovernance`。
- **`internal/motion/templates/selector.go`**：对 `data:` 前缀返回结构化 `inline_asset_forbidden`，对非法路径返回 `invalid_asset_url`，严格模式下拒绝，回退模式下剔除。
- **`internal/motion/templates/registry.go`**：`ResolveTemplateInstance` 独立执行未声明槽位剔除、内联图片拦截、畸形路径拦截与 `verifier` 权威治理校验；`StrictAssetGovernance=true` 时直接返回 `asset_governance_rejected`（HTTP 422），允许回退时剔除不合规绑定、记录结构化 `DegradedReasons`，绝不将未治理资产写入 `AuthorizedAssets` 或 HTML。内置原创 SVG / 程序化回退图形继续由模板渲染器直接绘制，不受影响。
- **`internal/api/motion_templates.go`**：`verifyTemplateImageAssetGovernance` 统一复用 `asset.Service` 与 `asset.InspectImageBytes`，完整校验存在性、`UsageClass == production_asset`（显式拒绝 `reference_only` / `subject_anchor`）、`Verified == true`、许可证授权（拒绝 `""` / `unknown` / `license_unknown` / `unverified` / `user_unverified` / `synthetic_test_fixture`）、光栅图片 MIME 与真实字节解码一致性、非空 DB SHA-256 与磁盘/provenance 哈希一致性；`/templates/select` 与 `/templates/instantiate` 分别具备独立服务端安全门禁。
- **`internal/api/handlers.go`**：用户通过 `POST /api/v1/assets` 主动上传本地私人素材时，若原默认许可为 `unknown`，显式标记为 `user_private_use`（明确区分用户私人自用素材、`unknown` 未知许可与 `MIT`/`CC0-1.0` 公开再分发许可，保障正常创作不被误拦）。
- **验证结果**：`TestT8A01TemplateProductionAssetGovernanceMatrix` 全部 **18/18** 正负向子测试 `PASS`。

### 2.2 T8-A02（P1）：运行时状态真实性整改

- **问题复现**：`internal/api/motion_templates.go` 在 `InstantiateMotionTemplate` 中仅完成静态技术检查和对象绑定审计后，即对 `rev-000` 硬编码设置 `RenderStatus="succeeded"`、`RuntimeVerified=true`、`VerificationState="runtime_verified"`，违背 `QualityRun` 契约。
- **整改实现**：
  - `InstantiateMotionTemplate` 将 `rev-000` 初始化为 `RenderStatus="not_rendered"`、`RuntimeVerified=false`、`VerificationState="pending_runtime_verification"`，并在响应中显式分离：`templateSpecPassed`、`instanceGenerated`、`technicalCheckPassed`、`renderStatus`、`runtimeVerified`、`verificationState`、`requiresRuntimeVerification`、`artisticQualityStatus="not_evaluated"`、`commercialUsabilityStatus="not_evaluated"`。
  - 复用 `POST /api/v1/motion/runs/:runId/patch/verify` 浏览器探针回传机制：真实探针通过后推进至 `renderStatus="succeeded"` / `runtimeVerified=true` / `verificationState="runtime_verified"`（`visualQualityVerified` 保持 `false`）；初始实例探针失败时诚实标记 `renderStatus="render_failed"` / `verificationState="runtime_verification_failed"`（`rolledBack=false`）并保留用户显式 `accept_unverified` 草稿恢复路径；执行 Local Patch 生成新版本后，新版本重置为 `pending_runtime_verification`，旧版本 `revisionId` / `htmlSha256` / `specSha256` 证据提交返回 HTTP `409 Conflict`。
  - 同步更新 `internal/motion/agent/quality_run.go` (`IsEligible` 排除 `runtime_verification_failed`) 与 `frontend/src/api/client.ts` 类型定义。
- **验证结果**：Go API 状态机集成测试 `TestT8A02TemplateRuntimeVerificationStateTruthfulness` `PASS`；真实 Chromium 隔离沙盒探针回传与 409 过期证据拦截已在 `scripts/test_q8_t2_templates_e2e.py` 端到端实测 `PASS`。

### 2.3 T8-A03（P1）：导出质量门槛一致性整改

- **问题复现**：`docs/roadmap/Canvloom_Template_First_AI_Motion_Studio_Roadmap.md` 第 7.1 节要求模板发布前音视频时长偏差 `<= 0.15s`，但 `internal/api/motion_export.go` 原全局门禁允许 `0.35s`。
- **整改实现**：
  - 确立显式导出容差契约常量：`TemplateAudioVideoDurationToleranceSec = 0.15`（`template_strict_0.15s`，用于所有含 `audioPlan` 或 `requireAudio=true` 的模板严格验收导出）与 `LegacySingleAudioDurationToleranceSec = 0.35`（`legacy_single_audio_0.35s`，仅用于旧版普通自由创作单音轨 `-shortest` 兼容导出），以及 `silent_video`（既有无声作品兼容）。
  - `EvaluateExportProbeGate` 默认执行 `0.15s` 模板严格门槛，新增 `EvaluateExportProbeGateWithTolerance` 显式透出 `durationToleranceSec` 与 `exportToleranceMode`；FFprobe 校验继续严格位于 `h.assets.SaveFromReader` 落盘之前，校验失败零正式产物落盘。
  - 明确导出帧率边界：`motionExporter.ts` 实际导出规格保持 `540p·24fps` / `1080p·30fps`（区别于浏览器实时 `requestAnimationFrame` 60fps 预览），本轮不新增 60fps 导出规格。
- **验证结果**：`TestT8A03ExportToleranceBoundaryContract`（`0.150s` PASS / `0.151s` FAIL / `0.250s` 模板 FAIL 旧版兼容 PASS / `0.360s` 均 FAIL / 无声兼容）与 `TestT8A03RealFFmpegExportGateAndZeroArtifactOnFailure`（真实 H.264+AAC MP4 导出与独立 FFprobe 校验、缺失 FFprobe、缺失音频流、非法许可音频零落盘）全部 `PASS`。

### 2.4 T8-A04（P1）：模板关键生产链路 CI 覆盖与顺带缺陷修复

- **核查结果**：整改前 `.github/workflows/ci.yml` 的 `browser-e2e` job 完全未执行 4 个模板专项 E2E 脚本；实测暴露出两处因长期未入 CI 产生的脚本漂移（模板计数断言、IA 分类入口、旧版本硬编码）以及**一处真实生产缺陷**：`internal/motion/templates/seaside_postcard.go` 调用了不存在的 `window.CanvloomMotion.register(...)` 而非 `window.CanvloomMotion.registerTimeline(tl, DURATION)`，导致隔离沙盒抽帧静止。
- **整改实现**：修复 `seaside_postcard.go` 的 `registerTimeline` 注册缺陷；修复并增强 `test_q8_t2_templates_e2e.py`（含 T8-A02 真实 Chromium 探针闭环与 T8-A03 0.15s 断言）、`test_q8_t3_studio_selection_e2e.py`、`test_motion_studio_user_html_templates_e2e.py`（跨平台二进制名）和 `test_motion_card_product_show_preview_e2e.py`（新增 `--self-host` 模式），并将 4 项脚本全部正式纳入 `.github/workflows/ci.yml` 的 `browser-e2e` job。

---

## 三、CI 关键生产能力覆盖矩阵

| 生产能力 | 测试入口 | 真实 / Mock 边界 | 所属 CI Job | 本轮验证结果 |
| --- | --- | --- | --- | --- |
| 模板生产资产治理（18 项正负向、双接口独立门禁） | `internal/api/motion_t8a_asset_governance_test.go` | 真实 Gin 路由 + 内存 SQLite + 本地 `asset.Service`（0 外部调用） | `backend` | `PASS` |
| 运行时状态真实性与过期证据 409 拦截 | `internal/api/motion_t8a_runtime_state_test.go` + `scripts/test_q8_t2_templates_e2e.py` | 真实 Gin + 真实 Chromium 隔离沙盒 `canvloom-inspect-objects` 探针回传（0 付费） | `backend` + `browser-e2e` | `PASS` |
| 导出 0.15s 门槛 / 旧版 0.35s 兼容 / 零落盘门禁 | `internal/api/motion_t8a_export_gate_test.go` + `motion_export_gate_test.go` | 真实 FFmpeg/FFprobe H.264+AAC 导出 + 注入式 FFprobe 异常模拟（0 付费） | `backend` | `PASS` |
| 旗舰模板全链路（注册表、CSP/沙盒、Seek、音频混音、导出） | `scripts/test_q8_t2_templates_e2e.py` | 真实 Go 二进制 + 真实 Chromium + 真实 FFmpeg/FFprobe + 零调用守卫 Mock | `browser-e2e` | `PASS`（12s） |
| MotionStudio 选模板 → 实例化 → 照片槽位隔离 → 导出 | `scripts/test_q8_t3_studio_selection_e2e.py` | 真实 Go 服务 + 真实 `frontend/dist` + Chromium + FFmpeg/FFprobe（0 付费） | `browser-e2e` | `PASS`（6.3s） |
| 双用户 HTML 模板、Local Patch、Undo、跨模板清理与导出 | `scripts/test_motion_studio_user_html_templates_e2e.py` | 真实 Go 服务 + 真实 `frontend/dist` + Chromium + FFmpeg/FFprobe（0 付费） | `browser-e2e` | `PASS`（24.3s） |
| Style DNA `card-product-show` 展示覆盖与 M8 冻结核验 | `scripts/test_motion_card_product_show_preview_e2e.py --self-host` | 真实 Go 服务 + 真实 `frontend/dist` + 4 视口响应式 + `git diff` 冻结校验 | `browser-e2e` | `PASS`（13.2s） |
| Studio IA 信息架构与版本状态单元测试 | `scripts/test_motion_studio_ia.mjs`、`test_motion_version_state.mjs`、`test_motion_studio_ia_e2e.py` | 单元测试 + 真实前端 Chromium E2E（0 付费） | `frontend` + `browser-e2e` | `PASS` |
| 审片工作台持久化与隔离回归 | `scripts/test_motion_review_workbench.py` | 本地独立临时目录 + 真实 Chromium 交互 | `browser-e2e` | `PASS` |
| Q0 基线 / M8 示例冻结 / 公开仓库隐私门禁 | `scripts/test_motion_q0.py`、`check_public_repo_hygiene.py`、`check_version_consistency.py` | 真实仓库 Git 历史与静态隐私扫描 | `motion-q0` + `engineering-docs` | `PASS` |

---

## 四、T7 v3.1 已有成果盘点与人工验收准备（T8-A05）

### 4.1 生产主链路接入核验

- **权威注册与运行**：`tpl-newyear-code-rain-fireworks`（`v3.1.0-reference-rebuild`）已正式注册于 `internal/motion/templates/registry.go` (`DefaultRegistry`)，具备 `8` 个独立 `ShotSpec`、`8` 个 `ObjectGraphNode`、`7` 条 `TransitionGraph` 因果边与 `14` 个定时音效锚点。
- **前端模块化脚本**：`frontend/public/motion/templates/newyear_v3/` 下完整包含共享引擎 `engine.js`、7 个可复用特效模块（`CodeTextAnimator.js`、`StarDropEffect.js`、`RippleEffect.js`、`ParticleFormation.js`、`GreetingReveal.js`、`ClimaxBurst.js`、`ClosingLockup.js`）及 8 个镜头脚本（`s01_code_rain_intro.js` ～ `s08_greeting_lockup.js`）。
- **端到端验证**：已在 `test_q8_t2_templates_e2e.py` 和 `test_q8_t3_studio_selection_e2e.py` 中证实该模板真正接入生产 `/templates/select` → `/templates/instantiate` → `MotionStudio` → Local Patch / Undo → MP4 导出主链路，而非孤立原型。

### 4.2 历史冻结成片核验与审片工作台入口

- 本地历史冻结批次 `data/motion-quality/q8-t7-v31-reference-rebuild-20261229/` 完整无损，SHA-256 与历史报告字节级一致，**直接复用，零重渲染、零覆盖**：
  - `t7_v31_newyear_16_9_default_1080p.mp4`：`12,709,329 B`，SHA-256 `79e31bd61b3d4c77c28590bdcd61aad2b0e564bd034195e7df78ac142abb00ac`
  - `t7_v31_newyear_9_16_portrait.mp4`：`6,503,083 B`，SHA-256 `d9d0e957c9f651c3a3f106fb407ab378321bcf7e85533f49531c015e85f24643`
- **审片工作台入口**：运行 `python scripts/motion_review_workbench.py` 后访问 `http://127.0.0.1:8765/?tab=t7`（Tab 13）。
  - 已升级支持：匿名样本组 `T7-V31-A`（明确标注 16:9 与 9:16 为**同源单创意双画幅交付**，不计作两个独立创意样本）、独立封存解盲映射 `data/motion-quality/q8-t7-v31-reference-rebuild-20261229/t7-v31-unblinding-map.json`、一键「全部静音审片」与「单独试听音轨」（显式提示历史 MIT 原型配乐局限，避免音频质量混淆视觉质量）、8 镜头跳转、6 维评分（视觉质感、动效表现、镜头与构图、叙事推进、情绪张力、音画效果）+ 商业可用性、文字评语、独立本地 JSON 持久化、一键复制汇总及导出 JSON。
- **人工艺术质量状态**：继续诚实保持 **`NOT_RUN / PENDING_REVIEW`**（未代替维护者打分，未自行判定通过）。

---

## 五、最新模板能力与资产治理清单

| 模板 ID | 版本 | 画幅 / 时长 | 图片槽位治理 | 音频治理状态 | 当前定位 |
| --- | --- | --- | --- | --- | --- |
| `tpl-newyear-code-rain-fireworks` | `3.1.0-reference-rebuild` | `16:9`, `9:16` / `20s` | `logoUrl`（强制 `/api/v1/assets/<id>` SQLite 治理；缺省回退内置 8 角星光学徽标） | `builtin:t5/*`（MIT 原型配乐，非商业版权库） | 实验性 opt-in；人工审片 `PENDING_REVIEW` |
| `tpl-seaside-birthday-postcard` | `2.0.0-t5` | `16:9`, `9:16` / `20s` | `photoUrl`..`photoUrl6` 等（强制 SQLite 治理；缺省回退内置海边 SVG 插画） | `builtin:t5/*`（MIT 原型配乐） | 实验性 opt-in；T5 盲评 `FAIL (2.44/5)` |
| `tpl-star-rain-newyear` | `1.0.0-adapter` | `16:9`, `9:16` / `16.05s` | 无外部图片槽位 | `builtin:user_templates/*`（MIT 工程通过；人工实听 `2/5 AUDIO_QUALITY_FAIL`） | 实验性 opt-in；用户 HTML 适配 |
| `tpl-christmas-code-letter` | `1.0.0-adapter` | `16:9`, `9:16` / `22s` | 无外部图片槽位（原内嵌 OTF/MP3 因 `license_unknown` 已排除） | `builtin:user_templates/*`（MIT 工程通过；人工实听 `2/5 AUDIO_QUALITY_FAIL`） | 实验性 opt-in；用户 HTML 适配 |

---

## 六、下一阶段精品模板生产实施规划（本轮只规划，不实施）

> 本节仅作为独立技术顾问复审与下一阶段立项依据，本轮**不开发新模板、不调用付费模型、不引入新生产引擎**，且不将模板数量作为成功指标。

1. **现有模板、镜头和特效模块哪些可以直接复用？**
   - **可直接复用基础设施**：Go `TemplateRegistry`、`SelectAndValidateTemplate`、`ResolveTemplateInstance`、T8-A01 资产治理门禁、T8-A02 探针状态机、T8-A03 0.15s FFmpeg/FFprobe 导出门禁、`canvloom-runtime.js` 确定性时间轴与 `mulberry32(seed)`。
   - **可直接复用的特效/引擎模块**：`newyear_v3/engine.js` 的动态着色光学辉光精灵缓存、16:9/9:16 原生布局相机系统和 `ParticleFormation.js`（字形采样 + 抛物线粒子重组）、`StarDropEffect.js`（贝塞尔轨迹 + 尾迹）、`RippleEffect.js`（透视水波涟漪）、`ClimaxBurst.js`（多形态分层粒子爆发）与 `CodeTextAnimator.js`。
   - **不可直接复用为精品母版的部分**：`tpl-seaside-birthday-postcard`（T5 盲评 `2.44/5`）和程序化合成 WAV 音频（`2/5`）仅保留工程接口参考，不作为视觉/听感质量标杆复用。
2. **如何避免再次产出具有 PPT 轮播感的模板？**
   - 强制要求每个精品模板具备**跨镜头物理/视觉因果链**（`ObjectGraph` + `TransitionGraph`）：上一镜头的粒子、光束、摄影机运动或版式元素必须形变/承接为下一镜头的主体，禁止硬切或统一 `opacity` 淡入淡出卡片堆叠。
   - 建立**节奏与对比度曲线**（静谧铺垫 → 能量聚集 → 短暂停顿蓄力 → 视觉高潮 → 余韵落版），每镜头限制文字信息密度，拒绝在单屏塞入多张并排说明卡片。
   - 禁止纯扁平基础几何圆点/矩形充当主视觉；视觉主体优先采用**光学层次（辉光/景深/光扫/材质纹理）或经授权的高品质静态摄影/产品渲染图层**。
3. **如何建立视觉设计 → 核心镜头原型 → 成片 → 参数化 → 人工验收的逐级生产流程？**
   - **Stage 1 视觉设计与分镜定义**：先产出关键帧视觉标杆（色彩、光影、字体层级、构图安全区）与 5～8 镜头因果脚本，维护者确认方向后再编码。
   - **Stage 2 核心高潮镜头原型（3～5s）**：先只做最难的核心高潮镜头并导出 1080p 短片自检质感，未过关直接迭代，避免投入整片开发后返工。
   - **Stage 3 完整成片与横竖屏原生适配**：补齐首尾衔接镜头与 16:9 / 9:16 原生构图重排，满足 T8-A02/A03 全部工程与 0.15s 导出门槛；并在此阶段落实**关键镜头覆盖、高潮段与结尾关键帧验证**（含完整像素空白帧与高潮视觉完整性核验，不以 T8-A02 的前半段对象采样替代全片视觉验收）。
   - **Stage 4 结构化参数化与边界压测**：抽离白名单槽位（文案长度截断、配色对比度、受治理图片槽位、Local Patch 与 Undo）。
   - **Stage 5 独立匿名人工验收**：复用 `motion_review_workbench.py` 静音先审视觉再审音画，只有人工视觉与商业可用性达标后才准入正式精选库。
4. **如何积累经过实际质量验证的专业特效组件？**
   - 在 `frontend/public/motion/effects/` 建立版本化组件清单（每个组件声明输入参数、确定性 `seed` 契约、性能预算与适用画幅），**仅当该组件在人工验收达标的成片中实际验证后**才标记为 `quality_verified`，未通过人工审片的原型模块保持 `experimental`。
5. **如何引入真实的摄影、产品、三维、字体及声音素材而不违反开源许可？**
   - **内置随仓库分发素材**：严格限定 CC0 / MIT / Apache-2.0 / OFL（字体）且具备完整来源 URL、许可证文本与 SHA-256 清单；严禁将未确认公开再分发权限的第三方字体/音频/图片合入 Git。
   - **用户私人创作素材**：通过既有 `POST /api/v1/assets`（标记 `user_private_use`）本地上传，仅服务用户本机创作与导出，不进入公开仓库。
   - **商业级配乐与音效**：在独立音频专项前，不以程序化合成音冒充商业音乐；后续通过精选 CC0/明确商用授权本地曲库 + BYOK 外部音频 API 解决。
6. **如何在不重新建设 Agent、运行时、模板注册表和资产治理系统的前提下实现生产扩展？**
   - 保持现有单一架构：**新增精品模板 = 1 个 Go `TemplateSpec` 注册项 + 模块化 JS 渲染包 + 1 组参数/导出回归用例**。无需新建编排器、无需第二套运行时、无需修改 SQLite 资产治理表结构；后续真实 AI 参数化只需复用现有 `POST /api/v1/motion/templates/select` 契约，将确定性关键词匹配替换为单次受 Schema 约束的 LLM 结构化 JSON 填槽调用即可。
7. **下一阶段最值得优先制作的精品模板类别是什么？依据是什么？**
   - **优先级 1：产品发布 / 功能亮点展示（16:9 & 9:16）** — 已有 `card-product-show` 与 `3d-product-explainer` 正向展示参考，强依赖结构化标题/卖点/产品图槽位，最契合模板确定性构图 + AI 填槽，且商业复用价值最高。
   - **优先级 2：节日/纪念日情绪短片（在 T7 跨年人工审片结论明确后）** — 若 T7 v3.1 人工审片达标，可快速复用 `newyear_v3` 粒子/光学组件延展；若未达标，则先依据审片意见打磨单一标杆而非盲目扩类。
   - **优先级 3：数据/年度回顾卡片动效** — 强结构化数字与关键词，AI 参数化收益高、排版确定性强、不强依赖昂贵外部 3D/摄影素材。
8. **哪些需求需要付费模型或新增依赖，哪些可以零成本完成？**
   - **零成本完成**：精品模板工程研发、光学粒子/排版/镜头动效组件库、16:9/9:16 确定性渲染、CC0/OFL 开源字体与静态素材集成、Local Patch/Undo、FFmpeg/FFprobe 导出与 Chromium E2E 回归。
   - **需要维护者另行授权付费模型或新增依赖**：真实 AI 参数化评测（BYOK 文本模型，目标单次 `<= 1` 次轻量调用）、AI 定制主视觉/产品背景生图（BYOK 图像模型）、商业版权音乐/AI 配乐接入（独立音频专项）。

---

## 七、P2 基础设施评估：Node.js 20 Actions 弃用警告

- 核查 `.github/workflows/ci.yml`：当前使用 `actions/checkout@v4`、`actions/setup-go@v5`、`pnpm/action-setup@v4`、`actions/setup-node@v4`、`actions/setup-python@v5`、`actions/upload-artifact@v4`，均运行在 GitHub Actions Node.js 20 运行时，会触发平台 Node 20 弃用提示。
- **评估与处理结论**：属于非阻塞 P2 基础设施维护项。建议在后续独立 `chore(ci)` 维护 PR 中统一评估并升级至支持 Node 24 的官方主版本（如 `checkout@v5`、`setup-go@v6`、`setup-node@v5`/`v6`、`setup-python@v6`、`upload-artifact@v5` 等），避免在 T8-A 模板整改 PR 中混入无关 CI 运行时变更。

---

## 八、零付费调用与费用账本 & 冻结证据保护核验

| 指标 | 本轮实际使用 | 授权上限 | 状态 |
| --- | ---: | ---: | --- |
| 真实文本模型调用 | `0` | `0` | 严格合规 |
| 真实图像模型调用 | `0` | `0` | 严格合规 |
| 真实视频模型调用 | `0` | `0` | 严格合规 |
| 真实音频模型调用 | `0` | `0` | 严格合规 |
| 其他付费 API 调用 | `0` | `0` | 严格合规 |
| 新增直接模型费用（USD） | `0` | `0` | 严格合规 |

- **历史基线与冻结证据保护**：`motion-m8-quality-baseline` 仍指向 `95592a3403943779755f6af807ec2935e3f146df`；8 个 M8 冻结示例与 `manifest.json` 零改动；全部历史评分 JSON、SHA-256 索引、T7 v3.1 历史成片与历史失败结论完好无损。

---

## 九、PR #52 独立技术复审限定范围整改记录（P1-01 / P1-02 / P2-01）

针对独立技术顾问在 PR #52 首轮审查中指出的两项 P1 合并阻塞项与一项 P2 精度问题，已在同一分支 `antigravity/motion-t8a-template-readiness` 完成全部根因修复与真实回归：

1. **P1-01：模板运行时验证真实性与生产前端闭环**
   - **修复 E2E 证据读取缺陷**（`scripts/test_q8_t2_templates_e2e.py`）：移除错误的 `res.get("probe", {}).get("objects", [])` 空数组拼装，改为强断言并原样透传真实 Chromium 沙盒返回的 `res["probes"]`（含真实 `requestId`、`runSessionId`、`timeSec`、`viewportWidth/Height` 与全部 `12` 个真实对象），并补齐空 `objects: []` 负向断言。
   - **加固后端模板运行时验证门禁**（`internal/api/motion_patch.go`）：针对 `template_instantiate` / `template_t2` 强制校验非空 `runSessionId` 与跨探针一致、非空 `requestId`、有效视口、非空 `objects[]`、有意义采样时间点、按 `MotionSpec` 场景生命周期校验活跃窗口必要非装饰对象存在性与覆盖率底线，禁止装饰性占位对象替代必要对象；`TestT8A02TemplateRuntimeVerificationStateTruthfulness` 补齐 7 项负向门禁测试并全部 `PASS`。
   - **打通生产前端自动探针闭环**（`frontend/src/features/motion/sandboxMaterializer.ts`、`runtimeProbe.ts`、`MotionStudio.tsx`）：支持白名单内联本地模块化模板脚本 `/motion/templates/*.js`；新增 `verifyTemplateInstanceRuntime` 复用既有隔离沙盒与 `canvloom-inspect-objects` 探针协议，在全部 5 处模板实例化入口自动采样并调用 `POST /api/v1/motion/runs/:runId/patch/verify`，带 `AbortController` 与序号防过期竞态保护；在 `test_q8_t3_studio_selection_e2e.py` 与 `test_motion_studio_user_html_templates_e2e.py` 中直接观测生产 UI 自动发起 `/patch/verify` 并将 `motion-template-runtime-status` 从 `pending_runtime_verification` 真实推进至 `runtime_verified`（零测试脚本代发）。
2. **P1-02：模板资产授权显式白名单门禁与去重防洗白**
   - **严格显式白名单分类器**（`internal/api/motion_templates.go`）：将宽松黑名单改为 `ClassifyTemplateImageLicense` 显式白名单，严格区分 `public_redistribution`（MIT/CC0/Apache/BSD/ISC/`original_generated`）、`commercial_licensed`、`local_private_use`（`user_private_use`/`user_owned`/`user_uploaded`/`user_confirmed_at_upload`，`publicRedistributionAllowed=false`），默认拒绝空、`unknown`、`all_rights_reserved`、`license_pending`、`CC-BY-NC-4.0` 及一切未知字符串；授权边界字段 `license`、`authorizationScope`、`publicRedistributionAllowed` 透传至 `MotionAssetManifestEntry`。
   - **单事务原子写入与上传去重防洗白**（`internal/asset/service.go`、`internal/api/handlers.go`）：新增 `SaveFromReaderWithGovernance` 消除 `_ = h.assets.SetGovernance(...)` 吞错；在同事务内校验同 SHA-256 历史治理记录，禁止重复上传相同文件时将历史 `unknown`/`reference_only`/`subject_anchor` 资产洗白提升为 `user_private_use`/`production_asset`；`TestT8A01TemplateProductionAssetGovernanceMatrix` 扩展至 24 项正负向用例全部 `PASS`。
3. **P2-01：导出原始精度 `0.15s` 严格门槛与生产路径防静默降级**
   - **原始未舍入差值判断**（`internal/api/motion_export.go`）：改为以原始绝对差值 `rawDelta = |videoDur - audioDur| <= maxDurationDeltaSec + 1e-9` 进行门槛判定，四舍五入仅用于展示字段 `durationDeltaSec`（同时保留 `rawDurationDeltaSec`），实测 `0.1504s` 在 `0.15s` 门槛下严格拒绝且零产物落盘。
   - **防止模板导出静默回退旧版容差**（`internal/api/motion_export.go`、`frontend/src/api/client.ts`、`motionExporter.ts`）：新增 `templateId` 与 `exportMode` 显式字段，凡含 `audioPlan`、`requireAudio`、`templateId` 或 `exportMode=template_strict` 一律强制 `template_strict_0.15s`；仅旧版自由创作单音轨保留 `legacy_single_audio_0.35s`，无声作品继续兼容 `silent_video`。

---

## 十、T8-A 最终生产链路收口记录（P1-01 / P1-02 / P2-01）

针对独立技术顾问对 PR #52 第二轮复审指出的两项生产链路 P1 与一项非阻塞 P2 边界问题，已在同分支 `antigravity/motion-t8a-template-readiness` 完成最终限定范围收口：

1. **P1-01：统一资产授权门禁，关闭重复上传洗白与 Local Patch `replace_asset` 绕过**
   - **A. 单一权威许可证分类器与重复上传防洗白**（`internal/asset/governance.go`、`internal/asset/service.go`、`internal/api/motion_templates.go`）：在 `internal/asset/governance.go` 建立唯一规范函数 `ClassifyImageLicense(lic)`（显式白名单区分 `public_redistribution` / `commercial_licensed` / `local_private_use` / `unauthorized`），`api.ClassifyTemplateImageLicense` 直接委托调用，彻底消除双标准；`internal/asset/service.go` 的同 SHA-256 去重查询改为 `LEFT JOIN asset_governance`，对缺失治理行、任意未识别许可证（如 `custom_proprietary_xyz_99`）、受限许可证（`all_rights_reserved`）及历史 `verified=false` 全部 fail-closed 禁止默认重复上传静默提升授权，同时完整保留 `usageClass` 业务通道隔离（不回退 Q8-M2 既有行为）与合法用户自有素材本地使用能力。
   - **B. 模板衍生创作 Local Patch `replace_asset` 治理门禁**（`internal/api/motion_patch.go`、`internal/motion/templates/seaside_postcard.go`）：严格基于服务端权威 `QualityRun` 字段（`run.TemplateID`、`run.Source == "template_t2"`、`activeRev.EditMode == "template_instantiate"`）识别模板衍生创作，不采信可伪造客户端字段；在 `replace_asset` 中直接复用 `verifyTemplateImageAssetGovernance` 完整校验（许可证白名单、`usageClass`、`verified`、图片 MIME、真实像素解码与 SHA-256 一致性），校验失败返回 HTTP `422`（`fallbackReason: "asset_governance_rejected"`, `applied: false`）且零错误版本/资产写入；校验通过时将 `License`、`AuthorizationScope`、`PublicRedistributionAllow` 完整写入新版本权威 `AssetManifest`。`TestT8A01TemplateProductionAssetGovernanceMatrix` 扩展至 26 项正负向集成用例（覆盖重复上传防洗白矩阵、模板 `replace_asset` 5 项负向拒斥 + 合法替换 + Undo）并全部 `PASS`。
2. **P1-02：修复 Motion Studio 实际模板导出 `templateId` 接线与真实 UI 自定义音轨导出闭环**
   - **前端版本状态与导出接线**（`frontend/src/features/motion/motionVersionState.ts`、`MotionStudio.tsx`）：在 `MotionVersionEntry` 中新增 `templateId?: string | null` 与权威解析辅助函数 `getActiveTemplateId(history, activeVersion, fallbackSpec)`，确保全部 5 处模板实例化、`appendEditedVersion`、`handleSaveVersion` 与 `onRestoreUndo` 均准确绑定并隔离当前活动版本的 `templateId`；`MotionStudio.tsx` 的 `handleExportMp4` 显式透传 `templateId: resolvedTemplateId || undefined` 给 `exportMotionVideo`，确保用户为模板替换本地自定义音轨（`audioPlan` 自动省略）时仍强制走 `template_strict` / `template_strict_0.15s`，而不降级至 `legacy_single_audio_0.35s`。
   - **后端响应可观测性**（`internal/api/motion_export.go`）：新增 `X-Canvloom-Export-Tolerance-Mode` 响应头，并在 `body.TemplateID != ""` 时于 JSON 中同步返回完整 `exportProbe`。
   - **真实生产 UI E2E 验证**（`scripts/test_q8_t3_studio_selection_e2e.py`）：在真实无头 Chromium Motion Studio 中完成「选择海边生日模板 → 实例化并等待自动 `/patch/verify` → 通过真实 Studio 音频上传控件上传 20.0s 本地 WAV 并授权 → 点击真实 Studio 顶栏『导出 MP4』按钮 → 观测真实 `POST /api/v1/motion/export-mp4` 请求（确认携带 `audioAssetId`、省略 `audioPlan`、携带 `templateId="tpl-seaside-birthday-postcard"` 与 `exportMode="template_strict"`）及后端真实响应（HTTP `201`、`X-Canvloom-Export-Tolerance-Mode=template_strict_0.15s`、`exportProbe.videoCodec=h264`、`audioCodec=aac`、`durationConsistentOk=true`）」。
3. **P2-01（非阻塞）：明示自动运行时探针采样证据边界**
   - **后端响应结构化明示**（`internal/api/motion_patch.go`）：在 `/patch/verify` 响应中新增 `runtimeEvidenceBoundary` 对象，如实区分：
     - `objectSamplingVerified: true`（已完成的技术运行时对象采样验证，当前自动探针主要覆盖前半段代表时间点）；
     - `fullVisualQualityChecked: false`（未执行的完整视觉质量检查）；
     - `blankFrameCheckStatus: "not_evaluated_in_probe_only_mode"`（纯探针模式未执行像素空白帧检测，严禁将默认 `blankFrameCount: 0` 解读为「已检测确认零空白帧」）；
     - `unsampledTimestampsVerified: false`（尚未验证的其他动画阶段）；
     - `artisticQualityStatus: "not_evaluated"` 与 `commercialUsabilityStatus: "not_evaluated"`（尚未完成的人工艺术质量及商业可用性验证）。
   - **后续规划登记**：模板关键镜头覆盖、高潮段与结尾关键帧完整像素/空白帧验证已正式登记于本文第六节「Stage 3 完整成片与横竖屏原生适配」，作为后续经维护者授权的精品模板生产阶段验收项推进，不为本记录单独开启新研发阶段。
