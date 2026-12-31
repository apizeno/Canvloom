# Canvloom T5 海边生日明信片精品模板产品化工程验收报告

- **文档日期**：2026-12-28
- **适用分支**：`antigravity/motion-q8-integration`（Draft PR `#51`，保持 `OPEN / DRAFT`）
- **模板 ID / 版本**：`tpl-seaside-birthday-postcard` / `1.1.0-t5`
- **产品版本**：`0.5.0`（未升级）
- **默认策略**：`Static Compatibility`（保持默认不变，Q3～Q7 实验开关默认关闭）
- **本阶段真实付费调用账本**：文本模型 `0` 次 / 图像模型 `0` 次 / 外部供应商访问 `0` 次 / 费用 `0`（不继承 Q8-T4 的 `18/18` 额度）

---

## 一、八项结论严格分离声明（强制口径）

| 评估维度 | 当前状态 | 事实依据与边界说明 |
| --- | --- | --- |
| 1. 工程实现状态 | `PASS` | `tpl-seaside-birthday-postcard` v`1.1.0-t5` 13 段完整叙事、11 个模板槽位、5 段音效锚点、MotionSpec 2.0 绑定、Strict CSP 注入、SQLite 资产治理、Local Patch / Undo / 项目持久化均已接入统一生产链路 |
| 2. 前端入口状态 | `PASS` | `MotionStudio` 默认自由创作与模板入口均直接展示可见生日模板卡片（`motion-t5-birthday-card`），含名称、内联海边预览图、“生日快乐”与“海边明信片”标签、`10s · 24fps` 时长、`16:9`/`9:16` 画幅切换、音频状态与“使用模板”按钮；普通表单精简、高级字段折叠；真实展示缺失照片/默认插画/缺省音频降级状态 |
| 3. 生日视觉质量状态 | `ENGINEERING_VERIFIED_ONLY` | Chromium 真实沙盒验证 7 个关键时间点（`0.0s / 2.0s / 4.0s / 6.0s / 6.8s / 8.0s / 8.8s`）无 JS 报错、元素可见、文本在安全区内、6 张照片围成可辨认心形、草莓蛋糕/蜡烛/烛烟书写 `Happy Birthday`/手写祝福与安全区结尾落版均成立；但工程可见不等于人工审美达标 |
| 4. 音频链路状态 | `PASS_WITH_SYNTHETIC_FIXTURE_ONLY` | 真实音频资产与视觉资产同样执行 `production_asset` + `verified=true` + license + MIME + 三向 SHA-256 治理与 FFprobe 落盘前 fail-closed 门禁；测试夹具严格需要 `allowSyntheticAudioFixture=true` 并携带 4 项非商用标签（`synthetic_test_fixture`、`not_commercial_audio`、`not_licensed_bgm`、`not_final_sound_design`）；**当前仍无正式商用音乐与音效素材库** |
| 5. 技术测试结果 | `PASS` | Go 模板单测、Go 真实 API/SQLite/FFmpeg 测试、前端状态与槽位单测、Chromium + FFmpeg/FFprobe E2E、全量 `go test ./...`、前端 `pnpm typecheck && pnpm build`、盲评工作台回归与全部 CI 对齐脚本均零付费通过 |
| 6. 人工艺术质量结论 | **`NOT_PROVEN`** | 本阶段仅执行零付费工程验证，尚未执行面向 T5 生日模板的正式人工审片与盲评；历史 Q8-M4 结论（`Q8.4=NOT_ACHIEVED`、`artisticQuality=NOT_PROVEN`、`commercialUsability=FAIL`）与 Q8-T4 结论保持不变 |
| 7. 商业可用性结论 | **`FAIL / NOT_PROVEN`** | 缺乏真实人工审美评分与已审查授权的商用音乐/音效素材库，不得宣称当前生日模板已达商业发布标准 |
| 8. 未验证事项 | 见第六节 | 人工审美盲评、真实用户多比例照片美学适配、真实授权生日 BGM/SFX 混音听感、真实模型自动填槽与自由创作对比 |

---

## 二、13 段海边生日叙事实现明细

模板文件：`internal/motion/templates/seaside_postcard.go`（`Version: "1.1.0-t5"`，时长 `10.0s`，`24fps`，支持 `16:9` 与 `9:16`，默认 `StrictCSP=true`、`LockedLayout=true`、`FixedSeed=20270618`）。

| 序号 | 叙事镜头 | 时间窗 | 关键 DOM / 对象绑定 | 安全与回退说明 |
| --- | --- | --- | --- | --- |
| 1 | 打开海边社交笔记 | `0.0s – 1.8s` | `obj-seaside-note-card` | 纸张纹理与轻微镜头漂移，非静态矩形堆叠 |
| 2 | 开场标题“今天的海，想寄给你” | `0.3s – 2.2s` | `obj-opening-title` | 长度上限与安全区约束，支持双语/自定义覆盖 |
| 3 | 点亮爱心 | `1.5s – 2.5s` | `obj-like-heart` | 点亮缩放脉冲，触发后续海面心形云 |
| 4 | 海面浮起心形云 | `2.0s – 3.5s` | `obj-heart-cloud` | 固定于海平面上方空间层级，与海浪波纹联动 |
| 5 | 照片依次飞入画面 | `2.6s – 4.3s` | `obj-photo-collage`（6 张拍立得卡） | 分批飞入节奏，确定性轨道与不重叠间距 |
| 6 | 照片围成爱心 | `4.1s – 5.4s` | `obj-photo-collage` | 6 槽心形坐标编排；缺图时使用海边默认插画并显式标记为缺省素材 |
| 7 | 翻出明信片“下一次看海，我们一起” | `5.3s – 6.6s` | `obj-postcard-flip` | 3D 翻卡动效与寄语显示 |
| 8 | 出现草莓生日蛋糕 | `6.1s – 7.4s` | `obj-strawberry-cake` | 完整 SVG 草莓奶油蛋糕主体与稳定摇曳烛火 |
| 9 | 海风吹熄蜡烛 | `6.8s – 7.6s` | `obj-candle-flame` | 海风斜吹熄火，触发吹蜡烛音效锚点 |
| 10 | 烛烟在天空写出 `Happy Birthday` | `7.1s – 8.6s` | `obj-smoke-happy-birthday` | 可读 SVG 路径描边显现 `Happy Birthday` |
| 11 | 浮现手写生日祝福 | `7.8s – 9.2s` | `obj-handwritten-blessing` | 逐字/渐显手写体祝福与收件人称呼 |
| 12 | 回到海边笔记页面 | `8.5s – 9.6s` | `obj-return-note-frame` | 邮戳盖章落位与轻海浪收尾 |
| 13 | 显示结尾标题“今天的海，寄给过生日的你” | `8.8s – 10.0s` | `obj-closing-title` | 强制安全区居中与对比度底托，无空白/遮挡 |

---

## 三、前端入口、精简表单与诚实状态呈现

涉及文件：
- `frontend/src/features/motion/birthdayTemplateState.ts`
- `frontend/src/features/motion/MotionStudio.tsx`
- `frontend/src/i18n/index.ts`

1. **默认可见卡片**：无需用户先切换到 `template` 实验标签页，在默认 `free` 与 `template` 模式下均直接呈现 `motion-t5-birthday-card`，展示可读名称、内联预览图、“生日快乐”与“海边明信片”标签、`10s · 24fps`、画幅切换、音频状态与“使用模板”按钮。
2. **精简参数表单**：默认仅暴露开场标题、收件人、明信片寄语、结尾标题、祝福语、照片上传/替换/清除与画幅；日期、地点、落款、配色方案折叠在高级设置中，不暴露底层 MotionSpec/时间轴/对象 ID。
3. **诚实状态与降级**：前端状态面板明确区分“已启用生日模板 / 真实照片已绑定 vs 缺省海边插画 / 已授权音频 vs 仅合成测试音占位 / 缺失素材列表 / 存在降级标记 / 导出状态”，禁止将默认插画或合成测试音伪装为完整商业成片。
4. **模板切换清理**：切换回其他模板时彻底重置生日表单与独立照片绑定，不将 Logo 资产复用为生日照片，不残留旧授权状态。

---

## 四、音频计划、资产治理与安全门禁

1. **5 项生日音效锚点 + 轻生日 BGM**：
   - `ocean_waves_bed`（`0.2s`，海浪铺底）
   - `photo_card_drop`（`2.7s`，照片落位）
   - `paper_page_flip`（`5.4s`，明信片翻页）
   - `candle_blow_out`（`6.85s`，吹熄蜡烛）
   - `postmark_stamp`（`8.65s`，邮戳落版）
2. **Fail-Closed 资产与音频门禁**：
   - `photoUrl` 与真实音频资产均经由 SQLite 资产治理服务核验（`usageClass == production_asset`、`verified == true`、音频 MIME、许可证非空、三向 SHA-256 一致）。
   - `reference_only`、`subject_anchor`、未验证或缺失治理记录的资产一律拒绝进入生产 `AssetManifest` 或导出音频混音。
   - `requireAudio=true` 且无已授权真实音频、未显式开启 `allowSyntheticAudioFixture=true` 时，返回结构化 HTTP `422`，不执行 FFmpeg、不保存 MP4。
   - 开启 `allowSyntheticAudioFixture=true` 导出测试 MP4 时，响应严格附带 `synthetic_test_fixture`、`not_commercial_audio`、`not_licensed_bgm`、`not_final_sound_design` 标签。
   - 导出落盘前继续执行 FFprobe 严格门禁（校验视频流 H.264、音频流 AAC、宽高与音视频时长一致 `durationDeltaSec == 0`）。

---

## 五、零付费自动化验证记录

| 验证项 | 命令 | 结果 | 关键指标 |
| --- | --- | --- | --- |
| 生日模板单元测试 | `go test -v ./internal/motion/templates/... -run TestT5SeasideBirthday` | `PASS` | 13 段叙事对象、11 槽位、5 SFX 锚点、16:9/9:16、超长文本与缺图回退全部通过 |
| 生日模板全链路 Go API 测试 | `go test -v ./internal/api -run TestQ8T5SeasideBirthday` | `PASS` | `/templates/select -> /templates/instantiate`、Local Patch/Verify/Rollback、项目持久化、`requireAudio=true` 返回 `422` |
| 前端表单与状态单测 | `node scripts/test_t5_birthday_frontend.mjs` | `PASS` | 默认文案、缺图回退、真实照片绑定、音频状态、切换清理全部通过 |
| 真实 Chromium + FFmpeg/FFprobe E2E | `python scripts/test_q8_t5_birthday_template_e2e.py` | `PASS` | 默认 Free 模式可见生日卡片；7 时间点 `seek(0/2/4/6/6.8/8/8.8s)` 通过；H.264 + AAC `960×540` `durationDeltaSec=0`；RGB 均值 `198.59` / MAD `57.209` 非空非黑非白；`textCalls=0 / imageCalls=0 / externalProviderCalls=0` |
| 前端类型检查与生产构建 | `cd frontend; pnpm typecheck; pnpm build` | `PASS` | TypeScript 0 错误，Vite 1796 模块构建成功 |
| 盲评工作台回归 | `python scripts/test_motion_review_workbench.py` | `PASS` | 新增 Tab 10 独立生日盲评批次，不覆盖 Q0～Q8 历史冻结评分 |
| 全量 Go 测试与构建 | `go test ./... && go build ./cmd/server` | `PASS` | 全部 Go 包通过 |
| CI 对齐脚本 | `test_motion_q0.py` / `test_motion_q5_references.py` / `test_engineering_readiness.py` / `check_version_consistency.py` / `git diff --check` | `PASS` | 全项通过 |

---

## 六、未验证事项与后续边界

1. **人工视觉与审美盲评未执行**：已准备独立盲评批次 `q8-t5-birthday-template-live-20261228` 与工作台 Tab 10（见 `docs/motion-quality/Q8-T5-birthday-blind-review-prep.md`），需待维护者实看成片并打分后方可形成审美结论。
2. **商用音乐与音效素材库未建立**：当前测试音仅限合成测试夹具，正式商用音频素材引入需独立许可证审查与 SHA-256 登记。
3. **真实付费模型评测未授权**：本阶段未调用任何真实文本或图像模型；未来如开展生日模板 AI 填槽对比评测，需按 T5 路线图取得维护者书面预算授权。
4. **仓库治理边界保持不变**：PR `#51` 保持 `OPEN / DRAFT`，`VERSION=0.5.0`，`Static Compatibility` 保持默认，不修改 Q0～Q8 历史冻结证据与 `motion-m8-quality-baseline`。
