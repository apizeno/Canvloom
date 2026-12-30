# Canvloom 用户成品 HTML 模板独立接入验收报告（`tpl-star-rain-newyear` & `tpl-christmas-code-letter`）

> **边界与历史结论声明**：本报告仅记录维护者提供的两个成品用户 HTML 模板（`星雨迎新_2027_可编辑模板.html` 与 `Christmas.html`）以独立适配层忠实接入 Canvloom 的工程与视觉一致性验收结果。历史冻结结论保持原样不变：`Q8.4 = NOT_ACHIEVED`、`artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL`、T5 双模板盲评 `FAIL / NOT_ACHIEVED`（`2.75/5`）、T6-B0 原型盲评 `FAIL / NOT_ACHIEVED`（`1.61/5`）；默认策略保持 `Static Compatibility`、`VERSION = 0.5.0`、PR `#51` 保持 `DRAFT`。

## 1. 两个独立模板注册信息（交付物 1 & 2）

两个模板均已作为独立条目注册于权威 `TemplateRegistry`（`internal/motion/templates/registry.go`），互不共享槽位、状态、素材或音频配置：

| 模板 ID | 源文件（仅本地 `.local/`） | 版本 | 引擎 | 支持画幅 | 默认时长 / FPS | Go 规格与渲染文件 | 前端适配运行时 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `tpl-star-rain-newyear` | `星雨迎新_2027_可编辑模板.html` | `1.0.0-adapter` | `legacy-html-canvas-adapter-v1` | `16:9`, `9:16` | `16.05s` / `60fps` | `internal/motion/templates/star_rain_newyear.go` | `frontend/public/motion/templates/star_rain_newyear/adapter.js` |
| `tpl-christmas-code-letter` | `Christmas.html` | `1.0.0-adapter` | `legacy-html-canvas-adapter-v1` | `16:9`, `9:16` | `22.0s` / `24fps` | `internal/motion/templates/christmas_code_letter.go` | `frontend/public/motion/templates/christmas_code_letter/adapter.js` |

## 2. 原始 HTML 与适配层说明（交付物 3）

- **零视觉重制原则**：不改变原模板核心视觉表现、不合并两个模板、不将 Christmas 改造成跨年模板。
- **`tpl-star-rain-newyear` 适配层**：
  - 完整保留原版径向深紫梅夜空（`#240d2d`→`#05020a`）、1,500 粉色代码雨字符（`#d83d91`）、`23:59:57`→`00:00:00` 午夜电子时钟倒计时、`2027` 与三条祝福语（`新年快乐`/`岁岁安康`/`事事顺意`）浅金色粒子文字（`#f8d8a5`）、底部 240 粒子星光地面、16.05s 原始节奏，以及 `seek(t)`、`play()`、`pause()`、`replay()`、`toggleAudio()`、`exportConfigJson()`、自定义 `audioAsset` 入口。
  - 将原版 `Math.random()` 替换为确定性 `mulberry32(seed)`，保证沙盒 `seek(t)` 与 MP4 导出完全可复现。
- **`tpl-christmas-code-letter` 适配层**：
  - 完整保留原版点击拆开贺卡（`拆开贺卡 ♡`）、左上角语法高亮代码逐行输入、8 角星光弧线落水、5 层透视水面涟漪与实时水平扫描水面倒影、7,200 粒子 9 层螺旋圣诞树、1,600 粒子螺旋丝带、树顶发光脉动爱心（`♥`）、`my dear` 与 6 行中文信笺、礼物出现并打开飞散、抛物线 `Merry Christmas` 粒子文字、`↻ 重播` 与 `♫ 开/关` 按钮。
  - 支持交互封面态（`t = 0` 显示信封与拆开按钮）与 Canvloom 确定性 `seek(t)` / MP4 导出态（`autoOpenOnSeek = true`）。

## 3. 可编辑字段映射与跨模板隔离（交付物 4 & 5）

- **`tpl-star-rain-newyear` 字段映射**：`year`、`greeting1`、`greeting2`、`greeting3`、`rainColor`、`textColor`、`duration`、`fps`、`audioAsset`、`seed`。
- **`tpl-christmas-code-letter` 字段映射**：`recipient`、`codeLines`、`greetingLines`、`particleColor`、`backgroundColor`、`heartColor`、`audioAsset`、`replayEnabled`、`seed`。
- **模板选择与跨模板隔离**：
  - `GET /api/v1/motion/templates` 返回全部独立模板；`POST /api/v1/motion/templates/select` 将 `星雨迎新` / `岁岁安康` 路由至 `tpl-star-rain-newyear`，将 `圣诞` / `Merry Christmas` / `拆开贺卡` 路由至 `tpl-christmas-code-letter`。
  - `ApplyTemplatePatch` 强制校验槽位归属：向 `tpl-star-rain-newyear` 传入 Christmas 的 `recipient` 或向 `tpl-christmas-code-letter` 传入 Star Rain 的 `greeting1` 均返回 `cross_template_slot_forbidden` 错误，彻底防止跨模板状态污染。

## 4. 字体与音频许可证审查结果（交付物 8）

| 模板 | 内嵌资源 | 审查结果 | 处理方式 |
| --- | --- | --- | --- |
| `tpl-star-rain-newyear` | 无内嵌字体、无内嵌音频 | 干净（使用系统 `Noto Serif CJK SC` / `monospace`） | 允许用户通过 `audioAsset` 挂载本地受治理音频；默认 `placeholder:star-rain-newyear-silence`（`silence`） |
| `tpl-christmas-code-letter` | 原 HTML 内嵌 Base64 OTF（`URW++ Z003-MediumItalic`, © 2014 URW++）与 Base64 MP3（`Lavf61.7.103`） | **`license_unknown`**（商业/MIT 再分发许可均未确认） | **零字节提交至公开仓库**，仅保留于本地 `.local/`；公开适配层使用手写体回退字体栈（`Segoe Script / Brush Script MT / Georgia`）与诚实 `silence` 占位（`DegradedReason: original_embedded_mp3_license_unknown_excluded_from_public_repo`），用户可自行挂载受治理 `audioAsset` |

## 5. 真实浏览器验证、视觉一致性对比与 MP4 导出结果（交付物 6、7、9）

实测脚本：`scripts/verify_user_html_adapters.py`（批次 `q8-user-html-adapters-20261230`，`0` 次付费模型调用，隔离临时 SQLite + 真实 Go 后端 + 无头 Chromium `sandbox="allow-scripts"` + FFmpeg/FFprobe）：

| 模板 | 状态 | 16:9 / 9:16 沙盒检查 | Seek 确定性 | 参数编辑像素变化 | 原始 HTML vs 适配版视觉对比（MAD） | MP4 导出与 FFprobe |
| --- | --- | --- | --- | --- | --- | --- |
| `tpl-star-rain-newyear` | **`PASS`** | `0` JS/Page 错误、`0` 外部请求（16:9 + 9:16 + 编辑） | `seek(4.2s)` 比特一致 | `editedDeltaMAD = 3.489`（`year=2028`, `rainColor=#38bdf8`, `greeting1=万事胜意`） | 倒计时帧 `MAD = 5.527`（仅来自确定性 PRNG 字符位置分布，画面基调与排版一致） | `tpl_star_rain_newyear_16_9.mp4` (`960×540`, `24fps`, `16.042s`, `h264+aac`, `12,180,247 B`, SHA-256 `c0eba7e19e2d825e24f651404163823217c23b6bb48599d35111b51938cc5bd9`) |
| `tpl-christmas-code-letter` | **`PASS`** | `0` JS/Page 错误、`0` 外部请求（16:9 + 9:16 + 编辑） | `seek(11.0s)` 比特一致 | `editedDeltaMAD = 5.022`（`recipient=best friend`, `particleColor=#a5f3fc`, `backgroundColor=#090d1f`） | 封面 `MAD = 4.848`、圣诞树帧 `MAD = 5.172`（主要差异为剥离 `license_unknown` Base64 OTF 后的手写体字形差异，其余粒子树/丝带/水波倒影/代码/信笺完全一致） | `tpl_christmas_code_letter_16_9.mp4` (`960×540`, `24fps`, `22.000s`, `h264+aac`, `5,083,617 B`, SHA-256 `01c453025a9bebbf8d9f42898892073654eba1f335bd5c01ebc947467983f592`) |

> **诚实视觉差异说明**：`tpl-christmas-code-letter` 因必须遵守开源许可与隐私红线而排除了原 HTML 中 `license_unknown` 的 Base64 OTF 字体与 Base64 MP3 音频，因此 `my dear` / `Merry Christmas` 的英文花体字形与默认静音状态与原文件存在可观测差异（已在报告与 `AssetManifest`/`AudioPlan` 中如实登记，绝不宣称与原文件 100% 字体/音频完全一致）。

## 6. Local Patch、Undo 与单元测试证据（交付物 10）

- `internal/motion/templates/user_adapters_test.go`：
  - `TestUserTemplatesRegisteredIndependently`：`PASS`
  - `TestStarRainNewYearFieldsPatchUndoAndDeterminism`：9 字段 Patch + Undo 精确恢复原 HTML SHA-256 + 跨模板 `recipient` 拒绝，`PASS`
  - `TestChristmasCodeLetterFieldsPatchUndoAndIsolation`：8 字段 Patch + Undo 精确恢复原 HTML SHA-256 + 禁止内嵌 Base64 字体/音频 + 跨模板 `greeting1` 拒绝，`PASS`
  - `TestTemplateSelectorSwitchAndStateIsolation`：双模板选择与切换零字段泄漏，`PASS`
- `internal/api/motion_t2_templates_test.go`：真实 HTTP API 列表与双模板实例化均 `PASS`。
- `go test ./...`：全仓库包全部 `PASS`。
