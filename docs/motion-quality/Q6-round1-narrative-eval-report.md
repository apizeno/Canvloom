# Canvloom Q6 · 第一轮叙事导演受控真实评测初步事实报告

> [!NOTE]
> 本文档仅记录第一轮 4 样本受控真实评测的客观执行事实、配置、资源消耗与产物哈希，**不提前宣称任何主观质量提升**。最终质量结论完全以维护者匿名人工盲评与独立技术顾问分析为准。

---

## 1. 实验固定配置与执行纪律

| 项目 | 实际锁定值 |
| --- | --- |
| **固定评测提交 SHA** | `b3f03145282e7b7415eb8fafa138fd07c87a3120`（`dirty=false`，`VERSION=0.5.0`） |
| **可信运行时 SHA-256** | `1ebc6860cacd85c2858faf6f94473e8bb29116806b6182af4fce0264503b871f`（`canvloom-runtime.js`） |
| **模型与原生协议** | `gemini-4-neon` · `gemini.generate`（同供应商、同原生通道） |
| **生成模式与规格** | `standard` · `16:9` · `8s` · `zh` |
| **唯一实验变量** | `NarrativeDirector`（`OFF` vs `ON`） |
| **其余全部关闭项** | Q3 TaskRouting `OFF`、Q4 CreativeDesign `OFF`、Q5 VisualReferences `OFF`、Q5 Primitives `OFF`、MotionSpec V2 `OFF`、LocalPatch `OFF`、QualityLoop V2 `OFF`、QualityLoop `OFF` |
| **交叉执行顺序** | `B02-OFF` → `B02-ON` → `F01-ON` → `F01-OFF` |
| **任务提示词来源** | `B02` 使用 `docs/benchmarks/motion_q0.json` 原始冻结正式任务（`ink-knowledge`）；`F01` 使用冻结无文字非线性抽象提示词（OFF/ON 完全一致） |
| **实际总调用次数** | **8 次**（硬上限 12 次，0 次重试，0 次失败） |
| **供应商侧费用** | `unknown`（本地未配置单价，受供应商侧 \$2.50 USD 预算上限约束，以供应商账单为准） |

---

## 2. 四样本执行结果、有效开关与资源消耗

| 样本 ID | 任务 | 实际有效 `q6Flags`（ND / V2 / Patch / QL2） | 状态 & 技术门禁 | 模型 & 协议 | 调用数 | 耗时 (ms) | Input / Output / Total Tokens | 费用 |
| --- | --- | --- | --- | --- | ---: | ---: | --- | --- |
| `B02-OFF` | 冻结 `B02` | `false / false / false / false` | `succeeded` / `PASS` | `gemini-4-neon` / `gemini.generate` | `2` | `162,497` | `19,440 / 15,521 / 35,047` | `unknown` |
| `B02-ON` | 冻结 `B02` | **`true`** `/ false / false / false` | `succeeded` / `PASS` | `gemini-4-neon` / `gemini.generate` | `2` | `192,226` | `29,961 / 21,099 / 51,189` | `unknown` |
| `F01-ON` | 冻结 `F01` | **`true`** `/ false / false / false` | `succeeded` / `PASS` | `gemini-4-neon` / `gemini.generate` | `2` | `108,337` | `30,123 / 17,893 / 48,069` | `unknown` |
| `F01-OFF` | 冻结 `F01` | `false / false / false / false` | `succeeded` / `PASS` | `gemini-4-neon` / `gemini.generate` | `2` | `134,983` | `13,041 / 24,060 / 37,235` | `unknown` |
| **合计** | 4 样本 | 仅 `NarrativeDirector` 变化 | **4/4 成功** | 100% 一致 | **8** | `598,043` | **`92,565 / 78,573 / 171,540`** | `unknown` |

---

## 3. 叙事大纲与客观结构事实

1. **`B02-OFF`（对照组）**：
   - `spec.title`：`纸墨新知：极简大字排印科普开场`；`spec.narrative`：`null`；
   - 规划与实现共 `35,047` tokens，HTML 可见文本长度 `335` 字符。
2. **`B02-ON`（叙事导演组）**：
   - `spec.title`：`纸墨格物：极简知识科普开场`；
   - 实际生成完整 `narrative` 结构：`contentCategory="explainer_science"`、`narrativeMode="progressive_explanation"`、`audience="普通大众观众"`、`audienceKnowledgeLevel="general"`、`communicationPurpose="inform_mechanism"`；
   - `coreThesis`：`高质量知识科普的本质是『信息降噪与因果连缀』：把零散表象过滤为关键事实，再串联为『现象—机制—规律』的可迁移认知结构。`；
   - 生成 3 项通俗术语类比（`信息降噪`、`因果脉络`、`认知定稿`）、1 项 `conceptual_illustration` 事实边界声明（`externalFactChecked=false`）及明确区分的 `userConstraints` 与 `directorInferences`；
   - 规划与实现共 `51,189` tokens（较 OFF 增加约 `16,142` tokens），HTML 可见文本长度 `369` 字符。
3. **`F01-ON`（自由艺术无文字保护测试 · 叙事导演组）**：
   - `spec.title`：`深蓝夜幕·流金折光`；
   - 实际生成 `narrative` 自动识别为：`contentCategory="abstract_visual"`、`narrativeMode="pure_visual"`、`communicationPurpose="aesthetic_exploration"`、`allowMultiTheme=true`、`allowTextless=true`，并将 `textless=true` 锁定在 `userConstraints` 中；
   - **客观 DOM 文本检查**：去除 `<script>` / `<style>` / `<title>` 后，**HTML 画面可见文本字符数为 `0`**（未擅自增加任何文字、标题或科普模板）。
4. **`F01-OFF`（自由艺术对照组）**：
   - `spec.title`：`夜幕流金：无字抽象呼吸光影`；`spec.narrative`：`null`；
   - 规划与实现共 `37,235` tokens（`F01-ON` 为 `48,069` tokens，耗时 `108.3s` 较 `F01-OFF` 的 `135.0s` 更短）。

---

## 4. 完整产物哈希与盲评工作台路径（本地 `data/`，已纳入 `.gitignore`）

| 样本 ID | HTML SHA-256（前 16 位） | Spec SHA-256（前 16 位） | MP4 SHA-256（前 16 位） | MP4 规格与体积 |
| --- | --- | --- | --- | --- |
| `B02-OFF` | `cf4e132996eb614b` | `676752bda1a7479c` | `d2a43c396c1ba3e6` | H.264 `960×540`, `8.0s` (`96` 帧), `22,690 bytes` |
| `B02-ON` | `72c0e26e2a04d36b` | `71c31673832aa251` | `4741de78f8736e88` | H.264 `960×540`, `8.0s` (`96` 帧), `24,341 bytes` |
| `F01-ON` | `c621e8935ac4975e` | `6e08fc804329419e` | `c6cb389edd2f3351` | H.264 `960×540`, `8.0s` (`96` 帧), `40,140 bytes` |
| `F01-OFF` | `cf9ca47ecc169221` | `eae4549d26dc3cdb` | `8466157c79c19c0b` | H.264 `960×540`, `8.0s` (`96` 帧), `29,633 bytes` |

- **匿名浏览器盲评工作台**：`data/motion-quality/q6-round1-narrative-eval/blind-review-workbench.html`（内置 4 条匿名 MP4 播放器、24 张关键帧画廊、历史七维评分、B02 6 项科普专项诊断、F01 4 项无文字自由创作保护诊断及 JSON 导出）
- **独立解盲文件**：`data/motion-quality/q6-round1-narrative-eval/unblind-key.json`（与盲评界面完全隔离）
- **完整执行汇总**：`data/motion-quality/q6-round1-narrative-eval/summary.json`

---

## 5. 当前状态

- 已立即停止所有付费模型调用（累计 8/12 次）。
- 等待维护者打开本地匿名盲评工作台完成打分与原始评语导出，再由独立技术顾问解盲分析。
