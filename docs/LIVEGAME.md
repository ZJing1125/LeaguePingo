# 局内引擎：当前实现与验证边界

此模块目前只接入 Electron/Go Sidecar 候选。默认下载仍是 Wails，Electron 候选在现有快览窗显示局内信息条。正式视觉、常驻独立窗口和完整动态出装仍待后续验收。

## 数据流

`appcore.Runtime` 把已发布的攻略状态交给 `livegame.Runner.SetGuide`，不新增攻略请求或玩家查询。Runner 在有效加载/对局阶段按原频率读取固定 `https://127.0.0.1:2999/liveclientdata/allgamedata`，保持 800ms 超时、2 MiB 响应限制、成功 1 秒/失败 2 秒间隔。网络和计算均在 Go；Electron 继续只收 `live.snapshot`。

本人背包通过响应内的完整 `riotId` 精确连接；旧格式仅在 activePlayer 未提供 riotId 时使用唯一 summonerName。重名、缺数组/槽位/数量、英雄字段冲突均降级。姓名只用于单次解码，不保存在 Raw、快照、日志或磁盘。英雄使用同版本 Riot ID 映射；不能把 OP.GG 的 WUKONG/NUNU 等 slug 当作 MonkeyKing/Nunu。

基础字段与身份连接现由一个临时 wire 结构同时解析，不反复扫描同一 JSON；尾随垃圾仍拒绝。`BenchmarkLiveDecode` 使用十人、每人七槽的约 8 KB 合成输入。本机 Linux 三次中位数从 223202 降至 112640 ns/op，分配从 343 降至 327 次/操作；不是 Windows 或游戏内性能验收。

换连接、比赛、本人、队列、版本或英雄时取消旧代次，立即发布空 loading 状态，拒绝旧采集与攻略回填。离局清空建议；bootstrap 深复制可变字段，并对照同次读取的当前引擎会话过滤尚未跟上的局内状态，不能把新账号与旧回调的建议拼在一起。

## 已实现的出装基线

- 仅召唤师峡谷。复用当前本人、当前队列和位置的 Base 攻略第一组核心装备顺序，不擅自选择另一套流派。普通匹配使用排位参考时保留 `reference=true`。
- 攻略与游戏、装备目录必须具有同一 major.minor 补丁。攻略还需在 6 小时新鲜期内、非 stale/mismatch、装备部分可用。未知版本、缺攻略、缺本人背包均不给购买结论。
- 跳过已持有的成装及其普通配方或 specialRecipe 后继（包括已升级鞋、魔切等变身装备），返回下一件核心装备。只在元数据明确可购、适用地图/英雄时算价；特殊配方、缺组件或不一致配方停止推算。神奇之鞋等仅提供 into 的替代组件若影响当前配方，暂不给价格，不按普通鞋缺失收全价；无关核心装备不受影响。
- 每个物理背包槽只抵扣一次。配方树按槽位掩码合并，避免同一把长剑抵扣两条分支，也避免成件及其子件重复计价。支持相同组件占多个不同槽位。
- 输出总价、已购组件抵扣、剩余金币和原因码 `guide-next-core`；金币缺失时省略 `affordable`，不补零。affordable 只表示金币足够，不代表当前位于商店、背包空间足够或可以自动购买。
- 每次最多一条核心基线。威胁向量及第二条克制建议还未接入，不能称完整动态出装。

`buildAdvice.status` 为 `loading`/`idle`/`unavailable`、`unsupported`、`version-mismatch`、`baseline-unavailable`、`inventory-unavailable`、`item-unavailable`、`recipe-unavailable`、`ready` 或 `complete`。只有 ready 含建议；complete 仅表示攻略核心序列已持有。

## 公共元数据维护

装备配方和英雄映射独立于前端图集生成，按同一批准版本校验。当前 `internal/livegame/items.json` 来源为 Riot Data Dragon **16.24.1** 的 zh_CN/item.json 和 en_US/champion.json，文件记录来源 URL 与原响应 SHA-256。863 个装备条目均为公共资料，非玩家数据；不嵌入原始接口响应。

显式刷新命令：

```bash
node scripts/live-item-catalog.mjs 16.24.1
go test ./internal/livegame
```

命令固定 HTTPS 来源、拒绝重定向、检查版本和尺寸，两个目录全部成功才写入。先从[官方版本列表](https://ddragon.leagueoflegends.com/api/versions.json)确认版本，更新对应回归断言并审阅 diff；常规构建和对局中都不下载这份数据。新版发布前未刷新时，版本校验会停止旧算价。Data Dragon 与游戏补丁可能不同步；同补丁校验不代表已经完成国服装备价格实测。

[官方 Game Client 文档](https://developer.riotgames.com/docs/lol#game-client-api)及[公开响应示例](https://static.developer.riotgames.com/docs/lol/liveclientdata_sample.json)是字段参考；实际国服字段完整性仍属 G4。

## 尚未实现 / 尚未验证

G4 显式脱敏工具已提供：`go run ./cmd/liveprobe`，运行边界与匿名对照步骤见 [LIVEGAME_PROBE.md](LIVEGAME_PROBE.md)。它独立于运行时，仅用于 Windows 游戏电脑主动采样；工具/合成测试通过不改变生产 rulesStatus 或 G4 的未验证状态。

威胁五维规则、同效果组件去重、第二条克制建议、回城/死亡提示窗口、娱乐模式独立价格与协同、常见开野参考、龙魂/远古龙分支和完整赛后回放均待实现。娱乐模式明确返回 unsupported，不套用峡谷出装。野怪生产规则仍为 unverified；没有靠旧赛季数字填通过。

Go 单元/竞态/微基准检验确定性计算与会话边界，不能证明推荐正确率、国服字段覆盖或对局 FPS；Windows 整局、焦点/DPI/权限和 P99/1% Low 仍需 G1–G4。

## R2 快览信息条

Go 仅在发布时附加 connectionId、gameId、queueId 和 capturedAtMs，复用引擎已有编号，未增加玩家标识。序号在同一 Sidecar 内递增。Electron 在事件和初始化两条路径验证字段，断开时发空值。Vue 只订阅宿主，保留一条最新候选以兼容隐藏窗口乱序恢复。仅显示当前连接、对局和队列匹配的活跃快照。换局、离局、暂不可用或重连时移除旧建议。隐藏时无计时任务，唤醒时重新核对时间。

采样成功间隔约一秒，首版采用 4 秒显示有效期，过期或时间戳在未来时隐藏。倒计时按游戏返回时间展示，不在本地继续推演。峡谷仅展示已核验价格的下一件装备。合成需是组件抵扣后的余款，还差是余款减当前金币。金币未知时不展示余额或是否足够。娱乐模式只显示可用的时钟与金币。

仅在峡谷且 rulesStatus 为 configured 时显示未退场的资源。当前生产采集依然无计时规则。运行 npm --prefix frontend/preview run dev，在「对局 / 快览」中选择局内模拟。标准和最小窗采用合成装备与资源，标准场景可调金币和小龙时间。预览工具独立于产品。

## V1 维护检查

运行 node scripts/game-data-diff.mjs 只读比较内嵌表来源与 Data Dragon 最新版，也可追加明确的候选版本。校验旧源摘要，按 ID 列出物品原文和英雄字段差异。退出码 0 表示同版，2 表示版本不同待评审，1 表示检查失败。该操作不修改资源，不在客户端、构建或对局中联网执行。全球最新版不能代替国服补丁证据。

批准后在隔离副本运行上述装备生成命令和 node scripts/sync-game-assets.mjs 16.24.1，再运行 python3 scripts/sync-analysis-assets.py 并应用 node scripts/sync-rune-metadata.mjs 输出的补丁。对照英雄列表与图像摘要更新 portrait、splash 清单，检查退役 ID 的历史名称。独立核验两份原始 SHA-256 和批准版本后更新 builds_test.go 的来源断言。执行 portable 验证及局内引擎竞态测试。攻略、海克斯机制、资源计时与在线分发仍需独立审核。

## D1 / D2 十人匿名窗口（内部候选）

沿用同一份 2999 响应，不增加网络请求。仅在已识别模式、已知补丁和本人英雄一致、双方各五人、同队英雄唯一且全员可映射时建序列。解码时只用现有本人关联；历史按阵营及本地英雄编号排序，不按响应索引，不保留玩家名、账号或身份哈希。它跟踪本局英雄席位，不能证明跨局是同一玩家。两边可选同一英雄，同队重复或未知英雄时整段放弃。

保留游戏秒、阵营、英雄编号、本人标记、等级、K/D/A、粗粒度补刀和七槽装备 ID。装备未知不当空背包，不记录堆叠数量。观测值不说明敌方当前可见。内部 counter 编码 0 表示无值，n+1 表示 n。单席任一 KDA 缺失使覆盖该帧的这一席窗口不可用，其他席可继续。window 返回实际端点及 KDA 有效掩码，不生成评分。不得将缺失当零、将补刀差推断为刷野路线或把击杀参与当作伤害数据。

最近 301 帧只存内存，最多每游戏秒一帧。按游戏时间找不晚于窗口起点的最近帧，不保证恰好 301 秒。成功响应连续间隔达到四秒、游戏时钟跳跃达到四秒、倒退、完整 KDA 回退或名单变更则重新起段。请求失败、换局、切换会话或关闭时清空。没有新增 IPC、界面、上传或赛后存储。

Linux amd64 合成十人各一件装备，BenchmarkTenPlayerHistory 三次 250ms 运行中位约 70 微秒/次（解码加写入），环形数组载荷 195048 字节。不同于上文历史七槽基准，不代表整机占用、Windows 延迟或帧率。后续验证实际国服 rawChampionName 匹配覆盖率、正常局与娱乐局 KDA 连续性、运行开销后再讨论评分。

## D3 区间指标（Go 内部按需读取）

Runner.MeasurementsFor(current, seconds) 在同一把锁内核对当前引擎会话和历史，只读计算，不新增轮询、持久化、评分或 HUD 消息。当前未接入展示。换局、关闭、无足够历史、时间倒退或最新帧过期时不返回测量。可用时 Recent 给出实际起止秒与样本数。仅在还有足够历史时提供 Previous。两段共用分界帧，增量不会重复计数。窗口向前取边界之前最近的样本，长度可略大于请求值。301 帧不能保证两段各五分钟。

| 字段 | 口径和降级 |
|---|---|
| Self、Allied | 本人标记、是否在本人队伍，后者包含自己。仅在当前序列中用席位下标取数 |
| KillsKnown | 单独检查击杀计数的完整性。死亡或助攻缺失时，连续有效的击杀增量仍可用于本队分母 |
| KDAKnown | 区间内三项都有连续有效观测时给出各自增量，Takedowns 为击杀加助攻 |
| ParticipationKnown | 当且仅当个人 KDA 可用、本队五席击杀计数连续、队伍击杀增量大于零且不小于个人参与数，返回参与数除以本队击杀增量。快照可能异步，不代表逐事件核实 |
| EndLevelKnown | EndLevel 是 Period.End 这一游戏秒的观测等级。末帧缺失不沿用旧值。区间中途缺失或回退时仍可报告有效末帧，但不能据此确认升级过程或推断对位优势 |
| LevelsKnown、CSKnown | 等级与观察到的补刀分别检查缺失和回退。补刀仍会取整、滞后，不能推断路线或精确经济 |
| EquipmentKnown | 区间内背包均可读时按 ID 逐件抵扣，Added/Removed 数组非零项是两端净变化，保留重复件。槽位置换无影响。中途获得又消失的物品不计，不能推断交易、完成时刻或当前视野 |
| Change(i) | 当前段每分钟参与击杀、死亡次数分别减前一段对应值，均用各自实际游戏秒数折算。缺段或任一段 KDA 不完整则不可用，不推断战力或动机 |

先检查各 Known 标记再使用数值，缺失不按零处理。Linux amd64 在预填充 301 帧后对两个 120 秒区间执行 BenchmarkMeasurements，三次各 250ms 以上的中位数约 22.4 微秒（加入 EndLevel 后复测），0 次堆分配。仅覆盖内存计算，不含取数、锁竞争和渲染。

## 本人变化与双方观察摘要（Go 内部）

[Runner.SummaryFor(current, seconds)](../internal/livegame/summary.go) 复用区间测量，在一次加锁内核对会话、读取模式和相邻窗口。该方法供指定窗口的按需复核。候选采样循环已直接在发布锁内组装一份摘要，不在锁内重新调用 SummaryFor。未改变 live.snapshot、IPC 或界面。

- 返回值的 bool 表示能否取得近期区间。断线、离局、关闭、会话不符、历史不足或最后观测满四秒时返回空值及 false。结果为读取时的值副本，不会自动更新或自行失效。消费方不得跨局复用。
- Recent、Previous 携带实际游戏秒边界和样本数。只有 HasPrevious 为真时可以引用前段。Self 复用该区间本人的 SeatChanges。SelfChangeKnown 为真时 SelfChange 表示按各自实际时长折算的每分钟参与击杀和死亡次数之差。即使全队零击杀，个人频次仍可能有效，此时参与比例不可用。
- Allies 包含本人。双方的 Kills、LevelsGained 和 EndLevels 分别代表团队击杀增量、区间升级数之和、末帧等级之和。每项独立记录 Coverage，只有五席齐全时 Value() 才返回总数和 true。其余情况返回 0 和 false，禁止将占位零解释为实际零。中途缺等级可以保留有效末帧，不能补算升级过程。
- Gear 每队五席，按阵营和英雄识别，不依赖输入行序或推断分路。Known 为真时可用 Added 和 Removed 中的非零 ID 描述净变化。不能据此推算消费金额、购买时点、视野或装备强度。
- Mode 区分峡谷、普通大乱斗和海克斯大乱斗。共用基础观测，未套用位置权重或模式专属推荐。模式不匹配时历史已清空。评分、取胜归因、实时提醒及具体窗口长度均未在此处决定。

复测用 `go test -race -count=1 ./internal/livegame`。基准用 `go test -run '^$' -bench 'Benchmark(SummaryFor|Measurements)$' -benchmem -benchtime=300ms -count=3 ./internal/livegame`。Linux amd64 预填 301 帧、两个 120 秒区间，三轮 SummaryFor 中位数 28.4 微秒，109 B、4 次堆分配每次读取。包含会话核对与无竞争锁，不含网络、序列化、渲染或游戏帧率测量。

## 采样时预先组装（Go 内部）

[Runner.recordLocked](../internal/livegame/runner.go) 在代次和取消检查之后更新历史、准备摘要，再走原有 HUD 发布。复用同一份解码结果、同一把锁和已有采样任务。暂用 120 秒作为内部验证窗口，按实际观测端点计算。连续历史不足一段时没有配对结果，足够一段时仅有近期事实，足够两段时才尝试比较。正式展示时间尺度待讨论。

[Runner.PreparedFor(current)](../internal/livegame/summary.go) 在锁内确认会话、时效、模式和游戏秒，返回 Live 深复制、Summary 值副本、SummaryRevision 和 ExpiresAt。读取不扫描历史，不请求接口。空结果时不要用旧摘要补位。现有信息条仍可独立展示时间和金币。

- 同一个游戏秒最多保留一个观测。相同阵容数据不重新计算。修正只替换末帧，不续期；同时检查修正后与前一秒是否连续。缺值恢复后若完整计数发生回退，则重新起段。
- 以 Live.Seq 和 SummaryRevision 的组合区分更新。只有金币发生变化时可以沿用摘要；只有后台观测变化时不重复推送相同的 live.snapshot。摘要修订号不代表独立事件次数。
- ExpiresAt 取观测时刻加四秒，适用于同一进程内比较。即使没有后续采样，满四秒也读不到配对结果。调用方应在截止时间前或会话变更时主动丢弃已取出的副本。没有额外过期推送。
- 当前 IPC 不传 PreparedFrame。仍未接入真实按键、评分、播报或新界面。最终对外投影必须另行选择最少字段，避免直接发送完整十席装备、历史和内部时间对象。

验证用 `go test -race -count=3 ./internal/livegame` 和 `go test -run '^$' -bench 'Benchmark(PreparedFor|SummaryFor)$' -benchmem -benchtime=300ms -count=3 ./internal/livegame`。Linux amd64 三轮中位数，预计算后读取 0.55 微秒，指定窗口重新计算 29.30 微秒。前者使用无装备建议和计时卡片的已预热快照，计算工作已在采样时完成。两者均为进程内、无锁竞争的读取测试，不能据此估算实际按键延迟。

## 快览首帧可用事实（Go 内部）

[QuickFacts](../internal/livegame/quickfacts.go) 在摘要变化时同步生成。PreparedFor 返回的 Quick 与 Live、Summary 共享同一读取边界、修订信息和有效期限，不新增请求、定时器或前端事件。当前只筛选证据完整的字段，尚未做优先级排序或展示。后续接入按住态时需遵守首帧一次呈现、失效撤回、禁止按住期间补项的要求。

- Recent 和 Previous 只保留实际时间范围、本人参与与死亡次数、参与占比、双方击杀与升级增量。HasPrevious 与 SelfChangeKnown 分别指示是否有前段和可比的个人频次。缺段不生成趋势。
- TeamKills 与 LevelsGained 独立核对两侧五席。任一侧不全则该对比整体不可用。Known 为 true 的双零仍是有效观察。对方击杀缺失不影响以我方完整数据为分母的个人参与占比。我方击杀缺失或分母为零时撤回占比，独立可知的本人次数仍保留。
- 不携带十席背包、玩家标识、粗粒度补刀、局势评级或推荐动作。装备报价仍来自 Live.Builds。没有可信局势依据前不自动将装备变动提升为换装理由。
- [单测](../internal/livegame/quickfacts_test.go)覆盖双方各 0 至 5 席的 36 种组合、同秒纠正、失效与单窗口。PreparedFrame 的并发、过期及海克斯检查覆盖 Quick。当前验证不能证明 Windows 按键首帧或实战可用性。
