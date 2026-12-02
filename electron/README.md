# Electron 迁移入口

当前为 P2 连接原型。Electron 45.5.0 主进程托管 Go Sidecar，preload 提供 bootstrap、白名单 call、事件订阅。页面只显示连接状态；Vue 产品页面、HUD、侧栏、托盘、休眠和更新仍待迁移。现有产品交付继续使用 Wails。

原型通过 LP_DATA_DIR 使用 Electron 自己的 core 配置目录，避免测试时恢复旧助手保存的自动化开关或改写旧设置。旧配置迁移留待 P4 单独实现。

Node 22+ 和仓库锁定 Go 工具链就绪后执行：

```bash
npm --prefix electron ci --ignore-scripts
npm --prefix electron test
```

测试自动编译本机 Go Sidecar，使用隔离配置目录启动，验证实际 HTTP/WS 和退出。此入口不会启动 Electron 原生窗口。普通 `npm ci` 会安装 Electron 桌面运行时；`--ignore-scripts` 适用于当前纯 Node/Go 验证。

在 Windows 开发机安装 Electron 运行时后，可以显式启动原型：

```bash
go build -o bin/leaguepingo-core.exe ./cmd/sidecar
npm --prefix electron run build
LP_CORE_PATH="$PWD/bin/leaguepingo-core.exe" npm --prefix electron start
```

LP_CORE_PATH 仅用于开发，必须是绝对路径。未来打包版从 extraResources 直接执行 leaguepingo-core.exe。安装包与 blockmap 尚未实现。规划目录 collab 不进入 dist 或产品资源。

Token 只存在主进程和 Go 环境，preload 不返回端口或 Token。业务调用映射到固定 RPC 路径；主进程校验来源 webContents 和顶层 frame，窗口禁止导航与新窗口。HTTP 使用 node:http 固定回环地址，规避环境代理；WS 同样使用固定回环地址。两端均有消息大小限制。

原型退出先通知 shutdown 并关闭 stdin，等待优雅退出，超时才终止自己启动的子进程。Sidecar 崩溃会退出原型；自动恢复和 Job Object 后续实现。当前未运行 Windows 桌面窗口、焦点、DPI、权限矩阵或游戏性能验收。
