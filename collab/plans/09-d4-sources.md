# D4 数据源复核与采样建议

2026-12-12，dev afcd3bb。只查公开文档、资源和样例，不使用玩家凭据或原始对局入库。没有定评分、阈值或展示方式。页面数字为当次快照，不作为持续授权或数据接口稳定性承诺。

## 先区分三种问题

- 终局时长分组胜率回答「打到这一时段结束的对局，结果如何」。它受提前结束、投降、阵容和分段影响。不能拿它代替某分钟的战力，或让局势随时间自动翻转。
- 同一分钟的发育基准需要赛后时间线。仅比较该时刻仍在进行的局，并同时记录开局总数和留存局数。用实际时间戳，排除终局奖励帧和越过观察点的未来事件。
- 当前局兑现情况只能用当时玩家可知、且与历史统计定义一致的字段。历史 totalGold 和实时 currentGold 不可比较。装备成型和等级不能代替输出能力。五马 V5 作为个人历史参考，缺少同阶段样本时不评超常发挥。

## 已核查来源

| 来源 | 核查结果 | 可用范围与代价 |
| --- | --- | --- |
| [Riot Match-V5](https://developer.riotgames.com/apis#match-v5) | 详情提供 gameVersion、queueId、参与者和推定位置；timeline 有 frameInterval、timestamp、participantFrames、level、xp、totalGold、currentGold、minionsKilled、jungleMinionsKilled、damageStats、events。KR 平台路由与 ASIA 区域路由分开 | 韩服排位分阶段基准的首选候选。需申请权限、维护采样、去重与限速。Riot 公开路由未列腾讯国服；不能解决国服海克斯取数 |
| [Riot Data Dragon](https://ddragon.leagueoflegends.com/cdn/16.24.1/data/zh_CN/champion/Kayle.json) 与 [CommunityDragon](https://raw.communitydragon.org/16.24/game/data/characters/kayle/kayle.bin.json) | 凯尔被动文本提及升级与分配技能点；后者 KaylePassive 的 LevelForPassiveRank0–3 为 1、6、11、16，射程参数为 525、625 | 可按补丁核对机制假设。不同英雄的配置并不统一，需校验实际生效条件、模式修正及资源许可。不能从节点直接推得分数或实时提示许可 |
| [OP.GG 趋势](https://op.gg/lol/champions/kayle/trends/top?region=kr&tier=emerald_plus) 与 [官方 MCP](https://mcp-api.op.gg/mcp) | 页面明确 KR、16.24、按结束时长胜率。实查 tools/list，lol_get_champion_analysis 有 tier 无 region，trends.win 为版本趋势。lol_get_champion_synergies 和 lol_get_lane_matchup_guide 也无 region。排行榜的 region 不适用于分析工具 | internal/guides/opgg.go 的 callTool 未传 tier，接口说明为全段聚合。zh_CN 仅指定语言。不能宣称现有攻略为韩服高分段。[站点条款](https://op.gg/lol/policies/agreement)禁止抓取或数据挖掘。MCP 接入、批量存储与再分发要分别确认，现有海克斯网页来源也应复核 |
| [U.GG](https://u.gg/lol/champions/kayle/build?region=kr) | 上路、翡翠以上、26.24，返回 1271 场。未从页面文字独立核实所选地区，未确认逐分钟样本 | 只作人工核对。[使用条款](https://u.gg/terms-of-service)未提供本项目批量再利用授权。26.24 与 16.24 的版本映射要验证 |
| [LoLalytics](https://lolalytics.com/lol/kayle/build/?region=kr) | KR 单双排翡翠以上 16.24 凯尔上单 52.34%，同页段位平均 51.52%。按英雄所属段位纳入 | 不直接对比不同站点的绝对胜率。未核实批量许可、观测时间点及逐帧分母，暂作交叉参考 |
| [AramHex Data 快照](https://github.com/czgreat/aramhex-data/tree/85cbec670c902a8d91bbf56060605e2b20fcaba8) | 维护者报告 16.24 常规七区 4769761 有效局，无分段。装备持有等仍引用 16.23。未证明有可用分钟帧 | 国服海克斯只作线索，不能外推全服。CC BY-NC 4.0 要求署名、非商业使用。不得展示强化胜率，不能混入峡谷基准 |

## 韩服开放样例检查

[固定提交样本目录](https://github.com/MingweiSamuel/riotapi-schema/tree/2a3bd86c08798144776b810ba6ba5235a04121b7/examples/match-v5.getTimeline)。按 KR_ 前缀取全部四份，按同名文件在 match-v5.getMatch 查找详情。逐帧计数，不输出个人信息。

| 样本 | 帧数 | 参与者帧 | 详情匹配 |
| --- | ---: | ---: | --- |
| KR_5207698410 | 23 | 230 | 无 |
| KR_5207774191 | 23 | 230 | 无 |
| KR_5207900239 | 20 | 200 | 无 |
| KR_6604607115 | 18 | 144 | 13.14，1700 竞技场 |

四份声明间隔均为 60000 ms。804 条参与者帧均包含上述等级、经验、两类金币、两类补刀与 damageStats 键，仅确认键存在。三份十人样例有 495 条 ITEM_PURCHASED、15 条 ITEM_UNDO，不能把购买事件简单累加成背包。零份满足已确认的当前版本韩服排位要求。不据此推算线上覆盖率。

项目 internal/core/timeline.go 的 TimelinePlayer 已有金币、补刀、等级及位置数据，但没有完整伤害帧。复用前核对金币含义与装备撤销、出售、升级。internal/livegame 的 D3 是本局观测，不能把赛后数据倒灌进实时分析。

## 下一轮验证建议

1. 无密钥部分先做离线导入测试。详情与时间线按同局 participantId 连接，严格校验版本、队列、双方人数、位置缺失、时钟、重开、重复场次、买卖及撤销。用合成样本验证前期领先后期收窄、始终领先、同战绩不同成长三种反例。跨版本不自动合并。
2. 真实样本限定韩服 420，440 单独处理。分层覆盖段位、位置和英雄，不能仅从英雄榜选取。无可靠比赛时段段位时标记未知，不用今天的段位倒推历史。建议观察 5/10/15/20/25/30 分钟，报告各点在场分母、可用数、中位数与四分位范围。按日期留出验证集，对阵容组合先查样本量，样本不足不出结论。
3. [Riot 接入说明](https://developer.riotgames.com/docs/portal)列出个人密钥每秒 20、每两分钟 100 请求。1 万局各取详情和时间线一次需 2 万请求，单区域按长窗口平均约 6 小时 40 分，不含获取比赛列表、限流和重试。仅为成本估计。不得在公开客户端分发密钥；未申请新账号、未付费、未获取正式服样本。
4. [通用规则](https://developer.riotgames.com/policies/general)与[英雄联盟规则](https://developer.riotgames.com/docs/lol)要求面向玩家的产品注册。禁止分析刻意隐藏的玩家、展示强化或竞技场装备胜率、提供玩家此前未知的本局信息或替玩家作决定。官方列出的静态赛前资料浮层示例不能证明实时评级可上线。先验证离线复盘，单独核对国服条款、实时功能和数据留存授权。

## C 方案首批实现（2026-12-12）

已选自建分阶段统计、官方机制说明、经授权的第三方参考。当前仅做离线研究，不依赖密钥、网络或桌面运行时。CommunityDragon 是社区提取资源，机制参数还需对照官方说明与模式。未启用第三方批量获取。

在仓库根目录使用已获许可、已脱敏的本地文件。每份上限 32 MiB。对局详情与时间线成对传入，多局按同样顺序追加。不得提交输入文件。

```bash
go run ./cmd/baseline kr match.json timeline.json
go run ./cmd/baseline kayle kayle.bin.json
go test -race ./internal/baseline ./cmd/baseline
```

- 仅接受 KR 召唤师峡谷 CLASSIC，420、440 分开。按 matchId 配对，批内以摘要去重，participantId 对齐双方五个位置。要求明确未提前投降、时间戳递增、末帧有 GAME_END。无独立重开标记时仍需来源核查。任一对结构异常或重复即整批退出，不输出部分报告。买卖和撤销只校验事件形状，未重建背包。
- 按版本前两段、队列、英雄、位置分组，段位未知。每五分钟至 30 分钟分别报告该组纳入开局数 Started、尚未结束数 Ongoing、完整观测数 Usable。取不晚于观察点且相距小于 60000 ms 的最近普通帧，不补缺失席，不取终局奖励帧。AgeMS 为帧龄。接近一分钟的偏移可能影响跨组比较。
- 等级、经验、累计金币与两类补刀合计使用同一完整样本集。按排序下标 (n−1)p 线性插值，空组为 null。赛后累计金币不能与本局余额直接比较。不同时间点的在场群体会变化，分位数变化不能直接解释为同一批人的成长。
- 合成测试包括同一起点不同成长、领先收窄、持续领先和逆转、跨补丁与队列隔离、缺帧、时间边界、错配、异常和匿名输出。实读上文 16.24 CommunityDragon 凯尔配置得到 [1,6,11,16]，工具本身不验证文件来源版本或技能点条件。未完成真实排位样本校准、日期留出、分段抽样、国服海克斯授权或局势评分。下一步需合法的匹配样本与采样设计，分别核验领先收窄、持续领先和逆转。
