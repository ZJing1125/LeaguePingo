# LeaguePingo 实时协作工作树

本目录是本地与云端多人、多 Agent 共享的实时迭代工作树。接手任何任务前先读本页与 [PITFALLS.md](PITFALLS.md)，做方案权衡或架构/代码审查时遵循 [REVIEW_PRINCIPLES.md](REVIEW_PRINCIPLES.md)，无需重讲上下文。

> [!IMPORTANT]
> 本目录仅用于研发协作与进度同步，**严禁嵌入程序、打进安装包、上传 COS、发布 Release 或部署至官网**。目录内规划均属目标方案，不代表当前分支已实现。

---

## 1. 当前基线与大方向

- **当前代码基线**：`dev` @ `7249afc` / `main` @ `774a43c`，仍为 **Go 1.26.11 + Wails 3 + Vue 3** 架构。
- **锁定演进方向**：**Electron + Vue 3 + TypeScript + Tailwind CSS + 现有 Go 本地 Sidecar** 渐进式重构，复用现有 Go 业务与 Vue 3 前端，解耦接入 `2999` 局内实时推算引擎（`internal/livegame/`）。
- **放弃路线**：放弃 Rust + Tauri 2 + React 19 三线重写；放弃在 Wails 3.1.0 上硬扛透明穿透（详见 [PITFALLS.md](PITFALLS.md)）。
- **三大不可妥协底线**：
  1. **Electron 主进程空载**：LCU、`2999`、数据清洗与缓存留在 Go Sidecar；对局中隐藏并休眠主窗口，HUD 走独立轻量入口。
  2. **禁用全屏鼠标转发**：不铺整屏透明窗常开 `setIgnoreMouseEvents(true, { forward: true })`；浮窗紧贴内容尺寸，常驻态纯穿透，热键切交互，退出交互后由 Go 调用 `SetForegroundWindow` 归还焦点给游戏。
  3. **首版面向无边框/窗口模式**：补齐 WeGame 提权冲突（UIPI）检测与手动 UAC 重启入口；Electron 体积通过 NSIS 差异更新（`blockmap`）与现有上海 COS 镜像消化。

---

## 2. 下一步行动（Next Action）

- **当前阶段**：`P0 · Go Sidecar 抽离`（尚未开始，可直接在纯 Go 环境推进，不依赖 Windows 实机）。
- **核心任务**：
  1. 新建 `cmd/sidecar/main.go`、`internal/rpc/`、`internal/lifecycle/`（含 `watchdog_windows.go`）。
  2. 将现有 `appservice.go` 的 53 个方法薄包为 `127.0.0.1:0` 本地 HTTP Router + 单连接多 Topic `WS /ws/events`。
  3. 接入环境变量 32 字节 `LP_AUTH_TOKEN` + `LP_PARENT_PID`、`stdout` 首行 `ready` JSON 握手、Host/Origin 校验与三层退出清理。
- **P0 放行门禁**：
  - `go test ./...` 全绿。
  - 手动拉起 `leaguepingo-core.exe` 验证随机端口握手、鉴权拦截，以及杀死父进程后 1 秒内自退出。

---

## 3. 实时进度与实机验收看板

> 状态口径：`待开始` / `进行中` / `待验收` / `已验收` / `暂缓定稿` / `已阻塞`。自动化结果与 Windows 实机验收始终分列记录。

### 五阶段迁移总览

| 阶段 | 模块与交付范围 | 代码实现 | 自动化验证 | Windows 实机验收 | 证据 / 提交 / 备注 |
| --- | --- | --- | --- | --- | --- |
| **P0 · Sidecar 抽离** | `cmd/sidecar/`、`internal/rpc/`、`internal/lifecycle/`；53 方法 HTTP/WS、Token 握手、父进程 Watchdog | 待开始 | 未运行 | 不适用（纯 Go 门禁） | 下一件待办 |
| **P1 · 2999 局内引擎** | `internal/livegame/`（8 文件）；`InProgress`/`EndOfGame` 生命周期、`focus-game`、提权与无边框诊断 | 待开始 | 未运行 | 待实机（自定义对局采样） | 依赖 P0 或可并行开发 |
| **P2 · Electron 双窗壳** | `electron/`（`main`/`sidecar`/`preload`/`windows/{main,hud,sidebar}`）；穿透、主窗休眠、侧栏贴靠、托盘与单实例 | 待开始 | 未运行 | 待实机 | 依赖 P0、P1 |
| **P3 · 前端接入与双入口** | `frontend/` 拆 `index.html` + `hud.html`；去 `@wailsio/runtime` 与 `bindings/` 改 `apiClient.ts`；迁 67 个单测 | 待开始 | 未运行 | 待实机 | HUD 具体 UI 布局暂缓，先接通 `live.snapshot` 通道 |
| **P4 · 验收与 CI 切换** | 移除 `wails/v3` 与旧 `desktop_*.go`/`overlay*.go`；切 `Taskfile.yml` 与 CI 至 Sidecar + `electron-builder` NSIS/blockmap + COS | 待开始 | 未运行 | 待实机（团战一票否决） | 通过四项硬门槛后方可合并 `main` |
| **专项 · HUD 视觉布局** | Vue 3 局内计时条、动态出装卡片、海克斯大乱斗等娱乐模式具体排版与样式 | 暂缓定稿 | — | — | 留待后续专项方案，不阻塞 P0–P3 通道落地 |

### P4 团战一票否决硬门槛（实机验收清单）

| 编号 | 验收项 | 当前状态 | 实机环境 / 结论 |
| --- | --- | --- | --- |
| **G1** | 无边框团战穿透 + 退出交互后**第一下右键走位**立即到达游戏 | 未测 | — |
| **G2** | 重复 `Alt+Tab`、切分辨率、系统 DPI 缩放无白屏、无漂移、无掉层 | 未测 | — |
| **G3** | 普通权限 & WeGame 提权热键矩阵 + 关助手 vs HUD 常驻 **P99 帧时间 / 1% Low FPS** 对照 | 未测 | — |
| **G4** | `2999` 自定义对局连续采样：匿名席位、装备变化、赛季野怪 `EventName` 核对 `rules.go` | 未测 | — |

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
