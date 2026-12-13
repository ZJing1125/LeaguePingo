# U1 附录 · 接口清单与验收基准

2026-12-13 · 与[功能矩阵](25-u1.md)配套。用于重构前后按相同任务比较。覆盖接口名不代表功能完成率。

## 接口迁移边界

[前端入口](../../frontend/src/apiClient.ts)按宿主分流。对照[库存测试](../../internal/rpc/inventory_test.go)及[宿主控制器](../../electron/src/desktopController.ts)，53 个方法中 44 个有 Sidecar RPC，其中 4 个还需宿主协调。其余 5 个由宿主管窗口，4 个更新入口降级。事件订阅、托盘、系统快捷键触发、迁移工具、实时流不属于这个分母，需单独做跨窗口验证。

| 任务 | 数量 | 方法名 |
|---|---:|---|
| 会话与恢复 | 5 | Info Snapshot CurrentPlayer RefreshData WaitForQueryIdle |
| 查询与资料 | 7 | Lookup LookupPlayer EnsureProfile LoadProfile LoadRanks RefreshLookup RefreshPlayer |
| 战绩、单场与复盘 | 8 | HistoryPage HistoryPageForQueue VerifyHistoryQueue RefreshHistory RetryHistory MatchDetail MatchTimeline RefreshReview |
| 名单与队列 | 3 | RefreshRoster PrioritizePlayer SetScoutQueue |
| 攻略 | 4 | ConfigureGuides GuideCandidates GuideStatus SelectGuide |
| 接受与赛后 | 6 | AutoAcceptStatus ConfigureAutoAccept SkipAutoAccept PostGameStatus ConfigurePostGame CancelPostGame |
| 简报 | 4 | ConfigureAnalysisBrief MuteAnalysisBrief PreviewAnalysisBrief PreviewAnalysisBriefWithOptions |
| 诊断与交互反馈 | 3 | ExportDiagnostics AcknowledgeResponse RecordUIResponse |
| 宿主协调并调用 RPC | 4 | ConfigureCompanion ConfigureHold ConfigureShortcut SetOverlayPinned |
| 宿主窗口 | 5 | ToggleOverlay OverlayStatus AuxiliaryReady SetSidebarCollapsed HideOverlay |
| 候选更新降级 | 4 | UpdateStatus CheckForUpdates CancelUpdate InstallUpdate |

迁移时复核每组成功、取消、失败及跨会话迟到。特别检查更新不可用时不能报安装成功，窗口被销毁后不能复用旧授权，预览不触发实际聊天。上表是前端方法，不代替按版本登记上游 LCU、SGP 和 2999 的端点、用途与权限。

## 质量基准

以下是建议的比较方法，尚无新版 UI 或实机成绩。对照组保留旧版可执行行为，视觉独立评审。用合成数据生成相同任务，先给出正确答案再比较版本。两版交换测试顺序，避免第二次凭记忆答题。

| 检查 | 固定刺激与测量 | 判定 |
|---|---|---|
| 一眼识别 | 排位中单、打野分别看同一十人局，包含本人、双核心、历史高分但当前落后者、证据不足者；短看 2 秒后复述，再允许主动展开 | 分项记本人识别、双方变化、未知识别的正确人数/总人数及用时。把历史分当实时结论记为误读，不能只统计喜好 |
| 海克斯短选 | 三个匿名选项含近似名称、长描述；另测没有实时选项的手查路径 | 从可见到找到对应项计时，记录误选、超时、解释准确率；手查与自动识别不混算。禁止出现峡谷分路与资源计时 |
| 一致性与可读 | 亮暗游戏背景、浅深偏好、中文长名、重复英雄、数字跳位、缺图、超长警告；检查本人及末排实际可见矩形和截屏 | 关键内容不裁切、遮挡或仅靠颜色表达。建议正文对比度至少 4.5∶1，大字和关键图形至少 3∶1，按实际合成背景抽查 |
| 动效打断 | 开启后立刻松键、中途反向、连按、失焦、减弱动效、后台恢复；单独测冻结截图和真实过渡 | 零残留遮罩、零重复动作、零焦点丢失；输入释放不等待动画结束。停止后无装饰性连续帧 |
| 生命周期 | 选人换位同时旧数据返回、切号、断流超过当前 4 秒时效、睡眠、恢复、上一局事件迟到 | 零串号、零跨局残留。隐藏停止无效更新，恢复只取当前会话。无安全时机不弹出、不追播 |
| 服务失败 | 隐藏、空样本、队列不匹配、网络故障、缓存过期各一组 | 可区分原因和时间；缺项不填零，不把失败解释为水平低。重新加载不丢用户正在看的对象 |

尺寸复用[现有压力样本](../../frontend/tests/hud-layout.cjs)的 960×600 多计时、960×640 多计时加长警告、800/960/1100×640 及侧栏 280/320。先核对 CSS 内容区，再在 Windows 100%、125%、150%、200% 跨屏验证物理位置。人为同时放入五个计时仅测布局。旧稿等比缩放截图不能充当原生窄窗。

## 性能比较协议

1. **固定环境。** 记录提交、构建类型、游戏补丁、场景、CPU、GPU、内存、驱动、Windows、分辨率、刷新率、画质、帧率上限、显示模式与权限。优先覆盖核显与独显。离线固定回放用于可重复比较，国服实局单列，不从训练场外推团战。
2. **拆开增量。** 同机比较 A 关闭助手、B 候选后台运行且主窗休眠和 HUD 关闭、C 只开常驻信息、D 再按固定节奏呼出快览。B−A 是后台成本，C−B 是常驻成本，D−C 是交互成本。建议每组预热 60 秒、记录 180 秒，轮换顺序至少三轮。缺少某种形态就标未测。
3. **测玩家实际感受。** 对游戏进程帧间隔报 P50/P95/P99 毫秒，1% Low 定义为 1000 除以最慢 1% 帧间隔的均值（毫秒）。按轮报告及范围，不用平均 FPS 抵消尖峰。分开记输入到首帧、到内容可读、到释放穿透的 P50/P95，每场景建议至少 30 次。记录误拦右键、误抢焦点和非主动出现次数，任一次都要定位。
4. **测资源。** 按[宿主进程树](../../docs/HOST_RESOURCES.md)统计整套 Electron 的 CPU 和内存，区分工作集和私有提交量，缺样及 partial 单列。现有 InProgress 每五秒采样不能证明 GPU、输入延迟、启动或待机表现。另采系统级 GPU 与游戏帧时间；分别记录冷暖启动、安装包、落盘、缓存增长、完整和差量下载字节。无可验证差量链路时留空。
5. **判断回归。** 先测 A 组重复波动。差异在噪声内记无法区分，持续超出时按分组定位；新旧同口径比较后再谈预算。没有同机数据前不承诺零掉帧、144 Hz、固定内存或框架优胜。

## 本次实际证据

- Linux，Go 1.26.12，十个包执行 go test -race -count=1，范围为 rpc、appcore、livegame、liveprobe、baseline、readycheck、postgame、teambrief、settingsmigration、candidateupdate。全部通过。
- Electron 宿主测试 66 项，65 通过，1 项 Windows 原生轮转跳过。前端单测 16 文件 80 项通过。默认与候选前端构建、test:electron 和 test:smoke 通过。编译后模拟桥覆盖主窗、HUD、侧栏、休眠及 CSP，不代表真实 Windows 宿主验收。
- [路线图](23-roadmap.md)的 G1 首次右键与实战、G2 多屏焦点、G3 同机帧时间、G4 国服两模式数据仍待补测。本轮没有人体可读性结果、实机性能结果、授权结论或安装回退验收。
- 本机没有 bin 目录及 Windows 交付清单，默认程序交付审计拒绝空目录，允许空目录的检查通过。此次仅交付研究文档。
