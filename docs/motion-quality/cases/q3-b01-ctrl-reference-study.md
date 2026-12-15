# Q3 高质量正面研究案例归档 · B01-01 对照组（4.286 / 5.0）

> **定位**：零付费静态研究案例归档（暂不替换默认展示示例，不提前实施 Q5 案例库）。  
> **评测 Commit**：`3d13e20138bf10565fe1fe610280cdc8a78664b4`  
> **本地完整产物目录**：`data/motion-quality/q3-ablation-20261215-ctrl/B01-01/`（含 `source.html`、`draft/video.mp4`、`motion-spec.json`、`quality-loop.json`、`critique-frames/`，SHA-256 已冻结至 [Q3-live-baseline-index.json](../Q3-live-baseline-index.json)）

---

## 1. 案例元信息与配置

| 项目 | 值 |
| --- | --- |
| 样本 ID / 组别 | `B01-01` / 对照组（Static Compatibility Mode：`taskRoutingEnabled = false`，含 F01 正确运行时契约） |
| 原始用户需求 | 原始 B01 Benchmark 中文提示词（3D 分层爆炸动画讲清智能硬件内部光学镜头、核心芯片与电池架构原理，16:9，8s，无外部素材） |
| 模型与协议 | `gpt-6.2-sol` / `openai.responses`（`mode = standard`，`timeoutMs = 360000`） |
| 实际注入资源（Planning） | Skills：`art-direction`（v1.1.0）、`motion-director`（v1.1.0）；Knowledge：`kb-camera-and-space`（v1.1.0）、`kb-visual-storytelling`（v1.1.0）、`kb-technical-implementation`（v1.2.0）；Cases：`case-industrial-exploded-hardware`（v1.0.0）、`case-card-product-showcase`（v1.0.0）；估算 `1,978` tokens |
| 实际注入资源（Implementing） | Skills：`motion-design`（v1.1.0）、`motion-engineering`（v1.2.0）；Primitives：`explodeLayers`、`splitTextReveal`、`staggerCards`、`heroParallax`、`drawSvgPath`、`countUp`；估算 **`924` tokens** |
| Runtime 版本与哈希 | `gsap.min.js`（`ca7d6163...`）、`canvloom-runtime.js`（`0b2ba970...`）、`canvloom-primitives.js`（`f85714c6...`） |
| 最终交付版本 | `rev-000`（初稿即最终版；`rev-001` 因 Layer 1 技术门禁 `score=40` 被安全回退） |
| HTML 体积与结构 | `22,746` 字符，单一协调 `<svg>`（1 个主 SVG 舞台），绑定 `window.CanvloomMotion.registerTimeline(tl, 8)` |

---

## 2. 匿名盲评结果（完整保留原始记录）

- **盲评编号**：`A1-R`（评审 A 初稿对照；评审 B `B1` 与 `A1` 完全同源去重）
- **七维评分**：视觉美感 `4`、创意独特性 `4`、动效表现 `4`、视觉细节 `4`、节奏与连续性 `4`、需求契合度 `5`、技术呈现 `5` → **综合均分 `4.286 / 5.0`**
- **专项检查**：文字重叠 **`无`**、元素遮挡 **`无`**、构图与信息层级 `4`、专业表达正确性 `4`
- **配对偏好**：胜出（优于同任务 Q3 实验组 `1.000/5`）
- **原始严格可用性评分**：**`Y`**；维护者原始评语：**“这个相比之前生成的所有都要牛逼，做出来的也足够细致，不过还没到可商用水准”**（保留原始 `Y` 评分与评语原文，同时明确区分“基础可用”与“商业级发布水准”）

---

## 3. 零付费静态质量分析：为何显著优于此前作品？

1. **清晰的物理叙事主线（MotionSpec 聚焦）**：标题「一束光进来：智能硬件内部拆解」，4 个严密衔接的时间段（`0–1.1s` 入射光与接缝定轴 → `1.1–3.1s` 四层沿同一等轴测轴错时展开 + 镜组汇聚 → `3.1–6.15s` 芯片图像信号路径与电池铜色供电支路分时点亮 → `6.15–8.0s` 原轴回装 + 最后 1s 静止落版），避免了把全部元素堆在首帧。
2. **克制的构图分区与色彩编码**：摒弃暗黑霓虹套路，采用暖白画布 `#F4F2EB` + 深蓝灰 `#182A34` + 青色（光路/信号 `#006B65`）+ 铜色（供电 `#A34A21`）；等轴测机身居中偏左，右侧预留 3 条按结构高度对齐的独立标注轨道，全片 7% 安全区，因此实现 **零文字重叠、零元素遮挡**。
3. **单一协调 SVG 坐标系**：整部 22.7KB HTML 将外壳、镜组、主板/传感器/芯片与电池构建在同一个 `<svg>` 坐标系内，以顶面、侧壁、镜片轮廓和接触阴影建立可信空间厚度，避免多 DOM 混排导致的错位穿帮。
4. **轻量上下文释放了 Implementer 的空间绘制注意力**：Implementing 阶段仅注入 `924` tokens（相比 Q3 实验组的 `1,972` tokens 精简超一半），加上 F01 修正后的干净运行时契约，模型能集中输出预算完成精细几何与精准时间轴（因果贡献待 Q4 进一步验证）。

---

## 4. 尚未达到商业级水准的不足（为 Q4/Q5 提供明确目标）

1. **材质与光学细节上限**：纯 2D SVG 填充/描边在玻璃折射、金属拉丝、电路板微纹理与真实光影层次上仍显平面。
2. **微观路径可读性**：首轮 VLM 审片指出开场细光束与局部供电支路在快速节拍下辨识度仍有提升空间。
3. **单次整 HTML 修复脆弱性**：本例 `rev-001` 整页修改直接触发 Layer 1 技术门禁失败（`score=40`），印证了后续 **Q4 Styleframe 前置定稿** 与 **Q6 分场景局部修复** 的必要性。
