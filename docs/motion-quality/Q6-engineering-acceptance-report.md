# Canvloom Motion Agent 2.5 · Q6 完整工程验收报告（M1～M6）

- **阶段**：Q6（`MotionSpec 2.0 · 智能叙事导演与对象级制作控制`）完整工程实施（M1～M6）
- **分支 / Draft PR**：`antigravity/motion-q6-narrative-object-control` · [Draft PR #49](https://github.com/apizeno/Canvloom/pull/49)
- **基线 `main` SHA**：`ec7869aa35b0c84805c341523bb06578a33ba2bd`
- **产品版本**：`0.5.0`（`VERSION` 单一来源未变更）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动）；Q0～Q5 冻结质量证据、历史人工评分与 8 个 M8 默认示例零改动
- **默认策略**：`Static Compatibility`（Q3/Q4/Q5/Q6 实验开关全部默认关闭）
- **付费调用**：**零付费模型 API 调用**（真实质量消融评测待维护者审批预算后另行执行）

---

## 1. 实际实现文件清单（M1～M6）

### 后端（Go）
- **M1 契约底座与四态开关治理**：
  - `internal/motion/spec/spec.go`、`internal/motion/spec/v2.go`、`internal/motion/spec/v2_test.go`
  - `internal/motion/agent/q6_flags.go`、`internal/motion/agent/q6_flags_test.go`（区分 `Requested` / `Configured` / `Available` / `ActiveInRun` + `GlobalDisabled`）
- **M2 智能叙事导演（双路径覆盖）**：
  - `internal/motion/agent/analysis.go`、`internal/motion/agent/narrative_director.go`、`internal/motion/agent/q6_m1_m3_test.go`
  - `internal/motion/agent/orchestrator.go`、`internal/motion/agent/prompt_builder.go`
  - `internal/api/motion.go`、`internal/api/motion_design.go`
- **M3 对象绑定审计（含文本槽归属边界修正）与运行时探针**：
  - `internal/motion/critic/binding_audit.go`（基于 `golang.org/x/net/html` 跟踪 `ownerStack`，拒绝跨对象/重复/含子元素或 `<tspan>` 的文本槽，并校验 `CV_TIMINGS` 实际被脚本消费）
  - `internal/motion/critic/runtime_probe.go`、`internal/motion/critic/binding_probe_test.go`
- **M4 声明式局部编辑引擎与版本提交治理**：
  - `internal/motion/patch/patch.go`、`internal/motion/patch/sanitize.go`、`internal/motion/patch/patch_test.go`
  - `internal/motion/agent/quality_run.go`（扩展不可变 `CandidateRevision` 携带 `Spec`/`SpecSHA256`/`Source`/`EditMode`/`TargetObjectIDs`）
  - `internal/api/motion_patch.go`（`POST /api/v1/motion/runs/:runId/patch` 与 `/rollback`）、`internal/api/router.go`、`internal/api/motion_q6_test.go`
- **M5 QualityLoop 2.0 与 Gemini 适配**：
  - `internal/motion/critic/ql2_policy.go`、`internal/motion/critic/ql2_policy_test.go`
  - `internal/protocol/adapters/gemini/generate.go`、`internal/protocol/adapters/gemini/generate_test.go`
  - `internal/api/motion_quality_loop.go`

### 可信运行时、前端与验证脚本
- `frontend/public/motion/canvloom-runtime.js`（维持 `StrictCSP` 与 `sandbox="allow-scripts"`，零 `allow-same-origin`）
- `frontend/src/features/motion/runtimeProbe.ts`、`frontend/src/features/motion/Q6DirectorPanel.tsx`
- `frontend/src/features/motion/MotionPlayer.tsx`、`frontend/src/features/motion/MotionStudio.tsx`、`frontend/src/api/client.ts`
- `scripts/motion_q0_benchmark.py`（新增 4 个 Q6 开关及 `runConfig` 续跑漂移拦截）
- `scripts/test_q6_m1_m3_probe.py`、`scripts/test_q6_m4_m6_e2e.py`

---

## 2. M4 Patch 协议、能力矩阵与安全边界

### 2.1 七类声明式操作与实际能力矩阵

| 操作 | 适用对象类型 | 校验与执行机制 | LLM 调用 | 不适用/拒绝条件 |
| --- | --- | --- | ---: | --- |
| `set_text` | 具有唯一归属纯叶子文本槽的 HTML / SVG `<text>` | 仅改归属文本槽，同步 `MotionSpec.copyText` | `0` | 跨对象 `data-cv-text`、重复文本槽、含子元素/`<tspan>`/图标、`canvas-custom` |
| `set_transform` | 唯一绑定 HTML / SVG | 写入 `<style id="cv-patch-overrides">` 独立 `translate`/`scale`（与 GSAP `transform` 矩阵安全叠加，SVG 附加 `transform-box: fill-box`） | `0` | 越界 `dx/dy ∉ [-960,960]`、`scale ∉ [0.1,4.0]`、`canvas-custom` |
| `set_style` | 唯一绑定 HTML / SVG | 白名单属性（`color`/`backgroundColor`/`fill`/`stroke`/`opacity`）+ 正则色值校验 | `0` | 非法色值、`url()`、`expression()`、任意 CSS |
| `set_z_index` | HTML（`z-index`） / SVG（父节点 DOM 重排） | HTML 写 `z-index`，SVG 重排父容器子元素顺序，同步 `MotionSpec.zIndex` | `0` | `zIndex ∉ [0,999]`、`canvas-custom` |
| `set_visibility` | 唯一绑定 HTML / SVG | 受控 `display:none !important; visibility:hidden !important;` 切换 | `0` | 未绑定/重复绑定 |
| `set_timing` | 经验证消费 `CV_TIMINGS["<id>"]` 的对象 | 仅改 `CV_TIMINGS` 内 `start`/`end` 数值 + 校验 `dependsOn` 顺序 + 同步 `MotionSpec.lifecycle` | `0` | 未消费 `CV_TIMINGS` 返回 `timing_not_deterministically_editable` |
| `replace_object_subtree` | 无嵌套子对象的唯一绑定 HTML / SVG | 严格白名单消毒（禁 `<script>`/`<style>`/`<iframe>`/`<foreignObject>`/`on*`/`javascript:`/外部 `<use>`/CSS `url()`），校验非目标 ID 冲突与 `<script>` 引用 `#id` 保留 | 按需 | 含子 `data-cv-obj`、破坏脚本引用 `#id`（`broken_animation_selector_dependency`）、恶意负载 |

### 2.2 原子提交、冲突处理与用户 vs 自动修复策略
- **乐观锁与幂等**：`PatchMotionRun` 校验 `baseRevisionId`、`baseHtmlSha256`、`baseSpecSha256`，失配返回 `409 Conflict`；同 `idempotencyKey` 原样重放不重复创建版本；全局禁用环境变量 `CANVLOOM_MOTION_DISABLE_LOCAL_PATCH=1` 始终返回 `403` 覆盖历史配置。
- **失败保护**：Patch 拒绝时保留原作品，返回 `fallbackReason` 与 `fullRefineAvailable: true`、`autoFullRegenBlocked: true`，**绝不未经用户确认自动触发付费整页重生成**。
- **用户修改优先**：`source=user_direct` 立即晋升 `SelectedRevisionID`，不会被 QualityLoop 自动选择器静默回退。

---

## 3. M5 QualityLoop 2.0 决策与六维正交状态矩阵

- **六维正交状态**（`critic.QualityLoopV2Status`）：独立记录 `technicalStatus`、`visualEvaluationStatus`、`contentEvaluationStatus`、`repairStatus`、`selectionStatus`、`rolledBack`，不混淆技术通过与视觉合格，不将新增内容诊断混入历史七维均分。
- **安全去重与公共锚点**：`DeduplicateCapturedFrames` 严禁删除 `opening`、`ending`、`transition_pre/post`、`styleframe_anchor`、`prior_defect_anchor`、空白帧及 Layer 1.5 标记的异常时间戳；`BuildAdaptiveSamplingPlan` 保留前后对比公共采样锚点。
- **Gemini 协议适配**：`gemini.GenerateAdapter` 在 `ResponseFormat` 存在时发送 `responseMimeType: "application/json"`（诚实标注 `structuredOutputMode="json_object"` 而非严格 `json_schema`）；遇上游返回 `unsupported_structured_output` 且共享预算允许时，执行 1 次计入 `BudgetTracker` 的 `prompt_only` 兼容降级重试；`MAX_TOKENS` 准确识别为截断。
- **按需修复门控**：无客观阻塞缺陷且高分初稿（仅余主观审美建议）触发 `stop_accept`；缺陷精准定位至已验证对象时优先 `local_patch_first`。

---

## 4. 离线工程验收与真实 Chromium / MP4 实测证据

| 验证项目 | 命令与产物 | 实测结果 |
| --- | --- | --- |
| Go 静态检查 & 全量单测 | `go vet ./...` & `go test ./...`（含 `v2_test.go`、`q6_flags_test.go`、`q6_m1_m3_test.go`、`binding_probe_test.go`、`ql2_policy_test.go`、`patch_test.go`、`generate_test.go`、`motion_q6_test.go`） | **`PASS`**（Linux CI 执行 `go test -race ./...`） |
| 前端类型检查与生产构建 | `pnpm typecheck` & `pnpm build` | **`PASS`**（`dist/assets/index-DbeSWuOc.js`） |
| 真实 Chromium M3 探针 & 8 个 M8 示例 | `python scripts/test_q6_m1_m3_probe.py`（`data/motion-quality/q6-m1-m3-probe-evidence/`） | **`PASS`**（`strictSandbox=allow-scripts`，SVG 位移 `320→470px`，高亮泄漏像素 `0`，8/8 M8 示例 `hasBridge=true`，`pageErrors=0`） |
| 真实 Chromium + Go API + FFmpeg MP4 端到端 | `python scripts/test_q6_m4_m6_e2e.py`（`data/motion-quality/q6-m4-m6-e2e-evidence/`：`before-patch-t1.5s.jpg`、`after-patch-t1.5s.jpg`、`patched-export.mp4`、`motion-studio-q6-ui.png`） | **`PASS`**：0 调用 Patch 修改文案为 `先去噪，后精准放大`、位移动画 `72→95px`、真实时间轴 `0.1s→0.55s` 生效（`t=0.35s` 由可见变隐藏）、非目标 SVG 坐标 `360→360px` 不变、真实导出 H.264 `960×540` MP4（`9,781 bytes`、`12` 帧）、Undo 精确恢复 `rev-000` |
| Q0 基线与版本一致性 | `python scripts/test_motion_q0.py` & `python scripts/check_version_consistency.py` | **`PASS`**（`VERSION=0.5.0`） |
| GitHub Actions 5 项 CI | Draft PR #49 Checks | 见 PR #49 最新提交 CI 链接 |

---

## 5. Q6 真实付费质量评测方案与预算申请（待维护者授权，本轮零付费）

严格遵循“不得将逐步累加实验误称为完全独立四因素因果验证”，建议后续采用独立对照实验组（默认优先 `gemini-4-neon`，不硬编码为唯一模型，控制协议/运行时/预算一致）：

| 实验组 | 对照设计 | 任务样本 | 预计调用上限 | 独立验证目标 |
| --- | --- | --- | ---: | --- |
| **A（Narrative Director 独立对照）** | `G0 (全关)` vs `A1 (仅 NarrativeDirector=ON)` | B01 / B02 / B03 各 1 对 | ≤ 18 calls | 独立验证内容清晰度、受众可理解性、信息价值、叙事递进与事实安全性 |
| **B（MotionSpec 2.0 独立对照）** | `G0` vs `B1 (仅 MotionSpecV2=ON)` | B01 / B02 各 1 对 | ≤ 12 calls | 独立验证对象绑定覆盖率、可编辑对象比例及是否损伤自由视觉美感 |
| **C（局部编辑 vs 整页重生成）** | 固定同一已生成 v2 初稿 + 同一修改需求 | 1 个固定初稿 × 2 路径 | ≤ 2 calls（直调 0 call） | 对比 Token/耗时、目标修复效果及非目标对象零破坏率 |
| **D（QL 2.0 vs 旧版 QualityLoop）** | 固定同一初稿 + 同模型 | 1 个固定初稿 × 2 路径 | ≤ 6 calls | 对比去重前后帧数、Gemini JSON 稳定性、Token 实际消耗与人工质量保持 |
| **E（自由艺术与无文字保护）** | 抽象/情绪/无文字自由创作任务（`NarrativeDirector=ON`） | 1 个自由创作任务 | ≤ 6 calls | 验证叙事导演不会强行模板化或破坏纯视觉艺术表达 |

- **预算申请口径**：建议首轮小规模授权 **≤ 36 次调用 / 供应商侧硬上限 ≤ \$10.00 USD**（费用本地保持 `unknown`，以供应商账单为准），待技术顾问与维护者审批后再行启动。

---

## 6. 已知限制与未完成事项

1. **版本历史持久化边界**：`QualityRun` 完整多版本修订链保存在服务端内存（TTL 30 分钟）；前端已将最新作品 HTML/Spec 写入本地快照并支持通过“发送到画布”持久化至 SQLite 项目（服务重启或 `QualityRun` 过期后可恢复最新作品，不伪称内存修订链为永久数据库版本库）。
2. **局部自然语言子树替换 UI**：后端 `replace_object_subtree` 与严格消毒器已就绪并经单测验证；前端默认对无法直调的对象提供明确的“改用整页对话微调（需用户确认）”入口，避免在未授权前隐式触发额外模型调用。
3. **本机环境差异**：Windows 本地未安装 gcc/cgo（`go test -race` 由 GitHub Actions Linux `backend` 作业执行）且未启动 Docker Desktop（Linux Docker 构建与 FFmpeg/中文容器冒烟由 GitHub Actions `browser-e2e` 作业实测覆盖）。
4. **真实付费质量收益尚未验证**：全部 Q6 实验开关保持默认关闭（`Static Compatibility`），等待独立技术审查与付费评测授权。
