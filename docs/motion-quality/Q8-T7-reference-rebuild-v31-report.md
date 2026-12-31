# Canvloom 预制动效模板参考样本分析与跨年模板 v3.1.0 重构验收报告

> **重要边界声明**：本报告仅记录 `tpl-newyear-code-rain-fireworks v3.1.0-reference-rebuild` 的参考样本分析、8 镜头 + 7 可复用特效模块重构架构、许可证审计、零付费工程验证与导出证据。**历史结论保持原样不变**：`Q8.4 = NOT_ACHIEVED`、`artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL`、T5 双模板盲评冻结结论 `FAIL / NOT_ACHIEVED`（`2.75/5`、商用 `0/7`）、T6-B0 五秒高潮原型盲评冻结结论 `FAIL / NOT_ACHIEVED`（`1.61/5`、视觉冲击三项 `1/5`）。工程验证通过不代表人工艺术质量已经通过；最终艺术质量结论待维护者在 Tab 13 审片工作台独立评分确认。

## 1. 两份本地参考样本技术拆解与许可证审计（交付物 1 & 6）

两份维护者提供的参考 HTML 样本已仅隔离存放于本地受 `.gitignore` 忽略目录 `.local/reference-motion-templates/`（已通过 `git check-ignore -v` 验证未纳入 Git 跟踪），**零字节原样复制到生产代码或公开仓库**。

### 1.1 参考样本结构与可提取机制对比

| 维度 | `星雨迎新_2027_可编辑模板.html`（5,074 B） | `Christmas.html`（680,968 B） | `v3.1.0-reference-rebuild` 提取与重构方式 |
| --- | --- | --- | --- |
| 画布与视觉基调 | 1920×1080 Canvas，深紫梅径向夜空（`#240d2d`→`#05020a`）+ 玫红代码雨（`#d83d91`）+ 香槟金文字（`#f8d8a5`）+ 底部光斑地平线 | 深冬夜空 + 水面镜像反光 + 8 角星光弧线坠落 + 螺旋三维发光粒子束 | 融合深紫蓝夜空、动态着色光学辉光精灵库（`rainGlow` / `textGlow`）、底部光斑带与水面反光 |
| 时间线与因果关系 | 代码雨 → `23:59:57..59` 午夜倒计时 → 粒子形成 `2027` → 多祝福语顺序粒子重组 | 交互开卡 → 左上角逐行代码打字 → 8 角星光弧线坠落击中水面 → 5 层透视水波涟漪 + 水平扫描反光 → 粒子沿抛物线形成祝福语 | 拆分为 **8 个独立镜头模块**（`S01_code_rain_intro` .. `S08_greeting_lockup`）+ **7 个可复用特效模块** |
| 随机性与确定性 | 使用 `Math.random()`（不可复现） | 内置固定种子 LCG PRNG（`seed=777`） | 100% 统一替换为确定性 `mulberry32(seed)`，**零 `Math.random()`** |
| 交互与可编辑性 | 年份、多祝福语、颜色、密度、速度、重播、配置 JSON 导出、本地音频选择 | 拆卡交互、重播（`↻`）、音乐开关（`♫`） | 扩展为 **15+ 可编辑字段** + `ApplyTemplatePatch` + Undo + `replay()` / `toggleAudio()` / `exportConfigJson()` |
| 字体与音频许可证 | 无内嵌字体/音频（使用系统字体） | **内嵌 Base64 OTF 字体（`URW++ Z003 Medium Italic`, © 2014 URW++）与 Base64 MP3（`Lavf61.7.103`），商业再分发许可未确认** | **严格隔离，零字节复制**；生产模板仅使用系统无衬线/等宽字体与 Canvloom 既有 MIT 音轨（14 节点事件混音） |

### 1.2 音轨与素材许可证清单（交付物 6）

- **参考样本内嵌字体/音频**：`Christmas.html` 内的 `Z003-MediumItalic` OTF 与内嵌 MP3 均未确认 MIT/商用再分发授权，**严禁进入公开仓库或生产模板**（已在 `.local/` 隔离）。
- **生产音频**：继续复用 Canvloom 原创 MIT 电子跨年原型配乐与 6 个音效素材（`frontend/public/motion/audio/t5/*.mp3`），全部具备明确 `License: MIT` 与 SHA-256 校验，通过 FFmpeg 14 节点 `adelay` + `amix` + `alimiter` 精确混音（仍明确标注为原型配乐，非商业版权配乐库）。

## 2. 8 镜头 + 7 可复用特效模块架构设计（交付物 2 & 3）

```text
Go Authoritative TemplateRegistry (`internal/motion/templates/newyear_fireworks.go`)
  ├── TemplateSpec (v3.1.0-reference-rebuild, 22 Slots, 8 ShotSpecs, 8 ObjectGraphNodes, 7 TransitionEdges, 14 AudioCues)
  ├── Strict CSP + sandbox="allow-scripts" + <img id="cv-governed-logo"> (Zero external network)
  └── Modular Frontend Runtime (`frontend/public/motion/templates/newyear_v3/`)
        ├── 7 Reusable Effect Modules (`effects/`):
        │     1. CodeTextAnimator.js   — 3 层景深发光代码雨 + 左上角语法高亮逐行打字与闪烁光标 + 地平线光斑带
        │     2. StarDropEffect.js     — 8 角发光星光从画外沿二阶贝塞尔弧线坠落 + 星尘尾迹 + 撞击耀斑
        │     3. RippleEffect.js       — 5 层交错透视水波椭圆涟漪 + 水面扫描反光 + 因果扰动代码雨坐标
        │     4. ParticleFormation.js  — 确定性离屏字形采样 + 抛物线弧（q=4f(1-f)）粒子重组
        │     5. GreetingReveal.js     — 多条祝福语（新年快乐→岁岁安康→事事顺意）顺序粒子重组与暖金光扫
        │     6. ClimaxBurst.js        — 远/中/近 3 波次 4 形态光学烟花 + 二次裂变星火 + 底部水面反光
        │     7. ClosingLockup.js      — 无缝暖金余晖落版 + 日期标尺 + 可选受治理 Logo / 8 角星回退徽标
        ├── Shared Deterministic Engine (`engine.js`):
        │     mulberry32(seed) + 动态 rainColor/textColor 光学精灵库 + 16:9/9:16 相机系统 + 实时探针 + Local Patch/replay/toggleAudio/exportConfigJson
        └── 8 Modular Shot Scripts (`shots/`):
              S01_code_rain_intro (0.0–2.4s) → S02_star_or_particle_drop (2.0–4.2s) →
              S03_keyword_reveal (3.8–6.6s) → S04_countdown (6.4–9.4s) →
              S05_particle_launch (9.0–12.0s) → S06_fireworks_burst (11.8–15.6s) →
              S07_year_particle_formation (15.2–17.8s) → S08_greeting_lockup (17.4–20.0s)
```

## 3. TemplateSpec / ShotSpec / ObjectGraph 与可编辑字段验证（交付物 4 & 5）

- **Go 权威模板规格**：`tpl-newyear-code-rain-fireworks` 版本 `3.1.0-reference-rebuild`，`ValidateTemplateSpec` 通过，`8` 个 `ShotSpec`（`seekSafe=true`、`deterministicSeed>0`）、`8` 个 `ObjectGraphNode`、`7` 条 `TransitionGraph` 因果边、`14` 个定时 `SFXCues`。
- **15+ 可编辑字段 Local Patch 与 Undo 验证**（`internal/motion/templates/newyear_t7_test.go`）：
  - 覆盖字段：`year`、`keywords`、`greeting`、`greetings`（多条祝福语）、`dateText`、`subtitle`、`palette`、`rainColor`、`textColor`、`codeCharset`、`fireworkColors`、`countdownBeat`、`countdownEnabled`、`particleTextEnabled`、`particleDensity`、`particleSpeed`、`visualIntensity`、`logoUrl`、`audioPlan`。
  - 实测结果：固定种子重复渲染 HTML SHA-256 比特一致；Patch 修改后 HTML SHA-256 变化且实际像素变化 `editedFieldVisualDeltaMAD_19_5s = 10.014`；Undo 精确恢复修改前 HTML SHA-256；缺失 `logoUrl` 自动回退至 8 角星光学徽标（`FallbackUsed=true`）。

## 4. 真实 Chromium 沙盒与 FFmpeg / FFprobe 导出验证（交付物 7–11）

实测脚本：`scripts/verify_and_export_t7_template.py`（批次 `q8-t7-v31-reference-rebuild-20261229`，`0` 付费模型调用）。

| 验证变体 | 分辨率 | JS/Page 错误 | 外部网络 | 探针对象数 | Seek 确定性 (`14.4s`) | 视频/音频编码与时长差 | MP4 体积 & SHA-256 | 结论 |
| --- | --- | ---: | ---: | ---: | --- | --- | --- | --- |
| `16_9_default_1080p` | `1920×1080` | `0 / 0` | `0` | `12`（含 `star_drop_ripple`） | `EXACT MATCH` | `h264 + aac`, `20.0s / 20.0s`, `delta=0.0s` | `12,709,329 B` · `79e31bd61b3d4c77c28590bdcd61aad2b0e564bd034195e7df78ac142abb00ac` | `PASS` |
| `9_16_portrait` | `540×960` | `0 / 0` | `0` | `12` | `EXACT MATCH` | `h264 + aac`, `20.0s / 20.0s`, `delta=0.0s` | `6,503,083 B` · `d9d0e957c9f651c3a3f106fb407ab378321bcf7e85533f49531c015e85f24643` | `PASS` |
| `16_9_edited_2028` | `960×540` | `0 / 0` | `0` | `12` | `EXACT MATCH` | 关键帧验证（`year=2028`, `rainColor=#38bdf8`, `countdownEnabled=false`） | `editedDeltaMAD = 10.014` | `PASS` |
| `16_9_light_theme` | `960×540` | `0 / 0` | `0` | `12` | `EXACT MATCH` | 关键帧验证（`themeMode=light`） | 11 关键帧非空 | `PASS` |

- **必测时间点抽帧**：`0.0s, 2.0s, 3.2s, 5.0s, 8.6s, 10.0s, 14.4s, 15.0s, 16.8s, 19.5s, 20.0s` 全部非空（`stdLuma` 4.17–50.40）。
- **预览帧 vs 导出解码帧一致性**：`16:9` `14.4s` 对比 `MAD = 4.035`；`9:16` `14.4s` 对比 `MAD = 8.004`；解码帧动态变化 `0.5s→14.4s MAD = 13.02`、`14.4s→19.5s MAD = 21.567`。
- **关键帧人工视觉自检**：检查 `t_19.5s.png` 时发现 `ClosingLockup.js` 原 `fillRect(0, H*0.58, ...)` 存在底部径向光晕裁切横线，已立即修复为全屏无缝径向光晕并重导验证通过。

## 5. 预算与模型调用账本（交付物 12）

| 指标 | 本轮实际使用 | 授权上限 | 状态 |
| --- | ---: | ---: | --- |
| 图像模型调用 | `0` | `8` | 零付费完成 |
| 音频模型调用 | `0` | `2` | 零付费完成 |
| 文本模型调用 | `0` | `4` | 零付费完成 |
| 文本模型 Token | `0` | `80,000` | 零付费完成 |
| 新增直接费用（USD） | `0` | — | 零付费完成 |

## 6. 审片工作台与人工验收边界（交付物 13 & 14）

- **审片工作台入口**：复用 `scripts/motion_review_workbench.py` Tab 13（`http://127.0.0.1:8765/?tab=t7`），已升级至 `v3.1.0-reference-rebuild`（批次 `q8-t7-v31-reference-rebuild-20261229`），支持 16:9 与 9:16 同步播放、独立音轨试听、8 镜头一键跳转（`S01`～`S08`）、独立评分 JSON 持久化与导出。
- **验收状态**：**工程验收 `PASS`；人工艺术质量待维护者在 Tab 13 完成评分后判定**（不以工程通过代替艺术质量结论；不继续制作第二个完整模板；PR #51 保持 `DRAFT`、`VERSION = 0.5.0`）。
