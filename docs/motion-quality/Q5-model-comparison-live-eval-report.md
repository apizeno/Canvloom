# Canvloom Motion Agent 2.5 · Q5 第一轮四样本真实模型能力专项对照评测报告（已解盲）

- **阶段**：Q5 第一轮真实模型能力专项对照实验（`GPT-6.2-sol` vs `Gemini 4 Neon`，G0 静态兼容基线）
- **固定评测 HEAD SHA**：`909457c866e04b41b3edf5ae36fb84ddcbdcaa79`（分支 `antigravity/motion-q5-references-primitives`，[Draft PR #47](https://github.com/apizeno/Canvloom/pull/47)）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动）
- **当前评测状态**：
  - **四样本真实执行**：**`COMPLETED`**（`2026-12-16T05:52:21Z` ~ `06:11:35Z`，总耗时 `19m15s`，执行完毕后已立即停止一切付费调用）
  - **人工匿名盲评（评审 A / 评审 B）**：**`UNBLINDED`**（原始盲评文件归档于 [Q5-model-eval-blind-scores.json](Q5-model-eval-blind-scores.json)，SHA-256 `5833c42a0bcd160659d947b2f76dafa818185af9f0c6ecba4a9db9ec325159a2`；解盲键 SHA-256 `e04383ebda4b4e8388a5ba160ea49c2c617524d778a1a61dbc4e2d9a2b6ced1d`）
  - **核心解盲信号（小样本探索性）**：在当前 4 条 G0 样本中，`gemini-4-neon` 终稿两题均达到 **`4.0+ / 5.0` 且 100% 严格可用（`2/2`）**（`B01-01` 终稿 `4.143/5`、`B02-01` 初稿/终稿均 `4.000/5`），并在 `B02-01` 双盲成对初稿对照中以 **`4.000 vs 2.286`** 明显胜出 `gpt-6.2-sol`；同时 `gemini-4-neon` 也暴露了单次 Token 消耗高（`~215K～255K` vs `21.5K`）与 `B01-01` 初稿存在未捕获 JS 异常（依赖 QualityLoop 修复）的工程特征。
  - **结论边界**：本轮仅 4 条 G0 探索性样本（且 B01 对照侧因上游 TLS 502 缺失），**绝不据此宣布某个模型在全部动效任务上全面优于另一个模型**。

---

## 1. 模型与配置一致性审计

四条样本严格按交叉顺序在 4 个独立输出目录下执行，并由跨目录统一账本调度器（[`scripts/run_q5_model_eval_batch.py`](../../scripts/run_q5_model_eval_batch.py)）统一管控累计调用上限（24 次）与跨目录连续故障熔断（阈值 2）。

| 配置项 | `GPT-6.2-sol` 组 | `Gemini 4 Neon` 组 | 一致性状态 |
| --- | --- | --- | --- |
| 固定代码提交 | `909457c866e04b41b3edf5ae36fb84ddcbdcaa79` | `909457c866e04b41b3edf5ae36fb84ddcbdcaa79` | 一致 |
| 供应商（脱敏） | `api-zeno` (`prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d`) | `api-zeno` (`prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d`) | 一致 |
| 经确认 API Model ID | `gpt-6.2-sol` | `gemini-4-neon`（零付费 `/models` 核实并注册 `mdl_c64e34ac`） | 已核实（无猜测） |
| 实际协议与通道 | `openai.responses` (`chan_c85d0eee`) | `gemini.generate` (`chan_17e16c63`) | **协议不同（见第 7 节混杂因素）** |
| 通道超时设置 | `360000ms` | `360000ms`（评测前已从 `120000ms` 对齐） | 一致 |
| 画面与导出规格 | `16:9`、`8s`、`zh`、`960×540`、`24fps`、无外部素材 | 同左 | 一致 |
| 生成模式与 QualityLoop | `Standard` + `QualityLoop=ON` | 同左 | 一致 |
| 实验开关（G0 对照） | `Q3=OFF` / `Q4=OFF` / `Q5 VisualRef=OFF` / `Q5 Primitives=OFF` | 同左 | 一致 |
| 实际提供服务的 Runtime SHA-256 (`gsap.min.js`) | `3d1bea374ab1b703cc5c4105358eec63c4465efdc573931dc116e34a0a190c1b` | 同左 | 4/4 完全一致 |
| 实际提供服务的 Runtime SHA-256 (`canvloom-runtime.js`) | `f52e1c2caaf59d2434f43601a63f81a205c2d8a9ee74fb25d928aecc440cb05f` | 同左 | 4/4 完全一致 |
| 实际提供服务的 Runtime SHA-256 (`canvloom-primitives.js`) | `be356de28e6d91fce3c5d53eb6bf943a9f5ab3b857462c8a3ff10b802f98d022` | 同左 | 4/4 完全一致 |
| 上游模型身份审计 | `01-b01-gpt`: `unconfirmed_upstream`（未响应即 502）；`04-b02-gpt`: **`matched`** (`gpt-6.2-sol`) | `02-b01-gemini`: **`matched`** (`gemini-4-neon`)；`03-b02-gemini`: **`matched`** (`gemini-4-neon`) | 0 次 `mismatch` |
| 模型能力配置来源 | `inferred`（`200K ctx / 32,768 out / vision+reasoning`，非供应商验证声明） | `inferred`（`1M ctx / 32,768 out / vision+video+reasoning`，非供应商验证声明） | 如实标注为推断值 |

---

## 2. 四样本执行汇总与累计用量账本

统一跨目录账本路径：`data/motion-quality/q5-model-eval-batch-ledger.json`

| 顺序 | 样本目录 | 任务 | 模型（协议） | 调用数 / 上限 | 总 Token（In / Out / Reas） | 未知用量调用 | 耗时（生成 + QL） | 初稿渲染 | 终稿渲染 | QualityLoop 结局 | Q5 原语污染 |
| ---: | --- | --- | --- | ---: | --- | ---: | ---: | --- | --- | --- | --- |
| 1 | `q5-model-eval-01-b01-gpt` | `B01-01` | `gpt-6.2-sol` (`openai.responses`) | `2 / 6` | `0`（未知，2 次均在握手超时失败） | `2` | `42s`（失败） | `not_run` | `not_run` | 规划阶段 HTTP 502 失败（零重试） | `false` |
| 2 | `q5-model-eval-02-b01-gemini` | `B01-01` | `gemini-4-neon` (`gemini.generate`) | `6 / 6` | `255,190`（`206,714 / 48,147 / N/A`） | `1`（首次规划失败） | `237.6s + 231.4s` | `failed`（初稿 JS 报错 `hasBridge=false`） | **`succeeded`**（`8aa1001c...`, `619KB`） | `best_effort_draft`（选 `rev-001`，严重缺陷 `2→1`） | `false` |
| 3 | `q5-model-eval-03-b02-gemini` | `B02-01` | `gemini-4-neon` (`gemini.generate`) | `5 / 6` | `215,263`（`181,093 / 33,746 / N/A`） | `0` | `163.3s + 190.5s` | **`succeeded`**（`a8ca64a2...`） | `failed`（*注 1：本地 Vite 进程退出致导出中断） | `best_effort_draft`（选 `rev-001`，主要缺陷 `1→0`） | `false` |
| 4 | `q5-model-eval-04-b02-gpt` | `B02-01` | `gpt-6.2-sol` (`openai.responses`) | `3 / 6` | `21,454`（`14,696 / 6,758 / 1,481`） | `0` | `85.6s + 37.3s` | **`succeeded`**（`11a21d45...`, `88KB`） | **`succeeded`**（同初稿 `rev-000`） | `best_effort_draft`（保留 `rev-000`，无严重/主要视觉缺陷） | `false` |
| **合计** | **4 独立目录** | **2 任务** | **2 模型** | **`16 / 24`** | **`491,907`**（`402,503 / 88,651 / 1,481`） | **`3`** | **`19m15s`** | **2/4 实时成功** | **2/4 实时成功**（3/4 产出完整 HTML） | **0 次连续 2 条上游故障熔断** | **0/4 污染** |

- **真实费用状态**：本地数据库两模型单价均为 `0`（`costEnforcementStatus=not_configured`），所有样本及累计费用均诚实标注为 **`unknown`**（不填零）。本轮已于执行前经维护者确认 `api-zeno` 供应商账户侧存在 ≤ **\$10.00 USD** 硬上限隔离，最终实际费用请以 `api-zeno` 控制台账单为准。

---

## 3. 实际生成结果、失败、修复与降级证据

1. **`01-b01-gpt`（上游 TLS 超时失败证据）**：
   - `stageReports` 记录 2 次 `planning` 调用均在 `~10.0s` 时因 `upstream responses request failed: net/http: TLS handshake timeout`（HTTP 502）中止；`identityStatus=unconfirmed_upstream`。
   - 严格遵守评测纪律：**不自动重试、不替换失败样本**，完整保留 `failure-diagnostics.json` 与 `http.json`。
2. **`02-b01-gemini`（初稿运行异常 → QualityLoop 成功修复证据）**：
   - 首次 `planning` 失败（`10.0s`），自动规划修复（`planning_repaired`）成功（`10,657` tok）；`implementing` 产出长达 `20,572` output tokens 的复杂源码。
   - **初稿负向证据**：`draft.html` 在 Chromium 渲染时触发 2 次未捕获页面异常（`uncaught page error`），导致 `hasBridge=false`、初稿 MP4 导出标记 `failed`（已保留 `draft.html` 及 6 张初稿关键帧）。
   - **QualityLoop 修复证据**：`visual-critique`（`54,946` tok）→ `visual-repair`（`101,216` tok）→ `reverify`（`56,588` tok）产出 `rev-001`，不仅消除了浏览器运行异常（`hasBridge=true`、`browserErrors=[]`），还将 VLM 检出的严重视觉缺陷从 `2` 降至 `1`，最终导出 960×540 / 24fps / 8.0s MP4（`619,825` bytes）。
3. **`03-b02-gemini`（生成与修复成功 + 本地 Vite 退出导致终稿实时导出中断）**：
   - `planning`（`10,004` tok）→ `implementing`（`24,990` tok）初稿导出成功（`draft/video.mp4`）。
   - `QualityLoop` 执行 `visual-critique`（`54,501` tok）→ `visual-repair`（`70,564` tok）→ `reverify`（`55,204` tok），选定 `rev-001`（主要缺陷 `1→0`），`source.html` 在沙盒内零错误运行（`hasBridge=true`、`browserErrors=[]`、7 个基础原语成功执行）。
   - *注 1（如实记录环境故障）*：在最后一步终稿导出 `POST /api/v1/motion/export-mp4` 时，本地 Vite 代理进程（运行 16m52s 后）意外退出（`exit code 1`），导致 `finalRender` 记为 `failed (Canvloom did not export an MP4)`。该故障属于本地渲染代理中断而非模型代码缺陷；为支持人工盲评，我们在**零额外模型调用**下使用同一份未修改的 `source.html` 离线补渲了盲评用 MP4，并在解盲键中标记 `supplementaryLocalRender=true`，原始 `report.json` 保持原样未篡改。
4. **`04-b02-gpt`（初稿直出保留 `rev-000`）**：
   - `planning`（`3,632` tok，含 `126` reasoning）→ `implementing`（`5,528` tok，含 `227` reasoning）→ `visual-critique`（`12,294` tok，含 `1,128` reasoning）。
   - VLM 初审未检出严重/主要缺陷（`no critical or major visual defects to repair`），保留 `rev-000`（初稿与终稿完全一致，SHA-256 相同），总计仅 `3` 次调用、`21,454` tokens。

---

## 4. PromptFootprint、原语运行时执行与污染审计

- **PromptFootprint 一致性（未开启 Q3/Q4/Q5）**：
  - `B01-01`：`planning` 资源估算 `1,978` tok、`implementing` 资源估算 `953` tok（无 Q5 参考图、无 Q5 原语契约）。
  - `B02-01`：`planning` 资源估算 `1,923` tok、`implementing` 资源估算 `935` tok（两模型完全一致）。
- **原语运行时执行与 G0 污染检测**：
  - **全部 4 个样本 `q5PrimitiveContamination = false`**（零实验组污染，未意外调用 6 个 Q5 新增原语）。
  - `02-b01-gemini` 终稿（`rev-001`）：在沙盒中成功执行并创建有效动画 **10 个基础原语**（`cameraPush`、`maskReveal`、`lightSweep`、`explodeLayers`、`heroParallax`、`drawSvgPath`、`splitTextReveal`、`glowPulse`、`countUp`、`staggerCards`），`primitivesDegradedInRuntime = []`。
  - `03-b02-gemini` 终稿（`rev-001`）：在沙盒中成功执行并创建有效动画 **7 个基础原语**（`drawSvgPath`×7、`splitTextReveal`×3、`maskReveal`×10、`wipeTransition`×3、`staggerCards`×1、`countUp`×3、`cameraPush`×1），`primitivesDegradedInRuntime = []`。
  - `04-b02-gpt`（`rev-000`）：未使用基础原语 API（纯自定义 GSAP/SVG 实现），`primitivesCalledInRuntime = []`、`primitivesDegradedInRuntime = []`。

---

## 5. 匿名人工盲评解盲结果（评审 A / 评审 B）

原始评分文件与密封解盲键校验：
- **原始人工评分文件**：[Q5-model-eval-blind-scores.json](Q5-model-eval-blind-scores.json)（导出时间 `2026-12-16T08:19:05.832Z`，SHA-256 `5833c42a0bcd160659d947b2f76dafa818185af9f0c6ecba4a9db9ec325159a2`，原样归档零改动）
- **密封解盲键**：`data/motion-quality/q5-model-eval-blind-pack/unblind-key-DO-NOT-OPEN-BEFORE-SCORING.json`（SHA-256 `e04383ebda4b4e8388a5ba160ea49c2c617524d778a1a61dbc4e2d9a2b6ced1d`）

### 5.1 评审 A（初稿对照解盲）

| 匿名槽位 | 任务 | 解盲模型（样本） | 7 维分项（美/设/排/主/动/还/完） | 7 维均分（/5） | 文字重叠 | 元素遮挡 | 严格可用 | 维护者原始评语（原样保留） |
| --- | --- | --- | --- | ---: | --- | --- | --- | --- |
| `A-B01-Clip-1` | `B01-01` | `gemini-4-neon` (`02-b01-gemini`, `rev-000`) | 未评分（初稿 JS 异常无视频） | `N/A` | — | — | — | “没有视频ui图片也几乎一样，我就不评分了，但是ui设计的不错” |
| *(缺失)* | `B01-01` | `gpt-6.2-sol` (`01-b01-gpt`) | 上游 TLS 502 规划失败（零重试） | `N/A` | — | — | — | — |
| `A-B02-Option-1` | `B02-01` | `gpt-6.2-sol` (`04-b02-gpt`, `rev-000`) | `2 / 2 / 2 / 2 / 3 / 3 / 2` | **`2.286`** | `none` | `minor` | **`N`** | “为什么又是有盖章元素？这么丑陋的东西为什么老是喜欢使用？那条黑色横线故意和三个词语的头部齐平的？为什么要整条黑色横线给这三个词语不理解，很差的一个东西” |
| `A-B02-Option-2` | `B02-01` | **`gemini-4-neon`** (`03-b02-gemini`, `rev-000`) | `4 / 4 / 4 / 4 / 4 / 4 / 4` | **`4.000`** | `none` | `none` | **`Y`** | “这个牛逼，动效、ui、排版、颜色都十分牛逼，设计很好，这个做的是真的好” |

- **B02-01 双盲成对初稿偏好**：**`A-B02-Option-2`（`gemini-4-neon`）胜出**，维护者原始理由：“option-2直接碾压前面的呀，都不用评”。

### 5.2 评审 B（最终成片对照解盲，初稿=终稿已去重）

| 匿名槽位 | 任务 | 解盲模型（样本） | 7 维分项（美/设/排/主/动/还/完） | 7 维均分（/5） | 文字重叠 | 元素遮挡 | 严格可用 | QL 相对初稿 | 维护者原始评语（原样保留） |
| --- | --- | --- | --- | ---: | --- | --- | --- | --- | --- |
| `B-B01-Clip-1` | `B01-01` | **`gemini-4-neon`** (`02-b01-gemini`, `rev-001`) | `4 / 4 / 5 / 4 / 4 / 4 / 4` | **`4.143`** | `none` | `none` | **`Y`** | **`improved`** | “这个有视频，而且截图的也比前面的要很多，至少几乎不会和前面那份一样，完全没有变化，这次的虚拟产品模样做出来的样子也是十分的美观，文字这么多的前提，居然还没有任何的遮挡，ui动效做的也十分流畅，颜色配比这一块终于有了明显的进展，这一版至少是我觉得完全可用的。” |
| `B-B02-Clip-1` | `B02-01` | **`gemini-4-neon`** (`03-b02-gemini`, `rev-001`) | `4 / 4 / 4 / 4 / 4 / 4 / 4` | **`4.000`** | `none` | `none` | **`Y`** | `improved`（*注 2） | “这个和前面的potion-2不是一样的吗？为什么还要重新评一次？” |
| *(已去重)* | `B02-01` | `gpt-6.2-sol` (`04-b02-gpt`, `rev-000`) | 同初稿 `A-B02-Option-1`（HTML SHA-256 一致） | **`2.286`** | `none` | `minor` | **`N`** | `neutral`（未修改） | 同初稿，按规则去重 |

> **注 2（关于 `B-B02-Clip-1` 与 `A-B02-Option-2` 视觉高度接近的说明）**：`03-b02-gemini` 的初稿（`rev-000`，HTML SHA-256 `297c4ef8...`）与终稿（`rev-001`，HTML SHA-256 `a9ef7f61...`）源码哈希确实不同（QualityLoop 针对 1 项主要视觉缺陷做了微调修复），因此盲评打包器未做自动去重；但从维护者盲评反馈可见两版视觉观感几乎一致，终稿分（`4.000/5`）与初稿分（`4.000/5`）持平。

### 5.3 关键观察（谨慎解读，不过度泛化）

1. **基座模型视觉与前端代码能力是核心瓶颈之一**：在不开启 Q3/Q4/Q5 任何实验增强（纯 G0 静态兼容）的条件下，`gemini-4-neon` 终稿两题均获得 `4.000～4.143/5` 且 `2/2` 严格可用、零文字重叠与零元素遮挡；而在 `B02-01` 同期对比中，`gpt-6.2-sol` 再次出现了“盖章元素”和线条压字问题（`2.286/5`，严格不可用）。
2. **QualityLoop 在“修好不可运行初稿”上的正向案例**：`02-b01-gemini` 初稿存在未捕获 JS 异常导致画面静止无法成片，经过 1 轮 QualityLoop 修复后产出 `4.143/5`（构图排版 `5/5`）且完全可用的终稿；但在 `03-b02-gemini` 上初稿已达 `4.000/5`，追加 3 次 QL 调用（约 `180K` tokens）仅带来极微小改动，收益边际递减。
3. **成本与工程权衡**：`gemini-4-neon` 单条 Standard+QL 消耗 `215K～255K` tokens（主要来自 Gemini 原生图像帧计费与较长 HTML 输出），显著高于 `gpt-6.2-sol`（`21.5K` tokens），后续接入 Q5 视觉参考图时需特别关注 Gemini 协议的图像 Token 预算控制。

---

## 6. 模型差异、协议差异与其他混杂因素

1. **协议路径差异（首要混杂因素）**：`gpt-6.2-sol` 使用 `openai.responses` 通道，`gemini-4-neon` 使用 `gemini.generate` 原生通道。两者在流式结构、系统指令字段与多模态图像编码方式上存在协议级差异。
2. **多模态 Token 计量差异**：在完全相同的 `B02-01` 8 帧 VLM 审片阶段，`gemini-4-neon` 计入 `~52.8K` input tokens，而 `gpt-6.2-sol` 仅计入 `~9.8K` input tokens（约 `5.4×` 差异）；且 `gemini-4-neon` 代码生成输出量显著更长（`13.9K` vs `2.9K` output tokens）。
3. **非对称样本损失**：`01-b01-gpt` 因上游 `TLS handshake timeout`（HTTP 502）在规划阶段失败，导致 `B01-01` 缺少 `GPT-6.2-sol` 对照样本；当前仅有 `B02-01` 构成完整双盲成对初稿对照。
4. **本地渲染代理瞬时退出**：`03-b02-gemini` 在终稿导出最后一步遭遇本地 Vite 进程退出，已如实记入 live 报告并通过离线无模型调用补渲支持盲评。
5. **模型配置不可等同假设**：`api-zeno` 提供的 `gemini-4-neon` 接口参数、系统提示环境与 Antigravity 内部制作精品案例时的交互环境并不相同，不得直接等同。

---

## 7. 下一步

- 本轮四样本付费调用已**立即终止**，未启动任何 G1/G2/G3 消融实验。
- 已完成人工盲评解盲与原始评分归档，现提交维护者与独立技术顾问审阅，等待下一阶段指示（如是否针对 `gemini-4-neon` 开展 Q5 G0/G1/G2 消融评测、以及 `C01`/`C06` v1.1 定向复审）。
