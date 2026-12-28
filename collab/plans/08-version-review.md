# 游戏数据更新专项试跑

2026-12-12 · dev bdea5f3 · Linux，Node 24.19.0，Go 1.26.12。仅使用临时副本。没有改产品资源、客户端、工作流或远端分发配置。

## 核对结果

- [Data Dragon 版本](https://ddragon.leagueoflegends.com/api/versions.json) 首项 16.24.1，与上一轮腾讯英雄表 16.24 同补丁。两者只用于发现候选，不能代替本局补丁。
- 旧版生成结果与仓库 internal/livegame/items.json 逐字节一致。16.23.1 与 16.24.1 都有 863 个物品 ID，已提取的物品对象差异为零，含价格、上下游配方、地图和购买限制。英雄映射均为 173 条。
- [旧原文](https://ddragon.leagueoflegends.com/cdn/16.23.1/data/zh_CN/item.json) 与 [新原文](https://ddragon.leagueoflegends.com/cdn/16.24.1/data/zh_CN/item.json) 的 data 对象中，仅 6662 和 226662 两条冰脉护手的 description 变化，包含技能急速 15 → 20。stats 无变化。该结论仅指源文本。价格表不可作为效果知识库，装备理由需单独复核描述差异。
- 新物品源 SHA-256 为 aa5ee972edc2e097fd6457ebfdffaba5bb82d407fc9339f53362b3386dec5f7a，英雄源为 c47e02b044da40345fe32c66333c1784fc0c6a7ac95e114a70ef732f3ee9f540。
- 前端图集独立比较 16.20.1 → 16.24.1。870 → 863，减少 550001–550007，无新增 ID。共有项中 286 项坐标或图集引用变化，16 张图集有 6 张元数据不同。英雄和技能索引相同。保留旧索引与旧图集配套使用，切换前核查历史战绩缺图回退，不单独覆盖坐标文件。
- 隔离的 Go 副本只换表后 5 个测试失败，含固定版本来源断言和旧攻略场景。仅在测试副本将 16.24 错版样例移至 16.25，再把 16.23 正常样例移至 16.24，目标包竞态测试通过。未证明线上攻略同版本可用，也未验证 Windows 实际购买。

## 复现步骤

在空临时目录下解出 git archive bdea5f3 internal scripts go.mod go.sum，创建 frontend/src/assets/game。以下命令会写文件，只在临时副本运行。

1. 复制初始 items.json，在副本依次执行 node scripts/live-item-catalog.mjs 16.23.1 和 16.24.1，每次保留结果。先比旧文件字节，再按 ID 比 items 对象。分别下载两个 source 并验证 sourceSha256，再比较原始 data 全字段。
2. 用 node scripts/sync-game-assets.mjs 16.24.1 生成临时图集，和基线 frontend/src/assets/game/catalog.json 按 ID 对比 items、champions、spells 及 sheets。
3. 运行 go test ./internal/livegame 记录旧夹具失败。按上述顺序替换 internal/livegame/builds_test.go 副本中的版本后运行 go test -race -count=1 ./internal/livegame。

## 建议顺序，尚未实施

1. 先处理现有内嵌表。internal/livegame/recipes.go 使用 go:embed，现阶段换表仍需重新构建。正向测试从独立批准的版本与来源清单取值，错版夹具独立构造，保留旧版回归。不得只改版本号。用同版攻略、错版攻略、错版客户端、缺配方和重复组件覆盖差价路径。
2. 建议先做只读更新检查，分别报告原文、价格配方、图集、攻略与强化规则差异。源失败、哈希异常、缺组件、映射冲突时保留上一份完整数据。旧表与当前局不兼容时继续隐藏相关结论。不得因价格一致延用旧机制文案。
3. 独立下载另行评审。按补丁与模式绑定清单、签名和资源哈希，局外暂存并验证，完整切换且可回退，局中固定版本。增强数据与客户端升级分开。暂不新增 COS 发布任务或签名依赖。国服排位和娱乐模式分别验收。
