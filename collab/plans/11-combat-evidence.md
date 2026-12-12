# HUD 战斗免打扰可行性 · 2026-12-12

基线 ad047a0。按 [D 方案](10-d4-assessment.md) 评估自动场景卡。结论是保留常驻原位刷新和主动快览。存活时暂不依据计时器自动弹出卡片。已有 HUD 检查中的 confirmed_quiet 是合成输入，真实产品还没有可信来源。

## 公开证据与边界

- [Riot Live Client Data API](https://developer.riotgames.com/docs/lol#game-client-api) 提供游戏内回环服务，运行版本可从本机 /swagger/v3/openapi.json 核验。本轮没有游戏客户端。公开[数据样例](https://static.developer.riotgames.com/docs/lol/liveclientdata_sample.json)只有一席，含 currentHealth、maxHealth、resourceValue、isDead 和 respawnTimer。[事件样例](https://static.developer.riotgames.com/docs/lol/liveclientdata_events.json)共 15 条。两份样例均未找到名称含 combat 的字段，不能据此排除其他版本有额外字段。
- 事件样例中 Ace 有 AcingTeam（1/1），DragonKill（2/2）和 BaronKill（1/1）有 KillerName。前者提供核验团灭阵营的线索，后两者不能直接当作队伍字段。事件发生也不能证明本人已脱战。当前 internal/livegame/raw_types.go 仅保留事件编号、类型、时间；inventory.go 未采集血量或死亡状态。若后续验证归属，只在后端短暂匹配并输出匿名结果，缺失或歧义时不认定。
- [Overwolf LoL GEP](https://dev.overwolf.com/ow-native/live-game-data-gep/supported-games/league-of-legends/) 列出累计对英雄伤害、累计承伤、死亡和复活。累计承伤也可能来自小兵，累计值不变仍可能在拉扯。未见可靠的本人脱战标志，不为该目标引入额外运行时。未验证国服适配。
- [lol-death-replay](https://github.com/robinwibom/lol-death-replay/blob/c811f9e27f489fafe33c536aa1933ecd5d6f757a/src-tauri/src/live_client.rs#L72-L84) 用本人死亡标志和复活时间。[同文件回溯逻辑](https://github.com/robinwibom/lol-death-replay/blob/c811f9e27f489fafe33c536aa1933ecd5d6f757a/src-tauri/src/live_client.rs#L161-L210) 用参与者重叠和 10 秒击杀间隔还原死亡前片段。这个间隔不适合作为安全弹窗阈值。
- [Flamed](https://github.com/galpodlipnik1/Flamed/blob/3545dbca1b87de57806ad886f3b878ec611fdac0/src-tauri/src/lol.rs#L470-L485) 以 ChampionKill 和本人受害者匹配触发死亡处理。两项均为公开源码审阅，没有独立运行、准确率或延迟验证。
- [Riot 产品规则](https://developer.riotgames.com/docs/lol#game-policy) 对未知局内信息和替玩家做决定有限制。技术可得性不代表允许上线，仍需核对产品注册和国服要求。

## 可复核试验

运行 python3 collab/plans/11-combat-evidence.py。可追加上述两份 Riot 公开样例的本地路径，按数据、事件顺序传入。只打印字段计数，不提交输入。样例 SHA-256 分别为 d754b6c27edf950679dd9478742a8c4b9402e70101a3b46764c28f2aeafd72d3 和 ef4fceba0589c31c2ecae12c8ff4acece92e9516b7dc541f4a73e7743333044e。

每秒观察血量、资源、死亡和击杀计数。构造安静、无伤追逃、两帧之间掉血又恢复、最后一次采样后 100ms 重新交战四类轨迹，在末次采样后 200ms 尝试展示。分别等待 3、5、10、30 秒。四个窗口中，静默即安全的办法均放行全部四种轨迹。既有未知状态保护均阻止四种展示，包括真正安全的一例。此为可辨识性反例，不能换算成线上误弹率。即使提高频率，也无法区分相同轨迹的安静与追逃。

## 建议与下一步

1. 战斗信号只用于阻止自动展示。无信号、失焦、重连和过期一律不放行。重大事件可以重算，不自动新增提示；海克斯选择保留主动查看路径。既有常驻区不改变尺寸，玩家可主动展开。不擅自修改语音设置。
2. 如需研究阵亡期间的选择性展示，先独立验证本人归属、死亡状态与复活倒计时一致性、死亡后仍可操作的英雄、复活机制、切屏及连续团战。阵亡也可能在观察队友，暂不自动展示。商店打开、回城完成均没有在本次样例确认，不作为触发器。
3. 下一步可在已有匿名探针上只统计字段可用性、状态冲突和更新间隔，另用有标注的国服排位、海克斯回放核对首次交战至提示撤回时延及错误出现次数。探针单独无法证明玩家正在战斗。统计需同时记录总场景数、漏提醒与误弹，不用合成回放替代实机。
