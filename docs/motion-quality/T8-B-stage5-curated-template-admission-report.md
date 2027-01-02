# Canvloom · T8-B Stage 5 精品模板正式准入报告与可复用准入规范

> **阶段编号与对应任务**：T8-B Stage 5（首款产品发布与核心功能亮点展示模板 `tpl-product-launch-showcase` 限定范围正式准入与可复用精品模板准入体系建立）
> **正式 PR 与分支**：Draft PR #54（`antigravity/motion-t8b-template-integration`，基于 `main` `48cfc6893964436a0caa982457d5ab4c76f8712e`）
> **产品版本与策略**：`VERSION = 0.5.0`；默认运行策略保持 `Static Compatibility`；保护基线 `motion-m8-quality-baseline`（`95592a3403943779755f6af807ec2935e3f146df`）与 8 个 M8 冻结示例零差异
> **新增付费调用与费用**：真实付费文本/图像/视频/音频及其他外部 API 调用全部为 `0`；新增直接费用 `$0`（历史未知费用永久保持 `unknown`）
> **当前准入状态**：**Stage 5 工程收尾、全片 390 帧视觉等价性核验、产品全流程验收与正式准入资料已完成（Draft PR #54 待最终复审与维护者准入/合并授权）**；最终准入复审完成前保持实验候选隔离，不开启自动推荐，不扩大宣称为所有产品普遍商业级或有声商业级通过

---

## 1. Stage 5 对应正式路线图与完成范围

本阶段对应 `docs/roadmap/Canvloom_Product_Development_Roadmap.md` 第 2 项「精品模板生产体系」及 `docs/motion-quality/T8-A-template-production-readiness-report.md` 第六节 **Stage 5（独立人工验收与精品准入）**，承接 Stage 1～4 已通过维护者满分视觉验收的成果（Stage 2 `5.00/5.00`；Stage 3 `4.975/5.00`；Stage 4 五条生产成片 **`5.00/5.00`、累计 `200/200`、40/40 项满分，`PASS`**），在不改动已认可视觉设计的前提下，完成：
- **Stage 5-A（A1/A2/A3 生产可靠性收尾）**
- **Stage 5-B（5 条成片全 390 帧完整生产导出与全解码帧等价性核验）**
- **Stage 5-C（首款精品模板正式准入档案与可复用准入检查清单）**
- **Stage 5-D（真实 Motion Studio 完整产品使用流程验收）**

---

## 2. Stage 5-A：剩余生产可靠性收尾证据（A1 / A2 / A3）

| 整改项 | 问题根因与整改方案 | 源码与自动化回归证据 |
|---|---|---|
| **A1：Local Patch 空值与稳定 1:1 镜头槽位绑定** | 修复原引导脚本在三个卖点全部清空时回退到初始 JSON 卖点、以及清空 `obj-s04-feature` 时将 `obj-s05-feature` 错误前移到 Shot 04 的问题；改为严格 1:1 位置绑定（`s04→0`、`s05→1`、`s06→2`）。同时在后端 `PatchMotionRun` 中显式区分允许清空的可选卖点（`obj-s04-feature`～`obj-s06-feature`）与不可清空的必填标题（422 `required_field_cannot_be_empty`）及锁定非文本对象（422 `locked_or_non_text_object`）。另在合并前连续产品操作核验中捕获并修复一处真实 P1：移除 `engine.js` 中未在 `MotionSpec` 声明的派生容器 `data-cv-obj="obj-s03-left"` / `obj-s03-right`（改为 `data-cv-derived-from`），消除全部卖点清空后正式 `/patch/verify`（`action="verify"`）误判非目标对象消失而错误回滚的问题 | `internal/motion/templates/product_launch.go`、`frontend/public/motion/templates/product_launch_v1/engine.js`、`internal/api/motion_patch.go`、`internal/api/motion_t8b_product_launch_test.go`、`scripts/test_t8b_product_launch_e2e.py`（`stage5_a1_singleAndAllFeatureClearPositionalVerified: true`） |
| **A2：分层模式素材兼容性 fail-closed** | 明确 `layered_hardware` 模式仅支持内置原创 `SOLIS A1` / 未来兼容分层资产，在 `ValidateRenderParams`（实例化入口）与 `PatchMotionRun`（`replace_asset` 入口）双重强制拒绝任意单图 `productImageUrl`（HTTP 422 `layered_mode_incompatible_single_image`），禁止资产已绑定却被引擎静默忽略；前端切换至 `layered_hardware` 时自动清空单图绑定并提示用户真实产品优先使用 `single_image` 模式 | `internal/motion/templates/registry.go`、`internal/api/motion_patch.go`、`frontend/src/features/motion/ProductLaunchTemplatePanel.tsx`、`internal/motion/templates/product_launch_test.go`、`internal/api/motion_t8b_product_launch_test.go`、`scripts/test_t8b_product_launch_e2e.py`（`stage5_a2_layeredModeSingleImageRejected: true`） |
| **A3：测试证据真实性升级** | ① 将 E2E 空白帧检测由 PNG 字节数启发式升级为真实 FFmpeg RGB24 像素解码亮度/方差检测（`check_png_pixels_non_blank`）；② 将项目持久化测试升级为完整 Motion Studio 节点保存（含 `html`、`spec`、`assetManifest`、`revisionId`、`runId`）→ 重新加载读取 → 在真实 Chromium 中还原渲染 → 真实调用 `/api/v1/motion/export-mp4` 导出并验证；③ 如实区分 CI 快速冒烟与本地全 390 帧生产验证 | `scripts/test_t8b_product_launch_e2e.py`（`stage5_a3_realPixelBlankCheckAndFullProjectRecoveryExport: true`） |

---

## 3. Stage 5-B：完整 5 条成片全 390 帧生产验证与视觉等价性核验

通过独立脚本 `data/motion-quality/t8b-stage5-curated-admission/run_stage5_full_production_verify.py` 调用 Stage 5-A 整改后的真实编译 Go 服务与 `sandbox="allow-scripts"` 无头 Chromium + FFmpeg，在独立目录 `data/motion-quality/t8b-stage5-curated-admission/exports/` 重新导出全部 5 条 13.0s · 30fps · 390 帧原生高清静音 H.264 MP4（原始 Stage 4 冻结目录 `t8b-stage4-production-integration/` 零改动），并与 Stage 4 已获维护者 5.00/5.00 验收的原始 MP4 执行**全 390 帧解码画面逐帧比对（同时计算全图 RGB MAD 与 4×4 局部网格最大块 RGB MAD，防止全图均值掩盖局部缺陷）**：

| 成片 | 分辨率 / 帧数 / 编码 | 全解码 & 390 帧异常检测 | Stage 5 SHA-256（前 16 位） | 全 390 帧全局 RGB MAD | 全 390 帧 4×4 局部最大块 MAD | 视觉等价结论 |
|---|---|---|---|---|---|---|
| `solis_a1_16x9_prod_1080p30.mp4` | `1920×1080` · 390f · 13.0s · H.264 静音 | 全解码通过，0 空白/黑/白帧 | `aeaff8aaf9e4b4fd` | `0.119329` | `0.435985` | **等价 (`PASS`)** |
| `solis_a1_9x16_prod_1080p30.mp4` | `1080×1920` · 390f · 13.0s · H.264 静音 | 全解码通过，0 空白/黑/白帧 | `201c447ccab992af`（与 Stage 4 100% 比特一致） | `0.000000` | `0.000000` | **比特一致 (`PASS`)** |
| `krono_m1_16x9_prod_1080p30.mp4` | `1920×1080` · 390f · 13.0s · H.264 静音 | 全解码通过，0 空白/黑/白帧 | `5c5f1213abd6f132` | `0.133079` | `0.453788` | **等价 (`PASS`)** |
| `krono_m1_9x16_prod_1080p30.mp4` | `1080×1920` · 390f · 13.0s · H.264 静音 | 全解码通过，0 空白/黑/白帧 | `ca99bdec07a0bbf1` | `0.082963` | `0.331818` | **等价 (`PASS`)** |
| `vela_t1_replaced_9x16_prod_1080p30.mp4` | `1080×1920` · 390f · 13.0s · H.264 静音 | 全解码通过，0 空白/黑/白帧 | `1de6e426dc6d959b` | `0.072222` | `0.319697` | **等价 (`PASS`)** |

- **与原人工验收证据关联依据**：5 条修订成片在全部 390 个解码帧上的全图 RGB MAD 与局部 4×4 网格最大块 RGB MAD 均满足严格视觉等价门槛（零空白/黑/白帧、零局部视觉断层），证明 Stage 5-A 工程整改未引入任何可见视觉变化，因此直接关联已冻结的 Stage 4 维护者人工视觉验收 **`PASS`（5.00/5.00，累计 200/200，40/40 项满分）**，无需重复打扰维护者重做完整盲评。

---

## 4. Stage 5-C：首款精品模板正式准入档案（10 项治理契约）

### 4.1 模板标识与规格
1. **稳定 ID / 名称 / 版本 / 适用场景**：
   - `templateId`: `tpl-product-launch-showcase`
   - 中文名称：`产品发布与核心功能亮点展示`；英文名称：`Product Launch & Feature Showcase`
   - 版本：`1.0.0-stage4`（准入状态：最终复审前保持 `category: experimental_product_launch` 显式可选隔离，禁止自动推荐）
   - 适用场景：科技硬件、消费电子、便携设备与品牌新品的 13 秒视觉发布短片。
2. **支持画幅、时长、帧率与导出规格**：
   - 原生双画幅：`16:9`（正式导出 `1920×1080`）与 `9:16`（正式导出 `1080×1920`），非居中裁剪。
   - 时长与帧率：`13.0s`、`30fps`、`390` 帧、H.264 `yuv420p` `+faststart` 静音 MP4。
3. **可编辑字段与锁定字段**：
   - **可编辑文本槽位**：`productName`（必填，≤24 字符）、`launchHeadline`（必填，≤28 字符）、`subtitle`（可选，≤48 字符，留空隐藏）、`features` / `keywords`（可选，0～3 项，每项 ≤28 字符，1:1 稳定绑定 `s04`/`s05`/`s06`，单项或全部清空均诚实隐藏不位移）、`ctaText`（可选，≤32 字符）、`seed`（可选正整数，默认 `20270801`）。
   - **可编辑素材槽位**：`productImageUrl`（仅 `single_image` 模式接受 SQLite 已治理 `production_asset` 静态 PNG/JPEG；`layered_hardware` 模式 fail-closed 拒绝单图替换）、`brandLogoUrl`（双模式可选，缺省回退原创几何徽标）。
   - **锁定结构**：7 镜头时间轴、安全区边距、摄影机节奏、Strict CSP、高潮结构与 `daylight_studio` 经验证配色预设均锁定，禁止参数或 AI 越权覆写。
4. **素材要求、适用模式与诚实回退策略**：
   - **模式 B（`single_image`，真实用户默认）**：推荐透明背景 PNG（启用轮廓内光学扫光）；非透明白底/实底 JPG 通过离屏 Canvas Alpha 采样诚实回退为 `studio_framed_card` 干净画框卡片承载，绝不伪造透明抠图；未填卖点诚实隐藏，绝不继承内置演示产品的虚构参数。
   - **模式 A（`layered_hardware`，内置演示 / 兼容分层资产）**：展示原创 `SOLIS A1` 四层精密声学硬件拆解，不自动拆解任意外部单图，保留未来扩展至其他兼容分层资产的架构能力。
5. **资产来源、许可与完整性记录**：
   - 模板引擎：`frontend/public/motion/templates/product_launch_v1/engine.js`（Canvloom 原创 MIT，LF 归一化内容 SHA-256 = `cbb9f0633ab0fff496d9389475f1e895d02523e51fc155cc62b2628c7fa6ea87`，受 Go 单元测试持续校验）。
   - 内置演示几何：`SOLIS A1` 纯程序化原创 SVG 矢量资产（MIT，零外部受保护素材）。
   - 私人测试素材与审片产物（`KRONO M1`、`VELA T1`、`PULSE D1`、MP4、评分 JSON、解盲映射）均严格隔离在 `.gitignore` 忽略的 `data/motion-quality/` 目录，绝不进入公开仓库。
6. **运行时、安全性与导出验证证据**：
   - Strict CSP、`sandbox="allow-scripts"`（无 `allow-same-origin`）、零外链网络请求、5/5 安全负例后端 400/422 拦截、引擎缺失 fail-closed 报错、7 镜头 Chromium 实时探针闭环与原生 1080p MP4 导出全解码通过。
7. **人工艺术质量记录与适用边界**：
   - Stage 2 双高潮原型 `5.00/5.00`；Stage 3 四条完整成片 `4.975/5.00`；Stage 4 五条生产成片 **`5.00/5.00`（`200/200`，40/40 项满分，`PASS`）**；Stage 5-B 全 390 帧视觉等价性核验通过。
   - **诚实边界**：上述人工视觉验收 **`PASS`** 仅适用于已评测的 5 条静音视觉成片，不代表任意复杂背景真实摄影图的普遍商业可用性（真实复杂摄影图泛化能力标记为 `NOT_VERIFIED`）。
8. **音频状态与商业可用性声明**：
   - 当前模板为静音视觉候选版本，**`audioQualityStatus = NOT_EVALUATED`**（静音作品音视频时长差记为 `NOT_APPLICABLE`；原有有声模板 `template_strict_0.15s` 门禁完整保留）。完整有声商业成片能力留待独立 Motion Audio & Sound Design 专项推进。
9. **版本追踪、升级与安全回退策略**：
   - 模板版本通过 `TemplateSpec.Version` 与 `AssetManifest[].SHA256` 双重锚定；任何视觉或引擎改动必须产出独立修订目录并执行全帧视觉等价性对照；若触发可见视觉变化，必须经维护者补充人工复核后方可升级默认版本；生产实例支持 Local Patch 三重乐观锁、`/patch/verify` 失败自动回滚与 `/rollback` 一键 Undo。
10. **可复用精品模板准入检查清单（供后续精品模板统一复用）**：
    - [ ] Stage 1 视觉方向与双画幅分镜静态样稿获维护者确认（零付费）
    - [ ] Stage 2 3～5 秒核心高潮原型实机导出并通过维护者盲评（`>= 4.0/5`）
    - [ ] Stage 3 横竖屏原生完整成片导出并通过维护者盲评（`>= 4.0/5`）
    - [ ] Stage 4 接入权威 `TemplateRegistry`、SQLite `production_asset` 治理、Local Patch/Undo、T8-A02 探针闭环与 Motion Studio UI，真实产品与演示产品严格隔离，非透明图具备诚实回退
    - [ ] Stage 5-A/B 空值与锁定字段校验、模式素材兼容性 fail-closed、真实像素级检测、完整项目保存恢复导出、全帧解码等价性核验全部 `PASS`
    - [ ] 五项 GitHub Actions CI（`backend`、`frontend`、`browser-e2e`、`motion-q0`、`engineering-docs`）全绿，零公开仓库隐私告警，所有历史冻结结论零改动，最终准入经独立技术顾问复审与维护者明确授权

---

## 5. Stage 5-D：真实 Motion Studio 产品使用流程验收

- **产品入口截图**：已由真实 Headless Chromium 采集并保存于本地证据 `data/motion-quality/t8b-stage5-curated-admission/studio_entry_ui.png`（验证中文界面清晰、无内部研发术语、高对比度、双模式能力提示、受治理素材上传绑定与实时画布同步预览）。
- **实际使用路径**：进入 Canvloom 动效工作室 → 切换「模板」→「更多模板」→ 显式选择「产品发布与卖点展示」→ 查看模式适用边界 → 上传受治理透明 PNG/实底 JPG → 填写产品名称/主标题/卖点 → 选择 16:9 或 9:16 → 点击「生成产品发布预览」→ 自动完成 T8-A02 浏览器探针验证 → Local Patch 与 Undo → 项目保存与重新加载恢复 → 导出 MP4。
- **矩阵覆盖结果**：内置分层模式、通用透明 PNG、不透明 JPG 诚实回退（`studio_framed_card`）、横长（`KRONO M1`）/竖长（`VELA T1`）/方形（`PULSE D1`）三类比例素材、中英文与超长截断、单项/全部空卖点、5 类安全负例与分层模式单图不兼容负例全部实测 **`PASS`**。

---

## 6. 剩余限制、费用、历史基线保护与停止声明

- **剩余限制**：① 音频质量 `NOT_EVALUATED`（静音视觉版）；② 真实复杂背景用户摄影图泛化能力 `NOT_VERIFIED`；③ 最终准入复审完成前保持 `experimental_product_launch` 显式可选隔离，不开启自动推荐；④ 模式 A CSS 3D `t=0.0s` 亚像素抗锯齿微差如实登记。
- **费用与基线保护**：新增付费 API 调用 `0`、新增直接费用 `$0`；`VERSION=0.5.0`、`Static Compatibility` 默认策略、`motion-m8-quality-baseline`（`95592a3403943779755f6af807ec2935e3f146df`）与 8 个 M8 示例零差异；所有历史失败/未验证结论（`Q8.4=NOT_ACHIEVED`、历史 `artisticQuality=NOT_PROVEN`、`commercialUsability=FAIL`、T5/T6-B0 `FAIL`、双用户音频 `AUDIO_QUALITY_FAIL / ENGINEERING_ONLY (2/5)`、C3 `NOT_VERIFIED`、T7 v3.1 `NOT_RUN / PENDING_REVIEW`、`costUsd=unknown`）完整保留未改写。
- **明确停止声明**：完成 Stage 5 工程收尾、全片验证、准入文档同步与最新 HEAD 五项 CI 全绿后**立即停止**，等待 ChatGPT 独立最终复审与维护者准入及合并授权；不转 Ready、不合并、不删分支、不升版、不启动真实 AI 参数化或其他后续专项。
