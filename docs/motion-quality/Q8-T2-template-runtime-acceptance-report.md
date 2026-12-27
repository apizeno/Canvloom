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
| **生产能力是否激活** | **Opt-in 激活（默认关闭）** | `TemplateRegistry`、`/api/v1/motion/templates` & `/instantiate`、Strict CSP、SQLite 视觉/音频 fail-closed 治理与 MotionStudio 实验模板入口均已接入，默认 `Static Compatibility` 不变 |
| **音频导出证据** | **FFprobe fail-closed 实测通过（测试夹具）** | FFprobe 缺失/非零退出/损坏 JSON/缺视频流/缺音频流/编码不符/时长差超阈均 fail-closed 阻止保存 MP4；4 组 H.264+AAC 合成测试音导出 `durationDeltaSec=0`（显式打标 `synthetic_test_fixture`、`not_commercial_audio`、`not_licensed_bgm`、`not_final_sound_design`） |
| **模型调用账本** | **0 / 0 / 0** | 文本模型调用 `0` 次、图像模型调用 `0` 次、外部供应商请求 `0` 次、费用增量 `0` |
| **艺术质量是否验证** | **NOT_PROVEN（未验证）** | T2 未开展真实人工视觉质量评审；Q8-M4 历史盲评结论（均分 `1.85/5`、商用率 `0/4`、`Q8.4=NOT_ACHIEVED`）原样保留 |
| **已知限制** | **已如实登记** | 尚未接入真实经许可审查的商业/CC0 音乐库；海边模板当前无独立照片上传槽位时使用内置矢量插画并提示用户 |
| **P0 / P1 / P2 问题** | **0 P0 / 0 P1 / 1 P2** | 原复审指出的 2 项 P0（FFprobe fail-open 与 `AudioAssetID` 缺治理）及 1 项 P1（前端槽位交叉污染）已全部清零；剩余 P2：MotionStudio 模板入口尚未提供独立生日照片上传控件（当前安全降级为缺省海景插画并显式提示） |
| **下一阶段 T3 是否具备进入条件** | **工程前置条件具备（待维护者书面授权）** | T2 工程链路、安全与治理门禁已闭环；**未经独立复审与维护者明确授权，不得自动进入 T3 AI 自动选模板或参数化** |

---

## 2. 本轮 T2 收尾核心修复

1. **FFprobe 真正 fail-closed 门禁（`internal/api/motion_export.go`）**：
   - 新增 `EvaluateExportProbeGate`，在保存 MP4 前强制校验 FFprobe 存在性、退出状态、JSON 解析、视频流宽高/时长、音频流存在性与 `aac` 编码、音画时长差 `<= 0.35s`（`DurationConsistentOK`）及 `exportEvidenceStatus == "verified_passed"`。
   - 存在 `audioPlan`、`requireAudio=true` 或带音轨导出时，任一校验失败直接返回结构化 HTTP `422`（含 `code`、`audioStatus`、`exportEvidenceStatus`、`degradedReason`、`missingEvidenceFields`、`durationDeltaSec`），**绝不保存 MP4**。普通无音频导出在缺失 FFprobe 时标记 `X-Canvloom-Export-Evidence-Status: evidence_unavailable`、`X-Canvloom-Export-Verified: false`。
2. **真实音频资产 fail-closed 治理（`internal/api/motion_export.go`）**：
   - 新增 `verifyRealAudioAssetGovernance`，对 `AudioAssetID` 及 `audioPlan` 指向的真实资产在启动 FFmpeg 前强制核验：资产存在与磁盘可读、治理记录存在、`usageClass == production_asset`、`verified == true`、许可证非空且非 `user_unverified`/`unknown`、未标记 `reference_only`/`subject_anchor`/`synthetic_test_fixture`、MIME 为 `audio/*`、磁盘 SHA-256 与数据库一致。任一失败直接返回 HTTP `422`（`audio_governance_rejected`），不运行 FFmpeg，不保存 MP4。
3. **模板音频计划校验强化（`internal/motion/templates/registry.go`）**：
   - `ValidateAudioPlan` 补充检查 BGM/SFX 资产 ID 唯一性、SFX 延迟后不超出视频时长、淡入+淡出不超过音轨时长，以及禁止合成/占位测试音频携带商业伪装许可证。
4. **前端模板感知资产槽位映射（`frontend/src/features/motion/templateSlotMapping.ts`、`MotionStudio.tsx`、`i18n/index.ts`）**：
   - `tpl-newyear-code-rain-fireworks` 仅传 `logoUrl`（绝不传 `photoUrl`）；`tpl-seaside-birthday-postcard` 仅传专用 `photoUrl`（绝不把品牌 `logoAsset.url` 当作生日照片使用），未上传照片时使用内置海景插画并展示双语提示 `motion.t2PhotoFallbackNotice`。

---

## 3. 零付费测试与验证清单

| 测试命令 | 类型 | 文本/图像/外部 | 结果 |
| --- | --- | --- | --- |
| `go test -v ./internal/motion/templates/...` | Go 单元（注册、14 变体、Strict CSP、治理、强化版 `ValidateAudioPlan`） | `0 / 0 / 0` | **PASS** |
| `go test -v ./internal/api -run TestQ8T2` | Go 单元 + API 集成（FFprobe 8 场景 fail-closed、7 类非法音频拒绝 + 合法 WAV 通过、FFprobe 故障不落盘、Local Patch/Verify/Undo/项目持久化） | `0 / 0 / 0` | **PASS** |
| `node scripts/test_motion_template_slots.mjs` | 前端槽位映射单测（零交叉污染 + 缺省照片提示） | `0 / 0 / 0` | **PASS** |
| `python scripts/test_q8_t2_templates_e2e.py` | 真实 Go 服务 + Playwright 隔离沙盒 + FFmpeg/FFprobe E2E（含 4 组 H.264+AAC MP4、缺失音频 422、非法音频治理 422 零落盘） | `0 / 0 / 0` | **PASS** |
| `go test ./...` & `go build ./cmd/server` | 全量 Go 测试与构建 | `0 / 0 / 0` | **PASS** |
| `cd frontend && pnpm typecheck && pnpm build` | 前端类型检查与生产构建 | `0 / 0 / 0` | **PASS** |
| `test_motion_q0.py` / `test_motion_q5_references.py` / `test_engineering_readiness.py` / `check_version_consistency.py` / `e2e_smoke.py` | 交付物、文档、版本（`0.5.0`）与浏览器冒烟 | `0 / 0 / 0` | **PASS** |
