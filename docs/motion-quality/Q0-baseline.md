# Canvloom Motion Agent 2.5 · Q0 阶段验收

## 结论

**Q0 整体状态为 PASS（基线建设与真实验收闭环完成；M8 真实成片人工质量未达可用水准，为 Q1～Q8 提供对照组）。**

> 说明：**Q0 PASS 仅代表“M8 冻结基线、工作台抽帧修复、九次独立真实生成与正式人工盲评的证据链已全部闭环”**，不代表 M8 当前成片质量达标。恰恰相反，本次盲评实证显示：9 条样本自动技术检查均为 100 分，但维护者盲看成片后的**人工可用率为 0/9（0%）**、**肉眼无技术缺陷率为 0/9（0%）**、**综合均分仅 2.78 / 5.0**（其中 B01 仅 1.67 / 5.0），普遍存在文字遮挡、黑字叠黑底、标注连线指空、文字溢出画布与内容单薄等问题。

本轮已完成工作台原样抽帧与多场景/生命周期修复（Q0-A/Q0-B）、B01～B03 九次独立真实模型生成（Q0-C）以及维护者亲自完成的匿名人工盲评（Q0-D）。M8 基线标签 `motion-m8-quality-baseline`（`95592a3403943779755f6af807ec2935e3f146df`）、八个原始示例（62/62 SHA-256 一致）、D01～D12 核查和评测脚本均完整保留未覆盖。

## 本轮新增完成事项

### 工作台抽帧故障定位

问题由三个因素共同造成。

1. `motionExporter.ts` 将本地 GSAP、Canvloom Runtime 和 Primitives 改写为父页面绝对 URL。目标 iframe 使用 `sandbox="allow-scripts"`，因此拥有 opaque origin。示例中的 `script-src 'self'` CSP 会拒绝这些父页面脚本，导致 `gsap is not defined`。
2. 可信运行时使用两次 `requestAnimationFrame` 作为抽帧等待屏障。离屏导出 iframe 在 Chromium 中可能被节流，导致屏障永远不完成。
3. 用 SVG `foreignObject` 生成截图时，opaque origin 下的图像绘制可能污染 Canvas，随后 `toDataURL()` 抛出 `Tainted canvases may not be exported`。

### 修复内容

- [motionExporter.ts](../../frontend/src/features/motion/motionExporter.ts#L65) 在父页面以 `same-origin` 读取三个仓库内固定脚本，并将脚本内联到 srcdoc。只处理三个受信任路径，其他脚本仍由文档 CSP 拦截。
- iframe 继续使用 `sandbox="allow-scripts"`，没有增加 `allow-same-origin`，没有开放父页面网络权限。
- [canvloom-runtime.js](../../frontend/public/motion/canvloom-runtime.js#L43) 为双 `requestAnimationFrame` 屏障增加 120ms 有界回退，避免离屏导出永久等待。
- 对包含根 SVG 的作品直接序列化 SVG 并嵌入本地 `<style>`，避免 `foreignObject` Canvas 污染。没有根 SVG 的 HTML 场景仍使用原有 foreignObject 路径。[captureSnapshot](../../frontend/public/motion/canvloom-runtime.js#L64)
- `motion_q0_benchmark.py` 增加当前 runtime 与基线 runtime 的差异记录。历史基线归档仍校验原始三个运行时，工作台回归明确使用当前修复版本。[runner](../../scripts/motion_q0_benchmark.py)

## 工作台真实回归结果

命令如下。

```powershell
python scripts/motion_q0_benchmark.py archive --allow-runtime-drift --out data/motion-quality/q0-workbench-regression-2
```

结果为退出码 0，八个示例全部成功。

| 示例 | 关键帧 | iframe bridge | 浏览器错误 | 被拦截请求 | MP4 |
| --- | ---: | --- | ---: | ---: | --- |
| B01 3D 产品原理拆解 | 6 | 2 次 ready | 0 | 0 | 960×540, 24fps |
| B02 墨印知识科普 | 6 | 2 次 ready | 0 | 0 | 960×540, 24fps |
| B03 极简品牌叙事 | 6 | 2 次 ready | 0 | 0 | 960×540, 24fps |
| B04 卡片动效产品秀 | 6 | 2 次 ready | 0 | 0 | 960×540, 24fps |
| B05 黑金企业宣传片 | 6 | 2 次 ready | 0 | 0 | 960×540, 24fps |
| B06 Logo 扫光片头 | 6 | 2 次 ready | 0 | 0 | 960×540, 24fps |
| B07 像素动画讲解 | 4 | 2 次 ready | 0 | 0 | 960×540, 24fps |
| B08 App 交互功能演示 | 6 | 2 次 ready | 0 | 0 | 960×540, 24fps |

- [工作台回归报告](Q0-workbench-regression.json)
- [工作台回归媒体](../../data/motion-quality/q0-workbench-regression-2/)
- [更新后的匿名看片包](../../data/motion-quality/q0-blind-review-v2/reviewer/index.html)

B01 的独立真实工作台调用也通过。`captureMotionKeyframes` 返回 6 张关键帧，耗时 865ms。`exportMotionVideo` 返回本地 MP4 资产，耗时 27.678s，规格为 960×540、24fps、8 秒。

## 模型配置状态

本地测试服务检查结果如下。

| 接口 | 实际结果 |
| --- | --- |
| `/api/v1/health` | 200，数据库正常，版本 0.5.0 |
| `/api/v1/providers` | `providers: []` |
| `/api/v1/models?modality=text` | `models: []` |
| `/api/v1/motion/capabilities` | FFmpeg 与 FFprobe 可用，支持 540p24 和 1080p30 |

需要在工作台完成以下配置后，才能执行九次真实生成。

1. 打开顶部导航的「供应商」，新增实际可访问的 OpenAI 兼容、Anthropic、Gemini 或本地服务。填写 Base URL 和 API Key，并启用文本 Chat/Responses/Messages/GenerateContent 通道。
2. 打开「模型路由」，注册一个 `text` 模态模型，并确认模型 ID 是供应商真实返回且支持长文本输出。只有供应商确实提供 `gpt-6.2-sol` 时才使用该 ID。当前仓库没有预置这个供应商或密钥。
3. 在 Motion Studio 的模型选择中选择「手动」路由和上述文本模型。真实生成会固定使用 Standard、中文、16:9、现有 B01～B03 提示词和各自 8 秒时长。
4. 需要允许九个生成任务的费用上限。每个 Standard 任务最多包含规划、实现和一次技术恢复，评测 runner 最多发起 9 个生成请求，按当前编排逻辑上游调用理论上限为 27 次。模型价格、输出 Token 和实际账单由供应商决定，仓库无法诚实推算一个美元金额。请在供应商侧设置一个可观测的美元上限，并把该上限告知我后再运行。

VLM 审片不作为本轮九次生成的前置条件。若要同时验证审片，需要另行配置支持图片输入的模型和额外预算。未配置 VLM 时，审片状态必须记录为 `not_evaluated`。

## 测试结果

| 测试 | 实际结果 |
| --- | --- |
| `go test ./...` | 退出 0 |
| `pnpm typecheck` | 退出 0 |
| `pnpm build` | 退出 0。Vite 保留现有主包超过 500 kB 的提示 |
| 工作台八示例回归 | 退出 0，8/8 成功 |
| 工作台关键帧提取 | B01 独立验证通过，6 张。VLM 审片前置采样通过，实际 VLM 请求未执行 |
| 工作台 MP4 导出 | B01 独立验证通过，960×540、24fps、8 秒 |
| iframe 安全属性 | 仍为 `sandbox="allow-scripts"`，bridge origin 为 `null` |
| 浏览器错误和拦截请求 | 工作台八示例均为 0 |
| 原始基线归档 | 未覆盖，原始 SHA、HTML、元数据和历史媒体仍保留 |
| 真实模型生成 B01～B03 | 0/9，阻塞于未配置供应商和文本模型 |
| 人工盲评 | 0 份，等待评审 |

## Q0 任务状态

- [x] Q0-01 提交、版本、依赖和 M8 基线冻结。
- [x] Q0-02 D01～D12 源码和现有测试核对。
- [x] Q0-03 八个历史示例原始文件、MotionSpec、技术报告、首帧、关键帧和 MP4 归档。
- [x] Q0-04 区分历史 Agent 生成、缓存展示和规划回退。
- [x] Q0-05 固定 B01～B10 评测配置。
- [x] Q0-06 benchmark runner、归档、关键帧、导出和结果 JSON 已可执行。
- [x] Q0-07 B01～B03 各 3 个独立真实模型样本（9/9 已完成，使用 `gpt-6.2-sol` / `openai.responses` 与 Q0-A 修复后渲染运行时；此前 `openai.chat` 通道 1 次 502 排障记录另存保留）。
- [x] Q0-08 匿名看片包已生成，维护者已完成全部 9 条成片的人工盲评与解盲汇总。
- [x] Q0 总体验收（PASS — 基线评测证据链闭环；成片人工可用率 0/9，进入 Q1 待维护者确认）。

## Q0-A / Q0-B 补充修复与行为回归（antigravity/motion-q0-followup）

在接手审计中复现并修复了以下渲染与生命周期缺陷（继续保持 `sandbox="allow-scripts"`、无 `allow-same-origin`、严格 CSP 与既有 M8 创作基线不变）：

1. **混合 HTML + 多 SVG 场景漏元素**：此前 `document.querySelector('svg')` 会把混合场景中的首个 `<svg>` 误当成整屏场景序列化，导致 B02（`ink-knowledge`）与 B05（`black-gold-corp`）的 HTML 文字及背景丢失。现改为 `findStandaloneRootSvg()`，仅对真正的单根 `<svg>` 直接序列化，其余场景走全文档序列化。
2. **非根 SVG 场景 Canvas 污染与 `<canvas>` 位图丢失**：移除 opaque-origin 下会导致 `Tainted canvases` 的 `URL.createObjectURL(Blob)`，统一使用 `data:image/svg+xml;charset=utf-8,` 编码，并在克隆文档前将 `<canvas>` 2D 位图内联为 `<img>` 数据 URI。
3. **生命周期与异常清理**：`canvloom-runtime.js` 的 `dispose()` 现会取消 RAF 循环并使 `gsap.ticker` 休眠；`motionExporter.ts` 在挂载 `iframe` 与事件监听前执行 `prepareIsolatedHtml`，并支持 `AbortSignal` 取消和全量定时器/监听器释放。
4. **行为回归证据**：
   - `python scripts/test_motion_render_scenarios.py`：11/11 场景通过（纯 SVG、纯 HTML/CSS、HTML+多 SVG 混合、Canvas 2D、内联图片、B02/B05 像素完整性、MP4 解码帧内容与动态变化、RAF 停止、初始化失败零泄漏、取消清理）。
   - 8 个内置示例完整工作台回归输出至独立目录 `data/motion-quality/q0-a-workbench-regression/`：8/8 成功，0 浏览器错误，0 拦截请求，全部 MP4 通过 FFprobe 与解码首/中/尾帧非空白及动态变化校验。
   - 历史 62 个基线产物（`data/motion-quality/q0-archive-540p24/`）SHA-256 62/62 完整保留。

## Q0-C 九次独立真实生成记录（2026-12-13）

- **创作代码**：保持 M8 原始编排逻辑、提示词、模型预算、Skills、资源检索与 MotionSpec 不变。
- **渲染运行时**：使用 Q0-A 修复后的 `canvloom-runtime.js`（`--allow-runtime-drift`，`baselineRuntimeMatch`: `gsap.min.js=true`, `canvloom-runtime.js=false`, `canvloom-primitives.js=true`），不覆盖冻结基线。
- **模型与参数**：路由模型 `gpt-6.2-sol`，协议通道 `openai.responses`，模式 `standard`，语言 `zh`，画幅 `16:9`，时长 `8s`，无外部素材；维护者授权供应商侧预算上限 `$45`（`authorizedCostCeilingUsd: 45.0`）。
- **前置排障记录**：首次通过 `openai.chat` 通道执行 `B01-01` 时耗时 `5.026s` 返回 HTTP 502（0 Token），已独立保留在本地 `data/motion-quality/q0-live-20261213/` 未删除。改用 `openai.responses` 通道后，先独立执行 `B01-01` 验通全链路，再以 `--resume` 串行续跑剩余 8 条（`B01-01` 计入 9 次总数）。
- **独立输出目录**：`data/motion-quality/q0-live-20261213-responses/`（含 `report.json` 及 `B01-01`～`B03-03` 全部请求、响应、HTML、MotionSpec、首帧、关键帧与 MP4）。
- **匿名看片包**：`data/motion-quality/q0-blind-review-live-20261213/reviewer/index.html`（评分表 `reviewer/scores.csv`，解盲映射独立保存于 `coordinator-key.json`）。

| 样本 | HTTP | hasSpec | 降级 | 技术分 | 生成耗时 | Input / Output / Total Tokens | 渲染与 MP4（960×540@24fps, 192 帧） | 艺术评分 |
| --- | ---: | --- | --- | ---: | ---: | --- | --- | --- |
| B01-01 | 200 | true | 无 | 100 | 242.1s | 4,723 / 5,594 / 10,317 | succeeded（6 帧，0 错，解码非空白且动态） | not_evaluated |
| B01-02 | 200 | true | 无 | 100 | 187.6s | 4,771 / 5,377 / 10,148 | succeeded（6 帧，0 错，解码非空白且动态） | not_evaluated |
| B01-03 | 200 | true | 无 | 100 | 198.7s | 4,753 / 5,803 / 10,556 | succeeded（6 帧，0 错，解码非空白且动态） | not_evaluated |
| B02-01 | 200 | true | 无 | 100 | 225.0s | 4,529 / 5,833 / 10,362 | succeeded（6 帧，0 错，解码非空白且动态） | not_evaluated |
| B02-02 | 200 | true | 无 | 100 | 204.6s | 4,417 / 4,762 / 9,179 | succeeded（6 帧，0 错，解码非空白且动态） | not_evaluated |
| B02-03 | 200 | true | 无 | 100 | 199.4s | 4,496 / 5,013 / 9,509 | succeeded（6 帧，0 错，解码非空白且动态） | not_evaluated |
| B03-01 | 200 | true | 无 | 100 | 138.2s | 4,407 / 4,060 / 8,467 | succeeded（6 帧，0 错，解码非空白且动态） | not_evaluated |
| B03-02 | 200 | true | 无 | 100 | 202.2s | 4,416 / 5,280 / 9,696 | succeeded（6 帧，0 错，解码非空白且动态） | not_evaluated |
| B03-03 | 200 | true | 无 | 100 | 208.0s | 4,614 / 4,825 / 9,439 | succeeded（6 帧，0 错，解码非空白且动态） | not_evaluated |
| **合计** | **9/9** | **9/9** | **0** | **100** | **1805.8s** | **41,126 / 46,547 / 87,673** | **9/9 成片（总计 18 次上游模型调用）** | **待盲评** |

注：`providerReturnedModel`、`reasoningTokens` 与 `estimatedCostUsd` 在当前接口返回中不可得，均如实记为 `null`。

## Q0-D 人工盲评与解盲汇总（2026-12-13）

- **评审方式**：维护者在本地匿名看片包（`data/motion-quality/q0-blind-review-live-20261213/reviewer/index.html`）按随机顺序完整观看全部 9 条成片并填写 `reviewer/scores.csv`；解盲映射位于 `coordinator-key.json`，汇总文件位于 `unblinded-summary.json`。
- **关键结论（技术分 vs 人类审美分）**：
  - 自动技术检查：**9/9 = 100 分**（0 语法/沙箱/时钟错误）
  - 人工可用率（`usable = yes`）：**0/9（0%）**（7 条 `no`，2 条 `maybe no`）
  - 人工肉眼无技术缺陷率（`technical_pass = yes`）：**0/9（0%）**
  - 同题偏好：**无明确偏好**（维护者原始反馈：9 条整体质量均不达预期，均需大幅改造）
  - 各维度均分（1～5 分）：意图表达 **1.78**、视觉设计 **1.89**、动效表现 **2.89**、节奏连贯 **2.78**、细节完成度 **2.33**、创意独特 **2.44**、综合评价 **2.78**
  - 按任务综合均分：**B01 = 1.67**、**B02 = 3.33**、**B03 = 3.33**

| 样本 | 盲评编号 | 意图 | 设计 | 动效 | 节奏 | 细节 | 创意 | 综合 | 可用 | 肉眼技术通过 | 维护者观察与时间点证据 |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| B01-01 | clip-02 | 2 | 1 | 2 | 2 | 1 | 1 | 2 | no | no | 6s 名称描述连线对象是空的 |
| B01-02 | clip-01 | 1 | 1 | 2 | 2 | 1 | 1 | 2 | no | no | 2s 有文字遮挡 |
| B01-03 | clip-07 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | no | no | 做得最差的一部视频，基本全片穿帮 |
| B02-01 | clip-05 | 1 | 2 | 4 | 3 | 4 | 3 | 3 | no | no | 5s 处黑色一滩不明图形，看不出视频想表达什么 |
| B02-02 | clip-09 | 2 | 2 | 3 | 3 | 2 | 2 | 3 | no | no | 内容一直重复显示“复杂、清楚”四个字，缺乏实质内容 |
| B02-03 | clip-08 | 3 | 2 | 4 | 4 | 4 | 3 | 4 | maybe no | no | 无明显穿帮，但不符合高质感主题，看起来太简单 |
| B03-01 | clip-03 | 1 | 3 | 3 | 3 | 2 | 3 | 3 | no | no | 5s 明显遮挡六边形，8s 处把文字遮挡了 |
| B03-02 | clip-04 | 2 | 3 | 3 | 3 | 2 | 4 | 3 | no | no | 3s 黑色文字与黑色背景重叠，8s 处文字明显超出视频边界 |
| B03-03 | clip-06 | 3 | 2 | 4 | 4 | 4 | 4 | 4 | maybe no | no | 8s 处“理念”的“念”字与背景色块重叠看不见，语义难以识别 |

### 暴露出的核心质量瓶颈（Q1～Q4 重点攻关方向）

1. **缺乏自动视觉审片与定向修复（Q2）**：6/9 样本存在肉眼可见的文字遮挡、黑字叠黑底、文字溢出画布、标注连线指空和穿帮，但静态代码检查全部判 100 分。
2. **固定偏紧预算与短 HTML 导向（Q1）**：Planning 2,048 / Implementing 8,192 tokens 及短 HTML 引导导致 B01 结构拆解简陋穿帮、B02 内容空洞重复。
3. **任务级路由与前期创意样稿缺失（Q3 / Q4）**：缺少针对工业拆解/纸墨科普/品牌叙事的精准视觉约束、安全区检查与成片前样稿把关。

本轮未修改 M8 创作逻辑，未实施 Q1～Q8；Q0 阶段基线评测已正式达到 **PASS**，等待维护者决定是否合并 PR #40 并启动 Q1。

## 下一步

模型配置和预算授权完成后，运行以下命令。每次使用新的输出目录，不覆盖冻结资料。

```powershell
python scripts/motion_q0_benchmark.py live --provider $q0Provider --channel $q0Channel --approved-budget-usd $q0ApprovedUsd --out data/motion-quality/q0-live-20261212
```

生成结束后，runner 会保存每个请求的 HTTP 结果、HTML、MotionSpec、阶段状态、Token 用量、耗时、失败原因和可取得的费用数据。随后执行：

```powershell
python scripts/motion_q0_blind_pack.py data/motion-quality/q0-live-20261212/report.json data/motion-quality/q0-blind-review-live --seed 20261212
```

人工评分应在匿名看片包的 `reviewer/index.html` 中完成，并填写 `reviewer/scores.csv`。播放顺序、完整观看要求、1～5 分锚点、时间点证据、技术缺陷和配对偏好均已写入页面。收回评分表后再解盲汇总。没有评分结果之前，Q0 不能标记为 PASS。

本轮未实施 Q1 的动态预算、复杂度分析或 Agent 创作逻辑改造。
