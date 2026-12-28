# 36 · 局内分析数据源审计

审查基线 [dev · b2c3724](https://github.com/ZJing1125/LeaguePingo/tree/b2c3724)。任务对应 [35 / R1](35-review-actions.md#r1-局内分析引擎)。基线阶段只做离线核对和验证设计，未访问用户客户端、SGP 会话或真实结算响应，未改变请求、界面、评分、采样器和交付范围。

**基线建议先修赛后事件判读，再研究实时分路补充。** 例如同一分钟上下路各发生击杀，当前快览应保留不确定性。赛后如果两条击杀都带有效坐标，就能复查是否发生了错误合并。仅有总伤害、末击、胜负或一分钟一次的玩家位置都无法给出同等证据。赛后补充与当时玩家看到的判断分开保存。

### 审计后工程进展（BUG-0257）

下方第 1–4 节记录 b2c3724 的观察。现已完成第 5 节前两项的代码和合成反例，另完成两条赛后来源之间的逐事件对照。

- [赛后分源核验](../../docs/internal/PLAYER_DATA_AUDIT.md)分别检查 LCU 与 SGP 同源名单、12 项贡献字段、三类事件坐标、归属、助攻列表与交集。排位有效助攻编号只在 Go 后端保留。复验脚本现检查单有坐标或单有参与者均不足，两项齐全且归属成立才可做空间对照。
- [本人分路对照](../../internal/livegame/role_coverage.go)只做本局匿名计数，不改变建议、开局评分或快览。16.24 / 440 原档复算双方完整五路仍为 88/88 和 1882/1882，无法据此计算与 LCU 的一致率。
- 两份赛后响应按毫秒、事件类型与受害者唯一配对。此项无法验证 2999 与赛后时钟是否对齐。第 3 项的击杀配对已加入离线反例，尚需独立判读。两份旧档不能强行关联。无实机赛后样本，未更改实时评分、采样器与请求预算。

## 1. 2999 现有响应还能提供什么

[Riot 的 Live Client Data 文档](https://developer.riotgames.com/docs/lol#game-client-api_live-client-data-api)明确各细分端点提供总响应的子集。继续只读 [allgamedata](../../internal/livegame/client.go)，不增加轮询。以下“文档列出”仅指公开契约，无法替代当前国服版本观测。采集白名单以外的字段无法从旧归档恢复。

| 信息 | 产品代码、现场证据 | 可用结论与限制 |
|---|---|---|
| 时钟、地图、模式、本人金币、背包 | [解码](../../internal/livegame/inventory.go)已读取。两份归档有覆盖 | 当前可做阶段和所持装备分析。金币不等于本局累计经济，空背包也可能是有效数组 |
| 十席等级、KDA、CS | [统计](../../internal/livegame/metrics.go)使用可比较窗口。两份归档有覆盖 | 助攻补记不能计入新参与。不能从粗粒度 CS 反推刷野路线或实时经济 |
| 击杀参与、建筑和史诗资源 | [排位解析](../../internal/livegame/kill_events.go)在响应内匹配别名。中途局 78/78 次击杀匹配，十席计数一致 11/15 窗 | 可确认部分团战后转化。末击者未知不分配给个人。探针另读部分目标细节，生产[计时规则表](../../internal/livegame/rules.go)仍为空 |
| allPlayers[].position | [探针](../../internal/liveprobe/players.go)记录枚举，BUG-0263 产品读取位置用于版本统计配对。[本人职责](../../internal/livegame/opening_binding.go)取已核实的客户端名单 | 两局可用作分路一致性研究。该字段为 MIDDLE 等角色，绝非小地图坐标，也不证明实际换线 |
| activePlayer.championStats 中的生命、资源、抗性、攻击力等 | 官方列出，[产品本人结构](../../internal/livegame/raw_types.go)和现有 Schema 4 均未保存这些属性 | 可研究本人状态及出装解释。属性面板没有逐次伤害来源。血量稳定不能确认脱战 |
| isDead、respawnTimer | 官方列出，现有归档无法验证 | 只研究本人状态矛盾及撤回。不能据此自动弹出详情，参考[战斗边界](11-combat-evidence.md) |
| abilities、fullRunes、runes、summonerSpells、wardScore | 文档列出，当前排位实时分析未消费。LCU 选人配置是另一来源 | 可校验本人配置及技能等级。技能配置不能用作敌方冷却，视野分不能证明实时可见范围 |

### 16.24 / 440 两份 Schema 4 的实际覆盖

只统计通过 [ReplayMatch](../../internal/liveprobe/replay.go) 完整性检查的既有脱敏文件。两份分别复算，旧 Schema 3 和未关联的现场快照排除。补丁和队列由采集时声明，地图 11 与 CLASSIC 由回放器校验。

| 分母和口径 | 重开 | 中途启动 |
|---|---:|---:|
| 成功帧 / 尝试，尾段失败 | 88/111，23 | 1882/1905，23 |
| 十席、本人唯一、金币可读、事件列表可读，各自通过帧数 | 各 88/88 | 各 1882/1882 |
| 双方均有完整五路 / 成功帧 | 88/88 | 1882/1882 |
| 两队分路与首个完整帧一致 / 完整帧 | 88/88 | 1882/1882 |
| 等级、完整 KDA、装备数组、CS，各自可读席次 | 各 880/880 | 各 18820/18820 |
| 非零 CS 席次，其中非 10 的倍数 | 0，无法评估精度 | 17925，其中 0 |

每个成功帧中的每个席位计一次，重复快照会重复计数。按队伍和英雄匹配，允许两边有相同英雄，拒绝同侧同英雄歧义。归一 MID/MIDDLE、ADC/BOTTOM、SUPPORT/UTILITY 后每队必须五路各一。**稳定只能证明字段在该段内部一致**，没有同场 LCU 分路对照，也不能推广到 420、其他补丁或海克斯 2400。CS 统计也不能证明取整算法、更新时延或具体营地。

## 2. LCU 与国服 SGP 读取边界

[LCU 结构快照](https://github.com/KebsCS/lcu-and-riotclient-api/blob/main/lcu/swagger.json)为社区保存的客户端契约，复核的 Git blob 为 `4cc9e1d6f0c58fe5075f518207db3744623240e7`。本机参考文件与该对象哈希相同。以下路径不构成国服可用性或授权证明。

| 来源 | 项目实际行为 | 审计结论 |
|---|---|---|
| LCU gameflow、选人名单 | [游戏会话](../../internal/source/session_roster.go)与选人阶段提供名单、分路及阶段，开局交接检查连接、局号、阵营、身份、英雄与时效 | 可作分路主来源。未发现公开支持的十人实时坐标、逐次护盾或控制流 |
| LCU /lol-end-of-game/v1/eog-stats-block、gameclient-eog-stats-block | 契约有两个 GET。前者玩家 stats 和后者 statsBlock 为开放对象，未见项目读取这两条统计路径 | 仅为赛后候选。键名、单位、账号范围、返回时机、重开和切局表现均未知。先确认授权和可用字段，禁止输出整个对象 |
| LCU /lol-match-history/v1/games/{gameId} 与同区 SGP SUMMARY | [详情](../../internal/source/tencent.go)先读 LCU，请求失败且上下文有效才尝试 SGP。LCU 成功后直接返回解析结果 | LCU 缺某字段不会自动触发逐字段补齐。成功但身份校验失败不得换源绕过 |
| LCU /lol-match-history/v1/game-timelines/{gameId} 与同区 SGP DETAILS | [显式时间线](../../internal/engine/timeline.go)独立于[自动复盘详情](../../internal/engine/match_review.go)。[来源选择](../../internal/source/match_analysis.go)在本地请求失败或部分目标事件不足时考虑 SGP | 本地成功时，[补齐逻辑](../../internal/source/timeline_coverage.go)针对时长至少 180 秒的目标玩家缺购买或加点，按类别整段替换。不会为缺团战坐标、参与者或目标事件而补齐。局部符文补读 SUMMARY 也不能解决此问题 |

[已有国服核验入口](../../docs/internal/PLAYER_DATA_AUDIT.md)能分别测 LCU 和 SGP。当前 [auditTimelineCoverage](../../internal/source/player_audit_test.go) 的 positions 只数玩家帧坐标，事件类型只计条数。即便两者均大于零，也不能证明一次击杀有坐标。当前两份单局归档不含比赛编号、结算或该场时间线，禁止用文件名、阵容相似或时间近似强行配对。

## 3. 赛后字段能否支持五种终结途径

用合成输入分别走 [LCU 详情](../../internal/core/detail.go)、[SGP 扁平统计归一](../../internal/core/sgp.go)和[时间线](../../internal/core/timeline.go)。同场只改变一个字段，检查输出有无变化。此测试证明解析行为，不能确定国服真实返回率。

| 证据 | 当前通过情况 | 可支持的分析 |
|---|---|---|
| 对英雄伤害、承伤、视野 | 两种合成详情分别改变 totalDamageDealtToChampions、totalDamageTaken、visionScore，个人摘要均随之变化 | 复核整局输出、承伤、视野。还可读经济、眼位与队伍目标总数。无法单独界定开团者 |
| 治疗、队友护盾 | [历史解码](../../internal/core/history.go)声明 totalHeal、totalDamageShieldedOnTeammates。[表现计算](../../internal/core/performance.go)的非分路辅助分支可使用两者。两种详情的个人摘要均未保留独立数值，LCU 快照也未声明该护盾键 | 总治疗可能含自疗，不能视为治疗队友。护盾总量无法确定保护对象、发生时机或是否救下核心 |
| 控制与减伤 | LCU 结构列出 timeCCingOthers、totalTimeCrowdControlDealt、damageSelfMitigated。逐个注入，个人详情摘要均未变化 | 分别核实单位、对象、控制重叠和缺值。累计控制时间不能区分先手、反开和保护 |
| 推进与资源 | LCU 结构列出 damageDealtToTurrets、damageDealtToObjectives。两种合成详情的摘要均未变化 | 适合作赛后个人贡献对照。建筑伤害无法单独证明牵制，目标伤害无法单独证明控图 |
| 交战归属与空间 | 两种时间线都保留有效击杀坐标，缺失或越界时为空。单加 assistingParticipantIds 后两边的事件输出均与基线相同。现有模型无助攻者列表 | 最优先补证。坐标能帮助识别异地交战，参与名单能校验共同贡献。两者都不能直接证明先手、护盾受益人或带队能力 |

额外风险包括时间线可接受缺失顶层 gameId 的本地格式、事件坐标仅作宽范围检查、teamId 与 killerTeamId 归入同一输出字段。研究时须另核所属局、坐标含义和事件类型。例如建筑所属方不能直接当作拆塔方。未验证的映射保持未知。未用终局胜负、KDA 或最后一次资源事件作为核心真值。

## 4. 替代来源及许可

- [Riot 开发者门户](https://developer.riotgames.com/apis)列出 Match-V5、Spectator-V5。[平台路由](https://developer.riotgames.com/docs/lol#routing-values)没有列出中国大陆平台。ASIA 区域和 zh_CN 语言选项不能证明腾讯国服可查。Spectator 未提供这里需要的十人实时坐标证据。
- [Replay API](https://developer.riotgames.com/docs/lol#game-client-api_replay-api)用于回放控制，可辅助独立观察。Data Dragon 可供版本静态对照，无法提供本局行为。社区资源也不等同于国服版本统计。
- [Overwolf GEP](https://dev.overwolf.com/ow-native/live-game-data-gep/supported-games/league-of-legends/#damage)列出对英雄、建筑、目标的累计伤害、累计承伤和减伤。未取得该产品在国服的授权、覆盖、时效及性能证据，暂不引入额外运行时。
- 此次查阅 Riot、腾讯与 WeGame 的公开材料，未找到同时具备大陆服覆盖、面向该类第三方助手的明确授权和所需实时字段的替代接口。不能据此断言不存在合作渠道。[Riot](https://developer.riotgames.com/docs/lol#league-client-api)明确 LCU 不提供第三方稳定性支持。项目已有 SGP 接入也不代表具备公开分发许可。按[腾讯协议](https://game.qq.com/contract.shtml)、[WeGame 协议](https://www.wegame.com.cn/contract/)及[项目政策核查](22-compliance.md)分别核验。禁止恢复隐藏身份、推断迷雾敌方位置或以未获准的数据指导玩家。

### BUG-0262 · 成长和多途径核心复核

- [OP.GG 韩服中路阿狸](https://op.gg/lol/champions/ahri/trends/mid?patch=16.15&region=kr&tier=all&type=ranked)本次请求指定 16.15，页面显示 16.24。按终局时长分组的胜率受对局能否持续到该时长影响，不能直接标注某分钟的强度。[Lolalytics 韩服](https://lolalytics.com/lol/ahri/build/?region=kr)本次显示 16.24、翡翠以上，不能与全段位混用。两个动态页面只作口径核查。离线导入要求每行带实际版本、地区、段位、队列、阶段边界和独立判读的阶段强度。来源授权、标签真实性和留出集须独立复核，未接入线上。
- [Live Client Data](https://developer.riotgames.com/docs/lol#game-client-api_live-client-data-api)的分路字段不能用作十人坐标。[Match-V5](https://developer.riotgames.com/apis#match-v5)及[历史字段示例](https://gist.github.com/RiotTuxedo/758ee4d88693b768a880ece93cd78663)可供设计赛后核查，无法证明国服两源都有这些字段。第 3 节记录早期解码结果。现有后端归属核查已能区分助攻名单缺失和明确为空，本批再分开核算防御塔分路与边路拆塔归属，见[字段说明](../../docs/internal/PLAYER_DATA_AUDIT.md)。
- 归属明确的边塔事件仍缺少对手响应和另一处交战的同期证据。累计控制时长缺少先后和目标，队友护盾总量缺少受益人和时机。单带、先手、保护均保留未知，未据此新增核心晋升条件。

### BUG-0263 · 实时输入、统计参考与校准分开

- 以当前 16.24 核对。上节的历史补丁查询不构成否定当前返回数据的依据。[OP.GG 趋势](https://op.gg/lol/champions/ahri/trends/mid?region=kr)与 [Lolalytics KR](https://lolalytics.com/lol/ahri/build/?region=kr)可看分路或时长表现。[OP.GG MCP](https://github.com/opgginc/opgg-mcp)另有英雄分析与分路榜。项目[已有适配](../../internal/guides/opgg.go)的版本趋势和出装样本不能替代分时胜负分母。本次未取得可直接分发、同分段且队列可分的韩服分时明细。
- [Match-V5](https://developer.riotgames.com/apis#match-v5)可按实际版本、地图、队列、时长、英雄、位置、胜负聚合。已实现[离线生成器](../../cmd/rankedmeta/main.go)和[运行时计算](../../internal/livegame/ranked_meta.go)。不要求人工强度标注。空表时仍通过 2999 的成装、等级、击杀、资源、交战及核心转化给出局内判断。LCU 与 SGP 的赛后历史用于复核，不能倒填当前帧。
- [AramHex](https://github.com/czgreat/aramhex-data) 的常规数据 16.24，序号 29，快照截至 2026-12-23。来源清单声明 64,451,257 场有效对局。用本项目解析函数检查 normal/hero_augments.json，读出 173 名英雄、25,674 组组合，其中 3,002 组有小样本标记。场次是来源声明，组合数是本次文件核对，两者不能互换。按来源 CC BY-NC 4.0 保留署名，本仓库不随包分发数据。另见 [HexData 方法说明](https://hexdata.com.cn/methodology)。
- 在「英雄适配与效果」选择本机 hero_augments.json，已核对的 16.24 文件可单选。其他快照同时选择匹配的 latest.json。校验普通模式、摘要与大小，显示版本和样本，按样本标记与场数排序。校验文件一致性不能保证提供者身份。未读取玩家当前三选一，未把历史共现当成协同。参考 [HexKit](https://github.com/kupakupar/HexKit) 的识别思路，本次不新增截屏或持续识别。

## 5. 落地次序及验收

1. **分源核验事件。** 在既有显式测试入口按来源、队列、补丁和事件类型记录匿名分母。分别计有效事件坐标、缺失、越界、无效占位、零或无主末击、助攻列表缺失、空列表、有效列表、重复或越界参与者。事件的有效坐标与有效归属需统计交集，单列帧坐标。先做合成反例，旧工具、玩家端和读取预算均不变。
2. **验证本人分路。** 420/440 分开，对比本局已核实的 LCU 本人分路与同帧唯一匹配的 2999 本人位置。分别统计一致、冲突、单源缺失、双缺失、断段。模拟换位、换英雄、重连、重复席位、身份隐藏。冲突时不覆盖已有可信来源，不据此恢复历史、提升核心或自动弹窗。
3. **赛后配对复查。** 仅对经授权且能核实同场的材料，在后端临时关联连接、账号、局号、队列、版本与参与者。先用游戏内时间统一秒与毫秒，验证时钟偏移。按事件类型、双方角色、参与者和时间做一对一匹配。重复、歧义、断流和中途加入以前的事件单列。不把赛后信息写回实时输入。只保留匿名汇总。
4. **校准与独立评审。** 按整局分离校准集和留出集。对照同一时段异地击杀、同地连续多杀、重复事件修订、坐标缺失、辅助控制无击杀、单带与团战并行。可自动统计归属冲突和缺证率。误合并、误拆分、误晋升、漏晋升、迟撤回和各类未知率沿用 [35 校准](35-calibration.py)，须以独立判读为准。无留出证据前不调整生产阈值。

### 同局击杀的离线对照

[专用测试](../../internal/livegame/postgame_pair_test.go)只使用合成数据，要求调用方提供同一会话已核验的本人赛后详情、最终累计击杀和连续观测区间。检查连接、区服、账号、局号、队列、版本、目标与十席阵营英雄映射。对照使用局内席位和赛后参与者编号，不导出关联表。旧档缺少这种会话关联，不能代入。

2999 游戏秒四舍五入到毫秒，按受害席位和时间唯一配对，再比较末击与助攻。参与对照无需坐标，判读异地交战仍需要落点。相差 1 毫秒也单列，禁止通过最大化命中率倒推偏移。区间为闭区间，首段之前、断流、末段之后、身份不明、重复候选、单边记录均按来源单列。未得到独立的时钟证据前，未匹配不能判为漏报。此项尚未接入真实采集或实时评分。

`go test -count=1 -run '^TestPostgamePair' ./internal/livegame`

### 复验

在仓库根目录执行。第一条只用合成数据，第二条复用已有受控 Schema 4 归档，每次传入一份本地文件的绝对路径。入口只读取本地文件并输出计数，不连接游戏、不上传、不产生产品包。

```bash
go test -count=1 -v collab/plans/_replay/fields_test.go
LP_SCHEMA4_ARCHIVE="$archive" go test -count=1 -v -run '^TestArchivedCoverage$' collab/plans/_replay/fields_test.go
```

现场样本、地址、账号、对局号、原始响应和工具二进制均不入库。本轮无需用户再开局。
