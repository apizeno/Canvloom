# Canvloom 真实 AI 参数化零付费工程实施与验收报告

> **对应正式路线图任务**：`Canvloom_Product_Development_Roadmap.md` 第 3 步「真实 AI 参数化」及 `Canvloom_Template_First_AI_Motion_Studio_Roadmap.md` T3 真实模型接入延伸（内部工作编号 `RAI-E0`～`RAI-E6`，不新增正式产品阶段编号）
> **开发基线（`main`）**：`9377c6350dd3590368e8a6b8fafd26ce3789da00`（PR #54 已合并，合并后 CI Run `53306260414` 5/5 全绿）
> **研发分支**：`antigravity/motion-real-ai-parameterization`
> **产品版本**：`0.5.0`（保持不变，无 Tag / 无 Release）
> **默认运行策略**：`Static Compatibility`（真实 AI 参数化及 Q3～Q7 实验能力均默认关闭）
> **真实外部模型调用**：`0` 次（新增直接费用 `$0`）

---

## 1. 状态总览与诚实边界声明

| 维度 | 状态 | 说明 |
|---|---|---|
| `engineeringStatus` | **`PASS`** | 后端调用链、严格 Schema 解析、事实保护、T8-B 槽位适配、资产治理与前端集成全部完成并通过回归 |
| `providerIntegrationStatus` | **`VERIFIED_WITH_LOCAL_HTTP_MOCK`** | 经真实 BYOK 路由与 `openai.chat` 协议适配器连接隔离本地 HTTP 模拟供应商完成端到端契约验证 |
| `parameterizationContractStatus` | **`PASS`** | 权威 Schema、严格 JSON 解析、用户锁定/清空保护、商业事实拦截与负向安全矩阵全部通过 |
| `productionIntegrationStatus` | **`PASS`** | 真实 Motion Studio UI → 确认 → 实例化 → 7 镜头运行时探针 → `/patch/verify` → Local Patch → Undo → 项目恢复 → 双规格 1080p30 MP4 导出闭环通过 |
| 真实外部大模型参数化效果 / 准确率 / 泛化能力 | **`NOT_RUN / NOT_VERIFIED`** | 本轮严格 0 次真实外部模型调用，模拟供应商预设响应不构成真实模型能力评测 |
| 新样本人工艺术质量（AI 参数化成片） | **`NOT_EVALUATED`** | 未进行新一轮人工盲评，不自动继承 T8-B Stage 4 的 5.00/5 人工结论 |
| 完整有声商业质量 | **`NOT_EVALUATED`** | 仍为静音视觉版，音频专项未启动 |

**永久保留的历史冻结结论（一字未改）**：
`Q8.4 = NOT_ACHIEVED`、`artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL`、T4 单样本探索信号未证明普遍收益、T5 `FAIL`（2.75/5, 0/7）、T6-B0 `FAIL`（1.61/5）、双用户 HTML 模板程序化音频 `AUDIO_QUALITY_FAIL / ENGINEERING_ONLY`（2/5）、C3 真实自主 GLB `NOT_VERIFIED`、T7 v3.1 `NOT_RUN / PENDING_REVIEW`、T8-B 音频 `NOT_EVALUATED`、T8-B 真实复杂背景摄影图泛化 `NOT_VERIFIED`、历史未知费用 `unknown/null`。

---

## 2. RAI-E0 源码接管审计表

| 审计项 | 当前基线事实 | 本轮处理策略 |
|---|---|---|
| 已存在能力 | `TemplateRegistry`、`SelectAndValidateTemplate`（零付费关键词/Mock）、`InstantiateMotionTemplate`（`pending_runtime_verification`）、`verifyTemplateImageAssetGovernance`、`h.routing.Resolve`、`h.invokeTextProtocol`、`h.lookupModelPricing`、`ProductLaunchTemplatePanel` | 全部直接复用，零重复建设 |
| 真实 AI 接入所缺能力 | 缺少独立默认关闭的真实模型参数化薄层入口、单次调用硬上限与未知计价拒绝门禁、严格 JSON 重复 key/注入拦截解析器、显式字段状态机（`user_input` / `user_cleared` / `unset` / `allow_ai_override`）、确定性商业事实守卫及前端防迟到覆盖交互 | 新增 `internal/motion/templates/ai_parameterize.go` 与 `internal/api/motion_template_ai.go` 薄层适配，在 `ProductLaunchTemplatePanel.tsx` 集成可选开关 |
| 兼容与适配问题 | (1) `selector.go` 对产品发布模板卖点误套 5×16 `Keywords` 且未校验 `assetMode` 枚举；(2) `templateSlotMapping.ts` 将空数组 `keywords: []` 转为 `undefined`；(3) `ProductLaunchTemplatePanel.tsx` 从 `layered_hardware` 切回 `single_image` 会残留 SOLIS A1 演示文案 | 全部精准修复并补齐回归测试；保持历史模板 5×16 语义不变 |
| 视觉引擎保护 | `frontend/public/motion/templates/product_launch_v1/engine.js`（LF SHA-256: `cbb9f0633ab0fff496d9389475f1e895d02523e51fc155cc62b2628c7fa6ea87`） | **零修改**，哈希完整保持不变 |
| 非本轮范围 | 真实外部模型付费评测、多模板自动推荐、重写 HTML 模板、Local AI Runtime L1、M9、音频专项、高级 AI 三维 | 严格排除，未触碰 |

---

## 3. 生产调用链与架构设计（RAI-E1 ～ RAI-E4）

### 3.1 真实生产调用链

```text
用户显式选择 tpl-product-launch-showcase 并开启「AI 智能填参（可选）」
  → 前端发送 POST /api/v1/motion/templates/parameterize
    (enableAiParameterization=true, confirmModelCall=true, routeMode="manual", providerId, channelId, model, fieldStates, authorizedAssetBindings)
  → 后端门禁检查（默认关闭 / 显式确认 / 显式模板 / 并发 requestId 去重 / 显式手动模型）
  → SQLite 严格素材治理前置验证（verifyTemplateImageAssetGovernance，0 模型调用前 fail-closed）
  → 复用 h.routing.Resolve 解析既有 BYOK 供应商渠道与文本协议
  → 从权威 TemplateSpec 动态生成受控结构化 Prompt，执行 Token/超时/未知计价费用硬上限校验
  → 复用 h.invokeTextProtocol 执行 EXACTLY 1 次文本模型调用（0 自动重试，0 图像/视频/音频调用，0 自动修复重调）
  → ParseStrictAIParameterProposal 严格 JSON 解析（拒绝对重复 key / 多对象 / 未知或注入字段 / HTML/CSS/JS/GSAP/URL/Base64）
  → ReconcileAIParameterProposal（用户锁定/清空优先 + 商业事实/SOLIS A1 演示泄漏确定性拦截 + 3×28 卖点约束）
  → 返回 AIParameterizationResult（requiresUserConfirmation=true, runtimeVerified=false）+ 完整 Ledger
  → 前端检验请求序号与表单修订号（丢弃迟到响应），将建议填入表单供用户审阅与修改
  → 用户主动点击「生成产品发布预览」→ 既有 POST /api/v1/motion/templates/instantiate
  → 既有沙箱渲染 → 真实 7 镜头探针 → /patch/verify → Local Patch → Undo → 项目保存 → MP4 导出
```

### 3.2 模型调用与预算治理参数

- 单次参数化文本调用硬上限：`1` 次；自动重试：`0` 次；图像/视频/音频调用：`0` 次；非法 JSON 修复重调：`0` 次。
- `AIParamMaxPromptRunes = 1500`、`AIParamMaxOutputTokens = 700`、`AIParamDefaultTotalTokens = 4000`、`AIParamMaxResponseBytes = 32KB`、`AIParamDefaultTimeoutSec = 30s`（上限 `45s`）。
- 未知计价保护：当 `maxCostUsd` 已设置而模型单价未知时，直接返回 `422 unknown_model_pricing_cannot_enforce_cost_cap` 拒绝调用；未知费用永不写为 `0`；本地回环模拟供应商调用独立记为 `executionMode: "local_http_mock_provider"`、`simulatedProviderRequests: 1`、`realTextCalls: 0`、`estimatedCostUsd: null`、`actualCostUsd: null`。

---

## 4. 自动化测试与完整双规格 1080p30 MP4 验证（RAI-E5）

### 4.1 后端与前端测试覆盖

1. **Go 严格协议与权威协调单测**（`internal/motion/templates/ai_parameterize_test.go`）：23 项子测试全通过，覆盖合法 JSON / 单层 ` ```json ` 包装、重复 key、多对象、未知字段、类型错误、HTML/CSS/JS/GSAP/URL/Base64/预算越权注入、超长响应、用户锁定与清空保护、商业事实/SOLIS A1 泄漏拦截、T8-B 3×28 卖点与 `assetMode` 枚举校验。
2. **Go 本地 HTTP 模拟供应商真实协议 API 测试**（`internal/api/motion_real_ai_parameterization_test.go`）：真实 `httptest.NewServer` + SQLite + `provider`/`model`/`router` + `openai.ChatAdapter` 全通过，覆盖端到端 1 次调用、同名不同 ID 资产精准绑定、AI 与手动路径实例化完全等价（`htmlSha256` / `specSha256` 一致）、默认关闭 `403`、缺确认 `400`、缺模型 `400`、禁止静默 `auto` `400`、未知计价拒 `maxCostUsd` `422`、Token 超限 `422`、上游 `401/429/500/EOF/截断/非法JSON/模型不匹配` 均严格 `1` 次调用 `0` 重试、并发重复 `requestId` `409`、用户取消 `context.Canceled`，以及 9 项素材治理负向矩阵（全部在调用模型前 `422` 拦截、`0` 次上游调用）。
3. **真实 Motion Studio Chromium E2E**（`scripts/test_real_ai_parameterization_e2e.py`，已纳入 `.github/workflows/ci.yml` `browser-e2e`）：覆盖默认关闭、双模式切换无残留、透明 PNG 上传、UI 触发 AI 填参（模拟供应商实收 1 次请求）、虚构 `48dB` 拦截、禁止自动实例化、用户改稿确认实例化、7 镜头真实探针、`/patch/verify` (`runtimeVerified=true`)、单项及全部卖点清空、Undo 精确还原、项目保存重载、迟到响应不覆盖人工编辑、以及 AI 500 故障后手动路径继续可用。

### 4.2 本地完整 13 秒双规格 1080p30 生产成片技术验证

产物独立保存在本地未跟踪目录 `data/motion-quality/real-ai-parameterization-engineering/`（不进入 Git）：

| 成片 | 分辨率 / 帧率 / 时长 / 编码 | 总帧数 / 异常空白帧 | 首帧方差 / 最小方差 | 透明图/非透明图模式 | 完整 SHA-256 |
|---|---|---|---|---|---|
| `ai_param_9x16_transparent.mp4` | `1080×1920` (9:16) · `30fps` · `13.0s` · `h264` | `390` / `0` | `263.08` / `241.59` | `transparencyDetected=true` (`fallbackFrameMode=none`) | `31785cd6aadbade43fb485c1cf8261d0ac77f44ea15c94f4d6f6d8373a3184db` |
| `ai_param_16x9_opaque.mp4` | `1920×1080` (16:9) · `30fps` · `13.0s` · `h264` | `390` / `0` | `269.70` / `212.46` | `transparencyDetected=false` (`fallbackFrameMode=studio_framed_card`) | `16ca6f590cd2110101dd2bfc3b27a04f95a3beacd04d924459ec5412dc328398` |

- **AI 路径 vs 手动填参路径等价性**：相同最终确认参数、素材、画幅、seed、引擎版本下，`htmlSha256`、`specSha256`、`ResolvedParams` 与 `engine.js` LF SHA-256（`cbb9f0633ab0fff496d9389475f1e895d02523e51fc155cc62b2628c7fa6ea87`）完全一致。
- **CI vs 本地测试覆盖差异**：CI `browser-e2e` 运行 `python scripts/test_real_ai_parameterization_e2e.py`（完整真实 UI 20 步 + 7 镜头探针 + Local Patch + Undo + 持久化 + 迟到/500 保护，约 10 秒）；两条 390 帧原生 1080p30 完整 MP4 渲染与全帧解码在本地通过 `--full-export` 执行并记录完整 SHA-256 证据。

---

## 5. 后续小规模真实模型评测计划（待维护者另行批准，本轮未执行）

| 项目 | 建议受控方案（待批准，禁止自动执行） |
|---|---|
| 三组受控对照 | `CTRL`（人工填参精品模板） vs `DET`（既有确定性 T3 参数化） vs `AI`（真实大模型单次结构化参数化）；同需求、同模板、同产品图、同画幅、同 seed、同引擎与导出规格 |
| 待批准模型与渠道 | 由维护者指定 1～2 个主流文本模型及 BYOK 渠道（不继承 T4 历史预算） |
| 样本规模与调用上限 | 建议 6～8 个产品简报样本（覆盖中/英、16:9/9:16、1/3/0 卖点、易诱导虚构规格场景）；每样本硬上限 `1` 次文本调用、总调用上限 `<= 16` 次、单次 `maxOutputTokens <= 700`、明确维护者批准的美元费用硬上限 |
| 核心观测指标 | 需求理解准确率、参数合规率、用户事实保留率、虚构商业事实发生率、用户修正次数、首次成片率、成片耗时、实际 Token/费用及人工视觉质量 |
| 盲评与停止条件 | 复用 `scripts/motion_review_workbench.py` 独立新批次盲评；若连续 2 次上游异常、费用接近上限或出现安全越权则立即停止 |
