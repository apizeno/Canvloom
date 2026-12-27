# Canvloom 模板优先 AI 动效工作室 · T2 零付费工程整合验收报告

> **阶段定位**：Template-First AI Motion Studio — Phase T2（模板运行时、权威注册中心、资产治理、Strict CSP 与 FFmpeg 音频混音零付费工程整合）  
> **适用分支**：`antigravity/motion-q8-integration`（Draft PR #51，保持 `OPEN / DRAFT`）  
> **产品版本**：`VERSION = 0.5.0`（未变更）  
> **默认策略**：`Static Compatibility`（Q3～Q7、视觉质量诊断与 T2 实验模板均默认关闭，不改变默认自由创作入口）  
> **诚实声明**：本报告仅代表 **T2 零付费工程整合验收结果**。历史结论 **`Q8.4 = NOT_ACHIEVED`**、**`artisticQuality = NOT_PROVEN`**、**`commercialUsability = FAIL`** 完整保留；本阶段**未执行真实人工视觉质量验收**，**未执行真实付费模型评测**，合成测试音明确标记为测试夹具，绝非正式商业音乐系统。

---

## 1. T2 核心源码变更

1. **权威 `TemplateRegistry` 与运行时强校验**（`internal/motion/templates/registry.go`、`spec.go`）：
   - 建立 `DefaultRegistry()`，统一注册并发现 `tpl-newyear-code-rain-fireworks` 与 `tpl-seaside-birthday-postcard`，彻底消除业务代码散落 `switch`。
   - 提供 `ValidateTemplateSpec`、`ValidateRenderParams`、`ValidateAudioPlan`、`EnforceStrictCSP` 与 `ResolveTemplateInstance`。
   - 运行时真实执行：`StrictCSP=true` 注入真实 `<meta http-equiv="Content-Security-Policy" ...>` 并拒绝任意外部网络 URL（仅保留标准 W3C SVG `xmlns`）；未知模板返回结构化 `unknown_template` 错误；`LockedLayout=true`、画幅白名单、文本 `maxChars` 截断、非负 `seed` 与 `AuditHTMLObjectBindings` 全部在运行时强制校验；`templateId` 与 `templateVersion` 写入 `MotionSpec.ExtraFields`、`QualityRun` 与 `RunReport`。
2. **后端权威 SQLite 资产治理（Fail-Closed）**（`internal/api/motion_templates.go`）：
   - 新增 `GET /api/v1/motion/templates` 与 `POST /api/v1/motion/templates/instantiate`（复用 `QualityRun`、`MotionSpec`、Q6 Local Patch 与 Rollback/Undo，不建平行运行时）。
   - 对 `/api/v1/assets/<id>` 资源执行真实 SQLite 核验（存在性、治理记录存在性、`usageClass == production_asset`、`verified == true`、拒绝 `reference_only` 与 `subject_anchor`、文件可读性与 SHA-256 一致性）；校验失败时 **fail-closed**：不写入生产 `AssetManifest`，记录结构化 `degradedReasons`，保留模板内置矢量徽章/插画回退，触发 `0` 次图像调用。
3. **T2 音频计划与 FFmpeg `filter_complex` 混音**（`internal/api/motion_export.go`）：
   - `POST /api/v1/motion/export-mp4` 支持可选 `audioPlan`、`allowSyntheticAudioFixture` 与 `requireAudio`。
   - 缺失真实音频且未显式开启测试夹具时：`requireAudio=true` 返回 HTTP `422`（`audioStatus="missing_audio_error"`）；`requireAudio=false` 诚实降级输出视频并标记 `audioStatus="degraded_missing_audio"`。
   - 显式启用合成测试音夹具（或存在真实音频资产）时，使用 FFmpeg `filter_complex`（BGM `volume` + `afade` 淡入淡出 + SFX 毫秒级 `adelay` + `amix` + `alimiter`）合成 AAC 音轨与 H.264 视频，并由 `ffprobe` 校验视频流、AAC 音频流与音画时长一致性（`durationDeltaSec`）。
   - 所有合成测试音均显式打标：`synthetic_test_fixture`、`not_commercial_audio`、`not_licensed_bgm`、`not_final_sound_design`。
4. **MotionStudio 实验性入口接入**（`frontend/src/api/client.ts`、`frontend/src/features/motion/MotionStudio.tsx`、`frontend/src/i18n/index.ts`）：
   - 仅在用户主动切换至 `template`（模板创作）入口时展示「实验性确定性模板 (T2 · 0 模型调用)」面板，一键调用 `POST /api/v1/motion/templates/instantiate` 并接入现有沙盒预览、版本历史、`Q6ActiveRun`（Local Patch / Undo / Rollback）与 MP4 导出；默认 `free` 入口与 `Static Compatibility` 布局保持 100% 不变，二维模板零强制 WebGL/Three.js/Blender 依赖。

---

## 2. 零付费测试与调用账本

- **真实付费调用账本**：文本模型调用 **`0`** 次、图像模型调用 **`0`** 次、外部供应商请求 **`0`** 次、费用增量 **`0`**。

| 测试项 | 覆盖范围 | 文本/图像/外部调用 | 结果 |
| --- | --- | --- | --- |
| `go test -v ./internal/motion/templates/...` | 注册中心发现、未知模板拒绝、14 变体确定性、Strict CSP 注入与外链拒绝、资产治理 fail-closed 与通过、音频计划时序/响度校验 | `0 / 0 / 0` | **PASS** |
| `go test -v ./internal/api -run TestQ8T2TemplateProductionIntegration` | 真实 Gin 路由 + 真实 SQLite + 本地 Mock 零调用守卫：列表、404 未知模板、fail-closed 治理、合法资产实例化、Local Patch + Verify + Undo/Rollback、项目保存/读取、FFmpeg `filter_complex` AAC 混音与缺失音频 422/降级 | `0 / 0 / 0` | **PASS** |
| `python scripts/test_q8_t2_templates_e2e.py` | 真实 Go 服务 + 临时 SQLite + Playwright `sandbox="allow-scripts"` + `canvloom-runtime.js` + 真实 FFmpeg/FFprobe：两模板 16:9 & 9:16、自定义上传资产、缺省回退、超长文本、多时间点 seek 确定性、安全区零裁切、4 组 H.264+AAC MP4（`durationDeltaSec=0`、`rgbMad` `9.034`–`56.901`）与缺失音频 HTTP 422 | `0 / 0 / 0` | **PASS** |
| `go test ./...` & `go build ./cmd/server` | 全量 Go 单元/集成与服务编译 | `0 / 0 / 0` | **PASS** |
| `cd frontend && pnpm typecheck && pnpm build` | 前端类型检查与生产构建 | `0 / 0 / 0` | **PASS** |
| `test_motion_q0.py` / `test_motion_q5_references.py` / `test_engineering_readiness.py` / `check_version_consistency.py` / `e2e_smoke.py` | 交付物、参考库、文档、版本一致性（`0.5.0`）与浏览器冒烟回归 | `0 / 0 / 0` | **PASS** |

---

## 3. 已知限制、风险与未授权事项

1. **艺术质量尚未验收**：T2 为零付费工程整合，**不代表艺术质量提升**；历史结论 `Q8.4 = NOT_ACHIEVED`、`artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL` 保持不变。
2. **音频仅验证测试夹具**：本阶段未下载未知许可证音乐或音效，混音测试使用显式标记为 `synthetic_test_fixture` / `not_commercial_audio` / `not_licensed_bgm` / `not_final_sound_design` 的确定性合成音，真实精选授权音频库需维护者单独审定许可后接入。
3. **未授权事项**：T3 AI 自动选模板与参数化、真实付费模型/生图调用、PR #51 转 Ready/合并、升级 `VERSION`、创建 Tag/Release 均未执行。
