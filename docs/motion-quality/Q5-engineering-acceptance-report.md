# Canvloom Motion Agent 2.5 · Q5 工程验收与 M3 人工审核报告

- **阶段**：Q5（Reference Library 2.0、首批原创精品案例、六类精品 Motion Recipes、基础原语契约修复、六项专业可组合原语、双独立实验开关与生产接入、前端最小参考库交互）
- **开发分支**：`antigravity/motion-q5-references-primitives`（Draft PR #47：https://github.com/apizeno/Canvloom/pull/47）
- **基线提交**：`main` = `5f70e933d4bb7e7eec22e3a50e1565d7e78ddd1b`（PR #46）
- **保护基线**：`motion-m8-quality-baseline` = `95592a3403943779755f6af807ec2935e3f146df`（未改动）
- **最终结项状态（已获维护者与独立技术顾问批准）**：
  - **Q5 Engineering Acceptance**：**`PASS`**（M1～M5 全量实现、严格视觉参考预检、Gemini `inlineData` 真实资产单测、Go 全量测试、前端构建、真实 Chromium 原语矩阵、8 案例渲染与完整性校验及 5/5 CI 均通过）
  - **Visual Reference Quality**：**`PRELIMINARY POSITIVE`**（最终有效 G1 对照中 `G1-valid 4.857/5` vs 冻结 `G0 4.000/5`，同轮差值 `+0.857`，Planning 2 图 + Implementing 1 图真实附带，两组均严格可用、零重叠零遮挡；保留单样本、历史作品识别及生成随机性限制）
  - **Professional Primitives Quality**：**`UNPROVEN`**（G2 契约注入成功，但模型自主采用率 `0/4`）
  - **Overall Stable Quality Improvement**：**尚未充分证明**（不宣称 Q5 已获得稳定、普遍的质量提升）
  - **Paid Evaluation**：**`CLOSED`**（三轮累计 `27` 次调用、`697,323` 已计量 tokens，费用保持 `unknown`；统一冻结索引见 [Q5-live-baseline-index.json](Q5-live-baseline-index.json)）
  - **M3 Curated Case Human Review**：**`6/8 FORMALLY PROMOTED`**（原始审核文件 [Q5-m3-human-review-scores.json](Q5-m3-human-review-scores.json)，SHA-256 `998b94fd1e07463cdf7842e70818ff101af12759d1ce9ef572fe1dfd7102ffcb`，综合均分 `3.85/5`；C01/C06 v1.1 继续保持候选状态等待后续独立人工审核，不因阶段结项自动批准）
  - **Default Strategy / Q5 Switches**：保持 **`Static Compatibility`**；`Q5 Visual References` 与 `Q5 Primitives` 均保持 **`Experimental Opt-in`**（默认关闭，Q3/Q4 同样保持默认关闭）
  - **第三方许可保留事项**：GSAP 3.15.1 适用 Webflow Standard "No Charge" License（非 MIT），其产品形态商业发布适用性待确认事项继续保留于 `THIRD_PARTY_NOTICES.md` 与 [Q5-third-party-license-audit.md](Q5-third-party-license-audit.md)，不将工程合并视为商业发布许可已经解决。

---

## 1. M3 人工审核原始结论与正式资源准入索引

原始人工审核记录完整保留于 [Q5-m3-human-review-scores.json](Q5-m3-human-review-scores.json)（审核时间 `2026-12-16T04:02:41.049Z`，全 8 案零严重视觉缺陷）。依据维护者与独立技术顾问审查决定，仅以下 **6 个案例** 绑定精确版本与 `ContentSHA256` 正式晋升为 `curated_approved` 并进入生产检索索引：

| 编号 | 案例 ID | 5 维原始评分 | 均分 | 原始结论 | 生产准入状态 | 绑定 `ContentSHA256`（前 16 位） |
| --- | --- | :---: | ---: | --- | --- | --- |
| **C08** | `ref-b01-exploded-energy-core` | `4/4/4/4/4` | `4.0` | `approved` | **`curated_approved`（已准入）** | `c6a280dbfa44c175` |
| **C02** | `ref-b02-diagram-mechanism` | `4/4/4/4/4` | `4.0` | `approved` | **`curated_approved`（已准入）** | `7715b7e67df4c290` |
| **C03** | `ref-b03-editorial-brand` | `4/4/4/4/4` | `4.0` | `approved` | **`curated_approved`（已准入）** | `ec1b5895175ca112` |
| **C04** | `ref-card-product-hero` | `4/4/4/4/4` | `4.0` | `approved` | **`curated_approved`（已准入）** | `5e97314531f0e03d` |
| **C05** | `ref-festive-ceremonial-card` | `4/4/4/4/4` | `4.0` | `approved` | **`curated_approved`（已准入）** | `6b2b308ebb2a6f68` |
| **C07** | `ref-web-portfolio-recap` | `4/4/4/4/4` | `4.0` | `approved` | **`curated_approved`（已准入）** | `46266bb9e766c9f5` |
| **C01** | `ref-b01-optical-cutaway` | `3/4/4/4/4` | `3.8` | `approved` | `candidate_unreviewed`（保留原审核记录，v1.1 配色精修待复审） | `0b65dd6c38ff6aca`（v1.0） |
| **C06** | `ref-papercraft-diorama` | `3/3/3/3/3` | `3.0` | `needs_revision` | `candidate_unreviewed`（v1.1 空间融合精修待复审） | `d42a9a5966aba8f8`（v1.0） |

- **C01 / C06 v1.1 定向修订材料**：独立保存于本地 `data/motion-quality/q5-m3-c01-c06-revisions/`（含 `index.html` 前后对比台、`c01-v1.1/preview.mp4` SHA `41f95715635b`、`c06-v1.1/preview.mp4` SHA `fe34ccf81aff`、完整 HTML 与 4 关键帧），**绝不覆盖 v1.0 原始产物，且未经重新确认绝不进入生产索引**。
- **`recipe-miniature-diorama` 诚实降级**：在 C06 未通过复审前，系统检测到该配方无已准入视觉参考时，明确返回 `visualReferenceMode: "no_admitted_reference_fallback"`，不强行填补不相关案例。

---

## 2. G0 / G1 / G2 / G3 真实 HTTP 请求抓包验证证据（零付费 Mock 上游）

由 [q5_production_integration_test.go](../../internal/motion/agent/q5_production_integration_test.go) 启动真实 `httptest.NewServer` 并经由真实 `openai.ChatAdapter` 抓包验证全部请求体：

| 测试场景 | 开关配置 | 实际 LLM 调用数 | Planning 附带参考图 | Implementing 附带参考图 | Q5 原语契约注入 | 关键断言结果 |
| --- | --- | ---: | ---: | ---: | --- | --- |
| **G0（CTRL 对照）** | `visRef=false, q5Prim=false` | `2`（0 额外） | `0` | `0` | 否 | `PASS`（Q3/Q4/Q5 全关，零污染） |
| **G1（仅视觉参考）** | `visRef=true, q5Prim=false` | `2`（0 额外） | `2`（真 JPEG base64） | `1`（真 JPEG base64） | 否 | `PASS`（无需开 Q3/Q4） |
| **G2（仅 Q5 原语）** | `visRef=false, q5Prim=true` | `2`（0 额外） | `0` | `0` | 是（`stagedExplode` 等） | `PASS`（L3 源码静态扫描命中） |
| **G3（参考 + 原语）** | `visRef=true, q5Prim=true` | `2`（0 额外） | `2` | `1` | 是 | `PASS`（PromptFootprints 完整记录字节与哈希） |
| **纯文本模型 G1** | `visionEnabled=false, visRef=true` | `2` | `0` | `0` | 否 | `PASS`（`text_structured_fallback` 零图片） |
| **显式未审核 ID 绕过** | `referenceIds=["ref-papercraft-diorama","ref-b01-optical-cutaway"]` | `2` | `0` | `0` | 否 | `PASS`（2/2 拦截记录于 `rejectedVisualReferences`） |
| **纸艺无准入案例** | `workType=miniature-diorama, visRef=true` | `2` | `0` | `0` | 否 | `PASS`（`no_admitted_reference_fallback`） |

---

## 3. 原语修复、新增六原语与全量离线测试矩阵

- **基础原语修复与 6 个新增原语**：[canvloom-primitives.js](../../frontend/public/motion/canvloom-primitives.js)（v5.1-q5）与单一契约源 [primitives_contract.json](../../internal/motion/resources/primitives_contract.json) 100% 同步；[canvloom-runtime.js](../../frontend/public/motion/canvloom-runtime.js) 上报有界 `primitivesExecuted`（客户端运行时证据，空目标调用严禁计为有效动画）。
- **离线测试结果（全部 exit 0）**：
  - `go test ./...`、`go vet ./...`、`go build ./cmd/server`：**PASS**
  - `cd frontend && pnpm typecheck && pnpm build`：**PASS**
  - `python scripts/test_motion_q5_primitives.py`：**PASS**（4 项基础修复 + 6 个新原语 + 诚实降级 + 16:9/9:16/1:1 组合 + 8/8 M8 默认示例零回归）
  - `python scripts/test_motion_q5_references.py`：**PASS**（8 案 SHA-256、许可、零外链、6 项准入门禁校验）
  - `python scripts/test_motion_q0.py` & `python scripts/test_engineering_readiness.py`：**PASS**
- **第三方许可与合规**：详见 [Q5-third-party-license-audit.md](Q5-third-party-license-audit.md) 与 [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md)（GSAP 3.15.1 Standard License 非 MIT 边界及产品形态待确认项已单列）。

---

## 4. 待另行授权的首批受控真实消融评测命令与预算建议（本轮未执行）

待 C01/C06 复审确认、独立代码复审通过并另行获得维护者付费预算授权后，建议先在 **B01 + B02** 上执行小批量分阶段受控消融（固定 `gpt-6.2-sol` / `openai.responses` / `standard` + `QualityLoop` / `16:9 8s zh` / `--disable-task-routing` / `--disable-creative-design`，独立输出目录不混用 `--resume`）：

```bash
# Step 1 (探索性小批量：先验证 G0 vs G1 与 G2，共 6 条样本，建议供应商硬上限 $12.00 USD)
# G0 (CTRL)
python scripts/motion_q0_benchmark.py live --out data/motion-quality/q5-eval-g0-ctrl --provider <PROV> --channel <CHAN> --approved-budget-usd 4.0 --mode standard --quality-loop --disable-task-routing --disable-creative-design --disable-visual-references --disable-q5-primitives --sample-ids B01-01,B02-01 --allow-runtime-drift

# G1 (仅启用视觉参考)
python scripts/motion_q0_benchmark.py live --out data/motion-quality/q5-eval-g1-visref --provider <PROV> --channel <CHAN> --approved-budget-usd 4.0 --mode standard --quality-loop --disable-task-routing --disable-creative-design --enable-visual-references --disable-q5-primitives --sample-ids B01-01,B02-01 --allow-runtime-drift

# G2 (仅启用 Q5 专业原语)
python scripts/motion_q0_benchmark.py live --out data/motion-quality/q5-eval-g2-prims --provider <PROV> --channel <CHAN> --approved-budget-usd 4.0 --mode standard --quality-loop --disable-task-routing --disable-creative-design --disable-visual-references --enable-q5-primitives --sample-ids B01-01,B02-01 --allow-runtime-drift

# Step 2 (仅当 Step 1 人工盲评显现正向信号后再授权执行 G3 协同组 + B03)
python scripts/motion_q0_benchmark.py live --out data/motion-quality/q5-eval-g3-both --provider <PROV> --channel <CHAN> --approved-budget-usd 6.0 --mode standard --quality-loop --disable-task-routing --disable-creative-design --enable-visual-references --enable-q5-primitives --sample-ids B01-01,B02-01,B03-01 --allow-runtime-drift
```
