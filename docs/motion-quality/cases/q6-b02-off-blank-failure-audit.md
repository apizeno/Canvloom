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

## 6. 独立 Runtime 修复验证完整成片归档（零模型调用）

在不修改第一轮冻结 `B02-OFF/index.html`、原始 `video.mp4` 及 `1.000/5` 人工评分的前提下，使用最新正式 Runtime 与修复后的 `canvloom-primitives.js` 重新渲染了完整 8 秒 / 24fps / 960×540 H.264 MP4，并独立归档为 Runtime 修复验证产物（**不冒充新的模型生成样本**）：

- **独立归档目录（本地 gitignored）**：`data/motion-quality/q6-b02-off-runtime-fix-verification/`
  - 修复前后完整视频与四场景/转场对比页：`data/motion-quality/q6-b02-off-runtime-fix-verification/compare.html`
  - 修复前冻结 MP4 副本：`video-before-frozen-copy.mp4`（SHA-256：`8853b564ebc95c8db9179f40dfe8e0c386949dc656f328836c448d692dee4b8e`）
  - 修复后完整 8s / 24fps MP4：`video-after-runtime-fix.mp4`（`h264`, `960x540`, `24fps`, `192 frames`, `8.000s`，SHA-256：`d797aa79b7ae59a29ff17c3e54515a7d808949a188a8c350a9b89e98407e58fe`）
  - 四个场景与关键转场对照帧：`keyframes-before/` vs `keyframes-after/`（`t = 1.00s, 2.25s, 3.20s, 4.30s, 5.20s, 6.30s, 7.00s, 7.80s`）
- **不可变 SHA-256 核验**：
  - 原始冻结 `B02-OFF/index.html`（未修改，原始字节 35,955 bytes，含 Windows CRLF）：`fc682811429666664a193caa230537acdabf56c546d9ce52c8f58296acb73c47`
  - 原始冻结 `B02-OFF/index.html`（LF 规范化 SHA-256，与前序报告及 Go `response.json` 一致）：`cf4e132996eb614bea223a0640e7c90f2fda190b41edfafa0f2edb96a12293fb`（前后报告差异完全源于 Windows `write_text` CRLF 与 LF 规范化读取口径不同，原始文件零改动）
  - 旧版 `canvloom-primitives.js` (`b4ae329`)：`be356de28e6d91fce3c5d53eb6bf943a9f5ab3b857462c8a3ff10b802f98d022`
  - 新版 `canvloom-primitives.js`（已修复 `autoAlpha`）：`1fbed627b256850554978d034f17a8a1e5fde3fac6423f6e92ca9c87c04708d9`
  - 正式 `canvloom-runtime.js`：`1ebc6860cacd85c2858faf6f94473e8bb29116806b6182af4fce0264503b871f`
