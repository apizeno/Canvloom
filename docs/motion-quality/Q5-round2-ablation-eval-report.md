# Canvloom Motion Agent 2.5 · Q5 第二轮 Gemini 4 Neon 精品参考与专业原语消融评测报告（待探索性盲评）

- **阶段**：Q5 第二轮小规模探索性消融评测（`B02-01` · `gemini-4-neon` · 冻结 G0 vs G1 vs G2）
- **评测执行二进制基准**：`909457c866e04b41b3edf5ae36fb84ddcbdcaa79`（与第一轮 G0 逐字节相同；评测前仓库最新 `b1760a30b4ea4ccac35893bc327a0467ae18e5f0` 五项 GitHub CI Run `#49752325941` 全部通过）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动）
- **证据索引**：
  - 第一轮冻结 SHA-256 索引：[Q5-round1-model-eval-index.json](Q5-round1-model-eval-index.json)
  - 第二轮 SHA-256 索引：[Q5-round2-ablation-index.json](Q5-round2-ablation-index.json)
- **当前状态**：
  - **两样本真实执行**：**`COMPLETED`**（`2026-12-16T08:26:31Z` ~ `08:44:52Z`，总耗时 `18m21s`，`7 / 12` 次调用，Vite 渲染服务零中断；执行完毕后已立即停止全部付费调用，未启动 G3，未补跑 GPT B01）
  - **探索性匿名三作品比较**：**`PENDING HUMAN REVIEW`**（工作台已就绪；明确注明维护者此前已观看过历史 G0，属于探索性比较而非严格独立盲评）

---

## 1. 重大诚实披露（必须先于质量对比阅读）

按照评测规范“如 G1/G2 存在配置漂移、参考未实际附带、原语未使用或实验污染，必须如实标注”，本轮发现两项必须如实披露的关键事实：

1. **G1（视觉参考组）：`0` 张视觉参考图实际附带（`visualReferenceMode = no_admitted_reference_fallback`）**
   - **根因查明**：启动 Go 服务端时 `CANVLOOM_STATIC_DIR` 指向了提交 `6dc59514` 之前构建的陈旧 `frontend/dist` 目录；该陈旧 `dist` 中的 `ref-b02-diagram-mechanism/manifest.json` 保留着旧版 `contentSha256`（`34d25967cf04...`），而源码规范化 LF 哈希为 `7715b7e67df4...`。
   - **安全门禁表现**：Canvloom 的 Reference Library 2.0 **6 门禁哈希守卫按设计准确拦截了陈旧资产**，拒绝注入未通过哈希核验的参考图，并诚实降级为 `no_admitted_reference_fallback`。
   - **实验口径**：本轮按纪律**不自动重跑** G1。因此，**本轮 G1 未构成有效的视觉参考条件输入实验**（实质上是一次参考未附带的重复对照样本）；该问题同时验证了上线/评测前必须同步重新执行 `pnpm build` 更新 `frontend/dist`，并在预检中为 `--enable-visual-references` 增加 `len(visualReferences) > 0` 强校验。
2. **G2（专业原语组）：4 个 Q5 专业原语契约已精确注入，但模型自主采用率为 `0/4`**
   - `promptFootprints` 证实 `implementing` 阶段已精确注入 `["pathFlow", "calloutLeader", "safeTypeReveal", "cameraFocus"]`（`systemChars` 从 `5,112` 增至 `6,569`，仅增 `+387` resource tokens）。
   - 但在不强制使用的条件下，`gemini-4-neon` 自主选择了自己熟悉的 5 个基础原语（`drawSvgPath`、`maskReveal`、`splitTextReveal`、`wipeTransition`、`staggerCards`），**未在源码中引用或运行时调用任何 1 个 Q5 新增原语**（`primitivesCalledInRuntime` 仅含基础原语，`primitivesDegradedInRuntime = []`）。

---

## 2. 实验配置一致性与三组汇总对比（`B02-01` · `gemini-4-neon`）

三组均固定：`api-zeno`（`prov_0bbca7e1`）、`gemini.generate`（`chan_17e16c63`、`timeoutMs=360000`）、`Standard + QualityLoop=ON`、`Q3=OFF`、`Q4=OFF`、`M8 Approved Knowledge = 0`、`16:9 / 8s / zh / 960×540 / 24fps`，且 `servedRuntimeSha256` 逐字节完全一致（`gsap.min.js`: `3d1bea37...`、`canvloom-runtime.js`: `f52e1c2c...`、`canvloom-primitives.js`: `be356de2...`）。

| 指标 | 冻结 `G0`（第一轮 `03-b02-gemini`） | 第二轮 `G1`（视觉参考组 · 未附带降级） | 第二轮 `G2`（专业原语组 · 契约已注入） |
| --- | --- | --- | --- |
| 开关配置 | `VisualRef=OFF` / `Q5Prim=OFF` | `VisualRef=ON` / `Q5Prim=OFF` | `VisualRef=OFF` / `Q5Prim=ON` |
| 实际视觉参考输入 | `disabled` (`0` 图) | **`no_admitted_reference_fallback` (`0` 图)** | `disabled` (`0` 图) |
| Q5 原语契约注入 | `[]` (`935` res tok) | `[]` (`935` res tok) | **`["pathFlow","calloutLeader","safeTypeReveal","cameraFocus"]`** (`1,322` res tok) |
| 运行时有效执行原语 | 7 基础原语（0 Q5 新原语） | 6 基础原语（0 Q5 新原语） | 5 基础原语（**0/4 Q5 新原语**） |
| Q5 实验组污染 | `false` | `false` | `false`（允许组） |
| 上游模型身份 | `matched` (`gemini-4-neon`) | `matched` (`gemini-4-neon`) | `matched` (`gemini-4-neon`) |
| 总模型调用数 | `5 / 6` | `3 / 6` | `4 / 6` |
| 总 Token（In / Out） | `215,263`（`181,093 / 33,746`） | `25,885`（`10,712 / 12,026`，1 次失败未知） | `80,645`（`64,423 / 12,321`，1 次失败未知） |
| 生成 + QL 耗时 | `163.3s + 190.5s` | `390.4s + 113.4s` | `299.9s + 229.9s` |
| 初稿 / 终稿实时渲染 | `succeeded` / `failed`(*Vite退出，已离线补渲) | **`succeeded`** / **`succeeded`**（同 `rev-000`） | **`succeeded`** / **`succeeded`**（回退 `rev-000`） |
| QualityLoop 结局 | 选 `rev-001`（主要缺陷 `1→0`，额外耗 `180,269` tok，人工评分 `4.0→4.0` 未提升） | **`degraded_critique_error`**（VLM 审片 JSON 截断，保留 `rev-000`） | **`best_effort_draft` + `rolledBack=true`**（修复产物未过 Layer-1 技术门禁 `score=10`，安全回退 `rev-000`） |
| 真实费用 | `unknown`（第一轮整体在 \$10 预算内） | `unknown`（第二轮供应商侧硬上限 ≤ \$10） | `unknown`（第二轮供应商侧硬上限 ≤ \$10） |

- **第二轮合计（G1 + G2）**：**`7 / 12`** 次模型调用、**`106,530`** 已计量 Token（另有 2 次失败调用为未知用量）、总耗时 `18m21s`，费用保持 **`unknown`**（不填零，待 `api-zeno` 控制台核实）。

---

## 3. 分阶段 Token、耗时与 QualityLoop 效率观察

| 组别 | `planning` | `implementing` | `visual-critique` (R1) | `visual-repair` (R1) | `reverify` (R2) | QL 额外开销与收益 |
| --- | --- | --- | --- | --- | --- | --- |
| 冻结 `G0` | `10,004` tok (`35.8s`) | `24,990` tok (`127.5s`) | `54,501` tok (`41.5s`) | `70,564` tok (`108.4s`) | `55,204` tok (`37.0s`) | 额外 `180,269` tok；人工评 `4.0→4.0` 无显著提升 |
| `G1` | `9,956` tok (`105.2s`) | `15,929` tok (`284.9s`) | 失败（`111.6s`，`unexpected end of JSON input`） | 未执行 | 未执行 | 未进入修复，保留 `rev-000`（初稿=终稿） |
| `G2` | `10,152` tok (`143.8s`) | `15,538` tok (`156.1s`) | `54,955` tok (`158.7s`) | 失败（`69.6s`，未过 L1 门禁 `score=10`，安全回退） | 未执行 | 额外消耗 `≥54,955` tok + `229.9s`，修复回退，零质量收益 |

**核心效率观察（本轮未修改 QualityLoop 策略，如实记录）**：
- 第一轮发现的“高分初稿下 QualityLoop 高开销低/零收益”现象在第二轮以另一种形态复现：`G1` 在审片阶段耗时 `111.6s` 后因 JSON 截断失败；`G2` 在审片与修复阶段额外耗时 `229.9s`、消耗 `≥54,955` tokens，最终因修复代码未过 Layer-1 技术门禁被安全回退至 `rev-000`。两组在 QualityLoop 阶段均未产生正向人工收益。

---

## 4. 探索性匿名三作品比较工作台

- **浏览器访问地址**：http://127.0.0.1:8767/index.html
- **工作台文件**：`data/motion-quality/q5-round2-ablation-blind-pack/index.html`
- **密封解盲键（评分前禁止打开）**：`data/motion-quality/q5-round2-ablation-blind-pack/unblind-key-DO-NOT-OPEN-BEFORE-SCORING.json`
- **结构**：
  - **评审 A（三作品初稿对比 · 3 条）**：将冻结 `G0`、`G1`、`G2` 初稿随机排列为 `R2-A-Option-1 / 2 / 3`，含 7 维评分、重叠/遮挡/严格可用性、整体第 1 名/第 3 名排序与原始评语，一键导出 JSON/CSV。
  - **评审 B（终稿对比 · 1 条，已去重）**：`G1` 与 `G2` 终稿均与初稿 SHA-256 完全一致，已按规则去重；仅保留与初稿哈希不同的 `G0` 终稿供对照。
  - **探索性边界**：页面醒目披露维护者此前已观看过 G0，本轮属探索性比较而非严格独立盲评。

---

## 5. 下一步

- 本轮两样本结束后已**立即停止全部付费调用**，未启动 G3，未补跑 GPT B01，未修改任何默认关闭策略，PR #47 继续保持 Draft。
- 等待维护者完成探索性三作品评分并导出评分文件，随后与独立技术顾问共同审阅（重点讨论：`frontend/dist` 同步与 preflight 强校验、是否需在同步 `dist` 后补做一次真正附带 `C02` 参考图的 G1 实验、以及如何提升模型对 Q5 专业原语的自主采用率）。
