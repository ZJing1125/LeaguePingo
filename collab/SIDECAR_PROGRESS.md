# Sidecar 迁移交接

> 本页为前批历史证据。2026-12-02 的 Vue 双入口、44 方法与窗口候选进度以 [ELECTRON_PROGRESS.md](ELECTRON_PROGRESS.md) 为准，下文“下一批”不再代表当前行动。

本批从 `3747cca` 开始，当前 Linux 主机推进 P0 和 P1 的基础通路。默认安装包入口仍为 Wails。Electron 窗口和实际游戏测试尚未交付。

## 已实现

- `internal/appcore` 为旧 AppService 和 Sidecar 复用的战绩、攻略、配置、自动化与匿名性能回执服务。保留旧公开签名和 AppInfo 字段。配置变更串行化，写盘失败仍回滚。
- 原有 53 个方法中，40 个可通过 Sidecar 调用。13 个窗口/快捷键/更新方法留给 Electron 宿主。`internal/rpc/inventory_test.go` 强制核对清单，防止漏迁或意外暴露新方法。
- `cmd/sidecar` 校验 64 位十六进制 Token（32 字节）、真实父 PID，随机绑定 IPv4 回环端口，stdout 仅输出单行 ready。日志走 stderr，Token 不入参数、响应或日志。
- HTTP 校验精确 Host、Bearer Token，拒绝所有带 Origin 的请求。body 上限 64 KiB，参数按静态类型和个数解码，业务错误沿用固定错误目录。
- 单条 WS 推送带 seq/topic/ts/payload。连接建立后先发 transport.ready；客户端随后读取 bootstrap，再按 seq 应用缓存事件。队列有界，慢消费者或被替换的连接收到关闭信号后必须重新 bootstrap。
- shutdown、stdin EOF 和父进程死亡取消根 context。Windows 使用 SYNCHRONIZE 句柄和 100ms 有限等待，正常退出保存设置。测试使用隔离的 APPDATA/XDG_CONFIG_HOME。
- `internal/livegame` 只读取固定 `https://127.0.0.1:2999/liveclientdata/allgamedata`，禁用代理与重定向，800ms 请求超时，响应上限 2 MiB。只有可信 LCU 快照处于加载/对局且有比赛 ID 才开始采集。
- 换连接、换比赛、换模式、离开对局取消旧采集；迟到结果无法覆盖新会话。live.snapshot 和 bootstrap 输出不含玩家身份。
- 计时算法支持别名、重放去重和退役状态。测试使用合成规则。生产默认规则为空，返回 rulesStatus=unverified，避免用历史赛季时间生成当前计时。

## 协议约定

Electron 主进程生成 Token 并通过环境传入 LP_AUTH_TOKEN、LP_PARENT_PID。stdio 保持三条管道。健康检查与事件连接均由主进程发起，渲染器经 preload 访问白名单操作。Token 不暴露给页面。

HTTP 业务请求采用 `POST /api/v1/rpc/business/{Method}`，设置采用 `POST /api/v1/rpc/settings/{Method}`，诊断采用 `POST /api/v1/rpc/diagnostics/{Method}`。body 为位置参数 JSON 数组，零参数发送 `[]`。HTTP 200 为结果，422 为固定错误对象，400 为非法请求。实际清单见 internal/rpc 的静态映射。

WS 为 `/ws/events`，与 HTTP 使用相同 Authorization。Topic 包括 engine.snapshot、player.updated、guide.state、automation.accept、automation.postgame、live.snapshot。断线或序号缺口需要恢复首屏快照，前端仍须遵守业务快照的连接/身份/revision 门禁。

## 自动化证据

- Linux `bash scripts/verify.sh portable` 已通过，覆盖前端 67 个单测、前端构建、internal 测试/vet、工程门禁；脚本现已加入 cmd/sidecar 测试/vet。
- `go test -race ./internal/appcore ./internal/rpc ./internal/livegame ./internal/lifecycle ./cmd/sidecar` 已通过。
- 子进程测试验证 ready、未授权请求被拒、bootstrap、stdin EOF 后 1 秒内退出；lifecycle 测试真实终止测试用父进程，验证 1 秒内检测退出。
- Windows amd64 Sidecar 和原桌面测试二进制已交叉编译。交叉编译不证明 Windows 原生运行、游戏焦点或性能。
- 曾因并行前端构建清空 dist，导致同一时刻的根包交叉编译找不到旧文件。前端构建完成后顺序重跑通过。
- Windows CI 待推送后核对，结果须绑定具体提交和运行链接。

首轮 `c8966fe` 的 [CI 46803573121](https://github.com/ZJing1125/LeaguePingo/actions/runs/46803573121) 在 Windows 发现旧 AppService 的错误边界 AST 门禁失败。抽离后错误转换曾位于共享服务，门禁要求公开桌面入口第一条语句保留 Present。修复将转换放回 Wails/HTTP 两个入口，共享服务返回业务错误，避免错误统计重复计数。Linux 与 quality 已通过，Windows 全量待修复后重跑。

## 尚未完成与自行作出的实现选择

1. 当前 P0 只交付共享核心和通信候选。Electron 托管、崩溃重启、13 个宿主方法以及 Job Object 强杀兜底待 P2/P4。现有更新器不能直接拿来替换 Electron/Go 双进程安装目录。
2. 采用主进程代理请求，拒绝 Origin，避免把 Token 交给渲染器。这是对详案中 getApiConfig 暴露 Token 方案的收敛。后续 preload 应暴露方法白名单而非任意 URL、文件路径或原始 IPC。
3. P1 的装备威胁规则、攻略基线补差价、常见开野模板、娱乐模式协同尚未实现。当前时钟/金币是基础数据通路，不能称动态出装已交付。
4. 未验证事件名和赛季刷新规则，无法独立取得国服实际样本。保持明确未核验状态。G1–G4 和 Windows 权限矩阵仍需游戏电脑。
5. 提权与 SetForegroundWindow 的实现应记录实际返回值、目标句柄及前台变化门禁。Alt+Tab 已切向其他应用时，不应主动抢回游戏焦点。UIPI 不可一概解释所有热键 API 失效。
6. 透明穿透的 Wails 源码记录属于旧版本复现与静态风险证据，不能用作 Electron 对局 FPS 已通过的依据。当前技术路线按用户已确认的 Electron 方案继续。

## 下一批

先接 Electron 主进程到现有 Sidecar 的 health/bootstrap/WS，并加白名单 preload。用合成离线快照验证两个入口共享状态与关闭清理，再接旧 Vue 页面。HUD 专项视觉仍按总方案暂缓定稿。P1 的出装与规则引擎可以独立补齐，实际规则证据和 G1–G4 保持待验收。

## P2 连接原型追加

代码已加入 electron 目录，固定 Electron 45.5.0 与独立锁文件。主进程可启动 Sidecar，校验 5 秒/4 KiB ready 握手、PID、端口和协议。受限 preload 不暴露 Token、原始 IPC 或任意 URL。页面当前仅显示本地客户端连接状态，Vue 页面和双窗尚未迁移。

TypeScript 编译、3 项 Node 测试、1 项真实 Go Sidecar HTTP/WS/退出集成通过。测试脚本自动构建本机 Go 候选并隔离 APPDATA/XDG_CONFIG_HOME，portable 和 Windows verify 已接入此入口。CI 安装锁定依赖时跳过 Electron 原生二进制下载，quality 增加独立 Electron npm audit。本地完整 npm audit 为 0 个漏洞。

Electron 尚缺托盘、常驻 HUD、侧栏贴靠、应用休眠、会话恢复、13 个宿主方法、安装器和更新。此次测试运行 Node 主进程模块，不证明 Chromium 窗口与游戏叠加表现。下一批应先迁移前端 apiClient 并实现托盘和辅助窗生命周期，再准备 G1–G4 候选。

## 本批最终证据

- `c8966fe` 提交共享核心、40 方法传输和只读实时数据基础；`5c98522` 提交 Electron 连接原型并修复错误边界门禁。默认产品入口仍是 Wails。
- [5c98522 的 CI 46805080265](https://github.com/ZJing1125/LeaguePingo/actions/runs/46805080265) 全部成功，包含 Linux portable、质量检查、两套 npm 审计、Windows 原生全包测试/竞态/浏览器回归、绑定一致性、NSIS 安装卸载、发布及官网部署。
- Electron 协议测试在 Node 中执行，真实 Go 子进程参与 HTTP/WS 和退出验证。Electron Chromium 原生窗口、游戏叠加、焦点和帧时间仍未测。
- [测试版 v0.2.0-dev.g5c985227](https://github.com/ZJing1125/LeaguePingo/releases/tag/v0.2.0-dev.g5c985227) 已自动发布，六个附件含 sbom.json。此安装包交付当前 Wails 产品，尚未打包 Electron 原型。
- 本批匿名 HEAD 核对六个 COS 对象均为 200。随后官网工作流成功核验大小/校验信息并部署；线上 `https://lolpingo.top/downloads.json` 的 preview.tag 已为 v0.2.0-dev.g5c985227，程序和安装器均指向该目录的上海 COS 默认 HTTPS 地址。本轮无需人工上传。
- 源码中的 cos-sync 注释记录上海服务器五分钟同步及 20 分钟等待窗口；已有部署 README 的五文件/手动上传描述存在漂移。当前可确认的是本轮六文件同步和官网验证成功，服务器内部状态未通过 SSH 核验。

需要游戏电脑的 G1–G4、当前赛季事件与刷新规则、权限矩阵和发布签名继续待验收。P2/P3/P4 的代码缺口仍按上文清单推进，不能将本轮 CI 通过解释为整个 Electron 迁移完成。
