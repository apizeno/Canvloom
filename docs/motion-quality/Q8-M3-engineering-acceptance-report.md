# Canvloom Motion Agent 2.5 · Q8-M3 全量生产回归工程验收报告与 Q8-M4 最小高信息价值评测方案

- **编制日期（UTC）**：`2026-12-26`
- **研发分支**：`antigravity/motion-q8-integration`
- **Draft PR**：[#51](https://github.com/apizeno/Canvloom/pull/51)（保持 `DRAFT`，未转 Ready、未合并、未升版本、未创建 Release）
- **保护基线**：
  - `main` 基线：`483447d94f1366b0f562b9320a51356c3ba63eba`（Q7 PR #50 Squash Merge）
  - `VERSION`：`0.5.0`（未改动）
  - `motion-m8-quality-baseline`：`95592a3403943779755f6af807ec2935e3f146df`（未改动）
  - 八个 M8 默认展示示例及 Q0～Q7 全部冻结索引与人工盲评 JSON 完整保留
- **默认策略**：`Static Compatibility`（Q3～Q7、`enableThreeHybrid`、Blender 扩展全部默认关闭；默认调用上限维持 `Fast=1`、`Standard=6`、`Pro=9` 未静默放宽）
- **本轮累计真实付费模型调用**：**文本 `0` 次、图像 `0` 次、其他付费模型 `0` 次**

---

## 一、M3 前置整改（4 项）核验结果

1. **创作入口与执行模式解耦**：移除 `MotionStudio.tsx` 切换至「专业创作」入口时自动将 `Fast` 提升为 `Pro` 的逻辑；预算档位完全由用户显式选择（`test_q8_m2_studio_ui_e2e.py` 实测 `Fast` 下切专业入口仍保持 `mode="fast"`）。
2. **移除硬编码图像模型 `gpt-image-1`**：复用既有 `providers` / `models` 注册与通道选择机制，支持多通道供应商选择；未注册 BYOK 图像模型时输入框默认为空且禁用授权复选框，用户显式填写模型 ID 后透传并在真实后端 mock 图像服务中精确校验收到的 `model` 与 `imageChannelId`（`test_q8_m2_studio_ui_e2e.py` 与 `test_q8_m2_real_backend_e2e.py` 均 `PASS`）。
3. **Fast 模式高级参数冲突防护**：当 `motionMode === 'fast'` 时，前端不发送与 Fast 策略冲突的 `styleframeAssetId` / `strictStyleframeReuse` / `enableNativeStyleframe` / `enableMultimodalAssets` / `enableThreeHybrid` / `authorizeImageGeneration`，避免普通快速创作被 HTTP 422 阻断；后端同步在编排与图像阶段前硬封顶 Fast 模式（`0` 图像调用、`0` Three.js 契约注入）。
4. **模板 A/B 切换零残留**：跟踪 `autoFilledRecipePrompt`，空白提示词下从模板 A 切至模板 B 时自动替换且不残留模板 A 文案；用户已输入自定义提示词时原样保留（`test_q8_m2_studio_ui_e2e.py` 实测 `PASS`）。

---

## 二、Q8-M3 全量生产回归矩阵（零付费 · Mock 边界透明）

| 回归领域 | 验证路径 / 测试文件 | Mock / 环境边界 | 结果 |
| --- | --- | --- | --- |
| 三大入口（自由/模板/专业）与三档模式（Fast/Standard/Pro） | `internal/api/motion_q8_m1_test.go`、`motion_q8_remediation_test.go`、`scripts/test_q8_m2_studio_ui_e2e.py` | 本地 `httptest` / Python mock 文本与图像服务，真实 Go 路由与 SQLite | **PASS**（默认调用上限严格保持 `1/6/9`） |
| Q4 Creative Design + Q7 统一整合与治理闭环 | `internal/api/motion_design.go`、`internal/motion/agent/quality_run.go`、`MotionStudio.tsx`、`internal/api/motion_q8_m3_regression_test.go` | 本地 `httptest` mock 文本与图像服务 + 真实 Go `QualityRun` 与资产服务；前端 Q4 分支完整透传 `entryMode`、`recipeId`、`reference_only` 样稿 ID、`production_asset` 列表、图像路由/供应商/通道/模型及显式图像授权/上限，不再静默丢弃；后端同一权威 `QualityRun` 执行**严格 fail-closed 生产资产治理**（资产必须存在、`GetGovernance` 可读、`usageClass == production_asset`、`verified == true` 且磁盘内容与 SHA-256 完整；治理缺失/未验证/空用途/`reference_only`/`subject_anchor`/不存在资产均拒绝进入生产 `AssetManifest` 并记录结构化降级，绝不静默授权）、`AuditHTMLAssetManifest` 审计、未授权生图 `0` 调用与 Fast 模式硬封顶 | **PASS**（5/5 Q4+Q7 组合用例 + 6/6 `TestQ8M3Q7BFailClosedProductionAssetGovernance` 正负向用例 + 4/4 M8 manifest 负向用例均通过） |
| Q7-A 样稿治理与 Q7-B 生产素材全链路 | `POST /api/v1/motion/styleframes/upload`、`internal/api/motion_q8_remediation_test.go`、`scripts/test_q8_m2_real_backend_e2e.py` | 真实 Go 后端 + SQLite + 真实 `frontend/dist` + 真实 FFmpeg MP4 导出（无 `route.fulfill`） | **PASS**（H.264 `960×540` `8.0s` MP4 `motionDiff=20.2`） |
| 付费授权生命周期与图像模型路由 | `scripts/test_q8_m2_studio_ui_e2e.py`、`scripts/test_q8_m2_real_backend_e2e.py` | 跨入口、关闭重开、完成/取消自动撤销；`maxImageCalls=1` 精确 1 次 mock 生图；未知费用不填 0 | **PASS** |
| 项目持久化、对话修改、QualityLoop 终态 | `internal/api/motion_q8_m3_regression_test.go`、`internal/api/motion_quality_loop_test.go`、`scripts/test_q6_m4_m6_e2e.py` | 内存/临时 SQLite；验证项目创建/画布保存/读取、`/motion/refine`、`/finalize` (`accept_draft`)、Local Patch/Undo 与 `AssetManifest` 保留 | **PASS** |
| 安全边界（Strict CSP / 无 `allow-same-origin` / Blender 403） | `internal/motion/runtime/wrapper_test.go`、`internal/api/motion_q8_m3_regression_test.go`、`scripts/test_q7_m5_m6_studio_ui_e2e.py` | 隔离沙盒与默认禁用 Blender 宿主门禁 | **PASS** |
| 旧 MotionSpec v1.0、8 个 M8 示例与 1080p 布局回归 | `scripts/e2e_smoke.py`、`scripts/test_motion_q0.py`、`scripts/test_q6_m1_m3_probe.py`、`internal/api/motion_q8_m3_regression_test.go` | 真实 Chromium 全视口（含 `vp-1920x1080-en-dark`）+ FFprobe/FFmpeg + `TestQ8M3M8ManifestValidationNegativeCases`（manifest 缺失/JSON 损坏/数量≠8/引用文件缺失均强制失败） | **PASS** |
| P0-29 / P0-30 几何门禁与单一 `hero` 裁切测试 | `scripts/test_q7_p029_p030_render_validity.py` | 16/16 正负向浏览器测试（含 `t=0.4s` 真实右侧裁切进场豁免与单一 `hero` 持续裁切失败） | **PASS** |
| 人工盲评工作台行为级回归 | `scripts/test_motion_review_workbench.py` | 隔离临时目录，不读写用户 `data/`，验证视频 DOM/播放进度不重置与评分持久化 | **PASS** |

---

## 三、P0-29 / P0-30 离线评测与线上生产边界声明

- **已接入线上生产**：`P0-29` 统一逻辑设计画布与视口适配（`canvloom-runtime.js`、`canvloom-three-bridge.js`）、`runtimeProbe.ts` 视口状态上报、`StrictCSP` + `sandbox="allow-scripts"`、服务端 `AssetManifest` 校验与 `Q7` 治理隔离均已在生产链路运行。
- **仅接入离线评测与回归脚本**：`P0-30` 多时间点几何裁切门禁（`evaluate_runtime_validity`）目前运行于离线评测与 CI 回归脚本（`run_q7_m7_live_eval.py`、`test_q7_p029_p030_render_validity.py`），**尚未**作为在线 `MotionStudio` 生成前置硬拦截，不将其夸大为线上生产门禁。

---

## 四、功能开关清单与一键回退手册（Release Candidate 治理）

| 能力 / 开关 | 默认值 | 强制全局关闭环境变量（最高优先级） | 回退影响 |
| --- | --- | --- | --- |
| 默认路由策略 | `Static Compatibility` | `CANVLOOM_MOTION_DISABLE_TASK_ROUTING=1` | 保持 Q2 静态兼容基线 |
| Q2 自动视觉审片（QualityLoop） | Standard/Pro 随 VLM 启用 | `CANVLOOM_MOTION_DISABLE_QUALITY_LOOP=1` | 跳过 VLM 审片，仅做零付费技术检查 |
| Q4 Creative Design | `false`（Opt-in） | `CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN=1` | 禁用 Q4 独立设计流程 |
| Q5 视觉参考 / 原语 | `false`（Opt-in） | `CANVLOOM_MOTION_DISABLE_VISUAL_REFERENCES=1` / `CANVLOOM_MOTION_DISABLE_Q5_PRIMITIVES=1` | 禁用参考图附带与 Q5 原语注入 |
| Q6 叙事导演 / Spec 2.0 / Local Patch / QL2 | `false`（Opt-in） | `CANVLOOM_MOTION_DISABLE_NARRATIVE_DIRECTOR=1` / `_SPEC_V2=1` / `_LOCAL_PATCH=1` / `_QUALITY_LOOP_V2=1` | 退回纯 v1 Spec 与全量生成 |
| Q7 样稿 / 多模态素材 / Three.js | `false`（Opt-in） | `CANVLOOM_MOTION_DISABLE_NATIVE_STYLEFRAME=1` / `_MULTIMODAL_ASSETS=1` / `_THREE_HYBRID=1` | 退回纯 2D 程序化动效，`0` 图像调用 |
| Blender 外部扩展 | `false`（外部可选） | 默认关闭，仅受宿主管理员配置启用 | 浏览器与普通用户零依赖 |

---

## 五、仍未验证事项与剩余限制（诚实边界）

1. **整体艺术质量提升**：仍为 **`NOT_PROVEN`**（Q8-M1～M3 为纯零付费工程整合与回归，未执行真实模型成片生成与人工盲评，新增模型调用 `0` 次、Token `0`、费用 `$0`）。
2. **C3 真实模型自主 GLB 生成**：仍为 **`NOT_VERIFIED`**（`P0-31` 校验误判已工程修复，尚未重新调用真实模型）。
3. **跨两家供应商真实兼容性与输入增强消融（Q8-07 / Q8-17）**：尚未执行，须待维护者明确授权 Q8-M4 预算后开展。
4. **Q4 + Q7 组合的真实付费模型视觉收益**：工程链路与治理闭环已在零付费 mock 环境下实测通过，但真实多模态模型在 Q4+Q7 组合下的成片美学提升尚未验证（归属 Q8-M4 真实评测范畴，暂不宣称质量收益）。

---

## 六、Q8-M4 最小高信息价值真实评测建议方案（待维护者明确授权后方可启动）

为以最小可控预算同时回答 Q8 核心质量问题与 Q7 遗留未验证项，建议采用**单批次受控最小矩阵（共 8 条成片，严格硬上限）**：

### 6.1 样本与消融矩阵（统一 `16:9` · `8s` · `24fps` · `960×540` · `zh`）

| 组别 | 样本 ID | 任务 | 条件配置 | 文本调用上限 | 图像调用上限 | 核心验证问题 |
| --- | --- | --- | --- | ---: | ---: | --- |
| **G1 输入增强消融**（B03 品牌叙事） | `M4-A1` | B03 | `Static Compatibility` 纯文本基线（`Standard`，无模板/无样稿） | 2 | 0 | 同模型对照基线 |
| | `M4-A2` | B03 | `Template` 显式 Recipe（`recipe-brand-narrative`） | 2 | 0 | 验证显式 Recipe 对构图与叙事的增量收益 |
| | `M4-A3` | B03 | `Pro` + 复用 Q7 冻结 `reference_only` 样稿（`0` 新增生图） | 2 | 0 | 验证 Q7-A 治理闭环下真实艺术增益 |
| **G2 素材融合与真三维**（B01 硬件拆解） | `M4-B1` | B01 | `Static Compatibility` 2D 基线（`Standard`） | 2 | 0 | 2D 对照基线 |
| | `M4-B2` | B01 | `Pro` + `enableThreeHybrid=true` + 复用真实 Blender GLB（`0` 新增生图） | 2 | 0 | **验证 Q7 遗留项 #4（C3 真实模型自主 GLB 生成端到端闭环）** |
| **G3 QualityLoop 再验收**（B02 墨印科普） | `M4-C1` | B02 | `Standard` + QualityLoop 自动审片（最多 1 轮定向修复 + 复验） | 4 | 0 | 验证升级后初稿 + 局部修复的真实人工改善率与误回退率 |
| **G4 跨供应商兼容对照**（B03 品牌叙事） | `M4-D1` | B03 | 供应商 #2（待维护者指定第二家可用模型）`Standard` 基线 | 2 | 0 | 验证 Q8-07 跨两家供应商兼容性与模型能力差异 |
| | `M4-D2` | B03 | 供应商 #2 `Template` 显式 Recipe | 2 | 0 | 验证第二家模型对模板指导的遵循能力 |

### 6.2 预算与硬上限汇总

- **总文本模型调用硬上限**：**`<= 18` 次**（`6×2 + 1×4 + 2` 预留，或严格按表 `18` 次不超限）
- **新增图像模型调用硬上限**：**`0` 次**（全部复用已冻结 `reference_only` 样稿与真实 Blender GLB；若维护者希望额外验证 1 次真实付费生图，可单列 `+1` 次并明确指定图像供应商与单价）
- **目标费用预算**：建议维护者明确批准主/备两家供应商与模型 ID 及美元上限（如 **目标 `<= $8.00 USD`**；若供应商不返回单价，继续如实记录 `costUsd=unknown` 并对照后台账单核验，绝不填 0）
- **盲评交付方式**：复用并扩展既有本地可交互评分工作台 `scripts/motion_review_workbench.py`（新增独立 Q8-M4 盲评页签与独立评分 JSON，严禁覆盖任何 Q0～Q7 历史冻结评分），支持同步播放、逐维度打分、评语、本地 JSON 持久化、复制汇总与独立导出 JSON，盲评完成前严格隐藏实验组身份，严格执行 Q8.4 原定发布门槛（未达标即如实记录，绝不事后降门槛）。
