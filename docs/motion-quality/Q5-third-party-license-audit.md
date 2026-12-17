# Canvloom Motion Agent 2.5 · Q5 第三方项目与许可证审计报告

- **审计日期**：2026-12-15
- **审计范围**：路线图 Q5.2 列出的六个上游项目 + Canvloom 当前内置第三方运行时（`gsap.min.js`）+ 历史 M4 文本案例许可标签核查
- **本阶段政策**：Q5 仅执行研究与合规审计，**不引入 Remotion 运行时、Three.js、PixiJS 或任何其他新引擎**；不擅自替换现有 GSAP 引擎；不复制未知许可代码、素材或字体。

---

## 1. 资源许可六分类严格边界

Canvloom 仓库及后续参考库严格区分以下六类内容，不得混同：

1. **Canvloom 自有 MIT 源码**：Go 后端、React/TypeScript 前端、可信运行时封装（`canvloom-runtime.js`、`canvloom-primitives.js`）、评测脚本与文档，均采用仓库根目录 [LICENSE](../../LICENSE)（MIT）。
2. **原创候选/正式参考案例源码及媒体**：`frontend/public/motion/references/` 下由 Canvloom 团队原创编写的 HTML/SVG/CSS/Canvas 实现及其离线渲染预览与关键帧，明确归属 MIT，零外部网络请求与零未授权素材。
3. **第三方运行时**：当前内置 `frontend/public/motion/gsap.min.js`（**GSAP 3.15.1**），适用 **Webflow Standard "No Charge" GSAP License**（非 MIT，详见第 2 节及 [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md)）。
4. **第三方代码片段**：Q5 当前未直接复制任何第三方源码片段；若未来按兼容许可（MIT/Apache-2.0）引入，须逐文件固定上游 Commit SHA 与归属声明。
5. **字体与外部素材**：Q5 原创案例优先使用系统安全字体回退栈（`system-ui` / 操作系统自带中文无衬线/衬线字体）与纯程序化矢量几何，不打包未知许可字体或外部图片/视频/3D 模型。
6. **不可再分发的外部参考**：如即梦成片对照、Remotion 专有模板、Three.js `examples/models` 异构许可资产，严禁进入公开仓库或默认参考包，仅允许在文档中保留合法来源链接与文字分析。

---

## 2. 六个上游项目逐项审计表

| 上游项目 | 官方仓库与核实版本（2026-12-15） | 源码许可 | 素材/字体/媒体许可 | 商用与再分发条件 | 与 MIT 兼容性 | Q5 处理策略与约束 |
| --- | --- | --- | --- | --- | --- | --- |
| **HyperFrames** | `https://github.com/heygen-com/hyperframes`（npm `hyperframes` 活跃迭代版） | **Apache-2.0** | 示例媒体、音频与字体需逐文件核实，不可按根 LICENSE 推定再分发 | 允许商用与再分发，须保留 Apache-2.0 许可副本、修改声明及 NOTICE | **兼容（须保留 Apache-2.0 归属，不可改标为 MIT）** | 仅借鉴确定性 HTML 视频架构与 Skills 思路，不直接复制其 CLI 或素材；不引入依赖 |
| **GSAP Skills** + **GSAP Runtime** | `https://github.com/greensock/gsap-skills`（MIT）；仓库内置 `gsap.min.js` **v3.15.1**（`@license Copyright 2026, GreenSock`） | Skills 文档为 **MIT**；GSAP 引擎本体为 **Standard "No Charge" GSAP License**（Webflow） | Skills 仅含 Markdown，无外部媒体 | GSAP 3.15.1 免费商用且无需付费会员，但**禁止用于构建与 Webflow 动画功能直接竞争的无代码可视化动画编辑器** | Skills **兼容 MIT**；**GSAP 运行时为非 OSI 专有免费许可，严禁标为 MIT** | 采纳 GSAP 最佳实践并严格对齐本地 3.15.1 实际 API；在 `THIRD_PARTY_NOTICES.md` 单列声明，并保留“Canvloom 产品形态适用性专项核查”待维护者必要时向权利方确认 |
| **Remotion Skills** | `https://github.com/remotion-dev/skills`（对应 Remotion v4.x 生态） | Remotion 核心采用**专有商业许可**（个人及 ≤3 人公司可免费商用；>3 人公司须购付费 Company License；批量渲染/自动化视频/Prompt-to-Video 需 Automators 商业许可） | 示例素材受 Remotion 及第三方条款限制，不可直接再分发 | 超出免费主体范围或用于自动化/Prompt-to-Video 产品嵌入须商业授权 | **核心运行时与 MIT 开源分发不兼容** | **严禁引入 Remotion 运行时或复制其专有代码/模板**；仅研究通用视频编排与排版方法论并 100% 原创实现 |
| **Motion Canvas** | `https://github.com/motion-canvas/motion-canvas`（**v3.17.2**，核心开发放缓，转向社区维护） | **MIT** | 文档/演示中的字体与插画素材需单独核查，不可批量搬运 | 允许商用、修改与再分发，保留 MIT 声明 | **完全兼容 MIT** | 不引入引擎；仅参考程序化图解与缓动数学概念，原创实现为 Canvloom GSAP 原语 |
| **Three.js examples** | `https://github.com/mrdoob/three.js`（**r187 / 0.187.0**，`examples/`） | `examples/` 源码与 Shader 为 **MIT** | **高风险**：`models/`、`textures/`、`fonts/`、`sounds/` 含 glTF Samples、Mixamo、HDRI Haven、SketchFab 等异构第三方许可，严禁按根 MIT 推定再分发 | 源码可商用再分发；资产须逐子目录查 README/原作者许可 | 源码 **兼容 MIT**；资产 **逐项审查** | **Q5 不引入 Three.js 引擎，不搬运任何 3D 模型/贴图/字体**；审计结论留供 Q7 复用 |
| **PixiJS** | `https://github.com/pixijs/pixijs`（**v8.23.0**） | **MIT** | 官方示例素材需单独核查，不可直接搬运 | 允许商用与再分发，保留 MIT 声明 | **完全兼容 MIT** | **Q5 不引入 PixiJS 引擎**；保留评估结论供 Q7 按需决策 |

---

## 3. 历史 M4 内置文本案例（12 条）许可标签核查

经核查 `internal/motion/resources/cases.go`：
- 既有 12 条文本蓝图案例系 M4 阶段在 Canvloom 仓库内直接编写的文字描述，未附带任何外部代码或外部媒体资产，历史元数据字段标记为 `License: "Apache-2.0"`。
- 依据 Q5 合规纪律（“不伪造或擅自变更无法确认的许可”），本阶段**保留其原始 `License: "Apache-2.0"` 字段不变**，并在 `Provenance.LicenseNote` 中如实注明“保留 M4 原始元数据标签，无外部上游资产，待维护者决定是否统一声明”，同时将其 `ResourceKind` 严格标注为 `text_blueprint`、`TechnicalVerification.Status = "not_applicable"`，防止被误认为已验证视觉案例。

---

## 4. 待维护者持续关注事项

1. **GSAP Standard "No Charge" License 产品适用性核查**：在 `THIRD_PARTY_NOTICES.md` 中新增归属声明不能自动消除产品使用范围条款限制。Canvloom 当前定位为面向开发者的本地优先 AI 代码/多模态无限画布工作台（非 Webflow 竞品类无代码可视化网页动画构建器），但若未来产品演进增加可视化关键帧拖拽编辑器，建议维护者在正式大版本发布前向 GreenSock / Webflow 法务团队确认许可适用边界。
2. **新参考包准入红线**：任何存在未解决再分发许可问题的候选参考资源，一律留在本地候选区，不得提交至公开 PR。
