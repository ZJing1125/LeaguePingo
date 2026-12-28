# 测试与证据入口

先阅读 [ENVIRONMENTS.md](ENVIRONMENTS.md) 与根目录 [AGENTS.md](../AGENTS.md)，配置当前主机的工具和锁定依赖。下列入口不会自动安装工具或下载浏览器；默认测试不连接游戏。各层通过范围应分别报告。

## 排位采集器

`go test -race ./internal/liveprobe ./cmd/liveprobe ./internal/livegame` 覆盖整局等待与自动结束、短时断连、匿名重名冲突、字段白名单、事件修订、截断与重放。测试使用内存传输和虚拟时钟。现场只用[单局模式](LIVEGAME_PROBE.md)，工程复查复用同一归档。

## 排位跨端回归

`bash scripts/verify.sh portable` 和 Windows 验证会在编译 Electron 宿主后自动运行。单独复查可在仓库根目录依次执行：

```bash
npm --prefix electron run build:host
go test -count=1 -tags electroncheck -run '^TestElectronRankedBridge$' ./internal/livegame
```

[合成回放](../internal/livegame/electron_bridge_test.go)逐秒驱动 420 和 440 的 Go 局内引擎，通过标准输入向[编译后宿主校验](../scripts/check-live-bridge.cjs)传递每队列 331 对桌面和快览帧。逐帧核对版本、期限、核心、反馈与局势，另断言冲突、改善、恶化和单侧撤回确实发生。第 299 秒与 300 秒核对建筑证据撤回后大型资源接替解释，仍是两场独立贡献。第 400 秒更正第一场击杀后仍须撤回对应核心。无需对局文件，不写入现场数据。每帧模拟重新呼出，按住期间的撤回与原生按键另验。

## 自动验证

| 入口 | 范围 |
| --- | --- |
| `bash scripts/verify.sh portable` | 策略/工具脚本、组件样式/文案、Go AST函数长度、前端类型/纯逻辑单测与生产构建、internal、cmd/sidecar、cmd/liveprobe、cmd/candidateclean、cmd/migrate-settings 与 cmd/rankedmeta 的 Go test/vet、diff |
| `bash scripts/verify.sh windows` | Windows amd64 完整验证，含绑定生成/一致性、原生 Go test/vet及全包竞态、前端浏览器回归 |
| `go run ./cmd/functioncheck` | 检查Git受管及未忽略的新生产Go声明/闭包不超过100物理行；包含平台专用文件，排除测试 |
| `node scripts/check-copy.mjs` | 检查含根应用的全部产品组件无中文硬编码（脚本、模板、属性及转义）；沿用uiText，无新依赖 |
| `node scripts/check-styles.mjs` | 所有产品Vue样式使用scoped/module，已迁移组件的私有选择器不能回流全局；portable/Windows共用门禁 |
| `bash scripts/build.sh` | 唯一 Windows 交付入口，内含完整验证、编译、登记、留存清理及只读审计 |
| `npm --prefix frontend run test:unit` | Vue 实际模块的 Node 环境纯逻辑测试，无浏览器/游戏 |
| `npm --prefix frontend run test:smoke` | 合成桥接的浏览器交互、错误/缓存/身份隔离和布局；先构建 frontend 并设置 `BROWSER_EXECUTABLE` |
| `node --test scripts/publish-release.test.mjs` | 发布包身份/哈希校验、草稿上传失败、远端冲突拒绝及重跑不覆盖；不连接GitHub |
| `node scripts/check-handoff.mjs` | 开发工作树只读核对 35 清单、协作首页、优先级和验收勾选。仅显式加 `--sync` 更新首页表格。源码归档不包含 collab，通用验证自动跳过该表 |
| `node --test scripts/check-handoff.test.mjs` | 临时夹具覆盖同步、历史保留、重复任务、非法等级和提前验收。dev 推送涉及 collab 时另有只读检查，不发布产物 |
| `node scripts/workflow.mjs check` | 构建/CI/依赖配置等工程策略 |
| `npm --prefix electron test` | TypeScript、窗口策略/休眠合并/请求取消/白名单，以及真实 Go HTTP/WS/退出集成；不创建原生窗口 |
| `npm --prefix frontend run build:electron` | 独立构建 dist-electron/index.html 与 hud.html、注入 CSP，不覆盖 Wails 的 dist |
| `npm --prefix frontend run test:electron` | 已构建双入口在浏览器中使用合成 preload，验证主窗/快览/侧栏、样式、休眠与无 Wails 请求；需 BROWSER_EXECUTABLE |
| `npm --prefix electron run test:native` | 实际 Electron sandbox + 两个 Vue 页面 + 隔离离线 Go；需先 build 及安装锁定 Electron 运行时；Windows CI 强制执行 |
| `npm --prefix electron run package:candidate` | 同提交完整受管 Windows 构建后的 Electron 目录候选与 ASAR/文件哈希审计，不生成安装器、不发布 |
| `node electron/scripts/smoke.cjs --packaged artifacts/electron-candidate/<完整提交>` | 实际包内 EXE/外部 Sidecar 离线启动，核对PE品牌/Windows原生版本字段、构建身份及双入口，不代替游戏验收 |
| `node electron/scripts/nsis-probe.cjs` | 已准备固定工具的Windows原生策略/缓存10场景，合成载荷，不启动产品或游戏；拒绝已有测试缓存命名空间 |
| `npm --prefix electron run package:installer` | 同提交目录候选转独立当前用户NSIS，要求已显式准备固定哈希工具，不下载/发布/覆盖升级 |
| `npm --prefix electron run test:installer` | Windows实际安装后启动，运行中/旧目录/重复/重解析点与缓存拒绝、成功后核验清除副本及精确卸载；旧缓存/配置/额外文件保留，先拒绝已有测试命名空间，不代替交互及游戏验收 |
| `npm --prefix electron run cache:manage -- inspect <完整提交>` / `clean <完整提交> --apply` | Windows当前用户单提交缓存检查/显式回收，原生互斥/哈希/归属保护；不回滚安装、不清未知数据 |
| `npm --prefix electron run candidates:manage -- inspect` / `clean --apply` / `pin <完整提交> --apply` | 开发候选封存/保留管理；Windows句柄保护在用EXE，仅删完整登记的非保留工作区，不清用户配置 |
| `node --test scripts/ci-download.test.mjs` | 临时夹具核验下载包内容、提交/哈希、脏或篡改产物拒绝，不代表真实EXE运行 |

CI 位于 `.github/workflows/ci.yml`：按portable→quality→Windows顺序执行；quality强制运行Windows目标staticcheck/govulncheck及npm audit，每项实际结果独立记录，失败阻止Windows统一构建。具体结果核对提交号和 [Actions](https://github.com/ZJing1125/LeaguePingo/actions)，不能把另一个提交的成功套用到当前改动。静态分析范围和工具链更新见 [DEPENDENCIES.md](DEPENDENCIES.md)。

窗口回归用可释放响应屏障覆盖原生事件先于请求完成的顺序；按钮标签更新不代表可操作。键盘还原与标题双击须等待aria-busy=false，忙状态按键不得重复调用；不用固定sleep或加长超时掩盖时序。

Electron 原生烟测不发现客户端、不启动输入钩子，所有配置与进程只属于临时测试目录；实际启动的窗口与游戏验收分开记录。Linux 云机无 X11/显示服务时会明确失败，不能把 headless 浏览器结果写成原生 Electron 通过。WS 序号缺口、跨窗取消隔离、旧焦点结果与侧栏被迫折叠恢复在 Node 合成测试覆盖，第一下右键、DPI 与 P99 仍依照 collab 的 G1–G4。

Windows全包竞态通过`CGO_ENABLED=1 go test -race ./...`执行，需要本机PATH已有兼容Go竞态运行库的MinGW-w64 GCC；缺失明确失败，不自动安装。该CGO设置只作用于竞态命令，正式产品仍沿用原构建设置。perfprobe两项Windows测试只采样测试进程自身并校验CSV/进程身份，不连接客户端，不代表F5整局性能实测。

浏览器使用现有 Edge/Chromium，通过 `BROWSER_EXECUTABLE` 指定；也可用 `PLAYWRIGHT_MODULE` 指向现有包。测试只生成合成账号；截图可显式设置 `UI_SCREENSHOT_PREFIX` / `WORKSPACE_SCREENSHOT`，不提交图片或程序。正式构建的证据登记见 [ARTIFACTS.md](ARTIFACTS.md)。组件工作台入口和限制见 [FRONTEND_GUIDE.md](FRONTEND_GUIDE.md)。

## Windows 隔离原生检查

以下双进程/隐藏窗口测试不连接游戏，但需要 Windows 桌面环境：

```bash
LEAGUEPINGO_DESKTOP_TEST=1 go test . -run '^TestNativeDesktopSingleInstance$' -count=1 -v
```

## 显式国服检查

G4 局内采样使用 [LIVEGAME_PROBE.md](LIVEGAME_PROBE.md) 的 `go run ./cmd/liveprobe -out artifacts/liveprobe/<新文件>.jsonl`。仅游戏电脑显式运行，匿名字段观察与完整实机验收分别记录；它不随程序或默认测试启动。离线回归为 `go test -race ./internal/liveprobe ./cmd/liveprobe`。

仅在用户准备好当前游戏电脑、稳定登录和对应阶段后执行；不能在云开发机运行后宣称客户端通过，不保存鉴权、身份或完整响应。以下是从原 README 移来的入口，当前批次没有执行：

```bash
# 当前账号：完整 ID 到首批战绩；输出脱敏计数
LEAGUEPINGO_LIVE_LOOKUP_TEST=1 go test ./internal/source -run '^TestLiveManualLookup$' -count=1 -v
# 自账号复制 ID：仅身份清理，不读战绩
LEAGUEPINGO_LIVE_COPIED_ID_TEST=1 go test ./internal/source -run '^TestLiveCopiedRiotIDLookup$' -count=1 -v
# 仅选人阶段：名单/8 秒定向通知，不选英雄、不读战绩
LEAGUEPINGO_LIVE_SELECTION_TEST=1 go test ./internal/source -run '^TestLiveChampSelectNotifications$' -count=1 -v
# 基础资料/头像，不请求段位和历史、不保存图片
LEAGUEPINGO_LIVE_PROFILE_TEST=1 go test ./internal/source -run '^TestLiveBasicProfileAvatar$' -count=1 -v
# 非选人/非正式对局：真实后续历史页
LEAGUEPINGO_LIVE_PAGING_TEST=1 go test ./internal/source -run '^TestLiveHistoryPagination$' -count=1 -v
# 仅进行中的标准 5v5：本地名单，不读战绩
LEAGUEPINGO_LIVE_ROSTER_TEST=1 go test ./internal/source -run '^TestLiveRoster$' -count=1 -v
```

数据双源对照使用 [PLAYER_DATA_AUDIT.md](internal/PLAYER_DATA_AUDIT.md)的有界入口，组队真实准确性使用 [PREMADE_GROUPS.md](PREMADE_GROUPS.md)的匿名对照。跳过、不在适用阶段或缺少客户端均不能记为通过。

S9严格证书候选使用[LCU_TLS.md](LCU_TLS.md)的显式测试，仅阶段HTTPS和定向WSS，无玩家读取或写动作；该测试默认跳过，生产连接方式未改。Riot的Game Client根不是已证明兼容国服LCU的根，必须保留NOT VERIFIED边界。

## 人工验收集中后置

局内引擎针对性回归：`go test -race ./internal/livegame ./internal/appcore`；覆盖同槽组件不重复抵扣、同类组件不同槽位、升级成装跳过、未知金币/背包、旧版本/错模式攻略、Riot 与 OP.GG 英雄键差异、换号即时清空及迟到结果、bootstrap 深复制。`go test ./internal/livegame -run '^$' -bench BenchmarkBuildAdvice -benchmem` 只测合成配方路径，不是客户端 FPS 或推荐准确率；当前边界见 [LIVEGAME.md](LIVEGAME.md)。

Electron 原生烟测按本地入口 URL 区分主窗与 HUD，不依赖 firstWindow 的观察顺序；22 项 Node/Go 测试包含 HUD 先出现与缺入口回归。DOM、隔离、白名单、托盘断言保持，失败仅记录离线入口 URL/JS 错误，不打印 bootstrap 或鉴权。

BUG-0169 回归：`node --test scripts/publish-release.test.mjs scripts/workflow.test.mjs`、`npm --prefix website test`、`go test -race ./internal/updatecheck`。覆盖旧包晚发、完整/浅 Git 历史、发布途中 head 变化、同版本方向未知/逆序、仅 COS 清单可用、来源合并及请求预算。`go test ./internal/livegame -run '^$' -bench BenchmarkLiveDecode -benchmem -count=3` 为 BUG-0170 的单机合成解码基准，不采样真实玩家。

权限状态回归：`go test -race ./internal/windowstate ./internal/appcore ./internal/rpc`。Windows 另执行只读自身令牌/无效 PID 的原生测试；缓存预算、并发合并、目标改变/缺失和未知分类在通用环境验证。没有主动 UAC 或真实游戏提权测试，参见 [HOST_ACCESS.md](HOST_ACCESS.md)。

Sidecar 资源回归：`go test -race ./internal/diagnostics ./internal/appcore ./internal/rpc ./cmd/sidecar`。新增实际启动父进程树范围、阶段启停和取消/导出检查，Windows 原生仅测自身创建身份与错误身份拒绝；没有游戏 FPS 或 Electron 整套占用达标结论，见 [HOST_RESOURCES.md](HOST_RESOURCES.md)。

LCU客户端窗口绑定：`go test -race ./internal/lcu ./internal/engine ./internal/windowstate ./internal/appcore` 与 `npm --prefix electron test`。覆盖身份私有、进程分支/创建顺序/预算、歧义拒绝、权限缓存新身份失效及连接帧乱序。Windows仅读测试进程的元数据/无关进程拒绝；真实WeGame多开和游戏归属仍未测，见 [HOST_CLIENT_BINDING.md](HOST_CLIENT_BINDING.md)。

局内归属与异步控制：`go test -race ./internal/windowstate ./internal/hold ./internal/appcore ./internal/rpc`、`npm --prefix electron test`。包含目标替换/迟到解析/非本局前台/取消后不聚焦，及观察通知不重入engine；独立输入回调门禁保持。该批没有真实游戏输入/焦点操作，覆盖限制与实机步骤见 [HOST_GAME_BINDING.md](HOST_GAME_BINDING.md)。

每次发版的基础步骤和空白结果表见[R3固定回归](internal/RELEASE_REGRESSION.md)。六项模板均为NOT_RUN；只有同候选的R1及实际步骤完成后才能记录R3通过。

按用户安排，当前优先完成非人工任务；[ACCEPTANCE.md](internal/ACCEPTANCE.md)、[HOLD_INPUT.md](HOLD_INPUT.md)、[INSTALLATION.md](INSTALLATION.md)与[性能记录](PERFORMANCE.md)中的整局、焦点/DPI/反作弊、干净 Win10、发布证书及 FPS/延迟检查保留待验收。CI、单账号只读成功或离线资源采样均不能替代这些结论。

BUG-0159针对性回归包含core/horse_analysis_test.go、engine/brief_deadline_test.go及scouting_parallel_test.go、teambrief/controller_test.go。TestFiveSecondCoverage使用真实五秒合成计时，缓存等效5/5、冷启动等效3/5分别记录；引擎另验证账号/名单阻塞不延后截止。companion-browser验证v2跨窗口、280宽完整画像和本局静音，旧规则归档继续兼容。国服接口/参数校准仍见PLAYER_RATINGS.md。

候选宿主诊断：`go test -race ./internal/appcore ./internal/rpc`验证新鲜度/上下文/鉴权与导出；frontend单测验证闭合字段和旧宿主不调用。双入口浏览器覆盖诊断区、浅深主题与880宽、休眠/关闭停止五秒刷新；可选`HOST_DIAGNOSTICS_SCREENSHOT`为本机合成截图前缀，图片不提交。原生离线验证主窗可读inactive未知值、辅助页拒绝HostStatus，不进行实际UAC或游戏输入。


设置显式迁移：Windows开发维护见[SETTINGS_MIGRATION](SETTINGS_MIGRATION.md)，`go run ./cmd/migrate-settings inspect`及哈希绑定apply；自动化只使用临时配置目录，不读取当前用户真实设置。portable增加两个开发命令测试/vet，Windows完整./...覆盖原生租约/junction/NTFS发布。


内部更新预检：`npm --prefix electron run updates:inspect -- --from <完整旧提交> --to <完整新提交>`；见[ELECTRON_UPDATES](ELECTRON_UPDATES.md)。Node回归实际生成blockmap并重建目标核对字节与双哈希，Windows CI必须继续通过真实NSIS安装/卸载，不能只凭块图生成成功放行。


配置租约/迁移Go单测在Electron Node入口先执行；真实Sidecar的stderr继续私有，原生错误仅允许固定分类/纯数字Win32码，不将用户路径或原始进程日志输出前端。完整Windows ./...及竞态门禁仍保留。


BUG-0186：通用`go test ./internal/candidateupdate ./internal/releaseversion ./internal/updatecheck`需已有锁定Node/builder；使用自有TLS服务、真实块图、暂存目录，不访问公开通道。Windows `npm --prefix electron run test:update-download`读取当前审计NSIS，经回环TLS验证全量/差分/Range回退，必须先于安装验收通过。见[CANDIDATE_DOWNLOAD](CANDIDATE_DOWNLOAD.md)，派生基线不是已发布跨版本验收。

## 工程规则检查

运行 `node scripts/workflow.mjs check` 和 `node --test scripts/workflow.test.mjs scripts/environment.test.mjs scripts/artifacts.test.mjs`。两种 verify 范围都包含这些检查。规则入口与相对路径、脚本调用顺序、受管回退保护分别验证。新增领域及旧规则追溯见[工程索引](ENGINEERING.md)。
