# LeaguePingo 重构复核与实施路线

2026-12-13，复核基线 dev e2de35f。目标仍是低干扰、低占用的局内辅助，兼顾排位和海克斯大乱斗。沿用 Electron、Vue 3、TypeScript 与 Go Sidecar。Tailwind 属于规划。以下施工顺序为建议，未批准改动默认分发、最终视觉或上线新能力。

> 本文保留迁移阶段的历史建议。接手开发请先看[协作首页](../README.md)和 [35 清单](35-review-actions.md#先做什么)。

## 三条基线

- **代码**。e2de35f 与 4fc63f6 在 collab 以外无差异。[CI 49017871520](https://github.com/ZJing1125/LeaguePingo/actions/runs/49017871520) 六项成功，含 Windows verify and build。
- **公开下载**。核对[发布任务](https://github.com/ZJing1125/LeaguePingo/actions/runs/49017871520/job/150777314784)发现 19:59:31 UTC 显式记录 “Build is no longer current dev; publication skipped”。[发布脚本](../../scripts/publish-release.mjs)有当前提交保护。[Release](https://github.com/ZJing1125/LeaguePingo/releases/tag/v0.2.0-dev.gafcd3bb8) 六附件、[官网清单](https://lolpingo.top/downloads.json) preview 和[首页](https://lolpingo.top/)均指向 afcd3bb8，仍是 Wails。没有复核这批 COS 文件哈希。后续增加的基准工具和区间末等级不能计入该版本。今后在产品 CI 发布阶段结束前避免推进 dev，含仅改 collab 的提交。发布后核对实际标签和官网目标。
- **实机**。沿用[验收看板](../README.md)的 16.23 训练营记录。此轮没有新增游戏电脑证据。跨版本、国服正常对局及海克斯仍待验证。不要用 CI 或布局测试替代。

## 迁移盘点

| 层 | 已接通或验证 | 仍缺的闭环 |
| --- | --- | --- |
| P0 Go 服务 | [Sidecar](../../cmd/sidecar)、appcore、RPC、会话鉴权和父进程退出已有实现 | 在目标电脑重跑握手、拒绝非法请求、父进程退出和配置互斥，核对业务嵌套数据 |
| P1 局内引擎 | [指标](../../internal/livegame/timeline.go)已有匿名十席、两个区间与末等级。基础出装和补差价进入候选，内嵌装备表 16.24.1 | MeasurementsFor 目前仅测试调用。生产计时未放行，事件归属不足，排位样本及海克斯数据缺口见[证据复核](21-route-evidence.md) |
| P2 宿主 | [窗口控制](../../electron/src/desktopController.ts)支持穿透、显式交互和焦点管理。Electron 45.5.0 | 多客户端选择、权限冲突处理、显示模式、Snap、多屏 DPI、实战帧时间 |
| P3 前端 | Vue 主窗与辅助入口、[订阅](../../frontend/src/composables/useLiveGame.ts)与[快览条](../../frontend/src/components/LiveGameBar.vue)已有实现 | 十人真实组件仍需验证裁切、可读性与视觉。布局编辑、语音、核心分析均未正式交付 |
| P4 候选交付 | 已有 NSIS、缓存回收与轮转、设置显式迁移、受限下载与回环重建证据 | [安装标记](../../electron/scripts/installer-policy.cjs)仅 AppId 和 Commit。缺逐文件回执、首启迁移交互、升级回滚和公开来源认证。四个更新入口继续降级 |

## 建议执行顺序与完成条件

1. **先做真实 Vue 快览的离线验收页**。复用现有组件和模拟桥，先复现旧竖卡裁切。以 320 像素窄窗及现有预设为起点，覆盖长中文名、双方十席、浅深色、缩放、空数据和断流。分别跑排位与海克斯，后者隐藏峡谷专属内容。检查内容溢出、关键数据遮挡、代次切换、离局清空、隐藏时停止更新及减少动效。保留同场景对比图供评审。沿用[布局方向](13-layout.html)和[战斗免打扰](11-combat-evidence.md)，不新增战斗弹窗、抢焦点或自动播报。视觉方案评审后再确定样式和 Tailwind 引入范围。
2. **补宿主稳定性**。以第一批页面回归验证 HUD 越权、缓存与重连，补 T02 嵌套字段和 T03 真实桥接。多开客户端绑定变化必须废止旧授权。普通权限与提权冲突独立记录，保留明确的失败反馈。按[技术债](../TECH_DEBT.md)分批修复，避免把依赖升级和视觉变更混在同一批。
3. **完成候选安装身份与回退**。按[升级事务](04-upgrade-transaction.md)首先产出有版本的逐文件回执，测试缺项、改写、未知文件、旧格式和链接均拒绝覆盖。再做独立载荷、迁移预览、正常退出、同卷交换、健康检查、断电恢复。必须有两版实际安装回退证据，验证原设置与未知文件未受损，才评估接通更新入口。
4. **并行研究，不占用主窗或发版路径**。离线匿名回放先验证事件归属、重复与过期。对同一组可见数据构造不同取胜过程，无法区分就保留未知。五马只作开局预期，晋升遵循[至少一种可信途径](20-carry.md)。排位韩服基准、国服海克斯分开。语音按类别配置，样音后选。按[政策清单](22-compliance.md)分版本核对读写接口、展示和分发。没有明确依据时不接入实时核心判断或自动指挥。
5. **实机与切换**。有条件即补 G1 首次右键和真实团战、G2 多屏缩放与切换、G3 同机同场景关闭助手和启用 HUD 对照、G4 国服字段覆盖。G3 同时记录进程树 CPU、内存、GPU、P99 帧时间和 1% Low，保留游戏版本、硬件、画质、分辨率和样本时长。性能预算待取得基线后讨论。四项通过后仍需核对发布授权、签名、升级恢复和用户切换决定。此前保留 Wails 与兼容入口，不改 main。

## 本轮复测范围

Linux，Go 1.26.12，Node 24.19.0。以下均通过，Electron 跳过一项 Windows 原生轮转。

- `go test -race -count=1 ./internal/{appcore,rpc,livegame,liveprobe,baseline,candidatefiles,candidateupdate,settingsmigration,profilelease} ./cmd/sidecar`，10 包。
- `npm --prefix electron test`，65 通过，1 跳过。此项包含宿主编译。
- `npm --prefix frontend run test:unit`，16 文件 80 项。
- `CHROMIUM_PATH=/usr/bin/chromium node collab/plans/13-layout-check.mjs`，81 种预设及交互检查，范围只含静态原型。

当前云机无 bin 目录。严格产物审计拒绝交付，audit --allow-empty 确认没有当前版或留存程序。未构建或发布新安装包。
