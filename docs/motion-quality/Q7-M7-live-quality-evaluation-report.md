# Canvloom Motion Agent 2.5 · Q7 M7 正式真实模型质量评测与夜间连续研发总结报告

- **批次 ID**：`q7-m7-live-20261221`
- **完成时间（UTC）**：`2026-12-21T17:37:15Z`
- **研发分支**：`antigravity/motion-q7-multimodal-assets`
- **Draft PR**：[#50](https://github.com/apizeno/Canvloom/pull/50)（保持 `DRAFT`，未合并、未升版本、未创建 Release）
- **产品版本**：`VERSION = 0.5.0`
- **默认策略**：`Static Compatibility`（Q3～Q7、`enableThreeHybrid`、Blender 扩展全部默认关闭）
- **保护基线**：`motion-m8-quality-baseline` = `95592a3403943779755f6af807ec2935e3f146df`（未改动），8 个 M8 默认示例及全部历史冻结证据/评分完整保留
- **真实艺术质量结论**：原始盲评已于 `2026-12-22T09:29:19Z` 由维护者完成（`0/3` 实验组胜率），离线渲染恢复复评（非盲评）已于 `2026-12-23T08:34:55Z` 完成，**Q7 总体艺术质量提升仍为 `NOT_PROVEN`**；同步暴露并处理的 `C2` 视口裁切基础缺陷、`B2` 模型自身布局裁切缺陷（`INVALID_RENDER`）及 `C3` 清单误判（工程修复通过，真实模型自主 GLB 能力保持 `NOT_VERIFIED`）完整证据见 [Q7-M7-render-validity-and-closeout-review-report.md](Q7-M7-render-validity-and-closeout-review-report.md)。

---

## 一、本轮夜间连续研发已完成阶段总览

| 阶段 | 核心交付与验收状态 | 独立逻辑 Commit | 备注 |
|---|---|---|---|
| **M4.5-C1 最终门禁** (`P0-25`, `P1-31`) | 统一正式 Studio 三维验证证据传递 + 严格 Object3D/Scene 注册校验 | `55d84ea95f0e5d0cca30879fdac8c0fd1ae9d7f3` | 5/5 CI 全绿 |
| **M4.5-C2 生产安全与 GLB 链路** (`P0-26`～`P0-28`) | 默认禁用 Blender 扩展与主机管理员门禁、GLB 正式生成/AssetManifest/409 事务引用、8 MiB 全结构/防环/零扩展安全准入 | `747bbf27c88e783335e0b732f5c118a351f22ed8` | 5/5 CI 全绿 |
| **真实 Blender 4.2.23 LTS 便携安装与 6s 144 帧实测** | 官方 SHA-256 校验安装至 `data/extensions/blender/4.2.23/`（不改 PATH），真实 Blender CLI 导出 GLB（`13,508 B`）并完成正式 6s 144 帧 MP4 + Undo 比特级一致 | `f86c5143c1177944d4f4b25b636e90af55253aef` | 5/5 CI 全绿 |
| **M5 渐进式产品交互与扩展管理** | 普通用户一句自然语言零心智负担 + Q7 高级面板折叠 + Blender 按需安装/路径配置/检测 UI 与受信任后端服务 | `59f275278ce3c09580da7d71290b36d545f5d60e` | 5/5 CI 全绿 |
| **M6 专业三维部件编辑与全量 UI E2E** | `Q6DirectorPanel` 真实 `set_three_part`（XYZ/缩放/材质色/显隐）与 GLB 只读徽章 + CI 接入真实前端 Studio UI E2E | `1df53b073e0301fe1ecafb256affb95b88e7ef05` | 5/5 CI 全绿 |
| **M7 零付费前置准备与 Mock 干跑** | 7 样本统一受控矩阵、14 次硬上限、协议漂移熔断、盲评映射封印脚本，前置工程 HEAD CI 全绿 | `246221fd4935d684ae86cdd13566f1dcc9b2591b` | CI Run `50850480935` 5/5 全绿 |
| **M7 正式 7 样本真实评测 + 盲评工作台** | `gemini-4-neon` / `gemini.generate` 真实 14 次文本调用 + 0 次图像调用，6/7 完整 8s 192 帧导出，1/7 触发服务端 AssetManifest 安全门禁 fail-closed | 本次提交 | 等待维护者人工盲评与独立技术顾问复审 |

> **声明**：以上自主工程验证均按维护者夜间连续授权执行，**不等同于**独立技术顾问的最终人工代码审查验收。

---

## 二、M7 正式真实评测执行参数与调用账本

### 2.1 硬预算与协议遵守情况

| 约束项 | 授权上限 / 要求 | 本轮实际结果 | 状态 |
|---|---|---|---|
| 文本模型 | `gemini-4-neon` | `gemini-4-neon`（全部 7 样本） | `PASS` |
| 实际协议 | `gemini.generate`（显式绑定 `chan_17e16c63-2729-4742-bbf6-e0ffc77a6962`） | 7/7 全部 `gemini.generate`（0 协议漂移） | `PASS` |
| 累计文本模型调用 | `<= 14` 次（单样本最多 2 次） | **`14 / 14` 次**（每样本 Planning 1 + Implementing 1） | `PASS` |
| 新增图像模型调用 | **`0` 次** | **`0 / 0` 次**（严格复用冻结样稿、S02 耳机图与真实 Blender GLB） | `PASS` |
| 自动重试 / QualityLoop | 严格禁用 (`disableRetries=true`, `disableQualityLoop=true`) | 0 次重试、0 次 QualityLoop | `PASS` |
| 单任务绝对截止时间 | `360s` | `209.41s` ～ `267.24s`（均在截止时间内） | `PASS` |
| 统一成片规格 | `16:9` · `8s` · `24fps` · `960×540` · `zh` · `standard` | 全部 6 个已渲染样本均为 `960×540`、`24fps`、`192 帧`、`8.0s` | `PASS` |
| 累计 Token 用量 | 诚实记录 | 总计 **`409,391` tokens**（输入 `160,141` / 输出 `247,646` / 计费输出 `249,250`） | 已记录 |
| 真实美元费用 | `target_only`（目标 5.00 USD，未知单价记 `unknown`，禁止记 `0`） | `costUsd = null (unknown)`（`unknownPricingCalls = 14`，等待维护者对照 api-zeno 后台账单核实） | 如实记录 |

### 2.2 复用的零新增费用资产清单

1. **B03 原生视觉样稿（`reference_only`）**：`ast_f5b2b56d-3698-4559-bc2b-fa368884227f`（SHA-256 `e9cf4677e381a367cde114b5dfb2e0c82b625575c361e7aafbfbffc289ac7f82`，派生附件 `1280×720` JPEG `145,235 B`）
2. **S02 耳机生产素材（`production_asset`）**：`ast_1aad76b7-f87a-4d70-bf0a-ca2c2cda6f38`（SHA-256 `b32202b751651a7702679315c20bccad9b4f719276f777e0ebdef6ddf3618cee`，派生附件 `1280×720` JPEG `168,781 B`）
3. **真实 Blender 4.2.23 LTS B01 拆解 GLB**：`ast_104138e7-fc93-4474-bec8-e596f667243b`（源自 `data/motion-quality/q7-m45c2-real-blender-6s-evidence/b01_real_blender.glb`，`13,508 B`，SHA-256 `c581f74581c524e39e3f970fd9120490e27a46bcf02da0b352427dc6fe813fb5`）

---

## 三、7 样本逐项实测结果

> **口径更新声明（2026-12-22 结项前整改）**：本表记录原始 M7 批次 `q7-m7-live-20261221` 的冻结导出事实；经 `P0-29`/`P0-30`/`P0-31` 核查与整改后，**`B2` 已如实改判为 `INVALID_RENDER`（不计入有效质量样本）**，**`C2` 已于 `data/motion-quality/q7-m7-render-recovery/` 零付费恢复为 `RENDERED_OK`**，**`C3` 工程误判已修复但真实模型 GLB 生成能力保持 `NOT_VERIFIED`（继续 `NOT_RENDERED`）**，总体艺术质量提升结论为 **`NOT_PROVEN`**。详案见 [Q7-M7-render-validity-and-closeout-review-report.md](Q7-M7-render-validity-and-closeout-review-report.md)。

| 样本 | 任务 | 实验条件 | HTTP | 文本/图调用 | 协议 | 总 Tokens | 耗时 | 关键能力激活证据 | 渲染与 Seek 状态 | MP4 SHA-256 前 16 位 |
|---|---|---|---:|---|---|---:|---:|---|---|---|
| **A1** | B03 品牌叙事 | `Q7-OFF` | `200` | `2 / 0` | `gemini.generate` | `43,302` | `209.41s` | 纯程序化对照 | `RENDERED_OK` (`192f`, diff `19.3/21.5`, Seek PASS) | `09df3bc7eaf413d7` |
| **A2** | B03 品牌叙事 | `Q7-A` 原生样稿复用 | `200` | `2 / 0` | `gemini.generate` | `66,937` | `265.66s` | **Planning+Implementing 双阶段实传样稿**；`styleframeContractValid=true`；**静态色板命中 `6/6`** | `RENDERED_OK` (`192f`, diff `50.5/56.3`, Seek PASS) | `ab66930f63f49fb7` |
| **B1** | Q7-P01 耳机 | `Q7-OFF` | `200` | `2 / 0` | `gemini.generate` | `54,112` | `238.52s` | 纯程序化对照 | `RENDERED_OK` (`192f`, diff `4.6/9.5`, Seek PASS) | `cb1b5b655961876f` |
| **B2** | Q7-P01 耳机 | `Q7-B` 生产素材复用 | `200` | `2 / 0` | `gemini.generate` | `68,575` | `267.24s` | **Planning+Implementing 双阶段实传素材图**；`choreographyContractValid=true`；`finalChoreographyVerified=true`；`editableImageLayerReady=true` | `RENDERED_OK` (`192f`, diff `6.9/12.9`, Seek PASS) | `f4bc58eaa1911d7e` |
| **C1** | B01 硬件拆解 | `Q7-OFF` | `200` | `2 / 0` | `gemini.generate` | `56,943` | `241.39s` | 纯程序化 2D 对照 | `RENDERED_OK` (`192f`, diff `17.6/18.9`, Seek PASS) | `2f3d397f7ffab834` |
| **C2** | B01 硬件拆解 | `M4.5-C1` 自主 Three.js | `200` | `2 / 0` | `gemini.generate` | `60,114` | `262.40s` | **真实模型自主生成 Three.js 真三维 (`usesThreeJS=true`)**，0 手工替换 | `RENDERED_OK` (`192f`, diff `26.5/45.9`, Seek PASS) | `1cffb82fe40d1b52` |
| **C3** | B01 硬件拆解 | `M4.5-C2` Three.js + Blender GLB | **`502`** | `2 / 0` | `gemini.generate` | `59,408` | `225.75s` | Planning & Implementing 均 `STOP`，但服务端 `AssetManifest` 校验拦截 **`4 violation(s)`** | **`NOT_RENDERED`**（诚实 fail-closed，0 重试、0 手工替代） | N/A |

---

## 四、关键技术发现与 C3 失败分析

1. **M4.5-A（A2）真实生产闭环首次全链路打通**：
   - 相比首轮 S03（Planning 看不见样稿导致 1/5），本轮 A2 在 `gemini.generate` 原生协议下，Planning 与 Implementing **双阶段**均实际接收了经过 SHA-256 校验的 `1280×720` 样稿附件，`VisualStyleContract` 校验通过并注入 Implementing，静态色板重合 `6/6`，且未违规将 `reference_only` 原图嵌入成片。真实艺术质量提升待维护者盲评确认。
2. **M4.5-B（B2）多模态素材编排契约在真实模型上首次闭环通过**：
   - `ast_1aad76b7-f87a-4d70-bf0a-ca2c2cda6f38` 同时作为视觉输入进入 Planning/Implementing，`AssetChoreographyContract` 规划、注入与最终候选核验三项全部 `true`，`editableImageLayerReady=true`。动效质量是否相比首轮 2/5 改善，待维护者盲评确认。
3. **M4.5-C1（C2）真实模型自主生成 Three.js 真三维成功导出**：
   - 在仅传入 `enableThreeHybrid=true`、0 手工代码注入、0 重试的严格条件下，`gemini-4-neon` 自主输出了有效 Three.js 场景并通过正式 `Q7ProductionHarness` 导出 8s 192 帧 MP4（帧间差异 `26.5 / 45.9`，确定性 Seek 通过）。
4. **M4.5-C2（C3）真实失败根因（诚实记录，不掩盖、不重试）**：
   - C3 的 Planning（`10,237` 输出 tokens）与 Implementing（`24,665` 输出 tokens）均成功返回 `STOP`，但后端 `ValidateHTMLAgainstAssetManifest()` 检出 `4 violation(s)` 并严格 `HTTP 502` fail-closed 拦截。
   - **初步原因判断**：在 `enableThreeHybrid=true` + 真实 GLB 资产注入场景下，真实模型生成的 HTML 可能在 `data-cv-asset` / 资产 URL 引用方式上与严格 `AssetManifest` 静态校验规则存在偏差（例如为 4 个独立子部件分别写了未在清单中声明的伪造资产 ID 或错误属性，而非统一绑定到唯一的 GLB `ast_104138e7-fc93-4474-bec8-e596f667243b`）。
   - **安全意义与后续建议**：这恰恰证明了 `P0-27` 服务端权威清单拦截在真实生产请求中可靠生效；后续可在独立复审批准后，专门优化 GLB 场景下 Implementing Prompt 中「单 GLB 资产 ID ↔ 多部件节点名 (`PartNodeNames`)」的示例约束，避免模型误将部件名填作资产 ID。

---

## 五、独立本地人工盲评工作台与证据路径

### 5.1 本地证据目录（已 gitignore，完整保留）

- 本轮全部原始请求/响应/RunReport/HTML/Spec/MP4/关键帧：`data/motion-quality/q7-m7-live-20261221/`
- 盲评匿名视频目录：`data/motion-quality/q7-m7-live-20261221/blind-review/`（含 `M7_A_1.mp4`、`M7_A_2.mp4`、`M7_B_1.mp4`、`M7_B_2.mp4`、`M7_C_1.mp4`、`M7_C_2.mp4`；C 组第 3 路因 C3 失败无产物）
- 封印解盲映射表（仅本地保存，工作台界面绝不展示）：`data/motion-quality/q7-m7-live-20261221/blind-mapping-sealed.json`
- 独立盲评打分自动保存文件：`data/motion-quality/q7-m7-human-blind-scores.json`（与历史 `q7-human-review-scores.json` 完全隔离）

### 5.2 本地人工盲评工作台访问方式

- **当前已启动地址**：`http://127.0.0.1:8765/`（默认激活 **「7. M7 正式盲评（A/B/C 三组）」** 页签）
- **重启命令**（如需重启）：
  ```powershell
  python -u scripts/motion_review_workbench.py --port 8765 --m7-batch-id q7-m7-live-20261221
  ```
- **工作台能力**：A/B 双路与 C 三路同步播放/暂停/进度条 Seek、6 项基础维度 + C 组 3 项三维专项维度（空间透视、拆解清晰度、镜头运动）1～5 交互评分、评语自动持久化至 `q7-m7-human-blind-scores.json`、一键复制评分汇总与独立导出 JSON。

---

## 六、已知限制、风险与未完成事项

1. **艺术质量提升仍为 `NOT_PROVEN`**：原始盲评（`2026-12-22T09:29:19Z`）与离线渲染恢复对照复评（`2026-12-23T08:34:55Z`，非盲评）均已完成，`C2` 视口修复已获人工确认有效（构图 `4/5`、动效 `4/5`、综合 `3/5`），但 Q7 整体艺术质量稳定提升仍未证明（`NOT_PROVEN`）；详见 [Q7-M7-render-validity-and-closeout-review-report.md](Q7-M7-render-validity-and-closeout-review-report.md)。
2. **C3 真实 GLB 自主生成保持 `NOT_VERIFIED`**：真实模型自主使用 GLB 资产时触发 4 项 `AssetManifest` 校验违规导致 HTTP 502（冻结样本继续保留 `NOT_RENDERED`）；虽已完成 `P0-31` 校验器误判工程修复与正负向回归，但未重新付费调用真实模型，因此真实模型自主 GLB 能力保持 `NOT_VERIFIED`。
3. **费用保持 `unknown`**：`api-zeno` 未返回单价，`costUsd` 保持 `null (unknown)`，需维护者对照后台账单核实 `409,391` tokens 实际费用。
4. **产品与治理边界**：Q7-A / Q7-B 在普通 Motion Studio 界面已明确标为内部实验接口（普通用户 UI 资产选择与生图授权闭环为 `NOT_VERIFIED`，规划至 Q8）；Draft PR `#50` 继续保持 `DRAFT`，等待独立技术顾问最终复审与维护者明确授权，未合并、未改 `VERSION`、未清理分支、未进入 Q8。
