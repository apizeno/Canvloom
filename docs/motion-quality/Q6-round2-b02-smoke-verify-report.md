# Canvloom Q6 · 单样本 `B02-01` 真实冒烟验证报告（`PASS` · 零截断 · 13/13 原生对象绑定）

> **独立归档声明**：本报告对应推理预算与协议适配修复后的独立单样本冒烟验证，原始归档位于本地 gitignored 目录 `data/motion-quality/q6-round2-b02-smoke-verify/`；**第二轮 `FAIL / BLOCKED` 历史记录零修改**，未擅自重测 `B01`。

---

## 1. 前置最小修复与五项 CI 基线

- **固定评测代码基线**：`444eead546f4249510c9cab1cedf5cecc1f7cefa`（Draft PR #49）
- **前置五项 CI（Run `#50242033531`）**：5/5 全部通过
  - `backend`：https://github.com/apizeno/Canvloom/actions/runs/50242033531/job/154956672462
  - `frontend`：https://github.com/apizeno/Canvloom/actions/runs/50242033531/job/154956672468
  - `browser-e2e`：https://github.com/apizeno/Canvloom/actions/runs/50242033531/job/154956672494
  - `motion-q0`：https://github.com/apizeno/Canvloom/actions/runs/50242033531/job/154956672476
  - `engineering-docs`：https://github.com/apizeno/Canvloom/actions/runs/50242033531/job/154956672102

---

## 2. 单样本 `B02-01` 固定配置与实测结果

| 项目 | 固定配置 / 实测值 |
|---|---|
| 样本 / 提示词 | `B02-01`（原始冻结提示词：`用极简纸墨风格做一段高质感知识科普开场，强调节奏感与大字排印`） |
| 模型 / 协议 | `gemini-4-neon` / `gemini.generate`（返回模型身份 100% 一致） |
| 模式 / 规格 | `standard` / `16:9` / `8s` / `zh` |
| 开关 | `NarrativeDirector=ON`、`MotionSpecV2=ON`、`StrictMotionSpecV2=true`、`LocalPatchEdit=ON`；`Q3～Q5/QL/QL2=OFF` |
| 实际预算与思考参数 | Planning `12288` + `thinkingLevel=MEDIUM`；Implementing `24576` + `thinkingLevel=MEDIUM` |
| HTTP 状态 / 总耗时 | **`200`** / `242,918 ms` |
| 实际调用次数 | **3 / 3 次**（在 3 次硬上限内完成，随后立即停止所有付费调用） |
| 逐阶段 Token 与 `finishReason` | 1) Planning Attempt 1: `in=2995, vis=6061, think=2303, billOut=8364, total=11359`, `finishReason=STOP`（因 `userConstraints` 字符串类型解析失败触发重试）<br/>2) Planning Attempt 2: `in=3242, vis=4921, think=910, billOut=5831, total=9073`, `finishReason=STOP`（通过原始原生 V2 校验，`planning_repaired`）<br/>3) Implementing Attempt 1: `in=11151, vis=13377, think=5202, billOut=18579, total=29730`, `finishReason=STOP` |
| 累计 Token 对账 | 输入 `17,388` + 可见输出 `24,359` + 原生思考 `8,415` = 计费输出 `32,774`；总计 `50,162`（`17388 + 32774 = 50162`，**0 差额精确对账**）；费用 `unknown`（本地未配置供应商单价） |

---

## 3. 原生 MotionSpec 2.0 对象绑定与生产完整性结果

- **模型原生对象绑定**（零人工补写）：
  - `schemaVersion`: `"2.0"`
  - `declaredObjects`: **`13`**，`uniqueMatchedObjects`: **`13`**，`editableObjectCount`: **`13`**
  - `sceneBindingsFound`: `["s01", "s02", "s03", "s04"]`（4/4 场景全覆盖）
  - `effectiveBindingCoverage`: **`1.0`（100%）**
  - 能力分级诚实准确：HTML 标题槽位通过 `verified_owned_leaf_text_slot`，而未绑定 `CV_TIMINGS` 的对象诚实标记 `timing: verified=false (timing_not_deterministically_editable)`。
- **生产渲染与完整性检测**：
  - 完整 MP4：`data/motion-quality/q6-round2-b02-smoke-verify/video-original.mp4`（`h264`, `960x540`, `24/1 fps`, `192 frames`, `8.000s`, `539,147 bytes`, SHA-256 `67e2a51fcb6cb40e68f36d2f61edb711d3f8c528cd4b04498f2d326d279d8f94`）
  - 生产 `/api/v1/motion/integrity-check`：**`PASSED`**（`runtimeLoaded=true`, `gsapLoaded=true`, `jsErrors=[]`, `distinctVisualFrames=6/6`, `maxConsecutiveBlankSec=0`）
  - 原始 HTML SHA-256：`7b2c348532773171b7928e7c7bf7855cf8e5ad297783b00b3994ffc11247806d`；Spec SHA-256：`1f444d0be288aba30f045a50ad508e0d6d57cfa91173641a13bed7967e6356e6`。

---

## 4. 零付费局部编辑与版本回退验收（0 模型调用）

在真实模型生成的 `B02-01` 上经真实 Go API（`/runs/audit` → `/patch` → 多时间点 Chromium 探针 `[1.0s, 4.0s, 7.0s]` → `/patch/verify` → `/rollback`）实测：

| 操作 | 目标对象 | HTTP / 验证状态 | 导出 24fps MP4 与 SHA-256 |
|---|---|---|---|
| `1_set_text`（文案改为 `洞见本质 · 纸墨新篇`） | `obj-s01-headline` | `200` / **`runtime_verified`**（`jsErrors=[]`，非目标保护通过） | `video-patch-text.mp4` (`a34ecd86...`, `549,958 B`) |
| `2_set_transform_and_style`（`dx:+40, dy:-30, scale:1.12, color:#B91C1C`） | `obj-s01-headline` | `200` / **`runtime_verified`**（`jsErrors=[]`，非目标保护通过） | `video-patch-transform-style.mp4` (`2fec78f2...`, `559,293 B`) |
| `3_set_visibility`（`visible: false`） | `obj-s01-paper-bg` | `200` / **`runtime_verified`**（`jsErrors=[]`，非目标保护通过） | `video-patch-visibility.mp4` (`afe59570...`, `380,155 B`) |
| `4_set_timing`（不支持能力诚实检查） | `obj-s01-headline` | **`422` 诚实拒绝**（`timing is not deterministically bound to CV_TIMINGS`） | `N/A`（未伪造通过） |
| `5_rollback`（回退至 `rev-000`） | 全作品 | **`200`**，恢复后 HTML SHA-256 与原稿 **100% 一致** | `video-original.mp4` |

- **本地人工审核页**：`data/motion-quality/q6-round2-b02-smoke-verify/review.html`（并排展示原稿与三组局部编辑后完整 8s / 24fps 视频、13 对象绑定摘要及回退核验结果）。
- **暴露的小问题（供后续参考，本轮不改码）**：Planning Attempt 1 中模型将 `narrative.userConstraints` 输出为字符串数组而非 `UserExplicitConstraint` 对象数组，触发 1 次自动修复重试（Attempt 2 一次通过）。

---

## 5. 维护者正式人工审核评分与暴露问题（原样归档）

- **归档文件**：`data/motion-quality/q6-round2-b02-smoke-verify/human-review-scores.csv`（SHA-256：`7663d4186f37df7c9f442aff6de6979d0acf482112929868bd307b0ea8abc79a`，提交时间 `2026-12-18T07:32:23.108Z`）

### 5.1 原始作品七维人工质量评分（独立口径）
- **七维均分**：**`5.000 / 5`**（`visualBeauty=5`, `creativity=5`, `motion=5`, `visualDetail=5`, `rhythm=5`, `intent=5`, `consistency=5`）
- **原始人工评语（原样保留）**：
  > 「这个视频生成出来的感觉就很好了，设计排版内容都很丰富，就是还有一些细节需要完善，比如五秒中的法则的那个红色圆圈和黑色圆圈的动画没有对齐，6秒文字和黑色横线浮出的时候，文字与横线交错了。这两处细节处理的不够到位。」

### 5.2 局部编辑专项独立评分（暴露出明确工程缺陷）
- **局部编辑均分**：**`2.000 / 5`**（`editEffectiveness=3`, `nonTargetProtection=2`, `usabilityAndControl=1`）
- **原始人工评语（原样保留）**：
  > 「这个局部编辑很有问题，比如第一个，将文案该为"洞见本质 · 纸墨新篇",可是视频中只剩下“洞见本质 · 纸”了，并且文字和图案还重叠在一起了，第二个组，那个“洞见本质 · 纸”还和她上面的那个01 / 洞察还叠在起来一起，第三组没看出来和前面的有什么区别」

### 5.3 人工审核直接暴露的 3 个真实工程差距
1. **`set_text` 缺少文本溢出 / 裁切与字长自适应护栏**：替换为更长文案后被容器裁切（仅显示 `洞见本质 · 纸`）且与邻近图形重叠，但当前验证器未将文本截断（`scrollWidth > clientWidth` / 裁剪框溢出）和目标与邻近对象新增碰撞判为阻断失败。
2. **`set_transform` 缺少新增目标-非目标碰撞拦截**：`dy:-30, scale:1.12` 使标题与上方 `01 / 洞察` 标签直接重叠，而当前 `VerifyMotionPatchRun` 仅校验非目标对象自身位移/显隐，未校验「目标对象移动后是否撞上未移动的非目标对象」。
3. **`set_visibility` 对微弱装饰背景层无视觉差异提示**：`obj-s01-paper-bg` 仅为微弱 SVG 纸纹滤镜叠加（真实底色在 `body` CSS 上），隐藏后成片肉眼几乎无差异；同时说明模型声明的 13 个对象中部分属于弱感知装饰层，后续需结合视觉差异检查与更明确的对象角色筛选。

结论：本轮真实冒烟成功验证了 **MotionSpec 2.0 + Narrative Director + 思考预算适配** 能够稳定零截断产出高质量成片（`5.000 / 5`）与 100% 原生对象绑定，同时也通过真实人工审片诚实暴露了 **Local Patch 文本裁切、碰撞检测与弱装饰层可编辑性** 尚未达到高可用标准（`2.000 / 5`）。保持 `LocalPatchEdit` 实验开关默认关闭，等待独立技术顾问与维护者复审决策。
