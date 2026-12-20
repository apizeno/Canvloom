# Canvloom Motion Agent 2.5 · Q7 人工评审归档、源码瓶颈审计与质量提升实施方案

- **编写日期**：2026-12-20
- **研发分支 / Draft PR**：`antigravity/motion-q7-multimodal-assets` / PR #50（保持 `DRAFT`）
- **代码基线 HEAD**：`c3e80015786435cbdd6bf67f176c1a1446e55d50`（文档归档前 HEAD `44bed3f7cb4d042d90c02a6455a1bf061f3b6d53`，CI Run `50627629717` 五项全绿）
- **授权范围**：本轮仅授权人工盲评结论归档、源码瓶颈审计、Q7 后续方案局部修订、真实三维最小垂直切片可行性研究及人工评分工作台长期规范落盘；**新增付费模型调用 `0` 次、未授权生产代码改动 `0` 处、未授权新依赖 `0` 项**。
- **保护基线**：`VERSION=0.5.0`、`motion-m8-quality-baseline` = `95592a3403943779755f6af807ec2935e3f146df`、`Static Compatibility`（Q3～Q7 实验开关默认关闭）、8 个 M8 示例与全部历史冻结证据零改动。

---

## 一、维护者人工盲评与审片正式归档结论

严格依据本地冻结评分文件 `data/motion-quality/q7-human-review-scores.json`（评分时间 `2026-12-20T13:21:24.446Z`）及冻结解盲映射 `data/motion-quality/q7-live-smoke-20261219/blind-review/unblinding-map.json` 归档，不覆写、不重评。

### 1.1 冻结解盲映射与原始评分表

| 实验任务 | 匿名/样本标识 | 实际对应实验组 | 产物 SHA-256（MP4） | 维护者原始评分 | 人工偏好/结论 | 工程技术结论 | 质量目标结论 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| **B01 产品展示（盲评 A）** | `Clip_Alpha` | **S02（Q7-B 多模态生产素材）** | `825a2ca2ca71d56757f1989ba07e1a6fc428e9e248b6c2fa0eb79ffd5089314a` | 视觉质感 **4/5**；动效与构图 **2/5** | **`tie`（基本打平）** | **PASS** | **Mixed Exploratory Signal**（静态质感显著提升但动效退化，不宣称整体质量收益） |
| **B01 产品展示（盲评 B）** | `Clip_Beta` | **S01（Q7-OFF 纯程序化基线）** | `22fac490fe64d4ec1f87a626252b14b844cfb38351cdeda99fa1ad3491c2a1406` | 视觉质感 **1/5**；动效与构图 **4/5** | **`tie`（基本打平）** | **PASS** | 对照基线 |
| **B03 品牌视觉叙事** | `S03`（`s03-reuse-verify-02`） | **Q7-A 原生样稿参考引导** | `cc088200e0ec0e3737c02a3ee23398293216f16ad297904f9e8d9143488974e6` | 还原度 **1/5**；视觉 **1/5**；动效 **1/5**；整体 **1/5** | **`no_gain`（无明显提升）** | **PASS**（10 项真实多模态闭环全部通过） | **NOT ACHIEVED** |
| **M4 对象级局部编辑** | `S02` 离线隔离副本 | 零调用 `replace_asset` + `set_image_frame` + `Undo` | 编辑前/撤销后比特级一致（`825a2ca2...`） | 替换与撤销视觉一致性 **5/5** | **通过** | **PASS** | **限定范围验收通过** |
| **纯图表跳过生图对照** | `S04`（`q7-live-smoke-20261219`） | Q7-B 开启但自动跳过生图（`imageCalls=0`） | 见 `q7-live-smoke-20261219/render-integrity.json` | 纯图表成片质量 **3/5** | **通过（含出场动效缺陷）** | **PASS** | 跳过生图能力通过；图表入场动效待修复 |

### 1.2 维护者原始文字评价（逐字归档）

- **S01 / S02 盲评**：
  > Clip Alpha明显是使用了图片，所以Clip Alpha更加的精美，但是显示的内容除了这个图片之外并没有任何的内容了，并且显示内部结构的模样也不是很精美，感觉配不上这个图片，可能是当前的这个技术栈的局限吧，Clip Beta使用代码进行这个产品的构造，更加的完善，但是产品做的不是很够精美，我感觉是没有链接建模的东西，我感觉可以使用一些建模的软件，让这个视频中的产品更加的精美。
- **S03（Q7-A）**：
  > 我没看出来图片和视频有什么关联，好像完全没有任何的关系，图片既没有在视频中出现，甚至图片元素都没有在视频里面出现，并且展示的内容我感觉也跟图片没有任何的关系，并且视频5s处，最右边的那个三角形还不在他该位于框里面，还飞出去了，
- **M4 与 S04**：
  > M4换图片确实是没有破坏掉他其他的元素，这个做的挺好的，就是undo撤销恢复后是上什么意思？是要和s02百分百一致嘛？那确实是百分百一致的。
  > S04的这个纯图表视频，动效、展示那些没有什么毛病，就是1~3秒之间的这个立柱出现的很别扭，他不是从横轴之中浮现的，而是直接一整个立柱在视频下面整个移动到横轴上面，这个真的很奇怪。

---

## 二、Q7-A 样稿到制作链路源码审计与修订方案

### 2.1 已确认的源码级根因

经实际核查 `internal/api/motion.go` 与 `internal/motion/agent/orchestrator.go`，当前 Q7-A 真实执行顺序为：

1. `internal/api/motion.go:432-685`：在调用 `Orchestrator.Generate()` **之前**，服务端已完成原生样稿生成或已有样稿复用，构造了 `nativeStyleframeImages`、`nativeStyleframeArtifact` 与 `nativeStyleframeArtDir`，并于 `motion.go:920-922` 一并传入 `Orchestrator`。
2. `internal/motion/agent/orchestrator.go:561-569`（**Planning 阶段**）：Planning 请求**仅附带 `planVisRef.ProtocolImages`**（Q5 参考库图片；在 B03 上为空），**完全未传入 `in.NativeStyleframeImages` 与 `in.NativeStyleframeArtDirection`**。
   - **直接后果**：Planner 在“完全看不见原生样稿”的情况下，独立设计了整份 4 场景、16 对象的 `MotionSpec 2.0`（含独立色板、瑞士网格几何形状、排版结构与对象坐标）。
3. `internal/motion/agent/orchestrator.go:918-931`（**Implementing 阶段**）：`in.NativeStyleframeImages` 直到 Implementing 阶段才被追加到 `implImages`，仅附带一段 3 句通用文字提示（`Use the attached visual styleframe strictly as art-direction reference for palette, lighting, material mood, and composition...`），此时 `MotionSpec 2.0` 已经把场景、对象、构图与配色彻底锁死。
   - **直接后果**：Implementer 忠实执行了与样稿无关的盲规划 `MotionSpec 2.0`（实现了 16/16 对象绑定），但完全忽略了样稿的视觉构图与元素，导致 S03 人工评分 `1/5`（`no_gain`）。

### 2.2 零额外调用的闭环修订方案（不增模型调用、不引入独立 VLM）

1. **复用现有 Planning 调用注入原生样稿（0 新增调用）**：
   - 在 `orchestrator.go` Planning 阶段，当 `len(in.NativeStyleframeImages) > 0 && caps.SupportsVision` 时，直接将 `in.NativeStyleframeImages` 附带至现有 Planning 请求（与 `planVisRef.ProtocolImages` 明确分段标注角色，避免混淆），不新增独立 VLM 理解调用、不增加 Fast/Standard/Pro 默认调用次数。
2. **结构化轻量视觉设计契约（`VisualStyleContract`）**：
   - 在 Planning 输出的 `MotionSpec 2.0` 中增加可选轻量字段 `styleframeContract`（约 150～250 tokens，不靠堆叠长篇文字提示词）：
     - `palette`（主色/辅助色/背景色/强调色 hex，源自样稿观察）；
     - `lightingAndMood`（光照方向、质感关键词）；
     - `primaryVisualMotifs`（样稿中 2～4 个核心视觉母题与几何特征）；
     - `layoutHierarchy`（主体区域、留白与大字标题落位关系）；
     - `sceneMotifMapping`（每个场景 `s01..sN` 如何继承/演化对应视觉母题与运动意图）。
   - 服务端将 Planner 产出的 `styleframeContract` 冻结写入 `FrozenArtDirection`（替代当前静态模板字段），作为 Implementing 的**单一权威视觉契约**，彻底消除“盲规划 Spec vs 样稿图片”二元冲突。
3. **三层真实性证据区分（不混淆技术送达与视觉继承）**：
   - **层级 1（附件送达）**：`AttachmentPreparedToPlanning` / `AttachmentPreparedToImplementing` / `SentToTextModel` / `ProviderResponded`。
   - **层级 2（视觉方案采纳）**：`StyleframeContractAdopted`（核验 `MotionSpec.styleframeContract` 非空、有效 hex 色板与场景映射完整，且与 `FrozenArtDirection` 一致）。
   - **层级 3（成片视觉继承）**：静态核验生成 HTML/CSS 中的色板/核心母题变量是否引用契约（标记为 `static_palette_overlap`，明确不冒充感知质量）；真正视觉继承质量仍由 `humanQualityImproved` 人工审片裁定。
4. **严格边界与兼容降级**：
   - 继续 100% 禁止 `reference_only` 样稿原图以 `<img>` / `data-cv-asset-id` / `data:image/` 嵌入生产成片；
   - 对非视觉文本模型（`!caps.SupportsVision`）、无样稿或预算不足场景，自动跳过样稿附件注入并显式记录 `DegradedWithoutVisual = true` 与原因，保持 Static Compatibility 与现有降级行为不变。

---

## 三、Q7-B 多模态素材与动效融合审计

### 3.1 真实 S02 样本源码审计结论

对冻结的 `data/motion-quality/q7-live-smoke-20261219/S02/motion.html`（`41,463 B`）与 `S01` 对比审计发现：

- **单一整图陷阱**：S02 HTML 中仅存在 **1 个 `<img>` 标签**（`gpt-image-2` 生成的完整耳机产品静物图）与 **4 个 `<svg>` 标签**。整个 8 秒视频围绕这一张固定机位整图做轻微缩放/透明度切换，缺乏多层次前景/中景/背景视差与真实镜头调度。
- **视觉质感断层**：模型试图在高清写实耳机照片上叠加粗线条 2D SVG 矢量来表现“内部声学结构”，导致写实位图（4/5）与简陋程序化矢量（2/5）产生强烈割裂感。
- **反观 S01（Q7-OFF）**：纯代码虽然产品主体不精美（1/5），但因为每个零部件都是独立 SVG 对象，模型可以自由做拆解、旋转、数据标注与节奏推进（动效 4/5）。

### 3.2 Q7-B 融合改造原则（拒绝“单图 PPT 推拉”）

1. **按任务拆分视觉层，而非一味生成单张满画幅成图**：
   - 将多模态素材角色细分为：`hero_cutout`（主体透明/纯黑可融合前景层）、`detail_macro`（特写或材质细节层，可选）、`ambient_backdrop`（低干扰氛围/光影背景层），由程序化层负责**高清字体排版、精密度标尺/HUD 标注、动态遮罩（`clip-path`）与光扫高光**，严禁在写实产品照片上再用简陋 2D SVG 徒手画“伪 3D 内部结构”。
2. **强制对象级运动与空间编排（绑定 MotionSpec 2.0 + M4）**：
   - 在 Planning 资产契约中，为每个 `image_layer` 声明明确的舞台角色（主视觉/细节切入/氛围底图）、可见时间窗、局部遮罩/景深/镜头推进曲线（`cameraRig` + `clipPath` + 错峰视差），并确保全部 `image_layer` 保留合法 `data-cv-obj` 与 `data-cv-asset-id`，兼容 M4 零调用 `replace_asset` 与 `set_image_frame`。
3. **诚实承认 2D 位图的物理边界**：
   - 对于明确要求“多角度环绕、真实光影反射、精密结构爆炸拆解”的工业/硬件产品片（如 B01 耳机），纯 2D 图片无论怎么拆分都存在视角锁死的物理上限——这正是路线图 Q7-07～Q7-10 预留**真实三维最小垂直切片**的核心动机。

---

## 四、Q7-07～Q7-10 真实三维最小垂直切片可行性研究（暂不引入依赖）

基于 `docs/roadmap/Canvloom_Motion_Agent_2.5_Quality_Enhancement_Roadmap.md`（Q7-07～Q7-10）及维护者对 B01 耳机盲评的真实反馈，系统评估最小真实三维垂直切片方案如下：

| 维度 | 评估结论与工程设计建议 |
| --- | --- |
| **1. Three.js vs SVG / HTML / Canvas 适用边界** | **SVG/HTML**：文字排版、数据图表、UI/品牌几何、信息图（不可替代）；**Canvas 2D**：高频粒子、波形、轻量二维特效；**Three.js（真实 3D）**：仅限工业/硬件产品展示、立体包装、多视角摄像机环绕、物理 PBR 材质与分层爆炸结构动画。元数据强制标注 `renderEngine: "threejs-3d"`，严禁用 SVG 2.5D 冒充真实 3D。 |
| **2. GLB / glTF 三维资产加载与治理** | 复用现有 `internal/asset` + `asset_governance` + 权威 `AssetManifest`：新增 `model/gltf-binary`（`.glb` 单文件二进制优先，拒绝含外部未受控纹理/bin 引用的散装 `.gltf`）白名单校验（校验 `glTF` 魔数 `0x46546C67`、版本 2、体积上限如 `<= 15 MiB`、节点/三角形数软限额）；由可信宿主 `sandboxMaterializer.ts` 按 `AssetManifest` 内联为 `data:`/`ArrayBuffer` 注入沙盒，不开放任意网络加载。 |
| **3. Blender 定位** | **仅作为外部可选的离线资产制作/转换工具**（例如创作者或团队用 Blender 制作/导出合规 `.glb` 产品模型导入 Canvloom 素材库），**绝不作为 Canvloom 服务端或 Docker 运行时强制依赖**，不引入任何商业云建模服务。 |
| **4. 零外部模型的程序化三维能力** | 首期最小垂直切片支持**纯程序化 Three.js 几何装配**（如 B01 耳机：由头梁 `TubeGeometry`/`TorusGeometry`、耳罩 `LatheGeometry`/`CylinderGeometry`、驱动单元与声学网罩分层 `THREE.Group` 组成，配合 `MeshStandardMaterial`/`MeshPhysicalMaterial` PBR 材质、三点工作室灯光、Orbit/Dolly 摄像机轨与分层 `explodedView` 爆炸拆解动画），验证不依赖外部商业模型也能实现可控 3D 渲染与对象分层。 |
| **5. 复用 MotionSpec 2.0、对象 ID、GSAP 与全局时间轴** | 每个 3D 语义部件挂载 `userData.cvObjId = "obj-..."`（与 `MotionSpec 2.0` `SceneObject` 一一对应）；**禁止**使用 `requestAnimationFrame` 墙钟驱动动画，全部位置/旋转/爆炸位移/材质与摄像机参数由 **GSAP `Timeline`** 驱动，`window.__CANVLOOM_SEEK__(t)` 调用 `tl.pause(t, false)` 后显式执行 `renderer.render(scene, camera)`，与现有确定性时间轴 100% 统一。 |
| **6. 无头 Chromium / WebGL / 软件渲染 / Docker 可行性** | 当前 `deploy/Dockerfile` 运行时为精简 `alpine:3.21`（仅含 `ffmpeg`），MP4 抽帧在**用户浏览器或 Playwright Chromium** 中完成。桌面浏览器具备硬件 GPU WebGL2；CI / 无头 Chromium 在无 GPU 环境下需通过 `--use-gl=angle --use-angle=swiftshader`（或 `--enable-unsafe-swiftshader`）启用软件 WebGL，需在独立试验中实测 960×540@24fps（192 帧）的软件渲染帧耗时与内存上限（预估单帧 20～80ms，需控制三角形数与关闭昂贵实时阴影贴图）。 |
| **7. 确定性 Seek、固定时间步与 FFmpeg 导出** | 固定伪随机种子（禁止 `Math.random()`）、固定 canvas 物理像素 `960×540`、`preserveDrawingBuffer: true`（或紧接 `renderer.render()` 后 `toDataURL`/`readPixels` 抽帧）、显式 `geometry.dispose()` / `material.dispose()` / `renderer.dispose()` 防 WebGL Context 泄漏；复用现有 `motionExporter.ts` → `/api/v1/motion/export-mp4` FFmpeg 导出管线。 |
| **8. 官方依赖与资产许可证** | `three` 为 **MIT License**（与 Canvloom MIT 完全兼容，需锁定单版本并本地离线打包至 `frontend/public/motion/vendor/`，禁止 CDN 加载）；任何后续引入的外部 `.glb` 模型、HDRI 环境贴图、PBR 纹理与字体均须在 `asset_governance.license` 独立登记再分发许可（如 CC0 / MIT / 自研原创），严禁混入未知版权模型。 |
| **9. StrictCSP、沙盒与 SSRF 兼容性** | Three.js 运行时脚本像 GSAP 一样由可信宿主从本地 `frontend/public/motion/` 内联注入 `srcDoc`，继续保持 `sandbox="allow-scripts"`（绝不加 `allow-same-origin`）与严格 CSP（`default-src 'none'; script-src 'unsafe-inline'; img-src data: blob:;`），外部 `.glb` 仍受现有 SSRF 与权威 `AssetManifest` 门禁约束。 |
| **10. 显式降级路径** | 运行时启动前探测 `WebGL2RenderingContext` / `WebGLRenderingContext` 创建结果；若 WebGL 不可用、上下文丢失（`webglcontextlost`）或授权 `.glb` 缺失，**禁止静默输出黑屏并报成功**，必须向宿主上报结构化错误 `webgl_unavailable` / `asset_missing`，并由上层显式降级回 2D（SVG/HTML + Q7-B 素材）路径。 |

> **实施约束**：本阶段**不安装** Three.js、Blender、PixiJS 或任何新依赖，不建设三维编辑器；待维护者与独立技术顾问批准后，优先以 **B01 耳机零付费程序化最小样本** 验证 WebGL 确定性 seek、SwiftShader 无头导出与 StrictCSP 沙盒兼容性。

---

## 五、S03 越界与 S04 柱状图入场缺陷源码定位与治理方案

### 5.1 S03 约 5 秒最右侧三角形飞出框外（已确认源码根因）

- **定位证据**：冻结文件 `data/motion-quality/q7-s03-reuse-smoke-s03-reuse-verify-02/S03/motion.html`：
  - `L422`：`#s03-slot-3` 边框矩形位于 `x=1315..1585, y=405..675`（宽 270、高 270，中心 `(1450, 540)`）。
  - `L367`：`#accent-triangle` 顶点为 `points="-110,-105 110,-105 -110,105"`（围绕本地 `(0,0)` 定义）。
  - `L550`：`gsap.set("#accent-block-group", { x: 260, y: 800, ..., transformOrigin: "0px 0px" })`。
  - `L749-756`（`t=4.24s～4.82s`）：`tl.to("#accent-block-group", { x: 1450, y: 540, rotation: 180, scale: 0.95 })`。
- **根因**：在 SVG `<g>` 上，GSAP 的 `transformOrigin: "0px 0px"` 以元素自身 **bounding-box 左上角** `(-110, -105)` 为旋转支点而非 SVG 原点 `(0, 0)`；当旋转 `180°` 时，三角形中心整体偏移约 `(+220, +210)`，直接飞出 `#s03-slot-3` 边框并超出安全区。
- **通用治理方案（区分有意进出场 vs 稳态越界）**：
  1. **多时间点稳态边界审计**：在 Runtime Probe 中对每个可见对象（`opacity > 0.1`）采集 `getBoundingClientRect()`，结合 `MotionSpec` 场景时间窗将其分为：
     - **进出场过渡期**（`[scene.start, scene.start + 0.6s]` 与 `[scene.end - 0.5s, scene.end]`）：允许有意滑入/滑出画布边界，不误报；
     - **稳态停留期**（`[scene.start + 0.8s, scene.end - 0.5s]`）：若主要对象（`hero_subject` / `headline` / `diagram_part`）超出画布边界 `> 5%` 或超出声明父容器槽位，记录明确告警 `steady_state_bounds_overflow`。
  2. **SVG 变换锚点静态规则**：在 Critic 静态审计中对 SVG `<g>`/`<polygon>`/`<path>` 同时使用 `rotation`/`scale` 与 `transformOrigin: "0px 0px"`（而非 `svgOrigin` 或 `"50% 50%"`）发出明确 lint 警告。

### 5.2 S04 柱状图 1～3 秒从底部滑入横轴（已确认源码根因）

- **定位证据**：冻结文件 `data/motion-quality/q7-live-smoke-20261219/S04/motion.html`：
  - 柱子矩形底边位于横轴 `y=910`（如 Q1 `y=630, height=280`）；
  - 动画初始化代码写为：`gsap.set(['#bar-shape-q1', ...], { scaleY: 0, transformOrigin: '50% 910px' })`。
- **根因**：SVG `<g>` 上的 `transformOrigin: '50% 910px'` 使用的是**元素自身盒模型相对偏移**，而非 SVG `viewBox` 坐标 `y=910`！导致 Q1 柱子实际缩放支点落在 `y = 630 + 910 = 1540px`（远低于 `1080px` 视口底部），在 `scaleY: 0 → 1` 时整根柱子从画面下方凭空上移到横轴。
- **通用治理方案**：
  1. **可复用图表基准线生长原语**：在现有 Q5 原语体系补充/约束 `barGrowFromBaseline`（统一使用 `transformOrigin: "50% 100%"` 锚定元素底边，或使用显式 `svgOrigin` / `clipPath` 从基准线向上裁切展开）。
  2. **静态 Critic 规则**：检测 SVG 元素上 `transformOrigin` 出现大于 `100px` 的像素绝对值（典型的 `viewBox` 坐标误写成 CSS `transformOrigin` 的模式），直接标记技术审计警告。

---

## 六、已确认缺陷 vs 待验证假设与 M5/M6 路线图局部调整建议

### 6.1 事实与假设边界表

| 类别 | 条目 | 状态 |
| --- | --- | --- |
| **已确认源码缺陷** | 1. Q7-A Planning 未附带 `NativeStyleframeImages`，导致 Spec 与样稿脱节（`orchestrator.go:567` vs `:923`） | **已确认** |
| **已确认源码缺陷** | 2. S04 SVG 柱状图误用 `transformOrigin: '50% 910px'` 导致支点落于画布外（`S04/motion.html`） | **已确认** |
| **已确认源码缺陷** | 3. S03 SVG 三角形误用 `transformOrigin: '0px 0px'` + `rotation: 180` 导致 5s 飞出边框（`S03/motion.html:L550,L752`） | **已确认** |
| **已确认架构局限** | 4. S02 单张整图 + 粗略 2D SVG 叠层导致“质感 4/5 但动效 2/5”的断层（`S02/motion.html`） | **已确认** |
| **待验证假设** | A. 将原生样稿前移注入 Planning 并固化 `VisualStyleContract` 后，S03 人工评分能否稳定超越纯代码基线 | **待后续实测验证** |
| **待验证假设** | B. Q7-B 多层素材拆分（前景/背景/遮罩）能否在不牺牲视觉质感前提下将动效拉回 `>= 4/5` | **待后续实测验证** |
| **待验证假设** | C. Three.js 程序化最小垂直切片在无头 Chromium SwiftShader 下的导出耗时与真实视觉提升幅度 | **待后续试验验证** |

### 6.2 对既有路线图 M5/M6 顺序的局部调整建议（不推翻总路线图）

原路线图中 M4 之后顺次进入 M5/M6（进阶交互面板与编排 UI）及 M7（正式多样本付费质量消融）。基于本轮人工评审结论，建议**局部插入一个零付费优先的 `M4.5 质量闭环与三维验证切片` 门禁**，再决定 M5/M6 与 M7 的资源投入：

1. **阶段 A（零付费工程改造，0 美元模型调用）**：
   - 修复 Q7-A Planning 样稿注入 + `VisualStyleContract` 契约闭环与三层证据区分；
   - 修复 Critic/Runtime 对 SVG `transformOrigin` 像素误用与稳态越界的检测，补充基准线柱状图生长原语；
   - 完善 Q7-B 分层素材编排约束（防止单图推拉退化）；
   - （可选，经单独批准引入 MIT `three` 离线单文件后）实现 B01 零付费程序化 Three.js 最小垂直切片 + SwiftShader 确定性 seek/FFmpeg 导出回归。
2. **阶段 B（受控小批量真实复测，需另行预算授权）**：
   - 仅针对 B01（2D Q7-B 分层 vs 3D 切片 vs 纯代码）与 B03（修复后 Q7-A vs Q7-OFF）执行小批量复测；
   - 预估上限：文本调用 `<= 8` 次、图像调用 `<= 2` 次（或复用既有样稿 `0` 次），严格沿用 `budget.disableRetries=true`、`maxCalls` 硬限与交互式盲评工作台验收。
3. **阶段 C（M5/M6 进阶交互与 M7 正式消融）**：
   - 仅当阶段 B 人工盲评确认至少一条视觉增强路径获得清晰正向收益后，再全面投入 M5/M6 进阶 UI 与 M7 大规模消融，避免在未验证艺术收益的路径上过度建设 UI。

---

## 七、人工评测工作台长期规范落盘记录

已将维护者要求持久化写入仓库长期工程规范：
- `AGENTS.md`（「评测和交接 → 人工盲评与审片工作台规范（长期强制）」）
- `docs/engineering/agent-handoff.md`（「人工盲评与审片工作台长期规范（强制）」）

明确规定后续所有人工盲评/审片必须复用独立可交互本地浏览器工作台，强制支持分组切换、多视频同步播放/seek、样稿/成片/关键帧对照、交互打分、本地 JSON 持久化、复制汇总与独立「导出评分 JSON」下载，并在盲评完成前禁止公开实验组身份，导出 Schema 包含 `schemaVersion`、`batchId`、匿名样本 ID、各维度评分、文字评价、完成状态、ISO-8601 UTC 时间戳及产物标识。
