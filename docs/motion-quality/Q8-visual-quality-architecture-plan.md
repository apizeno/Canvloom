# Canvloom Motion Agent 2.5 · Q8 视觉质量架构与零付费诊断方案

- **编制日期（UTC）**：`2026-12-27`
- **适用基线**：`antigravity/motion-q8-integration`（Draft PR #51，`VERSION=0.5.0`，`motion-m8-quality-baseline=95592a3403943779755f6af807ec2935e3f146df`）
- **默认策略边界**：`Static Compatibility` 保持默认；Q3～Q7 实验能力与本视觉质量诊断能力均保持**默认关闭（Opt-in）**；未经维护者再次授权，不将新视觉诊断变成全量作品的强制生产阻塞门禁
- **历史结论不变**：`Q8.4 = NOT_ACHIEVED`、`artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL`（`0/4`）、`C3 = VERIFIED_ENGINEERING_ONLY`（历史 Q7 `C3 = NOT_VERIFIED` 不变）

---

## 一、Q8-M4 暴露的视觉问题六大分类体系

下表将 Q8-M4 实测暴露的视觉与叙事缺陷结构化为 6 大类别，明确每类的结构化字段、检测依据、可解释原因、建议动作与处置策略（自动修复 / Fail-Closed / 仅诊断 / 安全降级）：

| 类别 | 典型表现（Q8-M4 实证） | 结构化字段 | 检测依据 | 可解释原因与建议动作 | 自动修复 | 强制 Fail-Closed | 仅记录诊断 | 允许安全降级 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **1. 内容空洞** (`content_hollowness`) | 只有装饰色块无主题；文字无法解释对象；缺少商用信息；画面在动但叙事不变（`M4-D1/D2`） | `contentDensity`, `visualFocusCount`, `largeEmptyRegionRatio`, `interKeyframeInfoDelta` | 统计非装饰可见主体数、文本块与主体语义关联度、大面积留白占比、多时间点关键帧 RGB/对象状态信息差 | 给出具体空洞维度、采样时间点与受影响场景；建议补充具象主体、产品/理念核心卖点文案与分幕信息递进 | 否（仅建议/定向修复） | 否（默认仅诊断） | **是** | **是**（保留原稿） |
| **2. 主体与层级问题** (`subject_hierarchy`) | 无明确主主体；主体面积过小；主标题/主体/辅助信息缺层级；视觉焦点与动效方向冲突（`M4-B1`） | `hasPrimarySubject`, `subjectAreaRatio`, `visualFocusCount`, `hierarchyStatus` | 检查 `hero_subject`/`product` 对象存在性、归一化包围盒面积占比（`<0.08` 过小）、标题与主体字体/空间层级 | 标明缺失主体的场景 ID 与当前面积占比；建议放大核心主体至安全区中心并建立主标题→主体→标注三层层级 | 否（局部布局可建议） | 否（默认仅诊断） | **是** | **是**（保留更优版本） |
| **3. 资产语义问题** (`asset_semantics`) | 4 个基础色块/单圆柱/盒体充当伪产品；GLB 可加载但无产品语义；无材质结构差异；测试资产误当商用资产（`M4-B2`） | `assetClass` (`placeholder_geometry` / `test_asset` / `reference_only` / `production_asset` / `semantic_3d_asset` / `commercial_ready_asset`), `engineeringChainPassed`, `visualSemanticsPassed`, `allowedInCommercialEval` | 检查资产治理记录（`usageClass`、`verified`）、来源标签（`test`/`placeholder`/`fixture`）、GLB 节点语义名/材质数量/几何复杂度 | 明确区分「工程链路可加载」与「具备商用产品语义」；占位几何体严禁标为 `semantic_3d_asset` 或 `commercial_ready_asset` | 否 | **资产治理缺失与 `reference_only` 生产绑定强制 Fail-Closed**；占位几何体标为测试态诊断 | 占位语义仅诊断 | **是**（退回纯 2D 或提示更换真实资产） |
| **4. 排版与图形关系** (`typography_graphics_relation`) | 图形/色块遮挡文字；文本与主体互不关联；留白与信息量失配；越出安全区（`M4-D1`） | `textVisibility`, `contrastStatus`, `overlapStatus`, `safeAreaStatus`, `textToSubjectLinkRatio` | 运行时对象包围盒交并比（文本与图形/主体重叠检测）、安全区边界检查（5% 内边距）、文本与对象语义词重叠检查 | 输出遮挡双方对象 ID、重叠比例与采样时间点；建议分离图文槽位、提高前景/背景对比度并绑定 `callout_targets` 关系 | 仅安全局部槽位调整 | 否（默认仅诊断） | **是** | **是**（保留原稿） |
| **5. 动效与叙事问题** (`motion_narrative`) | 动效无叙事作用；转场仅位移无信息变化；场景缺因果关系；结尾无结论或品牌记忆点（`M4-D2`） | `sceneThemes`, `copyRoles`, `motionRoles`, `sceneRelations`, `hasClosingTakeaway`, `infoProgressionScore` | 审校 `MotionSpec` 场景 `purpose`/`narrativeBeat`/`relations`、每幕文案与动效职责及尾幕结论字段 | 指出具体缺少叙事推进或结尾结论的场景 ID；建议为每幕分配独立信息增量与尾幕品牌记忆点 | 否 | 否（默认仅诊断） | **是** | **是** |
| **6. 导出后质量问题** (`post_export_quality`) | 预览正常但导出异常；SVG 快照近乎空白；FFmpeg 视频丢失主体；导出视口与逻辑画布不一致（`M4-A1/A2`） | `logicalCanvas`, `exportViewport`, `subjectBoundsStatus`, `multiTimestampSubjectPresence`, `nonBlankFrames`, `svgSnapshotStatus`, `ffmpegDecodeStatus`, `videoDurationSec`, `videoFrameCount` | 校验逻辑画布与导出分辨率宽高比、SVG 栅格化状态、FFmpeg 解码零报错、多时间点主体存在性与帧间 RGB 变化 | 输出精确故障阶段（如 `stage=svg_snapshot_rasterize`）与视口偏差；不可恢复 XML 严禁静默输出空白帧 | 仅白名单 W3C `xmlns` 清洗 | **不可恢复 XML 与 FFmpeg 解码失败 Fail-Closed** | 几何/留白告警诊断 | **是**（保留预览与原稿） |

---

## 二、四大视觉质量契约设计（复用 `QualityRun` / `RunReport`，不建平行系统）

所有契约统一定义于 `internal/motion/critic/visual_quality_contracts.go`，并以可选指针字段 `VisualQualityDiagnostics *critic.VisualQualityDiagnosticReport` 挂载至既有 `QualityRun` 与 `RunReport`（仅在显式开启诊断时写入，默认 `nil` 不影响 `Static Compatibility`）：

1. **`CompositionQualityContract`**：覆盖 `hasPrimarySubject`、`subjectAreaRatio`、`visualFocusCount`、`contentDensity`、`largeEmptyRegionRatio`、`textVisibility`、`contrastStatus`、`overlapStatus`、`safeAreaStatus`、采样时间点 `sampledTimestamps` 及逐项结构化 `issues`（含 `code`、`sceneId`、`objectIds`、`reason`、`suggestedAction`），绝不只返回单一布尔值。
2. **`SemanticAssetContract`**：严格区分 6 级资产分类：`placeholder_geometry`、`test_asset`、`reference_only`、`production_asset`、`semantic_3d_asset`、`commercial_ready_asset`。强制规则：
   - 占位几何体（如 4 色块、单圆柱、简单盒体、无语义标签 GLB）绝不能标记为 `semantic_3d_asset` 或 `commercial_ready_asset`；
   - GLB 加载成功仅记录 `engineeringChainPassed=true`，绝不自动晋升为 `semantic_3d_asset`；
   - `reference_only` 绝不能进入生产素材清单；治理缺失或 `verified=false` 继续 fail-closed。
3. **`NarrativeCoverageContract`**：记录每幕 `theme`、`primaryObjectIds`、`copyRole`、`motionRole`、`sceneRelation` 及 `closingTakeaway`，自动识别纯装饰无叙事、文字与主体脱节、无信息增量转场及缺失结尾结论。
4. **`ExportIntegrityContract`**：统一汇总逻辑画布尺寸、导出视口尺寸、主体边界状态、文字可见性、多时间点主体存在性、非空白帧校验、SVG 快照状态、FFmpeg 解码状态及最终视频时长与帧数。

---

## 三、Recipe 作用边界与 `recipe_surface_only` 诚实判定

Recipe 必须以结构化方式指导「主体是谁、表达什么、内容与装饰区分、图文对应、分幕叙事变化与结尾记忆点」。通过 `EvaluateRecipeImpact(...)` 对比基线与 Recipe 介入后的 `MotionSpec` 及渲染结构：
- 验证 Recipe 是否进入 `Planning` 与 `Implementing`；
- 若 Recipe 仅改变了颜色、圆角、线条、背景装饰等表层属性，而未改善主体定义、图文对应或分幕叙事推进，必须如实标记 **`recipe_surface_only = true`**，严禁将其计为内容质量提升。

---

## 四、失败回退与更优版本保护顺序

当视觉质量诊断发现风险时，通过 `EvaluateVisualDiagnosticFallback(...)` 严格按以下顺序执行：
1. 保留原始版本（绝不原地破坏）；
2. 生成结构化 `VisualQualityDiagnosticReport`；
3. 判断是否存在安全局部修复；
4. 若执行局部修复，记录修复前后结构化差异；
5. 若无法安全修复或候选版本诊断分低于原版本，保留更优原版本（绝不用更差版本覆盖更优版本）；
6. 绝不将诊断失败伪装成成功；
7. 绝不因实验诊断异常破坏 `Static Compatibility` 默认路径。
