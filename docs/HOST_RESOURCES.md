# Electron 候选的进程树资源计量

默认 Wails 仍使用 `diagnostics.NewResources()`，从自身进程统计可读后代。Electron 的 Go Sidecar 是兄弟渲染器/GPU进程的子层，不能把 Sidecar 自身树的数值当作整套应用占用。

Sidecar `appcore.Open` 使用 `NewHostResources()`：启动时只读取**实际父进程**的创建时间，绑定 PID+创建时间；这不是用户可传的 RPC 参数。正式 Sidecar 启动入口原有 `LP_PARENT_PID == os.Getppid()` 和父进程存活监控保持不变。Electron 正常启动时父进程就是宿主；使用其他源码启动器时范围是那个启动父进程，不能将其结果写成正式 Electron 包的实测。

只有已连接且 phase=InProgress 时每五秒采样；GameStart、空闲、断线和退出不采样。读取原有 Windows OS CPU/内存计数，不读游戏内存、进程参数或玩家资料。采集在独立 Go worker 中，不占 Electron 主进程，也不在输入回调中执行。取消后等待 worker 退出，再保存设置。

## 范围与失败

- 每次先核对父进程创建身份，再读取其当前后代，末尾再次核验；PID 被复用、父进程读失败或消失时计失败，**不回退到更小的 Sidecar 树**。
- 有界最多256个进程；子进程退出、不可读或超限标记 partial。CPU 按同一创建身份的相邻样本差值计算并按逻辑处理器数归一；第一份样本及跨非活动阶段的间隔不伪造 CPU=0。
- 使用已有进程树枚举，包含可读的活跃后代，不按进程名断言每个进程都是 Chromium。共享工作集加总可能重复，不能解释为独占物理内存；五秒样本也不覆盖短命进程和短尖峰。
- 诊断导出标记 `scope=launch-parent-tree`，含 resources 计数、CPU/内存、失败/partial等聚合字段。PID、创建身份和单进程路径不导出。没有采样时数值保持 null/零次，不能宣称低占用。
- 导出沿用原有本机 diagnostics 目录和用户主动入口，不自动上传。该数据不是 P99 帧时间或1% Low FPS，G3 仍须游戏电脑单独对照。

## 验证

`go test -race ./internal/diagnostics ./internal/appcore ./internal/rpc ./cmd/sidecar` 覆盖阶段启停、取消后退出、导出范围与未观测值、已有CPU身份/增量/partial/迟到结果。Windows 原生新增仅测自身创建身份、正确树和错误身份拒绝；不在CI采样维护者的 Electron 或游戏。

本机 Linux 验证只能覆盖通用逻辑和 Windows 目标交叉编译。整套 Electron 安装包、实际启动树、长时间占用和游戏帧表现尚待后续验证；本功能完成不代表P2/P4或性能验收完成。
