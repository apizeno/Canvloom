# Canvloom Motion Agent 2.5 · Q6 完整工程验收报告（M1～M6 + 最终审查修正）

- **阶段**：Q6（`MotionSpec 2.0 · 智能叙事导演与对象级制作控制`）完整工程实施（M1～M6）及最终工程审查修正
- **分支 / Draft PR**：`antigravity/motion-q6-narrative-object-control` · [Draft PR #49](https://github.com/apizeno/Canvloom/pull/49)
- **基线 `main` SHA**：`ec7869aa35b0c84805c341523bb06578a33ba2bd`
- **产品版本**：`0.5.0`（`VERSION` 单一来源未变更）
- **保护基线**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动）；Q0～Q5 冻结质量证据、历史人工评分与 8 个 M8 默认示例零改动
- **默认策略**：`Static Compatibility`（Q3/Q4/Q5/Q6 实验开关全部默认关闭）
- **付费调用**：**零付费模型 API 调用**（第一轮 4 样本叙事导演对照评测待维护者审批预算后另行执行）

---

## 1. 最终工程审查三项核心修正（P0 / P1 / QL2 生产链路）

### 1.1 P0：修复 Local Patch 实验开关绕过
- **修正位置**：`internal/motion/agent/q6_flags.go`、`internal/api/motion_patch.go`、`internal/api/motion_quality_loop.go`
- **实际行为**：
  - `PatchMotionRun` 严格读取当前 `QualityRun` 固定的 `Q6RequestedFlags` 与已验证对象绑定数，重新计算有效配置 `ResolveQ6Flags(...)`；
  - 默认关闭、请求显式禁用、或缺少 Q6 配置的旧版运行直接调用 `POST /api/v1/motion/runs/:runId/patch` 一律返回 `403 Forbidden`，**无法通过客户端伪造 `source: "user_direct"` 绕过**；
  - 全局环境变量 `CANVLOOM_MOTION_DISABLE_LOCAL_PATCH=1` 具有最高优先级，即使历史运行曾开启 `LocalPatch`，仍返回 `403` 拦截新 Patch；
  - `RollbackMotionRun` 刻意不受 `CANVLOOM_MOTION_DISABLE_LOCAL_PATCH` 阻断，保障用户在全局禁用后仍可安全恢复已有合法版本。
- **HTTP API 实测证据**：`TestQ6PatchSwitchBypassTripleLockAndVerifyLoop`（默认关闭 `403`、全局禁用 `403` + `/rollback` 仍返回 `200`）。

### 1.2 P1：强制三重版本乐观锁
- **修正位置**：`internal/api/motion.go`、`internal/api/motion_design.go`、`internal/api/motion_patch.go`、`frontend/src/api/client.ts`、`frontend/src/features/motion/MotionStudio.tsx`
- **实际行为**：
  - `GenerateMotion` 与 `ImplementMotionRun` 均在 `rev-000` 上写入权威 `Spec` 与 `SpecSHA256`，并在响应中返回 `specSha256`；
  - `PatchMotionRun` 强制要求请求同时携带 `baseRevisionId`、`baseHtmlSha256`、`baseSpecSha256`；任意缺失返回 `400 Bad Request`（**绝不将缺失 Spec 哈希视为自动通过**）；
  - 任意版本或哈希与当前权威活跃版本不匹配返回 `409 Conflict`，并在冲突响应中返回当前权威 `activeRevisionId`、`activeHtmlSha256`、`activeSpecSha256`。

### 1.3 P0：生产级局部修改运行时验证闭环（真实前端探针 + 状态机封堵）
- **修正位置**：`internal/motion/agent/quality_run.go`、`internal/api/motion_patch.go`、`internal/api/router.go`、`frontend/src/features/motion/MotionPlayer.tsx`、`frontend/src/features/motion/Q6DirectorPanel.tsx`、`frontend/src/features/motion/MotionStudio.tsx`
- **真实前端运行时探针（零硬编码）**：
  - `MotionPlayer.tsx` 通过 `onRegisterProbeApi` 暴露真实沙盒探针接口 `probeAt(timeSec, runSessionId)`，调用 `inspectBoundObjectsInIframe` 采集实时对象几何/文本/可见性，并采集真实 `canvloom-error` / `canvloom-runtime-error` 与可见对象空白帧检测；
  - `MotionStudio.tsx` 在应用局部修改前自动采集真实 `beforeProbe`，点击「运行沙盒验证并确认」时采集同一采样时刻的真实 `afterProbe`、真实 `jsErrors` 与真实 `blankFrameCount`，连同 `runSessionId`、`revisionId`、`htmlSha256`、`specSha256` 提交至 `POST /api/v1/motion/runs/:runId/patch/verify`；
  - 缺失探针证据、超时或验证失败时严禁晋升，并在验证失败或用户点击「放弃并回退」时同步恢复父版本 HTML、Spec、双哈希、`objectBindingReport` 与表单状态。
- **状态机绕过封堵**：
  - `VerifyMotionPatchRun` 仅允许当前活跃且处于 `pending_runtime_verification` 状态的候选进入状态转换；旧候选、已验证、已拒绝、失败或过期候选一律返回 `409 Conflict`；
  - `RollbackMotionRun` 的 `select_revision` 严格校验 `isSelectableForRollback`，彻底封堵通过 `select_revision` 选中 `pending_runtime_verification`、`verification_failed_rolled_back`、`user_rejected_rolled_back` 或未视觉通过的 `quality_loop_*` 候选（返回 `409 Conflict`），同时保留合法安全回退；
  - `CandidateSelector.IsEligible` 与 `RefreshSelectionLocked` 拒绝将失败/拒绝或未经真实渲染验证的 `quality_loop_local` 候选晋升。
- **QL2 技术验证与视觉质量验证分离**：
  - `RepairMotionRun` 自动局部修复候选完整记录 `TargetObjectIDs`，并在重采样时保留原 `GenProtocolType`、Styleframe 锚点与公共采样锚点；
  - 对 `quality_loop_local` 候选，`/patch/verify` 通过仅标记 `technicalRuntimeVerified=true`、`visualQualityVerified=false`、`verificationState="runtime_verified_pending_visual"`，**保持原 `SelectedRevisionID` 不晋升**，直至真实视觉复审（`CritiqueMotionRun`）确认质量改善后方晋升为 `promoted_auto_repair`。
- **状态机反例与全周期测试证据**：`TestQ6StateMachineBypassAndQL2VerifyRecritiqueLifecycle`（覆盖 `select_revision` 绕过拦截、缺失 `afterProbe` 自动回退、重复/过期验证 `409`、QL2 本地修复 → 技术验证不提前晋升 → 视觉复审确认后晋升）。

---

## 2. 能力成熟度五层分类清单

| 分类层级 | 能力与模块 | 实际验证方式与证据 |
| --- | --- | --- |
| **1. 已完成能力** | MotionSpec 2.0 Schema 与 v1 兼容、四态开关与依赖降级、七类声明式 Patch 引擎与严格白名单消毒器、Gemini `responseMimeType` 适配、六维正交状态、Benchmark 四开关与固定初稿复用（`--reuse-draft-dir`） | Go 源码与单元测试全量通过 |
| **2. 已通过固定场景测试的能力** | 跨对象文本槽边界拦截、重复/未注册/Canvas 对象能力分级、七类 Patch 边界与恶意 HTML/SVG/CSS 注入拒绝、`CV_TIMINGS` 消费校验、重叠四分类（含合法艺术重叠与故意构造排版异常对照） | `v2_test.go`、`q6_flags_test.go`、`q6_m1_m3_test.go`、`binding_probe_test.go`、`patch_test.go`、`ql2_policy_test.go`、`generate_test.go` |
| **3. 已通过完整生产链路测试的能力** | `GenerateMotion` + `DesignRun` 双路径叙事导演注入；P0 开关拦截 + P1 三重锁 + P0 `/patch/verify` 验证闭环；**QL2 A～G 七个真实 Mock HTTP + Go API 场景**（OpenAI + Gemini 协议）；**真实 Go 二进制 + Chromium 沙盒 + `/patch/verify` + FFmpeg MP4 导出 + Rollback 端到端**；8 个 M8 示例回归与高亮相邻帧零泄漏 | `motion_q6_test.go`（A～G 全绿）、`scripts/test_q6_m1_m3_probe.py`、`scripts/test_q6_m4_m6_e2e.py`、GitHub Actions 5 项 CI |
| **4. 仍存在限制的能力** | ① **自然语言局部子树重生成**（`user_nl_local` → LLM）**尚未接入模型调用链**，前端仅开放 0 调用确定性属性修改与“改用整页对话微调（需确认）”；② `QualityRun` 完整多版本修订链保存在服务端内存（TTL 30 分钟），最新作品通过 `localStorage` 快照及“发送到画布”持久化至 SQLite；③ 有限时间点探针无法证明全部帧零回归；④ Windows 本地无 gcc/Docker，race 与容器冒烟由 Linux CI 覆盖 | 已在前端 UI 与本文档中如实标注 |
| **5. 尚待真实质量评测的假设** | Narrative Director 在真实模型下的内容/叙事质量提升；MotionSpec 2.0 对象标注对自由视觉美感是否无损；QL2 Gemini 512px / 5～8 帧配置与去重是否真实降本且保质；局部修复在真实复杂作品上的成功率 | 待第一轮 4 样本及后续消融评测实测验证（本轮零付费调用） |

---

## 3. QL2 生产链路七场景 Mock HTTP 实测证据（`TestQ6QualityLoopV2ProductionScenariosAG`）

| 场景 | 协议与模型 | 上游 HTTP 调用与帧/状态实测 | 结论 |
| --- | --- | --- | --- |
| **A. 高质量初稿停止修复** | Mock OpenAI (`gpt-4o`) | 总计 `3` 次调用（1 Plan + 1 Impl + 1 Critique，**0 次修复调用**）；帧去重 `4→2`；`ql2Decision.action="stop_accept"`、`shouldRepair=false` | **`PASS`** |
| **B. 局部缺陷 Patch 修复并验证** | Mock OpenAI (`gpt-4o`) | Layer 1.5 探针标记 `t=2.0s` 疑似重叠 → 去重保护该帧（保留 `3` 帧）；`ql2Decision.action="local_patch_first"`；`/repair` 调用 `motionpatch.ApplyPatch` 消耗 **`0` 次 LLM 调用**；生成 `rev-001`（`pending_runtime_verification`，`selectedRevisionId` 保持 `rev-000`）；对 `quality_loop_local` 调用 `accept_unverified` 返回 `403` | **`PASS`** |
| **C. 局部修复失败保留原候选** | Mock OpenAI (`gpt-4o`) | 无法映射的语义缺陷 + `fallbackToFullRepair=false` → `repairMode="local_patch_failed"`、`rolledBack=true`、`selectedRevisionId="rev-000"` 完整保留 | **`PASS`** |
| **D. 无对象绑定合理降级** | Mock OpenAI (`gpt-4o`) | v1.0 无对象绑定 + `QL2=ON` → `ql2Decision.action="full_repair_fallback"`，不伪称对象级修复可用 | **`PASS`** |
| **E. Gemini 结构化输出不兼容重试** | Mock Gemini (`gemini.generate`, `gemini-4-neon`) | 自适应采样 `MaxLongEdgePx=512`；首次带 `responseMimeType` 遇 HTTP 400 `unsupported responseMimeType` → 在共享预算内执行 **1 次 `prompt_only` 重试**；实际 HTTP 调用 `+2` 次，共享 `BudgetTracker.TotalCalls=4`（2 生成 + 2 审片），最终通过 | **`PASS`** |
| **F. 预算耗尽零额外请求** | Mock Gemini (`gemini.generate`, `maxCalls=2`) | 生成消耗 2/2 调用后，`/critique` 产生 **`0` 次额外上游 HTTP 请求**（Mock 计数器增量为 `0`） | **`PASS`** |
| **G. `MAX_TOKENS` 截断拒判** | Mock Gemini (`gemini.generate`) | 上游返回 `finishReason="MAX_TOKENS"` → `evaluationStatus="failed"`、`passed=false`、`truncated=true`、`failureCategory="truncated"`，绝不误判为有效审片 | **`PASS`** |

---

## 4. 离线工程验收与真实 Chromium / MP4 实测证据

| 验证项目 | 命令与产物 | 实测结果 |
| --- | --- | --- |
| Go 静态检查与全量单测 | `go vet ./...` & `go test ./...` & `go build ./cmd/server` | **`PASS`**（Linux CI 执行 `go test -race ./...`） |
| 前端类型检查与生产构建 | `cd frontend && pnpm typecheck && pnpm build` | **`PASS`**（`dist/assets/index-B2Zwt0gD.js`） |
| 真实 Chromium M3 探针 & 8 个 M8 示例 | `python scripts/test_q6_m1_m3_probe.py`（`data/motion-quality/q6-m1-m3-probe-evidence/`） | **`PASS`**（`strictSandbox=allow-scripts`，SVG 位移 `320→470px`，高亮泄漏像素 `0`，8/8 M8 示例 `hasBridge=true`，`pageErrors=0`） |
| 真实 Chromium + Go API + **真实 UI 点击** + `/patch/verify` + FFmpeg MP4 端到端 | `python scripts/test_q6_m4_m6_e2e.py`（已纳入 GitHub Actions `browser-e2e` 作业） | **`PASS`**：真实 UI 点击开启 Q6 开关 → 生成 → 点击选中 `obj-title` → 修改文案为 `UI点击修改并验证` → 点击应用 → 出现未验证提示条 → 点击「运行沙盒验证并确认」（实测拦截请求包含真实 `beforeProbe`/`afterProbe` 各 2 对象与 `runSessionId`）→ 出现已验证徽章 → 再次编辑后点击「放弃并回退」恢复 `UI点击修改并验证` → 点击「撤销」恢复 `先滤波，再放大`；同步验证时间轴 `0.1s→0.55s`、非目标 SVG `360→360px` 不变、真实 H.264 MP4（`9,781 bytes`）导出 |
| 评测工具 `--reuse-draft-dir` & 第一轮 4 样本 Mock HTTP 预检 | `scripts/motion_q0_benchmark.py`、`TestQ6Round1NarrativeDirectorPreflightMockHTTP` | **`PASS`**：`--reuse-draft-dir` 透传全部 Q6 开关至 `/api/v1/motion/runs/audit` 并执行完整 `run_quality_loop_for_sample`（不复用历史开关值）；Mock 预检确认 B02/F01 仅 `NarrativeDirector` 开关变化、F01 无文字/非线性自由创作约束未被科普模板覆盖 |
| GitHub Actions 5 项 CI（含 Q6 两条 Chromium 回归脚本） | `.github/workflows/ci.yml` · Draft PR #49 Checks | 见 PR #49 最新提交 CI 链接 |

---

## 5. 第一轮最小规模真实质量评测方案与预算申请（4 样本 · 待维护者授权）

严格隔离 **Narrative Director** 对初稿的内容与叙事影响，第一轮仅执行 **4 条样本**：

### 5.1 实验矩阵与控制变量
- **模型与协议**：统一使用 `gemini-4-neon`、同一已配置的真实供应商与 `gemini.generate` 协议（评测前核验 `modelRouting.resolvedProviderModelId == "gemini-4-neon"`）。
- **代码与运行时**：同一固定 HEAD SHA 与同一 `canvloom-runtime.js` SHA。
- **模式与开关控制**：`Standard` 模式；**Q3 关闭、Q4 关闭、Q5 关闭、MotionSpecV2 关闭、LocalPatch 关闭、QualityLoopV2 关闭、QualityLoop 关闭（`--disable-quality-loop`）**，纯粹隔离 Narrative Director 对初稿的影响。
- **4 条样本**：
  1. `B02`（科普解释）× `Narrative Director OFF`
  2. `B02`（科普解释）× `Narrative Director ON`
  3. `F01`（无文字、非线性抽象自由创作，通过 `--custom-task-file` 注入，不修改冻结 `motion_q0.json`）× `Narrative Director OFF`
  4. `F01`（同上）× `Narrative Director ON`

### 5.2 评分与记录口径
- 保留历史七维人工评分（绝不追溯修改历史评分）；
- 新增独立六项内容诊断（核心主题明确性、普通观众可理解性、内容实际信息价值、叙事递进合理性、视觉与内容语义一致性、事实准确性及无依据断言风险）；
- 对自由艺术任务 `F01`，不适用项目（如科普信息价值、线性递进）明确标记 `N/A`，不强行套用科普模板评分；
- 每条样本完整记录实际模型调用次数、输入/输出 Token、耗时、费用或 `unknown`（绝不将 Token 直接等同于费用）。

### 5.3 预算上限与停止条件
- **预计总调用次数**：4 样本 × 2 calls/样本（1 Planning + 1 Implementing，QL 关闭）= **8 次模型调用**（硬上限 **≤ 12 次调用**，预留单次重试缓冲）。
- **供应商侧费用硬上限**：**≤ \$2.50 USD**（本地账单字段未配置时保持 `unknown`，以供应商控制台为准）。
- **硬停止条件**：
  1. 连续 2 次系统性上游错误（`--max-consecutive-upstream-failures 2`）立即中止批次；
  2. 实际调用次数触及 12 次或供应商侧余额消耗超过 \$2.50 USD 立即中止；
  3. `modelRouting` 核验发现实际路由模型非 `gemini-4-neon` 立即中止。

### 5.4 精确执行命令（授权后由维护者/执行者填入实际 `--provider` 与 `--channel` ID 运行）

```bash
# 0. 创建自由创作任务文件（不修改冻结的 data/benchmarks/motion_q0.json）
cat <<'EOF' > /tmp/q6_freeform_f01.json
{
  "tasks": [
    {
      "id": "F01",
      "name": "Textless Non-Linear Ink & Light Fluid Study",
      "prompt": "创作一段8秒纯视觉无文字抽象动效：深蓝夜幕下，金色流体丝带与半透明几何折射光斑以非线性呼吸节奏交织扩散、聚合与消散。严禁出现任何文字、标语、标题或数字。",
      "aspectRatio": "16:9",
      "durationSec": 8,
      "language": "zh",
      "mode": "standard"
    }
  ]
}
EOF

# 1. 对照组（Narrative Director OFF：B02 + F01，共 2 条样本）
python scripts/motion_q0_benchmark.py \
  --track live \
  --origin http://127.0.0.1:5173 \
  --api-base http://127.0.0.1:18080 \
  --provider <PROVIDER_ID> \
  --channel <CHANNEL_ID> \
  --model gemini-4-neon \
  --mode standard \
  --custom-task-file /tmp/q6_freeform_f01.json \
  --tasks B02,F01 \
  --runs-per-task 1 \
  --disable-quality-loop \
  --disable-task-routing \
  --disable-creative-design \
  --disable-visual-references \
  --disable-q5-primitives \
  --disable-narrative-director \
  --disable-motion-spec-v2 \
  --disable-local-patch-edit \
  --disable-quality-loop-v2 \
  --approved-budget-usd 1.25 \
  --max-consecutive-upstream-failures 2 \
  --out data/motion-quality/q6-live-round1-narrative-off

# 2. 实验组（仅 Narrative Director ON：B02 + F01，共 2 条样本）
python scripts/motion_q0_benchmark.py \
  --track live \
  --origin http://127.0.0.1:5173 \
  --api-base http://127.0.0.1:18080 \
  --provider <PROVIDER_ID> \
  --channel <CHANNEL_ID> \
  --model gemini-4-neon \
  --mode standard \
  --custom-task-file /tmp/q6_freeform_f01.json \
  --tasks B02,F01 \
  --runs-per-task 1 \
  --disable-quality-loop \
  --disable-task-routing \
  --disable-creative-design \
  --disable-visual-references \
  --disable-q5-primitives \
  --enable-narrative-director \
  --disable-motion-spec-v2 \
  --disable-local-patch-edit \
  --disable-quality-loop-v2 \
  --approved-budget-usd 1.25 \
  --max-consecutive-upstream-failures 2 \
  --out data/motion-quality/q6-live-round1-narrative-on
```

---

## 6. 已知限制与未完成事项（QL2 两项复审遗留已修复）

1. **前次复审确认的两项 QL2 遗留问题（本轮已最小范围修复并补齐反例测试）**：
   - `internal/motion/agent/quality_run.go`：`RefreshSelectionLocked` 已收紧为 `cand.Source == "quality_loop_local" && !cand.RuntimeVerified`，普通浏览器渲染成功（`RenderStatus == "succeeded"`）不再能绕过对象级 `/patch/verify` 探针验证（反例测试：`TestQ6QL2NegativeCasesAndReuseAuditConfigInheritance/NormalRenderWithoutProbeVerifyCannotPromoteQL2Local`）。
   - `frontend/src/features/motion/qualityLoop.ts` 与 `scripts/motion_q0_benchmark.py`：Motion Studio 自动 QualityLoop 与 Benchmark 自动 QualityLoop 均已接入局部候选的隔离沙盒前后探针采集与 `POST /api/v1/motion/runs/:runId/patch/verify` 调用；探针失败或未通过技术验证时中止晋升并尊重服务端回退。
2. **自然语言局部子树重生成尚未接入模型调用链**：后端 `replace_object_subtree` 仅接受经严格白名单消毒的静态替换片段；自然语言 → LLM 局部子树生成暂未接入，前端已如实标注并提供“改用整页对话微调”入口。
3. **版本历史持久化边界**：`QualityRun` 完整多版本修订链保存在服务端内存（TTL 30 分钟）；最新作品通过本地快照及“发送到画布”持久化至 SQLite，服务重启后恢复最新已保存作品，不伪称内存历史为永久数据库版本库。
4. **客户端探针可信边界**：iframe 探针输出始终视为不可信客户端遥测，仅用于辅助验证已采样时刻的表现，不用于绕过服务端安全校验。
5. **第一轮证据冻结与第二轮计划**：第一轮 4 样本叙事导演受控实验已冻结为 `Positive Exploratory Signal`（`docs/motion-quality/Q6-round1-narrative-eval-index.json`，首次 CSP 故障渲染标记为 `INVALID_RENDER` 不纳入正式结果）；第二轮 MotionSpec 2.0 + Local Patch 专项评测计划见 `docs/motion-quality/Q6-round2-motionspec-patch-eval-plan.md`；全部 Q6 实验开关保持默认关闭（`Static Compatibility`）。
