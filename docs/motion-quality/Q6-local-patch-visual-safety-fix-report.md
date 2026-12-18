# Canvloom Motion Agent 2.5 · Q6 Local Patch 视觉安全与布局保护专项修复报告

- **分支**：`antigravity/motion-q6-narrative-object-control`
- **Draft PR**：#49（简体中文，保持未合并）
- **基线提交**：`1da5883c50cf92b5f0d1ceb53381176b5f030aaf`
- **产品版本**：`0.5.0`（未修改）
- **付费模型调用次数**：**0 次**（全程零付费，未重新生成 B01 或 B02，未修改历史冻结原稿与人工评分）

---

## 一、背景与保留历史记录声明

在 `B02-01` 单样本真实冒烟验收（归档目录：`data/motion-quality/q6-round2-b02-smoke-verify/`）中，维护者实测人工评分如下（本轮完整保留，不做任何覆写）：

- **原始生成作品艺术质量（七维）**：**`5.000 / 5`**
- **原始局部编辑能力（三项独立指标）**：**`2.000 / 5`**（编辑有效性 `3`、非目标对象保护 `2`、可用性与可控性 `1`）

历史验收中暴露出的三类具体视觉退化问题：

1. **P0 文本溢出与裁切**：对 `obj-s01-headline` 执行 `set_text("洞见本质 · 纸墨新篇")` 后，因 `.editorial-left` 宽度固定为 `46%`、`.headline` 设置 `white-space: nowrap`，且 `P.maskReveal` 在对象节点上保留了 `clip-path: inset(0% 0% 0% 0%)`，导致文字在 `442px` 边界处被硬裁切为 `"洞见本质 · 纸"`，同时原有探针未覆盖 `clip-path` 与溢出增量校验，误判通过。
2. **P0 新增碰撞与未注册同级元素保护不足**：对 `obj-s01-headline` 执行 `set_transform(dx:+40, dy:-30, scale:1.12) + set_style(#B91C1C)` 后，标题向上压住了位于上方的未注册同级标签 `#s01-kicker`（`"01 / 观察"`），重合率从 `0%` 升至 `97%`。由于 `#s01-kicker` 未声明 `data-cv-obj`，原有非目标保护仅检查注册对象自身属性是否变化，未能拦截新增有害遮挡。
3. **P1 弱感知装饰图层与视觉效果可观测性混淆**：对 `obj-s01-paper-bg`（全画幅 SVG `feTurbulence` 纸纹叠层）执行 `set_visibility(false)` 后，虽然 DOM 属性确实生效，但底层舞台背景仍由 CSS 保持，整帧像素平均差异仅 `meanDiff = 1.37`（0–255 尺度，约 `0.5%`），肉眼几乎不可感知，原接口却直接等同于视觉修改成功。

---

## 二、核心源码修复清单

| 模块与文件 | 修复内容 |
|---|---|
| [canvloom-runtime.js](file:///f:/Canvloom/Canvloom/frontend/public/motion/canvloom-runtime.js) | 1. 新增 `measureTextAndAncestorClip(el, rect, isSvg, vw, vh)`，真实测量 `scrollWidth/clientWidth/scrollHeight/clientHeight`、`Range` 字形包围盒、SVG `<text>` 宿主边界、`overflow: hidden/clip` 与 **`clip-path`（含 `P.maskReveal` 残留）** 裁切，以及装饰/噪点滤镜图层标记 `isDecorativeLayer`。<br>2. 在 `inspectBoundObjects()` 中补充采集同场景内可见的**未注册同级文本地标** `unregisteredLandmarks`（如 `#s01-kicker`、`#s01-subnote`，上限 24 条），不污染原有 `objects` 绑定统计口径。 |
| [runtime_probe.go](file:///f:/Canvloom/Canvloom/internal/motion/critic/runtime_probe.go) | 扩展 `RuntimeProbeObject`（布局溢出与装饰层字段）与 `RuntimeProbeLandmark` / `RuntimeProbeSnapshot.UnregisteredLandmarks`。 |
| [runtimeProbe.ts](file:///f:/Canvloom/Canvloom/frontend/src/features/motion/runtimeProbe.ts) | 同步扩展前端宿主侧白名单校验与透传，确保 Motion Studio 点击验证时完整提交溢出、裁切及未注册同级地标数据。 |
| [integrity_check.go](file:///f:/Canvloom/Canvloom/internal/motion/critic/integrity_check.go) | 导出 `CompareFrameVisualDiff(beforeFrame, afterFrame)`，基于 16×9 网格真实解码对比修改前后渲染帧的 `meanDiff` 与 `maxCellDiff`。 |
| [motion_patch.go](file:///f:/Canvloom/Canvloom/internal/api/motion_patch.go) | 1. **P0 文本溢出/裁切拦截**：分别比对水平/垂直溢出增量与 `textOverflowClipped`、`ancestorClipped`、`clipped` 状态，命中后强制拒绝提交、自动回退父版本，并输出结构化 `conflictDetails`（含 `kind`、`objectId`、`timeSec`、`detail`）。<br>2. **P0 新增有害碰撞拦截**：对比修改前后目标对象与同场景非装饰对象及 `unregisteredLandmarks` 的重叠率变化；仅拦截**新增有害碰撞**（`beforeOv <= 0.02` 且 `afterOv > 0.04`），严格放行原有合法叠加、父子嵌套、转场及装饰背景层。<br>3. **P1 三态正交结果**：明确分离 `technicalExecutionPassed`、`visualSafetyPassed`、`visualEffectObserved`（`effective` / `weak_or_imperceptible` / `not_evaluated`）与 `visualEffectNote`，诚实标记弱感知装饰层，不将其擅自映射为整个画布背景。 |
| [motion_q6_test.go](file:///f:/Canvloom/Canvloom/internal/api/motion_q6_test.go) | 新增 `TestQ6LocalPatchVisualSafetyOverflowCollisionAndVisualEffect`，覆盖文本溢出回退、已注册对象碰撞回退、未注册同级地标碰撞回退、弱感知装饰层标记以及原有合法叠加不误判 5 类场景。 |

---

## 三、冻结 `B02-01` 原稿零付费真实回归证据（生产 Go API + 真实 Chromium + FFmpeg）

- **独立复评归档目录**：`data/motion-quality/q6-round2-b02-patch-safety-recheck/`
- **冻结原稿 HTML SHA-256**：`7b2c348532773171b7928e7c7bf7855cf8e5ad297783b00b3994ffc11247806d`（与第一轮冻结原稿逐字节一致）
- **采样时间点**：目标对象 `obj-s01-headline` / `obj-s01-paper-bg` 可见生命周期内 3 个时间锚点 `t = 0.8s, 1.2s, 1.6s`

| 编号 | 测试场景 | 目标对象与操作 | 技术执行 | 视觉安全 | 视觉效果 | 实际结果与证据 |
|---|---|---|---|---|---|---|
| **Case A** | 原始长文案溢出复现与拦截 | `obj-s01-headline` `set_text("洞见本质 · 纸墨新篇")` | `true` | **`false`** | `not_evaluated` | **拦截并自动回退至 `rev-000`**；3 个时间点均报 `text_overflow_clip`（`scroll=674x89 > client=442x77`），保留关键帧 `kf-rejected-long-text.jpg` |
| **Case B** | 原始位移缩放碰撞复现与拦截 | `obj-s01-headline` `set_transform(dx:+40, dy:-30, scale:1.12) + set_style(#B91C1C)` | `true` | **`false`** | `not_evaluated` | **拦截并自动回退至 `rev-000`**；3 个时间点均报 `new_harmful_collision`，冲突对象 `#s01-kicker (01 / 观察)`（重合 `0% -> 97%`），保留关键帧 `kf-rejected-collision.jpg` |
| **Case C** | 合法短文案 + 安全样式正向验证 | `obj-s01-headline` `set_text("透过表象") + set_style(#B91C1C) + set_transform(dx:+8, dy:+2)` | `true` | **`true`** | **`effective`** | **验证通过**（`maxCellDiff=215.06, meanDiff=3.77`）；导出完整 8s/24fps MP4：`video-safe-text-style.mp4`（`556,311 bytes`，SHA-256 `bda67b1174fb0d0fbccfa7b1d11caab03d3279216760dc9ce56b91a9d5c9464c`） |
| **Case D** | 装饰图层显隐诚实标记 | `obj-s01-paper-bg` `set_visibility(false)` | `true` | **`true`** | **`weak_or_imperceptible`** | **如实标记弱感知**（`maxCellDiff=8.08, meanDiff=1.37, decorativeLayer=true`），明确提示底层舞台背景未改变，未擅自映射为全局背景 |
| **Case E** | 明显内容对象显隐正向验证 | `obj-s01-headline` `set_visibility(false)` | `true` | **`true`** | **`effective`** | **验证通过**（`maxCellDiff=221.63, meanDiff=6.29`）；导出完整 8s/24fps MP4：`video-safe-hide-headline.mp4`（`515,896 bytes`，SHA-256 `e2371eb07801456a22f8bb1e05f86cf26bdbb768c5ec1003c8e4573800a25e5a`） |
| **Case F** | 不支持时间轴确定性修改 | `obj-s01-headline` `set_timing` | — | — | — | **保持 `HTTP 422` 诚实拒绝**：`op[0]: object "obj-s01-headline" timing is not deterministically bound to CV_TIMINGS` |
| **Case G** | 无损版本回退校验 | `/rollback` 回到 `rev-000` | `true` | `true` | — | **回退成功**，恢复后的 HTML SHA-256 与冻结原稿 `7b2c3485...` **100% 一致** |

---

## 四、本地人工复评工作台

- **复评页面路径**：`data/motion-quality/q6-round2-b02-patch-safety-recheck/recheck-review.html`
- **汇总 JSON**：`data/motion-quality/q6-round2-b02-patch-safety-recheck/recheck-summary.json`
- **包含内容**：
  1. 冻结原稿 8s/24fps 完整视频副本（`video-original-frozen-copy.mp4`）与安全修改后完整 MP4 并排对比；
  2. 被拦截的两个危险用例（Case A 长文案溢出、Case B 位移撞上 `#s01-kicker`）的拦截原因、冲突对象、发生时间点及关键帧证据；
  3. 弱感知装饰层（Case D）与明显内容隐藏（Case E）的对照说明；
  4. 保持原有三项局部编辑评分维度（`editEffectiveness`、`nonTargetProtection`、`usabilityAndControl`）及 JSON/CSV 导出，前后口径完全一致，历史 `5.000/5` 与 `2.000/5` 记录独立保留。

---

## 五、本地全量校验与工程纪律核查

- `go vet ./...` 与 `go test ./...`：**PASS**
- `frontend`: `pnpm typecheck` 与 `pnpm build`：**PASS**
- `python scripts/test_motion_q0.py`：**PASS**（M8 基线与历史冻结证据零改动）
- `python scripts/check_version_consistency.py`：**PASS**（`VERSION=0.5.0` 一致）
- `python scripts/test_q6_integrity_and_patch_matrix.py`：**PASS**
- Q3～Q6 实验开关默认保持关闭；未新增 Q7/Q8/M9 功能；零付费模型调用。
- **已知边界说明**：
  - 当前文本保护采用「真实浏览器多时间点溢出/裁切检测 + 明确拒绝回退」策略，避免通过无限缩小字号、静默截断文案或随意挪动其他对象伪造通过；未来如需自动字号微调，须在受控下限（如不低于原字号 85%）内由用户显式确认。
  - 有限采样时间点验证仅覆盖目标生命周期内采样锚点，不宣称未经采样时刻绝对不变。
