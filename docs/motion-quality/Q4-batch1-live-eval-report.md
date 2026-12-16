# Canvloom Motion Agent 2.5 · Q4 首批四样本受控真实质量评测报告（待人工盲评）

- **阶段**：Q4 Batch 1 初步受控真实质量评测（4 条样本）
- **固定评测 HEAD SHA**：`668b223779795ae2ce941f375a60e2292788e0c3`（[PR #46](https://github.com/apizeno/Canvloom/pull/46) Draft，5/5 CI PASS）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动）
- **当前验收状态**：
  - **Q4 Batch 1 真实执行状态**：**`COMPLETED (4/4 成片，0 次上游 EOF)`**
  - **人工盲评状态**：**`PENDING HUMAN REVIEW`**（盲评包 A/B 与独立 Styleframe 专项评审包 C 已生成，尚未解盲，**不以模型自评替代人工质量判断**）
  - **Q4.4 完整质量结论**：本轮仅 4 条初步受控样本，**不宣称已满足全部 Q4.4 验收**，等待人工盲评与独立技术顾问复审后决定是否推进 B03 对照与纯文本模型验证。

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

## 4. 人工盲评包与 Styleframe 专项评审包位置

所有本地评审包均位于 `data/motion-quality/q4-batch1-blind-review-20261216/`（不提交媒体至 Git）：

1. **评审 A（初稿盲评，隐藏组别与模型评分）**：`pack-A-drafts/`
   - `A1`（B01-01 Pro 初稿 `Option-1` vs `Option-2`）与 `A2`（B02-01 Standard 初稿 `Option-1` vs `Option-2`）
   - 评分表：`pack-A-drafts/A-draft-blind-scores.csv`（SHA-256: `b7950520f73e85a6...`）
2. **评审 B（终稿盲评，去重引用）**：`pack-B-finals/`
   - `B1` 与 `A1` 两段终稿均与初稿完全一致（`rev-000`），已显式去重。
   - `B2`（B02-01 Standard 终稿 `Option-1` vs `Option-2`，含 CTRL `rev-001` 变化）。
   - 评分表：`pack-B-finals/B-final-blind-scores.csv`（SHA-256: `450304bd456bd958...`）
3. **评审 C（Styleframe 专项，独立于 A/B，须在 A/B 评分完成后再打开）**：`pack-C-styleframe-consistency/`
   - `B01-01-Pro-Q4/`：`sf-01 v1/v2` 与 `sf-02 v1` 样稿原图 vs FFmpeg 精确抽取的 `t=0.75s` / `t=7.25s` 终稿成片帧。
   - `B02-01-Std-Q4-blank-rejected/`：`sf-01 v1` 被拦截空白图 vs `t=0.83s` 成片帧（标注 Brief-only 降级）。
   - 评分表：`pack-C-styleframe-consistency/C-styleframe-consistency-scores.csv`（SHA-256: `acfe2fa0de4c4e4b...`）
4. **解盲密钥（A/B 评分前勿打开）**：`unblind-key-DO-NOT-OPEN-BEFORE-SCORING.json`（SHA-256: `2cc7e8226fba034b...`）

---

## 5. 后续推进建议（待人工盲评结果揭晓后决策）

- **在人工 A/B/C 盲评完成前，暂停一切新增付费调用**。
- 建议待维护者完成 A/B/C 人工评分并解盲后，重点结合以下两项工程事实决定是否继续执行 B03 对照与纯文本模型验证：
  1. 若 **B01 Pro Q4**（真实附带 2 张样稿）在人工盲评中较 Pro CTRL 展现出清晰的主体结构/构图/无遮挡改善，则说明 Styleframe 工作流方向有效，值得先针对本轮暴露的两个具体工程问题做小范围修复后再跑 B03 与纯文本验证：
     - **问题 1（Pro 一致性图片槽位预留）**：Pro QualityLoop 抽帧上限为 12 张时，应为 `styleframe_anchor` 预留 1～2 张多模态图片槽位（例如抽 10 帧成片 + 2 张样稿），避免自动一致性校验被 12 帧上限挤出；
     - **问题 2（B02 纸墨科普 Styleframe 静态空白根因）**：检查 `B02-01 Std Q4` `sf-01-v1.html` 为何渲染出空白/纯色帧（例如 CSS/opacity 初始隐藏或等待动画触发），并在 Styleframe 生成提示词中明确禁止静态样稿使用 `opacity: 0` 初始隐藏。
  2. 若盲评显示即便在 B01 完整样稿路径下仍未优于 CTRL，则需先结合人工评语定位 Styleframe 设计质量或 Implementer 遵循度瓶颈，再决定是否追加 B03 付费样本。
