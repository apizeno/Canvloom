# Canvloom 模板优先 AI 动效工作室 · T2 收尾工程验收报告

> **阶段定位**：Template-First AI Motion Studio — Phase T2 最终收尾验收（FFprobe fail-closed 门禁、真实音频资产治理、模板感知槽位映射与全量零付费验证）
> **适用分支**：`antigravity/motion-q8-integration`（Draft PR #51，保持 `OPEN / DRAFT`）
> **产品版本**：`VERSION = 0.5.0`（未变更）
> **默认策略**：`Static Compatibility`（Q3～Q7、视觉质量诊断与 T2 实验模板均默认关闭）
> **诚实声明**：本报告严格分离技术工程验收与艺术质量结论。T2 工程通过**不等于**艺术质量提升，合成测试音**绝非**正式商业音乐系统；历史结论 **`Q8.4 = NOT_ACHIEVED`**、**`artisticQuality = NOT_PROVEN`**、**`commercialUsability = FAIL`** 完整保留。

---

## 1. 八项分列结论摘要

| 评估维度 | 真实结论 | 说明 |
| --- | --- | --- |
| **技术测试是否通过** | **PASS（工程维度）** | Go 单元/集成、前端 typecheck/build、槽位映射单测、Chromium 隔离沙盒 + FFmpeg/FFprobe E2E 与 `e2e_smoke.py` 全部通过 |
| **音频生产链路激活状态** | **Opt-in 激活（默认关闭）** | `TemplateRegistry`、`/api/v1/motion/templates` & `/instantiate`、Strict CSP、SQLite 视觉与真实 BGM/SFX 音频 fail-closed 治理、FFprobe 落盘前门禁及 MotionStudio 实验模板入口均已接入；默认 `Static Compatibility` 不变 |
| **真实授权音频使用情况** | **端到端治理与混音验证通过（测试 WAV 夹具）** | 真实 BGM 与真实 SFX 文件均经 `verifyRealAudioAssetGovernance`（存在性、治理记录、`production_asset`、`verified=true`、有效许可证、`audio/*` MIME、SHA-256、拒绝 `reference_only`/`subject_anchor`/`synthetic_test_fixture`）校验后传入 FFmpeg `adelay` + `volume` + 可选 `afade` + `amix` + `alimiter` 混音；输出状态精确区分为 `mixed_licensed_bgm_with_licensed_sfx` / `mixed_licensed_audio`；**仓库尚未打包任何正式商用音乐/SFX 素材库** |
| **合成测试音使用情况** | **严格 Opt-In + 显式打标（禁止隐式生成）** | 仅在 `allowSyntheticAudioFixture=true` 且 cue 显式声明 `synthetic_test_tone`/`silence` 时允许生成，强制返回 `synthetic_test_fixture`、`not_commercial_audio`、`not_licensed_bgm`、`not_final_sound_design` 标签与精确计数（`licensedBgmCount`/`licensedSfxCount`/`syntheticSfxCount`/`skippedSfxCount`）；`allowSyntheticAudioFixture=false` 时绝不暗中生成正弦测试音（`requireAudio=true` 返回 `422 audio_missing`，`requireAudio=false` 降级跳过）；真实 BGM + 显式合成 SFX 独立标注为 `mixed_licensed_bgm_with_synthetic_sfx` |
| **模型调用与费用** | **0 / 0 / 0（费用增量 0）** | 文本模型调用 `0` 次、图像模型调用 `0` 次、外部供应商请求 `0` 次、费用增量 `0`（历史 Q8-M4 费用保持 `unknown`） |
| **艺术质量是否验证** | **NOT_PROVEN（未验证）** | T2 未开展真实人工视觉质量评审；Q8-M4 历史盲评结论（均分 `1.85/5`、商用率 `0/4`、`Q8.4=NOT_ACHIEVED`）原样保留 |
| **已知限制** | **已如实登记** | 尚未接入真实经许可审查的商业/CC0 音乐库；海边模板当前无独立照片上传槽位时使用内置矢量插画并提示用户 |
| **P0 / P1 / P2 问题** | **0 P0 / 0 P1 / 1 P2** | 原复审指出的 2 项 P0（FFprobe fail-open 与 `AudioAssetID` 缺治理）及 1 项 P1（前端槽位交叉污染）已全部清零；剩余 P2：MotionStudio 模板入口尚未提供独立生日照片上传控件（当前安全降级为缺省海景插画并显式提示） |
| **下一阶段 T3 是否具备进入条件** | **工程前置条件具备（待维护者书面授权）** | T2 工程链路、安全与治理门禁已闭环；**未经独立复审与维护者明确授权，不得自动进入 T3 AI 自动选模板或参数化** |

---

## 2. 本轮 T2 收尾核心修复

1. **FFprobe 真正 fail-closed 门禁（`internal/api/motion_export.go`）**：
   - 新增 `EvaluateExportProbeGate`，在保存 MP4 前强制校验 FFprobe 存在性、退出状态、JSON 解析、视频流宽高/时长、音频流存在性与 `aac` 编码、音画时长差 `<= 0.35s`（`DurationConsistentOK`）及 `exportEvidenceStatus == "verified_passed"`。
   - 存在 `audioPlan`、`requireAudio=true` 或带音轨导出时，任一校验失败直接返回结构化 HTTP `422`（含 `code`、`audioStatus`、`exportEvidenceStatus`、`degradedReason`、`missingEvidenceFields`、`durationDeltaSec`），**绝不保存 MP4**。普通无音频导出在缺失 FFprobe 时标记 `X-Canvloom-Export-Evidence-Status: evidence_unavailable`、`X-Canvloom-Export-Verified: false`。
2. **真实 BGM 与真实 SFX 资产统一 fail-closed 治理 + 严格合成 SFX 控制（`internal/api/motion_export.go`）**：
   - 新增 `resolveAudioPlanForExport` 与 `buildAudioPlanFFmpegArgs`，对 `AudioAssetID`、`audioPlan.BGMSlot` 以及每一个 `audioPlan.SFXCues` 真实资产在启动 FFmpeg 前统一调用 `verifyRealAudioAssetGovernance` 核验：资产存在与磁盘可读、治理记录存在、`usageClass == production_asset`、`verified == true`、许可证非空且非 `user_unverified`/`unknown`、未标记 `reference_only`/`subject_anchor`/`synthetic_test_fixture`、MIME 为 `audio/*`、磁盘 SHA-256 与数据库一致。任一失败直接返回 HTTP `422`（`code=audio_governance_rejected`、`audioStatus=governance_rejected`），不运行 FFmpeg，不保存 MP4。
   - 真实 SFX 文件经 `atrim`（可选）+ `volume` + 可选 `afade` + `adelay` + `amix` + `alimiter` 实际进入最终 AAC 音轨。
   - `allowSyntheticAudioFixture=false` 时彻底禁止隐式生成正弦 SFX（即使存在真实 BGM）：`requireAudio=true` 返回 HTTP `422`（`audioStatus=audio_missing`），`requireAudio=false` 明确降级跳过并记录 `skippedSfxCount` 与 `degradedReasons`。
   - 精确区分音频状态：`mixed_licensed_bgm_with_licensed_sfx`、`mixed_licensed_bgm_with_synthetic_sfx`、`mixed_licensed_audio`、`mixed_synthetic_test_fixture`、`degraded_missing_audio`、`governance_rejected`、`audio_missing`、`invalid_audio_plan`，并输出 `licensedBgmCount`、`licensedSfxCount`、`syntheticSfxCount`、`skippedSfxCount`、`audioFixtureTags`、`degradedReasons`。
3. **模板音频计划校验强化（`internal/motion/templates/registry.go`）**：
   - `ValidateAudioPlan` 补充检查 BGM/SFX 资产 ID 唯一性、SFX 延迟后不超出视频时长、淡入+淡出不超过音轨时长，以及按音轨粒度禁止合成/占位测试音频携带商业伪装许可证（同时允许真实授权 BGM 与显式测试 SFX 的合法混合计划）。
4. **前端模板感知资产槽位映射（`frontend/src/features/motion/templateSlotMapping.ts`、`MotionStudio.tsx`、`i18n/index.ts`）**：
   - `tpl-newyear-code-rain-fireworks` 仅传 `logoUrl`（绝不传 `photoUrl`）；`tpl-seaside-birthday-postcard` 仅传专用 `photoUrl`（绝不把品牌 `logoAsset.url` 当作生日照片使用），未上传照片时使用内置海景插画并展示双语提示 `motion.t2PhotoFallbackNotice`。

---

## 3. 零付费测试与验证清单

| 测试命令 | 类型 | 文本/图像/外部 | 结果 |
| --- | --- | --- | --- |
| `go test -v ./internal/motion/templates/...` | Go 单元（注册、14 变体、Strict CSP、治理、强化版 `ValidateAudioPlan`） | `0 / 0 / 0` | **PASS** |
| `go test -v ./internal/api -run TestQ8T2` | Go 单元 + API 集成（FFprobe 8 场景 fail-closed、真实 BGM+多轨真实 SFX `adelay/afade/amix/alimiter`、7 类非法 BGM 与 7 类非法 SFX 422 拒绝、禁止隐式合成 SFX、混合状态精确区分、真实 FFmpeg/FFprobe 导出与 Local Patch/Verify/Undo/项目持久化） | `0 / 0 / 0` | **PASS** |
| `node scripts/test_motion_template_slots.mjs` | 前端槽位映射单测（零交叉污染 + 缺省照片提示） | `0 / 0 / 0` | **PASS** |
| `python scripts/test_q8_t2_templates_e2e.py` | 真实 Go 服务 + Playwright 隔离沙盒 + FFmpeg/FFprobe E2E（真实授权 BGM+2 轨真实授权 SFX、真实授权 BGM+显式合成 SFX、4 组测试夹具 H.264+AAC MP4、缺失音频 422 `audio_missing`、非法音频治理 422 零落盘） | `0 / 0 / 0` | **PASS** |
| `go test ./...` & `go build ./cmd/server` | 全量 Go 测试与构建 | `0 / 0 / 0` | **PASS** |
| `cd frontend && pnpm typecheck && pnpm build` | 前端类型检查与生产构建 | `0 / 0 / 0` | **PASS** |
| `test_motion_q0.py` / `test_motion_q5_references.py` / `test_engineering_readiness.py` / `check_version_consistency.py` / `e2e_smoke.py` | 交付物、文档、版本（`0.5.0`）与浏览器冒烟 | `0 / 0 / 0` | **PASS** |
