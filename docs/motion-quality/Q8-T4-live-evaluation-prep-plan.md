# Canvloom Q8-T4 真实模型评测准备方案与冻结配置

> **阶段定位**：Template-First AI Motion Studio — Phase T4 真实模型评测准备（**仅零付费准备，尚未授权启动真实付费调用**）
> **基线提交**：T3 `405608f00b9433260736e8b522e3c4194bcea203`（分支 `antigravity/motion-q8-integration`，Draft PR #51 保持 `OPEN / DRAFT`）
> **产品版本**：`VERSION = 0.5.0`（未变更）
> **默认策略**：`Static Compatibility`（Q3～Q7、视觉质量诊断与实验模板继续默认关闭）
> **历史结论保持原样**：`Q8.4 = NOT_ACHIEVED`、`artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL`（Q8-M4 盲评 `1.85/5`、商用率 `0/4`）。

---

## 1. 只读模型与供应商核验结果（0 真实请求）

通过只读查询本地 SQLite（`data/canvloom.db`，不发送任何网络请求，不暴露 API Key 或私有 URL）核验当前已配置路由：

| 角色 | 模型 ID (`provider_model_id`) | 内部模型 ID | 供应商 ID（脱敏） | 通道 ID / 协议 | 超时 | 本地登记价格 | 账户预算上限 | 模板字段约束支持 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **主文本模型** | `gemini-4-neon` | `mdl_c64e34ac-...` | `prov_0bbca7e1-...` (`api-zeno`) | `chan_17e16c63-...` / `gemini.generate` | `360000ms` | `unknown`（DB 为 `0.0` 未配置，严禁写 `0`） | `unknown`（由上游控制台限额，本地只读不可见） | 支持结构化 JSON 约束（待 T4 实测验证遵循率） |
| **备用/跨协议文本模型** | `gpt-6.2-sol` | `mdl_83ba6978-...` / `mdl_9994817a-...` | `prov_0bbca7e1-...` / `prov_84a6b2df-...` (`api-zeno`) | `openai.chat` (`120000ms`) / `openai.responses` (`360000ms`) | `120000–360000ms` | `unknown`（DB 为 `0.0` 未配置，严禁写 `0`） | `unknown`（上游控制台限额） | 支持结构化 JSON 约束（待 T4 实测验证遵循率） |
| **图像模型（T4 禁用）** | `gpt-image-2` | `mdl_47c985b7-...` | `prov_0bbca7e1-...` (`api-zeno`) | `chan_c989dec5-...` / `openai.images.generate` | `120000ms` | `unknown` | `unknown` | **T4 默认 `maxImageCalls=0` 禁用**（另行批准方记 `+1`） |

> **注**：当前本地数据库仅记录了两份 `api-zeno` 聚合网关配置（对应 `gemini.generate` 与 `openai.chat` / `openai.responses` 两种不同协议通道）。如维护者要求 G4 使用物理独立的第二家上游供应商，须在正式批准指令中补充指定。

---

## 2. 八样本受控评测矩阵（`Q8-T4-eval-manifest.json`）

统一固定参数：`16:9`、`8s`、`24fps`、`960×540`、中文、固定随机种子、共享任务提示词、统一 FFmpeg/FFprobe 导出与同一匿名盲评量表。

| 组别 | 样本 ID | 盲评编号（解盲前隐藏组别） | 方案配置 | 模型 / 协议 | 文本调用上限 | 图像调用上限 | 固定 Seed |
| --- | --- | --- | --- | --- | --- | --- | --- |
| **G1 输入增强消融 (3)** | `T4-G1-01` | `T4-C01` | 纯文本模板基线（`Static Compatibility` + 模板基线） | `gemini-4-neon` / `gemini.generate` | `2` | `0` | `20270401` |
| **G1 输入增强消融 (3)** | `T4-G1-02` | `T4-C02` | 显式 Recipe 模板 | `gemini-4-neon` / `gemini.generate` | `2` | `0` | `20270402` |
| **G1 输入增强消融 (3)** | `T4-G1-03` | `T4-C03` | Pro + 冻结 `reference_only` 样稿（零新增生图） | `gemini-4-neon` / `gemini.generate` | `2` | `0` | `20270403` |
| **G2 真三维复验 (2)** | `T4-G2-01` | `T4-C04` | 2D 模板基线 | `gemini-4-neon` / `gemini.generate` | `2` | `0` | `20270404` |
| **G2 真三维复验 (2)** | `T4-G2-02` | `T4-C05` | Three.js + 真实 Blender GLB（复用已冻结本地 GLB） | `gemini-4-neon` / `gemini.generate` | `2` | `0` | `20270405` |
| **G3 QualityLoop 复验 (1)** | `T4-G3-01` | `T4-C06` | Standard + 最多 1 轮定向修复 | `gemini-4-neon` / `gemini.generate` | `4` | `0` | `20270406` |
| **G4 跨协议对照 (2)** | `T4-G4-01` | `T4-C07` | 第二协议/供应商基线 | `gpt-6.2-sol` / `openai.responses` | `2` | `0` | `20270407` |
| **G4 跨协议对照 (2)** | `T4-G4-02` | `T4-C08` | 第二协议/供应商 + 显式 Recipe 模板 | `gpt-6.2-sol` / `openai.responses` | `2` | `0` | `20270408` |
| **合计** | **8 条** | **`T4-C01`..`T4-C08`** | — | — | **`<= 18`（硬上限）** | **`0`（硬上限）** | — |

---

## 3. 预算硬上限与四维调用账本规范

- **文本模型调用硬上限**：`<= 18` 次；任意样本导致累计调用逼近上限时立即停止新增样本，严禁静默扩容。
- **图像模型调用硬上限**：`0` 次；如维护者另行书面批准单次真实生图，必须单独记录为 `+1` 并在账本单列。
- **费用口径**：单价无法确认时一律写入 `"unknown"`，严禁填写虚假 `0`。
- **四阶段调用区分**：每个样本在 `run_manifest.json` 中必须独立记录：
  1. `localAttempts`（本地发起尝试次数）
  2. `providerReceived`（上游供应商实际接收次数）
  3. `modelInferences`（实际产生模型推理次数）
  4. `actualCostUsd`（实际费用，未知填 `"unknown"`）
- **产物完整性字段**：每个样本强制记录 `videoSha256`、`keyframeSha256s`、`tokensInput`、`tokensOutput`、`tokensTotal`、`httpStatus`、`exportEvidenceStatus` 与 `degradedReasons`。

---

## 4. 评测停止条件（满足任一条立即中止）

1. 累计文本调用达到 `18` 次硬上限；
2. 出现任何未授权图像模型调用（`imageCalls > 0` 且无维护者书面 `+1` 授权）；
3. 出现调用账本或 Token 统计无法追踪；
4. 连续 2 条样本无法导出有效 MP4；
5. 有效成片率低于预设最低阈值（`50%`，即已执行 >=4 条且有效成片不足半数）；
6. 供应商协议不兼容导致结构化解析持续失败；
7. 盲评工作台泄露实验组、模型、供应商或模板身份（无法保持匿名）；
8. 生产代码出现任何安全回归（CSP/沙盒/SSRF/资产治理）；
9. 任意样本绕过模板治理、Strict CSP 或资产授权门禁。

---

## 5. 回退与失败样本处理规范

- 失败样本不得静默删除、重试扩编或从总样本数中剔除；必须如实写入 `run_manifest.json`（保留真实失败阶段、HTTP 状态、错误码、已消耗调用与 Token）。
- 失败或降级候选不得覆盖已有更优版本（遵循 `ShouldPreserveBetterVersion`）。
- 导出阶段继续强制执行 FFprobe 落盘前 fail-closed 门禁与三方 `audio_sha256_mismatch` 门禁。

---

## 6. 独立盲评工作台入口与匿名保障

复用并扩展现有 `scripts/motion_review_workbench.py`，新增独立 **Tab 9（`Q8-T4 盲评对照`）**：

- **启动命令**：`python scripts/motion_review_workbench.py --port 8765 --t4-batch-id q8-t4-live-pending`
- **独立持久化路径**：`data/motion-quality/<t4-batch-id>/q8-t4-blind-scores.json`（绝不触碰或覆盖 Q0～Q8 历史冻结评分 JSON）
- **匿名纪律**：盲评完成前界面仅显示匿名编号 `T4-C01`..`T4-C08` 及 `Set-1..Set-4`，严格隐藏实验组/对照组、模型、供应商与模板启用状态。
- **必备能力**：多视频并排、同步播放/暂停/进度 seek、五维交互打分（1～5）、商业可用性判定、文字评价、本地 JSON 自动持久化、一键「复制评分汇总」、独立「导出评分 JSON」下载按钮。
