# Canvloom Motion Agent 2.5 · Q7 M7 评测有效性整改与限定范围结项前复审报告

- **编制时间（UTC）**：`2026-12-22T10:15:00Z`
- **研发分支**：`antigravity/motion-q7-multimodal-assets`
- **Draft PR**：[#50](https://github.com/apizeno/Canvloom/pull/50)（保持 `DRAFT`，未合并、未升版本、未创建 Tag/Release、未删分支）
- **保护基线**：`VERSION = 0.5.0`、`motion-m8-quality-baseline = 95592a3403943779755f6af807ec2935e3f146df`、8 个 M8 默认示例及全部历史冻结证据与原始评分完整保留
- **默认策略**：`Static Compatibility`（Q3～Q7、`enableThreeHybrid`、Blender 扩展全部默认关闭）
- **本轮新增付费调用账本**：**文本 `0` 次、图像 `0` 次、其他付费模型 `0` 次**（与此前已授权完成的 M7 正式 7 样本评测 `14` 次文本调用、`0` 次图像调用严格分开统计）

---

## 一、原始盲评结果归档与四维诚实分离结论

原始盲评文件 [q7-m7-human-blind-scores.json](../../data/motion-quality/q7-m7-human-blind-scores.json) 与封印解盲映射 [blind-mapping-sealed.json](../../data/motion-quality/q7-m7-live-20261221/blind-mapping-sealed.json) 保持**零修改、原样冻结**。根据独立技术顾问要求，严格分离以下四项结论，不将原始 `0/3` 胜率混同为全部 Q7 策略的有效艺术质量比较：

1. **原始实际用户体验结果（冻结）**：
   - 组 A（B03）：`A1 (Q7-OFF)` 综合 `3/5`（维护者偏好胜） vs `A2 (Q7-A)` 综合 `3/5`（过度照搬静态样稿逐块淡入）。
   - 组 B（耳机）：`B1 (Q7-OFF)` 全 `1/5` vs `B2 (Q7-B)` 全 `1/5`（`tie`；维护者指出「连耳机完整展示都没有，都只有一个边边角角」）。
   - 组 C（硬件拆解）：`C1 (Q7-OFF)` 综合 `3/5`（空间/拆解/镜头 `4/3/4`，偏好胜） vs `C2 (M4.5-C1 自主 Three.js)` 视觉 `3/5`、综合 `1/5`（维护者指出「从边边角角看精细度和美观度更完善，但显示不全、连完整相机都没出现」）；`C3 (M4.5-C2 GLB)` 为 `HTTP 502` 未渲染。
2. **渲染技术有效性结论（本次定位与修复）**：
   - **C2 原始裁切属基础渲染管线缺陷（已通过 `P0-29` 修复）**：`canvloom-three-bridge.js` 将逻辑 `1920×1080` WebGL 画布的 CSS 样式硬编码为 `width: 1920px; height: 1080px`，在 `960×540` 导出视口中直接溢出 4 倍导致主体被裁切 75%。
   - **B2 原始裁切属模型生成 HTML 自身布局缺陷（已由 `P0-30` 几何门禁如实检出）**：冻结原稿 `B2/motion.html` 在 `display: flex` 容器 `#viewport` 中放置了缺少 `flex-shrink: 0` 的 `#stage (1920×1080)` 并自带 `fitStage()` 缩放脚本，导致自身二次压缩与内部 `.scene` 裁切；`P0-29` 遵守禁止样本硬编码与禁止二次缩放原则未强行篡改原稿，`P0-30` 如实将其判定为 `INVALID_RENDER`（`abnormal_whole_canvas_clipping: 2/3`）。
   - **A1、A2、B1、C1** 均为响应式视口作品，离线重渲染后 MP4 SHA-256 与原片**比特级一致**，未发生二次缩放。
3. **修复后离线重渲染结果（`data/motion-quality/q7-m7-render-recovery/`）与维护者复评**：
   - `C2` 完整恢复为 `RENDERED_OK`（`433 KB → 793 KB`，帧间变化 `26.5/45.9 → 50.7/47.2`，真实确定性 Seek 像素差 `0.0 / 0.0`，异常裁切 `0/4`，WebGL2 4 零件全部有效注册）。
   - 维护者已于 `2026-12-23T08:34:55Z` 在工作台「8. M7 渲染恢复对照复评（非盲评）」页签完成离线恢复对照复评（`data/motion-quality/q7-m7-recovery-rereview-scores.json`，`completed: true`）：`C2` 获评**构图 `4/5`、视觉 `2/5`、动效 `4/5`、综合 `3/5`**（确认画面已完整可见、对象与介绍清晰，但建模细节仍偏简单）；`B2` 全 `1/5`（未改原稿、`INVALID_RENDER`）；`A1/A2/B1/C1` 恢复前后比特级一致。
4. **艺术质量收益结论**：
   - **原始盲评已完成，恢复版本已复评（非盲评），但 Q7 总体艺术质量稳定提升仍为 `NOT_PROVEN`**。A2 静态样稿过度照搬、B1/B2 构图与素材融合、以及更精细三维建模表现，按既有正式路线图登记至 Q8 与后续独立专项，不在 Q7 继续扩张功能或追加付费调用。

---

## 二、逐项工程整改结果（P0-29 / P0-30 / P0-31）

### 2.1 P0-29：统一逻辑设计画布与输出分辨率
- **修改文件**：
  - [canvloom-three-bridge.js](../../frontend/public/motion/canvloom-three-bridge.js)：`createStage()` 区分逻辑设计尺寸（`logicalWidth × logicalHeight`，保留相机宽高比与 `projectToScreen` HUD 坐标对齐）与容器显示尺寸（`width: 100%; height: 100%; object-fit: contain`），彻底消除 Three.js 画布在 `540p` 预览/导出视口中的 4 倍溢出裁切。
  - [canvloom-runtime.js](../../frontend/public/motion/canvloom-runtime.js)：新增 `applyLogicalViewportAdaptation()`（支持横屏/竖屏/正方形固定像素舞台自适应等比缩放、响应式作品零缩放保护、无法可靠判定宽高比时明确上报 `ambiguous_overflow` 诊断而不静默猜测），并通过 `viewportState` 上报至 `canvloom-ready` 与 `canvloom-probe-data`；保持 `StrictCSP` 与 `sandbox="allow-scripts"` 不变。
  - [runtimeProbe.ts](../../frontend/src/features/motion/runtimeProbe.ts)：透传校验 `RuntimeProbeViewportState`。
  - [orchestrator.go](../../internal/motion/agent/orchestrator.go)：在 Implementing 系统提示词补充响应式视口契约约束。
- **验证结果**：`scripts/test_q7_p029_p030_render_validity.py`（14 项正负向用例）实测：`1920×1080` 固定舞台在 `540p` (`scale=0.5`) 与 `1080p` (`scale=1.0`) 归一化对象框误差 `<= 0.02`；`9:16` 竖屏、`1:1` 正方形、响应式零二次缩放、含超大背景光效/转场遮罩的响应式舞台零误判、作者自行缩放舞台零二次缩放、同一实例窗口尺寸往返切换（`960×540 → 1920×1080 → 960×540`）完整恢复 `html`/`body` 样式且逻辑画布随时间轴 Seek 锁定不变、Three.js `1920×1080` 适配 `540p` 全部 `PASS`。

### 2.2 P0-30：修复 M7 评测有效性门禁与负向测试
- **修改文件**：
  - [Q7ProductionHarness.tsx](../../frontend/src/features/motion/Q7ProductionHarness.tsx)：新增 `verifyRuntimeAndSeek()`，在正式沙盒与同一 Runtime 实例内执行真实多时间点往返/乱序 Seek 截帧与对象探针。
  - [run_q7_m7_live_eval.py](../../scripts/run_q7_m7_live_eval.py)：删除无依据的 `deterministicSeekPassed = True`；新增真实像素级 Seek 一致性校验（`[0.4T, 0.8T, 0.4T, 0.1T, 0.4T]`）、严格 MP4 时长/帧率/帧数/解码检查、画布几何与异常裁切审计、真实 WebGL `threeStatus` 检查、三态分类（`VALID_RENDER` / `TECHNICAL_FAILED` / `INVALID_RENDER`）以及缺失/矛盾调用账本按全额预留额度（`2` 次）保守记账。
  - [test_q7_p029_p030_render_validity.py](../../scripts/test_q7_p029_p030_render_validity.py)：新增并接入 `.github/workflows/ci.yml`（保持五项 CI 结构），覆盖多时间点（`20% / 50% / 80%`）几何采样、缺失几何证据明确判 `NOT_EVALUATED` 且不通过、合法单时间点进场滑入裁切与持续性主体裁切区分、非确定性 Seek、缺失 3D 运行时、缺帧/错时长 MP4、以及缺失/字符串/负数/布尔/矛盾调用账本保守计费，14 项测试全部 `PASS`。

### 2.3 P0-31：C3 GLB 失败专项取证与最小安全修复
- **冻结取证结论（源自 `data/motion-quality/q7-m7-live-20261221/C3/run_report.json`）**：
  - 冻结 `C3` 的 `objectBindingReport` 显示模型实际完成了 **16/16（100%）对象唯一绑定**（含全部 4 个 Blender GLB 部件 `part-housing-shell`、`part-optical-lens`、`part-main-soc`、`part-battery-pack`，均注册为 `renderKind: "three_object"`），且 `boundProductionAssetIds` 已命中唯一 GLB `ast_104138e7-fc93-4474-bec8-e596f667243b`。
  - 实际 4 条违规记录全部为：
    `non_image_asset_binding: element <span> carries data-cv-asset-id="ast_104138e7-fc93-4474-bec8-e596f667243b" but is not an <img> or SVG <image>`。
  - **确认为校验器历史单模态误判**（M2 阶段仅存在光栅图，`AuditHTMLAssetManifest` 未区分 `model/gltf-binary` 三维声明式锚点），同时测试还顺带发现 `cssAssetURLRe` 缺少词边界 `\b` 会将 JS 函数名 `loadGLBFromDataUrl(...)` 误判为 CSS `url(...)`。
  - **证据边界诚实说明**：由于原 HTTP 502 响应未返回被拒 HTML，冻结 `C3` 无可渲染原稿，因此继续诚实保留 **`NOT_RENDERED`**，未重新调用模型、未手工补证。
- **最小安全修复与双面测试**：
  - 修改 [asset_manifest_audit.go](../../internal/motion/critic/asset_manifest_audit.go) 与 [sandboxMaterializer.ts](../../frontend/src/features/motion/sandboxMaterializer.ts)：仅允许服务端已授权的 `model/gltf-binary` 绑定至带 `data-cv-obj` 的 `<span>`/`<div>` 或 `<canvas>`，并修正 `\burl(` 词边界；伪造 ID、未授权 ID、`reference_only`、光栅图绑在 `<span>`、GLB 绑在 `<img>`、无 `data-cv-obj` 的 `<span>` 全部继续 fail-closed 拦截。
  - 新增单元测试 [asset_manifest_audit_test.go](../../internal/motion/critic/asset_manifest_audit_test.go)（6 组正/负向用例全通过）。

---

## 三、冻结样本零付费离线重渲染证据索引（`data/motion-quality/q7-m7-render-recovery/`）

| 样本 | 条件 | 冻结 HTML 修改 | 原始 MP4 SHA-256 (前16) | 恢复 MP4 SHA-256 (前16) | 视口模式 | 确定性 Seek (像素差) | 几何审计 | Three.js 运行时 | 恢复状态 |
|---|---|---|---|---|---|---|---|---|---|
| **A1** | `Q7-OFF` | 否 | `09df3bc7eaf413d7` | `09df3bc7eaf413d7`（一致） | `responsive_native` (`1.0`) | `PASS` (`0.0 / 0.0`) | `PASS` (`0/5`) | `not_applicable` | `RENDERED_OK` |
| **A2** | `Q7-A` | 否 | `ab66930f63f49fb7` | `ab66930f63f49fb7`（一致） | `responsive_native` (`1.0`) | `PASS` (`0.0 / 0.0`) | `PASS` | `not_applicable` | `RENDERED_OK` |
| **B1** | `Q7-OFF` | 否 | `cb1b5b655961876f` | `cb1b5b655961876f`（一致） | `responsive_native` (`1.0`) | `PASS` (`0.0 / 0.0`) | `PASS` | `not_applicable` | `RENDERED_OK` |
| **B2** | `Q7-B` | 否 | `f4bc58eaa1911d7e` | `f4bc58eaa1911d7e`（原稿缺陷） | `responsive_native` (`1.0`) | `PASS` (`0.0 / 0.0`) | **`FAIL` (`2/3` 裁切)** | `not_applicable` | **`INVALID_RENDER`** |
| **C1** | `Q7-OFF` | 否 | `2f3d397f7ffab834` | `2f3d397f7ffab834`（一致） | `responsive_native` (`1.0`) | `PASS` (`0.0 / 0.0`) | `PASS` | `not_applicable` | `RENDERED_OK` |
| **C2** | `M4.5-C1 3D` | 否 | `1cffb82fe40d1b52` | **`fb2d9bae6c2f6c39`（已恢复）** | `responsive_native` (`fit_container`) | `PASS` (`0.0 / 0.0`) | **`PASS` (`0/4`)** | **`PASS` (`renderCount=6`)** | **`RENDERED_OK`** |
| **C3** | `M4.5-C2 GLB` | N/A | N/A | N/A | N/A | `not_evaluated` | `not_evaluated` | `not_evaluated` | **`NOT_RENDERED`** |

---

## 四、人工复评工作台整改与访问方式

- 升级 [motion_review_workbench.py](../../scripts/motion_review_workbench.py)：
  1. 修复旧页签 `.stars` 选择器串键 Bug（限定 `.stars[data-key]`）；
  2. 严格化 `completed` 判定逻辑（必须全部必填维度均为 `1..5` 方可为 `true`）；
  3. 新增默认激活页签 **「8. M7 渲染恢复对照复评（非盲评）」**，明确标注为**离线渲染恢复复评（维护者已知原实验分组，绝不冒充全新独立盲评）**，提供修复前后双路同步播放、交互评分、评语自动保存至独立文件 `data/motion-quality/q7-m7-recovery-rereview-scores.json`、复制汇总与独立导出 JSON 下载按钮（绝不覆盖历史评分与解盲映射）。
- **本地工作台地址**：http://127.0.0.1:8765/

---

## 五、限定范围结项定位、口径对齐与已知限制

1. **Q7 阶段定位**：Q7 定位为 Canvloom **多模态素材、对象级编辑、真实三维与外部扩展管理的实验性工程能力建设阶段**；全部 Q3～Q7、`enableThreeHybrid` 与 Blender 扩展默认保持关闭（`Static Compatibility`）。
2. **五项口径严格区分（与 Draft PR #50 全量对齐）**：
   - **原始 M7 实际导出情况**：`q7-m7-live-20261221` 导出 `6/7` MP4、`1/7 (C3)` HTTP 502 未渲染（当时 `B2`/`C2` 存在严重视口裁切，未做几何门禁拦截）。
   - **原始人工盲评结果**：冻结留档于 `q7-m7-human-blind-scores.json`（实验组 `0/3` 胜率），受渲染裁切影响，不作为全部 Q7 策略的有效艺术质量比较。
   - **整改后有效性分类**：`A1/A2/B1/C1` 有效（比特级一致）；`C2` 离线恢复有效 `RENDERED_OK`；**`B2` 如实归类为 `INVALID_RENDER`，不计入有效质量样本**；**`C3` 诚实保持 `NOT_RENDERED`**。
   - **C2 离线恢复与人工复评**：`data/motion-quality/q7-m7-render-recovery/C2/recovered.mp4` 独立保存，维护者已完成工作台 Tab 8 **已解盲后的离线恢复复评（非盲评）**，确认 `C2` 视口裁切修复有效（构图 `4/5`、视觉 `2/5`、动效 `4/5`、综合 `3/5`）。
   - **C3 工程修复与真实能力状态**：`P0-31` 校验误判修复已通过限定范围工程验收，但真实模型自主 GLB 生成端到端能力保持 **`NOT_VERIFIED`**，M7 真实美元费用保持 **`unknown`**。
3. **艺术质量结论**：**原始盲评已完成，恢复版本已复评（非盲评），但 Q7 总体艺术质量稳定提升仍为 `NOT_PROVEN`**。A2 样稿照搬、B2 模型自身 CSS 布局缺陷、C3 真实 GLB 复验及音频/高级 AI 三维能力，均按正式路线图登记至 Q8 与后续独立专项，本轮绝不提前实施。
4. **已知技术与产品边界（独立复审补齐）**：
   - **`P0-30` 单一重要主体持续裁切限制（已登记至 Q8 明确验收项）**：当前几何门禁仅在“至少 2 个对象持续被裁切”或“同一时间点存在 2 个以上非装饰对象且超 60% 被裁切”时判失败；若画面仅存在**单个重要主体（如独立 `hero` 对象）**在多时间点持续被裁切，当前规则可能放过。该限制已登记至 `Canvloom_Motion_Agent_2.5_Quality_Enhancement_Roadmap.md` `Q8.6`，须在 Q8 补齐负向测试并提升重要对象判定优先级。
   - **Q7-A / Q7-B 普通 Studio UI 闭环状态为 `NOT_VERIFIED`（方案 A 边界收敛）**：普通 `MotionStudio.tsx` 尚未提供前端资产选择与显式生图授权参数（`authorizeImageGeneration` / `styleframeAssetId` / `authorizedAssetIds` 等），M5/M6 Studio UI E2E 仅验证默认关闭、受控提示与 Blender 403 主机边界，不代表普通用户可通过界面完成 Q7-A/Q7-B 全流程。前端面板已明确将 Q7-A / Q7-B 标注为**「内部实验接口」**并展示清晰边界提示，完整用户 UI 交互闭环留至 Q8 统一整合。
   - **第三方压缩文件 `git diff --check` 例外说明**：新增路线图与报告文档的尾随空白已全部清零（`git diff --check origin/main...HEAD -- ':!frontend/public/motion/vendor/three/three.min.js'` 零告警）；`frontend/public/motion/vendor/three/three.min.js` 为官方第三方打包产物，保留原样不做手工篡改。
   - **工作台防重载修复与行为级回归补证**：工作台点击评分不再销毁重建 `<video>` 的修复已作为独立规范提交纳入分支（`977ff78b5`），复评 JSON（`2026-12-23T08:34:55Z`）即基于该修复后脚本生成；现已新增独立行为级 Playwright 回归测试 [test_motion_review_workbench.py](../../scripts/test_motion_review_workbench.py)（使用隔离临时目录与合成短 MP4，绝不读写用户 `data/`），实测验证点击评分后同一组 `<video>` DOM 引用完整保留、暂停视频 `currentTime` 与播放中视频的 `paused`/`currentTime` 状态均未重置、分值与评语可编辑且跨刷新持久化、`completed` 门禁在部分打分时为 `false`、全量打分后转为 `true`，并已接入 `.github/workflows/ci.yml` `browser-e2e` 任务持续回归。
5. **本轮零付费核验**：新增文本调用 `0`、图像调用 `0`、其他付费调用 `0`；未合并 PR #50、未升版本、未创建 Tag/Release、未删分支。

---

## 附录 A：离线恢复复评 JSON（`A1`、`C1` 综合分）数据一致性说明

维护者离线恢复复评文件 `data/motion-quality/q7-m7-recovery-rereview-scores.json`（`ratedAtUtc = 2026-12-23T08:34:55.236Z`，`completed = true`）保持**原样冻结、零修改**。独立复审指出其中两项数据口径不一致：

- **`A1` (`REC_05`)**：构图 `4`、视觉 `4`、动效 `5`，`overall` 记录为 `1`（评语：「修复前和修复后，感觉没有任何的变化。」）。
- **`C1` (`REC_06`)**：构图 `4`、视觉 `4`、动效 `4`，`overall` 记录为 `1`（评语：「这两个也是一样哎，修复前跟修复后没有任何的变化，和之前提到的缺点一模一样。」）。

**诚实处理口径**：
1. 评语仅能确认修复前后无变化，但不能据此推断 `overall = 1` 的主观意图（无法排除独立“是否采用/是否有改善”口径或界面误点）。
2. 本报告**不修改**原始复评 JSON，也**不替维护者补写主观解释**；`A1` 与 `C1` 的复评 `overall` 分数**不纳入** Q7 总体均分或质量胜率统计。
3. 若维护者后续确认当时 `overall = 1` 的具体含义，可作为独立维护者注记追加，不覆写原始冻结记录。
