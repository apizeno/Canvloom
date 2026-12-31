# Canvloom Motion Studio 左侧边栏与三大创作分栏信息架构重构最终验收报告

- **研发分支**：`antigravity/motion-q8-integration`（Draft PR `#51`，保持 `OPEN / DRAFT`）
- **产品版本**：`VERSION = 0.5.0`（未升级，未创建 Tag/Release）
- **默认策略**：`Static Compatibility`（Q3～Q7 实验能力继续默认关闭）
- **保护基线标签**：`motion-m8-quality-baseline` → `95592a3403943779755f6af807ec2935e3f146df`（未改动）
- **真实模型调用与新增费用**：文本 `0`、图像 `0`、视频 `0`、音频 `0`、外部供应商请求 `0`、新增费用 `0`、新增依赖 `0`
- **历史冻结结论保护（严禁改写）**：
  - `Q8.4 = NOT_ACHIEVED`、`artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL`
  - T5 双模板均分 `2.75/5`（`FAIL`）、T6-B0 原型均分 `1.61/5`（`FAIL`）
  - 双用户 HTML 模板程序化音频人工实听结论：**`AUDIO_QUALITY_FAIL / ENGINEERING_ONLY`**（2/5，非正式商业配乐）
  - `tpl-christmas-code-letter` 原始内嵌 OTF/MP3 保持 `license_unknown` 并排除出公开仓库

---

## 一、GitHub 实际提交与 CI 核验（实测记录）

已通过 `gh pr view 51` 与 `gh run view` 逐项核验上一已验证全绿提交 `45d4d402bd3c875817f4e7fff1696e0d8caa489e`：

- **PR `#51` 状态**：`OPEN`、`isDraft: true`
- **已核验 HEAD**：`45d4d402bd3c875817f4e7fff1696e0d8caa489e`
- **对应 CI Run**：`52922662597`（`headSha` 完全匹配 `45d4d402bd3c875817f4e7fff1696e0d8caa489e`，总体结论 `success`）

| CI Job | 实际 Job ID | 状态 | 结论 |
|---|---|---|---|
| `backend` | `163846256860` | `completed` | `success` |
| `frontend` | `163846257339` | `completed` | `success` |
| `browser-e2e` | `163846257877` | `completed` | `success` |
| `motion-q0` | `163846258706` | `completed` | `success` |
| `engineering-docs` | `163846257402` | `completed` | `success` |

---

## 一（续）、高级设置 DOM 归属修复与用户可见文案产品化证明

### 1. 修复前后 DOM 结构对比

- **修复前**：运行状态卡、创意简报、参考素材、审片与对话式微调块位于 `<aside>` 中推荐风格/素材区/音频区上方，展开“高级设置”时会反向插入在标题之前并导致布局跳动。
- **修复后**：左侧边栏顺序严格固定为 `1. 当前项目区 → 2. 导演指令 → 3. 画幅/时长/模型/编排模式 → 4. 生成动效 → 5. 推荐风格 → 6. 从模板开始 → 7. 素材区 → 8. 音频区 → 9. 高级设置标题 → 10. 高级设置内容`，全部高级项统一收拢为 `<div data-testid="motion-advanced-settings-panel">` 的子节点（`max-h-[420px] overflow-y-auto` 内部滚动），且 `BlenderExtensionPanel` 仅在用户显式展开“高级制作”时才挂载，确保展开/收起“高级设置”触发 **0 次网络请求**、**0 控制台报错**、**0 模式/提示词副作用**。

### 2. 用户可见文案产品化对照

| 原工程文案 | 新产品语言标题与说明 | 保留的内部标识（未改动） |
|---|---|---|
| `Q4 创意简报与视觉样稿（实验）` | `创意简报`（定义主题、结构和视觉方向） | `q4-creative-design-toggle` |
| `Q5 视觉参考库与专业原语（实验）` | `参考素材`（添加参考图片、风格样稿和视觉素材） | `q5-reference-panel` / `q5-visual-refs-toggle` / `q5-primitives-toggle` |
| `Q6 实验能力（默认关闭 · 叙事导演与对象控制）` | `叙事与对象控制（默认关闭）`（调整镜头顺序、对象动作和内容层级） | `q6-experimental-panel` / `q6-*-toggle` |
| `Q7 进阶创作与扩展管理（默认关闭 · 2D 零门槛不变）` | `高级制作（默认关闭）`（使用局部修改、版本管理和扩展工具） | `q7-experimental-panel` / `q7-*-toggle` |
| `高级设置（实验与技术）` | `高级设置`（配置渲染、沙盒和高级制作参数） | `motion-advanced-settings` / `motion-advanced-settings-toggle` / `motion-advanced-settings-panel` |

`scripts/test_motion_studio_ia_e2e.py` 已新增自动 DOM 归属断言（`panel.contains(el)`）、文档顺序断言（`compareDocumentPosition`）、零网络请求/零控制台报错断言，以及三大分栏（收起与展开态）可见文本节点全量扫描，确认页面中不存在 `Q3`、`Q4`、`Q5`、`Q6`、`Q7`、`实验能力`、`研发阶段`、`内部协议`。

### 3. 产品化打磨、WCAG 对比度实测与视觉交付（2026-12-31 收尾）

- **研发信息与产品界面边界**：保留全部底层状态、资产治理、许可证限制与内部枚举（仅存于 `data-*` 属性、API、日志与研发报告），通过前端映射层将普通用户可见界面全部转为产品语言：
  - 模板卡片：仅保留真实 Chromium 运行时渲染的 16:9 缩略图（`frontend/public/motion/templates/thumbnails/star-rain-newyear.png`、`christmas-code-letter.png`）、模板名称、时长与画幅、最多 2 个风格标签与「使用模板 / 自定义内容」按钮；移除 `tpl-*`、`v1.0.0-adapter`、长篇许可证说明与重复音频告警；Christmas 替代字体提示精简为展开详情中的「已使用替代字体」。
  - 背景配乐区（`AudioStatusSection.tsx`）：作为唯一配乐状态入口，映射为「暂无配乐」「示例配乐 · 可替换」「已添加配乐」并提供真实可用的更换/移除配乐操作，彻底消除重复提示与 `AUDIO_QUALITY_FAIL` / `2/5` 等内部信息露出。
  - 开发者信息子抽屉（`AdvancedSettingsDrawer.tsx`）：将 CSP、Sandbox、运行环境、模型协议与供应商统计移至高级设置最底部默认关闭的「开发者信息」折叠区（`motion-developer-info`），高级设置展开时不会自动展开。
- **浏览器实际计算样式对比度实测（`scripts/test_motion_studio_ia_e2e.py`）**：
  - **浅色主题（Light）**：最低实测对比度 **`6.19:1`**（全部 `>= 4.5:1` WCAG AA；项目名 `14.53:1`、同步徽章 `7.29:1`、配乐警告徽章 `#92400E/#FFFBEB` `9.47:1`、配乐说明 `6.19:1`、工具栏标题 `16.29:1`，字号均 `>= 12px`）。
  - **深色主题（Dark）**：最低实测对比度 **`7.47:1`**（全部 `>= 4.5:1`；项目名 `17.58:1`、同步徽章 `7.58:1`、配乐徽章 `11.62:1`、配乐说明 `7.47:1`、工具栏标题 `15.77:1`）。
- **12 张真实浏览器视觉回归截图**（本地保存于 `data/motion-quality/q8-studio-polish-20261231/screenshots/`，不入公开 Git）：
  `01_free_default_light.png`、`02_template_default_light.png`、`03_user_templates_list_light.png`、`04_star_rain_editing_light.png`、`05_christmas_editing_light.png`、`06_audio_section_light.png`、`07_advanced_expanded_light.png`、`08_developer_info_expanded_light.png`、`09_pro_mode_light.png`、`10_dark_theme_templates.png`、`11_viewport_1280x800.png`、`12_viewport_900px_narrow.png`。

---

## 二、旧断言 → 新测试位置完整对照表（17 项覆盖审计）

| # | 验证项 | 旧测试位置 | 新测试位置 / UI 路径 | 原测试仍存在 | 仅换选择器 | 等价测试覆盖 | 被删除 | 断言弱化 |
|---|---|---|---|---|---|---|---|---|
| 1 | Style DNA 默认展示数量 | `scripts/test_motion_style_dna_ui.py` | `test_motion_style_dna_ui.py`（新增默认紧凑态 `<=4` 卡片断言）+ `test_motion_studio_ia.mjs` | 是 | 否（新增紧凑态断言） | 是（更严格） | 否 | 否 |
| 2 | Style DNA 展开全部 | `scripts/test_motion_style_dna_ui.py` | 点击 `motion-style-view-all-btn` 展开全部 8 张卡片与分类标签，保留 2 列/分类/24 卡片压测/深浅主题/滚动条全量断言 | 是 | 是（先点击展开按钮） | 是 | 否 | 否 |
| 3 | Recipe A 切换 Recipe B | `scripts/test_q8_m2_studio_ui_e2e.py` | `模板创作 → 历史兼容模板 (motion-tpl-cat-legacy)` → `motion-recipes-panel` 依次点击 Recipe A / Recipe B | 是 | 是（切至 `legacy` 分类） | 是 | 否 | 否 |
| 4 | Recipe A 字段不残留到 Recipe B | `scripts/test_q8_m2_studio_ui_e2e.py` | `motion-legacy-recipe-prompt-input` 断言 `"Exploded Hardware" not in val_b` 且 `val_b != val_a` | 是 | 是（输入框 testid） | 是 | 否 | 否 |
| 5 | 用户非空提示词不被模板覆盖 | `scripts/test_q8_m2_studio_ui_e2e.py` | 填入自定义提示词后点击 Recipe，断言 `recipe_input.input_value() == user_prompt` | 是 | 是（输入框 testid） | 是 | 否 | 否 |
| 6 | `recipeId` 正确进入请求 | `scripts/test_q8_m2_studio_ui_e2e.py` | 点击 `motion-legacy-recipe-generate-btn`，拦截 `/api/v1/motion/generate` 断言 `entryMode=="template"`、`recipeId=="recipe-3d-product-explainer"`、`authorizeImageGeneration is False` | 是 | 是（触发按钮 testid） | 是 | 否 | 否 |
| 7 | Fast 切换 Pro 不自动升档 | `scripts/test_q8_m2_studio_ui_e2e.py` | 选 Fast → 切 `motion-entry-pro` → 切回 `free` → 展开高级设置，断言 `q7-image-fast-cap-notice` 仍可见且请求 `mode=="fast"` | 是 | 否（原流程完整保留） | 是 | 否 | 否 |
| 8 | Q4 创意简报开关 | `scripts/test_motion_render_scenarios.py` Scenario 18 | 先展开 `motion-advanced-settings-toggle`，再校验 `q4-creative-design-toggle` 默认 `checked===false` | 是 | 是（先展开高级设置） | 是 | 否 | 否 |
| 9 | Q5 参考图和专业原语开关 | `MotionStudio.tsx` + `scripts/test_motion_q5_references.py` | 收纳于默认折叠的高级设置抽屉内，默认关闭，展开后可访问 `q5-reference-panel` | 是 | 是（位于高级设置内） | 是 | 否 | 否 |
| 10 | Q6 实验能力开关 | `scripts/test_q6_m4_m6_e2e.py` | 展开 `motion-advanced-settings-toggle` → `q6-experimental-panel`，全量保留 Local Patch、沙盒多时间点探针验证、冲突拒绝与 Undo 断言 | 是 | 是（先展开高级设置） | 是 | 否 | 否 |
| 11 | Q7 高级创作和扩展管理 | `scripts/test_q7_m5_m6_studio_ui_e2e.py`、`test_q8_m2_real_backend_e2e.py` | 先断言 `q7-experimental-panel` 默认隐藏，展开 `motion-advanced-settings-toggle` 后校验 Q7 全部默认关闭、资产治理隔离、BYOK 显式生图、自动撤权及 Blender 403/非管理员引导 | 是 | 是（新增默认隐藏断言） | 是（更严格） | 否 | 否 |
| 12 | 用户 HTML 模板选择 | `scripts/test_motion_studio_user_html_templates_e2e.py`、`test_motion_studio_ia_e2e.py` | `模板创作` 默认卡片列表选择 `tpl-star-rain-newyear` / `tpl-christmas-code-letter`，核验跨模板清理、`license_unknown` 与 `AUDIO_QUALITY_FAIL / ENGINEERING_ONLY` | 是 | 否（音频断言同步诚实口径） | 是 | 否 | 否 |
| 13 | 用户 HTML 模板参数编辑 | `scripts/test_motion_studio_user_html_templates_e2e.py`、`test_motion_studio_ia_e2e.py` | 修改年份/祝福语/收件人/9:16 并应用 Local Patch + Undo | 是 | 否 | 是 | 否 | 否 |
| 14 | 播放、暂停、继续、重播和 Seek | `scripts/test_motion_studio_user_html_templates_e2e.py` | 校验底部与顶部暂停冻结时间、重播归零及时间轴 Seek | 是 | 否 | 是 | 否 | 否 |
| 15 | MP4 导出 | `scripts/e2e_smoke.py`、`test_q6_m4_m6_e2e.py`、`test_q8_m2_real_backend_e2e.py`、`test_motion_studio_user_html_templates_e2e.py`、`test_motion_studio_ia_e2e.py` | 真实 `/api/v1/motion/export-mp4` + FFprobe/FFmpeg 帧动态校验 + 顶部 `导出 MP4` 按钮可见性 | 是 | 否 | 是 | 否 | 否 |
| 16 | 19 个 Motion Render Scenario | `scripts/test_motion_render_scenarios.py` | 19/19 全部保留通过（Scenario 18 展开高级设置后核验 Q4 默认关闭） | 是 | 仅 Scenario 18 展开抽屉 | 是 | 否 | 否 |
| 17 | 1920×1080 / 1440×900 / 1280×800 / 900×760 响应式 | `scripts/test_motion_studio_ia_e2e.py`、`test_motion_style_dna_ui.py` | 4 种目标视口 + 8 张视觉回归截图 + 侧栏折叠/展开/窄屏高级设置自动折叠 | 是 | 否（新增 IA 响应式覆盖） | 是（更严格） | 否 | 否 |

---

## 三、状态管理唯一来源与写入边界审计

已逐行审查 `motionStudioStore.ts`、`userHtmlTemplatesState.ts`、`MotionStudio.tsx` 与 `MotionPlayer.tsx`：

| 状态类别 | 唯一权威来源 | 允许写入边界 | 隔离与竞态核验结果 |
|---|---|---|---|
| 当前创作分栏 (`entryMode`) | `useMotionStudioStore.entryMode` (`motionStudioStore.ts`) | 仅 `MotionModeTabs`、`motion-free-goto-templates-btn`、`ProfessionalSidebar` 返回创作、挂载时经校验的 snapshot 恢复 | 无双写；切换分栏必调 `revokeImageAuth()`，不清空项目状态 |
| 布局与抽屉状态 (`sidebarWidth`, `sidebarCollapsed`, `narrowDrawerOpen`, `advancedDrawerOpen`, `assetSectionOpen`, `stylePickerExpanded`, `templateCategory`) | `useMotionStudioStore` | 仅对应 UI 折叠/调宽/切类按钮及窄屏自动收起 effect | 侧栏折叠与高级设置展开纯属本地视图状态，**不修改业务状态、不改变默认策略、不触发任何网络请求** |
| 自由创作输入 (`prompt`, `scene`, `motionMode`, `selectedPresetId`) | `MotionStudio.tsx` | 自由创作区控件与历史兼容配方（仅当用户未输入自定义内容时填充） | 与用户 HTML 模板字段完全独立，不会互相写入 |
| 当前模板 ID (`activeT2TemplateId`) | `MotionStudio.tsx`（单一 owner，向下只读透传） | 仅 `onSelectTemplate`、`onInstantiated`、`onRestoreUndo` 与挂载恢复 | 切换模板时统一清理异构字段、音频计划与授权状态 |
| 用户 HTML 模板字段 (`starRain`, `christmas`, `committed*`) | `UserHtmlTemplatesPanel.tsx` + `userHtmlTemplatesState.ts` | 仅用户模板表单与 `resetForeignUserTemplateState` | 切换模板强制清空异构模板字段；绝不污染自由创作或专业编辑字段 |
| 素材与音频绑定 (`logoAsset`, `birthdayPhotoAsset`, `selectedAudioId`, `activeAudioPlan`) | `MotionStudio.tsx` 既有状态 | `AssetSection` 与上传回调（按模板槽位隔离） | 模板切换清理旧音频绑定；`AudioStatusSection` 仅只读渲染诚实状态 |
| 付费图像授权 (`authorizeImageGen`, `maxImageCalls`) | 前端显式 opt-in + 后端 Go 权威门禁 | 仅用户手动勾选；切换分栏/切 Fast/关闭重开/运行结束自动撤销 | 服务端独立二次拦截，未授权调用恒为 0 |
| 版本历史与撤销 (`versionHistory`, `aiVersion`) | `MotionStudio.tsx` + `motionVersionState.ts` | 生成、实例化、Local Patch、手动保存版本、Undo | 单一版本栈同步至 `ProjectHeader`、`ProfessionalSidebar` 与 `MotionPlayer` |
| 刷新恢复 (`canvloom.motion.projectSnapshot.v1`) | `MotionStudio.tsx` 单次 `snapshotRestoredRef` 挂载恢复 | 仅校验白名单 `entryMode` (`free|template|pro`)、`activeT2TemplateId`、`scene`、`aiVersion`、`lastSavedAt` | 不恢复已撤权的图像授权，不恢复异构模板脏字段 |
| 播放/暂停/Seek/重播 (`playing`, `timeSec`) | `MotionPlayer.tsx`（单向 `postMessage` 至沙盒 `canvloom-runtime.js`） | `togglePlay`、`handleSeek`、`handleReplay` 与单一 `message` 监听器 | **无重复 `setInterval`/`rAF` 计时器**；4.5s 就绪看门狗在 effect cleanup 释放；`seek`/`play`/`replay` 按序投递消息，无状态竞争 |

---

## 四、M8 示例保护边界核验结果（`card-product-show.html`）

经核验：
- `motion-m8-quality-baseline` 仍严格指向 `95592a3403943779755f6af807ec2935e3f146df`。
- `frontend/public/motion/examples/generated/card-product-show.html` 的原始基线 SHA-256 为 `e420376099dfdd3aebf27942e123625a52b15bbcd84c56ee65174a54e1998e41`，**确实被冻结证据索引 `docs/motion-quality/Q0-artifacts.json` 与 `docs/motion-quality/Q0-workbench-regression.json` 直接引用**。
- **处理措施（严格遵守冻结边界）**：
  1. 已将 `frontend/public/motion/examples/generated/card-product-show.html` **完整还原为 `motion-m8-quality-baseline` 原始字节**（`git diff motion-m8-quality-baseline -- frontend/public/motion/examples/generated/card-product-show.html` 为空，未覆盖历史冻结文件）。
  2. 将维护者发现的 `.tag:nth-of-type(2)/(3)/(4)` → `(1)/(2)/(3)` 偏移修复保存为独立维护补丁：**[`docs/motion-quality/patches/card-product-show-tag-alignment.patch`](patches/card-product-show-tag-alignment.patch)**（对应修复后工作版本 SHA-256：`a699598e65cb3328e714541fd3e35d92f1c1be8f168aa14fe0a7d7f6fe943c04`），绝不将修改后的版本伪装为历史冻结文件。

---

## 五、P0 / P1 / P2 问题清单

- **P0 阻塞问题**：**0 项**（三大分栏均独立可用、模式切换保留项目、模板切换零残留、导出正常、双用户模板可用、默认策略保持 `Static Compatibility`、M8 冻结基线完好）。
- **P1 重要问题**：**0 项**（三栏无大段重复、实验能力默认折叠、专业创作转为 Edit-first、模板与风格分离、主操作按钮紧邻当前任务）。
- **P2 可选改进项**：
  1. 历史冻结示例 `card-product-show.html` 的「01 卖点一」偏移修复已存档为独立补丁 `docs/motion-quality/patches/card-product-show-tag-alignment.patch`，后续可在维护者明确批准升级示例版本（新路径或新版本副本）时启用。
  2. `frontend/dist` 主包体（`~1.1MB`）可在后续独立性能优化阶段按路由代码分割（当前不引入新依赖）。
  3. 双用户模板商业音乐仍为 `AUDIO_QUALITY_FAIL / ENGINEERING_ONLY`，需待后续提供可商用再分发真实音乐或接入商用音频模型。

---

## 六、Style DNA 独立产品工作流示例接入（`Canvloom 产品工作流`）

已将用户提供的《Canvloom Motion Studio 概念演示.html》作为独立可运行 live HTML 示例接入自由创作模式的 Style DNA 视觉基因区，未改动任何历史冻结 M8 示例：

- **独立 HTML 示例**：`frontend/public/motion/examples/generated/canvloom-motion-studio-concept.html`（LF SHA-256：`37bd1d71f719152e546301a77aa55a45a4cb990c8c0eb8bd7b08473bedcac076`），保留原始 33 秒时间线、五张任务卡片、聚合进入画布、节点逐个激活、SVG 贝塞尔连线、模型路由/任务中心/用量记录卡片、最终短片合成卡片及结束页；采用 Strict CSP（`connect-src 'none'`）与 `sandbox="allow-scripts"`，结束页按钮改为本地安全重播触发（预览全程 `0` 外部网络请求、不访问父页面 DOM）。
- **代表性 Chromium 实拍缩略图**：`frontend/public/motion/examples/thumbnails/canvloom-motion-studio-concept.png`（SHA-256：`d66c4a570bcbd34e9b6252ddd941550217fa53a97b422b84cefc1daee1f28352`）；四阶段实拍截图保存在本地忽略目录 `data/motion-quality/q8-style-canvloom-concept-20261231/screenshots/`（开场漂浮卡片、五卡聚合进入画布、节点连线、最终短片合成卡）。
- **Style DNA 注册与卡片产品化**：注册 `style-canvloom-product-workflow`（`frontend/src/features/motion/motionPresets.ts`）并通过 `SHOWCASE_PREVIEW_OVERRIDES`（`frontend/src/features/motion/motionExamples.ts`）加载，保持 `frontend/public/motion/examples/manifest.json` 严格维持 8 条 M8 冻结基线示例；用户界面仅呈现产品文案（`Canvloom 产品工作流`、`33s · 16:9`、`产品展示`、`工作流演示`、`使用此风格`），不暴露任何内部 ID、枚举或研发编号；点击后保留用户既有提示词、保持自由创作模式、不展开高级设置、`0` 付费调用。
- **统一 MotionPlayer 控制与 11 个稳定对象探针**：接入 `canvloom-runtime.js`，支持播放、暂停、继续、重播、进度条 Seek、真实 `33s` 时长回报以及 `canvloom-inspect-objects` 对 11 个稳定对象 ID（`obj-idea-input`、`obj-agent-breakdown`、`obj-keyframe-generation`、`obj-voice-generation`、`obj-video-generation`、`obj-storyboard-composition`、`obj-workspace-canvas`、`obj-model-routing`、`obj-task-center`、`obj-usage-record`、`obj-final-video`）的跨关键时间点探测。
- **冻结基线保护核验**：`frontend/public/motion/examples/generated/card-product-show.html` 与 `motion-m8-quality-baseline` 逐字节一致（SHA-256：`e420376099dfdd3aebf27942e123625a52b15bbcd84c56ee65174a54e1998e41`，`git diff` 为空）。
- **专项回归**：新增 `scripts/test_motion_style_canvloom_concept_e2e.py`（全项 `PASS`：`0` 控制台错误、`0` 外部请求、`0` 付费调用、6 关键时间点 11/11 对象探针有效、4 窗口尺寸响应式通过），同步更新 `scripts/test_motion_style_dna_ui.py`（15/15 `PASS`）。

---

## 七、最终验收结论与 Ready 判定

- **Motion Studio 信息架构重构与 Style DNA 新示例工程验收结论**：**`PASS`**
- **当前是否允许转 Ready**：**否（`NOT_READY` 供合并）** — PR `#51` 仍保持 `OPEN / DRAFT`，未转 Ready、未合并、未升版（`VERSION=0.5.0`）、未创建 Tag/Release，等待维护者与独立技术顾问完成最终复审。
