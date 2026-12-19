# Canvloom Motion Agent 2.5 · Q7 架构与契约局部修订记录（开发前修订）

- **生效批次**：Q7 第一批次（M1～M2，分支 `antigravity/motion-q7-multimodal-assets`）
- **修订日期**：2026-12-18
- **修订原则**：基于独立技术复审结论，对原 `Q7-takeover-audit-and-implementation-plan.md` 中的核心数据与安全契约做精确局部修订，不推翻混合式架构方向。

---

## 1. 权威服务端 `AssetManifest` 契约

- `AssetManifest` **必须由可信服务端在编排阶段权威生成**，并与当前作品/运行会话绑定，随 API 响应返回给前端可信宿主。
- **严禁**信任模型生成的 HTML 自行声明任意资产 ID、路径或外部 URL。
- 前端可信宿主（`sandboxMaterializer.ts`）准备 `srcDoc` 时，**仅允许**对权威 `AssetManifest` 中显式授权且 `usageClass == "production_asset"` 的本地静态图像执行同源拉取与 `data:` URI 内联。任何未在清单中登记的 `/api/v1/assets/...` 引用或越权资产一律拒绝并报告明确错误。

## 2. 资产四层元数据严格解耦

严禁把所有概念混在同一字段中，统一区分四层：

| 层级 | 归属表 / 结构 | 职责与语义 |
| --- | --- | --- |
| **资产文件元数据** | `assets` + `asset_governance` | 内容寻址 SHA-256、真实 MIME、像素尺寸（`width`/`height`/`pixel_count`）、`has_alpha`、来源类型（`origin_kind`）、许可标签（`license`）、生成来源追踪（`provenance_json`） |
| **具体使用关系** | `MotionAssetManifestEntry` / `SceneObject.AssetBinding` | 本次运行中该资产扮演的用途（`usageClass`: `production_asset | reference_only | subject_anchor | intermediate_discarded`）、绑定对象 ID、适配/裁剪方式 |
| **业务引用关系** | `asset_refs`（扩展现有表，不另建平行引用表） | 事务性记录资产被项目、画布节点、Motion 运行/作品、Subject 主体库引用（`ref_type`, `owner_id`, `usage_class`），用于删除保护 |
| **版本关系** | `MotionSpec` / `QualityRun` 不可变版本快照 | 记录历史 Revision 指向的 `assetManifest` 与 `assetId`，保障版本回退与历史作品可重放 |

## 3. 禁止 `reference_only` 进入生产加载路径

- `usageClass == "reference_only"`（视觉参考帧、原生视觉样稿）**仅允许**作为上游多模态上下文送达 Planning / Implementing 模型。
- 后端静态审计（`AuditHTMLObjectBindings` / `ValidateAssetManifestBindings`）与前端 `sandboxMaterializer.ts` 双重拦截：若 HTML 试图将 `reference_only` 资产绑定到 `<img>` / `<svg><image>` 或 `data-cv-asset-id`，直接判为非法生产绑定并阻断导出。

## 4. `subject_anchor` 生产授权与禁止伪造 `user_verified`

- 来自 `internal/subject` 或用户参考槽位的 `subject_anchor` 资产，若要转为 `production_asset` 进入成片，**必须具备明确的用途授权标记**（如用户显式指定为生产素材或项目资产）。
- `provenance: "user_verified"` **仅允许**由可信服务端在确认资产源于真实用户上传或用户显式确认的 Subject 卡片时写入，**严禁**模型输出、AI 生成资产或未授权代理自行写入或伪造 `user_verified`。

## 5. 事务性业务引用保护（扩展已有 `asset_refs`）

- 优先扩展现有 `asset_refs` 表（通过新迁移 `00009_q7_asset_governance.sql` 补充 `ref_type`、`owner_id`、`usage_class` 列与索引），**不新建互相冲突的第二套引用表**。
- `asset.Service.Delete()` 在 SQLite 事务内检查 `asset_refs` 与 `subjects.asset_id` 活跃引用：
  - 若存在任一活跃引用，直接返回 `ErrAssetInUse`（HTTP `409 Conflict`）并附带引用摘要，**首期禁止任何强制删除绕过参数**；
  - 资产替换、任务失败回退时在事务内维护引用完整性，确保历史作品与已保存版本永不损坏。

## 6. Q7-B 独立契约与对象级编辑依赖边界

- **Q7-B（`enableMultimodalAssets`）独立运行契约**：无需强制开启 Q3～Q6，即可通过权威 `AssetManifest` + 受控 `data-cv-asset-id` 完成生成、安全内联预览、确定性 seek 与 FFmpeg MP4 导出。
- **对象级局部编辑依赖边界**：零模型调用的素材替换（`replace_asset`）与裁剪/构图微调（`set_image_frame`）依赖 `MotionSpec 2.0` 的 `SceneObject` 与 `LocalPatchEdit`（`data-cv-obj` 确定性绑定），在未开启 Q6 时不宣称具备对象级局部编辑能力。

## 7. 图像调用账本状态与防重复计费纪律

- 图像调用账本新增并区分以下状态：`succeeded`、`failed`、`rejected_by_gate`、`canceled`、`unknown`、`submission_uncertain`（上游超时或连接中断、无法确认是否已计费）。
- 严格继承 Q6 防重复计费与原子预留纪律：调用前原子预留，返回后按真实用量核销；缺少价格或供应商未返回用量时保持 `unknown` / `nil`，严禁填 `0` 冒充免费。

## 8. 视觉样稿与生产素材分链真实性证据

不强求两条链路经过不适用的步骤，分别建立独立证据链：

- **Q7-A 原生视觉样稿证据链**：`planned → imageApiCalled → imageGenerated → gatePassed → reviewedOrConfirmed → frozenInArtDirection → attachedToTextModel → humanQualityImproved`
- **Q7-B 生产素材证据链**：`planned → imageApiCalled → imageGenerated → gatePassed → persistedAndPinned → authorizedInAssetManifest → boundInHtml → materializedInSandbox → loadedAndAnimatedInRuntime → exportedInMp4 → (optional) editableViaPatch → humanQualityImproved`
