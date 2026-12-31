# Canvloom T7 跨年代码雨与烟花专业预制动效模板验收与版本对比报告

> **阶段状态**：`T7 工程实现、Chromium/FFmpeg 验证与 16:9/9:16 20s 导出 PASS · 等待维护者首轮人工审片（STOP_AND_WAIT_FOR_REVIEW）`  
> **模板标识**：`tpl-newyear-code-rain-fireworks` · **`v3.0.0-t7`**  
> **批次标识**：`q8-t7-newyear-template-20261229`  
> **产品版本**：`0.5.0`（PR `#51` 保持 `OPEN / DRAFT`，默认策略保持 `Static Compatibility`，模板保持 opt-in）  
> **历史冻结结论（绝不覆盖）**：
> - T5 双模板人工盲评：`FAIL / NOT_ACHIEVED`（8 条均分 `2.75/5`，跨年 `3.00/5`，生日 `2.44/5`，商用率 `0/7`）
> - T6-B0 三套五秒高潮原型盲评：`FAIL / NOT_ACHIEVED`（18/18 项总均分 **`1.61/5.00`**，三条视觉冲击均为 **`1/5`**；原型 C `2.67/5`、原型 B `1.17/5`、原型 A `1.00/5`）
> - 当前 `artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL`、历史 `Q8.4 = NOT_ACHIEVED`。工程测试通过绝不代替人工艺术质量结论。

---

## 一、T7 预制专业镜头模块架构（`v3.0.0-t7`）

彻底放弃由模型临时拼装整页 HTML 动画，改为由权威 Go `TemplateRegistry` 托管 `TemplateSpec` + 7 镜头 `ShotSpec[]` + 因果 `ObjectGraph` + `TransitionGraph` + 独立 7 镜头渲染模块（`frontend/public/motion/templates/newyear_v3/`）：

| 镜头 | 时间范围 | 模块源码 | 相机状态 | 视觉因果与对象衔接 |
| --- | --- | --- | --- | --- |
| **S01** | `0.0s–2.8s` | `frontend/public/motion/templates/newyear_v3/shots/s01_code_rain.js` | 缓慢前推 `0.95→1.03` | 远/中/近三层景深代码雨 + 预渲染光学辉光头部 + 边缘微环境光 |
| **S02** | `2.4s–6.2s` | `frontend/public/motion/templates/newyear_v3/shots/s02_keywords.js` | 纵深推进 `1.03→1.08` | 7 个年度关键词（米兰冬奥会、春晚机器人、AI 智能体、美加墨世界杯、名古屋亚运会、你我在线、记忆打包）多深度入场，以动态贝塞尔发光粒子流互联 |
| **S03** | `6.0s–9.4s` | `frontend/public/motion/templates/newyear_v3/shots/s03_countdown.js` | 聚拢推镜 + 节拍脉冲 | 关键词与代码向中心压缩，6.5–7.0s 短暂停顿后 `3 (7.0s)` / `2 (7.8s)` / `1 (8.6s)` 同步冲击波、变形镜头光晕与粒子反冲 |
| **S04** | `9.0s–12.5s` | `frontend/public/motion/templates/newyear_v3/shots/s04_launch.js` | **仰拍跟镜 `panY: +42→-26`** | S01 代码列转化为带弧线重力拖尾与尾焰微粒的升空火箭光束，平滑过渡至高空烟花区 |
| **S05** | `12.0s–16.2s` | `frontend/public/motion/templates/newyear_v3/shots/s05_fireworks.js` | 广角高潮 + 波次震屏 | 3 层景深 × 3 波次（`12.2s / 13.4s / 14.8s`）× **4 种独立烟花形态**（环形土星环、花冠菊花、放射星芒、不规则流星），含大气云层闪光与二次碎裂星芒 |
| **S06** | `15.5s–18.5s` | `frontend/public/motion/templates/newyear_v3/shots/s06_year_coalesce.js` | 稳镜锁定 `0.96→1.00` | S05 烟花余烬先经历 0.7s 不确定旋涡，再磁吸重组为动态采样的呼吸发光 `2027`（修改年份自动重采样目标点） |
| **S07** | `18.0s–20.0s` | `frontend/public/motion/templates/newyear_v3/shots/s07_blessing_coda.js` | 余韵静守 `1.00→1.02` | 余烬光带横扫裁切显现 `新年快乐`（非简单淡入）、`2027.01.01`、可选副标题与受治理 Logo（缺省星芒徽章），保留活态余光至 `20.0s` |

- **共享光学引擎**：`frontend/public/motion/templates/newyear_v3/engine.js`（预渲染 8 色光学辉光精灵与水平变形镜头光晕、因果对象池、16:9/9:16 原生响应式布局、11 项实时运行时探针 `window.__canvloomT7Probe()`）。
- **权威 Go 契约与 10 字段 Local Patch + Undo**：`internal/motion/templates/spec.go`、`registry.go`、`newyear_fireworks.go`、`newyear_t7_test.go`（支持修改年份、年度关键词、祝福语、日期、副标题、主色调、代码字符集、烟花颜色、倒计时节拍、Logo 与音频计划，且 Undo 恢复完全一致的 HTML SHA-256）。

---

## 二、Chromium 隔离沙盒、FFmpeg / FFprobe 与可编辑性实测证据

由 `python scripts/verify_and_export_t7_template.py` 通过真实 Go 后端 `/api/v1/motion/templates/instantiate` 接口 + 无头 Chromium `sandbox="allow-scripts"` 执行，完整 JSON 证据见 `data/motion-quality/q8-t7-newyear-template-20261229/t7_verification_evidence.json`：

| 变体 | 分辨率与画幅 | JS/Page 错误 | 外部网络请求 | 探针识别对象 | 确定性重复 Seek (`12.5s`) | 导出 MP4 编码与时长 | 音视频时长差 | MP4 大小 (Bytes) | MP4 SHA-256 | 工程结论 |
| --- | --- | :---: | :---: | :---: | :---: | --- | :---: | ---: | --- | :---: |
| `16_9_default_1080p` | `1920×1080` (`16:9`) | `0 / 0` | `0` | `11/11` | `EXACT MATCH` | H.264+AAC · `24fps` · `20.0s` | `0.000s` | 15,433,430 | `650cf25afc7d1f46b0fa8bbc0d8a82b8a13bf5e2ec8acd2c815e2fbc12745970` | `PASS` |
| `9_16_portrait` | `540×960` (`9:16` 原生竖屏) | `0 / 0` | `0` | `11/11` | `EXACT MATCH` | H.264+AAC · `24fps` · `20.0s` | `0.000s` | 7,255,779 | `911ac04b308213e4d3ece6b952792d8be4c486b5cd05fd2bdf4637cc239af965` | `PASS` |
| `16_9_edited_2028` | `960×540` (`year=2028`, `warm_gold_gala`) | `0 / 0` | `0` | `11/11` | `EXACT MATCH` | 关键帧差值验证（`19.5s` MAD = **`20.992`**） | N/A | N/A | N/A | `PASS` |
| `16_9_light_theme` | `960×540` (`themeMode=light`) | `0 / 0` | `0` | `11/11` | `EXACT MATCH` | 关键帧与深浅主题兼容验证 | N/A | N/A | N/A | `PASS` |

---

## 三、12 节点音频计划与许可治理清单

全部使用仓库已有 MIT 原创原型音频（明确标注为 **MIT 原型音频，非商业授权配乐**），按规范精确对齐 12 个时间点（`0.0s`, `2.4s`, `6.5s`, `7.0s`, `7.8s`, `8.6s`, `9.2s`, `12.2s`, `13.4s`, `14.8s`, `16.2s`, `18.2s`）：

- BGM：`builtin:t5/t5_newyear_electronic_bgm.mp3`（MIT，`sha256=a179b9aa29cf3a72d2039a81de55bf037358d812a417f1e60f48f8e617e890c2`）
- 12 项定时 SFX 锚点：`t5_ny_sfx_code_flow.mp3` (`0.0s`)、`t5_ny_sfx_dotmatrix_tick.mp3` (`2.4s`)、`t5_ny_sfx_cmd_exec.mp3` (`6.5s`)、`t5_ny_sfx_countdown_hit.mp3` (`7.0s / 7.8s / 8.6s`)、`t5_ny_sfx_launch_rise.mp3` (`9.2s`)、`t5_ny_sfx_firework_burst.mp3` (`12.2s / 13.4s / 14.8s`)、`t5_ny_sfx_greeting_bloom.mp3` (`16.2s / 18.2s`)。

---

## 四、付费调用与费用账本

- 新增 GPT-Image-2 调用：**`0 / 8`**
- 新增音频模型调用：**`0 / 2`**
- 新增文本/多模态调用：**`0 / 4`**（`0 / 80,000` tokens）
- 本阶段新增费用：**`0`**（未继承 T6-A 已耗尽的 `24/24` 额度）

---

## 五、T6-B0 五秒原型 vs T7 专业预制模板对比报告

| 对比维度 | T6-B0 三套五秒原型（盲评 `1.61/5 FAIL`） | T7 `tpl-newyear-code-rain-fireworks v3.0.0-t7` |
| --- | --- | --- |
| **视觉粒子渲染方式** | 基础 Canvas `arc()` 扁平圆点，导致“粗糙感”（视觉冲击三项均为 `1/5`） | 预渲染 8 色径向光学辉光精灵 + 水平变形镜头光晕 + 景深散景，彻底消除扁平圆点感 |
| **结构化镜头架构** | 单文件 5 秒脚本原型 | 权威 Go `TemplateSpec` + 7 个独立镜头模块（`S01`～`S07`）+ `ObjectGraph` + `TransitionGraph` |
| **烟花形态与层次** | 单一放射圆点扩散 | 3 层景深 × 3 波次 × 4 种独立几何形态（环形、花冠、放射、不规则流星）+ 二次碎裂 + 云层环境闪光 |
| **横竖屏适配** | 仅 16:9 (`960×540`) | 原生 16:9 (`1920×1080`) + 原生 9:16 竖屏重排（非中心裁切） |
| **可编辑性与 Undo** | 仅硬编码参数 | 10 字段 Local Patch + 不可变 Undo 快照 + 真实导出像素差值验证（`MAD=20.992`） |
| **人工艺术质量结论** | 已冻结为 `FAIL`（`1.61/5`） | **待维护者在 Tab 13 人工审片裁定**（门槛：6 项均 ≥ `4/5` 且商业可用 ≥ `1/1`） |

---

## 六、人工审片工作台与停止声明

- 本地人工审片工作台已接入 `scripts/motion_review_workbench.py` **Tab 13（`13. T7 跨年专业模板人工审片`）**，地址 `http://127.0.0.1:8765/?tab=t7`。
- 独立持久化至 `q8-t7-template-review-scores.json`（绝不覆盖历史 Q0～Q8、T5、T6-A、T6-B0 评分），提供横竖屏同步播放、9 个镜头快速跳转、单轨试听、6 项 ≥ 4/5 门槛自动判定、复制汇总与导出 JSON。
- **当前严格停止**：等待维护者完成第一轮人工审片后再决定是否推进后续模板扩展或 AI 选模板。
