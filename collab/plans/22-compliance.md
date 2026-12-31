# LeaguePingo 国服发布与局内功能政策核查

2026-12-13，基线 bc76342。仅查公开页面及代码。没有访问开发者账户、提交申请、向外发送资料或改动发布。以下为工程风险评估，不能代替权利方对具体版本的书面答复或法律意见。

## 需要分别核实的三件事

1. **国服工具与分发。** [腾讯游戏许可及服务协议](https://game.qq.com/contract.shtml)第 6.4 条以“除非法律允许或腾讯书面许可”为前提，第（4）至（6）项涉及数据处理、工具接入、软件运行效果，以及未经授权第三方软件的使用、制作、发布和传播。第（7）项还涉及素材使用。免费、默认关闭、只读和 GitHub 预发布均不能单独证明已获许可。该条没有逐一列出 LCU、SGP 或 2999 的许可结论。现有外发版本也需核对，不能只审未来 HUD。
2. **WeGame 接入。** [WeGame 软件许可及服务协议](https://www.wegame.com.cn/contract/)第 8.2 条第（4）至（7）项对 WeGame 软件和服务另有限制。区分“玩家用 WeGame 启动游戏”和“助手实际访问或干预 WeGame”两种情形。不能仅凭同机运行认定违规，也不能借用官方助手的权限。[开发者入口](https://developer.wegame.com/)公开访问转登录，[平台首页](https://www.wegame.com.cn/)列出发行和测试入口。本次未核实有面向独立 LOL 助手的公开自助许可。
3. **Riot 登记与功能政策。** [LoL 开发文档](https://developer.riotgames.com/docs/lol)规定服务玩家的产品需登记并保持资料最新，即使不用正式 API。LCU 缺少官方支持保证，文档要求告知端点及用途。[API 条款](https://developer.riotgames.com/terms)的 No Partnership or Endorsement 说明登记不构成背书。[开发者门户](https://developer.riotgames.com/docs/portal)要求公开使用 Riot Web API 的产品申请生产密钥，开发和个人密钥不能支撑公开测试。不能推导出本地 2999 需要生产密钥，或生产密钥可以覆盖 SGP 和腾讯国服。Approved 或 Acknowledged 在变现条件中出现，不能替代逐项审核。

## 功能分级

依据 [LoL 政策](https://developer.riotgames.com/docs/lol)的 Game Integrity、Approved 和 Unapproved Use Cases、[通用政策](https://developer.riotgames.com/policies/general)及[第三方应用说明](https://support.riotgames.com/en-us/riot/events/third-party-applications)。下表的处理建议尚未改变产品。

| 范围 | 依据及建议 |
| --- | --- |
| 个人赛后复盘、汇总统计、赛前已知的静态攻略 | Riot 有相近的生产密钥获准用例。优先做原型。数据来源、国服分发、素材和账户权限仍需核对 |
| 五马与选人分析 | 刻意隐藏者禁止识别或分析，仅删姓名仍可能分析隐藏者。公开玩家的评级也需单独说明，避免构造替代排位的 MMR/ELO，不将内部评分包装成官方实力排名 |
| 自动接受、跳过点赞、返回、排队、自动发简报 | [官方支持页](https://support.riotgames.com/en-us/riot/events/third-party-applications)指出代操作风险，未逐一裁定这些大厅功能。优先向双方逐项确认，未核实前建议暂停扩大分发这些写入能力。默认关闭只控制执行，不解决许可 |
| 2999 可见事实、计时、动态装备解释 | 可读取字段不代表可实时展示。逐项说明游戏原有可见性、时间精度、是否新增本局信息及是否指示行动。明确获准前建议只做离线验证。静态主流装备选项与自动判断当前应买什么分开 |
| 双方核心、黑马、威胁排序、自动战术播报 | Riot 支持页将局中替玩家下结论列为风险，LoL 政策拒绝新增此前未知的本局信息及替玩家决策。沿用[离线验证](21-route-evidence.md)，暂不建议上实时 HUD。热键、语音和“仅供参考”不改变内容性质 |
| 迷雾位置推断、敌方大招追踪、海克斯强化胜率 | 不做隐藏信息还原。LoL 文档明确举出敌方大招冷却追踪，包括手动方式。强化胜率展示限制覆盖网站、应用及浮窗。可先研究不含胜率的静态机制说明 |

[Mobalytics](https://mobalytics.gg/lol/glp/app-download)提供自身合规表述，[Porofessor 的 Overwolf 页面](https://www.overwolf.com/app/trebonius-porofessor.gg)有平台合规说明。[Riot 支持页](https://support.riotgames.com/en-us/riot/events/third-party-applications)称无法提供完整安全名单。本次没有获得上述产品逐项获批文件或适用于国服的许可，不能据其宣传承诺免封。

## 本仓库应提交的核对材料

- 以实际外发构建和候选构建分别列清单。[设置](../../internal/settings/store.go)中自动化默认关闭。核对[接受](../../internal/lcu/ready_check.go)、[点赞流程](../../internal/lcu/honor.go)、[赛后继续](../../internal/lcu/post_game_sequence.go)、[返回和排队](../../internal/lcu/post_game.go)、[聊天](../../internal/lcu/analysis_brief.go)。说明触发、取消、频率、受众及是否代操作。按实际语义分类，别把所有 POST 都算作动作。
- 单列[国服历史](../../internal/source/sgp_session.go)、[局内指标](../../internal/livegame/timeline.go)和拟接入的韩服历史来源。列出字段类别、用途、缓存期限、清理时机和展示对象。仅提交匿名流程图和模拟截图，不附玩家资料、凭据、原始响应或命令行。
- [设置页文案](../../frontend/src/uiText.ts)已有 [Legal Jibber Jabber](https://www.riotgames.com/en/legal)素材声明。另核对开发者政策要求的显眼声明，当前措辞未覆盖其完整原文。适用时在保留原素材声明的基础上增加以下文本，并对照[既有素材评估](../../docs/RIOT_ASSET_PACKAGING.md)复查打包范围。

> LeaguePingo is not endorsed by Riot Games and does not reflect the views or opinions of Riot Games or anyone officially involved in producing or managing Riot Games properties. Riot Games and all associated properties are trademarks or registered trademarks of Riot Games, Inc

### 当前 dev 的 LCU 动作清单

以下未标方法的路径为 POST。符文页动作见[固定接口实现](../../internal/lcu/runes.go)。路径不带真实会话参数。未证明各发行版本或宿主都会调用。

| 路径 | 功能及核实点 |
| --- | --- |
| GET `/lol-perks/v1/pages`、GET `/lol-perks/v1/inventory` | 用户点击后读取页面和可用容量，不记录页面清单 |
| POST `/lol-perks/v1/pages`、PUT `/lol-perks/v1/pages/{id}`、DELETE `/lol-perks/v1/pages/{id}` | 仅用户显式点击触发，非自动写入。新建或更新可编辑且可删除的 LeaguePingo 前缀专用页。仅 PUT 返回 404/405 且重新确认原页时才删除该专用页并重建，满页不替换个人页 |
| PUT `/lol-perks/v1/currentpage` | 仅用户显式点击触发，非自动写入。使用已写入的数字页 ID 切换，未确认时提示手动选择，不重试 |
| `/lol-matchmaking/v1/ready-check/accept` | 确认匹配，核实由程序代为接受的许可 |
| `/lol-honor/v1/ballot` | 跳过点赞，核实无投票对象的提交流程 |
| `/lol-pre-end-of-game/v1/complete/missions-celebration` | 继续赛后任务展示流程，需与返回大厅分开说明 |
| `/lol-lobby/v2/play-again` | 赛后返回房间 |
| `/lol-lobby/v2/lobby/matchmaking/search` | 自动开始下一轮匹配，单独说明倒计时和停止方式 |
| `/lol-chat/v1/conversations/{id}/messages` | 选人简报，需说明发送对象、频率和玩家分析内容 |

## 对外核实草稿，尚未发送

- [腾讯英雄联盟客服](https://kf.qq.com/product/lol.html)可用于询问主管渠道。建议提问“LeaguePingo 是面向国服 Windows 发行的免费独立助手。请问哪个部门受理第三方工具书面授权？能否分别确认本地 LCU 只读、国服战绩查询、2999 本人可见数据、静态浮窗、客户端自动操作及聊天发送的适用规则，以及 GitHub 和国内对象存储分发需要的许可？”
- [WeGame 联系方式](https://www.wegame.com.cn/contact-us/)提供反馈和人工服务。建议提问“玩家从 WeGame 启动英雄联盟，独立助手与游戏客户端通信并使用独立桌面窗口。哪些行为属于接入 WeGame？是否有独立工具审核渠道和接口限制？若涉及直接读取 WeGame 数据将另列说明。”
- [Riot 项目登记](https://developer.riotgames.com/app-type)需登录。先核对是否已有项目，再新建或更新，附端点用途表。建议询问 “Which of the attached features are permitted for a Windows companion targeting mainland China? Please review lobby automation, team chat, visible live facts, live carry assessments, and post-game analysis separately. Which regional approvals are also required?”

记录答复日期、回复主体及权限、适用地区、产品版本、功能和分发渠道。普通客服指路、未回复、登记回执均不作为许可。当前登记状态、腾讯书面许可和区域适用范围未知。后续无需账户即可继续整理匿名端点清单和离线回放。

### F8 选人自检（只读）

- 复用 `GET /lol-champ-select/v1/session`，按本人席位读取两个召唤师技能和分配位置。
- 仅选人时读取 `GET /lol-perks/v1/currentpage`，核对当前主系与基石，手动应用后重读。失败显示手查，不修改符文或技能。

### F9 局内速览和复盘

Wails 与 Electron 复用本地 2999 的 `GET /liveclientdata/allgamedata`，420、440 记录匿名判断，2400 仅用公开攻略与已观测的装备、击杀参与变化。上述模式的局内读取独立于语音开关。LiveSnapshot 只读进程内缓存，无额外 LCU 访问，无截图、注入或实际三卡识别。
