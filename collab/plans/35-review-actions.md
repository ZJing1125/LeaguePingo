# 35 · LeaguePingo 审查后纠正与完善清单

审查基线为 [dev · de92c96](https://github.com/ZJing1125/LeaguePingo/tree/de92c96)。首批实现见文末执行记录。以下复选框跟踪**尚需交付的增量**，勾选时附实际证据。跨文档引用用「35 / R0.01」等编号，避免与历史治理 R1–R4、迁移 P0–P4 混用。

## 先做什么

当前表为唯一编辑入口，按[验收等级](../ACCEPTANCE_CRITERIA.md)记录整项进度。先解决已发现的玩家决策问题。独立验收与桌面预览可并行，已有数据足够继续工程工作。

<!-- handoff:start -->
|优先级|任务|等级|依据|下一步|
|---|---|---|---|---|
|P0|R1.01 真实事件可信度|L2|16.24 版 440 两份归档，重开无完整区间，中途局击杀 78/78、十席一致 11/15|复用现有归档查助攻跨窗偏差，420 仍未知，不向用户补采|
|P0|R1.02 跨窗口一致性|L2|BUG-0253 修复按住时区间残留和高密度撤回。420/440 合成桌面与快览各 662 帧通过 Electron 解析，400×320 和 780×480 撤回不移位|实机核对换局、失联和释放，保留无渐进加载约束|
|P0|R1.05 多途径终结能力|L3|BUG-0253 排除跨交战认领和无关联单杀补净胜。本局观察按核心标出有效转化次数。16.24 / 440 中途局四个起点均在 31:23 首次晋升|待独立观察者多局样本校准（R1.09）与单带/保护途径评估，保持单窗一致率不虚增|
|P0|R1.06 核心轮转与黑马|L3|BUG-0253 处决和未核验助攻不凑退出人数。新交战边界可撤回旧晋升及复盘，保持静默留任和三次合格团战缺席退出|待国服多局实机样本验证真实轮转频次与阈值校准（R1.09）|
|P0|R1.07 双方局势与威胁|L3|BUG-0253 快览原题头与桌面共用局势和可用趋势。未知时保留原题头，按住只撤回。成长仍未核验|待独立观察者多局样本校准（R1.09）与单带/保护途径补齐|
|P0|R1.08 本人状态|L3|BUG-0251 个人风险和团队转化分开去重，同一击杀可分别用于两类证据。保留五位置差异化提示|待国服实机核验真实分路与职责提示，保留证据不足状态|
|P0|R1.09 真实校准|L2|已限制不同策略使用同一批案例|由独立观察者提供分局标注和留出集，禁止自证|
|P0|R3.03 动态出装|L3|BUG-0216/0217/0221/0222/0236/0248 已覆盖重复受击与「近期多死 + 敌方实证核心」多威胁物理/魔法/混合倾向、800 金滞后出门装门禁、分路与后期保活取舍、闲置散件代价与按住撤回，Go/Electron 回归全绿|待国服实机核对真实团战出装节奏与非防装进攻转装评估|
|P0|R3.02 主流路线比较|L3|3c1fa5f 样本、背包、互斥与报价回归通过|独立复核原路线和备选的真实可购性，核对版本与缺口|
|P1|R2.05 对位教学|L3|BUG-0218 跨窗草稿合并、GuidePanel 换局重置与主动展开，且 BUG-0241 已将个人生存风险 `threat` 与对位教学彻底解耦|待国服实机核对跨窗关闭与开局移动受限信号，语音按 14-voice 另推|
|P1|R4.01 桌面设计评审|L4|2026-12-24 用户完成深浅/宽窄实渲染逐页评审：锁定 DESIGN.md 双主题、移除 Ctrl+K、移除主窗选人/载入大舞台、对局中改阵亡速览、赛后复盘扩容|按 R4.01 决议已推进 R4.02–R4.05 至 L3，待实机复核|
|P1|R3.01 来源与版本台账|L3|internal/guides/ledger.go + BUG-0249 `GuidePanel.vue` 页脚透出 `actualRegion`（韩服/国服/全球/区域未知）与降级标记，Go `internal/guides` 竞态与前端回归通过|待后续接入国服版本统计源后补齐国服直连覆盖|
|P1|R4.02 导航、查询与动效|L3|移除 Ctrl+K、窄窗侧栏可达、固定查询不丢舞台、BUG-0249 补齐 `Alt+←` 输入框防护与鼠标侧键 `button 3` 浏览器回归（`workspace-browser.cjs` 通过）|待 Windows 实机核对真机鼠标侧键与减弱动态观感|
|P2|R4.03 选人伴侣|L3|已覆盖 324 DIP、5+5 分阵营禁用、敌方已选、已核验符文技能与手查兜底、末秒换位/换英雄撤回与 0px 稳高回归|待国服实机选人验收（含真实计时字段与 DPI）|
|P2|R3.04 资源事件|L2|已核对 16.24 峡谷（Map 11 / CLASSIC）9 次史诗野怪末击（DragonKill×5、HordeKill×3、BaronKill×1，未知事件 0），并在 timers.go 补齐 StopAfterKills 与 BUG-0246 `eventsComplete` 断线残缺事件防护|待补核大龙二刷、龙魂/远古龙与先锋转大龙样本后统一激活（420/440 峡谷机制一致，无需按队列重复核验），生产 `DefaultRuleRegistry()` 保持空表（unverified）|
|P2|R3.05 生产计时接入|L3|BUG-0246 已替换 `runner.go` 固定 `nil` 规则，接入 `RuleRegistry(Patch, MapNumber, Mode)` 精确匹配、断线撤回与 U3 四态调度回归（Go 竞态 + Vitest 115/115 全绿）|用户确认全部野怪规则齐备后再统一激活，待 R3.04 补齐剩余样本后向 `DefaultRuleRegistry()` 登记|
|P2|R5.01 海克斯独立数据|L3|BUG-0247 完成 2400 四层数据隔离（个人实选、个人同局共现、公开版本强化效果与梯队来源台账、国服统计/官方协同暂未接入声明），`check-copy`/`check-styles`/Vitest/双构建与浏览器回归全绿|待接入国服海克斯版本统计数据源，并按 R5.02 推进三卡轻贴标实机可行性核验|
<!-- handoff:end -->

R1 的个人贡献归属、真实准确率和独立校准另记。下表是历史批次依赖，当前顺序以上表为准。

|批次|首先交付|结束条件|
|---|---|---|
|第一批|R0.01 定位 Windows 失败，R0.02–05 恢复操作入口和统一结果|同一代码版本有 Windows 检查结果，能在小窗操作、回大厅找回上局，跨页胜负一致|
|第二批|R1.01–04 建立可撤回的局内证据，R2.01、R2.03 用同一份数据走通 U3|给定回放可从事件追到按键首帧，断流、纠错、切局不会残留。先用合成数据，现场结果独立记录|
|第三批|R1.05–09 扩展判断，R2 完成位置及阶段调度，R3 补来源和出装|玩家能理解判断为何变化，缺少依据时主动沉默。各途径独立验收|
|第四批|R4 用同局证据完成桌面深读与复盘，R5 验证海克斯、Windows 和交付|新增界面经评审，实机结果按环境列出。发布与默认切换单独决定|

R0.07 已有回归基线。可并行核对 R0.06、R3.01 的剩余来源覆盖、R4.01 和 R5.01。现场任务不阻塞回放、契约、撤回和离线 UI 工作。任务中的依赖指验收所需前置结果。涉及未确认的界面，先做可交互预览。

**产品边界**沿用[已确认决定](32-decisions.md)、[设计母版](34-frontend-architecture.md)、[分析能力图](26-analysis-map.md)和[合规核查](22-compliance.md)。局内玩家无需切屏。U3 沿用 C 轻字幕与重点高亮快览。主窗负责准备、双屏深读、查询与复盘。保留 Go Sidecar、Electron、Vue 3 和 TypeScript 方向，当前默认交付仍为 Wails。敏感数据留在受限后端，禁止原始回包、身份、凭据进入测试附件。

## R0 工程纠偏与功能回退

[Windows 失败日志](https://github.com/ZJing1125/LeaguePingo/actions/runs/50129794224/job/154577020152)对应 `15a5aa0`，随后两次提交仅改协作文档。该次失败无法唯一归因，后续已复现缓存写锁阻塞。下列复现结论均限定在审查基线。

- [x] **R0.01** 攻略刷新失败时保留缓存｜工程｜无｜internal/guides/service_test.go:78–120、service.go｜拆分准备、缓存命中、强制刷新与失败回退，跟踪请求代次和状态顺序。用可控提供方区分等待超时、重复请求和晚到覆盖，避免只延长超时。｜断言 ready → loading → partial，已有攻略仍在。无缓存失败、换英雄取消、旧请求晚到独立通过。重复竞态与 Windows 构建都留记录。
- [x] **R0.02** 窄窗自动化入口｜工程｜无｜SessionRail.vue:125–134、202–209，App.vue，workspace-browser.cjs｜统一媒体查询与手动折叠状态。修复 1080、880 宽点击后 aria-expanded 为真却不可见，保证管理入口可达。｜1280、1081、1080、880 宽逐一点击，断言浮层可见或已进入管理页。验证 Esc、焦点归还、展开时跨断点、手动折叠和键盘操作。
- [x] **R0.03** 上局复盘与补同步｜工程｜无｜App.vue:83–87、531–532，MatchStage.vue，ReviewRoom.vue，internal/engine/review_state.go、match_review.go｜清理永远不会置真的 detail 分支。在新舞台保留上局入口，迁回 RefreshReview、完整战绩和赛前快照能力。以账号、连接、局号约束手动刷新。｜模拟直接回大厅后才结算、等待、部分、失败后重试、下一局、重连及切号。上局可找回，不覆盖当前舞台。局内禁刷，旧回包不能串局。
- [x] **R0.04** 统一重开和胜负｜工程｜无｜frontend/src/design/workspace.ts:84、matchStats.ts:31–43，internal/core/models.go:146｜舞台复用统一重开判定，去掉单凭 earlyEnd 判重开。本人无法唯一核验时保留未知，不按同英雄猜测阵营。｜普通模式覆盖 300 秒、301 秒、600 秒提前投降、缺时长、缺结果、双方同英雄和特殊模式。600 秒判负样例在舞台、历史及 Go 统计一致。
- [x] **R0.05** 海克斯统计分母｜工程｜R0.04｜HextechView.vue:20–68、matchStats.ts｜区分使用次数和有效胜负，统一排除重开及无结果场次。强化同局去重，显示样本量与个人来源。｜同局重复强化、重开、未结算、零有效样本、非 2400 混入均有断言。总览与单强化遵循同一有效局规则，零分母留空。
- [ ] **R0.06** 快速模式 480 契约｜现场｜无｜internal/core/scout_modes.json、history.go，internal/livegame/modes.go，presentation.ts｜对比 LCU 与 2999 的地图、队列和模式字段。审查时配置接受 SWIFTPLAY，局内分支仅接受 CLASSIC。先复核来源再调整。｜分别覆盖 480 两种字符串、490、未知地图和误配输入，保留 420、440、2400 回归。标明哪些组合已在国服观测，未知组合降级。
- [x] **R0.07** 验证记录与回归基线｜工程｜R0.01、R0.02、R0.03、R0.04、R0.05｜collab/README.md、scripts/verify.sh、frontend/tests｜在干净工作树复核。区分本地忽略目录的历史 Go 文件、Linux GTK 依赖和 Windows 攻略失败。新回归纳入现有脚本，记录跳过项。｜看板附对应提交、检查链接、失败阶段及未覆盖范围。未完成的 Windows 任务和发布不得标绿。

## R1 局内分析引擎

当前排位候选使用开局五马和两次独立净胜交战后的建筑或大型史诗资源转化。30 秒交战间隔与 120 秒统计窗分别服务于独立交战识别和区间诊断。时间接近不足以证明同一地点。实时规则以[局内引擎](../../docs/LIVEGAME.md#实时推进候选轮转)为准。参考[核心交接](18-core.md)、[终结途径](20-carry.md)、[纠错](30-corrections.md)。

- [ ] **R1.01** 真实事件可信度｜现场｜无｜cmd/liveprobe、internal/liveprobe/review.go、participation_audit.go｜按补丁、队列、模式分组收集匿名报告。420 与 440 分列，训练营单列。补齐来源延迟、重复、修订、无法匹配和缺席原因分类。｜按下文三项公式提供分子、分母、局数和缺失原因。另核建筑参与字段。损坏报告拒绝，零分母 N/A。没有现场报告时不报真实匹配率。
- [ ] **R1.02** 跨窗口统一判断契约｜工程｜无｜internal/livegame/snapshot.go、quickfacts.go、quickwire.go，electron/src/contracts.ts、quickGate.ts，useLiveGame.ts｜Go 输出同一版本的判断与依据摘要，包含对局代次、观测时段、阵营、英雄、状态、原因、有效期、撤回标记。主窗与 U3 分别投影，前端不重算核心。｜同局两端相同版本结论一致。换号、换局、时间回退、重连、补丁切换、迟到旧包、非法字段均隔离。休眠时不追加轮询。
- [ ] **R1.03** 独立交战与修订｜工程｜R1.02｜pressure.go、episodes.go、episode_revision.go、contribution_intervals.go｜合并候选与回放的去重依据。按事件标识、参与集合及时间复核同一交战，保留不确定状态。旧记录修订时撤回依赖它的结论。｜同团五杀、多塔和跨 120 秒边界至多贡献一次。两次独立交战可累计。补测 29、30、31 秒间隔、乱序、重复、同时异地不可辨、小兵拆塔与缺失助攻。
- [ ] **R1.04** 开局预期交接｜工程｜R1.02、R1.03｜opening_session.go、opening_binding.go、handoff.go、quick_focus.go｜个人五马独立定档，允许同档。双方分别建立预期，排除隐藏身份。开局后按可信局内表现接管，不改写历史评级。｜无历史、迟加入、换位换英雄、资料撤回、开局到期仍无局内依据时不造结论。先验消失与局内证据生效可以有空档。
- [ ] **R1.05** 多途径终结能力｜工程｜R1.03、R1.04｜carry.go、assessment.go、pressure.go、[贡献方案](19-contribution.md)｜按团战转推进、单带牵制、资源转化、先手机会与保护分别列可观测字段、反例和缺失策略。可证实的逐条接入，其他保留未知。｜为每条途径提供成立、反例、证据缺失和撤回回放。高 KDA、补刀上涨、一次推塔或队伍拿龙均不能单独认定个人核心。切换途径不继承旧贡献次数。
- [ ] **R1.06** 核心轮转与黑马｜工程｜R1.05｜handoff.go、reversal.go、quick_focus.go｜按游戏时间与阶段重评，分开晋升、维持、失势和证据过期。黑马需要可信开局参照与持续超预期贡献。｜回放 A → A+B → B+C → C、均势未知、开局核心失势、本人黑马、短时爆发后回落。资料不足不宣布单核，不把失联视作失势。
- [ ] **R1.07** 双方局势、威胁与短板｜工程｜R1.05｜assessment.go、summary.go、[局势对照](28-situation.md)｜分开发育、战斗、资源、成长、结构五维，输出当前五档与独立变化趋势。区分对方核心、对本人威胁与双方可观察短板。｜覆盖领先转均势、劣势反转、单核对多核、核心与威胁分离、不同位置受威胁不同。证据冲突显示未知，不推定动机、配合或胜负。
- [ ] **R1.08** 本人状态与正向反馈｜工程｜R1.07｜quick_focus.go、summary.go、quickhold.go｜保留近期存活与参与反馈，补本人位置、阶段、职责及趋势。每条只说可核实的变化，标注时段。｜相同击杀数下辅助保护、ADC 存活和中野节奏可有不同依据。无可靠保护记录时不虚构。死亡频率下降但完全脱战时不误报改善。
- [ ] **R1.09** 真实样本校准｜现场｜R1.01、R1.06、R1.07、R1.08｜[证据核对](26-analysis-evidence.md)、[回放](27-analysis-replay.md)｜按补丁和分路复核误合并、误拆分、错误晋升、迟撤回与未知率。分开校准样本和独立复核样本。｜记录样本覆盖和分歧案例，保留参数版本及回退方式。缺证据的途径只保留实验结果，不把模拟命中率当实测。

### R1.05 资源收尾证据

[两段结算](../../internal/livegame/contribution_intervals.go)复用原有排位轮询，按双方匿名席位分别核对团战后资源参与。该诊断与实时账本分开。[合成回放](../../internal/livegame/objective_followup_test.go)覆盖同场推塔与拿龙、跨途径、两边独立、归属缺失、超窗与前段更正。两次结算之间也会按席位撤回，同秒更正只更新原区间修订号，不能计作新贡献。Go 通用回归及 livegame、liveprobe 竞态测试通过。新增[资源后推进](../../internal/livegame/objective_push_test.go)核对，同段要求资源先于本人参与的建筑击破。两段各自验证，不能与推进候选重复计分。未认定资源增益的因果效果，未增加核心或黑马标签。详见[证据限制](../../docs/LIVEGAME.md#个人风险与状态证据)。继续使用现有样本，暂不要求额外对局。

### R1 现场交接

已完成 16.24 / 440 两份 Schema 4 受控离线复算。**本轮不再向用户要求对局或采集。** 固定窗口不再控制晋升。下一步优先核对助攻延迟、独立标注和实机跨端撤回。旧版 440 的字段关系不可追算，单独保留历史结果。

R1.03 继续按独立交战核对，R1.04 的开局预期在失联后不能复活。单局文件可复核归属与候选轮转，不能代替客户端开局资料、原生热键验收或独立真值。R1.09 由测试团队提供独立观察与不同整局的留出材料。同补丁、队列、分路、数据划分下的策略版本必须提交完全相同的案例集合，不能删掉难例，无法判断填 unknown。

### 采样统计口径

依照[显式采样说明](../../docs/LIVEGAME_PROBE.md)一次运行单局模式。由开发者在本地以 `go run ./cmd/liveprobe -replay artifacts/liveprobe/match-example.jsonl.gz` 反复重算。同轮不向用户追加对局，不要求凑齐两个队列。按实际声明分组，缺覆盖记未知。旧版 Schema 3 仅使用 `go run ./cmd/liveprobe -review artifacts/liveprobe/ranked-01.jsonl`。同一来源去重后累计计数，禁止直接平均每局百分比。

|指标|分子|分母|
|---|---|---|
|击杀事件匹配率|匹配的击杀事件|记录的击杀事件|
|十席计数一致率|十席一致区间|一致区间加不一致区间|
|可用区间占比|十席一致区间|所有闭合区间，含不可比区间|

复核报告自洽、核实事件归属、判断交战是否独立是三项独立工作。以下数据分开记录，不用单帧字段覆盖率替代完整区间匹配率。

- 旧版 Schema 3，声明 16.24 / 440，一份实机报告。1795 次成功、3 次末尾连接失败，15 个闭合区间全部 unmatched。击杀匹配 0/66，一致率 N/A（可比较区间为零），可用区间 0/15。建筑最后一击与完整参与各 0/18，野怪最后一击 0/9。共 68 次英雄击杀，末两次未进入闭合区间。未观测到 GameEnd。
- 单独一次字段诊断，未声明队列、补丁或与前份报告的关联。十席均有三个名称字段。37 次击杀、37 次受害、46 次击杀助攻、7 次野怪末击、2 次建筑末击和 1 次建筑助攻，共 130 条非空名称引用均为 gameNameOnly。另有 8 份击杀和 1 份建筑空助攻列表，不计入名称分母。只有名称覆盖，不含逐事件阵营和十席增量核验。
- 新版 `game-name-v1` 使用所有明确名称字段的唯一匹配。以下为 2026-12-24 两份 Schema 4 实机归档，操作者声明 16.24、440，均通过压缩完整性与结束记录核对。原判定和复算无差异。两局的 23 次读取失败各自全部位于最后一次成功之后，以失联结束，未见 GameEnd。不能据此推断采到了结算。

|样本|采集游戏时钟|成功响应|击杀匹配|可比十席一致|可用区间|野怪末击|建筑末击及参与|
|---|---|---|---|---|---|---|---|
|用户说明重开|0–77.2 秒|88/111|N/A|N/A|N/A（零闭合）|N/A|N/A|
|中途启动|186.3–2081.2 秒|1882/1905|78/78|11/15|11/15|9/9|14/18|

中途局首见的击杀和建筑事件中，排除基线已有 4 条，其余 104 条有 103 条在 1 游戏秒内观察到，1 条在 1–3 秒。此处含未封闭尾段，不等于闭合区间分母，也不能推断网络延迟。连续性重置、移除和时间类型修订均为零。4 个无法确认的建筑末击均为名单外引用，未归给玩家。

原窗口结束于 1146、1266、1746、1866 秒时只有助攻数不一致。两对相邻区间分别为同一匿名席位先少 1 再多 1。逐帧复核累计差异约 25 和 97 游戏秒后消失，原因未证实。不可据此回填角色贡献或改写可用率。

BUG-0251 对同一中途局按原始、+30、+60、+90 秒分别复算。十席一致依次为 11/15、12/15、15/15、11/15。单窗建筑席次均为 4，资源席次依次为 1、2、2、1，连续建筑席次均为 0。这些是区间诊断，不能合并分母或代替交战评价。原始起点的封口计数为一次进入核心，归档原始区间核对变化为 0。

[实时交战](../../internal/livegame/live_fights.go)在四个起点均识别 21:17.8 拆塔的两席贡献，随后同一席凭 29:01.2 水晶与 31:21.8 小龙在 31:23 成为核心。原始起点旧实现到 33:07 才晋升。按原时间序列投影到 Go 快照，使用合成连接、时钟和空攻略字段验证 Electron 事件入口，带证据范围的 197 帧全部接收。旧时间限制对同组样本为 0/197。该回放与四组偏移共享一局，不能证明晋升准确率或代表 420。另用合成 420 与 440 对局分别从第 120 秒逐秒检查至第 450 秒，Go 输出经编译后的 Electron 校验，快照和原生快览包各通过 662/662，含同秒修订后的状态。下一步由独立标注核对误合并、漏判和黑马，保留 R1.09 现场边界。

## R2 U3 实际接入

保留已确认视觉和手动触发策略。现有字幕从资源、装备中筛选，设计契约中的位置调度尚未完整用于候选。参照[局内运行边界](../../docs/LIVEGAME.md)和[按键规范](../../docs/HOLD_INPUT.md)。

- [ ] **R2.01** 快览首帧完整｜工程｜R1.02｜quickfacts.go、quickhold.go、quickGate.ts、QuickFrame.vue｜快览读取预计算内存快照，头像、本地降级图及必要文字随首帧一次可读。按下不发起分析请求，不等待过渡。｜冷缓存、缺图、慢接口、连续按放、失焦、超时、过期 ACK 逐项测。按住只允许失效内容撤回，禁止新增、换位或渐进补字。松开立即隐藏。
- [ ] **R2.02** 两个独立槽位｜工程｜R1.07、R2.01｜slots.go、matchWorkspaceContract.ts、captionPreferences.ts、U3Caption.vue｜接入真实位置、阶段、用户固定偏好和候选有效期。默认允许两个槽位，资源和威胁可并存。无有效数据可空，锁定槽不被另一槽替换。｜同局同刻对比中、野、辅、上、ADC。ADC 面临近身威胁时优先自身生存，中野可优先争夺资源。位置未知不猜，单关、双关、重新启用独立生效。调度可先用回放验收，真实资源行启用另验 R3.05。
- [ ] **R2.03** 战斗与撤回安全｜工程｜R2.01｜AuxiliaryApp.vue、U3Caption.vue、electron/src/desktopController.ts｜战斗状态无法可靠识别时继续主动呼出。固定字幕仅允许原项数值更新或撤回，过期不补播。｜战斗中或状态未知时模拟候选突变、时间回退、断流、切局及失焦。禁止突现、扩张、挤动、夺焦。核对九项撤回、键重复和互斥字段。
- [ ] **R2.04** 快览突出局势结论｜工程｜R1.06、R1.07、R1.08、R2.01｜quickwire.go、QuickFrame.vue、uiText.ts｜本人状态和局势位置固定，核心、威胁、黑马合并同人标记。保留有判断价值的区间变化，减少重复计分板数字。｜双核、核心兼威胁、本人黑马、无历史、均势未知、长中文英雄名在 400×320 和 780×480 无裁切。截图与文本断言同时通过。
- [ ] **R2.05** 对位教学与提醒权限｜工程｜R2.03｜攻略入口、游戏辅助、U3 输出｜局内外均可关闭。详细教学只在主动查看或已确认开局移动受限窗口出现。上线后仅保留关键提示，不自动推断熟练程度。｜无安全信号不自动展开。关闭立即停止，新局按设置执行。语音独立分类、可取消和过期丢弃另按[语音方案](14-voice.md)推进，样音后置。

## R3 版本、出装与野区资源

- [ ] **R3.01** 来源与版本台账｜工程｜无｜internal/guides/opgg.go、mayhem.go、[来源核对](09-d4-sources.md)｜峡谷韩服优先，国服补充，海克斯优先国服。记录实际响应的区域、补丁、队列、分路、样本与时间。分清来源页面、查询参数和响应覆盖。｜全球数据明确标全球，未知区域不冒充韩服或国服。跨版本、过期、队列不符、来源缺失均可降级，校验使用许可。
- [ ] **R3.02** 主流路线候选｜工程｜R3.01｜baseline.go、builds.go、recipes.go｜复用当前合成抵扣，校验当前版本、英雄、地图、可购性和装备互斥。仅比较有主流样本的路线。｜覆盖重复组件、已合成、背包不足、未知金币、退款、已购成装与版本更新。配方不可证时不报价格或替代路线。
- [ ] **R3.03** 局势驱动与理由｜工程｜R3.02、R1.07｜builds.go、quickbuild.go、QuickFrame.vue｜根据可见且新鲜的威胁、本人职责和已有散件解释收益与代价。沿用玩家选择权，不自动购买。｜用当期配方验证无用大棒场景。只有保命路线确实复用该组件且有威胁依据时才提出备选。威胁失效、装备滞后、无主流备选时保留原路线或撤回，禁止硬编码装备结论。
- [ ] **R3.04** 资源事件与计时校验｜现场｜无｜rules.go、timers.go、raw_types.go、[采样说明](../../docs/LIVEGAME_PROBE.md)｜沿用 16.23 训练营已有观察，另核正常队列的事件名称、击杀时间、刷新规则、先锋转大龙、龙魂与远古龙。单独校验归属。｜按补丁、地图、队列记录规则来源与反例。未知事件、漏事件、重连和跨版本均不生成伪精确计时。不得根据粗补刀声称知道敌方位置。
- [ ] **R3.05** 接通生产计时｜工程｜R3.04｜runner.go:120、snapshot.go、U3Caption.vue｜替换固定空规则输入，仅按已验证范围注入规则。区分未核验、无资源、有效倒计时与过期。｜用真实 Runner 到字幕链路验证匹配配置能显示，未命中仍为 unverified。关闭或失效后立即撤回。合成测试可先行，生产激活需 R3.04 证据。

### 动态出装交接

**复核基线为 3c1fa5f**。下列整改和回归范围继承[已确认决定](32-decisions.md)。[3c1fa5f 自动化记录](https://github.com/ZJing1125/LeaguePingo/actions/runs/50647964943)只覆盖对应代码及测试环境。三项均待独立产品复核，未做国服实机验收。

本轮修复见 [BUG-0216 至 BUG-0218](../../BUGFIX_LOG.md)。[快览撤回测试](../../internal/livegame/quickwire_test.go)覆盖按住期间余额变化、缺失和备选撤回。未知装备倾向不再转装。跨窗口设置通过[偏好草稿](../../frontend/src/design/matchupCoachingPolicy.ts)逐项合并。离线验证不代表实机验收。

**R3.02 · 复核主流路线与实际可购性**

- [攻略解析](../../internal/guides/opgg.go)每类最多三套。[基线](../../internal/livegame/baseline.go)要求首选至少 30 场才允许比较，备选至少 30 场且达到首选场次的 10%。这些是当前实现参数，尚无实战最优性结论。保留原路线与独立备选，区域偏好和实际来源分列。
- [背包](../../internal/livegame/inventory.go)按物理槽位处理。[配方](../../internal/livegame/recipes.go)与[报价](../../internal/livegame/builds.go)需对照满包、重复散件、已购升级、装备互斥、退款、换局及补丁变化。仅备选变化时也应撤回旧建议。复核不同版本真实可购性，未核实的配方不报价。
- [多路线测试](../../internal/livegame/builds_test.go)已包含以下 16.24.1 配方对照。余额 800，单位为金币。两件装备分别用同一个背包试算，同一路线里只允许抵扣一次同一件散件。

| 已有无用大棒 | 死亡之帽剩余价 / 还差 | 中娅沙漏剩余价 / 还差 | 应识别的取舍 |
|---|---|---|---|
| 1 根 | 2300 / 1500 | 2050 / 1250 | 沙漏少差 250，单凭价格不能判断是否该转 |
| 2 根 | 1100 / 300 | 2050 / 1250 | 沙漏只能抵扣一根，改出沙漏多差 950 |

**R3.03 · 核对威胁依据和局势解释**

[备选筛选](../../internal/livegame/quickbuild.go)已根据重复直接威胁及可见装备估计物理、魔法或混合倾向。[快览文案](../../internal/livegame/quickwire.go)区分配方价格和金币缺口。推进候选单独显示，不能据此称为核心或触发转装。现有[回归](../../internal/livegame/quickbuild_test.go)覆盖部分组合。待补本人职责、收益与机会成本的解释，核实建议随证据更新或消失。

| 复核场景 | 预期与反例 |
|---|---|
| 同一对手、同一背包，仅切换可见装备 | 比较护甲、魔抗及混合防护证据。更换英雄但保持证据相同时，检查有无按英雄编号硬编码。保留原路线也是有效结论 |
| 同一威胁，切换本人职责或阶段 | 解释为什么值得牺牲输出换生存，或为什么继续原路线。结果相同须能解释依据。不能把装备倾向说成实际伤害占比 |
| 一根大棒，余额改为 2400 或未知 | 前者两件都够买，价格差 250。后者只说合成价格，不能断言能否购买 |
| 只剩核心标签、无主流备选或装备过期 | 撤回依赖失效证据的建议。未知伤害不盲猜纯护甲或纯魔抗 |
| 按住快览后金币变化、失焦或断流 | 逐层核对 [Go 撤回](../../internal/livegame/quickhold.go)、[Electron 校验](../../electron/src/quickGate.ts)、[Vue 首帧](../../frontend/src/components/QuickFrame.vue)。过期缺口和旧理由不得残留，不插入新行，不抢焦点 |

**R2.05 · 走完局内和局外操作**

[设置](../../frontend/src/components/AutomationView.vue)和[手动浮窗](../../frontend/src/components/GuidePanel.vue)已有开关。[浮窗调用](../../frontend/src/components/OverlayView.vue)仍传入未确认移动受限，维持主动展开。没有可靠信号时不得凭开局秒数自动展开。

1. 在局内浮窗关闭，确认当前内容撤回、已打开的设置页同步，另存其他设置不应覆盖关闭状态。重连、换局后仍按偏好执行。
2. 对照总开关、仅关局内提示和主动展开，逐项检查 [U3 字幕](../../frontend/src/components/U3Caption.vue)和[策略](../../frontend/src/design/matchupCoachingPolicy.ts)是否一致。战斗或状态未知时不得突现详情。保留快览纯穿透，关闭入口放在可交互面板。
3. 记录各入口实际结果和待补路径。语音分类、样音及新增桌面设计独立推进。

## R4 桌面深读、选人和复盘

- [x] **R4.01** 设计差异与评审范围｜评审｜无｜[母版](34-frontend-architecture.md)、[新规范](../../DESIGN.md)、HomeView.vue、PlayerView.vue｜并排比较现稿、既有决定与建议稿。列出新配色、旧主页结构、内联搜索与命令中心取舍。保留头像快速识别与已确认 U3。｜提交深浅主题、宽窄窗、键鼠操作的可交互预览。逐页记录保留、调整或暂缓，确认后再替换新增设计。｜**2026-12-24 用户实渲染逐页评审签收**：锁定 DESIGN.md 双主题配对、彻底移除 Ctrl+K、保留大厅/移除主窗选人与载入大舞台（交由伴侣与快览）、对局中改阵亡速览、赛后复盘补强对局过程信息量、个人主页/战绩后续结合同类插件与实机反馈演进、海克斯维持过渡版待 R5.01 数据升级。
- [ ] **R4.02** 导航、查询与动效｜工程｜R4.01、R0.02｜SessionRail.vue、App.vue、usePlayerWorkspace、MatchStage.vue｜恢复窄窗会话可达性。按确认方案处理 Ctrl+K、返回栈和固定会话提示。验证英雄换图的真实过渡，避免大面积常驻动画。｜鼠标侧键、Alt+左、Esc、Tab、重复切换均不丢上下文。搜索迟到不抢选人舞台。旧攻略先撤回，切图可打断，减弱动态下无大幅位移。
- [ ] **R4.03** 选人伴侣和最后十秒｜工程｜R4.01｜DraftCompanion.vue、workspace.ts、MatchStage.vue｜禁用、预选、选择、锁定和最后十秒统一会话。展示可见阵容和本人当前准备。区分已核验符文技能与通用提醒，缺字段只提示手查。｜324 DIP、十个禁用、换英雄、预选被禁、隐藏身份、末秒换位全覆盖。敌方选人期只露已选英雄，锁定到最后十秒外框高度差小于 12px。无证据不启用写入。
- [ ] **R4.04** 五阶段与双屏｜工程｜R1.02、R4.01｜MatchStage.vue、desktopController.ts、application.ts｜大厅看本人状态，选人看阵容，载入看先验，局内主动深读五维证据，赛后看变化。单屏默认休眠，双屏提供显式保留，主窗不承载局内必需信息。｜验证 GameStart、InProgress、Reconnect、结算和回大厅，双屏拔插与手动恢复。主窗和 U3 同一事件解释一致，休眠后只保留必要更新，不夺游戏焦点。
- [ ] **R4.05** 可追溯复盘｜工程｜R0.03、R0.04、R1.06、R1.08、R4.01｜review_state.go、MatchStage.vue、analysisCache.ts｜同局保留必要的匿名变化摘要，区分当时可知、未知和赛后补充。对照赛前预期、核心转移、局势转折、本人贡献和改进建议。｜经济差峰值不直接等于胜负原因。缺时间线仍可复盘基本事实，迟到不改写当时判断。退出账号清空，跨局不串用，持久化另审。

## R5 海克斯、实机与交付

- [ ] **R5.01** 海克斯独立数据｜工程｜R0.05、R3.01｜HextechView.vue、mayhem.go、matchMode.ts｜分开个人使用记录、同局共现、国服版本统计与有依据的组合协同。展示效果、英雄适配、来源及未知状态。｜2400 单独验证，不显示峡谷分路、野区、价格和推塔结论。无版本依据时只展示个人记录或手查。
- [ ] **R5.02** 三卡轻贴标与娱乐复盘｜现场｜R5.01、R4.01｜AuxiliaryApp.vue、海克斯攻略与复盘｜先验证允许的数据来源、候选刷新时机、位置和撤回。只有能及时、唯一对应原生三卡时展示。赛后回看实际强化组合。｜多分辨率、换卡、重选、快速点选、迟到、未知强化和断流。不得挡卡、抢点击或把旧标签贴给新卡。无法可靠识别则保留手查。
- [ ] **R5.03** G1、G2 操作与窗口｜现场｜R2.03｜Electron HUD、Go 热键、[实机看板](../README.md)｜国服窗口和无边框，覆盖普通权限、WeGame 提权、按住松开、Alt+Tab、显示器切换和 DPI。｜实战确认退出交互后第一次右键到达游戏，无卡键、抢焦点、白屏、漂移或遮挡。权限不匹配有明确降级。训练营与实战分别签收。
- [ ] **R5.04** G3 性能与稳定性｜现场｜R5.03｜[性能与实机记录](../README.md)｜固定硬件、画质、分辨率、帧率限制与场景，重复比较关闭助手、主窗休眠、常驻字幕与快览。统计全进程树 CPU、内存、显存、按键至可读首帧、P99 帧时间、平均 FPS 和 1% Low。｜附测量时长、重复次数、基线、差值和异常样本。没有可比实测不宣称低开销。超出已确认预算或出现操作干扰时回退对应能力。
- [ ] **R5.05** 升级与交付隔离｜现场｜R0.07｜internal/candidateupdate、[事务方案](04-upgrade-transaction.md)｜验证可信来源、签名、完整与增量下载、安装回执、显式确认、局内禁止、故障回滚和旧版可恢复。｜两版本往返、网络中断、磁盘不足、异常退出和健康检查失败均可恢复。保持四个更新入口禁用，候选不公开。
- [ ] **R5.06** 放行评审｜评审｜R0.06、R1.09、R2.02、R2.04、R2.05、R3.03、R3.05、R4.02、R4.03、R4.04、R4.05、R5.02、R5.04、R5.05｜[工程验收](../../docs/TESTING.md)、[合规核查](22-compliance.md)｜逐功能列出可开放、仅候选、实验、延后及回退路径。核对目标版本 G1–G4、发布授权、隐私、签名、分发与版本清单。｜未完成项明确关闭或排除，不能以本表勾选自动切换默认产品、开放更新或发布。按实际交付范围单独确认。

## 执行与回写

每行顺序为任务、验收类型、依赖、涉及模块、实施动作、验收条件。工程项由开发与自动化验证，现场项需要对应环境或可信样本，评审项需要产品确认。候选开关、测试和实机结果分列。遇到外部限制先执行独立子项，并记录复现条件和剩余决策。

|范围|最低复核路径|
|---|---|
|R0 攻略|运行 `go test -race ./internal/guides -run '^TestGuidePreparationCachingModeAndFailure$' -count=3`，再核对相同代码的 Windows 作业与日志|
|R1、R3 引擎|运行 `go test -race ./internal/livegame ./internal/liveprobe ./cmd/liveprobe`，补失败、回撤、乱序和缺失样本，再按涉及范围复核攻略服务|
|R0、R2、R4、R5 前端|按[测试指南](../../docs/TESTING.md)运行 Vue 单测、双构建、Electron 宿主测试、编译后浏览器与相关键盘回归。用真实 Go 输出补一条跨层用例，保留模拟桥接边界说明|
|交付|便携检查 `bash scripts/verify.sh portable` 只证明通用子集。Windows 交付按 `bash scripts/build.sh`，核对对应提交的 CI、受管产物和独立实机记录|

每次回写一行，未做填“未执行”，不适用需说明原因。只有本项验收条件全部满足才勾选，部分完成保留未勾选。演示数据、训练营、排位和娱乐模式不得合并口径。

|编号|提交与范围|自动化与失败原因|玩家入口及验证方式|实机环境或评审记录|剩余问题及回退方式|
|---|---|---|---|---|---|
|R1.02、R1.05–07、R2.04 · BUG-0253|交战归属、局势题头和转化次数|三包 race、编译后浏览器检查通过。420/440 合成序列经 Go 投影，桌面和快览各 662 帧均通过宿主解析，570 帧含逐席转化。无地图依据的对照组未显示局势|按住快览看标题和证据撤回，桌面展开本局观察。400×320 和 780×480 核对题头、时间与位置。复盘核对迟到事件撤回|复用两份 16.24 / 440 归档。重开局无完整区间，中途局原始起点仍为 78/78、11/15。197/197 个带核心的投影帧通过解析，均为同一核心的建筑一次、史诗资源一次|同一局多帧不能当多局准确率。下一组首次击杀截断前组，可能漏计异地事件。独立校准、Windows 和真实 420 待验，异常可回退本批|
|R1.02、R1.03、R1.05–08 · BUG-0251|本批 Go 引擎、跨端校验、快览与复盘|便携验证、三包 race、编译后 Electron 浏览器回归通过，详见上方归档复算|桌面「团战转化」、U3 快览、赛后核心记录。核对同秒撤回、自然退出和范围起点为 0|两份 16.24 / 440 既有归档，仅一份有完整区间。未做新实机验收|独立校准和 Windows 仍待验收。异常时回退本批，保持原始采样不变|
|R1.05 · 延迟助攻跨窗精确抵消（BUG-0243）|本批提交（kill_groups.go、pressure.go、kill_groups_test.go）|`cmd/functioncheck`、`go test -race ./internal/livegame ./internal/liveprobe ./cmd/liveprobe` 与 `check-handoff.mjs` 全绿|记录每席有符号 `assistDelta`，仅在前后双窗击杀核验且严格满足因果方向（前窗 `<0`、两窗和为 `0`）时解除该席不确定掩码；反向/未抵消/未核验前窗仍严格屏蔽；16.24/440 `+30s` 资源席次 0→1（与 `+60s` 对齐），单窗一致率 11/15 不虚增|Windows Go 竞态与真实 440 四起点扫描通过；未做 420 实机或独立留出集校准|真实 34 分钟 440 局团战转推塔间隔为 5.5–7.4 分钟，当前 120s 相邻双窗配对（`paired=0`）与 30s 静默窗对真实长团战滞后转化仍偏严，待产品取舍确认|
|P0/P1 独立审查纠偏（BUG-0239–0242）|afa245a、8faa979（models.go、review_summary.go、engine、appcore、workspace.ts、reviewProgression.ts、captionPreferences.ts、U3Caption.vue、AutomationView.vue、MatchStage.vue、review.go）|`cmd/functioncheck`、`go test -race ./internal/core ./internal/engine ./internal/livegame ./internal/appcore`、`check-copy`/`check-styles`、Vitest 111/111、双构建、CSP、`test:electron`（改用真实 Go `core.ParseMatchDetail` 夹具验证 31%/79% 与零 `3100%`、教学/风险解耦、对局中 `buildAdvice` 可达）与 Electron 宿主回归|彻底修复赛后 3100% 百分比契约 bug；删除前端伤害占比核心/黑马算法，统一由 Go `livegame.Runner` 注入 `MatchReview.LiveJudgments`；解耦对位教学与 `U3Caption` 个人风险开关；主工作台对局中改接 Go 实时 `buildAdvice`；同步 440 归档 `2→4` 最新重放口径|Windows 离线自动化与跨语言 Go 真实夹具回归通过；未做国服实机验收|生产野区计时在 `runner.go` 仍为 `nil`（`unverified`），待 R3.04/R3.05 证据齐备后接入；后续集中推进 R1 引擎分析深度|
|R3.04 · 16.24/440 资源事件核对与防误算门禁（L2）|8268b8a（rules.go、timers.go、timers_test.go）|`cmd/functioncheck`、`go test -race ./internal/livegame` 与 `check-handoff.mjs` 通过|复用本机 16.24/440 归档核实 9 次史诗野怪事件：`DragonKill`×5（443.4/782.2/1191.2/1541.8/1881.8s，间隔均 ≥300s）、`HordeKill`×3（506.7/517.3/526.5s，单窝三击不能套单事件刷新计时）、`BaronKill`×1（1835.6s）、未知事件 0；`rules.go`/`timers.go` 新增 `StopAfterKills` 与负时钟/非法 ID 防护|16.24/440 单局实机归档核对 + 离线合成回归通过；未见 `HeraldKill`/远古龙/大龙二刷与 420 样本|生产计时继续保持 `unverified` 关闭状态，待补齐剩余规则证据后再推进 R3.05|
|R2.05 · 局内教学权限与 U3 字幕撤回闭环（L3）|1934180（GuidePanel.vue、U3Caption.vue、uiText.ts、electron-browser.cjs）|`check-copy`、`check-styles`、Vitest 114/114、双构建、CSP、`test:electron`（新增跨窗关闭 `inGameHints` 立即撤回 U3 威胁行且冻结期重开不突现回归）、Electron 宿主 88 通过 2 跳过|`GuidePanel` 换局/重连/换英雄自动重置主动展开态，并在仅关局内提示时提供主动展开与关闭按钮；`U3Caption` 订阅跨窗教学偏好，关闭即撤回威胁槽位且冻结期不补播|Windows 离线自动化与跨窗模拟桥接通过；未做国服实机验收|保持快览纯穿透与无安全开局信号不自动展开；语音按 `14-voice` 另行推进|
|R1.05、R1.06 · 跨窗配对复核与单席失势区分|7506e52（BUG-0237、BUG-0238；contribution_intervals.go、pressure.go、live_rotation.go、live_rotation_test.go）|`cmd/functioncheck`、`go test -race ./internal/livegame ./internal/liveprobe ./cmd/liveprobe` 全绿；16.24 / 440 归档离线 `-replay` 复算零回归|跨边界交战在下一窗口复核 `prior` 时保留 `priorKills` 校验并允许与后续新交战正常配对（篡改/未核验仍拒配）；`live_rotation` 改为按席位检查 `uncertainAssists` 掩码，区分无关席位漂移下的真实失势与本人证据缺失|Windows Go 竞态与真实 440 归档离线复算通过；未做国服实机或独立留出集校准|420 样本与独立观察者留出集校准仍待外部材料|
|R4.03 · 选人伴侣深度打磨（L3）|f87e44b（workspace.ts、DraftCompanion.vue、uiText.ts、draftPrep.test.ts、workspace-browser.cjs）|`check-copy`、`check-styles`、Vitest 114/114、双构建、CSP、`test:electron`（324×640 验证已核验符文技能、末秒换位撤回、0px 底部稳高、5+5 禁用、敌方已选与预选标签）、Electron 宿主 88 通过 2 跳过|`DraftCompanion.vue` 新增 `prepSummary` 区分已核验基石/技能加点与缺字段手查兜底，末秒换位/换英雄即时撤回旧备战，无写入越界|Windows 离线自动化与模拟桥接通过；未做国服实机验收|待国服实机核对真实选人计时、多 DPI 与客户端贴靠|
|R4.05 · 赛后过程复盘扩容|f2348b3（reviewProgression.ts、MatchStage.vue、uiText.ts、reviewProgression.test.ts、workspace-browser.cjs）|`check-copy`、`check-styles`、Vitest 111/111、双构建、CSP、`test:electron`（含双方 6 项对比、个人要点、时间线节点定位曲线与非因果声明）、Electron 宿主 88 通过 2 跳过|赛后复盘新增双方团队实绩对比、个人正向/关注要点、赛前预期 vs 实际兑现核心/黑马标签、时间线关键野怪/一血塔/水晶/经济反超节点点击定位曲线、10 人装备与伤害占比列|Windows 离线自动化与实渲染截图核验通过；未做国服实机验收|缺时间线时仍保留完整赛后统计与预期对照，不伪造转折因果；跨局/切号自动清空|
|R4.02 + R4.04 首批 · 玩家焦点裁剪与移除 Ctrl+K|5215a3b、c6aa039（App.vue、SessionRail.vue、MatchStage.vue、RankedEvidence.vue、uiText.ts、workspace-browser.cjs）|`check-copy`（70 组件）、`check-styles`（70 组件）、Vitest 107/107、双构建、CSP、`test:electron`、Electron 宿主 88 通过 2 跳过|桌面移除 Ctrl+K 与选人/载入大舞台（改为选人伴侣与快览轻量委托引导）、修复浅色品牌字对比度、对局中默认展开 3 秒阵亡速览（`RankedEvidence`）|Windows 离线自动化与实渲染截图核验通过；未做国服实机验收|下一步推进 R4.05 赛后过程复盘信息量扩容|
|R4.01 · 桌面设计差异评审签收|e930765（DESIGN.md、34 母版、35 清单）|`node scripts/check-handoff.mjs` 通过|基于 `9d381f5` 编译产物 `frontend/dist-electron` 产出 5 阶段深/浅色 `1280×800` 及 `880×620` 实渲染截图|2026-12-24 用户逐页签收：锁定 DESIGN.md 双主题、彻底移除 Ctrl+K、主窗仅保留大厅/阵亡速览/完整赛后复盘（选人与载入交由伴侣与快览）、个人主页与战绩后续结合同类插件与实机反馈演进、海克斯过渡版待 R5.01 升级|下一步按决议推进 R4.02（移除 Ctrl+K、修浅色品牌字对比度）、R4.03（选人伴侣）、R4.04（主窗裁剪与阵亡速览）与 R4.05（赛后过程复盘扩容）|
|P0 审查修复 · 五马独立定档与快览 400×320 首帧|eedefd9（BUG-0231、BUG-0232）|`cmd/functioncheck`、`go test -race ./internal/core ./internal/engine ./internal/lcu`、`check-copy`/`check-styles`、Vitest 107/107、双构建、CSP、`test:electron`（含 400×320 完整 10 行包首帧确认）与 Electron 87 通过 2 跳过|[horse_team.go](../../internal/core/horse_team.go)、[PLAYER_RATINGS.md](../../docs/PLAYER_RATINGS.md)与[QuickFrame.vue](../../frontend/src/components/QuickFrame.vue)|Windows 离线自动化与模拟桥接通过；未做国服实机焦点测试|另已定位 CI 51547542634 官网失败为 `astro >=5.16.0` 下游 `svgo`/`domutils` 审计告警（5 项），暂未强降级 `astro`|
|P0 审查修复 · 单席助攻降级与跨窗交战|05a799d（BUG-0233）|`cmd/functioncheck`、`go test -race ./internal/livegame ./internal/liveprobe ./cmd/liveprobe` 全绿；已用本机 16.24 / 440 两份脱敏归档离线 `-replay` 复算（重开局 0 窗；中途局击杀 78/78、十席一致 11/15 不虚增，原起点单窗推进证明 0→2，+60s 起点 2→4，零原判变更）|[kill_groups.go](../../internal/livegame/kill_groups.go)、[pressure.go](../../internal/livegame/pressure.go)与[exposure.go](../../internal/livegame/exposure.go)|Windows Go 竞态与真实 440 归档离线复算通过|保持 `known` 仍严格代表十席全一致，不放宽身份核验或挑窗；420 与独立校准仍待外部数据|
|P1 审查修复 · 快览独立证据时段|a259f5c（BUG-0234）|`cmd/functioncheck`、`go test -race ./internal/livegame`、`check-copy`/`check-styles`、Vitest 107/107、双构建、CSP、`test:electron`（400×320 `token: 23` 同时校验 `20:00–24:00` 推进/受击独立时段与零裁切）与 Electron 88 通过 2 跳过|[quickwire.go](../../internal/livegame/quickwire.go)、[quickGate.ts](../../electron/src/quickGate.ts)与[QuickFrame.vue](../../frontend/src/components/QuickFrame.vue)|Windows 离线自动化与模拟桥接通过；未做国服实机验收|快览与桌面共享同一推进/受击证据时段，撤回时同步清除|
|P1 审查修复 · 选人伴侣分阵营禁用与敌方已选|e345f70（BUG-0235）|`cmd/functioncheck`、`go test -race ./internal/source ./internal/core ./internal/engine`、`check-copy`/`check-styles`、Vitest 107/107、双构建、CSP、`test:electron`（`workspace-browser.cjs` 324×640 验证 5+5 分阵营禁用零溢出、敌方已选显示且排除 intent、footer 跨阶段像素不变）与 Electron 88 通过 2 跳过|[draft.go](../../internal/source/draft.go)、[DraftCompanion.vue](../../frontend/src/components/DraftCompanion.vue)与[MatchStage.vue](../../frontend/src/components/MatchStage.vue)|Windows 离线自动化与模拟桥接通过；未做国服实机验收|绝不猜测隐藏身份或未公开敌方预选；兼容旧版 `draftBans` 契约|
|P1 审查修复 · 动态出装职责代价与滞后装备门禁|本批提交（BUG-0236）|`cmd/functioncheck`、`go test -race ./internal/livegame`（新增中单/上单/未知分路对照、双大棒 `闲置散件 1200`、350 金出门装拒猜）、`test:electron`（400×320 `保输出延后原装` 零裁切）与 Electron 宿主回归|[recipes.go](../../internal/livegame/recipes.go)、[quickbuild.go](../../internal/livegame/quickbuild.go)与[quickwire.go](../../internal/livegame/quickwire.go)|Windows 离线自动化与模拟桥接通过；未做国服实机验收|防御收益、分路取舍与散件沉没成本已可视化；非防御进攻转装与桌面双路线完整对比仍待后续迭代|
|R1.01、05、06 · 440 实局|Schema 4，counter_audit.go、replay.go|两份归档重算零变更，合成助攻延后、错席、改时、断段回归|开发工具 -replay，按原起点与后移起点分列|16.24 重开和中途启动，详见采样统计口径|保留原判定，未验收核心准确率及 420|
|R1.02 · 原生快览测试|BUG-0230|修正模拟包版本字段，宿主契约回归通过|快览 4 次按下样例通过 readEvent|Linux 单测，Windows 待 CI|不放宽正式 IPC 契约|
|R1.01、05、06 · 单局回放|BUG-0228，liveprobe 与独立组合记录|242 帧启动自检、五段合成回放、改时与复用反例|单局工具 -match 与 -replay|旧版 440 复核，缺 Schema 4 实局|只作匿名诊断，不新增核心标签|
|R1.02、04、08 · 快览与恢复|BUG-0225 至 0227|Go、Electron 宿主及编译后浏览器回归|按住快览、换局与重连|模拟桥，未测 Windows 低层按键|撤回过期信息，缺参照不报黑马|
|R1.07、09 · 分阶段比对|phase_review.go 与 35-calibration.py|跨阶段同表现、冲突撤回、版本隔离与缺例拒绝|离线复核|无独立留出样本|保留现有线上参数|

|R1.03、05、06 · 资源后推进与改时去重|BUG-0223，pressure.go 与 active_proofs.go|四组反例先复现再修复，覆盖改时、同秒更正、换途径、容量上限及连续段重置|六段合成对局核对现有快览与实时快照，资源关联仅内部可查|Linux Go 自动化，未实机|尚无分阶段校准，任何缺失不新增标签，重复记录打断连续判断|
|R3.03、R4.03 · 纠偏|d2e4fcd|便携验证、Go 竞态、Chromium 与前端 107 项通过，Electron 86 通过 1 跳过|Go 解析合成选人输入，主舞台与伴侣核对五路。攻略关闭撤回两处报价，推进候选独立显示|Linux 模拟桥接，未实机|仍缺职责与代价说明、Windows 跨窗验收。攻略不可用时撤回建议|
|R1.05 · 内部证据|42aeabe 及后续同秒撤回|Go 回放、竞态与通用测试，核对跨途径、双方归属、同秒更正及撤回|内部 ContributionAfter，无玩家入口|Linux 合成事件，未实机|仅证实团战后资源收尾顺序。收益与控制能力未知，未接入核心判断|
|R0.01 · 已验收|460e8ca|持锁复现，修复后竞态三轮通过|攻略刷新失败后仍有缓存，loading 退回 partial|Windows CI 通过|历史单次超时无法唯一归因。回退时保留锁竞争用例|
|R0.02 · 已验收|460e8ca|编译后浏览器通过|1280、1081、1080、880 宽，自动化入口、跨断点、Esc 归焦|Linux Chromium 模拟桥接|异常时回到完整管理页|
|R0.03 · 已验收|460e8ca、a167237|引擎与浏览器通过|大厅上局、等待、部分到完整、赛前资料、补同步、切号与新局|Linux 模拟迟到回包与旧连接|不匹配则关闭复盘，保留当前舞台|
|R0.04 · 已验收|460e8ca|Go 与 Vue 回归|舞台和战绩核对 300、301、600 秒及缺时长|离线样例，600 秒提前投降判负|本人不唯一时显示未知|
|R0.05 · 已验收|460e8ca|Vue 统计单测|海克斯个人强化去重，使用次数与胜负分母分开|合成 2400 与混合模式|零有效样本不显示胜率|
|R0.06 · 待现场|460e8ca|快速模式别名及冲突回归|480 在地图 11 核对 CLASSIC 与 SWIFTPLAY|未采集国服 480|需同局 LCU 与 2999 字段。冲突降级|
|R0.07 · 已验收|460e8ca|Vue 92、双构建、默认浏览器、Electron 83 通过 1 跳过|候选编译页和默认产品分开验证|Linux 与质量检查通过，Windows CI 通过|Linux 复用本地图片，未验在线拉图。发布结果另记|
|R1.01 · 进行中|5088ee1、2640087|匿名批量核算、建筑归属与新旧混合报告通过|开发工具按补丁和队列分开复核|正常排位样本未采集，匹配率 N/A|按文件字节去重。仍需核实同局重复采集、来源延迟与国服实际字段|
|R1.02 · 进行中|5088ee1、867c15e|Go 竞态、Vue 93、宿主 83 通过 1 跳过|快览和主窗快照共源，历史修订不续期|Linux Xvfb 原生 Electron 离线联调通过|补完整原因与证据字段、主窗深读投影。无新帧则过期|
|R1.03 · 进行中|5088ee1|修改击杀时间先复现再修复|核对参与集合及建筑，29、30、31 秒与乱序回放|Go 合成回放，未核实真实团战|同时异地无法区分，保守合并。继续统一回放判据|
|R1.04 · 进行中|867c15e|Go 按键发布与宿主契约回归|同分保留、隐藏排除，第 119 秒按住，第 120 秒同步撤回|模拟 2999 与 LCU，按住期间只减不增|缺依据留空。待上游证据验收和真实排位复核|

[460e8ca 的 CI](https://github.com/ZJing1125/LeaguePingo/actions/runs/50210070085) 仅对应 R0 首批代码。后续提交的本地证据独立记录。a167237 干净工作树通过 bash scripts/verify.sh portable，限定受管 Go 包，未将历史忽略目录或缺少 GTK 的整仓构建计入通过。Windows 构建和开发版发布分开核对。

**交付核对**　460e8ca 的 Linux、质量检查、Windows 验证及 [GitHub 六附件预发布](https://github.com/ZJing1125/LeaguePingo/releases/tag/v0.2.0-dev.g460e8ca7)通过。[官网任务](https://github.com/ZJing1125/LeaguePingo/actions/runs/50210070085/job/154860934672)等待 20 分钟后失败。2026-12-18 09:09 UTC 复核上海 COS 的该版 BUILD-INFO.json 返回 404，官网清单仍为 0046d8b6。保留旧下载入口，未手动上传或重跑发布。

|编号|提交与范围|自动化与失败原因|玩家入口及验证方式|实机环境或评审记录|剩余问题及回退方式|
|---|---|---|---|---|---|
|R1.03 · 进行中|6fa3e31|双方均复现独立单杀补人数，修复后竞态通过|快览推进候选，覆盖共同助攻、五杀多塔、两组独立击杀|Linux 合成回放|待对齐离线标注与候选撤回，缺少证据不晋升|
|R1.05 · 回放通过|d1ce5c4|五条途径、243 种证据组合，成立、换路、缺失、撤回|[字段与反例](../../docs/LIVEGAME.md#个人风险与状态证据)|Linux 人工标注回放|四条无实时归属的途径继续未知，待前置项闭环|
|R1.06 · 进行中|d1ce5c4|A → A+B → B+C → C，失联和黑马撤回|独立区间回放|合成分数|分阶段生产参数待校准|
|R1.07 · 进行中|d1ce5c4|两段直接击杀、纠错、并列、跨段同团、过期|个人风险独立于核心，快照契约|Linux Go 与 Electron|缺完整五维线上依据和短板比较，保持未知|
|R1.08 · 进行中|d1ce5c4|本人位置撤回、趋势配对、脱战不报改善|候选快照，无新增弹层|Linux 模拟 LCU 与事件|分阶段职责和位置差异待校准|
|R1.09 · 待现场|d1ce5c4|工作区正常排位报告 0 份|[采样说明](../../docs/LIVEGAME_PROBE.md)|未执行|匹配率 N/A。分开记录 420、440，独立留出复核局，暂不调参|
|R1.02 · 进行中|6051977|原生按键与快照同期限，过期与晚到帧回归|候选休眠唤醒及过期撤回|Linux 离线|待完整主窗证据投影|
|R1.07 · 进行中|6051977|五维独立差距与趋势，冲突、断点及模式隔离|Go Explain 合成回放|未实机|待对局输入和参数校准|
|R1.01 · 待现场|7079fe2|首见时间、重复和修订离线分组|[采样说明](../../docs/LIVEGAME_PROBE.md)|合成报告|420、440 均无现场报告，匹配率 N/A|
|R1.02 · 候选联调|7079fe2|同源主窗观察和按住快览，空判断省略，修订不续期|Electron 校验与 Vue 展开、撤回|Linux 模拟桥|真实切局和权限待现场|
|R1.03 · 回归通过|7079fe2|结算之间含时钟同秒复核两段，乱序不撤回，重复替换可撤回|击杀与建筑分开失效|Go 竞态|缺空间信息时不能区分同时异地交战|
|R1.04 · 保留原规则|7079fe2|开局缺席、换位、到期与按住撤回复测|双方预期与黑马标志共用解析|合成 LCU|仍需真实交接样本|
|R1.05–06 · 实验|7079fe2|五途径与轮转回放复测|仅推进候选可投影，撤回不等于失势|合成|缺少分阶段生产校准、其余四途径实时归属|
|R1.07 · 部分接入|7079fe2|双方等级与击杀差、资源和建筑时间、成长缺证标注|本局观察|浏览器合成快照|不将四项观测换算五档，不猜短板和归属|
|R1.08 · 部分接入|7079fe2|按住原反馈行显示两段直接击杀来源，ADC 与其他位置区分|主窗注明原区间，按住不补行|候选参数|尚缺阶段职责、保护、先手等可靠证据|
|R1.09 · 工具就绪|本文件同批|分组统计、同局隔离、跨版本真值一致性、未知与零分母|下文离线工具|4 项合成测试|待匿名标注与独立复核，不调生产权重|
|R1.02–03 · 候选回归|f948a4d|复用交战跟踪，时段和连续入选只投影至桌面。最早一段更正只撤连续标记，按住快览不补人|[事件约束](../../docs/LIVEGAME.md#实时推进候选轮转)|Linux Go 竞态、Electron 契约、Chromium 展开与撤回|同时异地交战仍不可判，真实归属待复核|
|R1.06 · 推进路径接入|f948a4d|601 秒双边模拟 A → A+B → B+C → C、已消费交战改时、未知中断失势计数|[Runner 测试](../../internal/livegame/live_rotation_test.go)|合成 2999，非正式评分|单带、资源、先手、保护仍缺独立实时归属。待正常排位校准|
|R1.07 · 分项接入|7eeff78|等级差和击杀差分开对比，参与人数去重，地图归属缺失和冲突时撤回|[Go 生成](../../internal/livegame/ranked_evidence.go)，桌面保留起止，快览复用原两行|Linux 合成、Electron 契约、浏览器首帧和更正|双边五档、阵容成长、短板及阶段权重待证据。差距只代表该项|
|R1.08 · 位置接入|e316771|上路建筑、打野野怪、中路参与节奏、辅助助攻、下路存活与风险，位置撤回和脱战反例|[反馈选择](../../internal/livegame/personal_feedback.go)，两端复用，按住不补入|Linux 竞态与浏览器，400×320 拥挤帧|不把团队目标当个人贡献。保护、先手与阶段划分仍待验证|
|R1.01 / R1.09 · 待现场|16c76d1|史诗野怪和建筑最后一击唯一匹配率，去重、改时、旧报告与零分母|[采样与复核](../../docs/LIVEGAME_PROBE.md#地图事件最后一击覆盖率)|合成报告、Windows x64 交叉编译|正常排位 420、440 各 0 份，真实匹配率 N/A。首次各采一局仅核查字段，不足以校准|
|R2.02 · 调度与偏好接入|9fe5b22|Vitest 100/100（新增 6 项五分路/未知位置/锁定空槽/单双关/常驻冻结回放）、Electron 84 通过 2 跳过、`test:electron` 新增中单资源+威胁并存断言|[调度器](../../frontend/src/design/u3SlotScheduler.ts)、[U3Caption](../../frontend/src/components/U3Caption.vue)、[偏好](../../frontend/src/design/captionPreferences.ts)与游戏辅助双槽固定项|Windows 编译后浏览器模拟桥接，未接真实资源规则|真实资源行启用仍依赖 R3.05 生产计时；常驻冻结期只刷新数值或撤回，不轮换|
|R2.04 · 快览层次与同人合标|48e8cbf|`check-copy`/`check-styles`（70 组件）、Vitest 100/100、双构建、CSP、`test:electron`（覆盖双核、核心+黑马+威胁合标、本人黑马、无历史/均势未知、长中文英雄名在 400×320 与 780×480 无溢出/裁切）、Electron 84 通过 2 跳过|[QuickFrame](../../frontend/src/components/QuickFrame.vue)、[uiText](../../frontend/src/uiText.ts)与[浏览器回归](../../frontend/tests/electron-browser.cjs)|Windows 编译后浏览器模拟桥接，双视口边界与文本断言通过|沿用现有 `quickwire` 契约，不改后端字段；真实排位多核与五档局势仍受 R1.06–09 证据约束|
|R3.01 · 来源与版本台账|ace27b7 / 50abea1|`cmd/functioncheck`、`go test -race ./internal/guides ./internal/livegame ./internal/liveprobe ./cmd/liveprobe` 全绿（新增 `ledger_test.go` 区域策略/未知不冒充/页与参数覆盖分离/8 项降级门禁 + `builds_test.go` 3 项台账阻断基线回归）|[台账](../../internal/guides/ledger.go)、[opgg.go](../../internal/guides/opgg.go)、[mayhem.go](../../internal/guides/mayhem.go)、[service.go](../../internal/guides/service.go)与[baseline.go](../../internal/livegame/baseline.go)|Windows 本地 Go 竞态与功能检查通过|OP.GG MCP 与公开页均如实标 `global`，不冒充韩服/国服；后续接入韩服/国服授权来源时沿用同一台账校验|
|R1.01 · 名称兼容|08cab17|补齐事件游戏名，复核时按匹配版本隔离|[引擎回归](../../internal/livegame/game_name_test.go)及旧文件复核|旧 440 实机 1 份，另有一次字段检查，合成新报告回归|待新版闭合区间，尚未校准核心或五维评分|
|R1.01 / R1.09 · 单局回放|c192809|开局前自检、匿名等值关系、十席状态、变化事件流、重算归属与区间|[单局回放](../../internal/liveprobe/replay.go)及[测试](../../internal/liveprobe/match_test.go)|旧 440 数据保留检查，合成两小时回放、断连与截断回归|旧文件不能重建缺失关系，合成回放不计入现场匹配率或独立校准|
|R3.02 · 主流多路线比较|f85e61f|`cmd/functioncheck`、`go test -race ./internal/livegame ./internal/guides ./internal/liveprobe ./cmd/liveprobe` 全绿（覆盖 16.24.1 无用大棒 1/2 根对照死亡之帽与中娅沙漏、缺场次/低样本/重复过滤、满 6 格背包、鞋类互斥、退款/未知金币与仅备选变更失效）|[baseline.go](../../internal/livegame/baseline.go)、[builds.go](../../internal/livegame/builds.go)、[recipes.go](../../internal/livegame/recipes.go)与[builds_test.go](../../internal/livegame/builds_test.go)|Windows 本地 Go 竞态通过|仅限峡谷 16.24.1 配方验证；海克斯不套峡谷价格与路线|
|R3.03 · 局势驱动出装与 U3 联调|7d427a3|`cmd/functioncheck`、Go 竞态、`check-copy`/`check-styles`（70 组件）、Vitest 100/100、双构建、CSP、`test:electron`（400×320 与 780×480 `备选` 行无裁切）与 Electron 宿主 85 通过 2 跳过|[quickbuild.go](../../internal/livegame/quickbuild.go)、[quickhold.go](../../internal/livegame/quickhold.go)、[quickwire.go](../../internal/livegame/quickwire.go)、[quickGate.ts](../../electron/src/quickGate.ts)与[QuickFrame.vue](../../frontend/src/components/QuickFrame.vue)|Windows Go 竞态与编译后浏览器模拟桥接通过|仅在可见新鲜个人重复威胁 + 配方推导保命件 + 复用已有散件同时成立时显示 `备选`，不硬编码结论；威胁/构建过期即撤回|
|R3.02 · 边界修正（离线实现）|3c1fa5f|`cmd/functioncheck`、Go 竞态全绿；补齐首选缺样本禁比较、物理槽位 0..5 满包（含 0 金装备）与穿甲/法穿/救主灵刃/九头蛇/女神泪/水银互斥回归|[baseline.go](../../internal/livegame/baseline.go)、[inventory.go](../../internal/livegame/inventory.go)、[recipes.go](../../internal/livegame/recipes.go)与[builds_test.go](../../internal/livegame/builds_test.go)|Windows 本地 Go 竞态通过，未做国服实机验收|仅限峡谷 16.24.1 配方；待产品/实机验收后再勾选|
|R3.03 · 伤害画像与文案修正（离线实现）|3c1fa5f|Go 竞态、`test:electron`（400×320/780×480 无裁切）与 Electron 宿主回归通过；新增物理（劫→中娅）vs 魔法（妖姬→女妖）对照、2400 金双够买文案（`均够买(少花 250)`）、未知金币与未知敌方装备拒猜回归|[quickbuild.go](../../internal/livegame/quickbuild.go)、[quickwire.go](../../internal/livegame/quickwire.go)与[quickbuild_test.go](../../internal/livegame/quickbuild_test.go)|Windows 离线自动化通过，未做国服实机验收|尚缺分路职责权重、非防御转装与桌面双路线完整对比，未达最终目标前不勾选|
|R2.05 · 局内浮窗开关补齐（离线实现）|3c1fa5f|`check-copy`/`check-styles`、Vitest 105/105、双构建、CSP、`test:electron` 与 Electron 宿主通过；局内 `summary` 浮窗已开放关闭/展开按钮并接入 `gameTimeSec` 属性|[GuidePanel.vue](../../frontend/src/components/GuidePanel.vue)与[OverlayView.vue](../../frontend/src/components/OverlayView.vue)|Windows 离线自动化通过，未做国服实机验收|开局泉水移动限制信号仍缺真实来源保持安全降级 `false`；U3 常驻字幕与语音另行推进|

### R1.09 离线标注与复核

先用 [liveprobe](../../docs/LIVEGAME_PROBE.md) 分列复核正常排位。另由对局观察者独立标注可确认的事实，不能把引擎自己的判断当作真值。按整局预先划分校准集和留出集，分别保留案例分歧，未达成一致的真值暂不计入。CSV 仅存本地 artifacts，禁用真实游戏编号、玩家身份或自由文本。

```csv
game,case,patch,queue,role,split,policy,route,truth,prediction
g1,c1,16.23,420,adc,holdout,v1,push,separate,same
```

示例为虚构误合并。局、案例、参数版本分别以 g、c、v 加 1–6 位数字。队列 420/440，位置 top/jungle/mid/adc/support，集合 calibration/holdout，途径 push/split/objective/setup/protection/personal。同局同案例不同参数版本必须保持真值和途径不变。版本对应的代码提交与参数另行登记，回退时复用上一版对同一留出集重跑。

运行 `python -B collab/plans/35-calibration.py artifacts/liveprobe/annotations.csv`。交战真值及预测用 same/separate，晋升用 yes/no，要求及时撤回的真值用 on-time，预测用 on-time/late。预测均允许 unknown。未知率按全部案例计算，其余指标只统计已判断案例。误合并以真实分离为分母，误拆分以真实同团为分母，误晋升以预测晋升为分母，迟撤回以应及时撤回为分母。零分母输出 null。回归执行 `python -B collab/plans/35-calibration-test.py`。
