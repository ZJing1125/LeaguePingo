# 已踩过的坑与架构硬红线

本清单面向所有本地/云端开发者与 Agent，汇总已核验的技术坑点与不可逾越的红线，接手改造前必读。新发现的实机或框架坑点请直接追加到对应章节。

---

## 1. 窗口穿透、焦点与渲染

1. **Wails v3.1.0 透明穿透白屏（已核验源码，放弃硬扛）**
   - **坑点**：Windows WebView2 上逐像素透明与点击穿透冲突，调整边界或触发 DPI 缩放后变为纯白矩形（`wailsapp/wails#6088`）。
   - **证据**：Wails v3.1.0 `v3/pkg/application/webview_window_windows.go` L895（边界调整）与 L2113（DPI 缩放）仍存在 `SetLayeredWindowAttributes(..., 255, LWA_ALPHA)`；`ghost-chat#1223` 仅验证窗口移出屏幕恢复，不足以背书团战 HUD。
   - **约束**：不再在 Wails v3 上投入透明 HUD 穿透适配，统一迁移至 Electron 壳。

2. **Electron 全屏透明窗 + `forward: true` 拖慢整机**
   - **坑点**：铺满整屏透明窗并常开 `setIgnoreMouseEvents(true, { forward: true })` 会在 Windows 下挂载全局 `WH_MOUSE_LL` 钩子，拖慢整机鼠标响应与团战帧表现。
   - **约束**：HUD 窗口用 `setBounds` 紧贴内容真实尺寸；常驻态只调用 `setIgnoreMouseEvents(true)`（**禁止传 `{ forward: true }`**）且 `focusable: false`。

3. **退出 HUD 交互态不归还焦点，导致吞掉第一下右键走位**
   - **坑点**：仅 `blur()` 或恢复穿透时，Windows 常把玩家的下一次右键用来重新激活游戏窗口，导致团战吃指令。
   - **约束**：退出交互态严格按顺序执行：`setIgnoreMouseEvents(true)` → `setFocusable(false)` → `blur()` → 调用 Go `POST /api/v1/window/focus-game`，由 Go 对 `League of Legends.exe` 句柄调用 `SetForegroundWindow`。

4. **按住快览误切焦点 / Chromium 失焦节流**
   - **坑点**：按住快览（`~` / `F8`）如果抢占焦点会打断游戏操作；浮窗失焦后 Chromium 默认节流定时器会导致 1s 野怪倒计时卡顿。
   - **约束**：按住快览全程保持 `focusable: false`（纯只读）；独立热键（如 `Ctrl+Shift+P`）才进入可交互态；HUD `webPreferences` 必须设 `backgroundThrottling: false`。

5. **Win11 24H2 透明浮窗与 DWM 合成争抢**
   - **坑点**：局内浮窗使用 `backdrop-filter: blur()` 等实时模糊会与游戏争抢核显合成资源或破坏 Independent Flip，拉高 P99 帧时间。
   - **约束**：局内 HUD 禁止使用 `backdrop-filter: blur()`；切屏（`Alt+Tab`）或改分辨率/DPI 时监听 `display-metrics-changed` 与前台变化，重设 `setAlwaysOnTop(true, 'screen-saver')` 并按相对比例重算锚点。

---

## 2. Windows 权限、模式与进程生命周期

6. **WeGame 提权导致的 UIPI 拦截**
   - **坑点**：国服经 WeGame 启动时游戏常为管理员权限，普通权限助手的全局热键、窗口置顶或前台焦点切换会被 Windows UIPI 静默拦截。
   - **约束**：Go Sidecar 检测 `isElevated` 与 `gameElevated`；仅在冲突时提示用户，经用户**主动点击**通过 `POST /api/v1/system/relaunch-admin` 触发 UAC 重启，**绝不静默提权**；提权重启前 Electron 先释放 `app.requestSingleInstanceLock()`。

7. **独占全屏绕过 DWM**
   - **坑点**：独占全屏模式下游戏绕过 DWM 合成，所有非注入桌面浮窗均无法叠画。
   - **约束**：首版明确只支持无边框/窗口模式，不碰 DirectX Hook 或进程注入；健康检查返回 `gameDisplayMode` 做引导提示。

8. **仅靠 Windows Job Object 强杀导致钩子未卸载、数据未刷盘**
   - **坑点**：`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` 是内核强杀，Go 侧 `defer` 不会执行，可能残留异常状态或丢缓存。
   - **约束**：采用三层清理联动：① 正常退出走 `POST /api/v1/lifecycle/shutdown`；② 父进程异常退出由 Go `OpenProcess(SYNCHRONIZE)` + `WaitForSingleObject` 与 `stdin` EOF 毫秒级触发优雅清理；③ Electron 侧可选免编译 FFI（`koffi`）挂匿名 Job Object 作死锁兜底。

9. **黑框闪现与杀软误报**
   - **坑点**：子进程未隐藏控制台会闪黑框；向 `%TEMP%` 释放临时 EXE 极易被国产安全软件拦截。
   - **约束**：Go 编译带 `-ldflags "-s -w -H=windowsgui"`，Electron `spawn` 设 `windowsHide: true`；`leaguepingo-core.exe` 通过 `extraResources` 放安装目录直接执行（不进 `app.asar`，不向 `%TEMP%` 解压）。

10. **Token 放命令行参数导致本机泄露**
    - **坑点**：命令行参数可被本机任意进程通过进程列表读取。
    - **约束**：32 字节随机 `LP_AUTH_TOKEN` 与 `LP_PARENT_PID` 仅通过环境变量注入；Go 仅监听 `127.0.0.1:0`（禁用 `0.0.0.0`），校验 `Authorization` / `X-LP-Token`、严格 `Host == 127.0.0.1:<port>` 与本地 `Origin`，防 DNS 重绑定。

---

## 3. `2999` 局内数据与 Riot 合规红线

11. **`creepScore` 按 10 取整且无地图坐标（Riot #416）**
    - **坑点**：Live Client Data API 的 `creepScore` 故意按 10 取整且不提供地图坐标，无法准确断言单组野怪击杀或实时追踪敌方打野位置。
    - **约束**：局内仅提供基于选人阵容与模板库的常见开野参考及防抓窗口，**绝不拿 `creepScore` 推断单组野怪刷新**；完整刷野复盘放赛后。

12. **娱乐模式强化符文 / 竞技场装备胜率禁令**
    - **坑点**：Riot 开发者规则禁止展示海克斯大乱斗等娱乐模式的强化符文或竞技场装备胜率。
    - **约束**：娱乐模式自动隐藏峡谷野怪计时，只提供协同方向、玩法流派与趣味标签，**严禁展示强化符文或竞技场装备胜率**。

13. **赛季野怪 `EventName` 与刷新时间会随版本变动**
    - **坑点**：写死野怪刷新秒数或事件名会导致新赛季计时失效。
    - **约束**：`internal/livegame/timers.go` 必须由 `rules.go` 可更新规则表与 `KillEventNames` 别名映射驱动，并按实机自定义对局抓包核对。

---

## 4. 认知纠偏与仓库协作红线

14. **不要凭“包体小”推导“运行内存低”**
    - **证据**：Elanis 基准（2026-11-02，Win x64 空白无边框）显示 Wails v2.17.1 产物体积 ~11 MB / 内存 ~319 MB，Electron ^45.1.0 产物体积 ~373 MB / 内存 ~275 MB（反而低 44 MB）。但基准不等同于团战 P99 帧时间，最终以实机实测为准。

15. **严禁把 `collab/` 混入任何交付物**
    - **约束**：`collab/` 只用于本地与云端共享进度；任何打包脚本（现有 Wails/NSIS/COS/Website 及未来 `electron-builder`）均不得包含 `collab/**`。

16. **共享服务抽离时保留公开入口的错误边界**
    - **证据**：`c8966fe` 的 Windows CI 46803573121 中，TestEveryServiceErrorReturnHasPublicBoundary 拒绝只有委托调用的 AppService 方法。
    - **处理**：Wails 入口继续以 defer Present 开始；HTTP 入口在输出错误前 Present。共享核心不再重复记录同一错误，旧 AST 门禁原样保留。

17. **Sidecar 进程测试必须按宿主隔离配置**
    - **处理**：Windows 配置使用 APPDATA，Linux 使用 XDG_CONFIG_HOME；测试同时设置两者和绝对 LP_DATA_DIR。Electron 原型默认使用自身用户目录中的 core 子目录，避免恢复旧助手的自动化开关。正式配置迁移需在 P4 单独实现。

18. **旧宿主的两条懒加载路径会形成循环 chunk**
    - **证据**：Vue 接入 apiClient 后，Wails 运行时和生成调用各自动态导入，在浏览器偶发 objectNames.Call 未初始化，首屏没有发出服务请求。
    - **处理**：两者集中到 legacyDesktop 单入口；Electron 通过 preload，不执行该入口。保留原浏览器首屏与窗口断言。

19. **条件动态导入可能丢掉辅助页 CSS 预载**
    - **证据**：本批 Vite/Rolldown 把两分支合并成一个 preload，只携带 App CSS；辅助页 DOM 已渲染却没有快览拖拽和布局样式。
    - **处理**：为主/辅助页保留独立 loader，不用一个条件 import 表达式。双入口测试检查真实 computedStyle，不能只判断 DOM 存在。

20. **不能直接复用单 EXE 更新器替换 Electron**
    - **处理**：候选更新入口显式 unavailable/Unsupported。P4 安装器/差异更新与配置迁移完成前，不调用旧 Wails 替换器、不改默认交付。

21. **发布时间不等于开发提交顺序，旧 CI 重跑可以回退下载入口**
    - **证据**：62e4edf 先发布，旧 db9d58e 后重跑成功，2026-12-03 读取线上 downloads.json 已选 db9d58e；远程 dev 未回退。旧重跑还因共用并发组取消新官网步骤。
    - **处理**：官网完整 fetch 后按 first-parent 选最近已发布预览，历史重跑分组；新发布脚本核对 dev，旧脚本仍可能发布历史包，因此不删除旧 Release，而在官网与新版更新器分别判提交方向。清单 sourceCommits 有界，保证普通国内更新不额外依赖 GitHub；未知/分叉不当更新。
    - **边界**：需要功能回退时在 dev 提交明确回退并发新包；不借旧任务重跑或篡改已有附件来回退。

22. **Data Dragon 分组总表不等于逐装备效果映射**
    - **证据**：2026-12-04读取官方16.23.1 en_US/item.json：863个条目、378个顶层groups，但条目中group/groups字段均为0个。顶层LastWhisper/Lifeline等名称不能证明哪些装备属于它。
    - **约束**：同效果去重需补可核验的同版本逐装备映射，不能按名字、宽泛tags或旧plaintext猜。该代码项仍待实现，不是人工决策阻塞。来源：https://ddragon.leagueoflegends.com/cdn/16.23.1/data/en_US/item.json 。

23. **连接编号与游戏进程归属不是同一件事**
    - **处理**：BUG-0174先绑定客户端Ux并隔离连接帧；游戏窗口、按住键、焦点仍需独立归属验证，不能凭window.frame.connectionId宣称多开HUD完成。原生创建身份不进入前端或诊断。


24. **游戏归属必须复核，不能沿用同名进程或旧焦点请求**
    - **处理**：BUG-0175让Sidecar按住工作任务与私有授权/焦点使用同一GameBinding；前端只收上下文/版本。取消、切屏、换局或重开HUD使旧操作失效，回调不做OS/应用锁查询。
    - **授权收尾**：原生授权返回后，还要核对当前帧的连接/对局/目标版本和可用状态；仅核对同局快照会放过同局目标替换。4939747先以回归复现后修复，完整CI 47215783656通过。
    - **覆盖限制**：所连LCU根的真实WeGame进程树尚未核验，Ux参数兜底的兄弟游戏不能凭名称补猜。无法证明时保持HUD不可用，后续补证据，不能填写G1–G3通过。


25. **帧没有变化，不代表没有新观测；有缓存，也不代表仍新鲜**
    - **处理**：BUG-0176将采集完成时间与事件去重分开保存；诊断读取必须核对三秒时效、连接/局/绑定版本，缺目标清权限并重算差异。面板只读缓存，隐藏/休眠/离页停轮询，迟到返回拒收。
    - **边界**：监听已启动/快捷键已注册/权限差异均不是输入送达或失败证据。主动UAC和显示模式仍待实现，不能把缓存面板当G3实测。72f007e的CI 47299621926已完成软件/原生离线/分发，真实矩阵仍未测试。

26. **源码烟测不等于ASAR/外置Sidecar可运行**
    - **处理**：BUG-0177新增同提交受管目录候选和实际包内EXE离线启动；ASAR只含生产代码，Sidecar从resources执行，LP_CORE_PATH不得作为打包回退。统一构建身份、版本与逐文件哈希。
    - **打包陷阱**：builder会清理依赖README和package.json工具字段；暂存阶段先显式归一化再哈希，不能为通过而把代码哈希检查降为只看文件名。构建依赖的修复版tar/minimatch独立锁定，旧minimatch调用方不可全局替换。
    - **边界**：目录包不等于安装器、增量更新、发布信任或G1–G4；不上传至现有Wails下载链，不登记游戏通过。
    - **Windows回归**：asar 3.4.1的listPackage使用宿主分隔符，getFile内部也按path.sep拆目录。POSIX清单不能直接传给Windows的statFile/extractFile；API调用前path.normalize，清单独立保留正斜杠。首轮CI 47411175944已复现，原断言保持。
    - **新克隆脏文件**：公共游戏图片曾仅在云机.git/info/exclude忽略，新CI克隆会产生449个未跟踪图片；须在受管.gitignore限定忽略生成PNG/JPG，保留JSON元数据/源码可见，并通过隔离git仓库回归。不得放宽候选clean检查或隐藏未知源码来规避。
    - **custom electronDist与退出码**：builder 26.18保留custom运行时的default_app.asar，须只删除新候选中与锁定源哈希相同的副本；其它资源继续拒绝。其依赖exit hook也可能覆盖process.exitCode，官方CLI采用exit监听守卫（上游#2940）；候选使用同一策略，并显式publish:never，不能只凭步骤绿灯断言生成成功。

27. **异步初始化回调与测试直接注入会形成伪多写者**
    - **证据**：CI 47419385494资源阶段断言失败；Linux竞态重复300轮原用例复现8次。Open通过ConfigureAnalysisBrief排队初始断线快照，晚到回调会覆盖测试直接设置的InProgress。
    - **处理**：阶段策略用无Engine的独立Runtime夹具；真实Open的导出/关闭单独集成验证，原断言全部保留。拆分后300轮与完整定向竞态通过；不加sleep、不放宽超时或重试，不据此修改生产频率或声称游戏采样完成。

BUG-0177最终验证：6435e6491d14379faf1c8ef9abb4b73967984930 / CI 47494220094全部六任务成功，包含Windows完整竞态、目录审计及实际包内启动、默认Wails安装与分发。新克隆忽略、ASAR宿主路径、已核验bootstrap清理、非零退出守卫和资源夹具拆分均保留严格门禁；G1–G4、候选安装/更新与默认切换仍未完成。

### 2026-12-05 候选NSIS删除范围与工具（BUG-0178）

- electron-builder默认静默流程可能自动结束正在运行的程序，默认卸载递归移除安装树；不能直接用于本项目候选。通过官方customCheckAppRunning/customRemoveFiles钩子改为拒绝运行中、只删清单文件和空目录；拒绝--delete-app-data，保护额外文件与旧Wails目录。目录被换成junction时先拒绝，不沿链接删除。
- 外部副本加最终未引用_?=参数才能等到实际卸载进程；必须先检查原文件确实消失，再清理测试目录，失败保留证据。安装后还要启动真正的安装EXE，不能用源码启动冒称安装通过。
- 官方electron-builder统一NSIS工具包含8192字符构建和插件，不与默认Wails的Chocolatey NSIS混用。候选工具只在显式CI前置步骤准备、先核验归档哈希，再检查逐文件清单；产品构建命令不隐式安装工具。
- 本轮npm审计出现新glob公告GHSA-c6wh-w8c3-cv3g：10项moderate、0 high/critical，关联旧asar及未启用的Squirrel/temp/rimraf链。不可将旧glob7强行覆盖到glob14（callback/Promise API不兼容）。本候选先用独立白名单暂存且不传glob ignore；保留公告记录，后续依赖升级需实际打包复核，不宣称零漏洞。

- 第二轮NSIS实测：上游makensis.cmd接受electron-builder复杂-X参数时出现unterminated string；固定工具包中原生windows/Bin/makensis.exe配合NSISDIR可避开cmd二次转义。builder还会隐式下载7zip；必须同样显式准备官方固定哈希工具，并设置ELECTRON_BUILDER_7ZIP_PATH。两者需实际Windows构建确认，不能只凭最小语法样例认定通过。

- NSIS FindFirst/FindNext不能仅用文件名为空判定结束，必须检查错误位并关闭有效句柄。空目录只有点目录项时，忽略FindNext终止可循环到测试超时。保持原60秒限制及真实空目录安装断言，增加固定阶段日志，不能靠加长等待掩盖循环。

- 最终12e7200原生证据：独立策略在非空/空/不存在目录全过，完整ZIP路径仍超时，原因未确认。回到锁定builder默认7z/installTimeDecodable后，安装、安装后启动及8个保护/卸载场景在原限制内通过；不保留未通过的ZIP候选，不宣称修复其底层插件。曾有一次标题栏挂载测试超时，Linux连续3轮和本轮Windows均通过，保留诊断，不编造确定根因。

### 2026-12-05 安装缓存原生夹具参数（BUG-0179）

- 固定NSIS v312的FileFunc.GetOptions按选项前缀字符终止未引用的参数值。--probe-mode=bad-owner会得到bad，可能导致负例没有真正执行。微测改用纯字母模式，并在预留缓存前显式拒绝未知模式；不以返回0或测试标签冒称篡改场景已执行。
- 首轮CI 47570529323在该负例阻止产品构建；真实缓存删除策略和所有33/保留断言继续保留，待修正后原生结果。源码依据：https://github.com/NSIS-Dev/nsis/blob/v312/Include/FileFunc.nsh 。

- 最终f310cd8 / CI 47571330579全部6任务成功：10个原生策略/缓存与10个实际安装场景通过，成功后副本消失、旧/额外文件哈希保留。缓存回执标记是构建策略，不能当作用户电脑清理凭证；失败/未知缓存和完整候选轮转仍需独立处理，不扩大自动删除范围。


### 2026-12-06 Electron主EXE品牌编辑（BUG-0180）

- 不根据旧版教程直接新增rcedit工具。锁定electron-builder 26.18.0的winPackager调用内置JS resedit；`signAndEditExecutable:false`同时跳过资源和签名，改用`signExecutable:false`保留资源而跳过证书发现。构建用resedit仅是已有锁定依赖的直接声明，不进入ASAR。
- Wails ICO目录帧按大尺寸在前，brand.json尺寸按升序；实际帧要与源ICO按原顺序逐字节比较，尺寸集合再排序核对，不能误判或丢帧。合成PE须带与真实上游相同的1033语言版本资源；空VersionInfo会生成额外中性语言，不应因此放宽真实产物审计。
- 用实际PE解析和重写文件哈希后的篡改负例检查输出，再以Windows FileVersionInfo独立读取；签名仍缺，Linux不能替代原生图标缓存、任务栏、多屏DPI及游戏验收。真实Windows结果见本批交接，不套用前轮成功。

### 2026-12-08 国服 16.23 `2999` 实机观测边界（G4 训练营采样）

- **敌方装备严格受战争迷雾限制，不可宣称实时可见**：2026-12-08 国服 `16.23` 训练营实机对照证实，敌方在迷雾期间（`12:10–12:41`）新购装备不会出现在 `2999` 接口，直到重新进入视野后约 1–2 秒（含 1 秒轮询粒度）才同步；动态出装与敌方威胁向量必须按“最后一次视野可见装备”口径设计。
- **补刀按 10 取整且有明显滞后**：同局实机 `self/enemy.creepScore` 严格向下按 10 取整（`78→70`、`82→80`、`174→170`），且滞后记分板约 4–20 秒；再次证实不可用于单组野怪或实时打野位推断。
- **虚空巢虫事件名为 `HordeKill`，且接口不回报野怪战斗状态**：国服 `16.23` 实机每只巢虫击杀均触发 `HordeKill`（非 `VoidGrubKill`）；峡谷先锋未击杀时非战斗 `19:45` 消失、战斗状态 `19:55` 强制消失，两种情况大龙均在 `20:00` 刷新，但 `2999` 不回报野怪是否处于战斗状态，计时器不得伪造战斗状态判定。

### 2026-12-08 国服 WeGame 实机热键、侧栏与进程树坑点

- **游戏前台会吞掉 `RegisterHotKey`（Electron `globalShortcut`）**：实测桌面/大厅按 `Ctrl+Shift+K` 正常，进入 `League of Legends.exe` 前台后 `globalShortcut` 完全无响应，而 Go 侧 `WH_KEYBOARD_LL` 低级键盘钩子畅通；局内交互态热键必须由 Go `WH_KEYBOARD_LL` 原子捕获并经 WS `window.toggle` 与 `globalShortcut` 250ms 去重协同。
- **客户端侧栏禁止每帧全系统扫描进程/窗口**：每帧无缓存调用 `CreateToolhelp32Snapshot + EnumWindows` 会导致拖动严重滞后漂移；必须缓存已核验的 `(hwnd, pid, created)` 并在句柄有效时仅执行 `DwmGetWindowAttribute` + `GetForegroundWindow`，同时 Sidecar 须启用 `PerMonitorV2` DPI 感知。
- **国服 WeGame 下 `LeagueClientUx.exe` 与 `League of Legends.exe` 是 `LeagueClient.exe` 下的同级兄弟进程，且全链均为管理员权限（`elevated`）**：Ux 兜底连接时须经创建时序校验向上认领父进程 `LeagueClient.exe` 才能匹配游戏进程；普通权限助手会受 Windows UIPI 拦截，需管理员权限（后续补主动 UAC 入口）。
- **`Ctrl+Shift+P` 与 LOL 训练营“重置游戏”快捷键冲突**：实机测试交互态时应改用如 `Ctrl+Shift+K` / `Ctrl+Shift+O`；且 `settings.overlay` 默认 `{x:0,y:0}` 不得当作用户已保存位置，否则浮窗会固定卡在左上角。

- 最终82609ea / CI 47629229135全部6任务成功，真实目录/安装后原生读取各通过一次，原Electron运行时哈希和全部安装/缓存/卸载保护保持。未新增外部编辑器下载，候选继续不签名、不发布；图标真实显示/DPI与G1–G4仍未验收。官网默认Wails六附件与公开按钮另已核对，证据见ELECTRON_PROGRESS。


### 2026-12-11 进度口径复核

- 看板原顶部仍停留82609ea并写G1–G4全未测，与12月8日新增实机记录冲突。统一以daa9309/CI48096019788及G1–G4分项为当前基线；旧提交/测试记录保持历史，不覆盖为新证据。
- G1记录仅覆盖管理员权限、1920×1080/100%、国服训练营；Alt+Tab、权限热键与2999训练营采样不等于全部显示模式、真实团战性能和全部队列通过。HUD视觉、迁移与更新仍有代码缺口。
- 本地BUG-0181缓存恢复仍在验证，不能因为草稿有11个原生场景就写成已执行/已通过。失败证据保留，真实NSIS互斥与Windows完整CI必须对应实际提交。


### 2026-12-11 工作区删除句柄共享

Windows目录持DELETE访问时，Go os.ReadDir默认打开别名未共享删除，会与自身保护句柄冲突。枚举需另开只读、共享删除的目录别名并核验无重解析点；原目录句柄仍不共享删除，阻止改名。文件则保持独占（share=0），不能共享删除后允许已核验文件被移动出命名空间。Linux目标编译不证明这些Win32行为，实际删除、改名/写入与运行EXE保护必须在本批Windows CI执行。

BUG-0181/0182已由c1642f7 / CI48854564713验证：11个NSIS恢复、原10个策略/缓存和10个安装场景通过，Go最低1.26.12；上文“仍在验证”是首轮当时状态，现已结项。候选轮转、配置迁移和更新仍独立记进度。


ASAR3.4.1夹具的await createPackage并非磁盘写入完成屏障：内部writeFilesystem在out.end()后返回。连续创建/复制候选在Node22 CI可偶发读取未完成归档；独立写入子进程正常退出后再做哈希/复制，保留真实内容断言，不以sleep或重试掩盖。证据：171a8dc / CI48861515983。


### 2026-12-11 配置租约启动前置检查

9980859 / CI48865576923的Windows Sidecar握手前退出，stderr按原隐私边界不转发。新增profilelease测试须先于真实子进程启动，以免只剩泛化握手错误。目录链先开已有节点并持句柄，只对缺失节点创建，避免卷根/8.3别名的冗余CreateDirectory；只输出纯数字Win32错误，不输出PathError路径。首轮三候选原生命令轮转通过，完整配置租约/迁移与新版NSIS仍待修复后的CI，不能提前结项。


2026-12-12最终证据：b6580c7 / CI48867707759六任务全部成功。目录先开后建后的profilelease/settingsmigration前置、普通及竞态，以及真实Sidecar握手、三种原生启动、新版NSIS块图/内部清单/实际安装卸载均通过；原9980859的失败不当作新提交的未解决状态。pin目标后续被改动时必须保护它并保留最近有效回退，不能用失效pin挤掉可用对照；新增回归亦通过。剩余首启UI、真实差分下载/覆盖回滚/签名/公开通道与游戏缺口保持独立，不因本批通过整体关闭P4。


### 2026-12-12 下载验证与升级前提分开

8bbee17 / CI48947678913六任务通过，含实际NSIS的回环TLS整包/差分/Range回退，之后原件实际安装/卸载保持。派生旧基线的字节复用量不能当真实跨版本或CDN节省率；Go按图重建后用整文件双SHA验收，构建端BLAKE逐块校验与运行时判据不混称。当前安装INI仅AppId/Commit，不是完整文件回执；已下载setup也不等于已准备可交换安装目录。下一批先补精确安装身份与独立载荷准备/日志事务，不能把原NSIS的覆盖拒绝改掉就宣称可靠更新可用，见plans/04-upgrade-transaction.md。

## de92c96 审查复现记录

- **自动缩栏与手动折叠状态分离**。默认未手动折叠时，1280、1081 宽可以打开自动化，1080、880 宽点击后 aria-expanded 为真但面板不可见。宽度断言不能覆盖入口可用性。逐断点验证可见、可点与焦点归还。见[清单 R0.02](plans/35-review-actions.md#r0-工程纠偏与功能回退)。
- **上局结算可以晚于回大厅**。后端接受大厅阶段冻结的复盘。仅在结算阶段挂载入口会丢失上局访问和手动补同步能力。用跨阶段、切号和下一局迟到回包复现，保留按局隔离。
- **提前投降与重开口径**。普通模式的 600 秒提前投降失败样例在新舞台被判为重开，历史和 Go 均按非重开处理。统计入口应复用同一时长与模式判断，补测分界秒及未知时长。
- **本地全过不代表 Windows 通过**。[Windows 日志](https://github.com/ZJing1125/LeaguePingo/actions/runs/50129794224/job/154577020152)记录攻略测试第 118 行仍在 loading。Linux 竞态三次通过不能证明是偶发超时，先复核刷新调度和回退状态，不直接放宽断言。

## 2026-12-18 清单 35 首轮回归

- **回退读不应等待无变化的落盘**。持有攻略缓存写锁并让普通刷新失败，可复现已有数据仍停在 loading。失败后复用原指针时跳过重复写入，仍保留成功更新的写入路径。历史 Windows 单次失败原因尚不能唯一确定。
- **总量一致也可能发生修订**。只移动上次交战中一次击杀的时间，KDA 和首尾事件编号都可以不变。保留匿名交战证据并在下次结算时逐项核对。30 秒间隔只用于保守合并，不能识别同时异地交战。
- **开局按键测试走生产入口**。PublishNativeHold 支持首个 120 秒区间内的预热数据，QuickWhileHeld 要求完整统计窗口。按键回放从前者验证第 119 秒有开局预期、第 120 秒撤回。跨阶段不能混用预期和推进候选，按住期间禁止追加。
- **同一时段不代表共同参与**。两人多次击杀加上第三人的单杀可误过人数阈值。6fa3e31 按共同参与分组后再核对人数，仍无法证明地理位置。
- **跨局点赞测试**。30 毫秒的压缩核验窗口可能受 Windows 调度影响。多局状态机用 Go 虚拟时钟复核，不更改生产超时。
- **快览和主窗观测过期**。暂停时装备更新可刷新外层帧时间，不能借此续期个人判断。睡眠恢复、重连和同秒修订均核对原始观测期限。

### 排位两次结算之间的更正（7079fe2）

- 事件总数不变时仍可能由重复编号替换缺失记录。逐条核对匿名参与组合、时间和编号唯一性。纯建筑纠错不应抹掉个人直接击杀记录。回归见 active_proofs_test.go。
- 采样时长充足不保证字段有效。没有可用判断时省略 focus，避免严格宿主拒绝整帧。首见时差包含轮询等待，不能当作网络延迟。


### 连续入选与当前候选的证据时间不同（f948a4d）

- 在第 361 秒更正第一段的击杀时间，原先仅复核第二、三段，导致连续标记未撤。现在单独核对第一段，仅用于连续标记。当前候选仍需第二、三段独立成立。
- 同一交战改时可能跳过相邻两段复核。连续观测段内保留已消费的匿名交战编号，撤回不能释放该编号。参见 live_rotation_test.go。

### 建筑参与和最后一击须分别核对（7eeff78 / e316771 / 16c76d1）

- 末击明确但缺助攻时，地图事件可有归属，完整参与仍未知。小兵或同名冲突不得按阵营和位置补领。编号 0 有效，缺编号不能默认为 0。窗口中同类事件同秒同刻有歧义时不指定最后一个。合成复现见 map_events_test.go 和 liveprobe/review_test.go。
- 仅跑 livegame 会漏掉 liveprobe 使用的 AuditEvent 字面量。调整投影字段后连同 cmd/liveprobe 一起编译。旧报告缺 lastHits，跨版本复核按实际有记录的区间分别累计。

### Windows 安装 Electron 时 fetch failed（7313a21）

- 4a80a76 的安装器只输出下载堆栈，无法据此诊断具体网络故障。仅匹配 FetchDownloader 下载异常，最多两次补试。保留原校验、超时、原生验证和发布顺序。不能直接重跑历史发布。

### 十席识别成功时事件姓名仍可能全部失配（08cab17）

- 同一帧内事件姓名可能仅匹配 riotIdGameName。将三个显式字段映射到同一匿名席位集合，跨席同名不猜测。不能把短名用于本人绑定、跨帧追踪或反推隐藏身份。空助攻列表与字段缺失分开处理。
- 旧版报告无姓名，后续复核仍按采样时的规则统计。单帧唯一名称数量不能代替十席逐人计数一致率。不同匹配规则分开汇总。
- Windows CI 曾错过 15 毫秒模拟倒计时。972887e 通过 synctest 隔离测试调度，不改变游戏流程。

### 用同一次采集复核多个问题（c192809）

- 只保存最后判定会丢掉重算依据。整局保留帧内相等关系和事件修订，绝不落盘可识别字段、身份哈希或原始响应。重复排查先回放同一份文件。
- 旧 440 有一帧同时新增两次击杀。总计数一致不能证明每名参与者都已识别，也不能把同帧或相近事件视为多次独立团战。
- 一轮最多占用玩家一次正常排位。不得逐问题要求重开局、补队列、刷指定事件或重复上传。缺失场景留为未知，工程侧用模拟数据补测。
