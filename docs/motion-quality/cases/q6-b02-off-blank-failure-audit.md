# Canvloom Q6 · B02-OFF 真实成片失败案例根因审计报告

> [!IMPORTANT]
> 本审计严格保护第一轮冻结证据：`B02-OFF` 的原始 HTML（`cf4e132996eb614bea223a0640e7c90f2fda190b41edfafa0f2edb96a12293fb`）、MotionSpec（`676752bda1a7479ce35e8b6ca488ee0bb0fba56ec7c471185320960200bea15d`）、24fps MP4（`8853b564ebc95c8db9179f40dfe8e0c386949dc656f328836c448d692dee4b8e`）及人工盲评分数（`1.000/5`）**零修改**。

---

## 1. 失败现象复现

使用正式生产 Runtime（`gsap.min.js` + `canvloom-runtime.js` + `canvloom-primitives.js`）、Chromium 沙盒（`sandbox="allow-scripts"`）及确定性 `window.__canvloomMotion.seek(t)` 逐段复现冻结 `B02-OFF/index.html`：

| 采样时刻 | `#s01` 状态 | `#s02` 状态 | `#s03` 状态 | `#s04` 状态 | 实际画面表现 |
| ---: | --- | --- | --- | --- | --- |
| `t=0.4s` | `visible / op=1.00` | `hidden / op=1.00` | `hidden / op=1.00` | `hidden / op=1.00` | 正常显示场景 1（「见微」） |
| `t=1.8s` | `visible / op=1.00` | `hidden / op=1.00` | `hidden / op=1.00` | `hidden / op=1.00` | 正常显示场景 1（「见微 知著」） |
| `t=3.2s` | `hidden / op=0.00` | **`hidden` / `op=1.00`** | `hidden / op=1.00` | `hidden / op=1.00` | **米白色纯空白背景** |
| `t=4.8s` | `hidden / op=0.00` | `hidden / op=0.00` | **`hidden` / `op=1.00`** | `hidden / op=1.00` | **米白色纯空白背景** |
| `t=6.2s` | `hidden / op=0.00` | `hidden / op=0.00` | `hidden / op=0.22` | **`hidden` / `op=1.00`** | **米白色纯空白背景** |
| `t=7.6s` | `hidden / op=0.00` | `hidden / op=0.00` | `hidden / op=0.00` | **`hidden` / `op=1.00`** | **米白色纯空白背景** |

- **问题时间区间**：`2.27s ～ 8.00s`（连续约 `5.73s` / 占全片 `71.6%` 为空白背景，仅 `3/6` 关键帧存在内容差异）。

---

## 2. 精确源码位置与根因归类

### 2.1 涉及源码位置
1. **`B02-OFF/index.html`（模型生成代码）**：
   - 第 `89–91` 行：CSS 对非首屏场景设置了 `#s02, #s03, #s04 { opacity: 0; visibility: hidden; }`；
   - 第 `780` 行：`gsap.set(['#s02', '#s03', '#s04'], { autoAlpha: 0 });`（GSAP `autoAlpha: 0` 会同时写入 `opacity: 0` 与 `visibility: hidden`）；
   - 第 `835, 876, 910` 行：依次调用 Canvloom 内置转场原语 `P.wipeTransition(tl, '#s01', '#s02', 1.84, ...)`、`P.wipeTransition(tl, '#s02', '#s03', 4.04, ...)`、`P.wipeTransition(tl, '#s03', '#s04', 6.04, ...)`；
   - 第 `840` 行：`tl.set('#s01', { autoAlpha: 0 }, 2.27)` 将 `#s01` 隐藏。
2. **`frontend/public/motion/canvloom-primitives.js`（Canvloom 生产 Runtime 原语）**：
   - 第 `576–578` 行（`wipeTransition`）：
     ```javascript
     if (inEls.length > 0) {
       sub.fromTo(inEls, { clipPath: inFrom, opacity: 1 }, { clipPath: 'inset(0% 0% 0% 0%)', opacity: 1, duration: dur, ease: ease }, 0);
     }
     ```
   - `wipeTransition` 仅对 `inEls` 设置了 `opacity: 1`，**未设置 `autoAlpha: 1`（即未将 `visibility: hidden` 恢复为 `visibility: visible`）**。

### 2.2 故障归类（准确区分三类责任）
| 维度 | 判定结论 | 说明 |
| --- | --- | --- |
| **Runtime 原语缺陷** | **主要技术触发点（Confirmed）** | `canvloom-primitives.js:577` 的 `wipeTransition` 未兼容 GSAP 最常见的 `autoAlpha: 0` / `visibility: hidden` 场景隐藏写法，仅改 `opacity: 1` 导致切入场景永久不可见。 |
| **模型实现假设** | **交互耦合因素** | 模型使用了标准 GSAP `autoAlpha: 0` 初始化后续场景，但未在 `P.wipeTransition` 前手动追加 `tl.set('#s02', { autoAlpha: 1 })`。 |
| **渲染工具** | **无故障** | 24fps 单向渲染工具忠实还原了浏览器实际绘制结果（该失败属于真实成片完整性失败 `PIECE_INTEGRITY_FAILED`，不应归类为 `INVALID_RENDER`）。 |

---

## 3. 零模型调用根因验证对照

在不修改冻结 `B02-OFF/index.html` 的前提下，通过独立验证脚本仅将 `wipeTransition` 中 `inEls` 的 `opacity: 1` 替换为 `autoAlpha: 1`（并加 `immediateRender: false` 防止提前显形）：
- **修复前**：`t=3.2s..7.6s` `#s02/#s03/#s04` 均为 `hidden/1.00`，`3/6` 关键帧有差异（后 5.73 秒纯空白）；
- **修复后**：`#s01` → `#s02` → `#s03` → `#s04` 全部按时间轴正常显形并完成动画，**`6/6` 关键帧内容完整且彼此不同**。

---

## 4. 工程修复与永久回归保护
1. 修复 `frontend/public/motion/canvloom-primitives.js` 中 `wipeTransition`（与 `shapeMaskTransition`），使 `inEls` 使用 `autoAlpha: 1`（`immediateRender: false`）兼容 `visibility: hidden` 场景；
2. 将该「正常开场 + 转场后 `visibility: hidden` 长时间空白」模式纳入 Go 单元测试与 Chromium 负面回归套件（`scripts/test_q6_integrity_and_patch_matrix.py`），确保即使模型在不使用原语时手写类似缺陷，也能被确定性成片完整性检测立即拦截为 `PIECE_INTEGRITY_FAILED`。
