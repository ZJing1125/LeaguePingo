# D4 · 四种取胜途径的证据复核

2026-12-13，dev 8cfcfd7。核查公开材料、仓库及匿名合成输入。未连接国服客户端，未申请授权，未实测竞品。沿用[核心资格](20-carry.md)。当前能验证部分事件参与，四条途径都缺乏自动确认的充分依据。

## 局内展示单独审查

[Riot LoL 开发者政策](https://developer.riotgames.com/docs/lol)列出赛前已知静态资料叠加示例，拒绝提供玩家此前未知的本局特定信息或替玩家决定行动，禁止展示强化胜率。面向玩家的产品需要注册并更新说明，LCU 端点用途也需申报。[通用政策](https://developer.riotgames.com/policies/general)强调保留玩家选择。[第三方应用说明](https://support.riotgames.com/en-us/riot/events/third-party-applications)明确列出 “Drawing conclusions for you during gameplay” 风险。

自动认定双方核心、威胁排序、语音指挥集火有明显风险。手动呼出也不能消除内容风险。建议先用离线回放研究，局内仅评估赛前静态资料及可见事实的展示范围。未查明本项目在 Riot 的登记、具体功能许可或腾讯国服适用要求，不能据此承诺合规或一概认定违规。海克斯单独核对，不能套用峡谷样本。

## 公开字段与实际代码

[Riot 2999 文档](https://developer.riotgames.com/docs/lol#game-client-api)的 playerlist 示例有位置、等级、物品和战绩。position 示例为 MIDDLE，不能当成地图坐标。[事件样例](https://static.developer.riotgames.com/docs/lol/liveclientdata_events.json)中六类事件共七条，均有 KillerName 和 Assisters。四条 Stolen 为字符串，不能把非空字符串当真。全部 15 条共用一个编号和时间组合，无法验证去重、延迟、事件完整性或跨团战独立性。样例不保证当期国服可用。

[Event](../../internal/livegame/raw_types.go)只保留编号、事件名和时间。[反例测试](../../internal/livegame/assessment_test.go)证明更换击杀方后事件相同。[SeatChanges](../../internal/livegame/metrics.go)已有十席区间战绩、参团、等级与装备净变化。仓库中 MeasurementsFor 当前只见测试调用。早期[字段记录](07-live-data.md)中未保留十席等级的结论已过时。不能把原始接口能力当作产品已接入能力。

| 途径 | 可研究的个人证据 | 无法据此断言 |
| --- | --- | --- |
| 团战终结 | ChampionKill 的参与者、受害者与时序，核对区间战绩 | 击杀集中发生就是同一场团战，或最后一击者承担主要输出 |
| 单带牵制 | TurretKilled、InhibKilled 的建筑和参与者 | 无助攻就代表单带，或迫使几人回防 |
| 资源掌控 | DragonKill、HeraldKill、BaronKill 的参与和争夺结果 | 资源归功于打野、谁组织争夺、是否转化为胜势 |
| 机会创造 | 多次独立击杀参与及后续目标事件 | 连续助攻就证明先手开团、关键控制或保护 |

建议先验证击杀和资源参与，再验证建筑。机会创造暂保留未知。只在同局同代、队伍一致、唯一映射时临时转换匿名席位，不留原名、原始响应或可跨局关联的标识。摘要事件不叠加。无法映射、断流、旧代或来源冲突时撤回当前归属，不判玩家能力下降。过去参与只作历史事实，连续轮询不能刷新证据年龄。当前阶段切换时重算适用性。有效秒数需有时间戳的真实样本校准，现阶段不填默认值。

## 版本、基准与同类产品

- [Data Dragon](https://ddragon.leagueoflegends.com/api/versions.json)本次首项与本地装备表均为 16.24.1。仍需匹配实际游戏补丁。[凯尔说明](https://ddragon.leagueoflegends.com/cdn/16.24.1/data/zh_CN/champion/Kayle.json)涉及等级及技能点。[CommunityDragon](https://raw.communitydragon.org/16.24/game/data/characters/kayle/kayle.bin.json)的 1、6、11、16 与[现有参数读取](../../internal/baseline/mechanics.go)对应。单英雄节点无法给出阵容克制或强势期权重。
- [Match-V5](https://developer.riotgames.com/apis#match-v5)的[社区结构镜像](https://www.mingweisamuel.com/riotapi-schema/openapi-3.0.0.min.json)列出 ParticipantFrameDto 的 totalGold、damageStats、position 等。可研究有授权的韩服排位赛后样本，按补丁、位置、阶段分层，保留未形成胜势的反例。只用观察点以前的数据做输入，赛后字段单独用于验证。详见[基准取样](09-d4-sources.md)。国服海克斯仍缺已核实的独立来源。
- [Mobalytics](https://mobalytics.gg/lol/glp/app-download)介绍强势期、经济领先、野怪计时和赛后关键片段。[Porofessor](https://www.overwolf.com/app/trebonius-porofessor.gg)介绍资源计时及赛后伤害等分析。可参考局内与复盘分工。公开介绍未给出可复现的核心判定算法、国服精度或本项目授权。

## 验证与下一步

运行 `python3 collab/plans/21-route-check.py`。可追加从上述 Riot 事件链接原样下载的公开样例文件路径，脚本先校验摘要，仅输出字段统计。五项合成检查覆盖六类事件、归属歧义、缺失、过期及摘要排除。模拟名单按两队各五席预排，时效与代次由夹具指定。没有实测识别率。

下一步建议做离线匿名回放，分别统计事件覆盖率、唯一归属率、重复率、断流后旧证据残留及误归属。对比同一组可见事实背后的不同取胜经过。无法区分时保持未知，不借五马或英雄定位补齐。真实国服样本及产品政策确认独立跟踪。
