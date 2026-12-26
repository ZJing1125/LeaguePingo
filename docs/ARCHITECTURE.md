# 当前架构

LeaguePingo 是 Windows amd64 本地桌面助手，Go 负责客户端连接、读取、调度和原生窗口，Vue 负责已有数据的展示与显式操作。Wails v3 beta.29 连接两者；macOS 仅保留构建资源，尚无验收支持。工程目录见 [PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md)，历史方案见 [CHANGELOG](../CHANGELOG.md) 与 [BUGFIX_LOG](../BUGFIX_LOG.md)，本页只描述当前状态。

```text
Vue 3 / TypeScript
       │ Wails 绑定、快照与版本事件
       ▼
AppService ── Engine ── source.Source / 可选能力接口
       │          │               ├─ 本机 LCU HTTPS / 定向 WSS
       │          │               └─ 腾讯当前大区 SGP HTTPS
       │          └─ 请求调度、缓存、阶段准备、复盘与组队
       ├─ readycheck / postgame ── actionlane ── LCU 写动作
       └─ guides.Service ── OP.GG 官方 MCP / 固定公共页面

desktopApplication ── 主窗 / 托盘 / companion 辅助窗口
       └─ hold / 原生前台监控 / settings / diagnostics
```

## 职责与依赖

Electron 迁移候选使用 `cmd/sidecar` 与 `electron/`。`internal/appcore` 为 Wails 和 Sidecar 复用服务，`internal/rpc` 提供鉴权 HTTP 与单订阅事件流，`internal/lifecycle` 处理父进程和 stdin 退出。53 个前端签名经 apiClient 分派：44 个 Go HTTP 方法、5 个 Electron 窗口方法、4 个暂未迁移的更新入口（返回 unavailable/Unsupported，禁止运行旧 Wails 替换器）。默认桌面交付仍使用 Wails。

Electron目录候选已加入独立受管构建入口：同提交完整Windows构建后，将生产宿主/双Vue入口/ws装入ASAR，外置带精确版本/提交的Sidecar，并逐文件审计及实际包内离线启动。不进入现有Wails保留清单/Release/COS；独立当前用户候选NSIS及清单卸载已接自动验收，拒绝运行中/已有安装/非空目录且不删除配置；候选工作区归属/封存和保留已实现；设置v1显式迁移与Sidecar共享profile租约，源只读/已有目标拒绝，不自动恢复动作。内部NSIS blockmap和独立清单已接，独立Go候选下载/重建模块已编码（回环TLS验证、尚未接产品/公共来源），仍无可靠覆盖/回滚或公开Electron更新通道，见[ELECTRON_PACKAGING.md](ELECTRON_PACKAGING.md)。

`cmd/liveprobe` 与 `internal/liveprobe` 是隔离的 G4 开发工具：固定回环只读采样、白名单投影和有界匿名报告，不被产品运行时导入，也不启用生产规则。入口仅装配参数、输出和退出；投影/记录属于独立功能包。见 [LIVEGAME_PROBE.md](LIVEGAME_PROBE.md)。

Electron候选设置的宿主诊断通过主窗私有HostStatus读取鉴权GET /api/v1/host/status，只用当前上下文与三秒内的窗口缓存；可见时五秒读取，隐藏休眠停止。导出包含无身份的权限三态/窗口状态；原生标识与游戏编号不进入该DTO。主动UAC和显示模式仍待完成，见[HOST_ACCESS.md](HOST_ACCESS.md)。

Sidecar 资源诊断在 Go 的独立 worker 中统计实际启动父进程及可读后代，以覆盖 Electron/渲染器/GPU与Go；创建身份固定、错误不缩小范围，只在已连接 InProgress 每五秒运行，导出只有聚合值。源码启动器的树不当作正式 Electron 实测，见 [HOST_RESOURCES.md](HOST_RESOURCES.md)。

客户端侧栏由LCU私有身份验证Ux进程树；每个Runtime的GameBinding复用该根核验游戏目标，按住键工作任务与私有交互/焦点接口共用目标。Frame和hold事件只携带连接/对局及状态版本，bootstrap和Electron拒绝旧上下文；原生身份不出Go。连接编号本身不是归属证明；12月8日管理员训练营已核验Ux/游戏同级归属，其他拓扑及实机条件仍待补测。见 [HOST_CLIENT_BINDING.md](HOST_CLIENT_BINDING.md)、[HOST_GAME_BINDING.md](HOST_GAME_BINDING.md)。

Vue 产品组件只依赖 apiClient/desktop 适配器。Electron 通过隔离 preload 调用，读取取消按窗口 ID 传到 Go context；旧 Wails 通过单一懒加载 legacyDesktop 兼容，生成绑定未手改。Electron 主窗和 hud.html 分别装载现有 App/AuxiliaryApp，独立输出 dist-electron 并使用禁止直接联网的 CSP；全端与 HUD 重构设计母版已定稿，并在 `frontend/src/design/` 落地统一 Token 与跨窗口状态契约，正式 Vue 模块按批渐进替换中。

Electron 管托盘、双窗、快捷键、隐藏页状态合并与几何工作区恢复，Go 管持久设置、物理按住键、可信客户端边界和焦点归还。按住/预览纯穿透且不可聚焦；显式切换才进入交互，不使用 forward:true。私有 focus-game 仅在前台仍为当前 HUD 时归还游戏，不能在 Alt+Tab 后抢回焦点。断线先隐藏辅助窗，bootstrap 后恢复；连续三次失败或子进程/渲染器崩溃退出候选，不自动重放写动作。

`windowstate.Frame.access` 给出自身/已核验客户端/游戏的只读提权状态，失败为 unknown；五秒三槽缓存且按进程/窗口失效，查询不进入输入回调。只读诊断面板与脱敏导出已接入，主动UAC、全屏模式识别和 G3 待完成，见 [HOST_ACCESS.md](HOST_ACCESS.md)。

Sidecar 中的 `internal/livegame` 在已连接且有比赛 ID 的加载/对局阶段读取固定回环 2999 接口，按连接、本人和比赛代次拒绝迟到结果。输出不含玩家身份。已接当前攻略核心序列、本人已购/升级去重及配方组件补差价，按版本/模式隔离，通过 `live.snapshot.buildAdvice` 输出；没有新增攻略网络请求或 HUD 布局。娱乐模式、威胁克制建议及提示时机仍待实现。生产计时规则继续 `rulesStatus=unverified`，权限/UAC 和 G1–G4 待验收。字段、公共目录维护与边界见 [LIVEGAME.md](LIVEGAME.md)。

预览下载按 dev 完整 first-parent 历史选已发布包，历史 CI 重跑不能用较晚发布时间回退入口。更新器优先使用官网下载清单的有界 sourceCommits 判断同版本方向；序列不足才做固定仓库、有界 GitHub 比较，未知不安装。新发布脚本写入前/公开前检查 dev；历史旧脚本不能追溯修改，因此官网与客户端同时保留方向校验。见 [安装更新](INSTALLATION.md)。

| 模块 | 当前职责 |
| --- | --- |
| `internal/core` | 可空业务模型、身份/战绩/时间线解析与纯统计；不依赖 UI |
| `internal/lcu` | lockfile/有限进程信息发现、固定回环 HTTP 和定向事件流；鉴权只在内存 |
| `internal/source` | 国服来源组合、SGP 会话/并发/冷却、身份核验与归一化；可选 Profile、Scout、分页、详情、时间线与分组能力 |
| `internal/engine` | 阶段编排、手动优先调度、准备任务、缓存及有序快照发布 |
| `internal/actionlane` | 用户开启的动作会话取消、换代失效、总时限及有界许可 |
| `internal/readycheck` / `postgame` | 各自业务状态机和动作前后客户端核验；不合并为通用自动点击器 |
| `internal/guides` | 公共模式/英雄攻略、内容归一化、限时任务和公共缓存 |
| `internal/companion` / `hold` | 窗口资格与贴靠、按住输入门控；不读取玩家资料 |
| `internal/apperrors` / `diagnostics` | 固定中文错误码、脱敏聚合与本机显式导出 |
| `frontend/src` | 概览、战绩、资料、对局和辅助设置；按身份与独立时间合并已有结果 |

`main()` 只做 WebView2 前置检查、创建生命周期、传入资源和运行。`desktopApplication` 显式持有桥接、窗口、监控和取消依赖；`desktop_app` 负责组装/托盘/关闭，`desktop_controls` 负责侧栏与设置，`desktop_workers` 负责事件转发和启动任务。单实例检查早于服务创建，重复启动只唤起已有实例；关闭时先取消工作，再停监控和保存设置。

局内引擎通过 [LiveReviewStore](../internal/core/live_review.go) 发布一份不可变的匿名评价，发布和读取都复制英雄列表。进入赛后时，Engine 在账号和对局守卫内按连接与局号读取并冻结评价，结算请求只补战绩。这样等待结算、请求失败和成功时都能保留本局判断。切换账号或连接时按原有守卫撤回，局内写入与赛后读取不嵌套对方的锁。

Engine的独立锁组件包括：`eventSubscription`管理事件取消/序号/重连与唤醒，`groupingState`持有分组scope/匿名字段/标签与单轮取消，`reviewState`持有候选/冻结复盘/账号与结算令牌，`playerCache`持有五表内存缓存，`preparationState`持有房间/选人准备的取消/令牌/期限/次数/优先玩家，`initialMatchPreparation`持有开局单轮资格/取消/版本/比赛/令牌，`querySession`持有手动查询独占槽与首页子任务取消，`scoutPreparation`持有独立统计范围/令牌/预算/报告/游标与发布节流，`historyRecovery`持有重试episode、合并后台任务与本机更新队列，`rosterDiscovery`持有本地身份发现就绪窗口/次数/完成状态，`clientDiscovery`持有十秒一次的发现节流，`snapshotPublisher`持有32条有序队列和单回调worker。复盘发布后只读，更新替换外层值；固定Engine→组件锁序，来源/磁盘I/O、引擎发布和回调均在组件锁外。Engine保留连接/阶段/身份/比赛守卫，字段由59经51、45、41、37降为30，再由查询会话降为29、名单发现降为28、客户端发现降为27、发布器降为26；开局状态原已为单字段，改为独立锁后字段数未变。独立统计原已为单字段，独立锁迁移未减少字段。手动查询数据编排已移至`playerQueries`，通过显式`queryState`与scheduler依赖调用；S2按职责归属结项：26个字段包含18个显式组件/依赖和8个需要同一把锁核验的核心字段（mu/client/snapshot/clientVersion/accountIdentity/phaseEpoch/phaseHint/champEpoch）。建议不超过20的数量目标未达到；超长编排函数仍按Q2继续拆分。

近期表现分析由core从既有页派生匿名比较指标，再在精确队列近30天内聚合；报告modelVersion=7，五马分析version=5（近20场、scoreScale=2.8），同队按80/68/52/40基础档位向下顺延（纯牛马可多人，BUG-0164），个人页直接用基础档位；比较基准排除本人，旧v3/v4归档保留当时解释。teambrief.Controller独立持有默认关闭的选人简报配置、瞬态会话、八秒冻结/取消和一次发送许可；T0由选人事件直接启动，在账号/名单I/O前开始；Engine每页写入同步更新简报内存，Wails推送独立节流；任务捕获发送接口，版本失效取消。历史SGP通道6槽，其他4槽，固定五席与队列FetchStatus区分未完成/成功/本模式无记录/错误，变化经有界通知通道回到引擎，无锁内来源I/O。加载与局内复用评级，不对实时对局评分，规则与协议见[PLAYER_RATINGS](PLAYER_RATINGS.md)。上段26字段为S2结项时统计，后续自动化/就绪指标/历史存储/简报组件增加不回写历史结论。

## 阶段与并发

内部使用 `Stage` / `Phase` 与集中行为表，对外 Snapshot 保留原字符串。未知 Phase 按 idle 展示，未知 Stage 失败关闭。每次连接/账号变化递增版本、取消旧任务并隔离旧缓存；阶段、订阅和任务各有独立序号，排队前、取调度槽后和写回前拒绝迟到结果。

| 场景 | 读取与展示 |
| --- | --- |
| 未连接 | 保留旧资料并标旧；首页提供三步连接指引，不自动查玩家 |
| 空闲 | 当前账号首批资料按连接/账号准备，单次最多12秒；首次失败最多恢复两次/60秒，可见空闲且不忙时执行，不靠重复快照续预算；已有历史只补资料 |
| 房间/排队/接受/选人 | 准备实际可见身份，历史优先、可选资料随后；选人事件合并唤醒，轮询仍作兜底 |
| 加载/局内 | 有界刷新本地名单，正式开局/局内启动只补齐缺失资料一轮；不持续自动扫描玩家 |
| 结算 | 冻结本次运行最近一局；完整结果允许最多 3 次/15 秒有界同步，非游戏阶段才读详情 |

快照由`snapshotPublisher`在单worker上按队列顺序回调；队列32条，满时丢最旧一条并排入最新快照，保持原策略。Engine在自己的锁内深复制快照后入队，回调不持Engine或发布器锁，慢界面不阻塞轮询；没有回调时不创建队列/worker，也不复制发布快照。

阶段流每连接至多一条；选人流只在选人阶段存在。失败后同连接一分钟再试，事件与轮询共用阶段核验，不订阅全量账号/战绩事件。阶段内容、玩家身份和事件正文不进入诊断。

玩家任务经 `requestScheduler` 串行执行，手动操作可取消低优先级自动读取并取得优先权；本机阶段/名单探测不被慢历史请求阻塞。来源层的历史/段位/详情/组队各最多 4 个远端在途请求，等待可取消且计入原预算；这不是引擎自动扩大并行查询许可。

`playerQueries`负责手动历史读取、缓存命中、失败保留与可选资料编排；`queryState`仅提供受保护的值读取、姓名/资料能力及原子提交，服务不持Engine指针，不在会话锁内调用来源或状态端口。Engine提交时继续核对首页guard、连接/代次和较新的资料时钟。

手动查询共用`querySession`的一个独占槽，沿用12秒及调用方更短的context期限，忙时立即拒绝；玩家头像的最新导航意图可通过只读WaitForQueryIdle等待旧worker归还槽后再开始；任务取消后仍由原worker退出时释放槽。只有已核验、空闲且无缓存的首页查询创建额外子context，离idle/换连接/退出只取消该子任务，不取消其他手动查询或父context；原身份/阶段/代次守卫留在Engine。

本地名单读取预算由`rosterDiscovery`拥有。每个加载/正式游戏就绪窗口最多三次，加载→正式游戏仅在名单未完整时续窗；已完整后停止自动读取，同局手动刷新不续窗，新比赛或离局才按原规则重置。Engine在调用前后核验阶段/连接，组件不读来源、不发布快照。

准备首批历史与完整独立统计是两条任务：首批房间/选人与开局各沿用 10 人/45 秒边界；独立 Scout 按[SCOUTING.md](SCOUTING.md)的 180 秒、500 页合计预算逐人发布。12 小时/30 天/当前赛季范围不从列表“最近 N 场”推算。渲染、换主题、悬停、换英雄、快览显隐不重启准备。

房间/选人准备由`preparationState`独立管理历史最多两次/人、资料一次/人且最多十次、45秒窗口及两秒阶段失败冷却。工作函数只编排姓名/阶段/历史/可选资料，保留原单次预算与手动抢占退还次数；换英雄或普通快照不续窗，房间新增已知成员按原规则延长可恢复窗口，已在运行的context不改期限。资料资格按记录而非按PUUID汇总，避免重复记录把新旧连接资格串用；结束与写回仍核对原令牌。

开局状态独立消费每局一次的准备资格，同局断线重连不续轮；等待正式开局与最多三次本地名单发现后才领取资格，空目标也消费该轮。工作期限仍45秒，最多十人、每人一次缺失姓名/首批历史，历史每次4秒，可选资料只用余量。离局取消保留已消费标记，只有不同比赛ID才获得新资格；完成须同时匹配version/game/token，旧任务不能取消新局。共享Run父context与45秒子context分开，开局结束不会停止独立统计、分组和历史恢复。

独立统计状态由`scoutPreparation`管理，Engine仍负责当前来源、阶段/身份核验及发布。阶段切换消费旧token并保留部分报告，换号清缓存/游标；正式结算丢弃旧游标。保存每页游标与报告一样复核连接、scope、token及阶段，阻止旧任务在清空后重新写入；游标快照复制slice/map后才交给worker，发布报告只读。选人使用我方五路独立游标，快玩家可先读下一页；其他阶段两路worker。原子页预占、180秒/500页/十身份、五分钟复用及首份/终态及时推送继续执行。

历史恢复由`historyRecovery`独立管理每身份两次/一分钟、单次最多6秒的重试episode，以及最多64个按身份合并、12秒的后台首批任务。Engine在排队前、取槽后和写回前继续检查阶段/连接；恢复状态锁不包围来源I/O、缓存落盘或发布。完成按任务实例清理，取消仅退还旧任务额度，不释放后来任务；换连接清空任务表但保留原64条本机更新通道。

## 来源与失败处理

身份仅接受当前客户端核验的 PUUID，姓名清理不改变有效内部字符。LCU 别名查询使用结构化名称/标签并核验唯一结果；名单不完整不伪造对手，不从姓名反推身份或从查询失败推断隐私。

同连接同身份的重叠SGP首页按消费者合并在途读取，消费者独立取消，最后一个退出才取消来源请求；已完成首页下次仍检查最新记录。历史首页和后续页统一优先 SGP SUMMARY，SGP 不可用时首页可回退 LCU；LCU 偏移不可靠，回退范围上限不表示账号历史终点。段位优先 SGP rankedStats，使用 league-session；SUMMARY 使用 entitlements，两类令牌独立合并/短缓存并在换号清除。SGP 只接受客户端当前大区匹配的固定腾讯 HTTPS 地址，正常证书校验、禁重定向/代理、8 MiB 响应上限。LCU 固定本机回环，目前仍使用自签名兼容传输；严格根证书验证属于尚未完成的 S9，不能宣称已实施。

SGP 认证/限流/服务错误进入共享冷却：5/15/45/60 秒基线加 0–20% 非负抖动，本机上限 60 秒，服务端更长 Retry-After 优先。并行迟到成功不能清除较新的冷却，重叠拒绝不能缩短等待。无内部无限重试；有限恢复和旧资料策略见 [DATA_RECOVERY.md](DATA_RECOVERY.md)。错误只按固定目录展示，协议见 [ERRORS.md](ERRORS.md)。

详情与时间线校验比赛和参与者，不从摘要反推过程。打开单场详情即授权读取双方记分板；时间线/出装过程仍需显式读取。只有完整标准 5v5 且字段齐全才计算团队占比；缺失显示未知，明确零保留，重开不计作失败。数据来源对照工具仅在显式测试中编译启用，见 [PLAYER_DATA_AUDIT.md](internal/PLAYER_DATA_AUDIT.md)。

## 缓存与数据边界

- `playerCache`只负责内存：玩家及资料冷却上限各64、详情32局、时间线8局，保留既有容量到达时的重建规则，与SGP页LRU分开。别名和玩家原子读写，换连接统一清空五表；磁盘恢复不刷新fetchedAt或绑定别名，持久摘要写入由Engine在缓存锁外执行。各读取入口仍核验原连接版本及五分钟时效。
- Participant/Profile/Scout 以内存时效复用，各字段保留自己的成功时间和本次状态；失败不刷新旧值时间，不把缺失负场补零。完整 ID/已选玩家的过期已核验历史立即显示，复用合并的 12 秒低优先级刷新；显式强制刷新仍同步执行。
- `history-cache.json` schema 3 最多 8 MiB、64 身份/每人 50 页；仅保存去姓名的 HistoryPage 摘要和匿名英雄阵容。身份索引使用独立 0600 本机随机密钥的 HMAC-SHA256；不含原 PUUID、Riot ID、姓名、授权、Profile、Scout、详情、时间线或原始响应。重启必须重新核验身份才命中，旧 schema/坏文件/坏密钥在本轮重建。
- 持久化对深拷贝快照在锁外编码；临时文件写入、同步、关闭及最多 3 次 Rename，任一步失败只计固定诊断并保留可用内存。身份更新时淘汰旧偏移，避免新增比赛后的页错位。
- SGP 内存页为 512 页/15 秒 TTL LRU，64 个玩家首页游标单独淘汰；首页变化只失效该玩家页，并拒绝旧在途分页回填。授权和 HTTP 不在缓存锁内进行。
- OP.GG 缓存只包含公共英雄攻略；请求仅包含模式、英雄、分路、对位和语言，不发送玩家/房间/对局身份或 LCU 授权。内容任务 8 秒、HTTP 5 秒、失败冷却 30 秒；关闭攻略会取消在途读取。来源、模式兼容、7 天缓存和版本参考见 [HERO_GUIDES.md](HERO_GUIDES.md)。
- 设置只保存本机非敏感偏好；主题在 WebView 本机存储。诊断无自动遥测/上传，只显式导出固定聚合；导出报告由用户手动管理，不后台轮转删除。分组码只在内存，不写缓存、设置或报告。

## 前端与窗口

首页只按 Snapshot.selfKey 展示已核验当前账号，查询标签与当前对局独立。筛选的最近 N 场、每页 20 场和独立累计统计是不同口径：按需扫描的样本最多 1000 条混合记录/90 秒，远页跳转每轮最多 5 页/15 秒，可停止、缓存复用且不阻塞搜索/详情。常用英雄在左列、熟练度上方；首页战绩自然增高。快照与详情按连接编号和各自时钟合并，不污染另一个玩家或工作区。

主窗对局室分别展示当前资料与最近复盘，新房间不覆盖上一局归档。辅助侧栏与局内快览共用一个懒创建 WebView；贴靠优先客户端左侧外部，再选右侧，间距可缩到零，两侧不足才窄入口/显式内覆，不移动客户端。加载/开局具备资格且游戏前台、名单可展示时自动一次 6 秒；重连不补弹。窗口政策见 [COMPANION.md](COMPANION.md)。

按住快览仅处理已配置键，回调只原子更新并投递单槽信号；前台查询在工作任务执行，始终传递原按键。临时窗口非激活/鼠标穿透，保护失败不显示；手动窗口可交互。主窗/托盘不依赖全局热键，原生焦点、DPI 与反作弊仍需游戏电脑验收，见 [HOLD_INPUT.md](HOLD_INPUT.md)。

自动接受、跳过点赞、返回和排队均默认关闭，唯一设置入口为游戏辅助页，可一键停用。动作前复核客户端状态，写后读核验，不模拟输入、不替用户选英雄/奖励/点赞对象，不因错误盲目重发；每轮取消持久跳过。细则见 [AUTO_ACCEPT.md](AUTO_ACCEPT.md)、[SKIP_HONOR.md](SKIP_HONOR.md) 与 [POST_GAME.md](POST_GAME.md)。

## 验证与交付

[TESTING.md](TESTING.md)列出自动与显式实机入口。[ENVIRONMENTS.md](ENVIRONMENTS.md)区分开发机、Windows runner 和游戏电脑；portable 不生成绑定或产品，Windows CI 经统一 `build.sh` 完整验证、构建和审计，成功dev构建自动提供[下载包](CLOUD_BUILDS.md)，保留14天；随后独立发布任务将同批验证产物发布为按提交命名的预发布 Release；附件不受14天保留期影响，不自动部署。工具链和更新配置见 [DEPENDENCIES.md](DEPENDENCIES.md)；Dependabot 需默认分支含配置才激活。

原生/真实客户端验收、干净 Windows 安装、发布证书及整局 FPS/延迟仍单独记录于 [ACCEPTANCE.md](internal/ACCEPTANCE.md)、[INSTALLATION.md](INSTALLATION.md)和 [PERFORMANCE.md](PERFORMANCE.md)。自动化结果不冒称真机通过；当前 S9/S10 的未完成部分以[优化清单](internal/OPTIMIZATION_BACKLOG.md)为准。

数据响应改造的当前浏览、资料分段、强化先发布、匿名时长与集中验收见[DATA_RESPONSE.md](DATA_RESPONSE.md)。
