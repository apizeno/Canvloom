# Canvloom Motion Studio 左侧边栏与三大创作分栏信息架构重构报告

- **分支**：`antigravity/motion-q8-integration`（Draft PR `#51`，保持 `OPEN / DRAFT`）
- **产品版本**：`VERSION = 0.5.0`（未升级，未创建 Tag/Release）
- **默认策略**：`Static Compatibility`（Q3～Q7 实验能力继续默认关闭）
- **真实模型调用与新增费用**：文本 `0`、图像 `0`、视频 `0`、音频 `0`、外部供应商请求 `0`、新增费用 `0`
- **历史结论保护（严禁改写）**：
  - `Q8.4 = NOT_ACHIEVED`、`artisticQuality = NOT_PROVEN`、`commercialUsability = FAIL`
  - T5 双模板均分 `2.75/5`（`FAIL`）、T6-B0 原型均分 `1.61/5`（`FAIL`）
  - 双用户 HTML 模板程序化音频人工实听结论：**`AUDIO_QUALITY_FAIL / ENGINEERING_ONLY`**（2/5，非正式商业配乐）
  - `tpl-christmas-code-letter` 原始内嵌 OTF/MP3 保持 `license_unknown` 并排除出公开仓库

---

## 1. 新信息架构总览与组件树

本次重构直接基于既有 `MotionStudio.tsx` 与 `MotionPlayer.tsx` 进行模块化演进，**未建立第二套平行 Motion Studio**，共享交互状态由统一 Zustand Store [`motionStudioStore.ts`](../../frontend/src/features/motion/motionStudioStore.ts) 管理：

```text
MotionStudio (frontend/src/features/motion/MotionStudio.tsx)
├── Shared Store: motionStudioStore.ts (useMotionStudioStore + pure visibility/stage/audio helpers)
├── Left Sidebar (可折叠、桌面端拖拽调宽 280px–460px、窄屏抽屉)
│   ├── MotionModeTabs (ia/MotionModeTabs.tsx)              # 自由创作 / 模板创作 / 专业创作
│   ├── ProjectHeader (ia/ProjectHeader.tsx)                # 4.1 当前项目区 + 5 步工作流进度条
│   ├── Mode-Specific Task Area (4.2 当前任务区，严格按模式互斥渲染)
│   │   ├── Free Create: 导演指令 + 基础输出 + 预算档位 + [生成动效] + StyleSection + [从模板开始 →]
│   │   ├── Template Create: TemplateCategoryTabs + UserHtmlTemplatesPanel + 实验性模板 + 历史兼容配方
│   │   └── Pro Edit: ProfessionalSidebar (返回创作 / 镜头列表 / 对象属性 / 局部修改 / 应用修改 / 保存版本 / 撤销 / 导出 MP4 / 版本历史)
│   ├── AssetSection (ia/AssetSection.tsx)                  # 4.3 素材区（默认折叠，按模板槽位隔离）
│   ├── AudioStatusSection (ia/AudioStatusSection.tsx)      # 4.5 音频区（诚实标注 AUDIO_QUALITY_FAIL / ENGINEERING_ONLY 或静音占位）
│   └── AdvancedSettingsDrawer (ia/AdvancedSettingsDrawer.tsx) # 4.6 高级设置区（默认折叠：Q4/Q5/Q6/Q7/Three.js/Blender/QualityLoop/CSP/供应商与协议）
└── Right Stage & Timeline (MotionPlayer.tsx)
    ├── 精简顶部工具栏（项目名称、保存状态、画幅·时长、撤销、播放/暂停、导出 MP4、更多溢出菜单）
    ├── 视觉中心沙盒预览区（Strict CSP + sandbox="allow-scripts"）
    └── 底部时间轴与进度条
```

---

## 2. 三大创作分栏职责与防重复规则

| 分栏 | 定位 | 默认显示 | 默认隐藏 / 禁止混入 | 主操作按钮 |
|---|---|---|---|---|
| **自由创作** (`free`) | Prompt-first | 导演指令、通用 Logo/素材上传、画幅、时长、预算档位、模型入口、`StyleSection`（当前 + 3 个推荐风格 + 查看全部）、次级“从模板开始 →”入口 | 完整模板卡片库、Q4/Q5/Q6/Q7 开关、Three.js、Blender、供应商内部协议、QualityLoop 细节 | `生成动效`（紧邻表单下方，无需长滚动） |
| **模板创作** (`template`) | Template-first | 模板分类（全部 / 官方精品模板 / 用户模板 / 实验性模板 / 历史兼容模板）、模板卡片、模板字段表单、模板专属素材槽位、诚实音频与许可证状态 | 自由导演指令大文本框、通用 Style DNA 卡片、Q4～Q7 开关、Blender 配置、模型供应商选择 | `使用此模板`（紧邻模板卡片与字段表单） |
| **专业创作** (`pro`) | Edit-first | 次级 `← 返回创作`、镜头列表（点击 Seek）、对象列表与属性面板、局部修改（Local Patch）、版本历史、撤销 | 风格基因卡片、完整模板库、Q4～Q7 开关、供应商/协议选择、自由导演指令、巨大“AI 生成动效”按钮 | 主按钮 `应用修改`；次按钮 `保存版本`、`撤销`、`导出 MP4` |

### 模板、风格、Recipe、素材分类规则

- **风格 (`StyleSection`)**：仅改变视觉基因与色彩质感，不改变模板镜头结构；仅在自由创作中以紧凑 4 卡片形式展示，点击“查看全部”展开全部分类。
- **官方精品模板 (`official`)**：当前诚实显示空态说明（尚无通过人工盲评与商用音频验收的官方精品模板），不把失败实验模板标为精品。
- **用户模板 (`user`)**：`tpl-star-rain-newyear` 与 `tpl-christmas-code-letter`，明确标记 `用户模板 · 独立忠实适配 · 实验性入口`、`参数编辑: 支持 · 对象编辑: 部分`、`AUDIO_QUALITY_FAIL / ENGINEERING_ONLY`；Christmas 明确保留 `license_unknown`（原始 OTF/MP3 已排除、当前使用回退字体）提示。
- **实验性模板 (`experimental`)**：T5 历史原型模板仅在模板分类“全部/实验性模板”可见，不再出现在自由创作。
- **历史兼容模板 (`legacy`)**：Motion Recipes 归入“历史兼容模板”分类。
- **素材区 (`AssetSection`)**：默认折叠；不同模板仅暴露自身允许的素材槽位（如生日照片槽位仅对 `tpl-seaside-birthday-postcard` 可见，禁止跨模板混用 Logo 与生日照片）。

---

## 3. 工作流状态、顶部工具栏与响应式验证

- **工作流阶段进度条**：`ProjectHeader` 实时展示 `选择来源 → 填写内容 → 预览 → 编辑 → 导出`。
- **模式切换与刷新恢复**：跨模式切换保留当前项目状态（模板 ID、版本、画幅、时长、素材与音频计划）；`localStorage` (`canvloom.motion.projectSnapshot.v1`) 支持页面刷新后恢复项目状态；模板切换严格清空异构模板字段、旧音频绑定与付费图像授权。
- **顶部工具栏精简**：仅保留项目名称、保存状态、画幅·时长、撤销、播放/暂停、`导出 MP4` 与“更多”溢出菜单；技术参数与实验状态移入高级设置抽屉或“更多”菜单。
- **响应式与布局实测**（由 `scripts/test_motion_studio_ia_e2e.py` 自动验证）：
  - `1920×1080` (`wide`)：toolbar `1580px`，无溢出、预览居中
  - `1440×900` (`wide`)：toolbar `1100px`，无溢出、左侧可折叠与拖拽调宽
  - `1280×800` (`wide`)：toolbar `940px`，无溢出
  - `900×760` (`medium`/窄屏)：toolbar `560px`，无按钮裁切，高级设置保持折叠

---

## 4. 自动化测试与视觉回归证据（0 付费调用）

1. **前端单测**：`node scripts/test_motion_studio_ia.mjs` — `6/6 PASS`（覆盖三大分栏可见性矩阵、高级设置与素材区默认折叠、模式切换保留项目状态、工作流阶段推进、模板字段隔离与清理、`AUDIO_QUALITY_FAIL / ENGINEERING_ONLY` 与 `license_unknown` 诚实状态）。
2. **既有版本状态单测**：`node scripts/test_motion_version_state.mjs` — `PASS`。
3. **15 步真实浏览器 E2E + 响应式 + 8 张视觉回归截图**：`python scripts/test_motion_studio_ia_e2e.py` — `15/15 PASS`，截图保存于本地 `data/motion-quality/q8-studio-ia-refactor-20261231/screenshots/`（不入公开 Git，遵循仓规）：
   - `01_free_default.png`（自由创作默认状态）
   - `02_template_default.png`（模板创作默认状态）
   - `03_pro_default.png`（专业创作默认状态）
   - `04_advanced_expanded.png`（高级设置展开状态）
   - `05_star_rain_editing.png`（星雨迎新模板编辑状态）
   - `06_christmas_editing.png`（Christmas 模板编辑状态）
   - `07_pro_timeline.png`（专业时间轴状态）
   - `08_narrow_900px.png`（窄屏状态）
4. **既有 Studio 浏览器 E2E 回归**：`e2e_smoke.py`（含 `test_motion_style_dna_ui.py`）、`test_q6_m4_m6_e2e.py`、`test_q7_m5_m6_studio_ui_e2e.py`、`test_q8_m2_studio_ui_e2e.py`、`test_q8_m2_real_backend_e2e.py`、`test_motion_studio_user_html_templates_e2e.py` 均已完成覆盖审计与全量回归。

---

## 5. 既有 E2E 覆盖审计对照表（零强度下降核验）

| 脚本 | 修改前行为 | 重构后新 UI 路径与断言强度核验 | 结论 |
|---|---|---|---|
| `scripts/e2e_smoke.py` / `scripts/test_motion_style_dna_ui.py` | 默认直接展示全部 8 张 Style DNA 卡片及分类标签，底部按钮为最后一枚按钮 | 先断言自由创作默认紧凑风格区 `<= 4` 张卡片，再点击 `motion-style-view-all-btn` 展开全部 8 张卡片与分类标签，完整保留 2 列网格、分类筛选、24 卡片压测、深浅主题、滚动条、窄屏抽屉与 `motion-primary-generate-btn` 可见性断言 | **等价增强（未降强度）** |
| `scripts/test_motion_render_scenarios.py` | Scenario 18 直接在主边栏查找 `q4-creative-design-toggle` | 先点击默认折叠的 `motion-advanced-settings-toggle` 展开高级设置，再校验 `q4-creative-design-toggle` 默认关闭；其余 18 项渲染/生命周期/Q2/Q4 场景零改动 | **等价保留（未降强度）** |
| `scripts/test_q6_m4_m6_e2e.py` | 直接在主边栏展开 `q6-experimental-panel` | 先展开折叠的 `motion-advanced-settings-toggle` 再展开 `q6-experimental-panel`；Local Patch、多时间点沙盒探针验证、冲突/拒绝回滚、Undo、MP4 导出断言 100% 保留 | **等价增强（未降强度）** |
| `scripts/test_q7_m5_m6_studio_ui_e2e.py` | 直接在主边栏展开 `q7-experimental-panel` | 先断言 `q7-experimental-panel` 默认不在主视图暴露，再展开 `motion-advanced-settings-toggle` 核验 Q7 全部默认关闭、显式授权边界与 Blender 403/非管理员引导 | **更严格（新增默认隐藏断言）** |
| `scripts/test_q8_m2_studio_ui_e2e.py` | Pro 入口直接展示 Q7 与生成按钮；Template 入口直接展示 Recipe 与提示词框 | 完整保留并恢复全部旧断言：① Fast 模式切至 Pro 再切回不静默升级；② Fast + styleframe 不发送冲突参数；③ `imageModel` 禁止硬编码默认值；④ `reference_only` 与 `production_asset` 治理隔离；⑤ 关闭重开/切换入口/生成后自动撤销图像授权；⑥ 在 `模板创作 → 历史兼容模板` 路径下完整恢复 Recipe A→B 无残留、非空用户输入不被覆盖、`recipeId` 真实入参且 `authorizeImageGeneration=false` | **100% 覆盖恢复（未降强度）** |
| `scripts/test_q8_m2_real_backend_e2e.py` | Pro 入口直接点击 Q7 与底部生成按钮 | 展开 `motion-advanced-settings-toggle` 访问 Q7 并通过 `motion-primary-generate-btn` 执行 3 个真实后端场景（样稿视觉注入 0 生图、生产素材真实 iframe 加载 + FFprobe MP4 导出、BYOK 显式生图 1/1 + 未知费用不显示 `$0` + 自动撤权） | **等价保留（未降强度）** |
| `scripts/test_motion_studio_user_html_templates_e2e.py` | 校验双用户模板卡片与旧音频标签 `CONFIGURED_WITH_LICENSED_AUDIO` | 全部 15 步交互、跨模板隔离、Local Patch + Undo、9:16、暂停/重播、`license_unknown` 与 MP4 导出断言完整保留；仅将音频标签断言同步修正为诚实结论 `AUDIO_QUALITY_FAIL / ENGINEERING_ONLY` | **诚实口径对齐（未降强度）** |

---

## 6. 状态管理唯一权威来源审计

| 状态类别 | 唯一权威来源 | 同步/隔离规则 | 是否存在双写 |
|---|---|---|---|
| 当前创作分栏 (`entryMode`) | `useMotionStudioStore.entryMode` (`motionStudioStore.ts`) | 切换时调用 `revokeImageAuth()`，不清空项目状态 | **无双写** |
| 当前项目 UI 与持久化元信息 | `useMotionStudioStore` + `MotionStudio.tsx` (`scene` + `canvloom.motion.projectSnapshot.v1`) | 统一经 `markSaved` / `markDirty` 与 `persistProjectSnapshot` 同步，刷新恢复一致 | **无双写** |
| 当前模板 (`activeT2TemplateId`) | `MotionStudio.tsx`（单一 owner，向下透传 `activeTemplateId`） | 切换模板时由 `onSelectTemplate` 统一更新并触发跨模板清理 | **无双写** |
| 模板字段 (`starRain`, `christmas`) | `UserHtmlTemplatesPanel.tsx` + `userHtmlTemplatesState.ts` | 切换模板时经 `resetForeignUserTemplateState` 强制重置异构字段 | **无双写** |
| 素材绑定 (`logoAsset`, `birthdayPhotoAsset`, Q7 资产) | `MotionStudio.tsx` 既有资产状态 | 透传至 `AssetSection` 按模板槽位过滤显示 | **无双写** |
| 音频绑定 (`selectedAudioId`, `activeAudioPlan`) | `MotionStudio.tsx` 既有音频状态 | 透传至 `AssetSection`、`AudioStatusSection` 与 `MotionPlayer` | **无双写** |
| 付费图像授权状态 | 前端显式 opt-in + 后端权威执行门禁 | 切换分栏、切换 Fast、关闭重开、运行结束后自动撤销；后端独立二次门禁 | **无双写** |
| 版本历史与撤销 | `MotionStudio.tsx` + `motionVersionState.ts` | 单一版本栈透传至 `ProjectHeader`、`ProfessionalSidebar` 与 `MotionPlayer` | **无双写** |

