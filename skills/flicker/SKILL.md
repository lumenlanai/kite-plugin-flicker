---
name: flicker
description: Run a version's acceptance in Flicker - draft a plan, have the user confirm it, then collect and submit materials. Read this before writing anything.
---

# 巡枝使用规范

巡枝管一版产品的验收。三件事先记住：

1. **方案由用户本人确认，复核和定案也由用户在巡枝网页做。智能体只交材料，不交判定。** 你不能代替用户确认、复核或下结论。
2. **验收条目对应知更某条要求时，编号直接用那条要求的编号**（如 `C3`）。一条要求拆成几条验收条目时写 `C3.1`、`C3.2`。不对应任何要求的另起编号，不要硬套。编号里不要用 `/`。
3. **质量红线要两名不同的复核者才能通过。** 起草方案前先问用户有没有第二名复核者，没有就不要标红线。

先用 `flicker_list_projects` 看有哪些项目，其余工具都带上它返回的 `project`。

## 一版验收从头到尾

| 步 | 做什么 | 工具 | 要点 | 要用户决定？ |
|---|---|---|---|---|
| 1 | 看现状 | `flicker_get_briefing` | 按返回的 `nextSteps` 走 | 否 |
| 2 | 建版本 | `flicker_open_version` | 版本号取项目自己的事实（标签、发布号）；同名返回已有的 | 否 |
| 3 | 起草方案 | `flicker_draft_plan` | 每条写 `id`、`statement`、`ownership`、`redline`、`verifyStage`、`rationale` | 否 |
| 4 | 自查 | `flicker_get_plan` | 核对条目与 `digest` | 否 |
| 5 | 请用户确认 | `flicker_request_plan_confirmation` | 带 `planId` 和 `expectedDigest` | **是**：用户在云鸢「等你决定」或巡枝网页答复 |
| 6 | 读回结论 | `flicker_get_plan_confirmation` | 隔一分钟以上再读；`rejected` 就按用户意思回第 3 步 | — |
| 7 | 开轮 | `flicker_start_round` | `buildDigest` 加 `sourceCommit`（完整提交号） | 否 |
| 8 | 交材料 | `flicker_get_checklist` 领单，再 `flicker_begin_upload` → PUT 上传 → `flicker_commit_upload` → `flicker_submit_evidence` | 支持 PNG、JPEG、WebP、MP4 和纯文本，单份 ≤20 MB；材料里不要带密钥 | 否 |
| 9 | 读轮次 | `flicker_get_round` | 不传 `runId` 读当前这一轮；材料交齐后请用户到巡枝网页复核、定案 | **是** |
| 10 | 更正方案 | 第 3 到 6 步再走一遍 | 按旧方案进行中的轮次会结束，按新方案重开 | **是** |

其他工具：`flicker_list_plans`、`flicker_list_rounds` 看历史；`flicker_list_plan_confirmations` 看哪些方案在等用户；`flicker_withdraw_plan_confirmation` 撤回还没答复的请求；`flicker_discard_plan_draft` 丢弃草稿；`flicker_register_runbook` 把上传好的发布脚本登记成不可改的版本。

## 容易走错的地方

- 有待确认的方案时不要重新起草，读确认结果。
- 用户确认之前开不了轮（`plan_not_effective`）。
- 同一个构建只开一轮；已经有结论的要重验，换一个构建标识。
- 已确认的方案不能改，更正是再起草一份、再请用户确认。
- `plan.basisChanged=true` 表示这一轮依据的标准已经更新，要拿通过结论得按新方案重开。
- 除了起草方案时提议 `redline`，任何工具的任何一层都不接受 `status`、`verdict`、`conclusion`、`severity`、`approved` 这类判定字段（`field_not_writable`）。表里没有的字段也会被拒绝（`unknown_field`）。

## 项目

- 鹿灯里已经有的项目用 `flicker_import_project` 导入，确实没有才用 `flicker_create_project`。
- 要和其他产品对应同一个项目，只认返回里的 `deerlightProjectId`，不要按名称猜。
- 删除项目请到巡枝网页里做。

## 常见错误

| 错误 | 下一步 |
|---|---|
| `plan_changed` | 重读方案，带新的 `digest` 再发起 |
| `plan_unchanged` | 与生效版相同，不必确认 |
| `plan_confirmation_pending` | 读确认结果，不要重起草 |
| `plan_upstream_owned` | 判据来自上游，到上游去改 |
| `confirmation_closed` | 读回结果，要再确认就重新发起 |
| `round_already_concluded` | 读那一轮结论；要重验换构建标识 |
| `name_conflict` / `deerlight_project_occupied` | 用已有的项目 |
| `out_of_scope` | 当前账号无权访问，请用户确认账号 |
| `project_busy` | 稍等再试 |
