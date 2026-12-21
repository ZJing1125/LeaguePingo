# 工程规范维护

从[根规则](../AGENTS.md)按路径进入。目录内规则只写本领域长期约束，跨目录任务同时核对两侧。规则与实现冲突时先区分用户目标、实际行为和历史证据，修正过期说明，未验证的差异登记为待办。不要为了满足旧描述改变产品。

| 内容 | 维护位置 | 检查方法 |
| --- | --- | --- |
| 工具链和依赖 | go.mod、各包锁文件 | 工作流的最低版本、锁文件安装和质量检查 |
| 设计取舍与重审条件 | [架构决策](decisions/README.md) | 关联专题、测试、验收范围 |
| 流程和安全不变量 | 脚本、实现、针对性测试 | 允许正常路径并拒绝破坏约束的变体 |
| 当前行为与使用方法 | docs 对应专题 | 与代码和测试一起更新 |
| 问题复现与当时结果 | [修复记录](../BUGFIX_LOG.md) | 注明提交、主机、未覆盖项 |
| 产品目标与验收 | 开发工作树的 `collab/PRODUCT_INTENT.md` 和 `collab/ACCEPTANCE_CRITERIA.md` | 先复核工程链路，再按典型、对照、反例和失效场景独立复核玩家体验 |
| 进度与技术债 | `collab/plans/35-review-actions.md` 的当前表同步至协作首页，技术债见 `collab/TECH_DEBT.md` | `node scripts/check-handoff.mjs` 只检查结构一致性，证据仍由复核人核对 |

修改规则时运行 [测试指南](TESTING.md)中的治理检查。新增领域文件时同时更新根索引和 scripts/workflow.mjs 中的领域清单。入口检查处理本仓库的相对 Markdown 文件链接，不验证远程网页、锚点或自然语言含义。构建顺序、受管清理、用户验收后回退轮转仍由工作流及产物测试验证。源归档不依赖 collab 或本机配置。

## 旧规则追溯

[迁移前完整原文](https://github.com/ZJing1125/LeaguePingo/blob/30d1b18df4d756e674e47324a96535eb7a4b1b1c/AGENTS.md)可在有历史的克隆用 `git show 30d1b18:AGENTS.md` 查阅。下表按原文件行号定位历史约束，旧版本、样本结果与已替代方案不作为当前指令。遇到相同问题时结合 BUGFIX_LOG 对应编号和现行回归用例。

| 原行号 | 当前入口 |
| --- | --- |
| 1–34、214–219、247–258 | 根规则、主机约定、[静态检查](STATIC_ANALYSIS.md) |
| 37–56 | [候选保留](CANDIDATE_RETENTION.md)、[迁移](SETTINGS_MIGRATION.md)、[更新](ELECTRON_UPDATES.md) |
| 58–74 | Electron 与局内规则、[默认安装](INSTALLATION.md) |
| 76–102 | [评级](PLAYER_RATINGS.md)、[统计](SCOUTING.md)、[响应策略](DATA_RESPONSE.md) |
| 104–124 | 前端规则、[可访问性](ACCESSIBILITY.md)、[依赖](DEPENDENCIES.md)、[证书核验](LCU_TLS.md) |
| 126–165 | Go 规则、[数据恢复](DATA_RECOVERY.md)、[自动接受](AUTO_ACCEPT.md)、[赛后](POST_GAME.md)、[快捷键](HOLD_INPUT.md) |
| 167–193 | [攻略](HERO_GUIDES.md)、[组队](PREMADE_GROUPS.md)、[玩家分析](PLAYER_ANALYSIS.md) |
| 195–212 | [侧栏](COMPANION.md)、[取数](SCOUT_PIPELINE.md)、前端规则 |
| 221–246 | 构建规则、[图标](APP_ICON.md)、[云交付](CLOUD_BUILDS.md)、[官网](WEBSITE.md) |
