# Canvloom 模板选择契约（T3 零付费工程阶段）

> **权威实现**：`internal/motion/templates/selector.go`、`POST /api/v1/motion/templates/select`
> **适用范围**：Template-First AI Motion Studio — Phase T3（零付费确定性契约与 Mock 回放；真实模型接入尚未授权）
> **安全红线**：选择结果只能引用 `TemplateRegistry` 中已注册模板；未知模板 ID、原始 HTML/CSS/GSAP 覆盖与跨槽位素材复用一律拒绝。

---

## 1. 已注册合法模板集合

当前 `TemplateRegistry` 仅允许选择以下 2 个经注册与验证的精品模板：

| `templateId` | 版本 | 类别 | 支持画幅 | 允许视觉槽位 |
| --- | --- | --- | --- | --- |
| `tpl-newyear-code-rain-fireworks` | `1.0.0-t1` | 跨年科技烟花短片 | `16:9`, `9:16` | 仅 `logoUrl` |
| `tpl-seaside-birthday-postcard` | `1.0.0-t1` | 海边生日明信片 | `16:9`, `9:16` | 仅 `photoUrl`（独立生日照片槽位） |

任何未在 `TemplateRegistry` 注册的 `templateId` 必须返回 `accepted=false`、`fallbackUsed=true`、`validationIssues` 含 `unknown_template_id`（API 返回 HTTP `422`），绝不执行未知模板。

---

## 2. 结构化选择请求与响应契约

### 2.1 输入（`TemplateSelectionRequest`）

- `prompt`：用户创作意图文本
- `preferredTemplateId`：显式指定已注册模板 ID（可选）
- `templateVersion`：期望模板版本（可选，与注册版本不兼容时记录 `incompatible_template_version`）
- `aspectRatio` / `palette` / `seed` / `fieldValues` / `keywords` / `assetBindings` / `audioBindings`
- `mockProposalJson`：T3 零付费回放用固定 JSON 提案（不触发任何 LLM 调用）
- `strictMode`：严格模式下，校验错误直接置 `accepted=false` 并返回 HTTP `422`

### 2.2 输出（`TemplateSelectionResult`）

- `accepted` (`bool`)：是否通过全部契约门禁
- `templateId` / `templateVersion` / `confidence` / `reason`
- `fieldValues` / `keywords` / `assetBindings` / `audioBindings`
- `fallbackUsed` (`bool`)：是否发生任何降级、截断或回退（前端不得伪装为无降级成功）
- `validationIssues[]`：结构化诊断列表（`code`, `field`, `severity`, `message`, `action`）
- `lockedConstraints`：模板不可变锁定约束（场景数、场景 ID、Strict CSP、`sandbox="allow-scripts"`、禁止外网）
- `selectorMode`：`deterministic_keyword_matcher` | `deterministic_mock_replay` | `fallback_default`
- `modelCalls`：T3 零付费阶段恒为 `0`

---

## 3. 选择优先级与拒绝/回退策略

选择优先级严格按以下顺序执行（已纳入单元测试、API 集成测试与真实浏览器 E2E 回归）：

1. **用户显式选择的已注册模板**（`preferredTemplateId` → `selectorMode="explicit_user_selection"`），绝不被低置信度关键词或冲突提示词静默替换；
2. **合法的固定 Mock Proposal**（`mockProposalJson` → `selectorMode="deterministic_mock_replay"`）；
3. **确定性关键词匹配**（`selectorMode="deterministic_keyword_matcher"`）；
4. **安全默认模板**（`selectorMode="fallback_default"`，显式置 `fallbackUsed=true` 并记录 `ambiguous_template_intent`）。

### 拒绝与回退规则

1. **JSON 无法解析** → `invalid_selection_json`，`fallbackUsed=true`（`strictMode=true` 时拒绝）。
2. **携带 `rawHtml` / `rawCss` / `rawGsap` / `unknownObjectBindings`** → `raw_layout_override_forbidden`，强制拒绝。
3. **未知模板 ID** → `unknown_template_id`，拒绝执行并回退到安全默认状态。
4. **模板版本不兼容** → `incompatible_template_version`。
5. **跨槽位资产复用**（如在海边模板传 `logoUrl`、新年模板传 `photoUrl`）→ `invalid_asset_slot_reuse`，强制剔除。
6. **更优版本保护**（`ShouldPreserveBetterVersion`）：失败、被拒或降级候选不得覆盖已有的高分已验证版本。

### MotionStudio 生产调用链接入

MotionStudio 实验性模板入口已统一接入 `selectMotionTemplateApi`（`POST /api/v1/motion/templates/select`）→ `buildInstantiatePayloadFromSelection` → `instantiateMotionTemplateApi`（`POST /api/v1/motion/templates/instantiate`），不再绕过选择契约直接实例化；其中「按提示词确定性匹配模板」按钮通过 `buildPromptSelectionAssetBindings` 将当前已上传的 `logoAsset` 与 `birthdayPhotoAsset` 纳入 `/templates/select`，由后端选择器仅保留最终模板适用的槽位（新年保留 `logoUrl`、海边生日保留 `photoUrl`）并对跨模板被剔除槽位记录结构化 `warning`（`invalid_asset_slot_reuse`）；前端面板 `motion-t3-selection-status` 与 `motion-t3-fallback-badge` 始终如实展示 `templateId`、`templateVersion`、`selectorMode`、`modelCalls=0`、`fallbackUsed`、`validationIssues` 与 `degradedReasons`。
