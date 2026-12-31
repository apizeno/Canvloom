# Canvloom Local AI Runtime · 本地 AI 推理与混合创作专项正式研发路线图

> **中文名称**：Canvloom 本地 AI 推理与混合创作系统  
> **英文名称**：Canvloom Local AI Runtime  
> **适用项目**：[apizeno/Canvloom](https://github.com/apizeno/Canvloom)（MIT 许可证）  
> **当前产品版本**：`0.5.0`（默认策略保持 `Static Compatibility`，Q3～Q7 实验能力默认关闭）  
> **专项当前状态**：**规划完成 / 待实施授权**（L0 架构规划与 L1 实施授权严格分离；本文件经独立技术顾问复审收尾，**不代表** L1 已获授权，亦不代表已开发、已部署或已验证；本轮零生产代码改动、零大型依赖安装、零模型权重下载、零付费模型调用）  
> **编制日期**：2026-12-31（复审收尾修订：2026-12-31）

---

## 1. 项目背景与长期战略价值

Canvloom 的核心定位是**独立开源、供应商无关、本地优先（Local-First）的全模态 AI 无限创作画布与动效工作台**。截至 `v0.5.0`（Q8 实验性工程结项，PR #51），Canvloom 已具备完整的 BYOK（自带 API Key）多协议接入、模型注册表、AUTO/Manual 路由、SQLite 持久化异步任务调度、SHA-256 资产治理、可信沙盒 Motion Runtime、模板优先工程基座及 FFmpeg 导出能力。

随着开源多模态大语言模型（如 `Qwen4-35B-A3B`）与开源图像/视频生成模型（如 `Wan2.2`、`Qwen-Image`、`FLUX.1-schnell` 及受社区许可约束的 `MiniMax-H3`）在消费级或自托管 GPU 上逐步具备可用性，仅支持商业云端 API 已无法满足以下核心用户诉求：

1. **零商业 API 额度创作**：具备合适 GPU 硬件或自托管推理服务器的个人创作者、工作室与开源社区用户，希望在不持续购买商业 API 额度的前提下完成 AI 创作与视频制作。
2. **数据隐私与离线可控性**：涉及未发布产品素材、企业内部品牌资产或敏感创意稿件时，创作者需要确保提示词、参考图与生成成片不离开本地或私有受控网络。
3. **本地与云端优势互补（混合创作）**：将低频高复杂度的创意策划或视觉审查交给云端高阶模型，或将高频草图、分镜、批量生图/镜头生成交给本地模型，兼顾成本可控与成片上限。
4. **基础设施长期复用**：建设供应商无关的 Local AI Runtime，可在不破坏 Canvloom 轻量化核心包的前提下，为无限画布、Motion Studio、模板优先工作台及未来 M9 Style DNA 2.0、合规音频工作流和高级三维工作流提供统一的本地推理底座。

> **成本诚实声明**：本地零商业 API 费用**不等于**零成本。本地推理依然消耗 GPU/CPU 硬件购置成本、电力成本、大容量 SSD 权重存储空间与推理等待时间。Canvloom 在文档与产品界面中必须诚实呈现硬件门槛、磁盘占用与实测耗时，不夸大消费级设备的实际推理能力。

---

## 2. 产品目标及非目标

### 2.1 产品目标

1. **三种创作运行模式并存**：完整支持「完全本地模式」「云端 API 模式（既有 BYOK）」与「混合创作模式」，且运行模式与既有 `Fast / Standard / Pro` 创作预算档位保持正交独立。
2. **供应商与模型无关架构**：以 `Qwen4` 与 `MiniMax-H3` 组合为重点研究案例，但底层契约保持完全通用，任何符合 OpenAI-compatible API 或受控工作流适配器契约的开源模型（如 `Wan2.2`、`Qwen-Image`、`FLUX.1-schnell` 等）均可平滑接入。
3. **多模型协同与顺序显存调度**：支持本地语言/视觉模型、本地图像模型与本地视频模型按阶段顺序加载、卸载与协作，避免要求普通用户具备同时常驻全部大模型的企业级显存。
4. **保留 Canvloom 可编辑创作核心价值**：本地生成素材必须进入 `internal/asset` 治理体系，并与可编辑文字、程序化 GSAP/Three.js 动效、对象 ID 与生命周期、图层替换、版本历史、Local Patch/Undo 及确定性 FFmpeg 导出深度协作。
5. **已有环境优先复用、缺失能力按需安装（强制产品设计原则）**：优先连接并复用用户已部署的兼容推理服务（Ollama、llama.cpp、vLLM、ComfyUI 等）、已有兼容运行环境（Python、CUDA、ComfyUI、Blender）及已有本地模型权重目录；在格式兼容且许可允许时原位引用原始权重文件，**不重复下载、不强制复制、不重复启动同类引擎实例**；仅在缺失能力且经用户明确确认后才按需安装，绝不膨胀默认安装包与基础 Docker 镜像。

### 2.2 明确非目标（红线边界）

- **不自研底层推理引擎**：严禁从零重写 LLM 或扩散模型推理引擎，优先复用 `Ollama`、`llama.cpp`、`vLLM`、`SGLang`、`MLX`、`ComfyUI`、`Diffusers` 等成熟开源生态。
- **不内置大型权重与重型运行环境**：Canvloom 默认二进制包、前端包与基础 Docker 镜像（`deploy/Dockerfile`）严禁内置大模型权重、PyTorch、CUDA、Python 大型推理环境、ComfyUI 或 Blender。
- **不将受限社区许可模型设为全球默认**：不绕过任何模型许可证的地域限制、营收上限或再分发条款，不打包分发非自由再分发权重。
- **不重开 Q7/Q8 或提前实施其他专项**：本专项不修改 Q7/Q8 已冻结历史结论，不借机提前实施 M9 Style DNA 2.0、高级 AI 音乐生成（继续遵守音频专项非本地推理红线）或高级 AI 三维建模。
- **不静默切换付费模型**：完全本地模式下严禁静默回退至商业 API；混合模式下严禁因本地推理失败自动产生未经确认的商业调用费用。

---

## 3. 当前源码审计与可复用能力

基于 `main` 基线（Commit `847d3cd5429ffb6243a1dcda7b1c60353ae89dc8`，`VERSION = 0.5.0`）对仓库真实源码逐模块审计，明确现有能力复用、扩展与新增边界：

| 领域 | 现有源码路径 | 实际已具备能力 | 复用定性 | Local AI Runtime 改造要点 |
| --- | --- | --- | --- | --- |
| **供应商与通道** | `internal/provider/service.go` | Provider / Channel SQLite 持久化、`baseUrlMode`（`root/prefix/custom`）、Headers、TimeoutMs、MaxConcurrency、AES-256-GCM 凭据加密 | **直接复用 + 轻量扩展** | 增加 `runtimeKind`（`cloud` / `local_managed` / `local_external` / `remote_self_hosted`）与可选无 Key 认证标识，兼容本地免 Key 或 Bearer Token 服务 |
| **模型注册中心** | `internal/model/service.go` | `models` 表（`display_name`、`provider_id`、`channel_id`、`provider_model_id`、`modality`、`capabilities_json`、`param_schema_json`、`priority`、单价） | **直接复用 + 扩展** | 复用同一 `models` 表，新增迁移补充本地元数据（引擎兼容性、量化等级、磁盘/显存估算、许可标识、SHA-256、安装/运行状态、上下文上限），避免建设平行数据库 |
| **多协议适配器** | `internal/protocol/types.go`、`urlbuilder.go`、`adapters/openai/*`、`anthropic/*`、`gemini/*`、`fal/*` | OpenAI Chat / Responses / Images / Audio / Videos、Anthropic、Gemini、fal.ai Queue；`ChatMessage.Images` 多模态输入；`VideoSubmitRequest` 支持首尾帧与多参考资产 | **直接复用 + 扩展** | ① `openai.chat` 补齐 `ResponseFormat`（JSON Schema / `json_object`）与可选 `tools` 透传；② 新增受控 `comfyui.workflow` 图像/视频异步协议适配器 |
| **出站 SSRF 防护** | `internal/protocol/safenet.go` | `ValidateOutboundURL`、`NewSafeHTTPClient`、`NewSafeAssetHTTPClient`、`NewSafeOriginScopedAssetClient`（精确 `scheme + host:port` 范围放行私有/回环地址，始终阻断云元数据 IP `169.254.169.254`） | **直接复用 + 细化** | 严禁全局开启 `allowPrivate=true`；对经用户/宿主显式授权的本地或私有推理服务使用 Origin-Scoped 白名单客户端，确保重定向或非授权地址仍被阻断 |
| **BYOK 模型路由** | `internal/router/router.go` | `manual` 与优先级 `auto` 路由、按模态匹配协议与渠道、fail-closed 拒绝禁用或协议不匹配渠道 | **扩展** | 引入创作运行模式门禁（`local_only` / `cloud_api` / `hybrid`），在 `local_only` 下物理过滤所有非本地/非授权自托管渠道，杜绝静默云端回退 |
| **图像生成服务** | `internal/imagegen/service.go` | 统一生图/图生图/蒙版重绘入口、路由解析、本地资产持久化、`asset_governance` 写入、`asset_refs` 事务引用与 `usage` 记录 | **直接复用 + 扩展** | 接入本地图像适配分支（如 `comfyui.workflow`），保持完全一致的资产治理、诚实模型身份回填与 `billingStatus = local_zero_api_cost` 审计 |
| **异步任务调度** | `internal/scheduler/scheduler.go`、`hub.go` | SQLite 持久化任务状态机（`queued → submitting → polling → succeeded / failed / unknown / cancel_requested / canceled`）、崩溃重启恢复、SSE 实时事件流 `/api/v1/events` | **直接复用 + 扩展** | 扩展 `Task.Kind` 支持本地文生图/图生视频/模型下载任务，挂载 ComfyUI WebSocket 进度与 `/api/interrupt` 取消回调，保留崩溃恢复语义 |
| **资产治理与安全** | `internal/asset/service.go`、`governance.go`、`glb.go` | SHA-256 内容去重、MIME 嗅探、完整像素解码防解压炸弹（`8192px` / `33.5MP`）、`usageClass`（`production_asset` / `reference_only`）、`verified` fail-closed 门禁、`asset_refs` 防误删 | **直接复用** | 本地生成的图像与视频 100% 经由 `asset.Service` 落盘、校验并记录 `originKind=local_ai_generated`、实际模型/权重校验和与许可证元数据 |
| **用量与费用审计** | `internal/usage/service.go` | 记录 `providerId`、`modelId`、`modality`、`durationMs`、Token、`billingMode`（`actual/estimated/unknown`）与估算费用 | **扩展** | 新增 `executionScope`（`local` / `cloud`）与 `billingMode = local_self_hosted`（明确区分「本地零商业 API 费用」与「云端费用未知 `unknown`」） |
| **Motion Agent 编排** | `internal/motion/agent/orchestrator.go`、`mode_policy.go`、`q7_flags.go`、`budget.go` | `Fast/Standard/Pro` 模式矩阵、四态治理（`Requested/Configured/Available/ActiveInRun`）、`CapabilityDegradation` 降级记录、多阶段规划/实现/审片/修复 | **直接复用 + 扩展** | 保持 `Static Compatibility` 默认策略；将运行模式与预算档位解耦，在 `ModePolicy` 与 `RunReport` 记录本地/云端调用分布与显存切换耗时 |
| **外部扩展治理** | `internal/motion/blender/worker.go`、`install.go`、`internal/api/extensions.go` | P0-26 宿主管理员门禁（环境变量开关 + Admin Token / Loopback 限制）、`DetectDeploymentInfo`（区分本地/Docker/远程）、`OfficialInstallSpec`、SHA-256 校验、可取消安装进度、托管目录隔离、禁止卸载外部用户已装程序 | **核心蓝本扩展** | 抽象为通用 `internal/localruntime` 扩展与运行环境治理框架，复用完全一致的信任边界与部署检测模型 |
| **容器部署与导出** | `deploy/Dockerfile`、`deploy/docker-compose.yml`、`internal/api/motion_export.go`、`compose.go` | 三阶段 Alpine 极简镜像（仅含 Go 二进制 + 前端静态资源 + `ffmpeg/ffprobe`）、确定性视频合成与 `ffprobe` 门禁 | **直接复用** | 基础镜像零膨胀；额外提供可选 Docker Compose Profile 文档（连接宿主机或独立 GPU 容器），FFmpeg 导出链路直接复用 |
| **前端工作台与管理界面** | `frontend/src/features/providers/`、`models/`、`motion/BlenderExtensionPanel.tsx`、`tasks/TaskCenter.tsx` | 供应商弹窗、模型注册弹窗、Blender 扩展面板、实时任务中心、双语 i18n 与 `--cv-*` 深浅主题 | **扩展 + 新增统一中心** | 后续 L3/L5 阶段建设统一「模型与扩展中心」，严格遵循「研发过程必须透明，用户界面必须简洁」与 WCAG AA 对比度规范 |

**需新增的核心后端模块（规划草案，待 L0/L1 授权后再实施）**：

- `internal/localruntime/`：推理引擎统一生命周期契约（Adapter Registry）、受控进程管理、健康检查与显存卸载桥接。
- `internal/hardware/`：宿主机/推理节点硬件能力检测（CPU、GPU、VRAM、RAM、磁盘、CUDA/ROCm/Metal）与三类配置标签分离（官方推荐 / 理论估算 / 实测验证）。
- `internal/localsched/`：GPU 显存资源预留、顺序模型加载/卸载锁、下载与推理混合队列、OOM 检测与恢复、闲置释放策略。
- `internal/protocol/adapters/comfyui/`：面向 ComfyUI Headless API 的受控白名单工作流适配器（提交、WebSocket 进度、中断取消、产物拉取、显存释放）。

---

## 4. 现有开源生态研究

调研日期：**2026-12-31**。本专项坚持优先复用成熟开源生态，首期不要求同时支持所有引擎，优先选择维护成本最低、与 Canvloom 现有 OpenAI-compatible 协议与异步任务体系最兼容的方案。

### 4.1 本地语言与视觉推理（LLM / VLM）

| 推理引擎 | 开源许可证 | Qwen4 与轻量化模型支持 | 多模态输入（图/视频） | OpenAI 兼容 API 与原生能力差异 | 流式 / 结构化输出 / 工具调用 | 量化与 CPU/GPU 混合推理 | 平台兼容性 | 适用定位与维护成本 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Ollama** | **MIT** | 支持 `Qwen4-35B-A3B` 及常见 3B–14B 轻量 GGUF 模型（具体版本支持以实际目标版本核验为准，待实测） | 支持（图像等视觉模型经 `/v1/chat/completions` 与原生 API） | `/v1/chat/completions` **不原生支持 `keep_alive`**；仅原生 `/api/generate`、`/api/chat` 支持 `keep_alive`；且支持云端模型路由（配置 `OLLAMA_API_KEY` 或云端模型标签时可能外发云端） | 流式支持；支持 JSON Mode / JSON Schema 与 Tool Calling（能力随模型与版本变化，待验证） | GGUF 量化，自动 CPU/GPU 分层卸载 | Windows / Linux / macOS 全平台，官方 Docker 支持 | **首期优先验证对象**：连接用户已有实例维护成本最低，免 Python 环境 |
| **llama.cpp (`llama-server`)** | **MIT** | 支持 `Qwen4-35B-A3B` 及各类轻量 GGUF（含 `Q2_K`/`Q4_K_M`/`Q8_0` 及 N-gram 表 RAM/SSD 卸载；具体版本与硬件吞吐待实测） | 支持（`mmproj` 多模态视觉投影） | 原生 `/v1/chat/completions`、`/v1/models`；生命周期参数与 Ollama 不同，不共享 `keep_alive` 契约 | 流式、GBNF Grammar / JSON Schema 约束、工具调用 | 极强：支持 CPU-only、CUDA、ROCm、Vulkan、Metal 及混合分层卸载 | Windows / Linux / macOS 全平台，单二进制部署 | **首期连接与后续托管候选**：无守护进程黑盒，适合精确控制上下文与显存 |
| **vLLM** | **Apache 2.0** | 社区/官方支持 `Qwen4-35B-A3B`（以实际部署版本与 Model Card 核验为准，待实测） | 支持多模态视觉模型 | 原生 OpenAI 兼容 API；服务端模型常驻，不支持客户端随意卸载 | 流式、Guided Decoding（JSON Schema）、Tool Calling | FP8 / AWQ / GPTQ 等 GPU 量化；PagedAttention 高并发；弱 CPU-only | Linux 原生（Windows 仅 WSL2，macOS 实验性） | **服务器方案（外部连接支持）**：面向独立 Linux GPU 服务器与多人高吞吐场景 |
| **SGLang** | **Apache 2.0** | 支持 `Qwen4-35B-A3B`（具体版本待实测） | 支持多模态视觉模型 | 原生 OpenAI 兼容 API；服务端常驻 | RadixAttention 前缀缓存复用 + 结构化 JSON 输出 | FP8 / 量化支持，专注数据中心 GPU 吞吐 | Linux 原生（Windows 仅 WSL2） | **Agent 服务器候选（外部连接支持）**：适合多轮长前缀与严格 JSON 场景 |
| **MLX / `mlx-vlm` / `oMLX`** | **MIT** | 支持 `mlx-community` 量化模型与轻量模型（具体版本与 SSD 卸载效果待实测） | `mlx-vlm` 支持图像/视频多模态 | 通过上层 server 暴露 OpenAI 兼容接口，生命周期接口因封装而异 | 流式支持；结构化输出与工具调用依赖上层 server | 原生 Apple 统一内存高带宽利用率 | **仅 macOS Apple Silicon (M1–M4)** | **macOS 专属候选（外部连接）**：不作为首期强制托管依赖 |

**首期（L1）选型与能力差异声明**：

- **先验证用户价值，再扩展生态**：L1 优先验证**一种**成熟的用户已有兼容推理服务（如已部署 Ollama 或 `llama.cpp`），经既有 `openai.chat`（补齐 `response_format` JSON Schema 与多模态输入）完成真实本地动效生成与 MP4 导出，**不要求首期实现全引擎安装器或复杂生命周期管理器**。
- **严禁假定跨引擎统一生命周期能力**：Ollama 的 `keep_alive` 仅在其原生 `/api/*` 生效而不在 OpenAI 兼容 `/v1/chat/completions` 生效；vLLM / SGLang / 外部代理通常不开放客户端模型卸载。Canvloom 必须按引擎能力矩阵显式探测与降级，绝不假定所有 OpenAI 兼容端点支持统一加载/卸载。
- **长上下文与 KV Cache 治理**：模型权重体积、量化位宽、上下文长度与实际运行显存需求并不等同（KV Cache 随上下文长度与批量大小显著增长）；Canvloom 默认下发保守上下文上限（如 `8K`～`16K`，按模型与硬件档位调整），不提前承诺在消费级显存下启用超大上下文。

### 4.2 本地图像与视频生成

| 框架 / 方案 | 开源许可证 | 核心能力覆盖 | API 与任务控制真实边界 | 与 Canvloom 集成边界 |
| --- | --- | --- | --- | --- |
| **ComfyUI（Headless Server）** | **GPL-3.0**（核心源码；第三方 Custom Nodes 许可各异，需逐项独立核验） | 文生图、图生图、局部重绘、文生视频、图生视频、首尾帧控制（FLF2V）、多参考输入、视频+同步音频；支持 **Wan2.1/2.2、FLUX、Qwen-Image** 及社区模板 **MiniMax-H3** | `POST /prompt` 提交、`GET /queue` 队列、`GET /history/{id}` 产物、`GET /view` 下载、`WS /ws` 进度；**注意**：① 自托管原生 `POST /api/interrupt` 与 `POST /free` 均为**全局操作**，可能中断/清空共享实例上其他应用的任务；定向取消需核验版本/API 能力（如 Comfy API v2 `POST /api/v2/jobs/{id}/cancel` 或 `/queue` 精准删除挂起 `prompt_id`）；② ComfyUI 内置 **Partner Nodes（API Nodes）** 可在 `localhost` 下调用外部付费商业云端 API（v0.39+ 支持 `--disable-api-nodes` 启动参数禁用） | **首期首选外部图像/视频引擎**：因 **GPL-3.0** 许可红线，严禁将 ComfyUI 源码复制进 Canvloom MIT 核心或打包进默认镜像；严格作为独立外部进程通过 HTTP/WebSocket API 通信；**仅使用 Canvloom 审核签名的内置核心节点工作流模板，禁止将未经审计的第三方 Custom Nodes 设为默认依赖；禁止对 `external_managed` 共享实例调用全局 `/free` 或全局 `/api/interrupt`** |
| **Hugging Face Diffusers** | **Apache 2.0** | 官方参考实现（如 `MiniMax-H3`、`Wan2.2`、`FLUX`、`Qwen-Image`） | Python 库，无内置任务队列与 WebSocket 进度，需独立 Worker 进程封装 | **二期可选外部后端**：Apache 2.0 许可友好，不内置进 Canvloom 核心包 |
| **MiniMax-H3 官方实现** | **MiniMax H3 Community License（受限）** | 全模态输入生成高分辨率视频与原生立体声音频；`MiniMax-H3-Image` 支持图像生成与编辑 | 提供 Diffusers 与 ComfyUI（`Comfy-Org/MiniMax-H3`）工作流；部分高阶增强环节（如 `H3-Context-IR`、`H3-Regenerate-2K`）可能依赖托管服务 | **仅作用户自行授权的可选外部模型**：存在明确地域排除与商业营收门槛（详见第 5 节），**严禁作为全球默认模型或由 Canvloom 打包再分发** |
| **Wan 系列（Wan2.1 / Wan2.2）** | **Apache 2.0** | T2V、I2V、TI2V-5B、A14B MoE、FLF2V 首尾帧控制，ComfyUI 原生内置节点完善 | ComfyUI 原生支持；具体消费级显存门槛（含 FP8/卸载）标记为**理论估算/待实测**，不作提前承诺 | **全球默认本地视频模型首要候选**：Apache 2.0 许可干净、无地域限制、ComfyUI 内置节点成熟 |
| **Qwen-Image (v1) / FLUX.1-schnell** | **Apache 2.0** | `Qwen/Qwen-Image` 擅长中英文排版；`FLUX.1-schnell` 4 步快速文生图（注意：`Qwen-Image-2.1` 等后续迭代已转为自定义许可，不与 v1 混同） | ComfyUI 原生节点支持；显存与速度数据标记为**待实测** | **全球默认本地图像模型首要候选**：严格区分 `FLUX.1-dev`（权重非商用）与自定义许可迭代版本 |

**图像/视频能力全覆盖与非破坏性控制要点**：

- **文生图 / 图生图 / 局部重绘**：复用 `internal/imagegen/service.go` 入口，通过受审 ComfyUI JSON 工作流映射提示词、分辨率、参考图、蒙版图与随机种子。
- **文生视频 / 图生视频 / 首尾帧控制 / 多参考素材**：复用 `protocol.VideoSubmitRequest`（已含 `InputImageAssetID`、`LastFrameAssetID`、`ReferenceAssetIDs`、`DurationSec`、`FPS`、`Resolution`）与 `internal/scheduler` 持久化队列，由 ComfyUI 适配器受控上传参考资产并映射至白名单工作流节点。
- **进度、定向取消与断连恢复**：订阅 ComfyUI `/ws` 事件实时推送至 `/api/v1/events` SSE；**WebSocket 断连后自动切换为主动轮询 `/queue` 与 `/history/{prompt_id}` 恢复任务状态与产物**；对挂起任务可按 `prompt_id` 定向移出队列；对运行中任务仅在目标引擎经版本与能力核验支持定向取消时才下发定向取消，**不支持定向取消时仅停止本地等待并标记 `cancel_requested` / `unknown`，严禁谎报上游已取消，严禁对 `external_managed` 共享服务下发全局 `/api/interrupt` 或全局 `/free`**。产物下载后经 `ffprobe` 校验音视频流并记录实际模型文件名、多文件依赖与工作流模板版本。

---

## 5. 模型许可证与商业使用矩阵

> **核验日期**：2026-12-31。**合规铁律**：
> 1. 严禁将“开放权重（Open Weights）”自动等同于 MIT 或 Apache 2.0 开源；
> 2. **用户自行提供本地或远程服务地址，不意味着免除对应模型权重的许可证合规要求**；
> 3. 必须严格区分 **引擎源码许可**（如 Ollama/llama.cpp MIT、ComfyUI GPL-3.0）、**模型权重许可**、**工作流模板许可** 与 **第三方自定义节点许可**，四者不可混为一谈；
> 4. 严禁通过代理、修改地区声明或其他技术手段规避许可证地域限制。以下全部条款在正式进入下载目录前须由维护者与法律顾问复核官方最新 `LICENSE` 原文。

### 5.1 重点模型九维度许可核验矩阵（固定版本、官方来源与核验日期：2026-12-31）

| 模型与具体版本 | 官方 Model Card & LICENSE 来源 | 1. 源码许可 | 2. 权重许可 | 3. 商业使用权限 | 4. 地域限制 | 5. 权重再分发 | 6. 修改与衍生 | 7. 输出成片权益 | 8. 产品集成与署名 | 9. 第三方服务与授权义务 | Canvloom 准入结论 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **`Qwen/Qwen4-35B-A3B`**（2026-12-04 发布） | `https://huggingface.co/Qwen/Qwen4-35B-A3B`（LICENSE：Apache 2.0） | Apache 2.0 | **Apache 2.0** | 允许（免费商用） | 无地域排除 | 允许（保留 LICENSE/NOTICE） | 允许微调与量化衍生 | 用户可自由商用（遵守适用法律） | 按 Apache 2.0 保留声明，无强制 UI 品牌水印 | 允许第三方集成部署，无营收上限 | **全球默认推荐候选（中高档硬件本地 LLM/VLM）** |
| **轻量级 Apache 2.0 LLM 候选**（如 `Qwen/Qwen2.5-7B-Instruct` / 后续经核验的 7B–14B Apache 2.0 模型） | 以具体锁定版本官方 Hugging Face Model Card & `LICENSE` 为准（L1 实施前逐一冻结） | Apache 2.0 | **Apache 2.0** | 允许（免费商用） | 无地域排除 | 允许 | 允许 | 用户可自由商用 | 按 Apache 2.0 保留声明 | 无营收上限 | **入门/中端硬件与模板参数化默认候选（缓解 Qwen4 硬件门槛）** |
| **`Qwen4-Max`**（2026-11-16 发布） | 阿里云 / QwenCloud 官方托管 API 文档 | 闭源专有 | **无开放权重** | 依云端服务条款 | 依云服务条款 | 禁止 | 不可本地修改 | 依云 API 条款 | 依云 API 条款 | 仅能 BYOK 云端接入 | **仅云端 API 模式，不纳入本地目录** |
| **`MiniMaxAI/MiniMax-H3`** & **`MiniMaxAI/MiniMax-H3-Image`**（H3-Base 开放权重） | `https://huggingface.co/MiniMaxAI/MiniMax-H3`、`https://huggingface.co/MiniMaxAI/MiniMax-H3-Image`（MiniMax H3 Community License） | 配套脚本以各官仓 `LICENSE` 逐仓复核（待复核） | **MiniMax H3 Community License**（非 OSI 开源） | **有条件允许**：仅限适用地域内且年总营收 **低于 USD 20,000,000** 免版税商用；超出须书面企业授权 | **明确排除地域**：默认适用地域排除 **美国、欧盟、英国、韩国**（排除地区须另行书面授权） | 有条件允许：须附带 `NOTICE` 与下游许可传导，**禁止**以无管理 API 聚合/推理即服务/模型市场提供 | 允许在适用地域与条款内衍生；**严禁**利用输出训练或蒸馏竞品基础模型 | 官方不主张原始输出所有权，但输出使用仍受地域与禁止条款约束 | 商业产品集成须在界面显著标注 `"MiniMax H3"` 等品牌署名 | 第三方托管与下游再授权受严格限制；Canvloom **不得**代用户授权、托管或再分发权重；用户自连服务仍须自行合规 | **禁止设为全球默认；禁止打包分发；仅限适用地域用户自行确认许可后可选接入（待法律顾问复审）** |
| **`Wan-AI/Wan2.2-TI2V-5B`** / **`Wan2.2-T2V-A14B`** / **`Wan2.2-I2V-A14B`** / **`Wan2.1-FLF2V-14B`** | `https://huggingface.co/Wan-AI/Wan2.2-TI2V-5B` 等官仓（LICENSE：Apache 2.0） | Apache 2.0 | **Apache 2.0** | 允许（免费商用） | 无地域排除 | 允许（保留 LICENSE/NOTICE） | 允许微调、量化与衍生 | 用户可自由商用 | 按 Apache 2.0 保留声明 | 无营收上限 | **全球默认本地视频模型首要候选** |
| **`Qwen/Qwen-Image`**（v1 明确版本） | `https://huggingface.co/Qwen/Qwen-Image`（LICENSE：Apache 2.0；**注意**：`Qwen-Image-2.1` 等后续迭代转为自定义许可，不纳入默认白名单） | Apache 2.0 | **Apache 2.0**（仅限 v1 核验版本） | 允许（免费商用） | 无地域排除 | 允许 | 允许 | 用户可自由商用 | 按 Apache 2.0 保留声明 | 无营收上限 | **全球默认本地图像模型首要候选（须锁定 Apache 2.0 版本）** |
| **`black-forest-labs/FLUX.1-schnell`** | `https://huggingface.co/black-forest-labs/FLUX.1-schnell`（LICENSE：Apache 2.0） | Apache 2.0 | **Apache 2.0** | 允许（免费商用） | 无地域排除 | 允许 | 允许 | 用户可自由商用 | 按 Apache 2.0 保留声明 | 无营收上限 | **全球默认本地快速生图候选** |
| **`black-forest-labs/FLUX.1-dev`** | `https://huggingface.co/black-forest-labs/FLUX.1-dev`（`LICENSE.md`：FLUX.1 [dev] Non-Commercial License） | Apache 2.0（参考代码） | **FLUX.1 [dev] Non-Commercial License** | **模型权重与托管服务默认禁止商用**（需另购 BFL 商业许可） | 无特殊地域排除 | 禁止无授权商业再分发 | 衍生模型继承非商用限制 | **严格区分**：官方许可允许个人/科研/商业使用**生成结果（Outputs）**，但**严禁**将输出用于训练、微调或蒸馏竞品模型（须遵守 AUP） | 须保留非商用许可声明 | 不得作为商用产品默认模型或托管商业 API | **严禁设为默认；仅允许用户明确知晓「模型权重非商用、生成结果按官方条款受限商用」后自行导入** |
| **`Lightricks/LTX-2`** | `https://huggingface.co/Lightricks` 官方模型卡与 `LTX-2 Community License`（待实施前逐版本锁定 URL） | Apache 2.0（辅助代码） | **LTX-2 Community License**（非 Apache 2.0） | **有条件允许**：年营收 **低于 USD 10,000,000** 免版税商用；超出须商业授权 | 以官方最新 LICENSE 核验为准 | 衍生与分发继承社区许可 | 允许但继承条款 | 以官方条款为准 | 须遵守社区许可声明 | 存在营收门槛 | **不设为全球无条件默认；仅作用户知情可选候选（待复核）** |

### 5.2 面向全球开源用户的强制治理政策

1. **全球默认推荐白名单（Permissive-First）**：Canvloom 内置“推荐安装目录”中，仅允许 **Apache 2.0 / MIT** 等无地域排斥、无营收上限、允许商用的模型作为默认推荐项（例如轻量级 Apache 2.0 LLM、`Qwen/Qwen4-35B-A3B`、`Qwen/Qwen-Image (v1)`、`FLUX.1-schnell`、`Wan2.2`）。
2. **受限社区许可模型的合规接入边界**：对于 `MiniMax-H3`、`LTX-2`、`FLUX.1-dev`、`Qwen-Image-2.1` 等非宽容许可模型：
   - Canvloom 仓库与发行包**永不内置或镜像分发其权重**；
   - 不将其设为任何区域的默认模型；
   - 即使用户自行提供外部推理服务地址，Canvloom 仍须展示许可摘要提示，提醒用户**自行提供端点不免除模型许可义务**；
   - **严禁**在代码中内置代理、地区伪装或绕过许可核验的逻辑。
3. **四层许可独立核算与待法律顾问确认事项**：
   - 任何新接入均须分别记录：① 引擎源码许可；② 模型权重许可；③ 工作流模板许可；④ 第三方节点许可（默认禁用未审第三方节点）；
   - 待法律顾问与维护者确认：`MiniMax-H3` 适用地域用户界面署名规范、`ComfyUI`（GPL-3.0）独立进程 HTTP/WS 交互的聚合边界，以及社区量化权重的二次来源信任链。

---

## 6. 总体系统架构图

Local AI Runtime 作为 Canvloom 后端的新增横向基础设施层，复用既有供应商、模型注册表、路由、资产治理、持久化调度与 FFmpeg 导出，不另起炉灶：

```mermaid
flowchart TB
    subgraph UI["前端统一工作台 (React + Zustand)"]
        Canvas["无限画布 / Quick Studio"]
        Motion["Canvloom Motion Studio"]
        Hub["模型与扩展中心 (L3/L5)"]
        TaskUI["实时任务中心 (SSE)"]
    end

    subgraph API["Go HTTP & SSE 网关 (internal/api)"]
        Routes["现有业务 API (/projects, /motion, /models, /providers, /tasks)"]
        ExtAPI["统一运行环境与扩展 API (/api/v1/local-runtime/*)"]
    end

    subgraph Core["既有核心治理层 (复用与扩展)"]
        Router["路由引擎 (internal/router)<br/>运行模式门禁: Local / Cloud / Hybrid"]
        ModelReg["统一模型注册表 (internal/model)<br/>云端 + 本地模型单库共管"]
        Sched["持久化任务调度 (internal/scheduler)<br/>SQLite 状态机 + 崩溃恢复 + SSE Hub"]
        AssetGov["资产治理 (internal/asset)<br/>SHA-256 + 解码校验 + 许可溯源"]
        UsageGov["用量与费用审计 (internal/usage)<br/>区分 local_self_hosted / cloud / unknown"]
        SafeNet["细粒度 SSRF 防护 (internal/protocol/safenet)<br/>Origin-Scoped 私有地址白名单"]
    end

    subgraph LocalRT["Local AI Runtime 新增基础设施层"]
        HW["硬件能力检测 (internal/hardware)"]
        VramSched["显存与模型调度器 (internal/localsched)<br/>顺序加载 / 卸载锁 / OOM 恢复"]
        ExtMgr["运行环境与权重管理 (internal/localruntime)<br/>P0-26 宿主门禁 + SHA-256 下载"]
        ComfyAdp["ComfyUI 白名单工作流适配器<br/>(internal/protocol/adapters/comfyui)"]
    end

    subgraph Backends["外部推理与执行层 (永不内置核心包)"]
        Cloud["云端 BYOK API<br/>OpenAI / Gemini / Anthropic / fal"]
        LocalLLM["本地/远程 LLM 引擎<br/>Ollama / llama.cpp / vLLM / SGLang / MLX"]
        LocalMedia["本地/远程图像视频引擎<br/>ComfyUI (GPL-3.0 隔离) / Diffusers"]
        FFmpeg["FFmpeg / FFprobe + 可选 Blender"]
    end

    UI --> API
    Routes --> Router
    Routes --> Sched
    ExtAPI --> ExtMgr
    ExtAPI --> HW
    Router --> ModelReg
    Router --> SafeNet
    Sched --> VramSched
    VramSched --> LocalLLM
    VramSched --> ComfyAdp
    ComfyAdp --> SafeNet
    SafeNet --> Cloud
    SafeNet --> LocalLLM
    SafeNet --> LocalMedia
    Sched --> AssetGov
    Router --> UsageGov
    Motion --> FFmpeg
```

---

## 7. 本地推理服务契约

在 `internal/localruntime` 中定义供应商与引擎无关的统一接口 `EngineAdapter`，覆盖全部 12 项生命周期操作。同时在数据模型与权限层强制区分两类资源归属：

- **`external_managed`（外部管理）**：用户自行安装、部署或跨应用共享的推理服务（本机、局域网或自托管远程的 Ollama、llama.cpp、vLLM、SGLang、MLX、ComfyUI 等）及用户已有模型权重目录。默认**仅允许连接、调用与状态/能力查询**；**严禁** Canvloom 擅自停止进程、升级环境、迁移目录、卸载或删除文件。
- **`canvloom_managed`（Canvloom 管理）**：经宿主管理员授权与用户显式确认后，由 Canvloom 按需安装至 `<dataDir>/extensions/` 或指定托管目录的引擎与权重，方可由 Canvloom 执行启停、更新、回滚与卸载。

**服务发现、能力拉取与实例去重原则**：
1. 支持连接用户已经部署的 Ollama、llama.cpp、vLLM、ComfyUI 等兼容推理服务，并支持手动配置本机、局域网及自托管远程推理服务地址（经 Origin-Scoped 白名单授权）。
2. 支持通过服务原生/标准 API 自动获取已注册模型及能力信息（如 OpenAI `/v1/models`、Ollama `/api/tags` 与 `/api/show`、ComfyUI `/object_info` 与模型列表接口），减少手工填表。
3. **禁止无必要重复启动或重复加载**：启动托管引擎或加载模型前，必须先检查本机或已配置端点是否已存在兼容运行实例或已常驻的相同模型；存在可复用实例时直接复用，禁止拉起冗余进程或重复占用显存。

| 契约方法 | 核心职责与输入 | 返回状态与安全边界 | `canvloom_managed`（Canvloom 管理） | `external_managed`（外部管理） |
| --- | --- | --- | --- | --- |
| `Detect(ctx)` | 探测本机受信任路径或用户手动配置端点的引擎存在性、版本、运行态与可复用实例 | 严禁执行 HTTP 传入的任意未审路径（继承 P0-26）；严禁未经授权扫描局域网 | 扫描托管目录与本机标准路径 | 仅通过 Origin-Scoped HTTP 健康探针探测已配置地址 |
| `Install(ctx, spec)` | 按官方白名单清单下载并校验引擎二进制或受控运行包 | 需宿主管理员授权 + 用户显式确认 + 强 SHA-256 校验；优先复用已有兼容 Python/CUDA/ComfyUI/Blender 环境，避免重复安装 | 支持可取消下载与原子解压 | 禁止执行（返回 `ErrExternalServiceNotManaged` 与指引） |
| `Validate(ctx)` | 校验二进制签名/SHA-256、最低版本兼容性、API 契约与权限 | 校验失败或版本不兼容时 fail-closed，向用户明确说明不兼容原因与资源需求 | 全量二进制与版本校验 | 校验接口版本、协议兼容性、已注册模型与支持能力 |
| `Start(ctx, opts)` | 以隔离参数启动本地推理进程（默认仅绑定 `127.0.0.1`） | 启动前检查同类实例避免重复启动；清理敏感环境变量，限制日志体积 | 受控子进程启动与 PID 跟踪 | 禁止启动（仅允许连接/重连） |
| `Stop(ctx)` | 优雅终止托管推理进程，超时后强制清理子进程树 | 确保显存与文件句柄完整释放 | 支持优雅停止与超时回收 | **严格禁止停止外部进程** |
| `HealthCheck(ctx)` | 检查进程存活、API 响应延迟、已注册/已加载模型列表与可用显存 | 非计费只读探针，超时 3–5 秒 | 进程 + HTTP 双重探针 | Origin-Scoped 只读 HTTP 探针 |
| `LoadModel(ctx, modelRef, opts)` | 预热或加载指定模型（含上下文长度、量化与 GPU 层数） | 加载前先检查模型是否已在实例中就绪（避免重复加载），再向 `localsched` 申请显存租约 | 触发引擎加载或带参启动 | 优先复用已加载实例；仅在显式调用且服务支持时按需触发 |
| `UnloadModel(ctx, modelRef)` | 显式从 GPU 显存卸载指定或全部模型 | **P0-01 红线**：仅允许对具有独占管理权的 `canvloom_managed` 实例执行全局显存释放（如 ComfyUI `POST /free`）或通过引擎原生接口卸载（如 Ollama 原生 `/api/generate` `keep_alive: 0`，而非 `/v1/chat/completions`）；**严禁**将外部共享服务队列暂时空闲视为获得独占管理权 | 经原生能力核验后卸载并确认显存回落 | **默认严格禁止全局卸载与全局 `/free`**（返回不支持/跳过） |
| `SubmitJob(ctx, job)` | 提交推理任务（Chat/Vision 流式、图像/视频异步工作流） | 绑定 `context.Context` 超时、幂等请求 ID、上游任务 ID 与归属标记；本地超时或断连**不等于**上游推理已结束或显存已释放，须进入 `unknown` 态核实，禁止盲目重提 | 经受控协议提交 | 经 Origin-Scoped 客户端提交 |
| `CancelJob(ctx, jobID)` | 中断 Canvloom 自身提交的推理或删除对应挂起任务 | **P0-01 红线**：定向取消必须通过引擎能力与版本验证，并严格绑定 Canvloom 自身任务 ID；**不支持定向取消的引擎仅允许停止本地等待或进入 `cancel_requested` / `unknown`，严禁谎报上游已取消，严禁对 `external_managed` 共享服务调用全局中断或自动重启** | 支持定向取消或独占实例安全中断 | 仅在能力核验支持定向取消时按自身任务 ID 取消；否则仅停本地等待并记 `cancel_requested` / `unknown` |
| `Update(ctx, spec)` | 升级托管引擎至新白名单版本并保留回滚快照 | 仅在空闲时执行，升级失败自动回滚旧版本 | 原子替换 + 回滚支持 | **严格禁止升级外部环境** |
| `Uninstall(ctx)` | 卸载 Canvloom 托管目录下的引擎（可选是否保留权重目录） | **严禁删除托管目录以外的任何用户文件**（继承 `ErrCannotUninstallExternal`） | 仅清理 `<dataDir>/extensions/` | **严格禁止卸载或删除外部文件** |

---

## 8. 模型注册与能力治理

优先复用 `internal/model` 与 SQLite `models` 表，通过新增 Goose 迁移（严禁修改已发布迁移文件）扩展以下本地模型元数据字段，确保云端模型与本地模型在路由、UI 选择与用量审计中共享单一权威数据源：

| 字段组 | 关键字段 | 说明与约束 |
| --- | --- | --- |
| **身份、实例与部署节点** | `id`、`display_name`、`provider_model_id`、`model_family`、`weight_version`、`runtime_instance_id`、`deployment_node_id` | 严格区分**模型版本**、**运行实例**与**部署节点**，禁止模糊型号名 |
| **多文件依赖清单** | `artifact_manifest_json`（主权重、`text_encoder`、`vae`、`lora`、`mmproj`、`workflow_template_version`） | 完整声明图像/视频与多模态模型的复合文件依赖；若外部服务不具备权重校验或资源上报能力，如实标记 `checksum_verified = unverified` / `resource_usage = unknown` |
| **模态与能力** | `modality`（`text/image/audio/video`）、`capabilities_json`（`vision`、`json_schema`、`tool_call`、`i2v`、`flf2v`、`native_audio`） | 供 `ModePolicy` 与 `router.Engine` 精确判断能力降级，不盲目下发不支持的参数 |
| **运行与量化** | `execution_scope`（`cloud/local/remote_self_hosted`）、`engine_compat`（`ollama/llama_cpp/vllm/sglang/mlx/comfyui/diffusers`）、`quantization`（如 `Q4_K_M`、`FP8`、`INT8`、`BF16`） | 决定调度器如何匹配引擎与估算显存需求 |
| **硬件与存储** | `weight_size_bytes`、`disk_required_bytes`、`vram_tier_label`、`hardware_spec_source`（`official_recommended` / `theoretical_estimate` / `canvloom_measured`） | **强制区分规格来源**，严禁把理论估算写成实测兼容承诺 |
| **许可与合规** | `license_id`、`license_url`、`commercial_allowed`、`territorial_restrictions`、`attribution_required`、`user_license_accepted_at` | 受限许可模型在 `user_license_accepted_at` 为空时禁止自动下载或设为默认 |
| **归属与原位复用** | `ownership`（`external_managed` / `canvloom_managed`）、`storage_mode`（`referenced_in_place` / `managed_download`）、`source_repo`、`sha256`、`checksum_verified`、`local_path` | **优先原位引用**：格式兼容且许可允许时直接引用用户已有权重路径（`referenced_in_place`），不重复下载、不强制复制；**删除保护**：删除 Canvloom 模型配置时仅移除数据库索引，**严禁联动删除 `external_managed` 权重文件**；格式或版本不兼容、需额外下载时须向用户明确说明原因与磁盘/显存需求并等待确认 |
| **状态与规格** | `install_status`（`not_installed/downloading/verifying/installed/corrupted`）、`runtime_status`（`unloaded/loading/ready/busy/error`）、`max_context_tokens`、`io_spec_json`（分辨率/帧率/时长上限） | 实时同步至前端「模型与扩展中心」 |

---

## 9. 硬件与资源调度

### 9.1 硬件能力检测与分级适配（`internal/hardware`）

硬件检测在**实际执行推理的宿主机/服务端节点**运行（外部服务无权上报时如实标记 `unknown`），通过只读探针采集 CPU、GPU、独立显存、统一/共享内存、系统内存、磁盘与加速后端（CUDA / ROCm / Vulkan / Metal / CPU-only）。

**硬件分级与轻量化模型适配（P1-01）**：保留 `Qwen/Qwen4-35B-A3B` 作为中高档硬件的重点候选，**绝不将其作为最低硬件档位或必装模型**；明确区分模型权重磁盘体积、量化位宽、上下文窗口（KV Cache 占用）与实际峰值显存需求，在 L6 实测前**不承诺 16～24 GB GPU 可稳定运行全部目标模型**：

| 硬件档位（参考分类，均待 L6 实测标定） | 典型设备特征 | 推荐能力与模型路径 | 规格来源标注 |
| --- | --- | --- | --- |
| **入门档（CPU / 8–12 GB VRAM）** | 无独显、集成显卡或 8–12 GB 入门独显 + 16–32 GB RAM | 轻量级 Apache 2.0 语言模型（如 3B–8B 量化版，CPU/GPU 混合推理）驱动**模板参数化创作**与基础脚本策划；不强行本地跑大型视频模型 | `theoretical_estimate`（待实测） |
| **中端档（16–24 GB VRAM / 32 GB 统一内存）** | 消费级主流独显或 32 GB Apple Silicon | 7B–14B 轻量模型或量化生图模型（`Qwen-Image v1` / `FLUX.1-schnell`）；`Qwen4-35B-A3B`（低位宽量化 + RAM/SSD 卸载）与 `Wan2.2`（FP8 + CPU 卸载）仅作为**探索性高负载候选**，以 L6 实测结果为准，不作提前兼容承诺 | `theoretical_estimate`（待实测） |
| **高配/服务器档（48 GB+ VRAM / 64 GB+ 统一内存 / 独立 GPU 服务器）** | 工作站多卡、专业卡、高内存 Apple Silicon 或远程 GPU 服务器 | 较完整支持 `Qwen4-35B-A3B` 更高量化/上下文与 `Wan2.2` / 合规视频生成及多任务高并发（vLLM / SGLang / ComfyUI） | `official_recommended` / `theoretical_estimate`（待实测） |

> **诚实标注与发现边界铁律**：
> 1. 硬件兼容性标签必须严格区分三态——**① 官方推荐配置**（引用模型卡原文）、**② 理论估算配置**（按参数量、量化与 KV Cache 推算）、**③ 实际实测配置**（仅限在 L6 完成真实运行与峰值采集后标注）。
> 2. **严禁未经授权的局域网扫描**：硬件与环境自动发现仅限明确指定的实际执行设备；局域网与远程推理服务地址必须由用户手动配置并显式授权。

### 9.2 资源调度与共享/独占引擎分流边界（`internal/localsched`）

优先复用既有 `internal/scheduler` 与扩展治理能力，不建设平行重复的调度体系。针对单卡显存有限且存在**外部共享服务（`external_managed`）**与**独占托管服务（`canvloom_managed`）**两类截然不同的资源管理权限，调度器必须显式分流：

```mermaid
flowchart TB
    Orch["编排器 / 画布工作流请求"] --> Gate{"判断目标引擎归属<br/>(ownership)"}

    Gate -- "canvloom_managed<br/>(独占托管实例)" --> Excl["独占显存租约锁 (localsched)<br/>1. 阶段 A: 加载 LLM 执行策划<br/>2. 经原生 API 显式卸载 (如 Ollama /api/generate keep_alive=0)<br/>3. 阶段 B: 提交受审 ComfyUI 任务<br/>4. 阶段结束或闲置后允许调用独占实例 POST /free"]

    Gate -- "external_managed<br/>(外部共享服务)" --> Shared["共享服务非破坏性协作模式<br/>1. 仅只读查询队列/健康状态 (队列空闲 != 独占权)<br/>2. 直接按 Canvloom 任务 ID 提交并追踪状态<br/>3. 严禁全局 POST /free、全局卸载、全局中断与自动重启<br/>4. 本地超时/断连/不支持定向取消 -> 记 cancel_requested / unknown<br/>5. 遇到外部负载 OOM 或资源未知 -> 如实回报并等待用户决策"]
```

核心调度与安全恢复策略：

1. **严格权限分流（P0-01 核心红线）**：
   - `external_managed` 外部共享服务**默认禁止**全局显存释放（如 ComfyUI `POST /free`）、全局模型卸载、全局中断（`POST /api/interrupt`）、自动重启及任何破坏性管理；**绝不将观察到队列暂时空闲视为获得独占管理权**；
   - 全局显存释放与强制卸载**仅允许**对具有独占管理权的 `canvloom_managed` 实例执行，且必须通过引擎原生能力核验（禁止向 OpenAI 兼容 `/v1/chat/completions` 发送无效的 `keep_alive` 并假定生效）。
2. **定向取消与诚实状态机**：
   - 仅在经版本与能力核验确认目标引擎支持按 Canvloom 自身任务 ID 定向取消时才触发上游取消；
   - 对不支持定向取消的引擎，仅允许停止本地等待或进入 `cancel_requested` / `unknown`，**绝不谎报上游已取消**；
   - **本地超时、网络断开不等于上游推理结束或显存已释放**，重连后须主动查询上游任务状态再做状态收敛。
3. **单卡独占顺序调度与混合队列**：仅在 `canvloom_managed` 单卡独占环境下执行严格互斥显存租约（`maxConcurrentHeavyModels = 1`）与阶段间显式卸载；外部共享服务遇到并发拥堵或外部负载导致的 OOM 时，清晰向用户回报「共享服务繁忙 / 未知资源占用 / OOM 冲突」并提供降级建议，**严禁静默重提或自动切付费云端**。

---

## 10. 模型及扩展管理中心

直接复用 `internal/motion/blender` 已验证的 P0-26 扩展治理架构，升级为遵循 **「已有环境优先复用、缺失能力按需安装」** 强制原则的统一「运行环境与模型管理中心」：

- **可管理对象与归属隔离**：统一管理推理引擎（Ollama、llama.cpp、vLLM、可选 ComfyUI 外部连接检测、既有 Blender 外部扩展）与本地模型权重（GGUF、Safetensors、VAE、文本编码器），并全程显著区分 **`external_managed`（外部管理，默认只读引用与连接）** 与 **`canvloom_managed`（Canvloom 托管）** 两类归属。
- **核心能力清单**：
  1. **已有环境优先复用**：优先检测并复用用户已安装的兼容 Python、CUDA、Ollama、llama.cpp、ComfyUI、Blender 等运行环境及已运行服务实例，避免重复安装与重复启动。
  2. **检测、导入与原位引用已有权重**：允许用户指定已有模型权重目录（如已安装的 Ollama/ComfyUI 模型目录）或导入本地 `.gguf` / `.safetensors` 文件；**在格式兼容且许可允许时原位引用原始文件，不重复下载、不强制复制权重**；严格拒绝不可信 `.ckpt`/`.pkl`（pickle 反序列化风险）。
  3. **不兼容与额外下载透明确认**：当检测到模型格式不兼容、环境/引擎版本过低或缺失必要组件需要额外下载时，必须向用户清晰展示具体原因、所需磁盘空间与显存估算，**等待用户显式确认后再执行**。
  4. **按需安装与下载管理（仅限缺失能力）**：支持 HTTP Range **断点续传**、实时速度/百分比/剩余空间展示、随时取消下载；仅从维护者白名单官方源（如 Hugging Face 官方仓、GitHub Releases）拉取，下载后经 **SHA-256** 校验通过再原子移入托管目录。
  5. **自定义模型存储目录**：支持通过宿主配置（`CANVLOOM_LOCAL_MODELS_DIR`）或受宿主管理员授权的配置接口更改托管目录路径，默认不占用系统盘或核心代码目录。
  6. **严格归属保护与全生命周期运维**：
     - 对 `canvloom_managed` 资源：支持启动/停止、版本查看、安全更新、一键回滚与独立卸载（区分仅卸载引擎 vs 清理缓存）。
     - 对 `external_managed` 资源：**仅允许连接、调用、状态查询与解除 Canvloom 侧配置绑定**；删除 Canvloom 模型配置时**绝不联动删除外部管理的模型权重**，绝不停止外部进程、升级外部环境、迁移外部目录或删除托管目录外的任何用户文件（继承 `ErrCannotUninstallExternal`）。
- **强制禁止事项**：默认**绝不**自动下载任何大型模型权重；**绝不**静默安装系统级组件（Python、CUDA Toolkit、Visual C++ Redistributable）；**绝不**自动修改显卡驱动、防火墙或系统安全策略。

---

## 11. 部署拓扑与 Docker 跨环境协作架构

Canvloom 必须继续保持极简轻量化核心发行包（`deploy/Dockerfile` 当前仅基于 `alpine:3.21` 打包 Go 单二进制、静态前端与 `ffmpeg`），**不强制引入任何 GPU 推理环境**。普通云端 API 用户零额外资源开销。

**跨部署协作核心原则**：
- **标准 HTTP API 优先**：优先通过用户明确授权的标准 HTTP/WebSocket API（Ollama / `llama.cpp` / vLLM / SGLang / ComfyUI）完成模型列表、模型能力、健康状态、可获取资源信息查询与推理任务提交。
- **不复制、不重装宿主机环境**：Docker 部署 Canvloom 时，**绝不要求**将宿主机已有的模型权重、CUDA、PyTorch、ComfyUI、Blender 等环境复制或重新安装至 Canvloom 容器内。
- **外部服务独立生命周期**：宿主机、同网独立容器及远程推理服务均保持完全独立的生命周期，**Canvloom 容器重启、重建或升级绝不得擅自停止用户原有推理服务**。
- **可选受控 Runtime Worker 边界**：只有在未来确实需要跨容器实现宿主机进程启停管理、宿主机本地文件直接导入或宿主机细粒度硬件监控时，才独立研究可选的受控 **Runtime Worker**（非默认组件，不在本轮及 L1～L5 强制范围）。

```mermaid
flowchart LR
    subgraph T1["拓扑一：单机本地部署"]
        B1["浏览器 (127.0.0.1)"] --> S1["Canvloom 本地二进制"]
        S1 --> R1["本机 Ollama / llama.cpp / ComfyUI<br/>(同一台 GPU 设备)"]
    end

    subgraph T2["拓扑二：Docker + 宿主机 GPU 服务"]
        B2["浏览器"] --> S2["Canvloom 轻量 Alpine 容器<br/>(无 CUDA/PyTorch/权重)"]
        S2 -- "Win/macOS: host.docker.internal<br/>Linux: host-gateway" --> R2["宿主机原生推理服务<br/>(独立生命周期)"]
    end

    subgraph T3["拓扑三：同 Docker 网络独立推理容器"]
        B3["浏览器"] --> S3["Canvloom 轻量 Alpine 容器"]
        S3 -- "Docker 内部网络服务名<br/>(如 http://ollama:11434)" --> R3["独立 GPU 推理容器<br/>(Ollama / vLLM / ComfyUI)"]
    end

    subgraph T4["拓扑四：局域网 / 自托管远程 GPU 服务器"]
        B4["浏览器"] --> S4["Canvloom 容器或本地端"]
        S4 -- "HTTPS / 受控内网 + Bearer Token" --> R4["局域网或远程 GPU 集群<br/>(独立运维)"]
    end
```

### 11.1 四类跨部署拓扑、资源区分与网络/安全边界

| 部署拓扑 | 接入与寻址机制 | 资源归属与硬件检测口径 | 在线托管安装支持 | 网络、监听、认证与防火墙设计 |
| --- | --- | --- | --- | --- |
| **1. 单机本地部署**（Canvloom 与引擎同机） | 本机 `127.0.0.1` 回环地址 | 检测本机真实 CPU/GPU/VRAM/RAM/磁盘（标注为**宿主机资源**） | 经宿主管理员开关 + 用户确认后可受控按需安装 | 仅监听 `127.0.0.1`，不对外暴露端口 |
| **2. Docker 部署 + 宿主机原生推理引擎** | **Windows / macOS Docker Desktop**：使用 `host.docker.internal`；**Linux Docker**：在 Compose 中显式配置 `extra_hosts: ["host.docker.internal:host-gateway"]` | **严格区分「Canvloom 容器资源」与「宿主机资源」**：严禁将 Alpine 容器内读到的 cgroup/无 GPU 信息冒充宿主机真实硬件；宿主机模型与可获取资源信息通过授权服务 API 查询 | 容器内默认**禁用**浏览器在线安装（`DetectDeploymentInfo` 返回 `docker_container`） | 宿主机推理服务须明确监听范围（如仅限 Docker 网桥或受控接口，不盲目暴露公网）；宿主机防火墙放行容器网段至目标端口；Canvloom 侧通过 Origin-Scoped 白名单精确放行授权地址 |
| **3. 同一 Docker 网络内独立推理服务容器** | 同一自定义 Docker Bridge 网络内的容器服务名（如 `http://ollama:11434`、`http://comfyui:8188`） | 区分「Canvloom 容器资源」与「独立推理容器上报的模型/状态信息」 | 容器内默认**禁用**浏览器在线安装 | 推理容器无需向宿主机公网映射端口，仅在内部 Docker 网络互通；Canvloom 侧经 Origin-Scoped 白名单与可选 Token 鉴权 |
| **4. 局域网及用户自托管远程 GPU 服务器** | 用户手动配置的局域网 IP/域名或远程 HTTPS 地址（禁止无授权局域网扫描） | 明确标注为**远程推理服务器资源**，仅通过授权服务 API 获取模型列表、能力、健康状态及服务端主动上报的资源信息 | **禁用**在线安装（由远程服务器管理员独立运维） | 强制优先 HTTPS（或受控 VPN/内网隧道）+ `internal/credential` 加密存储 Bearer Token；结合服务端防火墙与访问控制列表限制来源 IP |

### 11.2 Docker 跨部署强制安全红线

为连接宿主机或独立推理服务，**绝对禁止**以下高危容器放权做法：

1. **严禁默认启用 `privileged: true` 特权容器**；
2. **严禁挂载 Docker Socket（`/var/run/docker.sock`）** 到 Canvloom 容器；
3. **严禁将整个宿主机文件系统（如 `/`、`C:\`、用户家目录全量）挂载共享给 Canvloom 容器**；
4. **严禁为了访问 `host.docker.internal` 或局域网服务而全局关闭 SSRF 防护或全局开启 `allowPrivate=true`**（必须使用 `NewSafeOriginScopedAssetClient` 精确 `scheme + host:port` 授权白名单）；
5. **跨设备与云端回连边界（P1-06）**：绝不假设浏览器所在设备拥有后端服务器的 GPU 资源，也不假设远程云端部署的 Canvloom 可直接调用用户个人电脑上的本地程序；若用户需要将云端 Canvloom 连接至个人电脑 GPU 服务，必须由用户自行建立受控网络连接（如私密 VPN / 内网隧道，或未来独立立项的可选受控 Runtime Worker——Worker 仅登记为后续候选，不在首期开发）。
6. **禁止自动暴露公网端口**：Canvloom 严禁自动将本地推理服务监听地址改为 `0.0.0.0` 或自动配置公网端口映射；任何局域网/跨机访问必须由用户手动配置防火墙与授权白名单。

---

## 12. 用户交互方案

规划统一入口 **「模型与扩展中心（Model & Runtime Hub）」**，服务于无限画布、Quick Studio 与 Motion Studio 全站，而非仅局限于 Motion Studio 侧栏。

### 12.1 三种统一接入方式与 11 项核心界面要素

前端「模型与扩展中心」首先向用户提供清晰并列的**三种接入方式**，践行「已有环境优先复用、缺失能力按需安装」：

1. **连接已有服务**：手动配置或一键连接本机已部署的 Ollama、llama.cpp、vLLM、ComfyUI 等兼容服务（支持本机/局域网/远程地址），自动通过服务 API 同步已注册模型与能力，标注为 `外部管理（只读保护）`。
2. **导入已有模型**：选择本机已有权重目录或 `.gguf`/`.safetensors` 文件，校验格式与许可后原位引用（零重复下载、零强制复制）；删除配置时明确提示「仅移除 Canvloom 引用，不删除原文件」。
3. **按需安装新模型**：当本机缺失所需模型或运行环境时，从可信目录按硬件推荐选择并确认下载与 SHA-256 校验；遇格式/版本不兼容或需额外下载依赖时，弹窗清晰说明原因与磁盘/显存需求并等待确认。

```mermaid
flowchart TB
    Nav["顶部/侧边统一入口：模型与扩展中心"] --> Entry["三大接入入口<br/>连接已有服务 / 导入已有模型 / 按需安装新模型"]
    Nav --> Tab1["1. 创作模式与环节路由<br/>本地 / 云端 / 混合 + 分环节模型指派"]
    Nav --> Tab2["2. 实际执行节点硬件状态<br/>CPU/GPU/VRAM/内存/磁盘 + 运行中模型"]
    Nav --> Tab3["3. 模型目录与已安装模型<br/>归属标签(外部/托管) / 许可与兼容提示 / 引用管理"]
    Nav --> Tab4["4. 推理服务与扩展管理<br/>已连接服务 / 托管启停与卸载 / 共享负载提示 / Blender"]
    Nav --> Tab5["5. 下载与缓存队列<br/>进度 / 暂停续传 / SHA-256 校验 / 托管缓存清理"]
```

1. **设备与推理服务器硬件状态**：以直观进度条展示目标推理节点的 GPU 型号、显存/内存/磁盘占用与后端类型（CUDA / Metal / CPU），明确标注「检测目标：本机 / 远程推理节点」。
2. **已安装模型**：展示本地可用模型、磁盘大小、量化级别、运行态（已加载/未加载）及一键卸载显存/删除权重按钮。
3. **可安装模型目录**：按模态（语言与视觉 / 图像 / 视频）分组，默认置顶宽容许可推荐项，清晰标注体积、硬件要求来源标签（官方推荐 / 理论估算 / 已实测）与许可证摘要。
4. **已连接推理服务**：统一管理本机托管引擎与外部自建服务（Ollama、llama.cpp、vLLM、ComfyUI），提供非计费连接测试。
5. **下载管理**：集中展示下载进度、速率、断点续传、取消与 SHA-256 校验结果。
6. **模型运行状态**：实时反映加载中、就绪、推理中、排队释放显存状态。
7. **资源占用监控**：展示当前 GPU 显存、系统内存与模型目录磁盘占用，支持一键释放闲置显存。
8. **许可证与兼容性提示**：对受限社区许可（如 `MiniMax-H3`、`LTX-2`、`FLUX.1-dev`）提供简洁明确的商用/地域限制提示与原文确认弹窗，绝不隐瞒真实限制。
9. **创作运行模式选择**：清晰切换「完全本地」「云端 API」「混合创作」三种模式，并在全局状态条简洁标识当前模式。
10. **分环节模型指派**：按创作环节（创意策划与分镜、视觉分析、图像素材、视频镜头、配音）分别选择本地或云端模型。
11. **全生命周期操作按钮**：提供清晰的「安装 / 启动 / 停止 / 更新 / 卸载 / 清理缓存」操作，敏感操作带二次确认。

### 12.2 渐进式交互与长期 UI 规范约束

- **普通用户零命令行门槛**：采用“场景向导 → 硬件自动匹配推荐 → 一键确认下载 → 直接创作”渐进式交互，绝不要求普通用户手写 Python、CLI 参数或编排 ComfyUI 节点图。
- **专业用户无损兼容**：在折叠的「高级配置」中支持连接已部署的外部推理服务、自定义上下文/量化参数与导入经审核的受控工作流参数。
- **严格遵守「研发过程必须透明，用户界面必须简洁」**：默认界面使用简洁的中英双语产品文案，**严禁暴露** `L0`～`L6`、`P0-26`、`Static Compatibility`、`local_runtime_oom` 等内部研发术语；浅/深色主题正文对比度 `>= 4.5:1`、控件 `>= 3:1`、字号 `>= 12px`、保留键盘焦点与无布局跳动。

---

## 13. 多模型创作流程

### 13.1 三种创作运行模式与本地真实性分级（P0-02，与 Fast/Standard/Pro 正交）

> **核心真实性声明**：**不能仅凭 `localhost`、局域网地址或 `runtimeKind` 单独证明推理完全在本地执行**。例如，本地运行的 Ollama 若配置了 `OLLAMA_API_KEY` 或云端模型标签仍可能路由至云端；本地运行的 ComfyUI 若工作流包含 **Partner Nodes（API Nodes）** 仍可能调用外部付费商业 API。因此，Canvloom 必须严格区分 **「Canvloom 自身零云端调用」** 与 **「完整推理链路零外部商业调用」**，并引入三态执行真实性分级（具体字段命名可在实施时按既有路由与模型契约微调）：
> - **`verified_local`（已验证本地推理）**：已核验由本地权重执行且完整链路无外部商业推理调用（例如托管或受控离线实例、未配置云端路由凭据、ComfyUI 启用 `--disable-api-nodes` 且仅运行白名单本地核心节点）。
> - **`self_hosted_unverified`（自托管未验证）**：指向用户自建的本机、局域网或远程推理端点，Canvloom 自身未直接调用商业云端 API，但上游引擎内部是否转发云端或调用外部节点**无法由 Canvloom 完整验证**。
> - **`cloud`（云端调用）**：经 BYOK 明确调用商业云端模型 API。
>
> **诚实表述红线**：当仅达到 `self_hosted_unverified`、无法验证完整推理链路时，**严禁在界面、报告或文档中宣称“完全离线”“隐私绝对保障”或“实际费用绝对为零”**。

| 运行模式 | 模型调用边界 | 失败与降级行为 | 真实性分级与费用/网络边界 |
| --- | --- | --- | --- |
| **完全本地模式 (`local_only`)** | 严格阻止云端模型、已知商业/付费 API 节点（含 ComfyUI Partner Nodes 与 Ollama 云端模型标签）及未经授权的在线推理回退；仅路由至本地或用户明确授权的自托管端点 | 缺失模型或显存不足时明确中止并提示安装/降级方案，**严禁静默切换至云端付费模型** | 严格区分 `verified_local` 与 `self_hosted_unverified`；审计报告同时记录「Canvloom 侧商业 API 调用 = 0」与「完整链路验证状态」，并明确区分安装期网络下载与创作期推理网络边界 |
| **云端 API 模式 (`cloud_api`)** | 100% 保持现有 BYOK 架构与体验，用户自主配置任意供应商、Base URL、API Key 与协议 | 沿用现有 `router.Engine` 与重试/预算治理 | 标记为 `cloud`；不强制依赖 `api-zeno` 或任何特定商业供应商 |
| **混合创作模式 (`hybrid`)** | 按创作环节分别指派本地/自托管模型或云端模型（例如：本地模型策划/生图/生视频 + 可选云端模型审片 + Canvloom Runtime 程序化排版与动效 + FFmpeg 导出） | 本地环节失败时**严禁自动回退为云端付费调用**，须由用户显式确认切换 | 在执行前与执行报告中逐环节标注 `verified_local` / `self_hosted_unverified` / `cloud` 及对应付费预算授权，继续执行既有预算硬上限 |

> **正交原则**：`local_only / cloud_api / hybrid` 决定**推理执行位置与计费边界**；既有 `Fast / Standard / Pro` 决定**创作深度、规划/审片轮次与 Token/调用预算档位**。二者在数据结构与界面中严格独立，不得混为一谈。

### 13.2 两个最小真实垂直切片与视频可编辑能力边界（P1-05）

#### 切片 A：完全本地 AI 动效创作（L1 前置验证核心）

`自然语言需求` → `一种成熟的用户已有本地语言模型服务（如 Ollama / llama.cpp，支持轻量模型或 Qwen4）` → `结构化 Creative Brief / MotionSpec 或模板参数化` → `程序化 GSAP/Three.js 动效` → `Canvloom 沙盒 Runtime 技术验证` → `FFmpeg 确定性导出 MP4`

- **目标**：以最小工程代价率先证明用户价值——在 Canvloom 侧零商业 API 调用下，连接用户已有本地推理服务即可真实产出**可编辑**动效作品并导出 MP4。

#### 切片 B：完全本地多模态视频创作（L5 验证核心）

`自然语言需求` → `本地语言模型（外部创作 Agent）规划剧本、分镜、镜头提示词与排版结构` → `合规本地图像/视频模型（默认 Wan2.2 + Qwen-Image v1/FLUX.1-schnell；或在许可允许地域由用户自选 MiniMax-H3）生成分镜素材` → `落盘 Canvloom 资产服务（SHA-256 + 治理）` → `Canvloom Runtime 程序化文字排版、图形叠加与对象级动效编排` → `FFmpeg 音视频合成导出`

- **核心技术边界澄清**：`Qwen4`（或轻量本地 LLM）在切片 B 中严格担任**外部创作导演/编排 Agent**，而 `MiniMax-H3`、`Wan2.2` 等扩散模型在推理时仍必须使用其**自身配套的内部文本编码器与 VAE**；严禁错误假设可以用外部 LLM 直接替换视频模型内部组件。
- **视频可编辑能力诚实边界（P1-05）**：必须严格区分 **原生 AI 生成视频片段** 与 **程序化对象**：
  - **原生 AI 视频片段**：支持非破坏性时间裁剪、单镜头替换、时间轴编排、转场衔接与外部程序化图层叠加；**严禁宣称其内部像素或视频画面主体天然具备对象级编辑能力**。
  - **程序化对象（文字、SVG、Canvas、Three.js 场景与模板槽位）**：继续完整保留既有对象 ID 与生命周期、属性级局部修改（Local Patch）、图层顺序调整、版本历史与无损 Undo 能力，以及确定性 Runtime 预览与导出。

---

## 14. 预算、安全、异步任务与隐私治理

Local AI Runtime 必须在不削弱任何既有安全机制（Strict CSP、`sandbox="allow-scripts"`、SSRF 防护、AES-256-GCM 凭据加密、资产 fail-closed 治理）的前提下建设：

1. **本地服务认证、反向代理鉴权与网络访问边界（P1-06）**：
   - Canvloom 托管的本地推理进程默认**仅绑定 `127.0.0.1`**，严禁自动暴露公网端口或修改系统防火墙；
   - 授权端点管理、安装、目录配置与进程启停等高权限接口严格继承 `authorizeBlenderAdmin`（P0-26）宿主管理员门禁；**在反向代理部署场景下，禁止仅信任易伪造的 `X-Forwarded-For` 判断 Loopback，必须强制要求 `X-Canvloom-Admin-Token` 常量时间校验**；
   - 连接局域网/远程自建推理服务时支持 Bearer Token 并经 `internal/credential` AES-256-GCM 加密隔离存储，跨 Origin 重定向自动剥离敏感凭据头，绝不明文落盘或写入日志。
2. **细粒度 SSRF、HTTP/WebSocket Origin、DNS 重绑定与零无授权扫描（P1-06）**：
   - 严禁为了支持 Ollama/llama.cpp/vLLM/ComfyUI 等本地推理服务而全局放开 `allowPrivate=true` 或削弱现有 SSRF/CSP/沙盒机制；
   - 复用 `internal/protocol/safenet.go` 的 `NewSafeOriginScopedAssetClient` 机制，对 HTTP 与 WebSocket 连接同时实施**精确 `scheme + host:port` Origin 约束、重定向每跳复验与拨号期解析 IP 校验（防 DNS 重绑定）**；
   - 云元数据地址（`169.254.169.254`、IPv6 Link-Local 等）、Docker 特权容器、Docker Socket 挂载与无授权局域网扫描始终无条件禁止。
3. **资源归属隔离与外部资产删除保护（P0-01）**：
   - 后端 API 与存储层硬强制区分 `external_managed` 与 `canvloom_managed`；对 `external_managed` 服务与权重默认拒绝进程停止、全局 `/free`、全局中断、自动重启、环境升级、目录迁移、卸载及文件删除操作；删除 Canvloom 模型配置绝不联动删除外部权重文件。
4. **进程生命周期与权限隔离**：
   - 托管进程以当前非特权用户运行，清理无关敏感环境变量（如代理、主密钥、API Key），限定单任务日志与输出缓冲区上限，并记录清晰的信任边界声明（外部宿主子进程，非 OS 级沙盒）。
5. **模型权重与自定义节点供应链安全**：
   - 仅支持白名单官方源 + **SHA-256 强校验**；
   - 优先强制采用安全权重格式（`.gguf`、`.safetensors`），**默认禁止加载未经安全审查的 `.ckpt` / `.pkl` / `.pt`（防止 Python pickle 反序列化任意代码执行）**；
   - ComfyUI 接入仅允许调用 Canvloom 审核签名的**内置核心节点工作流模板**，禁止自动安装或执行未经审计的第三方自定义节点（Custom Nodes），禁止向 ComfyUI 注入任意 Python 代码或 Shell 命令。
6. **异步任务持久化、幂等恢复与多项目/多用户隔离（P1-04）**：
   - 直接复用 `internal/scheduler` SQLite 持久化状态机，持久化记录**上游任务 ID、任务归属（`projectId`/`ownerId`）、请求幂等键**；
   - **断连与未知态治理**：提交超时或断连进入 `unknown` 态，严禁盲目重复提交；WebSocket 断连后自动回退为主动查询上游状态（如 `/queue`、`/history`）完成状态与产物恢复；
   - **受控素材传输与隔离**：远程/本地推理服务的素材上传与产物下载强制执行文件大小上限、MIME 嗅探、像素解码防解压炸弹（`asset.InspectImageBytes`）与 `ffprobe` 媒体硬上限校验；所有路径执行 `filepath.Clean` + `EvalSymlinks` + 根目录 Containment 防穿越；按项目与用户分配**独立任务临时目录**与事务级 `asset_refs` 归属隔离，任务结束或异常退出时自动清理临时目录。
7. **隐私与本地真实性审计边界（P0-02）**：
   - 每次运行在 `internal/usage` 生成结构化审计记录，明确标注 `executionAuthenticity`（`verified_local` / `self_hosted_unverified` / `cloud`）、Canvloom 侧云端调用次数、已确认 API 费用与未知费用；
   - 仅当完整链路核验为 `verified_local` 时才允许标记「已验证本地零商业 API 调用」；`self_hosted_unverified` 严禁宣称完全离线、隐私绝对保障或实际费用为零。

---

## 15. L0～L6 正式任务与验收门禁

> **诚实验收与分阶段授权纪律**：
> 1. **L0 规划验收与 L1 实施授权彻底分离**：L0 路线图复审通过并合入文档，**绝不代表 L1 已获得实施授权**；当前专项状态继续保持 **`规划完成 / 待实施授权`**，不改变现有研发专项优先级。
> 2. **最小用户价值前置（P1-03）**：保留 L0～L6 正式阶段编号，但遵循「先在 L1/L2 验证最小真实用户价值，再在 L3/L4 建设完整管理中心与高级资源调度」原则，不要求首期实现全部引擎安装器、全平台适配和高级生命周期管理。
> 3. 严禁将“模型 API 连通”“Mock 测试通过”或“单次视频生成成功”表述为成熟产品能力。

### L0：架构审计与成熟开源生态选型（规划完成 / 待实施授权）

- **任务编号**：`L0-01`（源码审计与复用边界）、`L0-02`（开源生态与九维度许可矩阵核验）、`L0-03`（共享/独占边界、真实性分级与四类部署拓扑定稿）、`L0-04`（正式路线图与索引归档）。
- **前置依赖**：`main` 基线（Q8 实验性工程结项，PR #51）。
- **验收条件**：完成本路线图文档与顾问复审整改、通过 `check_public_repo_hygiene.py` / `check_version_consistency.py` / `test_motion_q0.py` 与五项 GitHub Actions CI 全绿。
- **退出条件**：独立技术顾问复审通过并由维护者批准合并文档 PR；**合并 L0 文档不自动触发 L1 实施**，启动 L1 需维护者另行明确授权。

### L1：本地语言及视觉模型接入（最小垂直切片 A · 前置价值验证）

- **任务编号**：`L1-01`（`openai.chat` 补齐 `response_format` JSON Schema 与多模态兼容）、`L1-02`（Origin-Scoped 本地/局域网/远程白名单客户端、DNS 重绑定与重定向防护、反向代理 Admin Token 校验及 Provider `ownership=external_managed` 扩展）、`L1-03`（`router.Engine` 运行模式门禁与 `verified_local` / `self_hosted_unverified` / `cloud` 真实性分级，阻止 `local_only` 云端回退与已知云端模型标签）、`L1-04`（优先验证**一种**成熟的用户已有推理服务如 Ollama 或 `llama.cpp`：服务 API 拉取已注册模型与能力、手动配置四类部署拓扑地址且禁止无授权局域网扫描）、`L1-05`（切片 A 端到端闭环：支持轻量级 Apache 2.0 模型或 Qwen4 完成真实本地动效生成/模板参数化与 FFmpeg MP4 导出）。
- **前置依赖**：L0 文档合入且获得维护者明确的 L1 实施授权。
- **验收条件**：① 优先基于一种成熟用户已有推理服务（不要求首期建设安装器）完成服务 API 模型/能力/健康状态拉取、流式输出、结构化 JSON、视觉输入、超时、取消与断连恢复测试，并产出真实可编辑动效 MP4；② 验证 **Docker 部署 Canvloom 连接宿主机**（`host.docker.internal` / Linux `host-gateway`）、**同 Docker 网络独立容器**及**局域网/远程自托管服务**的标准 HTTP API 连通性，不要求向容器复制权重或 CUDA/PyTorch，Canvloom 重启不停止外部服务；③ 严格执行 `verified_local` 与 `self_hosted_unverified` 区分，未验证完整链路时不宣称完全离线或实际零费用；④ SSRF/安全回归证明未全局放开 `allowPrivate`、未启用 `privileged`/Docker Socket、反向代理下强制 Admin Token 校验、外部共享服务零破坏性管理；⑤ 现有云端 BYOK 测试 100% 回归通过。
- **风险与可延期项**：多引擎安装器、全平台打包与高级生命周期管理明确延期至 L3/L4；vLLM/SGLang/MLX 在 L1 仅作 OpenAI 兼容外部连接。

### L2：本地图像与视频生成接入（最小多模态素材闭环 · 前置价值验证）

- **任务编号**：`L2-01`（`internal/protocol/adapters/comfyui` 受控白名单核心节点工作流适配器，默认禁用 Partner Nodes 并记录多文件依赖清单）、`L2-02`（接入 `internal/imagegen` 优先验证**一种**合规图像模型如 `Qwen-Image v1` 或 `FLUX.1-schnell`，经正式 `internal/asset` 治理入库）、`L2-03`（复用 `internal/scheduler` SQLite 持久化调度接入**一种**合规视频模型如 `Wan2.2`，含上游任务 ID/归属、请求幂等、未知状态核实、WebSocket 断连主动查询恢复、受控上传下载上限与独立任务目录隔离）、`L2-04`（定向取消能力核验——不支持定向取消时仅停本地等待并记 `cancel_requested`/`unknown`，严禁对外部共享 ComfyUI 调用全局 `/api/interrupt` 或 `/free`；完成资产进入画布并做简单组合 FFmpeg 导出）。
- **前置依赖**：L1 工程验收通过并获维护者 L2 授权。
- **验收条件**：① 零 ComfyUI GPL 源码复制、零未审第三方 Custom Nodes、阻断 ComfyUI Partner Nodes 云端调用；② 一种合规图像模型 + 一种合规视频模型真实生成产物经 `asset_governance` 入库并可在画布中完成简单组合与 FFmpeg 导出；③ 共享服务竞态与取消回归证明：不支持定向取消时不谎报上游已取消、不误伤其他应用任务、WebSocket 断连后可通过主动查询恢复状态与产物；④ 多项目/多用户任务目录隔离与外部未知资源占用如实标记 `unknown`。
- **风险与可延期项**：不要求在 L2 建设 ComfyUI 自动安装器或多模型管理面板；Diffusers 独立后端延后按需评估。

### L3：本地模型及运行环境管理中心（在 L1/L2 证明价值后建设）

- **任务编号**：`L3-01`（抽象通用 `internal/localruntime` 扩展框架，硬区分 `external_managed` 与 `canvloom_managed`，优先复用已有 Python/CUDA/ComfyUI/Blender 兼容环境并统一纳入既有 Blender 扩展）、`L3-02`（SQLite 迁移扩展 `models` 表本地元数据、实例与节点区分、多文件依赖清单、`ownership`、`storage_mode=referenced_in_place` 与许可确认记录）、`L3-03`（检测、导入与原位引用已有权重目录实现零重复下载/零强制复制 + 可断点续传与 SHA-256 校验按需下载器 + 格式/版本不兼容与额外下载确认提示）、`L3-04`（仅针对 `canvloom_managed` 资源的启停/更新/回滚/卸载与自定义存储目录，强制拦截针对 `external_managed` 的停止/升级/迁移/卸载/删除/全局释放请求）、`L3-05`（前端统一「模型与扩展中心」UI，完整提供「连接已有服务」「导入已有模型」「按需安装新模型」三种接入方式，并通过双语/WCAG AA 验收）。
- **前置依赖**：L1、L2 验收通过并获维护者 L3 授权。
- **验收条件**：① 已有兼容运行环境与兼容权重目录被优先原位复用，自动化验证 **0 重复下载、0 强制文件复制**；② Docker 部署下可直接管理并连接宿主机（`host.docker.internal` / `host-gateway`）、同网独立推理容器与远程服务，无需向 Canvloom 容器复制宿主机权重/ComfyUI/CUDA，且 Canvloom 容器重启或升级绝不停止外部推理服务；③ 尝试对 `external_managed` 服务/权重执行停止、升级、迁移、卸载、删除或全局释放时后端 fail-closed 拒绝，删除 Canvloom 模型配置后外部权重文件字节级完好；④ 格式/版本不兼容或需额外下载时完整展示原因与资源需求并阻塞等待用户确认；⑤ 严格执行 P0-26 宿主管理员门禁（Docker/远程默认禁用在线安装、反向代理强制 Token）、SHA-256 篡改拦截与受限许可确认门禁；⑥ 默认前端界面 0 内部研发术语泄漏，浅/深色对比度达标。
- **风险与可延期项**：跨平台安装器维护成本高（优先复用已有环境与受控单二进制托管，复杂 Python/CUDA 环境不自动静默安装）。

### L4：硬件感知与多模型资源调度

- **任务编号**：`L4-01`（`internal/hardware` 跨平台探测、严格区分容器/宿主机/远程资源、硬件三档分级与三态规格标签、禁止无授权局域网扫描门禁）、`L4-02`（复用 `internal/scheduler` 扩展显存租约锁，严格分流 `canvloom_managed` 独占卸载与 `external_managed` 共享非破坏协作，防止同类引擎/模型重复启动与重复加载）、`L4-03`（共享服务并发竞态、未知资源占用上报、取消后状态核实、本地超时/断连非释放语义与下载/推理混合队列）、`L4-04`（受控硬件压力测试：独占单卡顺序切换与共享服务多客户端并发隔离验证）。
- **前置依赖**：L2、L3 验收通过并获维护者 L4 授权。
- **验收条件**：① 严格区分 **Canvloom 容器资源**、**宿主机资源** 与 **远程推理服务器资源**，Docker 容器内绝不冒充宿主机硬件，外部服务不支持上报时如实标记 `unknown`，零无授权局域网扫描；② 相同引擎/模型已就绪时不重复启动进程、不重复加载实例；③ 共享服务竞态测试通过：队列暂时空闲不触发独占接管，严禁对 `external_managed` 执行全局 `/free`/卸载/中断/自动重启，其他应用正在运行的任务 100% 不受影响；④ 取消后状态核实与本地超时/断连恢复正确，不支持定向取消时如实停留在 `cancel_requested`/`unknown`；⑤ 独占托管实例在实测硬件档位下顺序切换与异常租约回收通过。
- **风险与可延期项**：AMD ROCm / 跨平台显存实时读数差异（优先保证 NVIDIA CUDA + Apple Metal + CPU-only，其余如实标记 `unknown` 或保守策略）。

### L5：完全本地与混合创作闭环（垂直切片 B）

- **任务编号**：`L5-01`（无限画布 DAG 与 Motion Studio 接入「完全本地 / 云端 / 混合」三模式、三态真实性标识与分环节模型指派）、`L5-02`（切片 B 端到端闭环：外部创作 Agent 策划分镜 → 合规本地图像/视频镜头 → 资产入库 → 程序化排版与动效叠加 → FFmpeg 导出）、`L5-03`（混合模式预算授权与零静默费用回退验证）、`L5-04`（可编辑能力边界回归：明确验证原生 AI 视频片段与程序化对象两类能力）。
- **前置依赖**：L1～L4 全部验收通过并获维护者 L5 授权。
- **验收条件**：① 切片 B 端到端产出作品与 MP4，严格区分 `verified_local` 与 `self_hosted_unverified` 审计口径；② 混合模式下本地环节失败绝不自动触发付费云端调用；③ **视频可编辑能力诚实验收（P1-05）**：原生 AI 视频片段支持非破坏性时间裁剪、镜头替换、时间轴编排及外部图层叠加（**不宣称其内部像素或主体具备对象级编辑能力**）；程序化文字、SVG、Canvas、Three.js 等对象继续完整保留对象级编辑、Local Patch 与无损 Undo 能力。

### L6：真实质量评测、部署兼容性与发行验收

- **任务编号**：`L6-01`（小批量优先的受控对照实验与独立人工盲评验收）、`L6-02`（性能与资源实测基准：任务耗时、实际推理设备、模型版本、冷启动耗时、切换耗时、峰值 VRAM/RAM/磁盘、失败率与取消恢复率）、`L6-03`（跨平台与四类部署拓扑兼容验证：单机本地、Docker + 宿主机 GPU [`host.docker.internal` / Linux `host-gateway`]、同 Docker 网络独立推理容器、局域网与远程自托管 GPU 服务器；验证轻量镜像零 GPU 膨胀、非 `privileged`、无 Docker Socket、无宿主机全盘挂载、云端回连需用户自建 VPN/受控网络与重启不终止外部服务）、`L6-04`（故障与保护专项演练：已有环境复用、零重复下载、共享服务竞态与他方任务零影响、未知资源占用与取消后状态核实、外部资产删除保护、容器/宿主机/远程资源区分、无 GPU/显存不足/断连恢复、零无授权局域网扫描与本地真实性审计）、`L6-05`（既有云端 BYOK 用户全量回归、SSRF/DNS 重绑定/HTTP-WS Origin/反向代理鉴权渗透与四层许可证最终验收）。
- **前置依赖**：L5 验收通过且获得维护者评测授权（如含云端对照组则须另行获得付费预算书面授权）。
- **验收条件**：完成第 16 节全部量化、专项保护测试与盲评记录，**严格分离五项独立结论（工程验收、实际能力激活、艺术质量、资源消耗、本地零商业 API 费用）**，五项 GitHub Actions CI 全绿，安全与许可清单零未决阻塞项，维护者与独立技术顾问共同签署阶段结论。

---

## 16. 真实评测方案

### 16.1 分阶段小批量受控评测策略

**优先进行小批量真实验证，不要求首轮即跑完全部六组对照实验**。按「先验证最小核心链路（如小批量 G1/G2 本地基线与硬件实测），再按维护者授权决定是否扩展云端对照与多组消融」的节奏推进（凡涉及商业云端对照组，必须按 T5-D 12 项字段先取得维护者书面预算授权）：

1. **条件 G1（纯本地程序化动效 · 首轮优先小批量）**：本地语言模型（轻量模型及/或 `Qwen4-35B-A3B`）+ Canvloom 程序化动效/模板。
2. **条件 G2（纯本地多模态成片 · 首轮优先小批量）**：本地语言模型 + 合规本地图像/视频模型（如 `Wan2.2` + `Qwen-Image v1`，及适用地域可选 `MiniMax-H3`）+ 程序化排版与导出。
3. **条件 G3（纯云端对照 · 按需授权）**：相同任务下使用商业云端模型（BYOK）。
4. **条件 G4（本地 + 云端混合 · 按需授权）**：例如本地模型生成草图/分镜/素材 + 云端模型策划或审片。
5. **条件 G5（硬件档位与量化消融）**：覆盖入门/中端/高配三档硬件与不同量化级别对照，产出真实实测硬件推荐表。
6. **条件 G6（降级与边界压力）**：无 GPU、显存不足、共享服务并发冲突与推理服务中途断连恢复验证。

### 16.2 必采指标体系与五维度独立结论

| 维度 | 具体指标 | 采集口径 |
| --- | --- | --- |
| **艺术与产品效果** | 视觉质量、动效质量、叙事表达、指令遵循、对象可编辑性（严格区分程序化对象与原生视频片段）、成片完整性 | 1–5 分人工盲评 + 自动化对象探针/FFprobe 校验 |
| **时间与性能** | 任务总耗时、模型冷启动耗时、阶段间切换耗时、Tokens/s 或秒/帧、实际推理设备与具体模型版本 | 服务端权威计时器与运行时元数据记录 |
| **硬件与存储资源** | 峰值独立显存（VRAM）、峰值系统内存（RAM）、磁盘权重与临时缓存峰值（无法采集时如实记 `unknown`） | 实际推理宿主采样或服务端上报 |
| **成本与真实性审计** | `executionAuthenticity`（`verified_local` / `self_hosted_unverified` / `cloud`）、商业 API 调用次数、本地调用次数、已确认 API 费用、未知费用（`unknown`） | `internal/usage` 权威账本，未知费用严禁填 `0` |
| **工程稳定性** | 任务失败率、OOM 触发率、取消响应与取消后状态核实率、断连恢复率、共享服务他方任务零影响率 | 自动化压力与竞态日志统计 |

**五项独立验收结论（严禁混为一谈）**：每轮评测报告必须分别出具：① **工程验收**；② **实际能力激活**；③ **艺术质量**；④ **资源消耗（硬件/耗时/显存/磁盘）**；⑤ **本地零商业 API 费用与链路真实性状态**。

### 16.3 人工盲评与审片工作台纪律

严格复用 Canvloom 既有独立本地浏览器盲评工作台 **`scripts/motion_review_workbench.py`**（按需扩展本地设备/耗时/真实性元数据展示，绝不重复建设互不兼容系统）：

- 必备能力：按实验任务分组切换、多视频并排同步播放/暂停/进度 Seek、原始样稿与关键帧对照、逐维度交互评分、文字评语、本地独立 JSON 自动持久化、一键「复制评分汇总」、独立「导出评分 JSON」下载按钮。
- 盲评纪律：完成全部打分前禁止暴露纯本地/纯云端/混合组别与模型身份；导出 JSON 包含 `schemaVersion`、`batchId`、匿名样本 ID、各维度评分、评语、完成状态、ISO-8601 UTC 时间戳及 MP4 SHA-256。
- 证据保护：每次评测使用独立批次目录，**严禁覆盖或改写 Q0～Q8 历史冻结视频、评分 JSON 与 SHA-256 索引**。

### 16.4 已有环境复用、零重复下载、共享服务竞态与外部资产删除保护测试规划

在 L1、L2、L3、L4 与 L6 自动化及实机验收中，必须纳入以下五类专项工程回归测试（全部可零付费执行）：

| 测试专项 | 核心测试场景 | 必过断言（Pass Criteria） |
| --- | --- | --- |
| **1. 已有环境复用测试** | 本机已安装兼容 Ollama / `llama.cpp` / ComfyUI / Python / CUDA / Blender 时执行检测与任务提交 | 直接复用现有环境与服务实例；进程数无冗余新增；不触发任何系统组件静默安装；不兼容版本时显式给出原因与需求并等待确认 |
| **2. 零重复下载与原位引用测试** | 指向已有兼容 `.gguf` / `.safetensors` 权重目录导入并注册模型 | 磁盘占用增量近似 `0`（不复制原始权重文件）；网络下载请求为 `0`；`storage_mode = referenced_in_place` 与原文件 SHA-256 校验通过 |
| **3. 共享服务竞态与取消核实测试** | 模拟外部应用与 Canvloom 同时向 `external_managed` Ollama / ComfyUI 提交任务，并触发队列短暂空闲、Canvloom 取消、超时与 WebSocket 断连 | ① 队列暂时空闲不触发全局 `/free` 或全局卸载；② 严禁对外部共享服务下发全局 `/api/interrupt` 或自动重启，**外部应用任务 100% 正常完成不受影响**；③ 不支持定向取消时停留在 `cancel_requested`/`unknown` 且不谎报已取消；④ WS 断连后主动查询恢复状态与产物 |
| **4. 外部资产删除保护与真实性边界测试** | ① 删除 `external_managed` 模型配置；② 对外部服务/权重发起 Stop/Update/Uninstall/Delete；③ 在 `local_only` 下传入云端模型、ComfyUI Partner Nodes 或 Ollama 云端标签 | ① 外部权重文件字节级完好；② 破坏性管理请求全部返回 `403/409`；③ `local_only` 阻止已知云端路由，无法核验上游时如实标为 `self_hosted_unverified` 且不宣称完全离线/零费用 |
| **5. 跨拓扑与网络安全边界测试** | Docker 跨宿主机/同网容器/远程连接、反向代理鉴权、DNS 重绑定、跨 Origin 重定向与未授权私有 IP / 局域网扫描校验 | ① 容器内不冒充宿主机硬件；② 非 `privileged`、无 Docker Socket、无全盘挂载；③ 反向代理下强制 Admin Token；④ 未全局放开 `allowPrivate`，非授权私有/云元数据 IP 被 SSRF 阻断，零无授权局域网扫描 |

---

## 17. 风险与后续扩展

| 风险类别 | 具体风险描述 | 缓解策略 |
| --- | --- | --- |
| **许可证合规风险** | `MiniMax-H3`、`LTX-2`、`FLUX.1-dev`、`Qwen-Image-2.1` 等存在地域、营收或权重非商用限制，误设默认或打包权重将导致法律风险 | 严格执行 Permissive-First 默认白名单（Apache 2.0/MIT）；固定具体版本与官方 LICENSE 链接；受限模型永不打包、永不设默认；明确自连服务不免除许可义务 |
| **GPL 传染与节点许可风险** | `ComfyUI` 核心为 GPL-3.0，且第三方 Custom Nodes 许可各异、Partner Nodes 可能触发付费云端调用 | 严格遵循外部独立进程 + HTTP/WS 隔离，不复制 GPL 源码；独立核算引擎/权重/工作流/节点四层许可；默认禁用第三方未审节点与 Partner Nodes |
| **共享服务误杀与竞态风险** | 误将共享外部服务当成独占实例执行全局 `/free`、全局中断或卸载，破坏用户其他应用任务 | 硬性分流 `external_managed` 与 `canvloom_managed` 权限；禁止对共享服务执行全局破坏性操作；不支持定向取消时诚实标记 `cancel_requested`/`unknown` |
| **本地真实性误报风险** | 仅凭 `localhost` 或自托管地址宣称完全离线与零费用，忽视 Ollama 云端路由或 ComfyUI Partner Nodes | 强制区分 `verified_local` / `self_hosted_unverified` / `cloud`，无法验证完整链路时严禁宣称完全离线或绝对零费用 |
| **硬件门槛与 OOM 风险** | `Qwen4-35B-A3B` 含 20.5B N-gram 表，视频模型权重庞大，消费级单卡极易 OOM 或速度过慢 | 实施三档硬件分级与轻量级 Apache 2.0 模型支持，不把 Qwen4 作为最低必装档位；严格区分官方规格、理论估算与实测数据 |
| **供应链与代码执行风险** | 恶意模型文件（`.pkl`/`.ckpt`）或第三方 ComfyUI 自定义节点可能导致宿主机任意代码执行 | 默认仅接受 `.gguf`/`.safetensors` + SHA-256 校验；仅允许 Canvloom 审核的内置核心节点工作流 |
| **四类部署拓扑错配与安全风险** | Docker 容器或远程服务器用户误将容器状态当成宿主机硬件，或在反向代理/跨机连接中放宽 SSRF/特权容器 | 清晰区分**四类部署拓扑**与容器/宿主机/远程三类资源；严禁 `privileged`、Docker Socket、全盘挂载、自动暴露公网端口与全局关闭 SSRF；反向代理强制 Admin Token |

**后续扩展方向（L6 验收之后独立评估）**：

- 面向云端部署连接个人电脑 GPU 用户的可选轻量级 **Local Runtime Worker / 桌面伴随程序** 必要性与安全论证（仅登记为后续候选，不在首期开发）；
- 多 GPU / 分布式自托管推理集群路由与负载均衡；
- 为未来音频专项（用户自托管外部音频 API）与高级 AI 三维专项（用户自托管外部 3D 生成服务）提供统一的本地推理接入契约（不违背各自专项既有红线）。

---

## 18. 与现有正式路线图的关联

1. **独立产品级基础设施定位**：`Local AI Runtime` 是独立于 `Motion Agent 2.5` 的长期 AI 推理基础设施专项，**不属于 Q7 或 Q8 的追加任务**，绝不重新打开已结项的 Q7/Q8。
2. **保留既有研发顺序与全部专项边界**：
   - 保留当前主线：**模板优先 AI 动效工作室（含 T8-A 模板基座整改）** 与 **T5 模型路由与素材优先质量演进**；
   - 保留后续规划：**M9 Style DNA 2.0** → **Motion Audio & Sound Design 独立音频专项** → **Advanced AI 3D Production 高级 AI 三维制作专项**；
   - 本轮仅完成新专项规划收尾，**不擅自改变既有研发优先级、阶段编号或 `VERSION = 0.5.0` 版本计划**。
3. **与其他专项的协同红线**：
   - **音频专项**：继续坚持「精选授权本地音频库 + Audio Director + MotionSpec 事件级音效 + FFmpeg 混音 + BYOK 外部音频 API」架构，**不借 Local AI Runtime 默认内置大型 AI 音乐生成模型**；
   - **高级三维专项**：继续坚持「Three.js 实时编排 + 外部可选 Blender GLB」边界，未来可复用 Local AI Runtime 统一扩展治理中心管理外部工具与自托管服务。
4. **建议推进节奏**：建议在当前模板优先主线稳定后，由维护者择机优先授权 **L1（连接一种成熟用户已有推理服务完成最小本地动效与导出闭环）** 验证核心用户价值，再结合实测反馈决定是否依次推进 L2～L6。

---

## 19. 参考资料与官方来源索引

> 核验日期：2026-12-31。实际实施前须重新核验各上游仓库最新提交、具体版本与 `LICENSE` 文件原文。

1. **Canvloom 仓库内部权威文档与源码**：
   - `docs/roadmap/Canvloom_Product_Development_Roadmap.md`
   - `docs/roadmap/Canvloom_Template_First_AI_Motion_Studio_Roadmap.md`
   - `docs/roadmap/Canvloom_T5_Model_Routing_and_Asset_First_Quality_Roadmap.md`
   - `docs/roadmap/Canvloom_Motion_Audio_and_Sound_Design_Roadmap.md`
   - `docs/roadmap/Canvloom_Advanced_AI_3D_Production_Roadmap.md`
   - `docs/motion-quality/Q8-final-closeout-report.md`
   - `internal/provider/service.go`、`internal/model/service.go`、`internal/router/router.go`、`internal/protocol/safenet.go`、`internal/scheduler/scheduler.go`、`internal/imagegen/service.go`、`internal/asset/governance.go`、`internal/motion/blender/worker.go`、`internal/motion/blender/install.go`、`internal/api/extensions.go`
2. **模型官方 Model Card 与 LICENSE 来源**：
   - Qwen4 开源权重：`https://huggingface.co/Qwen/Qwen4-35B-A3B`（Apache 2.0，2026-12-04 发布）；`Qwen4-Max`（闭源托管 API，无开放权重）
   - MiniMax H3：`https://huggingface.co/MiniMaxAI/MiniMax-H3` 与 `https://huggingface.co/MiniMaxAI/MiniMax-H3-Image`（MiniMax H3 Community License，含美/欧/英/韩排除地域与 USD 20,000,000 营收条款）
   - Wan 系列：`https://huggingface.co/Wan-AI/Wan2.2-TI2V-5B`、`Wan-AI/Wan2.2-T2V-A14B`、`Wan-AI/Wan2.2-I2V-A14B`、`Wan-AI/Wan2.1-FLF2V-14B`（Apache 2.0）
   - 开源图像模型：`https://huggingface.co/Qwen/Qwen-Image`（v1 Apache 2.0，区分 `Qwen-Image-2.1` 自定义许可）、`https://huggingface.co/black-forest-labs/FLUX.1-schnell`（Apache 2.0）、`https://huggingface.co/black-forest-labs/FLUX.1-dev`（FLUX.1 [dev] Non-Commercial License：模型权重非商用、生成结果按条款受限商用）
   - 备选音视频模型：`https://huggingface.co/Lightricks`（LTX-2 Community License，USD 10,000,000 营收条款，待具体版本锁定）
3. **开源推理引擎官方仓库与关键能力核验依据**：
   - `https://github.com/ggml-org/llama.cpp`（MIT）
   - `https://github.com/ollama/ollama`（MIT；核验原生 `/api/generate` `keep_alive` 与 OpenAI `/v1/chat/completions` 能力差异，以及云端模型/凭据路由边界）
   - `https://github.com/vllm-project/vllm`（Apache 2.0）
   - `https://github.com/sgl-project/sglang`（Apache 2.0）
   - `https://github.com/ml-explore/mlx`（MIT）
   - `https://github.com/Comfy-Org/ComfyUI`（GPL-3.0；核验原生 `/api/interrupt` 与 `/free` 全局语义、Comfy API v2 定向取消及 Partner Nodes `--disable-api-nodes` 参数）
   - `https://github.com/huggingface/diffusers`（Apache 2.0）

---

## 20. 当前状态及实施授权边界

- **当前专项状态**：**规划完成 / 待实施授权**（L0 规划验收与 L1 实施授权彻底分离；合并本规划文档不代表 L1 已授权，亦不改变现有研发专项优先级）。
- **本轮交付范围**：仅包含本正式路线图文档及相关产品路线图/状态/交接索引的最小化更新，在独立 Git Worktree 分支 `docs/local-ai-runtime-roadmap` 上通过 Draft PR #53 交付。
- **本轮合规核验**：
  - 零生产功能代码改动；
  - 零新增大型依赖或推理引擎安装；
  - 零模型权重下载；
  - 零商业/付费模型 API 调用；
  - 根目录 `VERSION`（`0.5.0`）、默认策略（`Static Compatibility`）、`motion-m8-quality-baseline`（`95592a3403943779755f6af807ec2935e3f146df`）与全部历史冻结评测证据保持原样未动。
- **后续启动门槛**：在独立技术顾问完成最终复审并由维护者明确授权合并本规划文档前，PR #53 保持 Draft 状态；在维护者另行下达明确的 L1 实施授权前，**严禁**提前启动生产代码开发、修改默认策略、升版或发起付费模型评测。
