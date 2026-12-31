# Canvloom 模板优先 AI 动效工作室 · T3 零付费工程验收报告

> **阶段定位**：Template-First AI Motion Studio — Phase T3（模板选择契约、模板参数化契约、海边生日独立照片槽位与音频计划 SHA-256 绑定强化）
> **适用分支**：`antigravity/motion-q8-integration`（Draft PR #51，保持 `OPEN / DRAFT`）
> **基线提交**：T2 `b778c4b1147ba491d38acdf271b8f7917bb58443`
> **产品版本**：`VERSION = 0.5.0`（未变更）
> **默认策略**：`Static Compatibility`（Q3～Q7、视觉质量诊断与实验模板均默认关闭）
> **诚实声明**：本报告仅证明 T3 **零付费工程契约、安全治理、前端槽位隔离与确定性导出链路**通过测试。**绝不代表**艺术质量提升、真实大模型能力已验收、默认插画等于真实照片或测试音等于商业音乐；历史结论 **`Q8.4 = NOT_ACHIEVED`**、**`artisticQuality = NOT_PROVEN`**、**`commercialUsability = FAIL`**（Q8-M4 商用率 `0/4`）完整保留。

---

## 1. 分列结论摘要

| 评估维度 | 真实结论 | 说明 |
| --- | --- | --- |
| **技术测试结果** | **PASS（零付费工程维度）** | Go 单元/API 集成、前端 typecheck/build、前端槽位状态机单测、Chromium 隔离沙盒 + FFmpeg/FFprobe E2E 及 5 项 CI 全部通过 |
| **模型调用与费用账本** | **0 / 0 / 0（费用增量 0）** | 文本模型调用 `0` 次、图像模型调用 `0` 次、外部供应商请求 `0` 次；全量使用确定性规则与固定 Mock JSON 回放 |
| **模板选择与参数化契约** | **已实现并完整接入 MotionStudio 双路径（Opt-in）** | `SelectAndValidateTemplate` + `POST /api/v1/motion/templates/select` 已完整接入 MotionStudio「按提示词匹配」与「显式模板选择」两条路径（`select -> buildInstantiatePayloadFromSelection -> instantiate`）；按提示词路径保留当前已上传的 Logo / 生日照片并由选择器按最终模板结构化过滤跨模板槽位（记录 `invalid_asset_slot_reuse` warning）；强制优先保留用户显式选择（Priority 1），拒绝未知模板 ID、原始 HTML/CSS/GSAP 覆盖与版本不兼容；当前仍为**零付费确定性选择**（`modelCalls=0`） |
| **海边生日独立照片槽位** | **已落地并验证（清零原 T2 P2）** | MotionStudio 为 `tpl-seaside-birthday-postcard` 提供独立照片上传/替换/移除控件，绝不复用品牌 Logo，切换模板与替换照片均清理旧绑定与旧授权，无照片时显式展示缺省海景插画与回退状态 |
| **音频计划 SHA-256 绑定** | **Fail-Closed 门禁通过** | 导出前逐项校验 `bgmSlot` 与每个 `sfxCues[]` 声明 SHA-256 与 SQLite 记录及磁盘文件三方一致；不一致返回 HTTP `422 audio_sha256_mismatch`，不运行 FFmpeg，不保存 MP4 |
| **艺术质量与真实模型评测** | **NOT_PROVEN（未启动）** | 本阶段未使用真实付费模型，未进行人工视觉盲评；仓库尚未接入经许可审查的正式商业音乐/SFX 库 |
| **P0 / P1 / P2 问题** | **0 P0 / 0 P1 / 0 P2** | 原 T2 遗留 P2（海边独立照片槽位 UI）已清零 |
| **下一阶段（真实模型/T4）准入** | **待独立复审与维护者书面授权** | 未经维护者另行批准具体模型、调用上限、Token/费用上限、停止条件与盲评方案，不得启动任何真实付费评测 |

---

## 2. 核心工程交付

1. **模板选择与参数化契约**：
   - 源码：`internal/motion/templates/selector.go`、`internal/api/motion_templates.go`（`POST /api/v1/motion/templates/select` 与 `InstantiateMotionTemplate` 严格资产模式）、`internal/api/router.go`。
   - 契约文档：`docs/motion-quality/Q8-T3-template-selection-contract.md`、`docs/motion-quality/Q8-T3-template-parameterization-contract.md`。
2. **海边生日独立照片槽位与前端状态隔离**：
   - 源码：`frontend/src/features/motion/templateSlotMapping.ts`、`frontend/src/features/motion/MotionStudio.tsx`、`frontend/src/i18n/index.ts`。
   - 单测：`scripts/test_motion_template_slots.mjs`（覆盖双模板映射、照片上传替换清旧授权、禁止 Logo 复用、切换模板清旧状态、无照片提示、非法参数结构化错误与显式回退徽章）。
3. **音频计划三方 SHA-256 绑定校验**：
   - 源码：`internal/api/motion_export.go`（`verifyRealAudioAssetGovernance` 增加 `declaredSHA256` 与 `requireDeclaredSHA`，返回结构化 `422 audio_sha256_mismatch`）。

---

## 3. 零付费测试与验证清单

| 测试命令 | 类型 | 文本/图像/外部 | 结果 |
| --- | --- | --- | --- |
| `go test -v ./internal/motion/templates/...` | Go 单元（模板选择、未知模板、原始 HTML 拒绝、缺字段、超长文本、非法配色/画幅、未知槽位、跨槽位复用、版本不兼容、MotionSpec v2、更优版本保留） | `0 / 0 / 0` | **PASS** |
| `go test -v ./internal/api -run "TestQ8T2\|TestQ8T3"` | Go 单元 + 真实 Gin/SQLite/FFmpeg/FFprobe API 集成（`/templates/select`、`/templates/instantiate`、生日照片绑定、严格 `422`、BGM/SFX 声明 SHA-256 不匹配 `422 audio_sha256_mismatch` 零落盘、合法 BGM+SFX 匹配导出、Local Patch/Verify/Undo） | `0 / 0 / 0` | **PASS** |
| `node scripts/test_motion_template_slots.mjs` | 前端模板槽位与照片状态机 7 场景单测 | `0 / 0 / 0` | **PASS** |
| `python scripts/test_q8_t3_studio_selection_e2e.py` | 真实 MotionStudio 浏览器端到端（打开实验模板入口 → 上传治理有效的生日照片 → 输入海边生日提示词并点击 `motion-t3-select-by-prompt` → 断言 `/templates/select` 与 `/templates/instantiate` 均保留 `photoUrl` 且进入 `authorizedAssets` → 切换至新年模板断言生日照片被清理 → 沙盒对象探针 → FFmpeg MP4 导出 + FFprobe H.264/AAC 双流与非空白帧校验） | `0 / 0 / 0` | **PASS** |
| `python scripts/test_q8_t2_templates_e2e.py` | 真实 Go 服务 + Playwright 隔离沙盒 + FFmpeg/FFprobe E2E（双模板 16:9/9:16、真实 BGM+SFX、音频 SHA-256 不匹配 422 零落盘） | `0 / 0 / 0` | **PASS** |
| `go test ./...` & `go build ./cmd/server` | 全量 Go 测试与构建 | `0 / 0 / 0` | **PASS** |
| `cd frontend && pnpm typecheck && pnpm build` | 前端类型检查与生产构建 | `0 / 0 / 0` | **PASS** |
| `test_motion_q0.py` / `test_motion_q5_references.py` / `test_engineering_readiness.py` / `check_version_consistency.py` | Q0、Q5、工程文档与版本（`0.5.0`）校验 | `0 / 0 / 0` | **PASS** |
