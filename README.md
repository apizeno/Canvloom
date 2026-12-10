<div align="center">

# Canvloom

**开源全模态 AI 无限创作画布 | Open-Source Multimodal AI Infinite Canvas Workbench**

Repository: https://github.com/apizeno/Canvloom | Architecture: [docs/design.md](docs/design.md) | Releases: [v0.1.0](https://github.com/apizeno/Canvloom/releases/tag/v0.1.0)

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

## 简体中文

[English](#english)

### 项目简介

**Canvloom** 是一个独立开源、供应商无关、本地优先（Local-First）的全模态 AI 无限创作画布工作台。项目将 Go 模块化单体后端与 React 无限画布前端放在同一个仓库中，支持单二进制或单容器 Docker 自部署。

用户自带 API Key（BYOK），可以自由接入任意官方 API、模型聚合网关或本地模型服务（如 OpenAI、DeepSeek、OpenRouter、Ollama 等），在同一张无限画布上完成 **文本、图片、音频、视频** 四大模态的生成、组织、预览与持久化管理。

### 界面预览

#### 无限画布工作台（苹果灰白天模式 + 一键整理 + 节点属性面板）

![Canvloom 苹果灰白天模式工作台](docs/screenshots/canvas-light.png)

#### 多协议供应商与 BYOK 密钥管理（黑夜模式 + 实时 URL 预览）

![Canvloom 黑夜模式多协议供应商配置](docs/screenshots/providers-dark.png)

### 核心能力

- **供应商—协议—模型—路由四层解耦**：同一供应商可按需勾选多协议通道（`openai.chat`、`openai.images.generate`、`openai.audio.speech`、`openai.videos`），内置结构化 URL 构建器（`root` / `prefix` / `custom`）并实时预览最终请求地址。
- **全模态端到端创作**：
  - **文本节点**：SSE 实时流式输出，支持可选开关的 Temperature（兼容 Claude / 推理模型）与一键拉取上游模型列表。
  - **图片节点**：兼容 `b64_json` 与临时 `url` 返回，自动拉取并持久化到本地素材库。
  - **音频节点**：支持多音色与 `MP3` / `WAV` / `OPUS` 语音合成及画布内直接播放。
  - **视频节点**：支持画面比例、时长、清晰度（480p–4K）与帧率（24–60fps），基于 SQLite 持久化异步调度。
- **持久化任务调度与防重复扣费**：内置 Go Worker 与状态机（`queued → submitting → polling → succeeded / failed / unknown / canceled`）及 `/api/v1/events` SSE 实时任务中心；服务崩溃重启后自动恢复轮询，提交超时进入 `unknown` 态且禁止静默重提。
- **模型注册中心、AUTO 路由与诚实用量审计**：支持为各模态注册模型优先级（AUTO 优先路由）与可选单价，自动记录每次调用的真实模型、耗时、Token 与估算费用（未配单价明确标记未知，不伪造账单）。
- **轻量极简画布交互**：支持黑夜模式与护眼苹果灰白天模式、中英双语切换、拖拽上传本地素材、左侧素材库、节点右键菜单、撤销重做（`Ctrl+Z` / `Ctrl+Y`）与支持环路的「一键整理」自动排布。
- **安全与可移植**：本地 AES-256-GCM 凭据加密（主密钥与数据库分离）、出站 SSRF 防护、默认仅监听 `127.0.0.1`，以及不含任何密钥的 `.canvloom.zip` 项目导出/导入（防路径穿越与压缩炸弹）。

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

欢迎提交 Issue 与 Pull Request，参与开发前请先阅读 [CONTRIBUTING.md](CONTRIBUTING.md)。

---

## English

[简体中文](#简体中文)

### Overview

**Canvloom** is an independent, open-source, provider-agnostic, local-first multimodal AI infinite canvas workbench. It houses a modular Go monolith backend and a React Flow canvas frontend in a single repository, deployable as a standalone binary or a single Docker container.

Bring Your Own Key (BYOK) and connect official APIs, model aggregation gateways, or local inference servers (OpenAI, DeepSeek, OpenRouter, Ollama, etc.) to generate, organize, and manage **Text, Image, Audio, and Video** workflows on one infinite canvas.

### Screenshots

#### Infinite Canvas Workbench (Apple Gray Light Mode + Auto Layout + Node Inspector)

![Canvloom Apple Gray Light Mode Workbench](docs/screenshots/canvas-light-en.png)

#### Multi-Protocol Provider & BYOK Credentials (Dark Mode + Live Endpoint Preview)

![Canvloom Dark Mode Provider Manager](docs/screenshots/providers-dark-en.png)

### Key Features

- **Provider–Protocol–Model–Route Decoupling**: Enable multiple protocol channels per provider (`openai.chat`, `openai.images.generate`, `openai.audio.speech`, `openai.videos`) with a structured URL builder (`root` / `prefix` / `custom`) and live endpoint preview.
- **Four Modalities End-to-End**:
  - **Text**: OpenAI-compatible SSE streaming with opt-in Temperature toggle (compatible with reasoning/new models) and upstream model discovery.
  - **Image**: Handles both `b64_json` and upstream `url` outputs, persisting images locally so links never expire.
  - **Audio**: Speech synthesis (TTS) with voice/format options (`MP3` / `WAV` / `OPUS`) and inline canvas playback.
  - **Video**: Aspect ratio, duration, resolution (`480p`–`4K`), and frame rate (`24`–`60fps`) backed by a persistent async task queue.
- **Persistent Task Scheduler & Safe Retry**: SQLite-backed Go worker implementing `queued → submitting → polling → succeeded / failed / unknown / canceled`, live SSE Task Center (`/api/v1/events`), automatic crash/restart recovery, and duplicate-billing protection for uncertain submission timeouts.
- **Model Registry, Priority AUTO Routing & Usage Audit**: Register logical models with priority and optional per-1M token pricing; transparently separates estimated costs from unknown costs without fabricating bills.
- **Minimalist Canvas UX**: Dark mode & low-glare Apple Gray light mode, bilingual UI (中文 / EN), drag-and-drop local uploads, collapsible Asset Library, node right-click context menu, Undo/Redo (`Ctrl+Z` / `Ctrl+Y`), and cycle-safe **Auto Layout**.
- **Security & Portability**: Local AES-256-GCM credential encryption (master key stored outside SQLite), outbound SSRF guard, localhost-only binding by default, and zero-key `.canvloom.zip` project Export/Import with path-traversal and zip-bomb checks.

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

### License

MIT License — see [LICENSE](LICENSE).
