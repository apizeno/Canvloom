# Canvloom 两个用户 HTML 模板正式音频替换验收报告

> **边界与历史结论声明**：本报告仅记录 `tpl-star-rain-newyear` 与 `tpl-christmas-code-letter` 两个用户 HTML 模板的正式 MIT 音频替换、资产治理、FFmpeg/FFprobe 导出验证与本地试听工作台交付结果。**历史冻结结论保持原样不变**：`Q8.4 = NOT_ACHIEVED`、`artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL`、T5 双模板盲评 `FAIL / NOT_ACHIEVED`（`2.75/5`）、T6-B0 原型盲评 `FAIL / NOT_ACHIEVED`（`1.61/5`）；Christmas 原始内嵌 OTF 字体仍为 `license_unknown`（未公开分发，当前使用回退字体）；默认策略保持 `Static Compatibility`、`VERSION = 0.5.0`、PR `#51` 保持 `DRAFT`。

## 1. 最终验收结论总览

| 模板 ID | 工程混音与治理状态 | 导出证据状态 | 人工听感审核结论 | 商业音频最终结论 | 字体许可证状态 | 艺术质量 |
| --- | --- | --- | --- | --- | --- | --- |
| `tpl-star-rain-newyear` | `mixed_licensed_bgm_with_licensed_sfx`（工程 `PASS`） | `verified_passed` | **`FAIL (2/5)`**（维护者听感驳回：电子/AI 感重、16s 音轨有明显噪音） | **`AUDIO_QUALITY_FAIL / ENGINEERING_ONLY`** | `PASS`（系统字体） | `NOT_PROVEN` |
| `tpl-christmas-code-letter` | `mixed_licensed_bgm_with_licensed_sfx`（工程 `PASS`） | `verified_passed` | **`FAIL (2/5)`**（维护者听感驳回：电子/AI 感重、违和感强） | **`AUDIO_QUALITY_FAIL / ENGINEERING_ONLY`** | `PASS_WITH_LICENSE_LIMITATION`（原 OTF 为 `license_unknown` 已排除，使用回退字体） | `NOT_PROVEN` |

> **诚实听感结论冻结**：依据本阶段规范「程序化音频只有在听感达到正式模板要求时才可作为正式音频」，由于维护者实听评分仅为 `2/5` 并明确驳回，本批次程序化合成 MIT WAV **仅作为工程治理与导出链路验证资产，不宣称商业音频听感通过**；后续需由维护者提供明确商用与开源再分发许可的真实录音/版权配乐（第一优先）或授权音频模型替换。

## 2. 音频来源、许可证与预算账本（交付物 1–4, 11–12）

- **本地已配置音频模型只读核验**：当前本地后端已注册模型 `4` 个，其中音频/音乐生成模型 `0` 个。
- **采用方案（第三优先）**：使用可复现的原创程序化音乐编曲与拟音合成脚本 `scripts/generate_user_template_audio.py` 生成 10 个 48 kHz 16-bit 立体声无损 WAV（每模板 2 套 A/B 候选 BGM + 事件级 SFX），零第三方版权素材、零 `license_unknown` 资产，完整纳入仓库并以 **MIT License**（`frontend/public/motion/audio/user_templates/LICENSE-MIT.txt`）明确授权商业使用与开源再分发。
- **费用与调用账本**：音频模型调用 `0/4`、文本调用 `0/0`、图像调用 `0/0`、视频调用 `0/0`、本阶段新增付费 `$0`。
- **许可证风险说明**：
  - 两个模板的音频均已 100% 替换为仓库内原创 MIT 音频，无第三方版权风险；
  - `tpl-christmas-code-letter` 原 HTML 内嵌的 Base64 MP3 与 OTF 字体均保持严格隔离在 `.local/`，**零字节进入公开仓库**；
  - 最终听感是否满足产品美学预期，仍待维护者在本地音频试听工作台（`http://127.0.0.1:8766/`）独立审核确认。

### 2.1 `tpl-star-rain-newyear` 音轨与 SHA-256 清单（16.05s · 48kHz Stereo WAV · MIT）

| 文件名 | 用途 | 时长 | 均值 / 峰值 dB | SHA-256 |
| --- | --- | ---: | --- | --- |
| `bgm.wav` | 候选 A（主选：温暖钢琴 + 弦乐铺底） | `16.050s` | `-19.4 / -3.9 dB` | `308de20455af1f4c5d9b3005df66c33de3af3b84a4b429213b860b6d8c26a579` |
| `bgm_candidate_b.wav` | 候选 B（备选：钢片琴 + 空灵弦乐） | `16.050s` | `-18.0 / -4.9 dB` | `4707731ad90db27893ae3a38711029e035e06c6de2e21336613001df991a7b4a` |
| `countdown.wav` | 倒计时电子滴答与低音脉冲 (`0.0–3.0s`) | `3.000s` | `-22.2 / -3.9 dB` | `eb374c8dc44a2802220fdaf6f437d0ba6012105baeb768a7e33c07d841683c79` |
| `particle_air.wav` | 文字粒子柔和气流提示 (`3.0 / 5.2 / 8.0 / 10.7s`) | `1.400s` | `-20.8 / -7.7 dB` | `d0f89403eacc9b22b55b8b842298d76c5412d7ce7a86a16de8ca49f6f53be7fc` |
| `midnight_chime.wav` | 零点钟声与高频光亮 (`12.8s`) | `2.400s` | `-20.2 / -3.9 dB` | `5adc1c38b83278a8cb46a9531376fa178e6a296672518325a3e68f49b5ba37a4` |

### 2.2 `tpl-christmas-code-letter` 音轨与 SHA-256 清单（22.00s · 48kHz Stereo WAV · MIT）

| 文件名 | 用途 | 时长 | 均值 / 峰值 dB | SHA-256 |
| --- | --- | ---: | --- | --- |
| `bgm.wav` | 候选 A（主选：轻柔钢琴 + 低音量铃声 + 弦乐） | `22.000s` | `-19.3 / -3.9 dB` | `3184dbbec2bf94deb1e4a319780de0a86b022486dfc1f0af03c5b9390bc0d363` |
| `bgm_candidate_b.wav` | 候选 B（备选：竖琴/钢片琴摇篮曲 + 大提琴） | `22.000s` | `-18.0 / -5.0 dB` | `911820461649c405f43b5bae04237377c766c3d3494149cb91887d697bf14fd6` |
| `star_drop.wav` | 星光落水提示音 (`2.0s`) | `1.400s` | `-18.6 / -5.4 dB` | `5bcd2fae5b5e65f94e2d196a4ca69896655f15e3831ef15e07ece8f7c2cb5aac` |
| `ripple.wav` | 水面涟漪水滴拟音 (`2.05s`) | `1.600s` | `-19.5 / -5.9 dB` | `f428ee94de273e1b5282cda8c2d982fff3e986ba40b0ff586b69938272c30b4f` |
| `gift_open.wav` | 礼物出现 (`15.3s`) / 打开 (`17.0s`) / `Merry Christmas` 收束 (`19.1s`) | `1.800s` | `-18.7 / -4.5 dB` | `eb63fe12b5580641c2cdc7ec110fef67723e79406d8de5390861dc0bfb003c10` |

## 3. 音画同步时间轴与误差核验（交付物 5）

所有事件通过 `AudioPlan.SFXCues[].TimeSec` 精确换算为 FFmpeg `adelay` 毫秒偏移，目标误差 `≤ 80ms`，实测声明偏移误差 **`0ms`**；结尾淡出与画面时长精准匹配。

## 4. 真实 MP4 导出、FFprobe 与资产治理回归（交付物 6, 8–10）

实测脚本：`scripts/verify_user_templates_licensed_audio.py`（批次 `q8-user-templates-licensed-audio-20261231`，经 Canvloom 官方 `/api/v1/motion/export-mp4` 与 `requireAudio=true`）：

| 导出成片 | 画幅 / 分辨率 | 音频状态 | 导出证据状态 | 视频 / 音频时长 & 差值 | 音量均值 / 峰值 | 文件体积 & SHA-256 |
| --- | --- | --- | --- | --- | --- | --- |
| `star_rain_16_9_licensed.mp4` | `16:9` (`960×540`) | `mixed_licensed_bgm_with_licensed_sfx` | `verified_passed` | `16.083s / 16.050s` (`delta=0.033s`) | `-22.0 / -5.8 dB` | `7,024,277 B` · `3e67bc14544ced0635117c5de79e99bb3a2aa3846d35a317b0c55bb3cb605289` |
| `star_rain_9_16_licensed.mp4` | `9:16` (`540×960`) | `mixed_licensed_bgm_with_licensed_sfx` | `verified_passed` | `16.083s / 16.050s` (`delta=0.033s`) | `-22.0 / -5.8 dB` | `10,214,777 B` · `2aec03fbf51c60f3e5f99fae2f46bdc96a3cbf5430b88d7927dbe73738cd6ea2` |
| `christmas_16_9_licensed.mp4` | `16:9` (`960×540`) | `mixed_licensed_bgm_with_licensed_sfx` | `verified_passed` | `22.000s / 22.000s` (`delta=0.000s`) | `-21.9 / -5.3 dB` | `2,913,546 B` · `80b4053991ee3ae493c8914f3c253cac8fdc138de47a6d2f05e5614e8dfcb5f1` |
| `christmas_9_16_licensed.mp4` | `9:16` (`540×960`) | `mixed_licensed_bgm_with_licensed_sfx` | `verified_passed` | `22.000s / 22.000s` (`delta=0.000s`) | `-21.9 / -5.3 dB` | `3,465,463 B` · `5d938efd60db8a7cbfa7551dd52745a3a3e8b1b99c0c5849f035fd8eb6555943` |

- **Go 音频治理与 fail-closed 单测**（`internal/api/motion_user_templates_audio_test.go` + `internal/motion/templates/user_adapters_test.go`）：
  - 双模板官方 `AudioPlan` 导出返回 `mixed_licensed_bgm_with_licensed_sfx` + `verified_passed` + `syntheticSfxCount=0`；
  - 篡改 SHA-256 返回 `HTTP 422` 且不落盘 MP4；
  - SQLite 中 `license="license_unknown"` 音频资产返回 `HTTP 422` 且不落盘 MP4；
  - SQLite 中 `production_asset` + `verified=true` + `license="MIT"` + 三方 SHA-256 一致的音频资产返回 `HTTP 201` + `mixed_licensed_audio` + `verified_passed`。
- **真实 MotionStudio Chromium E2E**（`scripts/test_motion_studio_user_html_templates_e2e.py`）：`PASS`（`CONFIGURED_WITH_LICENSED_AUDIO` 状态栏、双模板实例化、播放/暂停/重播、Local Patch/Undo、跨模板清理与 MP4 导出全绿）。

## 5. 本地音频试听与 A/B 对比工作台及维护者实听结果（交付物 7）

- 脚本：`scripts/user_template_audio_workbench.py`（本地服务 `http://127.0.0.1:8766/`，已修复点击评分重建 DOM 导致视频/音频中断的问题）
- 维护者实听评审记录（`data/motion-quality/q8-user-templates-licensed-audio-20261231/user-template-audio-audition-scores.json`，`2026-12-31T05:37:43Z`）：
  - **`tpl-star-rain-newyear`**：评分 **`2 / 5`**（偏好候选 A），评语：程序化音轨过于像 AI 合成音频，且 16s 音频听感存在噪音。
  - **`tpl-christmas-code-letter`**：评分 **`2 / 5`**（偏好候选 A），评语：听感过于像 AI 合成音频，违和感强，未达到正式模板听感要求。
- **冻结结论**：工程链路（资产治理、三方 SHA-256、`license_unknown` 拦截、FFmpeg/FFprobe 门禁、16:9/9:16 混音导出、工作台持久化）已验证通过；但程序化合成音轨听感 **`FAIL / REJECTED_BY_MAINTAINER`**，停止继续调整合成参数，等待维护者提供真实商用授权配乐素材或下一步指示。
