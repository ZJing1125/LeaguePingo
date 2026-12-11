# LeaguePingo 实时协作工作树

本目录是本地与云端多人、多 Agent 共享的实时迭代工作树。接手任何任务前先读本页与 [PITFALLS.md](PITFALLS.md)，做方案权衡、目录分层或架构/代码审查时遵循 [REVIEW_PRINCIPLES.md](REVIEW_PRINCIPLES.md) 与 [STRUCTURE_PRINCIPLES.md](STRUCTURE_PRINCIPLES.md)，无需重讲上下文。

> [!IMPORTANT]
> 本目录仅用于研发协作与进度同步，**严禁嵌入程序、打进安装包、上传 COS、发布 Release 或部署至官网**。目录内规划均属目标方案，不代表当前分支已实现。

---

## 1. 当前基线与大方向

- **迁移起点**：`dev` @ `3747cca` / `main` @ `774a43c`。默认交付仍为 **Wails 3 + Vue 3**；当前工具链与已发布1294e1c均使用Go1.26.12；Sidecar 候选已加入，详见 [本批交接](SIDECAR_PROGRESS.md)。
- **锁定演进方向**：**Electron + Vue 3 + TypeScript + Tailwind CSS + 现有 Go 本地 Sidecar** 渐进式重构，复用现有 Go 业务与 Vue 3 前端，解耦接入 `2999` 局内实时推算引擎（`internal/livegame/`）。
- **放弃路线**：放弃 Rust + Tauri 2 + React 19 三线重写；放弃在 Wails 3.1.0 上硬扛透明穿透（详见 [PITFALLS.md](PITFALLS.md)）。
- **三大不可妥协底线**：
  1. **Electron 主进程空载**：LCU、`2999`、数据清洗与缓存留在 Go Sidecar；对局中隐藏并休眠主窗口，HUD 走独立轻量入口。
  2. **禁用全屏鼠标转发**：不铺整屏透明窗常开 `setIgnoreMouseEvents(true, { forward: true })`；浮窗紧贴内容尺寸，常驻态纯穿透，热键切交互，退出交互后由 Go 调用 `SetForegroundWindow` 归还焦点给游戏。
  3. **首版面向无边框/窗口模式**：补齐 WeGame 提权冲突（UIPI）检测与手动 UAC 重启入口；计划通过 NSIS 差异更新（`blockmap`）与现有上海 COS 镜像控制更新成本，当前尚未交付差异更新。

---

## 2. 下一步行动（Next Action）

- **当前已验证基线**：`dev` @ `1294e1c`，全部6个[CI任务48862293249](https://github.com/ZJing1125/LeaguePingo/actions/runs/48862293249)成功。默认Wails预发布/官网为`v0.2.0-dev.g1294e1c1`；已核对六附件、清单哈希/大小、源码首项和首页按钮。Electron仍是内部候选，P4未整体完成。
- **缓存回收结项（BUG-0181/0182）**：协议2的11个真实NSIS恢复场景、原10个策略/缓存场景和10个实际安装场景均在Windows CI通过。首轮Go1.26.11安全门禁阻断已通过提升至1.26.12解决，没有跳过扫描；Windows job150231298699与公开分发证据见ELECTRON_PROGRESS。
- **本批在途（BUG-0184/0185及轮转集成补强）**：工作区归属/封存、当前与回退保留、显式pin及持句柄精确删除已编码，Linux portable通过（56项Node、78项前端）；1294e1c的Windows普通/竞态测试、运行文件/路径/删除保护与实际包装封存已通过；续批新增三份完整候选经真实Go命令轮转，尚待新CI。设置显式迁移与内部更新清单/blockmap也已编码且本机回归通过，尚待完整Windows CI；覆盖/回滚和公开下载通道仍待实现，不切默认、不改main。
- **核心任务与已知边界**：
  1. P1：2999基础采集、隔离、出装基线/补差价及G4工具已实现。12月8日国服16.23训练营已有部分实测，确认HordeKill等事件、敌方装备视野限制和CS按10取整/滞后；龙魂/远古龙、娱乐模式与正常队列仍待补。生产计时规则继续未核验/未启用；威胁克制、同效果去重、娱乐模型和开野参考仍有代码缺口。
  2. P2：daa9309已修复Ux同级游戏归属、侧栏追踪缓存/DPI、Go局内切换热键与默认居中。管理员/1920×1080/100%/国服训练营已有穿透、首个右键和Alt+Tab记录；不能据此推断真实团战、多屏DPI和性能达标。客户端切换、主动UAC、显示模式/Snap仍待实现。
  3. P4：目录/ASAR/品牌、NSIS及真实安装/启动/清单卸载已有CI证据（BUG-0177–0180）。完整候选轮转已由1294e1c验证，真实Go命令桥接补强待续批CI；设置v1显式迁移与内部blockmap/更新清单已编码待CI；首启迁移UI、覆盖升级/回滚、实际差分下载与独立上传仍待实现，4个更新入口继续降级。缓存恢复已由c1642f7的CI验证。
  4. HUD专项视觉与弹出时机尚未定稿，Tailwind尚未接入；旧竖排卡片仍有裁切问题。签名证书按原计划后置。真实游戏证据按下方G1–G4分项记录，不能统一标为“全未测”或“全通过”。
- **P0 放行门禁**：
  - `go test ./...` 全绿。
  - 手动拉起 `leaguepingo-core.exe` 验证随机端口握手、鉴权拦截，以及杀死父进程后 1 秒内自退出。

---

## 3. 实时进度与实机验收看板

> 状态口径：`待开始` / `进行中` / `待验收` / `已验收` / `暂缓定稿` / `已阻塞`。自动化结果与 Windows 实机验收始终分列记录。

### 五阶段迁移总览

| 阶段 | 模块与交付范围 | 代码实现 | 自动化验证 | Windows 实机验收 | 证据 / 提交 / 备注 |
| --- | --- | --- | --- | --- | --- |
| **P0 · Sidecar 抽离** | appcore、44 个 HTTP 方法、HTTP/WS 鉴权、父进程/EOF 退出与私有窗口持久化/焦点接口 | 进行中 | c1642f7 的 Linux/quality/Windows 完整任务通过 | 游戏电脑待验收 | 53 前端签名另有 5 个窗口和 4 个未迁更新入口；见 ELECTRON_PROGRESS |
| **P1 · 2999 局内引擎** | 固定回环单次解码、匿名背包、会话/模式/补丁隔离、核心基线与配方补差价、计时算法和独立G4采样工具 | 进行中 | 9e2243f Linux/quality/Windows 与官网通过；解码合成基准另列 | **G4 部分实测（16.23 训练营）** | 已实锤 `HordeKill`/`DragonKill`/`HeraldKill`/`BaronKill`、敌方视野滞后与 CS 按 10 取整；龙魂/远古龙、娱乐模式与正常队列待补测，生产计时仍未启用 |
| **P2 · Electron 双窗壳** | 双窗、侧栏、托盘、纯穿透/显式交互、休眠合并、位置恢复、权限三态、资源诊断、LCU客户端Ux与游戏/热键/授权/焦点共用归属、只读诊断面板/新鲜度及导出 | 进行中 | daa9309完整WindowsCI、48项Node/Go（46过/2平台跳过）、78前端、源码/包内/安装后原生及主窗诊断/辅助页拒绝通过 | G1–G3 部分实测 | WeGame Ux/游戏同级与管理员拓扑已有12月8日记录；客户端切换、主动UAC/显示模式、Snap和可选Job Object仍有缺口；资源实际占用未测 |
| **P3 · 前端接入与双入口** | apiClient/desktop、取消/固定错误码、独立 index/hud 输出、接入已有 Vue 页面 | 进行中 | 78 前端单测、原浏览器回归及双入口诊断/休眠/迟到隔离通过 | 待实机 | 旧 Wails 入口集中兼容、DTO 仍保留生成绑定；彻底移除待 P4 |
| **P4 · 验收与 CI 切换** | 受管目录/ASAR审计、独立当前用户NSIS、主EXE品牌/原生资源读取、安装后启动、安装副本核验清除和清单卸载；后续迁移/blockmap/COS、移除旧壳和默认切换 | 进行中 | 1294e1c缓存恢复11场景、候选原生删除/封存及原策略/缓存10场景、3种原生启动/2次Windows版本资源读取、实际安装10场景和默认安装CI通过 | 训练营部分条件已有证据，真实团战/多屏/性能待补 | 目录/NSIS候选不发布；更新/迁移仍缺代码，四项硬门槛后方可切默认及合并 `main` |
| **专项 · HUD 视觉布局** | Vue 3 局内计时条、动态出装卡片、海克斯大乱斗等娱乐模式具体排版与样式 | 暂缓定稿 | — | — | 留待后续专项方案，不阻塞 P0–P3 通道落地 |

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
1. 每完成一个模块或一轮实机验收，立即更新本页第 2 节（Next Action）与第 3 节看板，并附上提交哈希、测试环境（Linux / Windows 本机 / CI / 游戏实机）与实测结论。
2. 凡新踩的坑、接口变化或平台限制，同步追加到 [PITFALLS.md](PITFALLS.md)，写明复现条件、证据与约束。
3. 方案内仍有代码缺口或未实机核验项时，严禁标为“已验收”。

### 禁止打包与部署隔离清单
- **Git 归档与语言统计**：[.gitattributes](../.gitattributes) 已配置 `collab/** export-ignore linguist-documentation=true`，`git archive` 与 GitHub Release 源码包自动剔除本目录。
- **CI 触发隔离**：[.github/workflows/ci.yml](../.github/workflows/ci.yml) 的 `on.push.paths-ignore` 已忽略 `collab/**`，仅同步进度不会触发 Windows 构建、发版、COS 上传或官网部署。
- **现有产物链路**：`main.go` 仅嵌入 `frontend/dist`；NSIS / CI 下载包只收编译产物；`.github/workflows/website.yml` 仅处理 `website/**`。
- **未来 Electron 打包要求**：P2/P4 新增 `electron-builder` 配置时，**必须显式排除 `collab/**`**，禁止进入 `app.asar` 或 `extraResources`。

---

## 6. 规划详案与审查方法

- [01-stack-refactor-and-livegame.html](plans/01-stack-refactor-and-livegame.html) — 技术栈重构定型、双进程通信/Watchdog、仓库去留清单与 `internal/livegame/` 2999 局内引擎详案
- [02-electron-overlay-and-migration.html](plans/02-electron-overlay-and-migration.html) — Electron 主进程规划、双窗口穿透与焦点归还实现、HUD UI 暂缓约定、五阶段迁移与 CI 切换详案
- [PITFALLS.md](PITFALLS.md) — 已踩过的坑与架构硬红线清单
- [REVIEW_PRINCIPLES.md](REVIEW_PRINCIPLES.md) — 软件工程与项目架构审查的第一性原理方法
- [STRUCTURE_PRINCIPLES.md](STRUCTURE_PRINCIPLES.md) — 项目层级结构、依赖边界与防腐化治理原则
