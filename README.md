<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/github/readme-banner-dark.png">
  <source media="(prefers-color-scheme: light)" srcset="docs/brand/github/readme-banner-light.png">
  <img alt="Canvloom" src="docs/brand/github/readme-banner-light.png" width="100%">
</picture>

# Canvloom

**开源全模态 AI 无限创作画布 | Open-Source Multimodal AI Infinite Canvas Workbench**

Repository: https://github.com/apizeno/Canvloom | Architecture: [docs/design.md](docs/design.md) | Releases: [v0.5.0](https://github.com/apizeno/Canvloom/releases/tag/v0.5.0)

[简体中文](#简体中文) | [English](#english)

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat&logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?style=flat&logo=react&logoColor=black)
![Vite](https://img.shields.io/badge/Vite-7-646CFF?style=flat&logo=vite&logoColor=white)
![React Flow](https://img.shields.io/badge/React%20Flow-12-FF0072?style=flat)
![SQLite](https://img.shields.io/badge/SQLite-WAL-003B57?style=flat&logo=sqlite&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-ready-2496ED?style=flat&logo=docker&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-10B981?style=flat)

</div>

---

## 💗 项目赞助 | Sponsor

> **api-zeno** — 面向开发者、创作者和团队的大模型 API 聚合服务平台 · LLM API Aggregation Platform
>
> 感谢 [**api-zeno**](https://api-zeno.com) 对 Canvloom 开源项目的赞助与支持。api-zeno 通过统一入口接入 GPT、Claude、Gemini、DeepSeek 等模型，支持统一 API Key、模型路由、备用渠道切换、额度与用量管理、OpenAI SDK 兼容接入，以及按 Token 计费、按量计费和套餐订阅（具体价格与模型可用性以官网当前展示为准）。
>
> Thanks to [**api-zeno**](https://api-zeno.com) for sponsoring and supporting the Canvloom open-source project. api-zeno is an LLM API aggregation platform for developers, creators, and teams, offering unified access to GPT, Claude, Gemini, DeepSeek, and other models with a single API key, model routing, fallback channel switching, quota/usage management, OpenAI SDK compatibility, and token-based, pay-as-you-go, or subscription plans (pricing and model availability are subject to the official website).
>
> - 🌐 官网 / Website: [https://api-zeno.com](https://api-zeno.com)
> - 🔌 OpenAI 兼容 Base URL / OpenAI-Compatible Base URL: `https://api-zeno.com/v1`
> - ℹ️ 说明 / Note: api-zeno 仅为 Canvloom 项目赞助支持方，**并非 Canvloom 的内置依赖或强制供应商**；Canvloom 始终保持供应商无关与 BYOK（自带 API Key）定位。 / api-zeno is a project sponsor only and is **not** a built-in dependency or required provider; Canvloom remains vendor-agnostic and BYOK.

---

## 简体中文

[English](#english)

### 项目简介

**Canvloom** 是一个独立开源、供应商无关、本地优先（Local-First）的全模态 AI 无限创作画布工作台。项目将 Go 模块化单体后端与 React 无限画布前端放在同一个仓库中，支持单二进制或单容器 Docker 自部署。

用户自带 API Key（BYOK），可以自由接入任意官方 API、模型聚合网关或本地模型服务（如 OpenAI、DeepSeek、OpenRouter、Ollama 等），在同一张无限画布上完成 **文本、图片、音频、视频** 四大模态的生成、组织、预览与持久化管理。

### 界面预览

#### 快速创作首页（真实 AI 精选图例 + 一键试一试 + Agent 技能 + 多参考输入）

![Canvloom 快速创作首页](docs/screenshots/studio-zh.png)

#### Canvloom Motion（原创左控右台 60fps 动效 IDE + 刻度时间轴 + VLM 审片）

![Canvloom Motion 动效工作台](docs/screenshots/motion-zh.png)

#### 无限画布工作台（苹果灰白天模式 + 底部悬浮工具栏 + 多模态连线联动）

![Canvloom 苹果灰白天模式工作台](docs/screenshots/canvas-light.png)

#### 多协议供应商与 BYOK 密钥管理（黑夜模式 + 实时 URL 预览）

![Canvloom 黑夜模式多协议供应商配置](docs/screenshots/providers-dark.png)

### 核心能力

- **Canvloom Motion（程序化 60fps 动效 Agent 工作台，v0.5.0 全面专业化升级）**：
  - **可信隔离运行时与确定性原语库**：全面移除 `allow-same-origin` 隔离沙箱（强制严格 CSP `connect-src 'none'`），内置本地 **GSAP 3** 与 **12 个确定性动效原语**（`splitTextReveal`、`maskReveal`、`drawSvgPath`、`countUp`、`cameraPush`、`explodeLayers`、`lightSweep`、`staggerCards`、`heroParallax`、`glowPulse`、`barChartGrow`、`wipeTransition`）。
  - **多阶段 Motion Agent 编排器 + `SKILL.md` 技能引擎 + 知识/案例/Style Profile**：支持 `快速 / 标准 / 专业` 三档执行模式，先生成结构化 `MotionSpec` v1.0 分镜，再按需注入 **4 个内置专业技能**、**6 大知识库**、**12 个多风格案例**与 **8 个结构化 Style Profile**（用户意图与配色永远优先），并在侧栏实时展示命中明细。
  - **两层质量审片与有界自修复闭环**：第一层自动化技术硬门槛（截断/外链/时间轴检测 + 自动 `tech-repair` 恢复）；第二层分镜自适应抽帧 **7 维度 VLM 审片评分卡**（后端权威加权计分，拒绝模型幻觉分数，有界修复复验 + 质量回退自动回滚）。
  - **工程级编辑与诚实导出**：支持生成中随时**取消**、**版本历史一键回退**、**点击分幕定向局部微调**、`540p·24fps` / `1080p·30fps` 导出规格切换（FFmpeg + `ffprobe` 校验，支持混入 TTS 配音音轨），以及一键 **`转入画布`** 成为实时 `MotionNode`。
- **「快速创作」+「Agent Skills」+「无限画布」三模式无缝联动**：创作页内置即梦级多轮对话流、12 素材全能多参考（`@图片1/@视频1/@音频1`）、**Agent 模式会话内直出与 6 大官方技能 + 自定义技能**、**上游拉取模型智能模态分类过滤**、AI 智能追问与免 Key 演示，结果随时一键转入无限画布继续延展。
- **AI 制片 Agent（Prompt-to-Canvas）**：一句话描述完整短片或营销套图，Agent 自动拆解视觉基调、分镜脚本、多镜头生图、首帧视频与旁白配音，一键铺开成无环 DAG 拓扑画布并支持立即全波次自动运行。
- **画笔局部重绘（Inpainting）+ 视频首尾帧与运镜控制**：内置 HTML5 交互式蒙版画笔（画笔 / 橡皮擦 / 笔刷尺寸 / 撤销 / 清空），导出标准透明镂空 PNG 蒙版透传给 OpenAI `/v1/images/edits` 与 fal.ai；视频节点支持**首帧 + 尾帧双图过渡**与 **7 档可视化运镜预设**。
- **主体与角色一致性库（`@主体` 引用）+ 故事板时间轴成片**：保存可复用的角色/商品/画风主体卡，在任意节点提示词中 `@主体名` 自动展开外貌描述并附带参考图；内置**故事板时间轴**支持画布分镜调序、浏览器内连续同步预览及本机 FFmpeg **一键合成 MP4 成片**。
- **6 大原生协议与四层解耦**：原生兼容 **OpenAI Chat**、**OpenAI Responses (`/v1/responses`)**、**Anthropic Messages (`/v1/messages`)**、**Google Gemini (`streamGenerateContent`)**、**fal.ai Queue** 以及 OpenAI Images / Audio / Videos 协议，内置结构化 URL 构建器（`root` / `prefix` / `custom`）并实时预览最终请求地址。
- **真正的多模态输入闭环（Vision / Img2Img / Img2Video）**：
  - **参考图输入节点**：支持本地拖拽上传、HTTPS 外链安全拉取（SSRF 防护）、Base64 / Data URI 导入与 `Ctrl+V` 剪贴板截图粘贴。
  - **全链路透传**：参考图或上游图片节点连入文本节点自动触发 **视觉理解（Vision）**，连入图片节点触发 **图生图（Img2Img）**，连入视频节点作为 **首帧图生视频（Img2Video）**。
- **全模态端到端创作与 DAG 拓扑执行**：
  - 支持 Kahn 拓扑排序与环路检测，一键按波次并发运行整条多模态工作流，并内置多套精选创作模板与 **AI 导演助手**（需求追问 + 提示词流式润色）。
  - **文本 / 图片 / 音频 / 视频** 四模态节点全面覆盖，支持自定义第三方 TTS 音色 ID、历史版本一键回切（`v1` / `v2` / `v3`）与高清**全屏灯箱预览（Lightbox）**。
- **持久化任务调度与防重复扣费**：内置 Go Worker 与状态机（`queued → submitting → polling → succeeded / failed / unknown / canceled`）及 `/api/v1/events` SSE 实时任务中心；服务崩溃重启后自动恢复轮询，提交超时进入 `unknown` 态且禁止静默重提。
- **现代画布创作体验**：黑夜模式与护眼苹果灰白天模式、中英双语切换、多项目画布切换管理、底部毛玻璃悬浮工具栏、**拖线松手快捷建节点**、连线悬停「×」断开/拖端点重连、撤销重做（`Ctrl+Z` / `Ctrl+Y`）与支持环路的「一键整理」。
- **模型注册中心、AUTO 路由与安全可移植**：优先级 AUTO 路由与诚实用量审计、本地 AES-256-GCM 凭据加密、出站 SSRF 防护、默认仅监听 `127.0.0.1`，以及不含任何密钥的 `.canvloom.zip` 项目导出/导入。

### 目录结构

```text
.
├── cmd/
│   └── server/                 # Go HTTP 服务入口与优雅退出
├── internal/
│   ├── api/                    # REST API 与 SSE 实时事件流
│   ├── app/                    # 依赖装配与调度器生命周期管理
│   ├── asset/                  # SHA-256 去重本地素材存储引擎
│   ├── config/                 # 环境变量与本地优先默认配置
│   ├── credential/             # AES-256-GCM 本地密钥加密存储
│   ├── model/                  # 模型注册中心与单价/优先级管理
│   ├── motion/                 # v0.5 Motion Agent（spec/skills/resources/agent/critic/runtime）
│   ├── project/                # 项目画布持久化与 .canvloom.zip 导出导入
│   ├── protocol/               # URL 构建器、SSRF 防护与 OpenAI 四模态适配器
│   ├── provider/               # 多协议供应商与通道管理
│   ├── router/                 # 手动指定与优先级 AUTO 路由引擎
│   ├── scheduler/              # SQLite 持久化任务调度器、重启恢复与 SSE Hub
│   ├── storage/sqlite/         # 纯 Go SQLite（WAL 模式，零 CGO）与 Goose 迁移
│   └── usage/                  # 调用耗时、Token 用量与估算费用审计
├── migrations/                 # 内嵌 SQL Schema 版本迁移脚本
├── frontend/                   # React 19 + TypeScript + Vite + React Flow 工作台
├── deploy/                     # 多阶段 Dockerfile 与 docker-compose.yml
├── docs/                       # 产品与技术架构设计文档
└── .github/workflows/          # GitHub Actions CI（Go 测试 + 前端构建）
```

### 快速开始

#### 方式一：Docker Compose 自部署（推荐）

```bash
docker compose -f deploy/docker-compose.yml up --build -d
# 浏览器打开 http://127.0.0.1:8080
```

#### 方式二：本地源码开发

环境要求：Go 1.24+（推荐 1.26）、Node.js 22+、pnpm。

```bash
# 终端 1：启动 Go 后端（默认绑定 127.0.0.1:8080）
go run ./cmd/server

# 终端 2：启动 React 前端开发服务
cd frontend
pnpm install
pnpm dev
# 浏览器打开 http://localhost:5173
```

#### 环境变量

| 变量名 | 默认值 | 说明 |
| --- | --- | --- |
| `CANVLOOM_ADDR` | `127.0.0.1:8080` | HTTP 服务监听地址 |
| `CANVLOOM_DATA_DIR` | `./data` | SQLite 数据库、本地素材与 `.master.key` 存放目录 |
| `CANVLOOM_MASTER_KEY` | *（自动生成文件）* | 可选，用于加密 API Key 的主密钥 |
| `CANVLOOM_STATIC_DIR` | *（空）* | 前端构建产物 `frontend/dist` 路径（用于单端口托管） |
| `CANVLOOM_ENV` | `development` | 运行环境：`development` 或 `production` |

### 测试与贡献

```bash
# 后端全量单元测试（SQLite 迁移、密钥加密、URL 构建、协议 Mock、路由、调度器、导入导出）
go test ./...

# 前端类型检查与生产构建
cd frontend && pnpm build
```

欢迎提交 Issue 与 Pull Request，参与开发前请先阅读 [CONTRIBUTING.md](CONTRIBUTING.md)、[AGENTS.md](AGENTS.md)、[安全政策](SECURITY.md)、[开发状态](docs/development-status.md) 和 [公开路线图](ROADMAP.md)。

---

## English

[简体中文](#简体中文)

### Overview

**Canvloom** is an independent, open-source, provider-agnostic, local-first multimodal AI infinite canvas workbench. It houses a modular Go monolith backend and a React Flow canvas frontend in a single repository, deployable as a standalone binary or a single Docker container.

Bring Your Own Key (BYOK) and connect official APIs, model aggregation gateways, or local inference servers (OpenAI, DeepSeek, OpenRouter, Ollama, etc.) to generate, organize, and manage **Text, Image, Audio, and Video** workflows on one infinite canvas.

### Screenshots

#### Quick Studio (Real AI Showcase Gallery + One-Click Prompt Recipes + Agent Skills)

![Canvloom Quick Studio](docs/screenshots/studio-en.png)

#### Infinite Canvas Workbench (Dark Mode + Floating Creation Dock + Node Inspector)

![Canvloom Infinite Canvas Dark Mode](docs/screenshots/canvas-dark-en.png)

#### Multi-Protocol Provider & BYOK Credentials (Dark Mode + Live Endpoint Preview)

![Canvloom Dark Mode Provider Manager](docs/screenshots/providers-dark-en.png)

### Key Features

- **Canvloom Motion (Programmatic 60fps Motion Agent Workbench, v0.5.0 Flagship)**:
  - **Hardened Isolated Runtime & 12 Deterministic Primitives**: Zero `allow-same-origin` isolated iframe sandboxing with strict CSP (`connect-src 'none'`), locally bundled **GSAP 3**, and **12 deterministic motion primitives** (`splitTextReveal`, `maskReveal`, `drawSvgPath`, `countUp`, `cameraPush`, `explodeLayers`, `lightSweep`, `staggerCards`, `heroParallax`, `glowPulse`, `barChartGrow`, `wipeTransition`).
  - **Multi-Stage Motion Agent + `SKILL.md` Router + Knowledge/Cases/Style Profiles**: Choose `Fast / Standard / Pro` tiers to plan a versioned `MotionSpec` v1.0 storyboard first, then inject **4 embedded skills**, **6 curated knowledge topics**, **12 multi-style reference cases**, and **8 composable Style Profiles** (user intent & palette always override) with live traceability in the inspector rail.
  - **Two-Layer Quality Audit & Bounded Repair Loop**: Layer 1 deterministic technical hard-gate (truncation/sandbox/timeline checks + automatic `tech-repair` recovery); Layer 2 scene-adaptive keyframe **7-dimension VLM Audit Scorecard** with authoritative backend weighted scoring, bounded repair-and-reverify cycles, and automatic regression rollback.
  - **Production Editing & Honest Export**: Live **Cancel** during generation, **one-click version rollback**, **click-a-scene localized refinement**, honest `540p·24fps` / `1080p·30fps` MP4 export with `ffprobe` verification + TTS audio muxing, and one-click **"Send to Canvas"** as a live `MotionNode`.
- **Tri-Mode "Quick Studio" + "Canvloom Motion" + "Infinite Canvas"**: Multi-turn creation feed with 12-asset multi-reference (`@Image1/@Video1/@Audio1`), **in-chat Agent Mode with 6 built-in Skills + custom skill creator**, **smart modality filtering for fetched upstream models**, Ask First clarification, and zero-key Demo Try.
- **Prompt-to-Canvas AI Production Agent**: Describe a complete short film or campaign in one sentence — the Agent decomposes a cohesive style guide, storyboard script, multi-shot images, first-frame videos, and master voiceover into an auto-laid-out DAG canvas ready to run immediately.
- **Brush Inpainting Mask Editor & Video First/Last Frame + Camera Motion**: Interactive HTML5 canvas mask brush (brush, eraser, size, undo, clear) exporting standard RGBA transparent-hole PNG masks for OpenAI `/v1/images/edits` and fal.ai; video nodes support **First + Last Frame** transitions and **7 visual camera motion presets**.
- **Subject Consistency Library (`@Subject`) & Storyboard MP4 Composer**: Save reusable Character, Product, and Style cards and mention `@Name` in any prompt to auto-inject descriptions and reference images; assemble canvas clips + audio into a reorderable **Storyboard Timeline** with synchronized in-browser playback and one-click local FFmpeg **MP4 export**.
- **6 Native Protocols & 4-Layer Decoupling**: Native adapters for **OpenAI Chat**, **OpenAI Responses (`/v1/responses`)**, **Anthropic Messages (`/v1/messages`)**, **Google Gemini (`streamGenerateContent`)**, **fal.ai Queue**, and OpenAI Images / Audio / Videos — with structured URL building (`root` / `prefix` / `custom`) and live endpoint previews.
- **Full Multimodal Image Input Closure (Vision / Img2Img / Img2Video)**:
  - **Reference Image Node**: Local drag-and-drop upload, SSRF-guarded HTTPS URL import, Base64 / Data URI import, and `Ctrl+V` clipboard paste.
  - **Automatic Downstream Routing**: Connect any Reference Image or Image node downstream to trigger **Vision** (Text), **Img2Img** (Image), or **Img2Video** first-frame generation (Video).
- **DAG Workflow Execution, Templates & AI Director**:
  - Kahn topological sort with cycle detection, concurrent wave execution, starter templates, and **AI Director** (3-question chip clarification + streaming prompt refinement).
  - Supports custom third-party TTS Voice IDs, one-click **History Version Switch** (`v1` / `v2` / `v3`), and a **Fullscreen Media Lightbox** with zoom & download.
- **Persistent Task Scheduler & Safe Retry**: SQLite-backed Go worker implementing `queued → submitting → polling → succeeded / failed / unknown / canceled`, live SSE Task Center (`/api/v1/events`), automatic restart recovery, and duplicate-billing protection for uncertain submission timeouts.
- **Modern Canvas UX**: Dark mode & low-glare Apple Gray light mode, bilingual UI (中文 / EN), multi-project switcher, floating bottom canvas dock, **drag-connect quick node creation**, hover `×` edge disconnect / drag-to-reconnect, Undo/Redo (`Ctrl+Z` / `Ctrl+Y`), and cycle-safe **Auto Layout**.
- **Security & Portability**: Local AES-256-GCM credential encryption, outbound SSRF guard, localhost-only binding by default, Priority AUTO Routing + Usage Audit, and zero-key `.canvloom.zip` Export/Import.

### Project Structure

```text
.
├── cmd/
│   └── server/                 # Go HTTP server entrypoint & graceful shutdown
├── internal/
│   ├── api/                    # REST API handlers & SSE event stream
│   ├── app/                    # Dependency wiring & scheduler lifecycle
│   ├── asset/                  # SHA-256 deduplicated local asset store
│   ├── config/                 # Environment config & local-first defaults
│   ├── credential/             # AES-256-GCM local credential encryption
│   ├── model/                  # Model Registry (priority & pricing)
│   ├── motion/                 # v0.5 Motion Agent (spec/skills/resources/agent/critic/runtime)
│   ├── project/                # Canvas persistence & portable .canvloom.zip
│   ├── protocol/               # URL builder, SSRF guard & OpenAI adapters
│   ├── provider/               # Multi-protocol provider & channel service
│   ├── router/                 # Manual & priority AUTO routing engine
│   ├── scheduler/              # SQLite task scheduler, recovery & SSE hub
│   ├── storage/sqlite/         # Pure-Go SQLite (WAL, zero CGO) & Goose runner
│   └── usage/                  # Latency, token & estimated cost audit log
├── migrations/                 # Embedded SQL schema migrations
├── frontend/                   # React 19 + TypeScript + Vite + React Flow UI
├── deploy/                     # Multi-stage Dockerfile & docker-compose.yml
├── docs/                       # Product & technical design specification
└── .github/workflows/          # GitHub Actions CI (Go tests + frontend build)
```

### Quick Start

#### Docker Compose (Recommended)

```bash
docker compose -f deploy/docker-compose.yml up --build -d
# Open http://127.0.0.1:8080
```

#### Local Development

Prerequisites: Go 1.24+ (1.26 recommended), Node.js 22+, pnpm.

```bash
# Terminal 1: Go backend (listens on http://127.0.0.1:8080)
go run ./cmd/server

# Terminal 2: React frontend dev server
cd frontend
pnpm install
pnpm dev
# Open http://localhost:5173
```

### Testing & Contributing

```bash
# Backend tests
go test ./...

# Frontend typecheck & production build
cd frontend && pnpm build
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

Engineering handoff and Q0 quality reports are tracked in `docs/engineering/` and `docs/motion-quality/`. The repository does not run paid model calls in normal CI. See `scripts/README.md` for the optional browser smoke test and authorized Motion benchmark commands.

### License

MIT License — see [LICENSE](LICENSE).
