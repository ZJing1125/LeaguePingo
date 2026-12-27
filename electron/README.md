# Electron 迁移入口

当前候选已接入 Vue 主界面、独立辅助页、托盘、侧栏、按住快览和交互快捷键。Windows 受管目录候选及 ASAR 审计见 [打包说明](../docs/ELECTRON_PACKAGING.md)；另有独立当前用户候选NSIS及安装后离线验收，尚无覆盖升级、差异更新或签名交付，默认产品仍为 Wails。

托盘「对局中保留副屏主窗（本次运行）」默认关闭。进局前开启时，原先可见且未最小化的主窗先隐藏。收到同局有效游戏窗口后，仅在两窗分别完整落在互不重叠的显示器内时用 `showInactive` 恢复。移屏、拔屏或失去有效依据时撤回自动保留，手动打开交还用户控制。重启不继承。显示器缩放和游戏焦点仍待原生验收。

原型通过 LP_DATA_DIR 使用 Electron 自己的 core 配置目录，避免测试时恢复旧助手保存的自动化开关或改写旧设置。设置v1可通过显式开发入口预览/导入，自动动作关闭，已有目标拒绝；首启UI和合并仍待完成。

Node 22+ 和仓库锁定 Go 工具链就绪后执行：

```bash
npm --prefix frontend ci
npm --prefix electron ci --ignore-scripts
npm --prefix electron test
npm --prefix electron run build
```

`test` 在 Node 中运行窗口策略、取消及真实 Go HTTP/WS/退出集成，不启动 Chromium。`build` 编译宿主并生成 frontend/dist-electron/index.html 与 hud.html，不覆盖 Wails 的 frontend/dist。HUD 复用已有快览/侧栏，计时条与动态出装视觉布局仍待专项设计。

有原生桌面的 Windows 开发机可安装锁定运行时，执行离线原生测试：

```bash
node electron/node_modules/electron/install.js
npm --prefix electron run test:native
```

该测试启动实际 Electron、两个 Vue 入口和临时编译的 Go Sidecar，使用独立目录、禁用客户端发现及输入钩子，检查 sandbox、桥接及关闭到托盘。[快览测试](scripts/quick-smoke.cjs)在测试进程中注入经过契约校验的合成事件，检查隐藏布局、首次画面、焦点和撤回。Windows CI 已接入；Linux 无显示服务时不能运行，不能用 Node/浏览器结果代替原生结论。

需要主动连接客户端的 Windows 开发候选可这样运行；这不是受管产品交付入口：

```bash
mkdir -p artifacts/electron-dev
go build -o artifacts/electron-dev/leaguepingo-core.exe ./cmd/sidecar
LP_CORE_PATH="$(node -p "require('path').resolve('artifacts/electron-dev/leaguepingo-core.exe')")" npm --prefix electron start
```

LP_CORE_PATH 仅用于开发，必须是绝对路径。目录候选已从 extraResources 直接执行 leaguepingo-core.exe；候选安装器见打包说明，内部blockmap已接入，覆盖升级尚未实现。collab 不进入 dist 或产品资源。

Token 只存在主进程和 Go 环境，preload 不返回端口或 Token。业务调用映射到固定 RPC 路径；主进程校验来源 webContents 和顶层 frame，窗口禁止导航与新窗口。HTTP 使用 node:http 固定回环地址，规避环境代理；WS 同样使用固定回环地址。两端均有消息大小限制。

OP.GG 攻略来源链接是唯一外链例外：仅 HTTPS 固定主机的攻略路径，无凭据/额外端口，在已聚焦窗口内限频交系统浏览器；不在应用中加载远程页面。

原型退出先通知 shutdown 并关闭 stdin，等待优雅退出，超时才终止自己启动的子进程。Sidecar 崩溃退出宿主，不自动重启或重放不明结果的写动作。WS 断线/序号缺口先隐藏 HUD 再 bootstrap，连续失败最多三次后退出候选；Job Object 后备仍待 P4。

53 个前端签名统一经过 apiClient：44 个 Go HTTP 方法、5 个窗口方法、4 个更新入口。更新暂返回不可用/Unsupported，防止旧 Wails 安装器覆盖双进程候选。读取取消传到 Go context；设置只在队列中可取消，已经开始的写入按事务完成，取消不等于撤销。

加载/对局隐藏主窗，隐藏窗口合并状态并暂停动效，最多保留 64 份不同玩家的最新补资料事件，显示时补发。HUD 可见时关闭 Chromium 后台节流。未宣称已卸载全部 DOM 或取得 FPS/内存收益。

按住/预览只读、不可聚焦、纯穿透，绝不使用 forward:true；显式快捷键开启交互。Go 归还游戏焦点前核验当前前台仍为本 HUD，Alt+Tab 后不抢回焦点。位置由 Go 保存，跨屏/DPI 变化重新夹取工作区。只读权限/窗口诊断已接主窗设置与后端脱敏导出，辅助页拒绝HostStatus；主动UAC、显示模式、Win11 Snap 与真实团战/多屏/性能等G1–G4缺口仍待完成，不能宣称支持独占全屏。

进度与独立决定见 [交接文档](../collab/ELECTRON_PROGRESS.md)。

BUG-0180：主EXE已接正式C款ICO及候选版本资源，目录/安装审计核对实际PE十帧字节、元数据与asInvoker；原生包内及安装后烟测独立读取Windows FileVersionInfo，再启动双入口与Sidecar。资源编辑仅在构建阶段使用已锁定resedit，不下载编辑工具、不发现证书、不签名。真实任务栏/多屏DPI外观和G1–G4剩余条件仍待测；默认交付保持Wails。详见[打包边界](../docs/ELECTRON_PACKAGING.md)。

BUG-0181：仅Windows amd64开发维护可运行`npm --prefix electron run cache:manage -- inspect <完整提交>`或`clean <完整提交> --apply`，只处理协议2下已停止且归属/哈希匹配的单提交安装缓存。共享安装期独占锁，忙、旧协议、链接和未知/额外数据保留，不扫用户配置、不回滚安装、不在产品后台自动运行。完整候选目录轮转另见BUG-0183，详见[回收边界](../docs/ELECTRON_PACKAGING.md)。

BUG-0183：包装、安装验证与轮转共用操作锁，完整原生安装/卸载通过后才封存工作区。`candidates:manage -- inspect`检查状态，Windows可显式clean --apply或pin完整提交；当前/回退与在用/未知/改动目录保留。原生Go辅助先获取文件/目录保护句柄并流式核验全部哈希，不递归、不杀用户进程。详见[开发候选保留](../docs/CANDIDATE_RETENTION.md)，本批Windows实际结果按CI另记。


配置迁移使用仓库根目录的显式Go开发命令，见[设置迁移](../docs/SETTINGS_MIGRATION.md)。Sidecar读配置前持独占profile租约，退出释放；不自动恢复旧Wails动作，不覆盖已有候选配置。此命令不进入ASAR或安装器，不代表首启UI已完成。


内部更新链路见[更新范围](../docs/ELECTRON_UPDATES.md)：普通NSIS blockmap和独立internal清单已接入包装；updates:inspect只比较两份已封存本机候选的版本/源码方向和复用量，不下载、不执行，不改变四个更新入口降级。


BUG-0186：`npm --prefix electron run test:update-download`在干净Windows当前候选上启动Go回环TLS探针，实际NSIS全量/差分/Range回退必须通过后再验安装，原文件保持。新Go模块未接产品，不接受公共源/安装参数，不执行下载结果；来源、暂存与验证边界见[候选下载](../docs/CANDIDATE_DOWNLOAD.md)。

辅助窗 RPC 白名单位于 src/requests.ts，仅开放展示、侧栏、攻略、固定测量及取消类动作。宿主独占 bootstrap。新辅助操作同时验证参数、拒绝路径和实际窗口。Vue 校验成功与错误响应的外层结构，业务数据仍由各领域解析。两个入口的 CSP 在 Vite 构建后注入，模板异常时构建失败。

主进程在初始化及断线恢复前用 src/contracts.ts 校验设置、快照、局内数据、攻略和原生状态。WebSocket 在发送给宿主或进入重放队列前校验主题、载荷和连续序号。未知事件或无效数据触发断开和已有的有限重同步。新增 Go 事件须同步更新主题校验器及真实握手测试。校验聚焦宿主使用的字段，玩家战绩、攻略正文等嵌套业务内容由领域层负责。
