# Canvloom Motion Agent 2.5 · Q6 M1～M3 工程验收报告

- **分支**：`antigravity/motion-q6-narrative-object-control`
- **基线 `main` SHA**：`ec7869aa35b0c84805c341523bb06578a33ba2bd`
- **产品版本**：`0.5.0`（`VERSION` 单一来源未变更）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动），Q0～Q5 冻结质量证据与 8 个 M8 默认示例零修改
- **授权范围**：**仅实施 Q6 M1（MotionSpec 2.0 契约底座）、M2（智能叙事导演）与 M3（对象绑定与运行时探针）**；M4～M6 未提前实施，零付费模型调用，默认策略保持 `Static Compatibility`（Q3/Q4/Q5/Q6 实验开关默认关闭）。

---

## 1. M1～M3 实际实现总览

### M1：MotionSpec 2.0 契约底座与 Q6 实验开关依赖矩阵
- **统一 Schema**：新增 [`internal/motion/spec/v2.go`](../../internal/motion/spec/v2.go) 并向后兼容扩展 [`internal/motion/spec/spec.go`](../../internal/motion/spec/spec.go)，统一以下实体类型、消费者与校验规则：
  - `Narrative`、`SemanticBinding`、`Scene`（新增可选 `NarrativeBeat`、`Objects`、`Relations`）、`SceneObject`、`ObjectRelation`、`MotionAnchor`、`EditableCapability`、`UserExplicitConstraint`、`DirectorInference`、`FactBoundaryItem`、`TerminologyGloss`。
- **自由创作与对象能力分级**：
  - 保留自由 HTML/SVG/Canvas/CSS/GSAP 创作，不强制所有视觉元素注册为可编辑对象；结构化上限（每场景 ≤ 12、总计 ≤ 48）仅约束声明对象，不限制实际 DOM/SVG/粒子节点数。
  - 明确区分 5 类对象能力层级：`html_dom`、`svg_vector`、`canvas_custom`、`unbound`、`partial_bound`。模型声明的 `editableProps` 仅作候选（`Candidate=true, Verified=false`），`canvas-custom` 严禁冒充 DOM 可编辑对象。
- **v1/v2 双向兼容与未知字段保留**：
  - 自定义 `UnmarshalJSON`/`MarshalJSON` 通过 `ExtraFields` 原样保留未来版本或未知扩展字段，不强制升级 v1.0 项目，也不因对象标注不完整拒绝正常可播放作品。
  - 确定性校验全局对象 ID 唯一性、跨场景持久对象（`PersistsAcrossScenes` / `CrossSceneID`）、`parentId` 环、`dependsOn` 环与入场时序、以及 `relations`/`semanticBindings`/`terminologyGloss` 悬空引用。
- **四级优先级与开关依赖矩阵**（[`internal/motion/agent/q6_flags.go`](../../internal/motion/agent/q6_flags.go)）：

| 请求开关组合 | `narrativeDirector` | `motionSpecV2` | `localPatchEdit` | `qualityLoopV2` | `objectLevelCheckAvailable` | 降级/说明 |
| --- | :---: | :---: | :---: | :---: | :---: | --- |
| 默认（全未开启） | `false` | `false` | `false` | `false` | `false` | `Static Compatibility` |
| 仅 `enableNarrativeDirector` | `true` | `false` | `false` | `false` | `false` | 独立生效，零依赖 |
| 仅 `enableMotionSpecV2`（有绑定） | `false` | `true` | `false` | `false` | `true` | 独立生效 |
| `enableLocalPatchEdit`（无 SpecV2） | `false` | `false` | **`false`** | `false` | `false` | `requires motionSpecV2 and verified object bindings` |
| `enableLocalPatchEdit`（SpecV2 + 0 绑定） | `false` | `true` | **`false`** | `false` | `false` | `zero deterministically verified object bindings` |
| `enableLocalPatchEdit`（SpecV2 + 有绑定，M1～M3） | `false` | `true` | **`false`** | `false` | `true` | `M4 patch engine not enabled in M1-M3 milestone` |
| `enableQualityLoopV2`（无 SpecV2） | `false` | `false` | `false` | `true` | **`false`** | 仅采样/审片优化可用，不宣称对象级检查 |

优先级严格遵循：`CANVLOOM_MOTION_DISABLE_*` > 请求 `disable*` > 请求 `enable*` / `CANVLOOM_MOTION_ENABLE_*` > 默认 `false`。

### M2：智能叙事导演（Narrative Director）
- **双路径融合，零新增默认调用**：
  - 扩展 [`internal/motion/agent/analysis.go`](../../internal/motion/agent/analysis.go) 零调用识别 9 类 `ContentCategory`（`explainer_science`、`industrial_breakdown`、`data_story`、`product_showcase`、`brand_narrative`、`festive_ceremonial`、`emotional_mood`、`abstract_visual`、`general`）、`NarrativeMode`、`AllowMultiTheme`、`AllowTextless`。
  - 新增 [`internal/motion/agent/narrative_director.go`](../../internal/motion/agent/narrative_director.go)，同时接入：
    1. 普通生成链路 `POST /api/v1/motion/generate`（[`orchestrator.go`](../../internal/motion/agent/orchestrator.go) + [`motion.go`](../../internal/api/motion.go)）；
    2. Q4 创意设计链路 `POST /api/v1/motion/runs/design` & `/implement`（[`prompt_builder.go`](../../internal/motion/agent/prompt_builder.go) + [`motion_design.go`](../../internal/api/motion_design.go)）。
  - 维持共享调用上限（Fast ≤ 1、Standard ≤ 6、Pro ≤ 9）；Fast 模式使用轻量单次叙事引导，零额外调用。
- **反模板化与事实边界**：
  - 科普/工业/数据类任务要求建立 `用户需求 → 核心表达目标 → 信息组织 → 视觉实体 (semanticBindings) → 动画行为` 链路并注入 Implementing 阶段；
  - 品牌/节庆/情绪/抽象及用户要求的多主题、非线性、无文字/纯视觉作品自动切换至 `ANTI-TEMPLATING` 自由模式，不强行套用单一论点或四段科普模板；
  - 明确区分 `user_provided_fact`、`director_inference`、`general_knowledge`、`conceptual_illustration` 与 `unverified_claim_forbidden`，且 `externalFactChecked` 恒为 `false`。
  - 支持 `NarrativeOverride`，用户覆盖项标记 `OverriddenByUser=true` 且不可被模型覆盖。

### M3：对象静态绑定审计与真实 Chromium 运行时探针
- **静态绑定审计**（[`internal/motion/critic/binding_audit.go`](../../internal/motion/critic/binding_audit.go)）：
  - 基于 `golang.org/x/net/html` 解析真实 DOM，扫描 `data-cv-scene`、`data-cv-obj`、`data-cv-text` 与 `CV_TIMINGS`，记录声明数、唯一匹配数、缺失/重复/未注册/不支持对象、可编辑数与覆盖率；
  - 重复绑定与缺失绑定严禁进入可编辑态；`StaticOnly` 恒为 `true`（静态标注不等于运行时存在）。
- **真实运行时探针与安全校验**（[`canvloom-runtime.js`](../../frontend/public/motion/canvloom-runtime.js)、[`runtimeProbe.ts`](../../frontend/src/features/motion/runtimeProbe.ts)、[`runtime_probe.go`](../../internal/motion/critic/runtime_probe.go)）：
  - 严格维持 `StrictCSP` 与 `sandbox="allow-scripts"`（零 `allow-same-origin`）；
  - `canvloom-inspect-objects` 使用 `window.__canvloomMotion.pause()/seek(t)` 采样并在结束后恢复原播放位置与播放状态；支持 HTML/SVG 坐标归一化、嵌套 transform、祖先 `opacity/display/visibility` 传播、视口裁切、旋转与遮罩/裁切路径检测；
  - 宿主侧将所有 `postMessage` 视为不可信输入，强制校验 `e.source`、`requestId`、`runSessionId`、对象数上限（64）、文本长度（200）、消息体积（64KB）与超时；
  - 重叠分类严格区分 4 类（`confirmed_technical_anomaly`、`suspected_layout_issue`、`legitimate_artistic_overlap`、`indeterminate`），**绝不将 AABB 相交直接判为硬失败**；
  - `canvloom-highlight-object` 生成的 `data-cv-editor-overlay="true"` 覆盖层在 `captureSnapshot()` 中自动剔除，绝不污染关键帧、审片截图或 MP4 导出。

---

## 2. 实际上下文增量实测（Mock HTTP 对照）

源自 `TestQ6OrchestratorPlanningAndImplementingContextAndCallBudget` 实测（`B02` 8s 科普任务，Standard 模式，总调用数均为 `2` 次）：

| 阶段 | 基线（Q6 OFF）vs Q6（Narrative + SpecV2 ON）增量 | 备注 |
| --- | --- | --- |
| `planning` | `+3,354 chars`（`+886 est tokens`） | 未重复堆叠 Q3/Q4/Q5 资源 |
| `implementing` | `+1,561 chars`（`+881 est tokens`） | 仅注入 `CoreThesis`、`TerminologyGloss`、`SemanticBindings` 与精简 `data-cv-*` 契约 |

*(注：以上为初始工程实测值，并非声称最佳阈值；后续需在真实模型消融中评估质量收益。)*

---

## 3. 离线测试与真实 Chromium 验证证据

| 验证项 | 命令与范围 | 结果 |
| --- | --- | --- |
| Go 全量单测 & 构建 | `go test ./...` & `go build ./cmd/server`（含 `v2_test.go`、`q6_flags_test.go`、`q6_m1_m3_test.go`、`binding_probe_test.go`、`motion_q6_test.go`） | **`PASS`** |
| 前端类型检查与构建 | `pnpm typecheck` & `pnpm build` | **`PASS`** |
| Q0 交付物与版本一致性 | `python scripts/test_motion_q0.py` & `python scripts/check_version_consistency.py` | **`PASS`**（`VERSION=0.5.0`） |
| 真实 Chromium M3 探针 & 8 个 M8 示例回归 | `python scripts/test_q6_m1_m3_probe.py`（本地证据归档于 `data/motion-quality/q6-m1-m3-probe-evidence/`：`probe-evidence-report.json`、`preview-with-highlight.png`、`captured-frame-t2.5s-clean.jpg`） | **`PASS`**（`strictSandbox=allow-scripts`，10 对象多时刻 seek、SVG 位移 `320→470px`、祖先隐藏 `false→true`、高亮泄漏像素 `0`、伪造消息拒绝、8/8 M8 示例 `hasBridge=true`、`pageErrors=0`） |
| GitHub Actions 5 项 CI | 见本 Draft PR Checks（提交推送后核验） | 待 CI 完成 |

---

## 4. 已知限制与尚未解决的问题

1. **M4～M6 尚未实施**：本轮按授权止步于 M1～M3，局部编辑补丁引擎（M4）、QualityLoop 2.0 按需审片与 Gemini 成本优化（M5）、以及前端渐进式对象编辑器 UI（M6）待审查批准后实施。
2. **尚未执行真实付费模型质量消融**：本轮零付费调用，Narrative Director 与 MotionSpec 2.0 对真实人工七维评分及 6 项内容诊断的实际提升仍属待验证假设。
3. **动态延迟创建对象**：若作品在 `t > 0` 通过 JS 动态创建 DOM 节点，M3 静态绑定审计（`StaticOnly=true`）会将其标为 `missing`，需依赖运行时多时刻探针确认其真实存在性。
4. **本地 Windows Docker Desktop 未启动**：本地未执行 Docker 容器构建，Docker 镜像与 Linux 容器冒烟由 GitHub Actions `browser-e2e` 作业实测覆盖。
