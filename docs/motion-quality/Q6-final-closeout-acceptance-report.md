# Canvloom Motion Agent 2.5 · Q6 最终工程结项与验收报告

- **研发主题**：MotionSpec 2.0 · 智能叙事导演与对象级制作控制
- **开发分支**：`antigravity/motion-q6-narrative-object-control`
- **Draft PR**：#49（简体中文，待维护者最终授权合并）
- **产品版本**：`0.5.0`（未修改）
- **基线与冻结证据保护**：`motion-m8-quality-baseline`（`95592a3403943779755f6af807ec2935e3f146df`）、M8 八个默认示例、Q0～Q6 历史冻结样本与原始评分均零修改；Q3～Q6 实验开关默认保持关闭。

---

## 一、Q6 最终验收状态总表（实事求是口径）

| 评估维度 | 实测结论 / 当前状态 | 证据来源与说明 |
|---|---|---|
| **单样本 `B02-01` 原稿艺术质量（七维）** | **`5.000 / 5`** | 冻结样本 `data/motion-quality/q6-round2-b02-smoke-verify/`（HTML SHA-256 `7b2c348532773171b7928e7c7bf7855cf8e5ad297783b00b3994ffc11247806d`） |
| **局部编辑器修复前人工评分（三项）** | **`2.000 / 5`** | 编辑有效性 `3`、非目标保护 `2`、可用性与可控性 `1`（历史评分完整保留） |
| **局部编辑器修复后人工复评（三项）** | **`5.000 / 5`** | 编辑有效性 `5`、非目标保护 `5`、可用性与可控性 `5`（归档 `data/motion-quality/q6-round2-b02-patch-safety-recheck/human-recheck-scores.csv`，SHA-256 `9f680921...`） |
| **MotionSpec 2.0 原生对象绑定** | **`13 / 13`（100% 唯一匹配）** | `gemini-4-neon` / `gemini.generate` 严格模式实测生成 4 场景 13 对象，零人工补写 |
| **推理预算与协议修复后冒烟验证** | **PASS** | `gemini.generate` 支持 `thinkingLevel=MEDIUM`、`thoughtsTokenCount` 核算、防重复计费、Planning 12288 / Implementing 24576 与 Strict V2 前置门禁 |
| **全量跨任务质量提升** | **尚未充分验证** | 仅完成第一轮 B02/F01 探索性对照与单样本 B02-01 冒烟，不宣称普遍跨任务提升 |
| **时间轴确定性编辑（`set_timing`）** | **未完成真实样本验证** | 离线可控夹具已通过；真实生成样本 `B02-01` 未绑定 `CV_TIMINGS`，生产接口按设计诚实返回 `HTTP 422` |
| **QualityLoop 2.0 真实质量收益** | **尚未充分验证** | 离线 Mock + Chromium 生产链路与多时间点验证门禁已打通，尚无真实付费对照组评估质量/成本收益 |

---

## 二、本轮最终生产链路收尾修复

### 1. 打通 `MotionStudio.tsx` 真实多时间点探针与冲突展示
- [MotionStudio.tsx](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/MotionStudio.tsx)：
  - 将 `onApplyPatchOps` 与 `onVerifyPatch` 从单点 `beforeProbe` / `afterProbe` 升级为根据目标对象真实 `lifecycle`（缺省时回退场景时间窗）自动选取 **至少 3 个互不重复的时间锚点**，修改前后在完全相同的锚点集合上采集并提交 `beforeProbes` / `afterProbes`。
  - 修改前探针缺失或数量不足 3 个时直接拒绝验证，防止虚假标记验证通过。
  - 使用 `performance.now()` 实测浏览器点击验证的端到端耗时，不再使用估算值。
  - 导出 MP4 之前即可在预览沙盒内完成零模型调用阻拦与回退。
- [client.ts](file:///f:/Canvloom/Canvloom/frontend/src/api/client.ts) 与 [Q6DirectorPanel.tsx](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/Q6DirectorPanel.tsx)：
  - 透传并真实展示 `technicalExecutionPassed`、`visualSafetyPassed`、`visualEffectObserved`、`visualEffectNote`、`distinctTimestampsVerified`、实测耗时（ms）与结构化 `conflictDetails`（冲突类型、目标对象、冲突对象 ID、发生时间点）。
  - 未提交前后渲染帧时，UI 明确提示 `not_evaluated`（仅 DOM/几何探针，不等同像素级视觉效果确认）。

### 2. 补充重叠严重恶化保护与状态严谨性
- [motion_patch.go](file:///f:/Canvloom/Canvloom/internal/api/motion_patch.go)：
  - 新增 `evaluatePatchCollisionChange(beforeOv, afterOv)`，同时覆盖：
    - **新增有害碰撞**（`new_harmful_collision`：`beforeOv <= 2%` 且 `afterOv >= 5%`）；
    - **原有轻微重叠严重恶化**（`worsened_collision`：`2% < beforeOv <= 20%` 且 `afterOv >= 25%` 且增量 `>= 15%`）；
    - 同时容忍原有合法图层叠加（如 `50% -> 52%`）及轻微变化。
  - 严格规范无前后帧证据时 `visualEffectObserved` 恒保持 `"not_evaluated"`。
  - 用户主动 `accept_unverified` 保持显式未验证标记，且后端严格禁止 `quality_loop_local` / `quality_loop_full` 自动修复绕过运行时验证门禁。

---

## 三、最终零付费回归验证证据

1. **Go 全量单测与新增用例**（`go vet ./...` & `go test ./...`：**PASS**）
   - [motion_q6_test.go](file:///f:/Canvloom/Canvloom/internal/api/motion_q6_test.go) `TestQ6LocalPatchVisualSafetyOverflowCollisionAndVisualEffect` 覆盖 8 类场景：长文案溢出回退、已注册对象碰撞回退、装饰层弱感知标记、原有合法叠加不误判、未注册同级地标（`#s01-kicker`）碰撞回退、**原有轻微重叠严重恶化（`worsened_collision`）回退**、**仅在某单一生命周期时刻（`t=1.6s`）发生碰撞拦截回退**、无前后帧时严格保持 `not_evaluated`。
2. **真实 Motion Studio Playwright UI E2E**（[test_q6_m4_m6_e2e.py](file:///f:/Canvloom/Canvloom/scripts/test_q6_m4_m6_e2e.py)：**PASS**）
   - 浏览器点击「应用局部修改」→「运行沙盒验证并确认」抓包实测：
     - 请求体：`beforeProbesCount = 3`、`afterProbesCount = 3`，修改前后共享锚点 `[1.53s, 3.24s, 4.94s]`，`runSessionId` 绑定有效；
     - 响应体：`verified = true`、`technicalExecutionPassed = true`、`visualSafetyPassed = true`、`visualEffectObserved = "not_evaluated"`；
     - UI 实测端到端验证耗时：**`234 ms`**（真实浏览器 `time.perf_counter()` 测量，非估算）；
     - 放弃并回退、撤销均恢复预期文本与版本指针。
3. **冻结 `B02-01` 七类零付费真实回归**（生产 Go API + Chromium + FFmpeg：**7/7 PASS**）
   - Case A 长文案溢出拦截回退；Case B 撞击 `#s01-kicker (01 / 观察)` 拦截回退；Case C 合法短文案+颜色通过并导出 8s/24fps MP4；Case D 纸纹装饰层如实标记 `weak_or_imperceptible`；Case E 内容隐藏通过并导出 MP4；Case F `set_timing` 保持 422 拒绝；Case G 回退后 HTML SHA-256 与冻结原稿 `7b2c3485...` 100% 一致。
4. **前端构建与基线检查**
   - `frontend`: `pnpm typecheck` & `pnpm build`：**PASS**
   - `python scripts/test_motion_q0.py`：**PASS**
   - `python scripts/check_version_consistency.py`：**PASS**（`VERSION=0.5.0`）
   - `python scripts/test_q6_integrity_and_patch_matrix.py`：**PASS**

---

## 四、后续专业编辑器建设清单（纳入 Q7+/后续阶段，本轮不提前实施）

基于维护者在 `B02-01` 人工复评中提出的真实体验诉求，以下三项能力正式纳入后续专业编辑器规划清单：

1. **可控智能避让建议**：当检测到局部修改会与同级元素发生碰撞时，提供带预览的显式确认建议（如「同步上移上方标签 24px 避让」），由用户确认后原子应用，避免静默破坏版式。
2. **受控字号自适应建议**：当替换文案略微超出容器时，在安全缩放下限（如不低于原字号 85%）内提供一键确认字号适配，超出安全下限时仍诚实拦截。
3. **未绑定元素画布点选纳管编辑**：支持用户在画布中点击模型未标注 `data-cv-obj` 的辅助标签（如 `#s01-kicker`、`#s01-subnote`），在安全校验后动态纳管进入局部编辑，同时持续提升规划阶段次级文案的对象标注覆盖率。
