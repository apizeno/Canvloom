# Canvloom Motion Agent 2.5 · Q7 M6 专业三维编辑与全量工程回归报告

- **所属阶段**：Q7 · M6 专业三维对象/零件编辑接入与全量工程回归
- **研发分支 / Draft PR**：`antigravity/motion-q7-multimodal-assets` / Draft PR #50
- **产品版本 / 默认策略**：`0.5.0` / `Static Compatibility`（Q3～Q7、`enableThreeHybrid` 与 Blender 扩展默认关闭）
- **付费模型调用次数**：`0`

---

## 一、专业三维编辑真实生产接入

仅展示后端 `internal/motion/patch/patch.go` 已真实支持且经静态+运行时探针双重验证的三维编辑能力，绝不提供虚假拖拽或未实现控件：

- **对象与零件树**：`frontend/src/features/motion/Q6DirectorPanel.tsx` 支持 `three_object` 能力层级标识（`3D 零件 (Three.js)`）与受治理 GLB 资产版本/SHA-256 展示（`data-testid="m6-glb-manifest-badge"`）。
- **已验证 0 调用三维参数编辑**（`data-testid="m6-three-part-controls"`，直连 `op: "set_three_part"`）：
  - 材质颜色修改（共享材质按 Mesh 隔离克隆，不串改无关零件）；
  - 零件显示与隐藏（严格服从 `lifecycle` 优先级）；
  - 缩放（`0.25..2.5`）、Y 轴旋转（`-180..180°`）与爆炸距离倍率（`0..3.0`）。
- **零重建模与验证闭环**：所有三维局部编辑复用现有已持久化 GLB（0 次重启 Blender、0 次模型调用），走统一 P0-25 `buildMotionPatchVerifyRequest` → `verifyMotionPatchRunApi` → 失败自动回退 → `Undo` 无损恢复 → 正式 `motionExporter.ts` MP4 导出。

---

## 二、全量离线工程回归矩阵

| 回归项 | 验证脚本 / 测试 | 结果 |
|---|---|---|
| 普通二维作品兼容 & Q7 默认全关 | `scripts/test_q7_m5_m6_studio_ui_e2e.py` | **PASS** |
| Blender 扩展未安装/未授权管理边界 | `internal/api/extensions_test.go` + `test_q7_m5_m6_studio_ui_e2e.py` | **PASS** |
| 未信任主机程序永不启动 | `internal/motion/blender/worker_test.go` | **PASS** |
| GLB 2.0 治理/409 引用保护/服务端 Manifest | `internal/api/extensions_test.go` + `test_q7_m45c2_glb_vertical_slice_e2e.py` | **PASS** |
| C1/C2 真实三维编辑、P0-25 验证、Undo 与 6s 144f MP4 | `test_q7_m45c1_production_frontend_e2e.py` + `test_q7_m45c2_glb_vertical_slice_e2e.py --require-real-blender` | **PASS** |
| 全量 Go 单元与集成测试 | `go vet ./...` + `go test ./...` | **PASS** |
| 前端类型检查与发行构建 | `cd frontend && pnpm typecheck && pnpm build` | **PASS** |
