# Canvloom Motion Agent 2.5 · Q4 首批四样本受控真实质量评测报告（待人工盲评）

- **阶段**：Q4 Batch 1 初步受控真实质量评测（4 条样本）
- **固定评测 HEAD SHA**：`668b223779795ae2ce941f375a60e2292788e0c3`（[PR #46](https://github.com/apizeno/Canvloom/pull/46) Draft，5/5 CI PASS）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动）
- **当前验收状态（最终结项口径）**：
  - **Q4 Batch 1 Quality Improvement Target**：**`NOT ACHIEVED`**（CTRL 初稿均分 `3.643/5` vs Q4 `2.571/5`；CTRL 原始严格可用 `1/2` vs Q4 `0/2`）
  - **Q4 Offline Engineering Acceptance**：**`PASS`**（含最终三项定向收尾修复与回归测试）
  - **Styleframe Conditioning Mechanism**：**`PARTIALLY VALIDATED`**（评审 C 4 项还原度均为 `4/5`，但仅 B01 单任务 2 张样稿实际附带进入 Implementer，B02 属 Brief-only 降级）
  - **Q4.4 Full Live Acceptance**：**`INCOMPLETE`**（B03 真实对照与真实纯文本模型配置验证明确暂缓，不降低 Q4.4/Q8.4 门槛）
  - **Default Strategy / Creative Design**：**`Static Compatibility`** / **`Experimental Opt-in`**
  - **冻结证据与复盘**：[Q4-live-baseline-index.json](Q4-live-baseline-index.json) · [cases/q4-batch1-case-studies.md](cases/q4-batch1-case-studies.md) · [Q0-Q4-quality-retrospective.md](Q0-Q4-quality-retrospective.md)

---

## 1. 实际配置一致性证明

四条样本在同一固定代码版本、同一本地二进制、同一供应商通道、同一 Runtime 文件及同一 M8 知识状态下按交叉顺序执行：

| 配置项 | 实际固定值 |
| --- | --- |
| 代码提交（`checkoutCommit`） | `668b223779795ae2ce941f375a60e2292788e0c3` |
| 模型 / 协议 / 单次超时 | `gpt-6.2-sol` / `openai.responses` / `timeoutMs=360000` |
| 供应商与通道（沿用 Q3 稳定通道） | `api-zeno`（已确认供应商侧 `10.00 USD` 硬上限） |
| 画面与导出规格 | `16:9`、`8s`、`zh`、无外部素材、`960×540`、`24fps` |
| QualityLoop / Q3 重文本路由 / M8 已批知识 | `qualityLoopEnabled=true` / `taskRoutingEnabled=false`（全部显式 `--disable-task-routing`）/ `approvedM8KnowledgeCount=0` |
| Runtime `gsap.min.js` SHA-256 | `ca7d6163d088cba657d68151e2140a3408263ae1d9ded6d3e39da7ec4c7f99da`（与 Q3 一致） |
| Runtime `canvloom-runtime.js` SHA-256 | `0b2ba970052b52752baa237a4885f7639e1bcf8e99f4978bf9bf9bd0f3cfe704`（与 Q3 一致） |
| Runtime `canvloom-primitives.js` SHA-256 | `f85714c618bd06b9863c87ec749f25981cbbdacd970be714167ae6af5e0f2e01`（与 Q3 一致） |
| 交叉执行顺序 | `1. B01-01 Pro CTRL → 2. B01-01 Pro Q4 → 3. B02-01 Standard Q4 → 4. B02-01 Standard CTRL` |

---

## 2. 四样本执行汇总与累计用量账本

| 序号 | 样本 | 模式 & 开关 | 输出目录 | 调用数 / 上限 | 总 Token（In / Out / Reas） | 未知用量 | 耗时 | 成片状态 | QualityLoop 结局 | Implementer 附带样稿图 |
| --- | --- | --- | --- | --- | --- | ---: | ---: | --- | --- | ---: |
| 1 | `B01-01` | Pro CTRL (`--disable-creative-design`) | `data/motion-quality/q4-batch1-b01-ctrl` | `3 / 9` | `21,761` (`12,982 / 8,779 / 1,845`) | `0` | `390.1s` | `succeeded` (`d09e03f3d091`) | `passed` (`rev-000`, 初稿=终稿) | `N/A` |
| 2 | `B01-01` | Pro Q4 (`--enable-creative-design`) | `data/motion-quality/q4-batch1-b01-q4` | `9 / 9` | `56,388` (`28,504 / 27,884 / 3,864`) | `0` | `1073.6s` | `succeeded` (`044f659b4398`) | `degraded_budget` (`rev-000`, 剩余 0 次跳过修复) | **`2`** (`sf-01 v2`, `sf-02 v1`) |
| 3 | `B02-01` | Std Q4 (`--enable-creative-design`) | `data/motion-quality/q4-batch1-b02-q4` | `6 / 6` | `50,271` (`32,045 / 18,226 / 3,127`) | `0` | `722.3s` | `succeeded` (`2e84d2844f4c`) | `best_effort_draft`（修复恶化 `3→4` 安全回退 `rev-000`） | **`0`**（`sf-01 v1` 空白拦截降级 Brief-only） |
| 4 | `B02-01` | Std CTRL (`--disable-creative-design`) | `data/motion-quality/q4-batch1-b02-ctrl` | `5 / 6` | `39,919` (`24,283 / 15,636 / 3,023`) | `0` | `644.1s` | `succeeded` (`9554dc01b296`) | `best_effort_draft`（修复改善 `4→2` 选 `rev-001`） | `N/A` |
| **合计** | **4 样本** | **全量 `--disable-task-routing`** | **4 独立目录** | **`23 / 30`** | **`168,339`**（`97,814 / 70,525 / 11,859`） | **`0`** | `47.2m` | **4/4 成片** | **0 次上游 EOF/5xx** | — |

- **真实费用状态**：本地模型未配置单价，自动统计为 **`unknown`（`costEnforcementStatus=not_configured`）**，最终费用以 `api-zeno` 供应商控制台账单核实。
- **PromptFootprint 核验（未重演 Q3 重文本堆叠）**：
  - `B01-01 Pro Q4`：`exploration` 资源估算 `1,978` tok、`fused_planning` `1,978` tok、**`implementing` 仅 `924` tok**（总输入估算 `7,555` tok + 2 张样稿图）。
  - `B02-01 Std Q4`：`fused_planning` 资源估算 `1,918` tok、**`implementing` 仅 `927` tok**（总输入估算 `4,967` tok）。

---

## 3. Q4 创意简报、Styleframe 证据、降级与回退记录

1. **`B01-01 Pro Q4`（完整 Styleframe 工作流）**：
   - **Creative Explorer**：真实生成多候选概念并自动选定 `concept-a`（《沿光轴展开》），明确规避卡片/徽章/装饰网格，规划左 52% 主体 + 右 30% 不交叉引导线 + ≥8% 安全边距。
   - **Styleframe 不可变版本与冻结**：
     - `sf-01 v1`（`s01 @ 0.75s`）：渲染成功，VLM 审片发现阻塞缺陷（`needs_revision`），保留 `v1` 产物（`b05d0e57078d`）并追加不可变 `sf-01 v2`（`ca7389b359c9`）。
     - `sf-02 v1`（`s04 @ 7.25s`）：渲染成功且 VLM 审片 **`passed`**（`d7720db4eed9`）。
     - `sf-01 v2`：因预留必选下游额度（Implementing + 成片初审），VLM 审片诚实跳过（`not_evaluated_budget`），未耗尽下游预算。
     - `FrozenArtDirection`：`hash=ba1b3ee96c622919...`，`degradedWithoutVisual=false`，**2 张经磁盘 SHA-256 核验的样稿图实际附带进入 Implementer**。
   - **自动一致性报告发现（重要工程观察）**：Pro 模式 QualityLoop 自身抽帧 12 张刚好触及 `MaxFrames=12` 多模态上限，导致自动 `consistencyReport` 诚实记为 `not_evaluated_budget`（`multimodal image cap (12) reached; styleframe image not attached`）。该限制不影响人工专项评审 C（已通过 FFmpeg 精确抽取 `0.75s` 与 `7.25s` 成片帧配对）。
2. **`B02-01 Standard Q4`（诚实降级为 Brief-only，未伪装为完整样稿）**：
   - **Creative Brief**：单次融合规划产出结构化纸墨极简简报（`#F3EFE6` / `#171717` / `#C7472D`），清晰分离用户硬约束与设计建议。
   - **Styleframe 负向证据**：`sf-01 v1`（`s01 @ 0.83s`）在隔离 Chromium 渲染后被空白检测拦截（`blank_rejected` / `failed`，`0b3342748eef`）。系统拒绝将其纳入冻结证据，显式降级为 `degradedWithoutVisual=true`、`styleframeImagesAttached=0`（`hash=8cbfe435b869ac3e...`）。
   - **QualityLoop 回退证据**：自动修复候选 `rev-001` 引入更多严重缺陷（`3 → 4`），系统安全回退至 `rev-000` 并完整保留被回退候选的 HTML/MP4/关键帧证据。

---

## 4. 人工盲评解盲结果（评审 A / B / C）

解盲证据校验：
- `A-draft-blind-scores.csv` SHA-256：`5d407561ee77c23a6096e93add4502ac42499c4885cc6e089ea56ac187ef6b1b`
- `B-final-blind-scores.csv` SHA-256：`450304bd456bd958022f382bc8eabb2cc2d08d6f1bbae23e7323bf1d3f799140`
- `C-styleframe-consistency-scores.csv` SHA-256：`7ba41d28726a570fafab3a3045a2fa4502a2f235195b30130dc1c90cef859179`
- `unblind-key-DO-NOT-OPEN-BEFORE-SCORING.json` SHA-256：`2cc7e8226fba034b0786e82ed31e9ab8a3721d181d6097e993801452837838bc`
- `unblinded-summary.json` SHA-256：`e9693e63e5b903836392241ca9abf69a1d989ada0afd1cc035def12c8676bf6e`

### 4.1 评审 A（初稿盲评解盲）

| 任务 | 组别（匿名槽位） | 7 维均分（/5） | 主体完整 | 文字重叠 | 元素遮挡 | 严格可用 | 原始偏好记录 | 维护者原始评语 |
| --- | --- | ---: | ---: | --- | --- | --- | --- | --- |
| `B01-01` Pro | **CTRL** (`Option-2`) | **3.857** | 3 | `minor` | `minor` | **Y** | `Option-1`（*注 1） | “产品虽然画的简单，但是不失美感，这是这么久以来最喜欢的一个作品了，就是开头的时候有点文字与产品重叠了” |
| `B01-01` Pro | Q4 (`Option-1`) | 3.143 | 4 | `minor` | `minor` | N | `Option-1`（*注 1） | “视频开头的时候产品完整图还没有出现，里面的零件就已经出来了，看起来很奇怪，而且产品和文字还重叠了，并且里面的核心画的很粗糙” |
| `B02-01` Std | **CTRL** (`Option-1`) | **3.429** | 4 | `minor` | `minor` | N | **CTRL** (`Option-1`) | “美感挺不错的，就是线条不要与文字元素重叠就好很多了，而且线条有序出现就好了” |
| `B02-01` Std | Q4 (`Option-2`, Brief-only 降级) | 2.000 | 2 | `severe` | `severe` | N | CTRL (`Option-1`) | “文字为什么还有重影？而且元素遮挡也太多了，这版做的真的很差” |
| **汇总** | **CTRL vs Q4** | **3.643 vs 2.571** | **3.5 vs 3.0** | **0/2 vs 1/2 严重** | **0/2 vs 1/2 严重** | **1/2 vs 0/2** | **详见注 1** | 样本量 `n=2/组`，仅构成初步受控信号 |

> **注 1（原始记录如实保留与异常提示）**：`A1` 原始 CSV 中 `pairPreference` 下拉框保存为 `Option-1`（解盲为 Q4），但 `Option-2`（CTRL）在 7 维均分（`3.857 vs 3.143`）、严格可用性（`Y vs N`）及原始评语（“这是这么久以来最喜欢的一个作品了”）均明显高于 `Option-1`。本报告不擅自改写原始 CSV，如实标注待维护者确认是否为下拉框误选。

### 4.2 评审 B（终稿盲评）

- `B1`（B01-01 Pro）：CTRL 与 Q4 终稿均与初稿完全一致（`rev-000`），直接去重引用 `A1`。
- `B2`（B02-01 Standard）：维护者实际观看后未重复打分，原始说明：“评审B我没有评，因为他和评审A的A2是一样的，所以就没评了”（表明 B02 CTRL `rev-001` 相对 `rev-000` 在人工观感上无明显可感知差异）。

### 4.3 评审 C（Styleframe 专项与一致性解盲）

| 样本 & 样稿 | 渲染 / 审片 / 附带 | 静态设计 | 主体结构 | 构图层级 | 字体色彩材质 | **成片还原度** | **合理运动保留** | 维护者原始评语 |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| `B01-01 Pro Q4` `sf-01 v1` (`0.75s`) | `rendered` / `needs_revision` / 未附带 | 3 | 2 | 3 | 2 | **4** | **4** | “颜色配比有点丑，产品主题使用的画图也不好看。” |
| `B01-01 Pro Q4` `sf-02 v1` (`7.25s`) | `rendered` / `passed` / **已附带** | 3 | 4 | 4 | **1** | **4** | **4** | “视频是很有还原样稿的，但是这份样稿画出来的颜色和字体，太不好看了。” |
| `B01-01 Pro Q4` `sf-01 v2` (`0.75s`) | `rendered` / `not_evaluated_budget` / **已附带** | 2 | 3 | 3 | 4 | **4** | **4** | “产品与文字有重叠了，我不知道是你有意为之还是怎么样的，反正我觉得不好看，而且颜色配比太恶心了” |
| `B02-01 Std Q4` `sf-01 v1` (`0.83s`) | `blank_rejected` / `failed` / 未附带图像 | 2 | 2 | 2 | 2 | **4** | **4** | “视频有很好的还原样稿，就是他把重影都给还原出来了，就很猎奇，而且这个重影我都不知道是什么设计，直接影响到了阅读观感” |

---

## 5. 核心诊断与后续建议

1. **已证实有效的机制**：Styleframe → Implementer 视觉条件传递链路真实生效——评审 C 中 **4/4 条样稿的成片还原度均为 `4/5`、合理运动保留均为 `4/5`**，说明冻结艺术方向与样稿约束确实在指导最终动效实现。
2. **导致 Q4 得分低于 CTRL（`2.571` vs `3.643`）的三个明确根因**：
   - **根因 A（样稿自身视觉审美与排版缺陷被忠实复现）**：纯文本/通用模型直接手写的静态样稿在配色、字体与图文避让上表现较差（`sf-02 v1` 字体色彩材质仅 `1/5`，`sf-01 v2` 存在文字与产品重叠），而 Implementer 忠实复现了样稿缺陷，导致“样稿拉低成片上限”。
   - **根因 B（`not_evaluated_budget` 未审样稿进入冻结与附带）**：`B01 Pro Q4` 的 `sf-01 v2` 因预算跳过 VLM 审片（仍含重叠缺陷），却仍被纳入冻结与图片附带。
   - **根因 C（`B02` 虽拦截空白图，但问题根源出在纸墨样稿重影设计与 SVG/Brief 传导）**：`B02 sf-01 v1` 画面因浅底浅字/重影触发低方差空白拦截，而对应设计缺陷仍通过 Brief/SVG 片段传导到成片。
3. **关于是否继续 B03 与纯文本验证的明确建议**：
   - **暂不建议立即追加 B03 付费样本或默认开启 Q4**。当前 4 条样本已清晰暴露了“样稿传递有效，但样稿生成质量不足以超越 CTRL”的核心瓶颈，继续烧钱跑 B03 收益极低。
   - 建议保持 `Static Compatibility` 默认路径不变，将本轮真实证据提交独立技术顾问复审后，在 **Q4 复盘结论或后续 Q5（高质量参考库/视觉范式）/ Q7（原生图像生成样稿）** 中重点解决“高质量 Styleframe 来源”问题。
