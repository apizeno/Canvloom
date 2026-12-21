# Canvloom Motion Agent 2.5 · Q7 M7 真实质量评测零付费前置准备方案

- **所属阶段**：Q7 · M7 真实能力、艺术质量与成本收益评测（**零付费前置准备，尚未发起任何付费模型调用**）
- **研发分支 / Draft PR**：`antigravity/motion-q7-multimodal-assets` / Draft PR #50
- **产品版本 / 默认策略**：`0.5.0` / `Static Compatibility`（Q3～Q7、`enableThreeHybrid` 与 Blender 扩展默认关闭）
- **本轮付费调用次数**：`0`

---

## 一、评测核心研究问题

1. **Q7-A 改进版（M4.5-A 视觉感知型 Planning + 视觉设计契约）**：相比首轮 S03（`1/5 no_gain`），将原生样稿同步送入 Planning 并冻结结构化视觉契约后，能否显著提升成片视觉还原与艺术质量？
2. **Q7-B 改进版（M4.5-B 多模态素材编排契约 + 视觉感知附件映射）**：相比首轮 S02（视觉 `4/5`、动效 `2/5`，总评 `tie`），引入素材编排契约后能否在保持高视觉质感的同时恢复专业动效质量？
3. **Three.js 自主三维能力（M4.5-C1）**：真实主力模型（`gemini-4-neon`）在 `enableThreeHybrid=true` 下，能否自主编写可运行、无越界、具备真实三维运动的 Three.js 混合作品？
4. **Blender 受治理 GLB + 程序化 HUD 协作（M4.5-C2）**：注入真实 Blender 4.2 LTS 导出的受治理 4 零件 GLB 资产后，成片视觉与结构准确度相比纯程序化 2D 及纯 Three.js 程序化 3D 是否有真实质量收益？
5. **普通 2D 与纯图表任务（S04 / F01）**：开启 Q7-B 后是否继续稳定跳过生图、保持零额外图像成本与既有质量？

---

## 二、高信息价值小批量评测矩阵（复用 B01 / B03 / S04 既有任务与冻结证据）

| 样本 ID | 复用基准任务 | 实验组配置 | 对照基线（优先复用冻结证据，不重复付费） | 文本上限 | 图像上限 |
|---|---|---|---|---:|---:|
| **M7-01** | **B03** 品牌视觉叙事 | `Q7-A ON`（M4.5-A 视觉感知 Planning + 契约），**复用首轮冻结 S03 原生样稿** `ast_f5b2b56d-3698-4559-bc2b-fa368884227f` | 首轮冻结 S03（`s03-reuse-verify-02`，人工 `1/5`） | 2 | 0 |
| **M7-02** | **B01** 旗舰耳机产品片 | `Q7-B ON`（M4.5-B 素材编排契约），**复用首轮冻结 S02 生产素材** | 首轮冻结 S01（Q7-OFF，`1/5` 视觉 / `4/5` 动效）与首轮 S02（`4/5` 视觉 / `2/5` 动效） | 2 | 0 |
| **M7-03** | **B01-3D** 光学镜头/芯片/电池拆解 | `enableThreeHybrid=true`（纯 Three.js 自主三维生成） | 离线 M4.5-C1 基准切片 | 2 | 0 |
| **M7-04** | **B01-GLB** 同题拆解 | `enableThreeHybrid=true` + **复用本地 Blender 4.2.23 LTS 导出 GLB**（`authorizedAssetIds`） | M7-03（纯程序化 Three.js）与首轮 S01（纯 2D） | 2 | 0 |
| **M7-05** | **S04 / F01** 季度营收柱状图 | `Q7-B ON`（验证纯图表继续自动跳过生图） | 首轮冻结 S04（`3/5`，`imageCalls=0`） | 2 | 0 |

### 拟申请的真实评测预算硬上限（待维护者审阅批复后方可执行）

- **累计文本模型调用硬上限**：`10` 次（5 样本 × 每样本最多 `2` 次：`Planning 1 + Implementing 1`，严格 `disableRetries=true`、`disableQualityLoop=true`）
- **累计图像模型调用硬上限**：`0` 次（通过复用已冻结的高清样稿、生产素材与本地零付费 Blender GLB，实现 **0 美元生图费用**！）
- **单任务绝对截止时间**：`360` 秒
- **文本模型 / 协议**：`gemini-4-neon` / `gemini.generate`（显式绑定已核验 `providerId` + `channelId`，禁止协议漂移）
- **费用口径**：`target_only`（目标预算 `<= 3.00 USD`，未知供应商单价诚实记录为 `unknown/null`，不修改产品 `maxCostUsd` 安全门禁）

---

## 三、离线 Mock HTTP 预演与盲评工作台就绪度

- **M7 零付费预演脚本**：`scripts/run_q7_m7_eval_prep.py`（仅支持 `--mode mock-dry-run` 离线预演；内置严格门禁拒绝在无显式维护者授权标记下发起任何外部真实模型请求）：
  - 完整演练 5 样本矩阵路由、预算硬上限（`maxTextCalls=2`, `maxImageCalls=0`, `disableRetries=true`）、证据目录独立性、SHA-256 冻结索引生成与匿名盲评映射（`blind-mapping-sealed.json`）生成；
  - 已在本地零付费 Mock HTTP 下通过全流程演练。
- **人工盲评工作台**：继续复用 `scripts/motion_review_workbench.py`，支持多视频同步播放/暂停/进度 Seek、逐维度 1～5 分交互评分、文字评价、本地 JSON 自动持久化、「复制评分汇总」及独立「导出评分 JSON」下载，盲评完成前绝不公开实验组身份，绝不覆写历史冻结评分 JSON。
