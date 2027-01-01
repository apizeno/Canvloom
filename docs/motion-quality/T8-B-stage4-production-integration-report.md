# Canvloom · T8-B Stage 4 结构化模板参数化与生产集成报告

> **阶段编号与范围**：T8-B Stage 4（首款产品发布与核心功能亮点展示精品候选模板 `tpl-product-launch-showcase` 结构化参数化与生产链路集成）
> **基线分支与版本**：基于已验证 `main`（`48cfc6893964436a0caa982457d5ab4c76f8712e`）创建独立分支 `antigravity/motion-t8b-template-integration`；产品版本保持 `0.5.0`；默认运行策略保持 `Static Compatibility`
> **保护基线**：`motion-m8-quality-baseline` 指向 `95592a3403943779755f6af807ec2935e3f146df` 未改动，8 个 M8 冻结示例零差异
> **新增直接费用**：`$0`（真实付费文本/图像/视频/音频及其他外部 API 调用全部为 `0`；历史未知费用永久保持 `unknown`）
> **当前准入状态**：**工程生产集成完成（Draft PR 待审查）**；生产集成版成片艺术质量与商业可用性保持 **`NOT_EVALUATED / PENDING_REVIEW`**（不自动继承 Stage 3 原型 4.975/5 评分，不提前标记为已通过 Stage 5 精品准入）；静音视觉候选版音频质量保持 **`NOT_EVALUATED`**

---

## 1. 阶段建设目标与正式路线图对应

本阶段对应 `docs/roadmap/Canvloom_Product_Development_Roadmap.md` 第 2 项「精品模板生产体系」及 `docs/motion-quality/T8-A-template-production-readiness-report.md` 第六节 **Stage 4（结构化模板参数化与边界压测）**，承接 Stage 1～3 人工验收基础（Stage 2 双高潮原型维护者盲评均分 `5.00/5.00`；Stage 3 四条 13.0s 原型维护者盲评均分 `4.975/5.00`），将原型升级为普通用户可在 Motion Studio 中选择、配置参数、上传受治理产品图片、预览、局部修改（Local Patch）、撤销（Undo）并导出的真实生产候选模板。

---

## 2. Stage 3 三项视觉问题精准整改

针对 Stage 3 人工审片发现的三项问题，已全部在共享生产引擎 `frontend/public/motion/templates/product_launch_v1/engine.js` 中完成修复，并在本地非生产证据目录 `data/motion-quality/t8b-stage4-production-integration/fix-comparisons/` 保留 Stage 3 修复前 vs Stage 4 生产成片修复后三组对照关键帧：

| 整改项 | Stage 3 发现问题 | Stage 4 修复方案 | 核验结果 |
|---|---|---|---|
| **整改 1：模式 A 16:9 引出线** | Shot 03 中 `03 · 镀金铜动圈音腔` 引出线穿过深色板面导致局部可见性断层 | 将锚点准确移至第三层亮金外缘 `(1268, 502) -> (1340, 448) -> (1710, 448)`，红点增加亮色描边，引出线全程位于浅色摄影棚背景上 | **PASS**（高潮帧 `solis_a1_16x9_s03_climax.png` 连续清晰，无遮挡） |
| **整改 2：模式 A 9:16 首帧** | 0.00s 默认封面状态产品主体局部裁切 | 0.00s 首帧采用完整居中产品构图（`camScale: 1.05`），留出充裕左右安全边距，随后自 0.16s 平滑推入滚花旋钮微距镜头，保留核心高潮设计不变 | **PASS**（首帧 `solis_a1_9x16_s01_cover.png` 完整无裁切） |
| **整改 3：模式 B 9:16 首帧** | 0.00s 相机主体左右贴边 | 按已加载素材实际边界动态计算安全缩放系数（`dynamicInitialScale` + `camScale: 0.90`），不写死特定产品尺寸，保留充裕左右留白后平滑推进 | **PASS**（`KRONO M1` 9:16、`VELA T1` 9:16 与 1:1 `PULSE D1` 均居中且留白合理） |

---

## 3. 生产架构、权威参数化与调用链

严格复用既有 Go 模板注册表、SQLite 资产治理服务、MotionSpec 2.0、Local Patch/Undo、T8-A02 运行时探针与 T8-A03 导出门禁，**未新建第二套模板注册表、资产系统、Agent 或动效运行时**：

1. **后端权威注册与参数化**：
   - `internal/motion/templates/spec.go`：新增 `TemplateIDProductLaunchShowcase = "tpl-product-launch-showcase"`，对 `TemplatePatch` 做最小兼容扩充（`ProductName`、`LaunchHeadline`、`AssetMode`、`CTAText`、`ProductImageURL`）。
   - `internal/motion/templates/product_launch.go`：定义 `ProductLaunchShowcaseSpec()`（`version: 1.0.0-stage4`、`category: experimental_product_launch`、`13s`、`30fps`、7 镜头、`11` 个 `ObjectGraphNode`、`6` 条 `TransitionEdge`、`StrictCSP: true`、`4` 条诚实静音占位提示音 `PlaceholderKind: "silence"`），实现 `RenderProductLaunchShowcase(params)`。
   - `internal/motion/templates/registry.go`：注册 `tpl-product-launch-showcase` 并支持隔离槽位 `ApplyTemplatePatch`。候选模板保持显式可选实验态，不自动推荐为已验收精品库默认模板。
   - **单一权威素材绑定契约**：受治理本地图片仅通过静态 `<img id="cv-governed-product" src="/api/v1/assets/<id>/content">` 与 `<img id="cv-governed-logo" ...>` 绑定，兼顾服务端 `AssetManifest` 静态审计、前端 `sandboxMaterializer.ts` 安全内联（兼容 `sandbox="allow-scripts"` 无 `allow-same-origin`）与 Local Patch `replace_asset`。
2. **共享模块化生产引擎**：
   - `frontend/public/motion/templates/product_launch_v1/engine.js`：统一支持 `single_image`（通用默认模式）与 `layered_hardware`（SOLIS A1 分层演示模式），原生支持 `16:9`（`1920×1080` 设计坐标系）与 `9:16`（`1080×1920` 设计坐标系）响应式缩放。
   - **非透明图诚实回退**：通过离屏 Canvas 采样真实检测图片 Alpha 通道（`detectImageHasTransparency`）；透明 PNG 使用轮廓内光扫方案，非透明白底/实底 JPG 自动回退为干净画框卡片承载（`fallbackFrameMode: "studio_framed_card"`），不伪造透明抠图。
3. **Motion Studio 生产工作流**：
   - `frontend/src/features/motion/ProductLaunchTemplatePanel.tsx`、`MotionStudio.tsx`、`templateSlotMapping.ts`、`api/client.ts`：在 Motion Studio「模板 → 更多模板」下提供显式可选卡片与双语参数面板（支持模式切换、横竖屏切换、产品名称/标题/副标题/卖点/CTA 配置、本地上传受治理产品主图与可选品牌 Logo、实例化后自动触发 T8-A02 浏览器运行时探针验证，并接入现有版本历史、Local Patch、Undo 与 MP4 导出）。

### 3.1 参数槽位与校验规则

| 字段 | 必填 | 默认值 / 边界规则 | 安全与降级处理 |
|---|---|---|---|
| `assetMode` | 否 | `single_image`（默认）或 `layered_hardware` | 非法枚举回退默认并记录；不宣称支持任意用户图自动拆解 |
| `aspectRatio` | 否 | `16:9` 或 `9:16` | 原生双画幅独立构图，非居中裁切 |
| `productName` | 否 | 最长 24 字符 | 后端校验截断 + HTML/Script 转义防注入 |
| `launchHeadline` | 否 | 最长 28 字符 | 后端校验截断 + HTML/Script 转义防注入 |
| `subtitle` | 否 | 最长 48 字符 | 后端校验截断 + HTML/Script 转义 |
| `keywords`（卖点） | 否 | 最多 3 项，留空自动隐藏 | 未提供卖点时隐藏对应卖点模块，不生成空白卡片或编造参数 |
| `ctaText` | 否 | 最长 32 字符 | 后端校验截断 + HTML/Script 转义 |
| `productImageUrl` | 单图模式推荐 | 仅接受 SQLite 已治理 `production_asset` 路径 | 严格拒绝 `reference_only`、Base64 `data:`、外部 URL、不存在 ID 与路径穿越（HTTP 400/422） |
| `brandLogoUrl` | 否 | 仅接受 SQLite 已治理 `production_asset` 路径 | 缺省时优雅回退至原创几何徽标 |

---

## 4. 生产链路 5 条成片与边界实测验证

通过 `data/motion-quality/t8b-stage4-production-integration/export_stage4_production_films.py` 调用真实编译 Go 服务（`POST /api/v1/assets` → `POST /api/v1/motion/templates/instantiate` → `sandbox="allow-scripts"` 无头 Chromium 逐帧渲染 → FFmpeg H.264），完成 5 条完整 13.0s 390 帧 30fps 原生高清静音 MP4 导出及全量检测：

| 成片（本地路径 `data/motion-quality/t8b-stage4-production-integration/`） | 模式 & 画幅 | 实际分辨率 / 帧数 / 时长 | 全解码 & 390 帧像素扫描 | 确定性 Seek | SHA-256（前 16 位） |
|---|---|---|---|---|---|
| `solis_a1_16x9_prod_1080p30.mp4` (`T8B4-L01`) | `layered_hardware` · 16:9 | `1920×1080` · 390f · 13.0s · 静音 | `full_decode_ok=true`, 空白/黑/白帧均为 `0` | `t=5.5s` 精确一致；`t=0.0s` 存在 CSS 3D 亚像素抗锯齿微差（如实记录） | `761e5a7305db9231` |
| `solis_a1_9x16_prod_1080p30.mp4` (`T8B4-P01`) | `layered_hardware` · 9:16 | `1080×1920` · 390f · 13.0s · 静音 | `full_decode_ok=true`, 空白/黑/白帧均为 `0` | `t=5.5s` 精确一致；`t=0.0s` 存在 CSS 3D 亚像素抗锯齿微差（如实记录） | `201c447ccab992af` |
| `krono_m1_16x9_prod_1080p30.mp4` (`T8B4-L02`) | `single_image` · 16:9 | `1920×1080` · 390f · 13.0s · 静音 | `full_decode_ok=true`, 空白/黑/白帧均为 `0` | `t=0.0s` 与 `t=5.5s` 100% 比特精确一致 | `c262bc15b823abd8` |
| `krono_m1_9x16_prod_1080p30.mp4` (`T8B4-P02`) | `single_image` · 9:16 | `1080×1920` · 390f · 13.0s · 静音 | `full_decode_ok=true`, 空白/黑/白帧均为 `0` | `t=0.0s` 与 `t=5.5s` 100% 比特精确一致 | `24e96809ddc41675` |
| `vela_t1_replaced_9x16_prod_1080p30.mp4` (`T8B4-R01`) | `single_image` 替换素材+中文文案 · 9:16 | `1080×1920` · 390f · 13.0s · 静音 | `full_decode_ok=true`, 空白/黑/白帧均为 `0` | `t=0.0s` 与 `t=5.5s` 100% 比特精确一致 | `6ca67c3b5a73222a` |

额外边界实测（关键帧与运行时元数据）：
- **第三比例素材（1:1 方形 `pulse_d1_square_dock_transparent.png`）**：9:16 封面、高潮、落版构图居中无裁切，0 JS 错误。
- **非透明实底图（`krono_m1_opaque_bg.jpg`）**：实测 `transparencyDetected: false`、`fallbackFrameMode: "studio_framed_card"`，画框承载清晰自然，0 JS 错误。
- **真实用户复杂摄影图泛化能力**：当前测试素材均为原创受控资产，真实复杂背景摄影图泛化能力诚实标记为 **`NOT_VERIFIED`**。

---

## 5. 共享审片工作台升级与回归

升级共享脚本 `scripts/motion_review_workbench.py`（零新增并行系统、完全兼容并保护全部历史冻结评分 JSON）：
- 吸收 Stage 2/3 验证的完整 HTTP `Range` / `206 Partial Content` / `416 Range Not Satisfiable` / `HEAD` 与流式分块传输修复，解决 `<video>` `seekable=[0,0]` 问题。
- 新增 **Tab 14（`14. T8-B Stage 4 生产复核`）**：支持 16:9 双路对照、9:16 双路对照、替换素材成片预览、同步播放/暂停/进度条/关键镜头快捷跳转（`0.00s` / `5.50s` / `12.20s`）/倍速、三项视觉整改前后对照图，以及独立保存至 `t8b-stage4-blind-scores.json` 的交互评分、复制汇总与导出 JSON。
- 启动方式：`python scripts/motion_review_workbench.py --port 8765`，访问 `http://127.0.0.1:8765/?tab=t8bs4`。

---

## 6. 自动化测试与 CI 验证

| 检查项 | 命令 | 结果 |
|---|---|---|
| Go 全量单元与集成测试（含 `product_launch_test.go` 与 `motion_t8b_product_launch_test.go`） | `go test ./...` / `go vet ./...` / `go build ./cmd/server` | **PASS** |
| 前端类型检查、生产构建与单元测试 | `cd frontend; pnpm typecheck; pnpm build` + `test_motion_studio_ia.mjs` + `test_motion_version_state.mjs` | **PASS** |
| T8-B Stage 4 完整生产链路 E2E（安全负例 5/5、Local Patch+409+Verify+Undo、非透明图回退、MP4 导出+FFprobe/FFmpeg、工作台 Range/206、真实 Motion Studio UI 点击闭环） | `python scripts/test_t8b_product_launch_e2e.py`（已接入 `.github/workflows/ci.yml` `browser-e2e`） | **PASS**（0 付费调用） |
| T2 / T3 模板与 T8-A02/A03 门禁回归 | `python scripts/test_q8_t2_templates_e2e.py` + `python scripts/test_q8_t3_studio_selection_e2e.py` | **PASS** |
| 共享审片工作台回归 | `python scripts/test_motion_review_workbench.py` | **PASS** |
| Q0 交付物、工程文档、版本一致性、隐私卫生与 M8 基线保护 | `test_motion_q0.py` + `test_engineering_readiness.py` + `check_version_consistency.py` + `check_public_repo_hygiene.py` | **PASS**（`P0=0 P1=0`，M8 0 差异） |

---

## 7. 已知问题（P0 / P1 / P2）、历史结论保护与停止声明

- **P0**：无。
- **P1**：
  1. 生产集成版 5 条成片尚未经过维护者人工复核与 Stage 5 正式准入，**生产版艺术质量与商业可用性保持 `NOT_EVALUATED / PENDING_REVIEW`**。
  2. 当前模板为静音视觉候选版本，**音频质量保持 `NOT_EVALUATED`**（静音作品音视频时长差门禁记为 `NOT_APPLICABLE`；原有有声模板 `template_strict_0.15s` 门禁完整保留未降级）。
  3. 真实用户复杂摄影图泛化能力标记为 `NOT_VERIFIED`。
- **P2**：
  1. 模式 A（CSS 3D 分层）在 `t=0.0s` 重复 seek 时存在浏览器 GPU/软件光栅化亚像素抗锯齿微差（`t=5.5s` 精确一致），如实记录不伪造零误差。
  2. `scripts/test_workbench_export_save_regression.py` 存在既有 T7 维度 ID 历史不匹配（早于本阶段，未在 CI 列表内），本阶段未擅自改写旧回归断言。
- **历史冻结结论永久保护**：继续完整保留 `Q8.4=NOT_ACHIEVED`、历史 `artisticQuality=NOT_PROVEN`、`commercialUsability=FAIL`、T5/T6-B0 `FAIL`、双用户 HTML 模板音频 `AUDIO_QUALITY_FAIL / ENGINEERING_ONLY (2/5)`、C3 真实模型自主 GLB `NOT_VERIFIED`、T7 v3.1 人工审片 `NOT_RUN / PENDING_REVIEW` 及所有历史 `costUsd=unknown`。
- **明确停止声明**：本阶段在提交 Draft PR 且最新 HEAD 五项 CI 全部通过后**立即停止**，等待维护者人工复核与独立技术顾问代码审查；不自动转 Ready for Review、不合并 PR、不升级 `VERSION`、不启动 Stage 5 正式精选库准入、真实 AI 参数化、M9、独立音频专项、高级 AI 三维制作专项或 Local AI Runtime L1。
