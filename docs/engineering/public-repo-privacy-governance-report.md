# Canvloom 公开仓库隐私治理与研发文档整改报告

- **审计与整改日期**：2026-12-29
- **审计范围**：
  - `main` 基线（`483447d94f1366b0f562b9320a51356c3ba63eba`，498 个受跟踪文件）
  - Draft PR `#51`（`antigravity/motion-q8-integration`，580 个受跟踪文件）
  - Git 历史及测试/评测脚本
- **本专项付费模型调用**：文本 `0` 次 / 图像 `0` 次 / 音频 `0` 次 / 费用 `0`

---

## 一、审计结果统计（严格脱敏，不回显完整私人标识符）

| 敏感级别 | `main` 发现数 | PR `#51` 整改前 | PR `#51` 整改后 | 核查结论 |
| --- | ---: | ---: | ---: | --- |
| **P0（真实凭证/密钥）** | **0**（4 处为单元测试假密钥夹具） | **0**（5 处为单元测试假密钥夹具） | **0** | **未发现任何真实 API Key、Token、私钥或凭证泄露，无需凭证轮换** |
| **P1（私人供应商/渠道/模型 UUID 与私人路径）** | **29**（16 `prov_*` + 12 `chan_*` + 1 `mdl_*`） | **36**（19 `prov_*` + 13 `chan_*` + 4 `mdl_*`） | **0** | **当前工作树与 PR `#51` 全部清理完毕（0 残留）** |
| **P1（私有 Base URL / Windows 用户路径 / 跟踪数据库）** | 0 | 0 | 0 | 无违规文件 |

---

## 二、原始证据保护与私人目录隔离

1. 脱敏前已对全部 12 个受影响文件在未跟踪本地目录 `.local/private-archive/20261229-privacy-remediation/` 建立只读备份，并生成原始 SHA-256 清单 `original_sha256_manifest.json`，确保原始记录可完整恢复。
2. 已在 `.gitignore` 中永久隔离 `.local/`、`docs/private/`、`data/private/`。
3. **历史冻结结论零篡改**：全部 Q0～Q8 历史评分、有效/失败样本数、`unknown` 费用标记、8 个 M8 示例与 `motion-m8-quality-baseline`（`95592a3403943779755f6af807ec2935e3f146df`）均完整保留。
4. **品牌与赞助合规保留**：`README.md` 顶部 `api-zeno` 双语赞助区、官网链接、Canvloom Logo 与 `LICENSE` 版权声明均原样保留。

---

## 三、修改文件清单

- **脱敏公开评测文档（9 份）**：
  - `docs/motion-quality/Q2-quality-loop-report.md`
  - `docs/motion-quality/Q5-final-g1-eval-prep.md`
  - `docs/motion-quality/Q5-model-comparison-live-eval-report.md`
  - `docs/motion-quality/Q5-model-eval-prep.md`
  - `docs/motion-quality/Q7-M7-live-quality-evaluation-report.md`
  - `docs/motion-quality/Q7-S03-native-styleframe-live-reuse-report.md`
  - `docs/motion-quality/Q7-live-smoke-execution-report.md`
  - `docs/motion-quality/Q7-live-smoke-preparation-plan.md`
  - `docs/motion-quality/Q8-T4-eval-manifest.json`
- **移除硬编码 UUID 的评测脚本（3 份）**：
  - `scripts/run_q5_model_eval_batch.py`（改为必填 CLI 参数与零占位示例）
  - `scripts/run_q5_round2_ablation_batch.py`（改为环境变量 `CANVLOOM_EVAL_PROVIDER_ID` / `CANVLOOM_EVAL_CHANNEL_ID` 或显式参数，缺失时 fail-closed）
  - `scripts/run_q7_m7_live_eval.py`（同上，移除硬编码默认 UUID）
- **新增长期提交防护与 CI 门禁**：
  - `scripts/check_public_repo_hygiene.py`（零外部依赖、绝不打印密钥原文、支持 `--extra-file` 校验 PR 正文）
  - `scripts/test_public_repo_hygiene.py`（正负向单测：6/6 泄露拦截，0 误报）
  - `.github/workflows/ci.yml`（接入现有 `engineering-docs` CI Job）
- **永久规范持久化**：
  - `AGENTS.md`、`CONTRIBUTING.md`、`docs/development-status.md`、`docs/engineering/agent-handoff.md`、`.gitignore`

---

## 四、Git 历史状态与维护者决策事项

- **当前 PR `#51` 工作树**：P0 = `0`，P1 = `0`。
- **`main` 分支现状**：上述 29 处 P1 UUID 目前仍存在于 `main` 当前 HEAD，待维护者审阅并合并 PR `#51` 后即可在 `main` 消除。
- **Git 历史提交**：历史提交中仍可追溯已脱敏的数据库内部 UUID（非真实凭证、无账户直接访问风险）。本轮严格遵守“禁止擅自重写历史或强推”纪律，未执行历史重写；由于确认 **0 处真实凭证泄露**，当前无需紧急密钥轮换或破坏性历史重写。
