# 代码地图

> 数字为 2026-12-01 在本分支（基底 c196379）实测。Go 文件按 `*.go` 计，行数按物理行计；“源码”不含 `*_test.go`。数字漂移后用文末命令重算，不要凭印象改。

## 总览

- Go 代码共 **325 个文件**：源码 169 个（23,716 行）、测试 156 个（19,465 行）。
- **20 个包**：根目录 `package main`、`cmd/functioncheck`、`cmd/perfprobe`，以及 `internal/` 下 17 个。依赖无环（2026-11-30 架构核查已验证）。

## 根目录 package main（18 源码文件 / 2,065 行）

`main()` 只做三件事：WebView2 前置检查、生命周期创建、组装 `desktopApplication` 后 `Run`。其余文件按职责分：

| 文件 | 职责 |
| --- | --- |
| `main.go`、`desktop_app.go` | 入口与应用组装；`frontend/dist` 由 `main.go` 嵌入 |
| `appservice.go`、`preferences.go` | Wails 桥接服务与设置/诊断导出入口 |
| `desktop_controls.go`、`desktop_workers.go`、`desktop_window.go`、`client_window_*.go` | 窗口、托盘、侧栏与工作协程 |
| `overlay.go`、`overlay_native_*.go` | 游戏外 overlay（Windows 用 Win32 贴边，见下） |
| `webview2_*.go` | WebView2 前置检查与引导 |
| `performance.go`、`icon.go`、`sample_quantiles.go`、`timeouts.go` | 资源采样、图标、分位数、集中超时 |

## 包清单

| 包 | 源码文件 / 行 | 测试文件 / 行 | 一句话职责 |
| --- | --- | --- | --- |
| `internal/engine` | 43 / 6,555 | 52 / 7,382 | 编排：阶段机、调度、快照发布、历史缓存、分组/复盘/赛后/自动接受状态 |
| `internal/core` | 32 / 3,944 | 25 / 2,022 | 分析模型：五马评级、侦察、历史解析、队列/模式表、时间线、组队 |
| `internal/source` | 19 / 3,050 | 29 / 3,870 | 数据源适配：腾讯 LCU 实现与 SGP 客户端；Source 角色接口 |
| `internal/guides` | 8 / 1,824 | 6 / 746 | 公共 OP.GG 英雄攻略，与玩家资料无关（MCP 会话最长 15 分钟） |
| `internal/lcu` | 12 / 965 | 12 / 1,074 | 与本机客户端通信：HTTP 封装、WebSocket 事件、客户端发现 |
| `internal/updatecheck` | 6 / 1,099 | 2 / 234 | 读公开静态发布清单并校验下载；只在用户主动触发时更新 |
| `internal/diagnostics` | 9 / 766 | 6 / 374 | 仅聚合计数与显式本地诊断导出；不含玩家快照、原始错误与凭据 |
| `internal/postgame` | 3 / 941 | 4 / 949 | 赛后一次性动作（跳过点赞、返回房间、排队），默认关闭 |
| `internal/hold` | 4 / 473 | 3 / 437 | 物理按键按住状态，与 WebView 无关（Windows 底层钩子） |
| `internal/readycheck` | 2 / 439 | 1 / 299 | 自动接受动作通道，默认关闭；不读玩家资料 |
| `internal/teambrief` | 2 / 382 | 1 / 308 | 选人简报：可选、一次性、只发当前对局 |
| `internal/apperrors` | 2 / 307 | 1 / 134 | 面向用户的固定错误码表；不保留原始错误文本、URL 与凭据 |
| `internal/settings` | 2 / 208 | 2 / 229 | 设置落盘（原子写）与延迟校验值 |
| `internal/companion` | 1 / 135 | 1 / 198 | 仅窗口策略；不请求玩家资料 |
| `internal/actionlane` | 1 / 103 | 1 / 98 | 可选客户端动作的共享生命期守卫（取消、过期会话拒绝、有界许可） |
| `internal/atomicfile` | 1 / 69 | 1 / 75 | 唯一的原子写文件工具（临时文件 + fsync + 重命名重试） |
| `internal/functioncheck` | 1 / 56 | 1 / 43 | 生产函数 ≤100 行的 AST 检查器；仅构建工具，不进产品 |
| `internal/processstats` | 1 / 71 | 0 / 0 | 只读 Windows 系统计数器；**没有非 Windows 桩** |
| `cmd/functioncheck` | 1 / 56 | 0 / 0 | 函数长度检查的命令行入口 |
| `cmd/perfprobe` | 1 / 208 | 1 / 82 | 仅 Windows：按进程树采样系统计数，不注入游戏 |

依赖方向（已验证无环）：`engine` → `apperrors`、`core`、`diagnostics`、`postgame`、`readycheck`、`source`、`teambrief`；`source` → `apperrors`、`core`、`diagnostics`、`lcu`；`lcu` 只被 `source` 依赖，`engine` 不直接依赖 `lcu`；`core` 只依赖 `apperrors`；根目录依赖 12 个包。

## engine 核心组件

- **阶段机**（`stage.go`）：`stageBehaviors` 集中表——Disconnected 10s、Party 6s、Preparing 3s、InGame 20s、Idle 6s 轮询间隔；`engine.go` 的 `pollInterval()` 另有覆盖（局内名单未齐 2s、GameStart 5s）。
- **调度器**（`scheduler.go`）：一次只放行一个昂贵客户端请求；手动操作到达时立即取消在途自动请求。
- **快照发布**（`snapshot_publisher.go`）：32 条缓冲通道、单个有序工作协程；满了先丢最旧一条，慢界面不得拖住客户端轮询。
- **历史缓存**（`history_store.go`）：去身份化战绩摘要，schema 3，上限 8 MiB、64 个身份；身份键用独立 32 字节随机密钥做 HMAC-SHA256。
- **客户端发现**（`client_discovery.go`）：发现节流；Engine 校验并安装返回的连接，保留现有错误与发布策略。
- **分组/复盘/赛后/自动接受**：`grouping*.go`、`review_state.go`、`match_review.go`、`post_game.go`、`auto_accept.go`、`champ_select.go`、`preparation*.go`、`query_session.go`、`player_cache.go`、`player_queries.go`、`scout_*.go`、`timeline.go`、`initial_match*.go`、`home.go`、`browse.go`、`names.go`、`profile_ranks.go`、`analysis_brief.go`、`history_queue.go`、`history_recovery*.go`、`event_subscription.go`、`events.go`、`roster_discovery.go`、`session_mode.go`、`account_name.go`、`performance.go`。
- **锁**：S2 拆分后各组件自有锁（事件、分组、复盘、缓存、准备、查询会话等），组件锁内不做来源/磁盘 I/O、引擎发布或通知回调；`Engine` 保留 18 个显式组件/依赖。

## 前端

Vue 3 + TypeScript，`frontend/src` 下 **61 个 `.vue` 文件**。两个根：`App.vue`（主窗）与 `AuxiliaryApp.vue`（侧栏/快览）；文案集中在 `uiText.ts`（U8：组件中文文案全部引用 `uiText`，不新增 i18n 依赖）。队列族由 `matchMode.ts` 按 `queueId` 派生（2400 大乱斗、450 大乱斗、1300 极地大乱斗、竞技场、急速模式、峡谷）。

## 数据流

LCU 轮询 + WebSocket（`internal/lcu`）→ 数据源适配（`internal/source`：腾讯 LCU + SGP）→ `engine` 阶段机调度侦察/分组/复盘/历史缓存 → 快照发布（`leaguepingo:snapshot`）→ 前端。远程流量只走两处：腾讯 SGP（战绩/段位）与 OP.GG（公共攻略）。自动化动作（自动接受、赛后流程、选人简报）全部默认关闭。

## 平台矩阵

| 平台 | 状态 |
| --- | --- |
| Windows amd64 | 目标平台；完整 CI、安装器、实机验收都在这里 |
| macOS / Linux | 不支持。macOS 模板资源已随 O13 清理，适配须先从 git 历史恢复，无验收支持 |

平台代码只活在 `*_windows.go` / `*_other.go` 里：9 个 `_windows.go` 文件，7 个 `_other.go` 桩（`client_window_other.go`、`overlay_native_other.go`、`webview2_other.go`、`internal/hold/monitor_other.go`、`internal/lcu/discover_other.go`、`internal/diagnostics/resources_other.go`、`internal/updatecheck/apply_other.go`），全部是空操作或返回错误——非 Windows 下能编译，但 overlay、按键按住、更新器、资源统计会静默不做任何事。**例外**：`internal/processstats` 只有 `counters_windows.go`，没有桩文件，非 Windows 下该包无法构建。

已知缺口（2026-11-30 平台审计，尚未修）：编排层有两处对 Windows 具体类型 `*nativeOverlay` 的类型断言（`desktop_controls.go:27`、`desktop_workers.go:166`）；`overlay_native_windows.go` 里有一段绕过 Wails 的 Win32 置顶补丁（Wails beta.29 的 `SetAlwaysOnTop` 缺 `SWP_NOACTIVATE`），升级 Wails 时必须重查。macOS 支持 = 从零写 7 个适配器，不是重新编译。

## 新增区服 / 数据源要改哪几个地方

1. **区服代码**：`internal/source/sgp.go:168` 的 `tencentPlatform` 只接受 `^[A-Z][A-Z0-9]{1,11}$`；SGP 地址由区服代码直接派生（`https://<小写区服>-sgp.lol.qq.com:21019`，`sgp.go:174`）。新腾讯区服代码符合该格式即可派生地址，但仍须核对该区服确实由该地址提供服务。
2. **实现 Source 角色**：新数据源要满足 `internal/source/capabilities.go` 里的 **30 条编译时断言**（28 个角色接口 + `Source` + `SelectionVerifier`）；`internal/source/tencent.go` 的 `TencentLCU` 是现有唯一实现，可作参照。接口定义在 `internal/source/source.go`（28 个）与 `analysis_brief.go`。
3. **客户端发现**：`internal/engine/client_discovery.go`（发现节流与安装）与 `internal/lcu/discover_windows.go`（进程扫描）；新客户端形态可能要改发现逻辑。
4. **队列/模式映射**：`internal/core/scout_modes.json`（12 条）与 `scout_mode.go`；新队列没有映射会落到未知模式。攻略侧再核对 `internal/guides/opgg.go` 是否覆盖新队列。
5. **前端**：`frontend/src/matchMode.ts` 按 `queueId` 分族，未知队列默认按峡谷处理；新队列若不属于峡谷，需要在这里加分支。
6. **测试**：`*_live_test.go` 需要真实客户端；其余单测用夹具，不要把合成测试写成实机验收。

## 数字重算

```bash
# 包清单（源码文件 / 测试文件 / 行数）
python3 - <<'EOF'
import pathlib
for p in [pathlib.Path('.')] + sorted(pathlib.Path('cmd').glob('*')) + sorted(pathlib.Path('internal').glob('*')):
    src = [f for f in p.glob('*.go') if not f.name.endswith('_test.go')]
    tst = list(p.glob('*_test.go'))
    def lines(fs): return sum(sum(1 for _ in open(f, errors='ignore')) for f in fs)
    print(f"{p}: {len(src)} 源码 / {lines(src)} 行，{len(tst)} 测试 / {lines(tst)} 行")
EOF
```
