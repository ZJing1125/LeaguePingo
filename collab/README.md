# LeaguePingo 实时协作工作树

本目录是本地与云端多人、多 Agent 共享的实时迭代工作树。接手任何任务前先读本页与 [PITFALLS.md](PITFALLS.md)，做方案权衡、目录分层或架构/代码审查时遵循 [REVIEW_PRINCIPLES.md](REVIEW_PRINCIPLES.md) 与 [STRUCTURE_PRINCIPLES.md](STRUCTURE_PRINCIPLES.md)，无需重讲上下文。

> [!IMPORTANT]
> 本目录仅用于研发协作与进度同步，**严禁嵌入程序、打进安装包、上传 COS、发布 Release 或部署至官网**。目录内规划均属目标方案，不代表当前分支已实现。

---

**接手开发先看下方第 2 节与 [35 清单](plans/35-review-actions.md#先做什么)**。R0–R5 是功能任务编号，P0–P4 是迁移阶段。

## 1. 当前基线与大方向

- **迁移起点**：`dev` @ `3747cca` / `main` @ `774a43c`。默认交付仍为 **Wails 3 + Vue 3**；当前工具链与已发布8bbee17均使用Go1.26.12；Sidecar 候选已加入，详见 [本批交接](SIDECAR_PROGRESS.md)。
- **锁定演进方向**：**Electron + Vue 3 + TypeScript + Tailwind CSS + 现有 Go 本地 Sidecar** 渐进式重构，复用现有 Go 业务与 Vue 3 前端，解耦接入 `2999` 局内实时推算引擎（`internal/livegame/`）。
- **放弃路线**：放弃 Rust + Tauri 2 + React 19 三线重写；放弃在 Wails 3.1.0 上硬扛透明穿透（详见 [PITFALLS.md](PITFALLS.md)）。
- **三大不可妥协底线**：
  1. **Electron 主进程空载**：LCU、`2999`、数据清洗与缓存留在 Go Sidecar；对局中隐藏并休眠主窗口，HUD 走独立轻量入口。
  2. **禁用全屏鼠标转发**：不铺整屏透明窗常开 `setIgnoreMouseEvents(true, { forward: true })`；浮窗紧贴内容尺寸，常驻态纯穿透，热键切交互，退出交互后由 Go 调用 `SetForegroundWindow` 归还焦点给游戏。
  3. **首版面向无边框/窗口模式**：补齐 WeGame 提权冲突（UIPI）检测与手动 UAC 重启入口；计划通过 NSIS 差异更新（`blockmap`）与现有上海 COS 镜像控制更新成本，当前尚未交付差异更新。

---

## 2. 下一步行动（Next Action）

先读[产品意图](PRODUCT_INTENT.md)、[验收等级和场景模板](ACCEPTANCE_CRITERIA.md)及[产品复核](REVIEW_PRINCIPLES.md#产品复核)。当前表由 [35 清单](plans/35-review-actions.md#先做什么)同步生成，按行接手，同优先级可并行。P0–P2 在这里表示任务优先级，迁移阶段另见第 3 节。

<!-- handoff:start -->
|优先级|任务|等级|依据|下一步|
|---|---|---|---|---|
|P0|R0.06 快速模式直达对局|L3|BUG-0260 房间第一预选、排队、确认、直接进局，480 两个模式名及 490、2400 反例。无选人简报，480 仅 CLASSIC 使用默认计时，SWIFTPLAY 不套用|预选字段只按已支持结构读取，未知时直接等正式名单。尚无国服字段覆盖率，不要求用户另开一局|
|P0|R1.01 真实事件可信度|L2|16.24 / 440 中途局击杀 78/78，十席一致 11/15。5 段助攻偏差均恢复，2 段跨窗。BUG-0262 增加边塔事件落点、归属和助攻状态的交集及两源分路核对|核实国服 LCU / SGP 三类事件覆盖。重开无完整区间，420 未验，不向用户补采|
|P0|R1.02 跨窗口一致性|L2|BUG-0255 匿名序列加模拟宿主，桌面 1882 帧、快览 1881 个非空包通过解析。进入赛后冻结本局评价，结算三态可见。另纳入 662 对合成帧常规回归|Windows 实机核对换局、失联和按键释放，按住期间保留首帧|
|P0|R1.03 独立交战与修订|L3|BUG-0253、0254 全组核对。BUG-0257 区分事件落点和玩家帧，显式空助攻与缺失单列|用有归属的赛后落点独立复查同时异地击杀和同地多杀，缺证时保持未知|
|P0|R1.04 开局预期交接|L3|BUG-0254 交接前更新双方预期，覆盖 119 秒跳到 121 秒及晋升撤销后重复刷新|联调核对国服开局历史撤回和局内接管，预期不当实证|
|P0|R1.05 多途径终结能力|L3|F11 · 高参团支点与单人推进。F1 · 双方阵容与核心依赖。BUG-0263 在地图转化前即可展示连续独立交战突出。BUG-0261 同场资源后推进计一次，连续两段地图贡献另列|实机复核支点、单人推进与核心的区别。无坐标与技能证据，不推断牵制、先手或救人|
|P0|R1.06 核心轮转与黑马|L3|BUG-0258 同一组参与者满足人数条件才判缺席。撤销单条转化后复核同场依据及赛后记录|多局独立判读晋升、黑马与退出。保持现有两次晋升和三次退出条件|
|P0|R1.07 双方局势与威胁|L3|F10 · 全英雄分路参考与分时段发力曲线。420 与 440 共用 16.24 分路参考，另按 14、25 分钟评估发力期。快览与桌面共用提速或发育判断|后续校准阶段参考，不将定性分档标为实测胜率|
|P0|R1.08 本人状态|L3|F2 · 个人发育与分路重点。BUG-0260 有实际参杀且阵亡频率降低时优先回稳反馈。BUG-0254 按窗口核对助攻。BUG-0257 本人 LCU 与 2999 分路对照已覆盖冲突、重复秒、缺失与断段|两份 440 归档分路稳定但缺同局 LCU，待验证分队列一致率，不用 2999 覆盖分路|
|P0|R1.09 真实校准|L2|BUG-0262 增加交接、黑马、反转的标注核算及四起点逐帧核心报告。实战时点仅用于合成回归|2999 与赛后击杀已加离线配对反例。仍需核实时钟、同场材料、独立分局标注和留出集|
|P0|R3.03 动态出装|L3|快览和桌面同步比较原路线与一件主流备选，标明实际共用散件、转装原因和金差。按住时保留首帧|实机核对前期护甲、魔抗选项和松开重按后的金额|
|P0|R3.02 主流路线比较|L3|3c1fa5f 样本、背包、互斥与报价回归通过|独立复核原路线和备选的真实可购性，核对版本与缺口|
|P1|R2.01 快览首帧|L3|BUG-0259 辅助页预解码，单次按键冻结头像与占位，编译页延迟解码回归|待原生冷启、连续按放与失焦时序复核|
|P1|R2.02 独立双槽|L3|BUG-0260 分路、阶段、个人直接风险与敌方转化领先分开调度。BUG-0259 风险开关先于自动分配，固定空槽不借位，分路和阶段调度见 u3SlotScheduler|待真实分路及偏好组合复核，资源仍受规则限制|
|P1|R5.03 国服窗口与操作|L3|[独立体验版 26cb1e9b](https://github.com/ZJing1125/LeaguePingo/releases/tag/electron-preview-26cb1e9b) 已通过 Windows 离线验证。焦点修复和可选构建已回流 dev，Wails 保留默认下载|实机核对按住、松开转字幕、首次右键与切出恢复；记录窗口模式和权限|
|P1|R2.03 战斗与撤回|L3|BUG-0259 常驻跟随原目标，跨窗禁用立即撤回，空首帧与回退不补播|转 R5.03 核对焦点、穿透和撤回时序，继续仅主动触发常驻|
|P1|R2.04 快览层次|L3|三区快览与离线字体。局势和资源、双方焦点、回城选装分区，数据随按键冻结。BUG-0265 按已确认核心数区分单核、双核和多核，敌方核心新增成装在快览和本局观察同步，独立于个人攻略。按住不补发|待实机复核多核、多人同时成装时的读取速度和遮挡|
|P1|R2.05 对位教学|L3|F5 · 分类语音与本地试听。BUG-0259 主动展开按阶段、偏好和对手重置，个人风险独立|待国服实机核对跨窗关闭与开局移动受限信号，本地语音待 Windows 音频实测|
|P1|R4.01 桌面设计评审|L4|2026-12-24 用户完成深浅/宽窄实渲染逐页评审：锁定 DESIGN.md 双主题、移除 Ctrl+K、移除主窗选人/载入大舞台、对局中改阵亡速览、赛后复盘扩容|按 R4.01 决议已推进 R4.02–R4.05 至 L3，待实机复核|
|P1|R3.01 来源与版本台账|L3|internal/guides/ledger.go + BUG-0249 `GuidePanel.vue` 页脚透出 `actualRegion`（韩服/国服/全球/区域未知）与降级标记，Go `internal/guides` 竞态与前端回归通过|待后续接入国服版本统计源后补齐国服直连覆盖|
|P1|R4.02 导航、查询与动效|L3|F14 · 双主题、窄窗、焦点与减少动态效果。移除 Ctrl+K、窄窗侧栏可达、固定查询不丢舞台、BUG-0249 补齐 `Alt+←` 输入框防护与鼠标侧键 `button 3` 浏览器回归（`workspace-browser.cjs` 通过）。主页与玩家战绩接入模式快切、胜负与英雄本地筛选、近期同队跳转、连胜败及强化预览|待 Windows 实机核对鼠标侧键、减弱动态观感与不同 DPI 下战绩栏密度|
|P1|R4.04 副屏主窗|L3|BUG-0260 托盘本次运行显式开启，按同局窗口及显示器边界恢复，失败继续隐藏|待 Windows 双屏热插拔、跨 DPI、权限和不夺焦体验验收|
|P1|R4.05 可追溯复盘|L3|F9 · 海克斯实战速览与局内判断时间轴。开局评估按席保留首次有效身份及评级，待取席位可补齐。局内判定与结算独立展示|待 Windows 国服复核真实分路、隐私席位与跨局切换。缺少局内记录时不反推核心变化|
|P2|R4.03 选人伴侣|L3|F8 · 选人自检与顺手补位。324 DIP 伴侣按锁定及未禁预选提示己方阵容短板。保留分阵营禁用、末秒手查、手动应用推荐符文与 76px 底栏稳高|待国服实机选人验收（含真实计时字段与 DPI）|
|P2|R3.04 资源事件|L2|已核对 16.24 峡谷 9 次史诗野怪末击，默认计时已接通|待实机核对巢虫事件粒度、先锋退场及大龙二刷|
|P2|R3.05 生产计时接入|L3|F7 · 龙魂点、远古巨龙与语音包回退。F3 · 资源准备窗与推进记录。11 号地图 CLASSIC 支持五队列默认规则与精确版本覆盖。重连事件缺失时不计时|R5.03 核对实机时钟与实际刷新|
|P2|R5.01 海克斯独立数据|L3|每档最多一张联动高亮，攻略缺失时本地查卡和手动记录可用。258 项本地品质与拼音检索，确认操作前置，进化装备按可购前置报价。已选与候选分离，首字母快查和三品质按住速览。已确认强化联动公开核心装备、13 组流派称号与单局一次娱乐语音，复盘仅按结算重建。F12 · 海克斯机制、避坑与攻略来源。F4 · 海克斯强化机制与装备复盘。强化图鉴跨标签页按英雄联动个人实选、同局共现和公开攻略，近期对局直达结算|当前公开页为全球参考，待核对明确标注国服的真实列表。不提供强化胜率|
<!-- handoff:end -->

[出装与教学复核用例](plans/35-review-actions.md#动态出装交接)覆盖玩家端的取舍和撤回。下方为实现及历史证据，不能替代当前验收等级。

### 采样与现有实现

**R1.01 · 数据源审计** 两份 440 归档复算完成。重开无完整区间，中途局击杀 78/78、十席一致 11/15。跨窗助攻及归属见[统计口径](plans/35-review-actions.md#采样统计口径)。[36 审计](plans/36-source-audit.md)补充分路覆盖与时间线解析对照，尚无同场赛后证据。本轮不向用户补采。

**R3.01 · 攻略来源与版本台账已落地 Go 业务层（ace27b7，绑定见 50abea1）**。新增 [ledger.go](../internal/guides/ledger.go) 与 [ledger_test.go](../internal/guides/ledger_test.go)，并在 [opgg.go](../internal/guides/opgg.go)、[mayhem.go](../internal/guides/mayhem.go)、[rotating.go](../internal/guides/rotating.go)、[service.go](../internal/guides/service.go) 与 [builds.go](../internal/livegame/builds.go) 接入 `SourceLedger`：明确记录 `PreferredRegions`（峡谷 `kr`/`cn`，海克斯 `cn`）与 `ActualRegion`（OP.GG MCP 与 `/zh-cn/` 公开页均如实标 `global`，绝不将语言地区或未知区域冒充韩服/国服），区分来源页面、查询参数与实际响应覆盖，并按跨版本、缺版本、过期、队列不符、来源缺失、许可禁用自动降级并阻断局内出装推导。通过 `cmd/functioncheck` 与 `go test -race ./internal/guides ./internal/livegame ./internal/liveprobe ./cmd/liveprobe`。

**48e8cbf · R2.04 快览局势层次与核心/黑马/威胁同人合标已接入 Electron 候选**。[QuickFrame.vue](../frontend/src/components/QuickFrame.vue) 与 [uiText.ts](../frontend/src/uiText.ts) 固定按「局势（双方候选、击杀/等级变化）→ 本人状态与反馈 → 装备/金币」三层渲染，并在不改动 `quickwire` 契约的前提下将 `feedback` 的直接威胁来源合并标注至对应敌方候选（如 `劫 · 黑马候选 · 威胁`），撤回即消。[electron-browser.cjs](../frontend/tests/electron-browser.cjs) 已在 `400×320` 与 `780×480` 双视口通过双核、核心兼威胁、本人黑马、无历史/均势未知与长中文英雄名的无溢出错位回归；Electron 宿主 84/86（2 跳过）与 Vitest 100/100 全绿。

**9fe5b22 · R2.02 两个独立智能槽位已接入 Electron 候选**。[u3SlotScheduler.ts](../frontend/src/design/u3SlotScheduler.ts)、[captionPreferences.ts](../frontend/src/design/captionPreferences.ts)、[U3Caption.vue](../frontend/src/components/U3Caption.vue) 与 [AutomationView.vue](../frontend/src/components/AutomationView.vue) 已接通按真实分路/阶段/有效期的双槽自动调度（ADC 遇威胁优先自身生存，中野辅与中后期上单允许资源与威胁并存，位置未知不猜）以及双槽独立固定/关闭偏好；常驻冻结期仅原位刷新数值或撤回、单次空字幕通知去重，不轮换新模块。通过 Vitest 100/100、`check-copy`/`check-styles`（70 组件）、双构建、CSP、`test:electron` 与 Electron 宿主 84/86（2 平台跳过）。真实资源行仍受 R3.05 门禁约束。


**7eeff78 / e316771 · R1.07–08** [排位分项变化与位置反馈](../docs/LIVEGAME.md#排位候选的证据展示)已接入 Electron 候选的桌面与快览。未启用五档综合局势、分阶段权重或自动播报。核实真实事件和位置职责后再决定门槛。

### 历史接力记录

以下各条的先后顺序只适用于当时的提交。当前任务以本节顶部及 35 清单为准。

**f948a4d · R1.03 / R1.06** 420、440 的推进候选已接入共享交战跟踪与交接状态机，见[轮转说明](../docs/LIVEGAME.md#实时推进候选轮转)。下一阶段优先补 R1.07 双方局势的实时可观测依据，区分当前差距、变化与证据缺失。并行准备 R1.01、R1.09 正常排位现场报告。其他四条终结途径及五维评分仍受证据约束，不把候选当成最终核心。

**7079fe2 · R1** 结算间复核、个人直接击杀反馈和桌面「本局观察」已接入 Electron 候选。按 [35 清单](plans/35-review-actions.md#采样统计口径)分列已有的 420、440 证据，未覆盖的队列保留未知。校准分阶段轮转、位置职责和双方五维，核查其他终结途径是否有可靠归属。无依据保持未知，不开启自动播报。

R0 窄窗、复盘与统计已完成离线回归。现场采样、页面评审、默认切换分别记录。

- 2026-12-18 **前端 M6 候选工作台与 P4 升级事务第四步（历史交接，已校正验证范围）**
  - 前端 M6 记录的候选界面改动包括 `48px` 标题栏与日/夜滑动开关、左侧会话树（个人主页 → 当前对局 → 玩家战绩 → 游戏辅助 → 海克斯大乱斗 + 底部独立内联搜索与自动化浮层 + 侧栏收起/展开）；[HomeView.vue](../frontend/src/components/HomeView.vue) 移除原版「概览」顶栏并将「刷新数据」并入「最近战绩」栏；[PlayerProfileHeader.vue](../frontend/src/components/PlayerProfileHeader.vue) 内联完整「近期分析」与递进查询返回栈（支持鼠标侧键/`Alt+←`）；队列 `480`（快速模式）前后端映射；[AutomationView.vue](../frontend/src/components/AutomationView.vue) 三分类整合（对局自动化 / 浮窗与攻略 / 快捷键）；[SettingsPanel.vue](../frontend/src/components/SettingsPanel.vue) 收口为诊断与关于；[MatchStage.vue](../frontend/src/components/MatchStage.vue) 彻底去除跳转旧 `MatchRoom` 的套娃，改为原画下方独立五阶段步骤条、可点击查战绩的召唤师头像小队卡与右侧备战/自动化面板；[HextechView.vue](../frontend/src/components/HextechView.vue) 定名「海克斯大乱斗」并升级为个人高频强化聚合、实测胜率与组合联动反查；[RankEmblem.vue](../frontend/src/components/RankEmblem.vue) 移除自制矢量兜底，本机拉齐并 SHA-256 核验 10 张 Riot 官方段位 PNG。
  - **海克斯大乱斗阶段性说明（待数据补齐后按原设计升级）**：当前 [HextechView.vue](../frontend/src/components/HextechView.vue) 的「个人高频强化聚合 + 组合反查 + 本地词条搜索」属于**受限于现有本地数据的过渡版本**（目前尚缺强化效果描述、英雄适配分析、强化联动组合数据及局内实时选卡识别）。待后续海克斯数据与局内识别能力补齐后，需按既有设计重构升级为完整体验：主窗口承担强化效果图鉴/英雄适配/组合研究与版本参考，局内承担原生三卡上方轻贴标与联动提示，赛后承担娱乐模式专属复盘。
  - P4 第四步：新增 [coordinator.go](../internal/candidateupdate/coordinator.go) 与 [coordinator_test.go](../internal/candidateupdate/coordinator_test.go)，落实同卷独占载荷暂存（`StagePayloadDir`）、显式用户确认与非局内门禁、单实例锁（`O_CREATE|O_EXCL`）、受保护正常退出协调（`ExitCoordinator`）与健康检查失败自动隔离回滚；四个产品更新入口继续保持禁用，待后续真实跨版本与公开清单来源核验后再独立评估开放。
  - **验证更正**。原交接记录的本地测试通过仅适用于当时环境。[15a5aa0 的远端检查](https://github.com/ZJing1125/LeaguePingo/actions/runs/50129794224)中 Linux 便携检查与质量检查通过，Windows 构建因 `TestGuidePreparationCachingModeAndFailure` 预期 partial、实际 loading 失败，后续发布及官网步骤跳过。此后到 `de92c96` 只有协作文档提交。Linux 竞态专项连续三次通过，仍需定位 Windows 根因。当前不能标记全量通过。

- 2026-12-17 **M1–M5 视觉交互定稿 + M6 第一批正式组件化工程落地**：
  - 视觉与动效定稿：锁定「海克斯冰青（深色 `#070B12` / `#101827` + 冰川青 `#54D2E8` + 克制香槟金 `#C9B07A`；浅色象牙纸 `#F6F5F1` + 深海青 `#117087`）」双主题、物理弹簧微交互与减少动效（保留 90ms 柔和透明度过渡）；确认**档案与战绩沿用原版排版设计与信息展示**。
  - M6 第一批正式代码：[tokens.css](../frontend/src/design/tokens.css)、[theme.css](../frontend/src/theme.css)（`:root[data-host="electron"]` 统一双主题色板，消除旧紫灰割裂且零破坏原版 `HomeView`/`PlayerView` 排版）、[SessionRail.vue](../frontend/src/components/SessionRail.vue)（弹簧按压 + 毛玻璃自动化轻浮层 + 精致 `Ctrl+K` 弹窗）与 [MatchStage.vue](../frontend/src/components/MatchStage.vue)（通栏原画氛围光晕 + 细分割线语义标题 + 物理微交互）。
  - 自动化验证：`check-copy`（68 组件）、`check-styles`（68 组件）、Vitest 91/91、全量 `vue-tsc`、production/electron 双构建、`electron-csp`、`test:electron` 与 `workspace-browser.cjs`（1280/1080/880 实图核验）全部通过。

- 2026-12-17 **Windows CI 阻断修复 + P4 第三步（NSIS 安装器写入完整目录回执）**：
  - CI 阻断修复：查明 `91f0bfb`（`50050977421`）全部自动化测试与 EXE 构建通过后在 `artifacts.mjs` 失败于 `Not managed evidence: artifacts/leaguepingo-ci/workspace.png-1080.png`（因 `scripts/build.sh` 传入 `workspace.png` 而 `workspace-browser.cjs` 直接拼接 `-${width}.png` 产生双 `.png` 后缀）；已修复 [workspace-browser.cjs](../frontend/tests/workspace-browser.cjs) 去除 `.png` 后缀再拼接尺寸名，以恢复 Windows CI、预发布与官网分发。
  - P4 第三步：[installer-policy.cjs](../electron/scripts/installer-policy.cjs)、[installer.cjs](../electron/scripts/installer.cjs)、[installer-smoke.cjs](../electron/scripts/installer-smoke.cjs) 与 [installer.test.cjs](../electron/scripts/installer.test.cjs) 已接通 `.leaguepingo-install-receipt.json`（与 Go `candidateupdate.InstallReceipt` 完全同构）：打包生成、NSIS 安装写入、卸载精确删除与安装后烟测核验；Electron 84 项测试（82 通过 / 2 平台跳过）、`cmd/functioncheck`、`go test -race ./internal/candidateupdate` 与 `test:electron` 均通过。

- 2026-12-17 **P4 第二步 Go 事务引擎 + MatchStage 赛后真实经济差曲线**：
  - P4 事务引擎：新增 [transaction.go](../internal/candidateupdate/transaction.go) 与 [transaction_test.go](../internal/candidateupdate/transaction_test.go)，按 [04-upgrade-transaction.md](plans/04-upgrade-transaction.md) 落实同卷校验、每边界同步持久化可恢复日志（`.leaguepingo-upgrade-tx.json`）、双步目录交换、健康检查失败自动隔离回退、全中断点幂等恢复及用户 Roaming 配置零触碰保护；`cmd/functioncheck` 与 `go test -race ./internal/candidateupdate` 通过，四个产品更新入口继续禁用。
  - 前端路线 B：[MatchStage.vue](../frontend/src/components/MatchStage.vue) 赛后复盘接入按需读取的真实 `MatchTimeline` 己方经济差曲线（`.gold-curve`，复用 `analysisCache` / `acquireTimeline` 与 `teamGold` 严格 5v5 校验、SVG 折线与时间滑块、最大领先/落后实测节点，不自动发请求），通过 91 项 Vitest 单测、`check-copy`/`check-styles` 与 `test:electron`。

- 2026-12-17 **路线 B 自动化浮层 + P4 安装目录完整回执核验基础 + CI 核查**：
  - 前端：[SessionRail.vue](../frontend/src/components/SessionRail.vue) 底部新增轻量自动化状态浮层（`.auto-dock` / `.auto-popover`），在 [App.vue](../frontend/src/App.vue) 复用 `useAutomation` 只读状态与显式跳转入口（不绕过 `AutomationView` 草稿/保存守卫），通过 `workspace-browser.cjs` 与 `check-copy` / `check-styles`。
  - P4 升级事务第一步：新增 [install_receipt.go](../internal/candidateupdate/install_receipt.go) 与 [install_receipt_test.go](../internal/candidateupdate/install_receipt_test.go)，按 [04-upgrade-transaction.md](plans/04-upgrade-transaction.md) 落实 `.leaguepingo-install-receipt.json` 逐文件大小/SHA256 核验、拒绝缺完整回执的旧安装、拒绝未知额外文件/目录/符号链接、核对 `.leaguepingo-candidate.ini` 一致性，`go test -race ./internal/candidateupdate ./internal/releaseversion ./internal/updatecheck` 通过；四个产品更新入口继续保持不可用。
  - CI 追踪：`50036768277`（`b285a33`）的 Linux 与 Quality 通过，Windows `build.sh` 在 `companion-browser.cjs:323` 点击 `.sidebar-player summary` 稳定性等待超时（本地复测 13s 通过），导致预发布与官网分发步骤被跳过，需关注本批 CI 运行结果。

- 2026-12-17 **B3–B5 视觉与赛后复盘落差补齐**。[MatchStage.vue](../frontend/src/components/MatchStage.vue) 已接入各阶段真实五马 `RatingBadge`/隐藏态、本人行高亮及 `review` 阶段的**赛前五马预期 vs 赛后真实战绩/胜负/伤害占比/资源对照**（通过 [workspace.ts](../frontend/src/design/workspace.ts) 的 `reviewSummary` 纯函数严格按 `connectionId/gameId` 隔离，无虚构字段）；[QuickFrame.vue](../frontend/src/components/QuickFrame.vue) 候选英雄补齐本地 `GameIcon` 与本人/黑马分层徽章（400×320 拥挤十人回归通过）；[U3Caption.vue](../frontend/src/components/U3Caption.vue) 补齐资源/装备语义左细边。`check-copy`、`check-styles`、90 项 Vitest 单测、双模式构建与 `test:electron` 全部通过；下一步仍待国服实机评审 B3–B5 及 Schema 3 排位采样。

- 2026-12-17 **B3 排位快览**。[推进候选与本人反馈](../docs/LIVEGAME.md#u3-排位推进候选)接入 Electron 候选首帧。合成回放、竞态、编译后浏览器和 Linux 原生离线验证通过。下一步用[离线复核](../docs/LIVEGAME_PROBE.md#离线复核单局报告)分队列统计真实样本，另核建筑归属、独立交战边界和 Windows 输入。无国服报告，匹配率未知。多途径核心评分仍限回放。

- 2026-12-17 **B3 事件可信度验证工具**。[Schema 3 采样与解读](../docs/LIVEGAME_PROBE.md#schema-3--十人击杀参与核对)已接匿名事件匹配、十人 KDA 核对和不可用区间分类。仅开发工具按声明补丁及 420/440 队列记录，未新增产品请求。未获取国服现场样本。下一步可先做匿名报告的离线质量复核，实际匹配率、计数延迟和独立团战证据仍待验证。

- 2026-12-17 **B3 局内分析数据接入**。[十席击杀覆盖核对](../docs/LIVEGAME.md#十席击杀覆盖核对)已接候选引擎的排位区间结算，普通采样不解析参与者。Linux 合成回放、模拟 HTTP、竞态和 portable 通过。仅输出内部匿名覆盖情况，不调整五马、核心判定、字幕与 U4。下一步在独立脱敏采样中统计事件匹配与计数一致性，再评估哪些线索足以支撑独立团战和贡献途径。国服实测尚缺，不能用击杀次数替代团战次数。

- 2026-12-17 **B3–B5 候选回归**。B3 字幕两行可单独关闭，B4 补测 324 DIP 十禁用头像，B5 新增固定查询和迟到结果隔离。编译后浏览器与 Linux Electron 离线测试通过。[候选操作](../docs/FRONTEND_GUIDE.md#路线-b-候选预览)。下一步仍需用户评审桌面和伴侣、Windows 国服实机核验。
- 分发追踪：[108741f 的 CI](https://github.com/ZJing1125/LeaguePingo/actions/runs/49880766930) 已生成默认产品预发布，官网步骤未通过。检查时上海 COS 的 v0.2.0-dev.g108741f5 六个附件均返回 404，官网清单为 v0.2.0-dev.g0046d8b6。后续核对新运行及外部同步，不能据此判断候选已交付。

- 2026-12-17 **B3–B5 候选联动**。新增[开关与验收说明](../docs/FRONTEND_GUIDE.md#路线-b-候选预览)。B3 已接手动快览松键后只读双槽与带版本撤回。B4 新增选人五阶段证据、原画切片、预选被禁与固定备战区。B5 已接五阶段舞台、会话导航、Ctrl+K、窄窗及共用备战，仅隔离预览。无需用户立即操作。
  - 待确认：桌面舞台的首屏信息量、左侧会话树与选人伴侣的可读性。确认前不替换默认桌面，不扩展到其他正式 U4 页面。
  - 工程余项：完善生产资源规则和十席可信信号，核对国服选人计时字段、Windows 混合 DPI 和游戏前台穿透。当前没有自动识别战斗，不承诺切换时机；无真实交战证据时继续手动触发。

- 2026-12-17 **路线 B 第 3 步第二批**。[游戏客户区定位](../docs/HOST_GAME_BINDING.md#u3-游戏客户区定位)已接 Electron 快览与 6 秒字幕预览。Linux 原生离线验证通过两种分辨率，Windows 仅完成交叉编译。下一批推进双槽调度与可撤回的只读常驻字幕，继续补资源规则和十席可信信号。跨越两屏的窗口暂缓显示，混合 DPI 实机待验。

- 2026-12-17 **路线 B 第 3 步首批**。Electron 候选已接[按住快览](../docs/HOLD_INPUT.md)居中高亮布局与[可选 6 秒轻字幕预览](../docs/LIVEGAME.md#u3-候选轻字幕预览)。默认 Wails 不变。常驻、战斗冻结、Windows 穿透与国服实机尚未验收。

- 2026-12-17 **前端设计母版（Unified Design Master）已定稿锁定并启动正式工程基础第 1~2 步**：[架构说明](plans/34-frontend-architecture.md) 与离线交互母版 [34-frontend-architecture.html](plans/34-frontend-architecture.html) 已完成全部 P0/P1 评审收尾（U3 游戏内主入口 C 轻字幕 `top: 19%, left: 1.4%` + 58cqw 重点高亮快览 + 双槽独立固定 + 指针/失焦安全释放 + 海克斯原生卡顶贴标；桌面主工作台 U4 左侧会话树 + `880×620` 图标栏渐进响应 + `Ctrl+K` 真搜索与焦点陷阱 + V2 五阶段舞台与赛后复盘；客户端选人伴侣 324px 原画切片全阶段稳高与跨窗口换英雄同步），通过 `node collab/plans/34-frontend-architecture.mjs` 离线校验。正式工程基础已在 [tokens.css](../frontend/src/design/tokens.css)、[tokens.ts](../frontend/src/design/tokens.ts) 与 [matchWorkspaceContract.ts](../frontend/src/design/matchWorkspaceContract.ts) 落地，附 Vitest 回归测试 [designFoundation.test.ts](../frontend/tests/unit/designFoundation.test.ts)（不替换当前默认 Wails 线上页面）。

- U3 第六轮[局内视野原型](plans/33-hud.html)只供设计对照。浏览器打开仓库内 HTML，按 1、2、3 比较侧边、顶部和轻字幕，4 查看原画。用户选定 C 轻字幕作为常驻默认，A、B 仅供对照。手动模拟团战时延后阶段切换，不代表已能自动判断交战。Q 独立切换概览、重点高亮、紧凑概览与融合版。用户选定重点高亮作为快览默认样式，按住空格查看十人分析，其他样式仅供对照。空格仅供演示。背景来自 [Riot 教学页](https://www.leagueoflegends.com/en-us/how-to-play/)，可改用本地截图，数据均为虚构。执行 `CHROMIUM_PATH=$(command -v chromium) node collab/plans/33-hud.mjs` 可离线检查四种视口、三种常驻布局、四种快览、五种分路和两个阶段。480 组通过，融合版与紧凑概览的主要区块位置、文案、字号及面板尺寸一致。待补完整原生 HUD 遮挡对照和设计评审，未接产品或实战数据。

- 2026-12-16 [十席参与与核心候选](../docs/LIVEGAME.md#十席参与与核心候选)已接双方匿名计数。多人参与只给覆盖上下界，核心晋升条件仅合成回放。[开局交接回放](../internal/livegame/handoff_test.go)已覆盖多核并存、旧核心退出、缺失历史和断流。[身份核对回放](../internal/livegame/opening_binding_test.go)已覆盖换位、交换英雄、隐藏身份、同名换人和重连。[迟到资料回放](../internal/livegame/opening_refresh_test.go)已验证接管前补齐、接管后只撤回历史依据。[候选开局状态](../internal/livegame/opening.go)已接快照更新、采样核对、换代和退出清理，仅保留匿名覆盖。[非重叠贡献区间](../internal/livegame/contribution.go)已接候选采样，边界纠正与断流回放通过。[跨区间团战去重](../internal/livegame/episodes_test.go)已通过合成回放，实战缺少已确认的团战边界。[迟到更正与撤回](../internal/livegame/episode_revision_test.go)已通过合成回放。下一批核对不同终结途径的证据独立性，避免撤回一项时误伤其他有效依据。

- 2026-12-15 [局势分析首批](../docs/LIVEGAME.md#峡谷差距与局势比较go-内部)已把峡谷累计击杀与总等级的差距变化接入同帧摘要。五维比较仅离线回放，阶段换权不能制造趋势。[反转持续性](../internal/livegame/reversal_test.go)已覆盖中断重置与同秒纠正。[本人参与](../internal/livegame/timeline.go)已分开比较个人频率、团队击杀频率与占比。参与次数不直接作为核心判断。

- [U2 设计决策与工程实现对照表](plans/32-decisions.md) 2026-12-14。继续设计前先核对已确认项，再查专题。按分路、阶段、个人处境与团队职责调度，两个槽可独立固定。ADC 对大龙的默认关注度低于中野辅，不重开方案选择。[双槽调度](../internal/livegame/slots_test.go)已离线验证锁定、去重、过期与战斗冻结。[三项冲突](plans/32-decisions.md#三项冲突对照)已完成独立模拟，Go 回归见对应 CI。[依据分别过期](plans/32-decisions.md#同一事实的多项依据)已加入离线调度，[同级有限抢占](plans/32-decisions.md#同级信息允许有限抢占)已获确认并加入合成回放。[装备报价回查](../internal/livegame/quickbuild_test.go)已完成 Go 同批验证。[按住冻结与撤回](../internal/livegame/quickhold_test.go)已完成 Go 回放。[按键至窗口路径](../docs/HOLD_INPUT.md#electron-候选按住路径核查)已核查并修正重连、前台校验与发送顺序。[冻结快照与布局回执](../docs/HOLD_INPUT.md#按住专用冻结帧)已接入候选。Linux 真实 Electron 已离线验证隐藏布局、首次捕获和松键撤回。[caeafd3 的 Windows 验证](https://github.com/ZJing1125/LeaguePingo/actions/runs/49548940656)已通过源码、目录包与安装后测试。国服焦点和首帧仍需单独验收。
- [同帧摘要与快览事实](../docs/LIVEGAME.md)已在 Go 候选采样循环预先生成。[13 组输入](plans/31-capabilities.md)复测通过，未接 IPC 和新界面。快览禁止渐进加载，不另设阶段面板。
- U2 前序记录见[能力分工](plans/26-analysis-map.md)、[代码证据](plans/26-analysis-evidence.md)、[首轮回放](plans/27-analysis-replay.md)、[局势与本人风险](plans/28-situation.md)、[事件归因](plans/29-attribution.md)及[连续纠错](plans/30-corrections.md)。
- [U1 产品盘点与九阶段旅程](plans/25-u1.md)及[53 个接口与验收基准](plans/25-u1-checks.md)已整理。U2 延续任务优先级与打断边界讨论。前端从头设计，[P3 三版快览](plans/24-hud-review.md)只保留历史行为与回归证据。
- 2026-12-13 产品基线 8015fcd 的 [CI](https://github.com/ZJing1125/LeaguePingo/actions/runs/49097936415) 六项通过，官网预览清单指向 v0.2.0-dev.g8015fcd0。默认交付仍为 Wails。

- **P3 首批 · BUG-0193** 已修复默认穿透快览末排裁切。[真实 Vue 回归](../frontend/tests/hud-layout.cjs)复用 Electron 模拟桥。960×600 多计时、960×640 多计时叠加长警告和交互回切通过。下一批复核极小只读窗口、系统 DPI 与焦点。整体视觉待评审。

- [当前路线图与复测](plans/23-roadmap.md) 2026-12-13。旧版发布状态仅作历史记录。首批已验证真实 Vue 快览的裁切、交互与休眠，离线回放及政策核查并行。P4 从完整安装回执开始。

### 分项记录与历史基线

- [国服与 Riot 政策核查](plans/22-compliance.md) 已区分腾讯授权、WeGame 接入、Riot 登记与功能边界。未发起对外申请。下一步整理分版本端点用途和匿名回放。
- [四类取胜途径](plans/21-route-evidence.md) 官方样例与现有解码已核查，五项合成检查通过。下一步做离线匿名回放，局内自动结论需单独核对政策与国服范围。
- [核心能力](plans/20-carry.md) 已确认终结比赛的定义及五维评价。晋升需至少一种可信取胜途径。十项合成检查通过，已转入证据复核。
- [个人贡献](plans/19-contribution.md) 已确认四维、分位置和阶段评价。六项合成检查通过，作为核心能力的部分证据。
- [核心转移](plans/18-core.md) 已确认五马给出开局预期，实际表现接管。开局人数随最高分、相邻分差与全队分布变化。新核心晋升与原核心退出独立判断，仍具备终结能力时可保留双核。十四项合成检查通过，待验证突出与稳定贡献的证据条件。
- [发育评价 D](plans/17-development.md) 整体、对位、核心与成长分别核验。七项合成检查通过，已转入核心转移验证。
- [五维分档实验](plans/16-assessment.md) 完整枚举 3125 组合成输入，验证权重敏感性和缺项范围。已确认 D，按证据分别给出五档、仅方向或分项事实。六项联动回放通过。已转入发育分布验证。声线和语速选择暂缓。
- [语音来源 C](plans/15-voice-source.md) 开发端开源模型预生成。Kokoro 中文版两种音色、两轮共十二句 CPU 试制，未选定上线音色或确认分发权。
- [分类语音](plans/14-voice.md) 已选各类别独立配置战斗权限、预生成语音包优先、Windows 本地 TTS 兜底。首次引导提供试听，玩家自行选择高清、系统或关闭。排位专业简洁、海克斯轻松活泼。二十项离线检查通过，待定其他队列风格、未知状态权限与语音授权来源。尚未接入播放器。
- [布局实验](plans/13-layout.html) 已选 E，支持预设、拖动、缩放和锁定。81 组浏览器预设验证通过，未接入产品。默认分散贴靠，编辑冲突只提示，模拟进局锁定。已验证浏览器内分模式保存与刷新恢复。
- [战斗免打扰核查](plans/11-combat-evidence.md) 官方样例、Overwolf 文档和两个开源实现均未证实安全脱战信号。四种静默窗口均有反例。保留原位更新和主动快览，不放开自动弹窗。
- [D4 动态局势讨论稿](plans/10-d4-assessment.md) 已确认整体五档、独立趋势、五维动态权重与海克斯独立模型。已验证仅切换权重可能导致反转，现有计时事件无法判定归属。已确认表现、成长、资源可共同解释局势。已确认周期刷新、关键事件重算与连续两次确认。普通换档采用 C（独立新依据或持续满 30 秒），十五项离线刷新检查通过。已确认重大事件立即重算，整队换档仍需证据确认。已确认常驻至多一个主因、快览至多三个、详情保留完整依据。HUD 选 D，任何自动更新不得增加遮挡，只有主动操作可展开。七项合成显示检查与 36 组独立布局实验通过。当前无法可靠判断本人脱战，自动卡片先保持关闭。待验主因稳定性与安全显示条件。
- [D4 数据源核查](plans/09-d4-sources.md) 公开韩服时间线可验证字段，当前排位样本不合格。已选 C，离线统计工具与凯尔参数提取已实现，待授权样本验证，未确定公式或 UI。
- D3 基于 7294199 实现[十人区间指标](../docs/LIVEGAME.md)，Linux 合成与竞态通过。尚未接入界面或自动提醒。国服连续性仍待验。

- D1/D2 基于 a01ce63 加入[匿名窗口](../docs/LIVEGAME.md)与[探针 schema 2](../docs/LIVEGAME_PROBE.md)。Linux 合成与竞态通过，国服 KDA 覆盖、十人连续性和 Windows 帧时间待测。尚未启用评分或 UI。
- V1 已将内嵌表和图集更新到 16.24.1，见 BUG-0191 和[检查入口](../docs/LIVEGAME.md)。旧试跑记录只描述升级前基线。下一步验证十人归属与 KDA 覆盖。

- [版本专项试跑](plans/08-version-review.md) 基线 bdea5f3。已隔离验证装备表与测试夹具，当时内嵌表为 16.23.1，已由 V1 更新至 16.24.1，国服购买验收待办。
- [局内数据核查](plans/07-live-data.md) 基线 c0f9571。优先核对装备版本，再验证十人跨帧归属与 KDA 覆盖。合成反例和 Linux 两包竞态通过，未增加实机证据。

- [产品能力复核](plans/06-capability-review.md) 已完成源码盘点。05 为探索草稿，下一步建议先核对匿名局内趋势证据与海克斯识别可行性，界面待讨论。

- **M2 设计评审** 基于 1d828aa 制作[离线原型](plans/05-hud-prototype.html)和[评审方案](plans/05-product-design.md)。Linux Chromium 36 组合成布局通过。布局确认后再用 Vue 真实十人组件复测长名、窄窗和异常帧。默认产品、线上计时与 G1–G4 状态不变。

- R1 首批已落实 LCU 请求边界、HUD 权限和 IPC 回复外层校验，见 TECH_DEBT。147319e / CI 48959555628 六项通过。R1 第二批补充事件和 bootstrap 校验、依赖复核及 Dependabot 策略，R2 已接通候选快览，见 BUG-0190。P4 事务计划保留。

- **治理入口** 先读[根规则](../AGENTS.md)与对应领域规范。按[技术债与产品能力矩阵](TECH_DEBT.md)查缺口，按[工程索引](../docs/ENGINEERING.md)追溯旧规则。此次仅变更治理和验证入口，原 P4 计划及默认产品状态保持不变。

- **历史交付验证（8bbee17）**：产品提交 `8bbee178e2be3a03e374cb9dda578657150c6ef5`，全部6个[CI任务48947678913](https://github.com/ZJing1125/LeaguePingo/actions/runs/48947678913)成功。默认Wails预发布/官网为`v0.2.0-dev.g8bbee178`；2026-12-12已独立核对六附件集合、清单哈希/大小、匿名HEAD200、源码首项和首页按钮。Electron仍是内部候选，P4未整体完成。
- **本批完成（BUG-0181–0185）**：失败安装缓存的11个原生恢复场景通过；完整候选归属/封存、当前/有效回退保留、显式pin及持句柄精确删除通过。三份完整候选通过真实Go命令轮转，指定pin被修改时仍保护有效回退。设置v1显式导入、源哈希绑定、仅新建发布与Sidecar配置租约通过Windows普通/竞态测试；内部NSIS blockmap、独立更新清单及方向/复用预检通过实际包装/安装/启动/卸载。63项Node（Windows61通过/2跳过）、78项前端及完整Go/竞态/浏览器/默认安装通过，见ELECTRON_PROGRESS。
- **本批完成（BUG-0186）**：独立Go HTTPS下载、块复用重建、固定来源/禁重定向、双SHA、共享请求/响应体预算、取消/故障/受限第二源和一次整包回退均通过Windows普通/竞态。CI实际174609366字节NSIS经回环HTTPS验证整包/差分/Range回退三路径，保持原件不变，随后实际安装/启动/卸载和封存通过。64项Node（Windows62过/2跳过）、78前端与完整CI通过；派生旧基线仅验证算法和传输，不是已发布跨版本/CDN节省率证明。
- **P4 后续开发**：按[升级事务施工方案](plans/04-upgrade-transaction.md)，先补安装目录完整回执（现有INI仅AppId/Commit），再独立载荷准备、正常退出协调、同卷目录交换、健康检查和可恢复日志/中断回滚；保留未知文件/进程/旧格式。首启迁移UI、已有目标显式合并、公共清单认证与来源配置/实际CDN和跨版本验收仍待实现。四个Electron更新入口继续不可用；签名、公开上传、默认切换和main合并后置，当前没有需用户立即决策的新事项。
- **核心任务与已知边界**：
  1. P1：2999基础采集、隔离、出装基线/补差价及G4工具已实现。12月8日国服16.23训练营已有部分实测，确认HordeKill等事件、敌方装备视野限制和CS按10取整/滞后；龙魂/远古龙、娱乐模式与正常队列仍待补。生产计时规则继续未核验/未启用；威胁克制、同效果去重、娱乐模型和开野参考仍有代码缺口。
  2. P2：daa9309已修复Ux同级游戏归属、侧栏追踪缓存/DPI、Go局内切换热键与默认居中。管理员/1920×1080/100%/国服训练营已有穿透、首个右键和Alt+Tab记录；不能据此推断真实团战、多屏DPI和性能达标。客户端切换、主动UAC、显示模式/Snap仍待实现。
  3. P4：目录/ASAR/品牌、NSIS及真实安装/启动/清单卸载已有CI证据（BUG-0177–0180）。完整候选轮转/真实命令桥接、设置v1显式迁移与内部blockmap/更新清单已有验证；8bbee17又通过Go受限下载及实际NSIS回环重建。首启迁移UI、覆盖升级/回滚、产品/公共来源集成与独立上传仍待实现，4个更新入口继续降级。缓存恢复已由c1642f7的CI验证。
  4. R2 快览信息条有合成验证，HUD专项视觉与弹出时机尚未定稿，Tailwind尚未接入；默认十席裁切已修，极小窗口待测。签名证书按原计划后置。真实游戏证据按下方G1–G4分项记录，不能统一标为“全未测”或“全通过”。
- **P0 放行门禁**：
  - `go test ./...` 全绿。
  - 手动拉起 `leaguepingo-core.exe` 验证随机端口握手、鉴权拦截，以及杀死父进程后 1 秒内自退出。

---

## 3. 实时进度与实机验收看板

**3c1fa5f · [CI 记录](https://github.com/ZJing1125/LeaguePingo/actions/runs/50647964943)**。Linux、Windows 构建与候选安装验证通过，来源样本、物理槽位、伤害倾向、双够买文案和局内教学开关已有更新。[执行记录](plans/35-review-actions.md#执行与回写)区分代码、自动化与缺口。未取得这三项的独立产品验收或国服实机结论。默认下载仍为 Wails。

### 历史验证记录

**8a70513 · R3 接手前复核**。Linux 上攻略和局内引擎竞态测试通过，另用临时 Go 用例复算 [16.24.1 大棒成本对照](plans/35-review-actions.md#动态出装交接)。现有函数可分别报价，局内仍只选择第一套。多路线筛选和威胁解释待实现，实战效果待验证。

**8a70513 · [Windows 构建复验通过](https://github.com/ZJing1125/LeaguePingo/actions/runs/50640099504/job/156259514800)**。补齐攻略来源绑定后，绑定一致性、Electron 原生离线冒烟、候选打包及隔离安装卸载均通过。国服实机验收单独记录。

**c192809** 整局归档已通过 Linux Go 竞态、vet、staticcheck、functioncheck、portable 和 Windows x64 交叉编译。旧 440 报告的 1,795 帧、17,950 个席位观察、109 个事件通过保留检查。68 次击杀与全场击杀及死亡总量逐帧增量一致，无法追溯个人归属。模拟两小时 7,201 帧、59 个故意不一致区间可复现。新版实机匹配率、真实团战及核心转移尚未验收。

**08cab17 / 972887e** Linux 下复现旧版游戏名归属失败，再验证唯一、跨席冲突、无字段、错误类型、姓名不落盘与新旧报告隔离。Go 竞态、vet、staticcheck、functioncheck、portable、浏览器通过。Vue 100 通过，Electron 85 通过 1 跳过。旧版 440 的 15 段均未匹配，不能从旧报告还原姓名重算。新版采样器已由干净的 972887e 交叉编译为 Windows x64，现场整段结果未知。另修复 [ace27b7 Windows 赛后取消测试](https://github.com/ZJing1125/LeaguePingo/actions/runs/50605462584/job/156151237730)的计时依赖，Linux 竞态重复 100 次通过。未改实际赛后行为、默认产品或发布流程。

**7eeff78 / e316771 / 16c76d1** Linux 竞态、vet、staticcheck、functioncheck、portable、Vue 94、Electron 85 通过 1 跳过，Chromium 桌面与快览、更正撤回、7 项回放、4 项校准、6 项贡献测试通过。合成按住释放约 660 ns/op，只计 Go 函数。无国服正常排位报告，不报真实命中率。开发采样器 Windows x64 交叉编译并核对干净提交，尚未在游戏机运行。无登记交付包。

**7313a21 · CI** [4a80a76 构建](https://github.com/ZJing1125/LeaguePingo/actions/runs/50374422350)在 Windows 主程序验证构建完成后下载 Electron 失败，预发布和官网跳过。仅该下载错误补试两次，Linux 工程验证 39 通过、5 跳过。待新任务核对 Windows 步骤。没有手动重发或切换默认产品。

**f948a4d** Linux 601 秒双边模拟、竞态、vet、staticcheck、functioncheck、portable、Vue 94、Electron 83 通过 1 跳过、浏览器候选交互、7 项回放和 4 项校准测试通过。未测 Windows 游戏体验。此云机无登记安装包。[0bfd7b4 CI](https://github.com/ZJing1125/LeaguePingo/actions/runs/50318421271) Windows 构建和默认 GitHub 预发布通过，官网流程等待 COS 的 BUILD-INFO.json 超时。审查时该对象 404，官网清单仍为 0046d8b6。未手动发布或切换默认宿主。

**7079fe2** Linux Go 竞态、vet、staticcheck、portable、Vue 94 项、Electron 83 项通过（1 项跳过），Chromium 候选页面、7 项回放和 4 项校准工具测试通过。当前工作区正常排位报告 0 份。[上批 ab17c9e CI](https://github.com/ZJing1125/LeaguePingo/actions/runs/50288053925) Windows 和预发布成功，COS 失败，检查时官网仍为 0046d8b6。当前批次不切换默认宿主。

**6051977** Linux Go 竞态、vet、staticcheck、Vue 94、Electron 83 通过 1 跳过，候选构建与 Chromium 浏览器通过。[1fb36f3 CI](https://github.com/ZJing1125/LeaguePingo/actions/runs/50277036048) Windows 和预发布通过，COS 校验失败，官网仍为 0046d8b6。

**d1ce5c4** Linux Go 竞态、vet、staticcheck，Vue 93 通过，Electron 83 通过 1 跳过。无正常排位样本。[上批 Windows 失败](https://github.com/ZJing1125/LeaguePingo/actions/runs/50270686343/job/155055028749)为点赞未确认，de61b9b 改用虚拟时钟，生产逻辑未变，待 Windows 重验。

**6fa3e31** Linux 双方回放、竞态、vet、staticcheck 和函数检查通过。真实排位仍待采样。前批 [03ea0d8 CI](https://github.com/ZJing1125/LeaguePingo/actions/runs/50263651997) Windows 构建和预发布成功，COS 下载校验失败，官网仍为 0046d8b6。

**清单 35 首批 · 2026-12-18**。460e8ca 修复攻略回退、窄窗与上局入口并统一统计，a167237 补复盘回归。[460e8ca CI](https://github.com/ZJing1125/LeaguePingo/actions/runs/50210070085) Linux 和质量检查通过，Windows 构建及 GitHub 预发布通过。官网校验因 COS 缺该版 BUILD-INFO.json 失败，清单仍为 0046d8b6。2640087 新增建筑归属独立计数与新旧报告混合核对，通过 Go 竞态、vet、staticcheck 及 Windows CLI 交叉编译。5088ee1、867c15e 已完成匿名批量复核、排位快照共享、交战修订复核与开局边界的首轮 Linux 自动化，含 Xvfb 原生 Electron 离线联调。未验 Windows 游戏内表现、真实匹配率及完整终结能力。下表的旧提交和 G1–G4 训练营结果仅代表各自行内所列环境。新增验收附在[清单末尾](plans/35-review-actions.md#执行与回写)。

> 状态口径：`待开始` / `进行中` / `待验收` / `已验收` / `暂缓定稿` / `已阻塞`。自动化结果与 Windows 实机验收始终分列记录。

### 五阶段迁移总览

| 阶段 | 模块与交付范围 | 代码实现 | 自动化验证 | Windows 实机验收 | 证据 / 提交 / 备注 |
| --- | --- | --- | --- | --- | --- |
| **P0 · Sidecar 抽离** | appcore、44 个 HTTP 方法、HTTP/WS 鉴权、父进程/EOF 退出与私有窗口持久化/焦点接口 | 进行中 | 8bbee17 的 Linux/quality/Windows 完整任务通过 | 游戏电脑待验收 | 53 前端签名另有 5 个窗口和 4 个未迁更新入口；见 ELECTRON_PROGRESS |
| **P1 · 2999 局内引擎** | 固定回环单次解码、匿名背包、会话/模式/补丁隔离、核心基线与配方补差价、计时算法和独立G4采样工具 | 进行中 | 9e2243f Linux/quality/Windows 与官网通过；解码合成基准另列 | **G4 部分实测（16.23 训练营）** | 已实锤 `HordeKill`/`DragonKill`/`HeraldKill`/`BaronKill`、敌方视野滞后与 CS 按 10 取整；龙魂/远古龙、娱乐模式与正常队列待补测，生产计时仍未启用 |
| **P2 · Electron 双窗壳** | 双窗、侧栏、托盘、纯穿透/显式交互、休眠合并、位置恢复、权限三态、资源诊断、LCU客户端Ux与游戏/热键/授权/焦点共用归属、只读诊断面板/新鲜度及导出 | 进行中 | 8bbee17完整WindowsCI、64项Node/Go（62过/2平台跳过）、78前端、源码/包内/安装后原生及主窗诊断/辅助页拒绝通过 | G1–G3 部分实测 | WeGame Ux/游戏同级与管理员拓扑已有12月8日记录；客户端切换、主动UAC/显示模式、Snap和可选Job Object仍有缺口；资源实际占用未测 |
| **P3 · 前端接入与双入口** | apiClient/desktop、取消/固定错误码、独立 index/hud 输出、已有 Vue 页面与局内快览信息条 | 进行中 | 78 前端单测、原浏览器回归及双入口诊断/休眠/迟到隔离通过 | 待实机 | 旧 Wails 入口集中兼容、DTO 仍保留生成绑定；彻底移除待 P4 |
| **P4 · 验收与 CI 切换** | 受管目录/ASAR/品牌、当前用户NSIS/原生启动/精确卸载、缓存恢复/候选轮转、显式迁移、内部blockmap与Go受限下载/重建；后续可靠更新/公开通道、移除旧壳与默认切换 | 进行中 | 8bbee17完整CI：Go下载/重建普通/竞态、实际NSIS回环三路径、原缓存11/策略10/安装10、真实命令轮转/配置租约、3种原生启动与默认安装通过 | 训练营部分条件已有证据，真实团战/多屏/性能待补 | 目录/NSIS候选不发布；首启迁移UI、产品下载/公开通道、跨版本升级/回滚与签名仍缺，四项硬门槛后方可切默认及合并 `main` |
| **专项 · HUD 视觉布局** | Vue 3 局内计时条、动态出装卡片、海克斯大乱斗等娱乐模式具体排版与样式 | 原型待评审 | 2026-12-12 | 1d828aa 基线 | 已选 E，81 种原型预设复测通过，真实 Vue 快览已有十席回归，编辑器未接入，游戏待验 |

### P4 团战一票否决硬门槛（实机验收清单）

| 编号 | 验收项 | 当前状态 | 实机环境 / 结论 |
| --- | --- | --- | --- |
| **G1** | 无边框团战穿透 + 退出交互后**第一下右键走位**立即到达游戏 | **训练营条件通过（管理员）** | 2026-12-08 Windows amd64 1920×1080/100% 国服 16.23 无边框训练营：按住穿透走位、Go `WH_KEYBOARD_LL` 局内 `Ctrl+Shift+K` 呼出/关闭、关闭后第一下右键走位直接生效；普通权限下热键仍有限制；真实团战覆盖和主动UAC仍待补 |
| **G2** | 重复 `Alt+Tab`、切分辨率、系统 DPI 缩放无白屏、无漂移、无掉层 | **部分实测（Alt+Tab 通过）** | 2026-12-08 1920×1080/100% 重复 `Alt+Tab` 恢复无白屏/漂移/掉层；切分辨率与多屏高 DPI 缩放仍待补测 |
| **G3** | 普通权限 & WeGame 提权热键矩阵 + 关助手 vs HUD 常驻 **P99 帧时间 / 1% Low FPS** 对照 | **部分实测（权限矩阵已确认）** | 2026-12-08 实锤国服 WeGame 下 `LeagueClient/Ux/Game` 均为管理员权限（普通权限助手触发 UIPI）；管理权限下热键正常；P99 / 1% Low FPS 对照与主动 UAC 入口待补 |
| **G4** | `2999` 自定义对局连续采样：匿名席位、装备变化、赛季野怪 `EventName` 核对 `rules.go` | **部分实测（16.23 训练营）** | Win amd64 训练营 1256/1259 帧、`unknownEvents=0`，已实锤 `HordeKill/DragonKill/HeraldKill/BaronKill`、先锋 19:45/19:55→大龙 20:00、敌方装备受视野限制与 CS 按 10 取整；龙魂/远古龙、娱乐模式与正常对局待补测 |

---

## 4. 现有仓库去留速查

| 路径 | 处理方式 | 说明 |
| --- | --- | --- |
| `internal/lcu/`、`source/`、`guides/`、`teambrief/`、`postgame/`、`core/`、`settings/`、`readycheck/`、`actionlane/`、`updatecheck/`、`atomicfile/`、`apperrors/`、`diagnostics/`、`processstats/`、`functioncheck/` | **原样保留** | 零 Wails 依赖，直接编入 Go Sidecar |
| `internal/hold/`、`client_window_windows.go` | **保留并增强** | 新增游戏提权检测、无边框检测、`SetForegroundWindow` 焦点归还 |
| `internal/engine/`、`internal/companion/policy.go` | **保留并扩展** | `InProgress` 挂接 `internal/livegame/`；扩展常驻计时与交互态策略 |
| `appservice.go`、`cmd/` | **改为 Sidecar** | 包装为 HTTP/WS，输出无黑框 `leaguepingo-core.exe` |
| `desktop_app.go`、`desktop_window.go`、`overlay.go`、`overlay_native_windows.go` | **替换为 `electron/`** | P4 验收通过后再移除旧文件 |
| `frontend/src/` | **保留并原地升级** | 拆双入口、引入 Tailwind CSS、替换 `apiClient.ts` |
| `go.mod`、`Taskfile.yml`、`.github/` | **P4 切换** | 保留 Linux 纯 Go/Vitest 门禁，Windows 切 `electron-builder` |

---

## 5. 协作回写与隔离约定

### 回写工作树
1. 维护 [35 清单](plans/35-review-actions.md#先做什么)的当前表、复选框和执行证据。按[交接步骤](ACCEPTANCE_CRITERIA.md#维护当前任务)执行 `node scripts/check-handoff.mjs --sync`，核对首页差异。第 3 节按提交记录验证范围。

2. 凡新踩的坑、接口变化或平台限制，同步追加到 [PITFALLS.md](PITFALLS.md)，写明复现条件、证据与约束。
3. 方案内仍有代码缺口或未实机核验项时，严禁标为“已验收”。

### 禁止打包与部署隔离清单
- **Git 归档与语言统计**：[.gitattributes](../.gitattributes) 已配置 `collab/** export-ignore linguist-documentation=true`，`git archive` 与 GitHub Release 源码包自动剔除本目录。
- **CI 触发隔离**：[.github/workflows/ci.yml](../.github/workflows/ci.yml) 的 `on.push.paths-ignore` 已忽略 `collab/**`，仅同步协作文档会运行[只读交接检查](../.github/workflows/handoff.yml)，不会触发 Windows 构建、发版、COS 上传或官网部署。
- **现有产物链路**：`main.go` 仅嵌入 `frontend/dist`；NSIS / CI 下载包只收编译产物；`.github/workflows/website.yml` 仅处理 `website/**`。
- **未来 Electron 打包要求**：P2/P4 新增 `electron-builder` 配置时，**必须显式排除 `collab/**`**，禁止进入 `app.asar` 或 `extraResources`。

---

## 6. 规划详案与审查方法

- [35 审查后纠正与完善清单](plans/35-review-actions.md) 汇总执行顺序、依赖、复现、验收与回退要求。

- [01-stack-refactor-and-livegame.html](plans/01-stack-refactor-and-livegame.html) — 技术栈重构定型、双进程通信/Watchdog、仓库去留清单与 `internal/livegame/` 2999 局内引擎详案
- [02-electron-overlay-and-migration.html](plans/02-electron-overlay-and-migration.html) — Electron 主进程规划、双窗口穿透与焦点归还实现、HUD UI 暂缓约定、五阶段迁移与 CI 切换详案
- [05-product-design.md](plans/05-product-design.md) — M2 对局快览与娱乐模式交互方案、评审步骤和放行条件
- [33-hud.html](plans/33-hud.html) — U3 局内常驻 C 轻字幕（`top: 19%, left: 1.4%`）与重点高亮十人快览离线对照原型
- [34-frontend-architecture.md](plans/34-frontend-architecture.md) / [34-frontend-architecture.html](plans/34-frontend-architecture.html) — U4 从零重构桌面工作台、无框选人伴侣与 U3 同源视觉架构原型及分批落地指南
- [04-upgrade-transaction.md](plans/04-upgrade-transaction.md) — 下一批安装回执/升级载荷/目录事务/健康检查及中断恢复施工约束（未实现）
- [PITFALLS.md](PITFALLS.md) — 已踩过的坑与架构硬红线清单
- [REVIEW_PRINCIPLES.md](REVIEW_PRINCIPLES.md) — 软件工程与项目架构审查的第一性原理方法
- [STRUCTURE_PRINCIPLES.md](STRUCTURE_PRINCIPLES.md) — 项目层级结构、依赖边界与防腐化治理原则
