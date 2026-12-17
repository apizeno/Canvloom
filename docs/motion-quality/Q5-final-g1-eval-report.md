# Canvloom Motion Agent 2.5 · Q5 最终有效 G1 视觉参考验证报告（待人工评分）

- **阶段**：Q5 最后一条真实视觉参考验证（`B02-01` · `gemini-4-neon` · `Standard` · `G1`）
- **固定评测 HEAD SHA**：`ffb54b9801d8383f7c5c53004d941dc0bc4266a5`（[Draft PR #47](https://github.com/apizeno/Canvloom/pull/47)，5/5 GitHub CI Run `#49763930598` 全部通过）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动）
- **证据索引**：[Q5-final-g1-eval-index.json](Q5-final-g1-eval-index.json) · 冻结 G0 索引：[Q5-round1-model-eval-index.json](Q5-round1-model-eval-index.json)
- **当前状态**：
  - **唯一授权样本执行**：**`COMPLETED`**（耗时 `5m16s`，`4 / 6` 次调用，`98,886` 已计量 tokens，费用保持 `unknown` / 供应商侧硬上限 ≤ \$5.00 USD；**已立即永久停止 Q5 全部付费调用**，不扩大实验，不启动 G3，不补跑 G2）
  - **视觉参考真实附带验证**：**`PASS`**（`visualReferenceMode = vision_images`，Planning 附带 `2` 张、Implementing 附带 `1` 张经磁盘 SHA-256 核验的 `C02` 960×540 JPEG 关键帧）
  - **人工质量增益判定**：**`PENDING HUMAN REVIEW`**（不得仅凭参考图已发送就宣称产生质量收益，实际设计影响与质量结论须以维护者人工评分及独立技术顾问最终复审为准）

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
| **参考资源是否真正影响作品设计** | **待人工盲评核实**（仅确认模型在 Planning 与 Implementing 阶段均真实收到了参考关键帧，绝不据此预设正向质量收益） |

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

## 3. 探索性匿名比较工作台（含五项额外诊断）

- **浏览器访问地址**：http://127.0.0.1:8768/index.html
- **工作台文件**：`data/motion-quality/q5-final-g1-blind-pack/index.html`
- **密封解盲键（评分前禁止打开）**：`data/motion-quality/q5-final-g1-blind-pack/unblind-key-DO-NOT-OPEN-BEFORE-SCORING.json`
- **包含内容**：
  - 将冻结 `G0` 初稿与最终有效 `G1` 初稿随机匿名排列为 `FG1-Option-1` 与 `FG1-Option-2`（`G1` 终稿因 `rolledBack=true` 与初稿完全一致，按规则严格去重）。
  - 保留原七维 1～5 分评分体系（计分口径不变）+ 文字重叠 / 元素遮挡 / 严格可用性 / 成对偏好 + **五项额外诊断项**（主题是否明确、普通观众能否理解内容、信息是否具有实际价值、叙事是否具有合理信息递进、是否机械复制参考案例设计）。
  - 页面已醒目注明维护者此前观看过历史 G0，本轮属于探索性比较。

---

## 4. 下一步与 Q5 结项边界

- **付费调用已永久停止**：无论本轮人工评分结果如何，不再扩大 Q5 付费实验，不启动 G3，不补跑 G2，不自动合并 PR #47，不提前实施 Q6。
- 等待维护者完成最后一次人工评分并导出评分文件，随后解盲提交独立技术顾问做 Q5 最终结项审查。
