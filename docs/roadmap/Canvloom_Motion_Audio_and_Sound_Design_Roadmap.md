# Canvloom Motion Audio & Sound Design — 独立音频专项开发路线图

> **专项定位：** 动效自动配乐、专业音效设计、可控音轨编辑、音画同步与确定性有声视频导出
> **适用项目：** [apizeno/Canvloom](https://github.com/apizeno/Canvloom)
> **研发顺序位置：** 排在 Q7 结项、Q8 整合发布、M9 Style DNA 2.0 之后（暂不强行指定 `Q9`/`Q10`/`M10` 编号，版本归属由维护者后续决定）
> **文档状态：** 已批准规划（**待授权实施**；当前未开始生产代码开发、未安装音频新依赖、未打包音频素材）
> **编制日期：** 2026-12-21

---

## 1. 专项目标与产品定位

本专项致力于使 Canvloom Motion Studio 具备**完整、专业、可控的动效声音制作能力**：包括自动配乐、事件级专业音效设计、多轨音频编辑、实时音画同步预览与确定性有声 MP4 导出。

**核心边界声明**：Canvloom 是本地优先的全模态创作画布与动效工作台，**不承担本地 AI 音频模型推理平台职责**。未配置任何付费音频生成 API 的普通用户，也必须能够依托经过严格许可审核的本地精品素材库，以**零额外模型费用**创作完整有声动效作品。

---

## 2. 维护者已确定的核心架构决策

### 2.1 必须坚持的能力与架构方向

1. **内置精选授权音频库**：内置小规模、高质感、经过严格许可证审计的背景音乐库（BGM）与音效库（SFX）。
2. **用户自主音频导入**：支持用户导入本地音乐、音效、录音及旁白，统一纳入现有 `internal/asset` 安全治理、MIME/大小校验与项目引用保护。
3. **Audio Director（智能音频导演）**：根据作品主题、情绪、节奏与场景结构规划音乐氛围与音效层次，避免无脑铺底或嘈杂堆砌。
4. **基于 MotionSpec 的事件级音效绑定**：直接复用 **MotionSpec 2.0** 的场景（`sceneId`）、对象（`objectId`）、生命周期（`lifecycle`）与全局时间轴，将入场、转场、强调、拆解、数据变化等关键事件精准绑定至时间点音效。
5. **向后兼容的 AudioSpec 协议**：建立结构化、可版本化的 `AudioSpec`（或复用现有等效结构化协议），清晰描述背景音乐轨、事件音效轨、旁白轨与混音参数，同时确保旧版无声作品 100% 兼容。
6. **可控专业音轨编辑与无损撤销**：支持独立音轨管理、音量增益、裁剪、淡入淡出（Fade In/Out）、多轨混音、旁白自动压低背景音乐（Auto-Ducking）以及与既有 Revision/Undo 体系一致的无损撤销。
7. **确定性有声 MP4 导出**：继续复用现有 **FFmpeg / FFprobe** 工具链，实现确定性音频重采样、时间对齐混音与有声 MP4 封装，并保留完整的无声作品导出路径。
8. **外部 AI 音频能力统一走 BYOK**：AI 音乐生成、AI 音效生成与 TTS 旁白统一复用 Canvloom 现有供应商配置、模型协议适配层、安全 HTTP 客户端、资产服务与预算硬上限治理；用户可自行接入商业音频 API，或自行部署 ACE-Step 等外部服务后通过兼容协议接入。

### 2.2 明确禁止事项（长期红线）

- **严禁**在 Canvloom 默认安装包或基础 Docker 镜像中内置大型 AI 音频模型或模型权重。
- **严禁**在 Canvloom 内建设本地 AI 音频模型下载器、权重管理器或 PyTorch / CUDA 音频推理运行环境。
- **严禁**因配乐功能强制用户配置额外付费音频模型（无音频 API 必须可用）。
- **严禁**未经用户明确授权自动发起收费音乐、音效或 TTS 模型调用。
- **严禁**重复建设独立于现有系统的资产管理系统、供应商路由系统或第二套时间轴引擎。

---

## 3. 成熟开源资源复用与研究候选（均须准入审计）

> **注意**：下列资源与工具均为**调研与候选清单**，不因列入本文即视为批准安装或打包发行；正式引入前均须完成许可证、包体体积、兼容性与安全准入审计。

### 3.1 音乐与音效素材候选

- **音乐库候选**：Scott Buckley Music Library、Incompetech、Free Music Archive（仅限明确允许商用与独立再分发的单曲）。
- **音效库候选**：Kenney（CC0 游戏/UI 音效）、Freesound（严格筛选 CC0 / CC BY 且逐条核验权利的素材）、Wikimedia Commons（公共领域/CC0）。

### 3.2 音频生产与前端交互工具候选

- **后端合成与检测**：复用现有 **FFmpeg / FFprobe**（零新增后端二进制依赖）。
- **浏览器预览与轻量合成**：浏览器原生 **Web Audio API**；轻量程序化微音效候选 **ZzFX**、**Tone.js**；波形可视化交互候选 **wavesurfer.js**。

### 3.3 AI 音频模型定位（仅外部 API / 行业研究候选）

- **ACE-Step、Stable Audio、MusicGen、AudioGen、MMAudio** 等仅作为未来用户自托管外部 API 接入或行业技术研究参考，**绝不作为 Canvloom 本地生产运行依赖**。

---

## 4. 音频资产治理与许可红线

复用 **Q5 Reference Library 2.0** 与 **Q7 资产治理** 的成熟经验：

1. **双重权利核验**：每条内置音频素材必须同时核验**音乐作品著作权（Composition）**与**录音制品权（Master/Recording）**，以及商用权限、二次修改权限（裁剪/淡入淡出/混音）与随开源项目独立再分发权限。
2. **许可优先级**：优先采用可信 **CC0**、**公共领域（Public Domain）** 与 **CC BY**（配完整署名导出）素材。
3. **禁止打包范围**：严禁将非商用（NC）、禁止演绎（ND）、权利归属不明确或禁止独立再分发的音频直接打包进仓库或发行包。
4. **完整元数据与署名导出**：每条音频资产记录作者、原始来源 URL、许可证类型、SHA-256 校验和、修改记录、BPM/时长/声道元数据，并支持一键导出作品级第三方音频署名清单。
5. **体积控制策略**：初期采用**精选小规模素材库**，严格控制 Git 仓库、发行包与 Docker 镜像体积；后续可通过可选音频素材包按需扩展。

---

## 5. 建议实施里程碑（待授权后分阶段执行）

| 里程碑 | 名称 | 核心交付与边界 |
|---|---|---|
| **A0** | 现有音频架构、开源资源与许可证审计 | 盘点现有 `internal/asset`、FFmpeg 导出与前端播放器能力；完成首批候选音频库与工具的许可证及体积审计报告（零新增依赖） |
| **A1** | 音频资产、AudioSpec、同步预览与有声 MP4 导出 | 落地向后兼容的 `AudioSpec`、音频资产安全准入、前端 Web Audio 同步预览与 FFmpeg 确定性混音有声 MP4 导出（保留无声路径） |
| **A2** | Canvloom Audio Library 1.0 | 上线首批经严格许可审计的小规模精选 BGM + SFX 库（含标签、情绪、节奏、SHA-256 与署名导出） |
| **A3** | Audio Director 与事件级声音编排 | 基于 MotionSpec 2.0 场景/对象/生命周期自动匹配 BGM 与事件音效，实现**零额外模型费用**的自动配乐与音效同步 |
| **A4** | 用户自定义音乐/音效/TTS API（BYOK） | 复用现有供应商路由、协议适配与预算硬上限，按需支持用户自配商业或自托管（如 ACE-Step）音频生成 API |
| **A5** | 专业音轨编辑、混音与版本管理 | 独立音轨面板、音量/裁剪/淡入淡出、旁白 Auto-Ducking、与既有 Revision/Undo 一致的无损回退 |
| **A6** | 受控音频质量评测与人工盲评 | 开展固定视觉成片的受控音频消融评测与独立盲评工作台验收 |

---

## 6. 受控评测方法论（A6 验收纪律）

为避免将画面差异误判为音频收益，音频专项评测必须采用**固定视觉控制变量法**：

1. **固定同一批已渲染视觉 MP4**，在完全相同的画面上分别生成：
   - **对照组 1**：无声版本（Silent）；
   - **对照组 2**：仅自动配乐版本（BGM Only，零模型成本）；
   - **实验组 3**：自动配乐 + MotionSpec 事件级音效版本（BGM + Event SFX）；
   - **可选组 4**：叠加旁白与 Auto-Ducking 或 BYOK AI 音乐版本。
2. **复用独立盲评工作台**：支持多版本同步播放、音频切换、响度一致性校验（如 LUFS 指标）、音画同步精度检查、交互评分与独立 JSON 持久化，绝不覆盖历史视觉评测分数。

---

## T1 模板音频锚点与占位溯源进展（零付费原型）

在模板优先工作室 **T1 阶段**（`internal/motion/templates`），两个首批精品模板已按本路线图规范建立确定性事件级音频锚点与 `License` / `SHA256` 溯源字段（T1 仅使用合成测试音/静音占位，**未下载任何未知许可证外部音频**）：

- `tpl-newyear-code-rain-fireworks`：1 轨 BGM 占位（`fadeIn=0.6s`、`fadeOut=1.2s`）+ 8 个确定性 SFX 锚点（`code_rain_in`、`countdown_3/2/1`、`code_launch`、`firework_burst_1/2`、`closing_chime`）。
- `tpl-seaside-birthday-postcard`：1 轨 BGM 占位（`fadeIn=0.8s`、`fadeOut=1.2s`）+ 4 个确定性 SFX 锚点（`ocean_waves_bed`、`postcard_flip`、`photo_card_drop`、`postmark_stamp`）。
- 4 组 MP4（两模板各 16:9 与 9:16）已在 `scripts/test_q8_t1_templates_e2e.py` 中通过真实 `ffmpeg` 合成测试音 AAC 封装与 `ffprobe` 双流验证；**T2 阶段**进一步在 `internal/api/motion_export.go` 实现了 `audioPlan` 校验、真实 BGM 与真实 SFX 资产统一 fail-closed 治理（存在性、治理记录、`production_asset`、`verified=true`、有效许可证、`audio/*` MIME、SHA-256）、真实 SFX 经 `adelay` + `volume` + 可选 `afade` + `amix` + `alimiter` 接入 FFmpeg `filter_complex` 混音、未显式 `allowSyntheticAudioFixture=true` 时严禁隐式生成合成 SFX（缺失音频返回 `422 audio_missing` 或降级跳过）、精确音频状态与轨道计数（`mixed_licensed_bgm_with_licensed_sfx` / `mixed_licensed_bgm_with_synthetic_sfx` / `mixed_licensed_audio` / `mixed_synthetic_test_fixture`），以及落盘前 `ffprobe` fail-closed 门禁（合成测试音显式标记 `synthetic_test_fixture`、`not_commercial_audio`、`not_licensed_bgm`、`not_final_sound_design`）。真实精选授权商业音乐/SFX 素材库仍待后续许可审查与授权后接入。
