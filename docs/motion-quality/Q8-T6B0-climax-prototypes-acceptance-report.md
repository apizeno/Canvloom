# Canvloom T6-B0 三套跨年方案真实五秒高潮原型验收与分镜差异报告

> **阶段状态**：`T6-B0 工程与真机导出验证 PASS · 等待维护者匿名审片拍板（STOP_AND_WAIT_FOR_DECISION）`  
> **批次标识**：`q8-t6b0-climax-prototypes-20261229`  
> **产品版本**：`0.5.0`（PR `#51` 保持 `OPEN / DRAFT`，默认策略保持 `Static Compatibility`）  
> **历史结论保持不变**：`Q8.4 = NOT_ACHIEVED`、`artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL`、T5 双模板盲评冻结为 `FAIL / NOT_ACHIEVED`（`2.75/5`，商业可用 `0/7`）。本阶段工程验证通过不代表艺术质量已自动通过，最终方向须由维护者在 Tab 12 观看三条匿名五秒真实视频后拍板。

---

## 一、三套五秒高潮原型源码、MotionSpec 与对象清单

所有原型均独立部署于 `frontend/public/motion/prototypes/t6b0/`，不覆盖现有正式模板；100% 由 Canvloom 真实运行时（`canvloom-runtime.js` + Canvas 2D 实时粒子/3D 投影/加法体积光晕 + 确定性 `mulberry32` 随机种子 + Strict CSP + `sandbox="allow-scripts"`）驱动，**零静态分镜图拼接、零 `<img>` 标签、零 `background-image` 背景铺图**。

| 原型 ID | 匿名编号（评分前隐藏） | 入口源码 | MotionSpec | 固定种子 | 8 项运行时可识别对象（`data-cv-obj`） |
| --- | --- | --- | --- | ---: | --- |
| `t6b0_cosmic_reboot` | `T6B0-P02` | `frontend/public/motion/prototypes/t6b0/t6b0_cosmic_reboot/index.html` | `.../t6b0_cosmic_reboot/motion-spec.json` | `202701` | `background`, `particleSystem`, `countdown`, `fireworkEmitter`, `yearText`, `lightBurst`, `cameraOrViewport`, `audioCue`（8/8） |
| `t6b0_midnight_awakening` | `T6B0-P03` | `frontend/public/motion/prototypes/t6b0/t6b0_midnight_awakening/index.html` | `.../t6b0_midnight_awakening/motion-spec.json` | `202702` | `background`, `particleSystem`, `countdown`, `fireworkEmitter`, `yearText`, `lightBurst`, `cameraOrViewport`, `audioCue`（8/8） |
| `t6b0_archive_of_tomorrow` | `T6B0-P01` | `frontend/public/motion/prototypes/t6b0/t6b0_archive_of_tomorrow/index.html` | `.../t6b0_archive_of_tomorrow/motion-spec.json` | `202703` | `background`, `particleSystem`, `countdown`, `fireworkEmitter`, `yearText`, `lightBurst`, `cameraOrViewport`, `audioCue`（8/8） |

---

## 二、统一五秒时间轴与三套独立运动因果验证

统一导出规格：`16:9` · `960×540` · `24fps` · `5.0s`（120 帧）· 确定性 `seek(t)`：

| 时间段 | 阶段 | 原型 A（数字宇宙） | 原型 B（未来城市） | 原型 C（时间档案馆） |
| --- | --- | --- | --- | --- |
| `0.0–0.8s` | 建立空间 | 三层深空星野 + 1280 枚代码星尘从空间深处浮现 | 雨夜暗城仅零星窗口与水面反光，细雨轻落 | 54 张带铭文玻璃记忆碎片在 3 层景深以不同速度漂浮 |
| `0.8–2.4s` | 累积运动 | 代码星尘受中心引力明显加速旋转汇入双色旋涡 | 建筑窗口与街道光流由外向内逐级点亮汇聚至地标塔尖 | 黄铜机械星盘时间闸门开启并将所有记忆碎片吸入核心 |
| `2.4–3.0s` | 倒计时临界点 | 3-2-1 能量投影压缩至白热奇点，2.92–3.00s 屏息 | 镜头推向地标塔尖，3-2-1 + 垂直光柱充能后屏息 | 时钟归零 XII + 3-2-1 锁定，2.68–3.00s 明确屏息停顿 |
| `3.0–4.2s` | 高潮爆发 | 广角拉远 + 震屏 + 超新星烟花爆发，同一批余烬粒子重组为 `2027` | 7 组烟花在全城上空爆发并同步倒映于湿润水面，360 架无人机升空拼出 `2027`，镜头大幅拉远 | 强光爆穿越时间闸门完成空间切换（暗室→镜湖夜空），记忆碎片从另一侧飞出化作花雨并重组为衬线体 `2027` |
| `4.2–5.0s` | 余韵与落点 | 粒子锁定发光 `2027`，行星黎明金边升起，外围余烬飘落 | 水波倒影与烟花余烬收束，全景呈现辉煌城市天际线 | 镜湖水面映照花雨与升空暖灯，留出柔和余光 |

---

## 三、Chromium 隔离沙盒、对象探针、FFmpeg / FFprobe 实测结果

由 `python scripts/verify_and_export_t6b0_prototypes.py` 在真实无头 Chromium（`sandbox="allow-scripts"`，无 `allow-same-origin`）执行，全部本地证据落盘于 `data/motion-quality/q8-t6b0-climax-prototypes-20261229/t6b0_verification_evidence.json`：

| 原型 ID | Console/Page Errors | 静态拼图检测 | 对象探针 (`3.2s`) | 确定性重复 Seek (`3.2s`) | MP4 编码与时长 | MP4 大小 (Bytes) | 解码帧动效 MAD (`2.5s→3.2s`) | MP4 SHA-256 | 工程结论 |
| --- | :---: | :---: | :---: | :---: | --- | ---: | ---: | --- | :---: |
| `t6b0_cosmic_reboot` | `0 / 0` | `false`（0 `<img>`） | `8/8` | `EXACT MATCH` | H.264+AAC · `960×540` · `24fps` · `5.0s` | 5,424,833 | `70.807` | `f038fcc2393caf411625dde8634d30c75e12a4ce5b2525a2b9e4ba212efec352` | `PASS` |
| `t6b0_midnight_awakening` | `0 / 0` | `false`（0 `<img>`） | `8/8` | `EXACT MATCH` | H.264+AAC · `960×540` · `24fps` · `5.0s` | 4,094,392 | `39.903` | `4d35cb9dcff5607e83a059d21f49b6a407c67c55fe1debb174f49de424423c19` | `PASS` |
| `t6b0_archive_of_tomorrow` | `0 / 0` | `false`（0 `<img>`） | `8/8` | `EXACT MATCH` | H.264+AAC · `960×540` · `24fps` · `5.0s` | 4,392,945 | `70.640` | `01fb49f0d6ae562969f9eb4519d797121434a1526dbe464a126ca705cbf90777` | `PASS` |

- 关键时间点截图（`0.0s`、`1.0s`、`2.5s`、`3.2s`、`4.5s`、`5.0s`，共 18 张 PNG）均已保存于 `data/motion-quality/q8-t6b0-climax-prototypes-20261229/<prototypeId>/keyframes/`，且首中尾帧均非空、非静态单帧。

---

## 四、音频来源、许可与音画同步清单

本阶段使用仓库已有 MIT 原创程序化原型音轨（明确标记为 **MIT 原型测试音，非正式商业配乐**），通过 FFmpeg `filter_complex` + `adelay` + `amix` + `alimiter` + 淡入淡出精准对齐 5.0s 时间轴：

| 音频文件 | 许可与状态 | 大小 (Bytes) | SHA-256 |
| --- | --- | ---: | --- |
| `frontend/public/motion/audio/t5/t5_newyear_electronic_bgm.mp3` | MIT（Canvloom 原创原型音频，非正式商业配乐） | 401,285 | `a179b9aa29cf3a72d2039a81de55bf037358d812a417f1e60f48f8e617e890c2` |
| `frontend/public/motion/audio/t5/t5_ny_sfx_code_flow.mp3` | MIT（Canvloom 原创原型音频） | 45,498 | `e303cd1d3b878108e2c48192faf0f46b38a07769d2398c0357a50ab66ab71b72` |
| `frontend/public/motion/audio/t5/t5_ny_sfx_countdown_hit.mp3` | MIT（Canvloom 原创原型音频） | 16,241 | `537d2a8f224612f3763fdae18c60585dccd089c0a91f5f330c53b805010554a8` |
| `frontend/public/motion/audio/t5/t5_ny_sfx_launch_rise.mp3` | MIT（Canvloom 原创原型音频） | 23,555 | `0acbe75113ad47e37bfe702031029b44e7b98edfb22d1eb4a6e410d9c6079431` |
| `frontend/public/motion/audio/t5/t5_ny_sfx_firework_burst.mp3` | MIT（Canvloom 原创原型音频） | 37,138 | `1a12d0e18e368f8cf4073b2661044a29607f9cabc0274df16bb56425c6e27704` |
| `frontend/public/motion/audio/t5/t5_ny_sfx_greeting_bloom.mp3` | MIT（Canvloom 原创原型音频） | 45,498 | `22c0d563c4ecd1fbe2714e12d3d98c85b7a18a4c2769da3ea9a4f5907b61a087` |

---

## 五、T6-B0 付费调用与费用账本

- 新增图像调用：**`0 / 6`**
- 新增文本调用：**`0 / 3`**（`0 / 60,000` tokens）
- 新增音乐模型调用：**`0 / 1`**
- 本阶段新增付费费用：**`0`**（100% 零付费实时程序化渲染 + 已有 MIT 原型音频，未动用 T6-A 已耗尽的 `24/24` 额度）

---

## 六、T6-A 静态概念分镜 vs T6-B0 可执行实时原型差异报告（诚实评估）

本章节如实对比 T6-A 静态概念图与 T6-B0 纯程序化实时原型的真实落差，供维护者拍板时作为核心工程决策依据：

| 方案 | 实时原型已证实可落地能力 | 与 T6-A 静态概念图之间的真实落差 | 若进入下一阶段（T6-B1）的补齐路径 |
| --- | --- | --- | --- |
| **原型 A（数字宇宙）** | 1280 枚粒子加速聚合、奇点压缩、超新星多环爆炸、同批粒子物理重组 `2027` 与相机震屏全部丝滑确定性可运行 | 纯 Canvas 2D 粒子在“体积星云云雾质感”和电影级景深光斑上弱于 T6-A 静态图 | 升级为 Three.js + GLSL 体积星云/辉光 Bloom 后处理，几乎无需写实贴图即可逼近 T6-A 概念图质感（**最契合纯实时渲染**） |
| **原型 B（未来城市）** | 建筑窗口逐级点亮、街道光流汇聚、探照灯、7 组烟花同步湿润水面实时倒影、360 无人机编队 `2027` 与推拉镜头均真实跑通 | 程序化矩形楼宇轮廓偏矢量/赛博风格，与 T6-A 写实摄影级雨夜上海滩街道/持伞行人存在明显写实度差距 | 若追求 T6-A 写实都市质感，必须结合少量经过治理的局部建筑/街道分层纹理或轻量 3D 城市场景资产 + Three.js 实时水面反射着色器 |
| **原型 C（时间档案馆）** | 三层景深玻璃记忆卡片漂浮、黄铜星盘时间闸门吸入、明确屏息停顿、穿门空间切换（暗室→镜湖）、花雨与碎片重组 `2027` 全部连续跑通 | 纯 2D 绘制的黄铜星盘与镜湖缺少 T6-A 概念图中的哥特玻璃穹顶建筑细节、厚重金属反光与丰富花瓣粒子层次 | 需引入轻量 Blender 导出黄铜星盘/拱门 GLB 或高质感 PBR 金属纹理 + Three.js 体积丁达尔光柱才能达到概念图电影质感 |

---

## 七、三原型匿名对比工作台与停止声明

- 本地匿名对比工作台已接入 `scripts/motion_review_workbench.py` **Tab 12（`12. T6-B0 五秒高潮原型匿名对比`）**，地址 `http://127.0.0.1:8765/?tab=t6b0`。
- 评分前严格隐藏 A/B/C 身份（仅显示 `T6B0-P01`、`T6B0-P02`、`T6B0-P03`），提供三路同步播放/暂停/拖动、6 个关键时间点快速跳转、单轨试听、6 维度评分、文字评语、最终拍板、独立保存至 `q8-t6b0-prototype-blind-scores.json`、复制汇总与导出 JSON。
- **当前严格停止**：等待维护者观看三条真实五秒视频并决定（选定 A / 选定 B / 选定 C / 混合方案 / 全部否决）后再作下一步授权。
