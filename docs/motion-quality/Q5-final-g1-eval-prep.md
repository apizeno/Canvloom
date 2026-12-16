# Canvloom Q5 · 最后一条真实 G1 样本执行预案与预算申请

- **目标**：在同步最新 `frontend/dist` 并上线严格视觉参考预检（`run_visual_reference_preflight`）后，补做唯一一条有效 `G1` 样本，验证 `ref-b02-diagram-mechanism`（`C02`）真实关键帧进入 `gemini-4-neon`（`gemini.generate`）请求后的实际质量表现。
- **范围纪律**：**仅此 1 条样本**；不重跑 G2，不启动 G3，不补跑 GPT B01，不扩大样本数量，不覆盖第二轮无效 G1 目录（`q5-round2-b02-g1-visual-ref`）。
- **当前状态**：**`READY — AWAITING MAINTAINER AUTHORIZATION & PROVIDER BUDGET CONFIRMATION`**（本轮零付费调用）。

---

## 1. 零付费预检已验证证据

1. **`frontend/dist` 已同步重新构建**：`frontend/dist/motion/references/ref-b02-diagram-mechanism/manifest.json` 的 `contentSha256` 已与 `frontend/public` 逐字节对齐（`7715b7e67df4...`）。
2. **Go `gemini.generate` 真实协议载荷单测通过**（`TestQ5VisualReferenceGeminiProtocolRealAssetAttachment`）：覆盖 `frontend/public` 与 `frontend/dist` 两个真实资源根目录，验证 `gemini-4-neon` 的实际 HTTP JSON 请求体在 Planning 与 Implementing 阶段均携带真实 `inlineData`（`mimeType: "image/jpeg"` + 真实 JPEG base64 载荷），且 `VisualReferenceMode == "vision_images"`、`ref-b02-diagram-mechanism` 哈希核验通过。
3. **Benchmark 严格预检门禁已上线并验证**（`scripts/motion_q0_benchmark.py` + `scripts/test_motion_q5_benchmark_closeout.py`）：
   - 正常新资源目录：预检校验通过并记录 `visualReferencePreflight.matchedByTask["B02-01"]`（含 `referenceId`、`version`、`contentSha256`、`verifiedKeyframeUrl` 与字节数）。
   - 陈旧/篡改 `manifest.json` 目录：在**任何付费模型调用发生前**立即中止（Mock 上游调用数严格为 `0`），同时保持普通用户的运行时合法降级机制不变。

---

## 2. 固定执行命令（独立目录，不覆盖历史产物）

```powershell
# 1. 启动最新构建的 Go 后端（使用刚重建的 frontend/dist）与 Vite 渲染服务
#    Go:   CANVLOOM_ADDR=127.0.0.1:18088 CANVLOOM_DATA_DIR=f:\Canvloom\Canvloom\data CANVLOOM_STATIC_DIR=f:\Canvloom\Canvloom\frontend\dist
#    Vite: CANVLOOM_VITE_API_TARGET=http://127.0.0.1:18088 pnpm exec vite --host 127.0.0.1 --port 15173 --strictPort

# 2. 执行最后一条真实 G1 样本（B02-01 · gemini-4-neon · Standard + QL · 严格视觉参考预检）
python scripts/motion_q0_benchmark.py live `
  --out data/motion-quality/q5-final-b02-g1-visual-ref-valid `
  --origin http://127.0.0.1:15173 `
  --api-base http://127.0.0.1:18088 `
  --provider prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d `
  --channel chan_17e16c63-2729-4742-bbf6-e0ffc77a6962 `
  --model gemini-4-neon `
  --mode standard --quality-loop `
  --disable-task-routing --disable-creative-design `
  --enable-visual-references --disable-q5-primitives `
  --sample-ids B02-01 --approved-budget-usd 5.0 --allow-runtime-drift
```

---

## 3. 预算申请与关闭原则

| 项目 | 申请值 | 说明 |
| --- | --- | --- |
| 样本数 | **1 条**（仅 `B02-01 · G1`） | 独立目录 `data/motion-quality/q5-final-b02-g1-visual-ref-valid` |
| 最大模型调用数 | **6 次**（Standard + QL `MaxCalls=6`） | 零自动重试，预检不通过则 0 次调用即中止 |
| 建议新增费用硬上限 | **\$5.00 USD** | 须经维护者明确授权并在 `api-zeno` 供应商侧确认预算隔离 |
| Q5 关闭原则 | 本条样本完成后立即结项 | 不再扩大 Q5 实验；若无明确质量收益，保持视觉参考与 Q5 原语为可选实验能力（默认关闭）；C01/C06 保持候选不阻塞结项 |
