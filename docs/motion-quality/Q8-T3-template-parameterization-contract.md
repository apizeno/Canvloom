# Canvloom 模板参数化契约（T3 零付费工程阶段）

> **权威实现**：`internal/motion/templates/selector.go`、`internal/motion/templates/registry.go`、`internal/api/motion_export.go`、`frontend/src/features/motion/templateSlotMapping.ts`
> **核心边界**：AI 或表单仅允许填写模板已声明槽位与参数；模板的底层布局、镜头、安全区、主节奏、CSP 与导出约束永久锁定。

---

## 1. 允许参数化的声明槽位

| 类别 | 支持字段 | 约束规则 |
| --- | --- | --- |
| 文本槽位 | 标题（`title` / `openingTitle`）、年份（`year`）、关键词（`keywords`）、日期（`dateText`）、地点（`locationText`）、祝福语（`greeting` / `message`）、称呼（`recipient`）、落款（`signoff`） | 仅限模板已声明 `slotId`；未知槽位记 `unknown_slot` 并剔除；超长文本按 `maxChars` 确定性截断并记 `text_clamped_max_chars`；缺失必填项回填模板默认值并记 `missing_required_field_fallback` |
| 视觉配色与画幅 | `palette`、`aspectRatio`、`seed` | `palette` 必须属于 `styleTokens.palettePresets`；`aspectRatio` 必须属于 `renderer.supportedAspectRatios`（`16:9` / `9:16`）；`seed >= 0` |
| 图片槽位 | `logoUrl`（仅新年模板）、`photoUrl`（仅海边生日模板） | 仅允许 `/api/v1/assets/<id>/content` 或内联 `data:image/*`；禁止外网 URL；通过 SQLite 治理（`production_asset` + `verified=true` + SHA-256）；禁止 `logoUrl` 与 `photoUrl` 互串；缺照片时安全回退默认海景插画并显式双语提示 |
| 音频槽位 | `audioPlan.bgmSlot`、`audioPlan.sfxCues[]` | 真实音频资产必须通过统一治理及 **三方 SHA-256 一致性校验**（声明值 == SQLite 记录 == 磁盘文件，且若治理 `provenanceJson` 含 `sha256` 亦须一致）；任一不一致直接返回 HTTP `422 audio_sha256_mismatch`，不运行 FFmpeg，不保存 MP4 |

---

## 2. 永久锁定不可修改项

以下内容在 `TemplateSpec` 与 `TemplateRegistry.ResolveTemplateInstance` 中强制锁定，严禁 AI 或外部请求改写：

1. 场景数量与 `sceneId` 列表（`lockedLayout=true`）
2. 镜头顺序与场景时间窗口
3. MotionSpec v2 对象生命周期与对象绑定
4. 安全区边界与排版结构
5. 动画主节奏与默认帧率/时长约束
6. Strict CSP（`<meta http-equiv="Content-Security-Policy">` 真实注入）、`sandbox="allow-scripts"` 与零外网策略
7. 禁止提交任意 `rawHtml`、`rawCss`、`rawGsap` 或未知对象绑定

---

## 3. 前端状态隔离与清理规则（`templateSlotMapping.ts` + `MotionStudio.tsx`）

1. 海边生日模板拥有独立照片上传/替换/移除控件（`motion-t3-birthday-photo-slot`），绝不复用品牌 `logoAsset`。
2. 更换生日照片后清理旧的 `photoUrl` 授权与绑定状态（`replaceBirthdayPhotoState`）。
3. 切换模板时清理旧照片、旧 Logo、旧音频绑定与旧回退提示（`switchTemplateSlotState`），不残留跨模板状态。
4. 前端实例化载荷必须经 `buildInstantiatePayloadFromSelection(sel)` 严格从 `/templates/select` 校验后的字段（`templateId`、`aspectRatio`、`palette`、`fieldValues`、`keywords`、`assetBindings`）构造；按提示词选择路径通过 `buildPromptSelectionAssetBindings` 携带当前已上传的 Logo 与生日照片交由选择器按最终模板结构化过滤，禁止静默丢弃用户素材，也禁止跨模板复用。
5. 发生降级、跨槽位清理或回退时，前端显式展示回退徽章与原因（`motion-t3-selection-status` / `motion-t3-fallback-badge` / `motion-t2-slot-notice`），绝不伪装为无降级成功。
