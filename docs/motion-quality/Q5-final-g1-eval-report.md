# Canvloom Motion Agent 2.5 · Q5 最终有效 G1 视觉参考验证报告（已解盲）

- **阶段**：Q5 最后一条真实视觉参考验证（`B02-01` · `gemini-4-neon` · `Standard` · `G1`）
- **固定评测 HEAD SHA**：`ffb54b9801d8383f7c5c53004d941dc0bc4266a5`（[Draft PR #47](https://github.com/apizeno/Canvloom/pull/47)，5/5 GitHub CI Run `#49763930598` 全部通过）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动）
- **证据索引**：[Q5-final-g1-eval-index.json](Q5-final-g1-eval-index.json) · 冻结 G0 索引：[Q5-round1-model-eval-index.json](Q5-round1-model-eval-index.json)
- **当前状态**：
  - **唯一授权样本执行**：**`COMPLETED`**（耗时 `5m16s`，`4 / 6` 次调用，`98,886` 已计量 tokens，费用保持 `unknown` / 供应商侧硬上限 ≤ \$5.00 USD；**已立即永久停止 Q5 全部付费调用**，不扩大实验，不启动 G3，不补跑 G2）
  - **视觉参考真实附带验证**：**`PASS`**（`visualReferenceMode = vision_images`，Planning 附带 `2` 张、Implementing 附带 `1` 张经磁盘 SHA-256 核验的 `C02` 960×540 JPEG 关键帧）
  - **人工探索性比较解盲结果**：**`UNBLINDED — POSITIVE EXPLORATORY SIGNAL (n=1 pair)`**（原始评分原样归档于 [Q5-final-g1-blind-scores.csv](Q5-final-g1-blind-scores.csv)，SHA-256 `2affb6ec1cdead84231722c565a487424be7c184ce44580022ffe759d3b0cbdc`；解盲键 SHA-256 `4515fb8d2877794a703b41fe6c20f92728db5b3d86ce3fae82cf771e5476ff4e`；同组对比中 `G1-valid` **`4.857/5`** vs 冻结 `G0` **`4.000/5`**，且 3/5 项内容诊断指标提升，无机械照搬；因仅 `n=1` 探索性样本对，继续保持 `Static Compatibility` 为默认策略、`enableVisualReferences` 为 `Experimental Opt-in`，等待维护者与独立技术顾问做 Q5 最终结项审查）

---

## 1. 真实视觉参考输入与 Gemini `inlineData` 核验（核心审计）

| 审计项 | 实际核验结果 |
| --- | --- |
| 严格视觉参考预检（付费前） | **`passed = true`**（`admittedCount = 6`，匹配 `B02-01` → `ref-b02-diagram-mechanism`） |
| 实际选中参考案例与版本 | **`ref-b02-diagram-mechanism` (`v1.0.0`, `curated_approved`)** |
| 参考内容 SHA-256（LF 规范化） | `7715b7e67df4c290aca557540a7b2eb4d18f8a4c54bca1ec6aef206fca63cd87` |
| `visualReferenceMode` | **`vision_images`**（非文本降级、非回退） |
| **Planning 阶段实际附带图片** | **`2` 张**（`kf-01 @ 0.9s` `960×540` `18,409 bytes` SHA-256 `b80049b8...`；`kf-03 @ 4.2s` `960×540` `38,628 bytes` SHA-256 `5a428e6c...`；合计 `57,037 bytes`） |
| **Implementing 阶段实际附带图片** | **`1` 张**（`kf-03 @ 4.2s` `960×540` `38,628 bytes` SHA-256 `5a428e6c...`） |
| Gemini `inlineData` 协议与 Token 实证 | `gemini.generate` 适配器（经 `TestQ5VisualReferenceGeminiProtocolRealAssetAttachment` 覆盖 `frontend/dist` 与 `frontend/public` 验证）将上述 JPEG 序列化为 `contents[*].parts[*].inlineData`；实际 `inputTokens` 相对无图 G0 明显增长：Planning `8,169 → 9,571`（`+1,402` tok）、Implementing `10,921 → 17,058`（`+6,137` tok） |
| PromptFootprint（紧凑度核验） | Planning：`systemChars=9,809` / `estimatedResourceTokens=2,128` / `visualRefImagesAttached=2` / `imageAttachmentBytes=57,037`；Implementing：`systemChars=5,893` / `estimatedResourceTokens=1,140` / `visualRefImagesAttached=1` / `imageAttachmentBytes=38,628`（未重演 Q3 重文本堆叠） |
| **参考资源是否真正影响作品设计** | **同对探索性比较呈正向信号（`4.857 vs 4.000`，`n=1`）**：`G1-valid` 在 6/7 维获 `5/5`、3/5 项内容诊断指标优于 `G0`，且仅属局部借鉴（`mechanicalRefCopy=partial`、无机械照搬）；同时仍存在抽象图形与洞察/拆解语义贴合度不足的问题 |

---

## 2. 执行一致性与分阶段用量对比（冻结 G0 vs 最终有效 G1）

两者均固定：`api-zeno`（`prov_0bbca7e1`）、`gemini-4-neon`（`matched`）、`gemini.generate`（`chan_17e16c63`、`timeoutMs=360000`）、`Standard + QualityLoop=ON`、`Q3=OFF`、`Q4=OFF`、`Q5 Primitives=OFF`、`M8 Approved Knowledge = 0`、`16:9 / 8s / zh / 960×540 / 24fps`，且 `servedRuntimeSha256` 3/3 逐字节完全一致（`gsap.min.js`: `3d1bea37...`、`canvloom-runtime.js`: `f52e1c2c...`、`canvloom-primitives.js`: `be356de2...`；注：命令中保留 `--allow-runtime-drift` 仅因 `motion_q0_benchmark.py` 对比的是历史 M8 基线标签 `95592a34`，已事前经维护者确认）。

| 指标 | 冻结 `G0`（第一轮 `03-b02-gemini`） | 最终有效 `G1`（`q5-final-b02-g1-visual-ref-valid`） |
| --- | --- | --- |
| 视觉参考输入 | `disabled` (`0` 图) | **`vision_images`（Planning 2 图 + Implementing 1 图）** |
| 上游模型身份 | `matched` (`gemini-4-neon`) | `matched` (`gemini-4-neon`) |
| 总调用数 / 上限 | `5 / 6` | **`4 / 6`** |
| `planning` | `10,004` tok (`35.8s`, In `8,169` / Out `1,788`) | `12,510` tok (`44.6s`, In `9,571` / Out `2,878`) |
| `implementing` | `24,990` tok (`127.5s`, In `10,921` / Out `13,991`) | `31,715` tok (`146.1s`, In `17,058` / Out `14,567`) |
| `visual-critique` (R1) | `54,501` tok (`41.5s`) | `54,661` tok (`40.7s`) |
| `visual-repair` (R1) | `70,564` tok (`108.4s`) → `reverify` `55,204` tok | 失败（`48.3s`，修复产物未过 L1 技术硬门禁 `score=40`，未知用量） |
| 合计 Token（In / Out） | `215,263`（`181,093 / 33,746`） | **`98,886`**（`79,526 / 19,137`，1 次失败修复未知用量） |
| 初稿 / 终稿渲染 | `succeeded` / 离线补渲 | **`succeeded`** / **`succeeded`**（`280,201 bytes`，SHA-256 `01a7c1ce...`） |
| QualityLoop 结局 | 选 `rev-001`（人工 `4.0→4.0` 未提升） | **`rolledBack = true`**（安全回退至 `rev-000`，**终稿=初稿已去重**） |
| 运行时原语与污染 | 7 基础原语，`q5PrimitiveContamination = false` | 5 基础原语（`drawSvgPath / splitTextReveal / maskReveal / wipeTransition / staggerCards`），`q5PrimitiveContamination = false` |
| 实际费用 | `unknown`（第一轮整体在 \$10 内） | **`unknown`**（本地单价未配置，供应商侧硬上限 ≤ \$5.00 USD，以 `api-zeno` 实际账单为准） |

---

## 3. 探索性匿名比较解盲结果（含五项额外诊断）

原始评分与密封解盲键校验：
- **原始评分归档**：[Q5-final-g1-blind-scores.csv](Q5-final-g1-blind-scores.csv)（SHA-256 `2affb6ec1cdead84231722c565a487424be7c184ce44580022ffe759d3b0cbdc`，原样归档零改动）
- **密封解盲键**：`data/motion-quality/q5-final-g1-blind-pack/unblind-key-DO-NOT-OPEN-BEFORE-SCORING.json`（SHA-256 `4515fb8d2877794a703b41fe6c20f92728db5b3d86ce3fae82cf771e5476ff4e`）
- **探索性边界说明**：历史 `G0` 作品此前已被维护者观看过，本轮属于探索性比较而非严格独立盲评；五项额外诊断独立记录，不改变历史七维评分均分计算口径。

### 3.1 七维评分与基础可用性解盲

| 匿名槽位 | 解盲组别 | 视觉参考输入 | 7 维分项（美/设/排/主/动/还/完） | 7 维均分（/5） | 重叠 / 遮挡 | 严格可用 | 维护者原始评语（原样保留） |
| --- | --- | --- | --- | ---: | --- | --- | --- |
| `FG1-Option-1` | **`G1-valid`** (`rev-000`, 终稿=初稿去重) | **`vision_images`**（Planning 2 图 + Implementing 1 图） | `5 / 4 / 5 / 5 / 5 / 5 / 5` | **`4.857`** | `none` / `none` | **`Y`** | “我认为你的图像美观度做到了，但过于抽象和你所的洞察、拆解、观察不符合 让人感觉有点奇怪” |
| `FG1-Option-2` | 冻结 **`G0`** (`03-b02-gemini`, `rev-000`) | `disabled`（0 图） | `4 / 4 / 4 / 4 / 4 / 4 / 4` | **`4.000`** | `none` / `none` | **`Y`** | “内容还是有点空洞笼统。只能说一个清晰的顺序，但起承转合来说还是相对僵硬” |

### 3.2 五项额外诊断解盲（独立记录，不计入七维均分）

| 诊断维度 | `G1-valid` (`FG1-Option-1`) | 冻结 `G0` (`FG1-Option-2`) | 变化方向 |
| --- | --- | --- | --- |
| 主题是否明确 (`clearTheme`) | **`clear`（明确）** | `partial`（一般） | 正向提升 |
| 普通观众能否理解内容 (`audienceUnderstandable`) | **`yes`（能理解）** | `partial`（部分理解） | 正向提升 |
| 信息是否具有实际价值 (`infoPracticalValue`) | **`medium`（一般）** | `low`（空洞笼统） | 正向提升 |
| 叙事是否具有合理信息递进 (`narrativeProgression`) | `partial`（一般） | `partial`（一般） | 持平（仍待 Q6 解决） |
| 是否机械复制参考案例设计 (`mechanicalRefCopy`) | `partial`（局部借鉴，无机械照搬） | `partial` | 未发生机械照搬 |

### 3.3 综合科学解读与 Q5 结项口径

1. **视觉参考机制（G1）**：在真实附带 `C02`（`ref-b02-diagram-mechanism`）2+1 张 960×540 关键帧且未发生机械照搬的前提下，`G1-valid` 在同一探索性对比对中于 7 维均分（`4.857 vs 4.000`，`+0.857`）与 3/5 项内容理解诊断指标上均优于冻结 `G0`，构成**积极的 `n=1` 探索性正向信号**；但因样本量为 `n=1` 且历史 G0 曾被观看，不足以据此默认全局开启，继续保留为 **`Experimental Opt-in`**。
2. **专业原语（G2）**：第二轮已证明契约注入正常但模型自主采用率为 `0/4`，维持 **`UNPROVEN`**，继续保留为 **`Experimental Opt-in`**。
3. **Q6 核心价值再次得到印证**：即使在 `4.857/5` 的 `G1-valid` 上，维护者仍明确指出“图像过于抽象，与所宣称的洞察/拆解/观察不符”，且叙事递进（`narrativeProgression`）仍为 `partial`，进一步验证了 [Q6-roadmap-revision-recommendations.md](Q6-roadmap-revision-recommendations.md) 中“具象概念对齐 + 受众导向叙事分镜 + 对象级局部编辑与按需 QualityLoop”的研发优先级。

---

## 4. 下一步与 Q5 结项边界

- **付费调用已永久停止**：不再扩大 Q5 付费实验，不启动 G3，不补跑 G2，不自动合并 PR #47，不提前实施 Q6。
- 全部 Q5 工程产物、三轮真实评测证据、原始人工评分及 SHA-256 索引均已归档完毕，现等待维护者与独立技术顾问做 **Q5 最终结项审查与 PR #47 合并决策**。
