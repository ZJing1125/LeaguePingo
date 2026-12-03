# Windows 权限状态：当前实现

仅用于 Electron/Go Sidecar 候选。`bootstrap.host.frame.access` 与内部 `window.frame` 提供助手自身、已核验客户端、已核验游戏的提权状态：`unknown`、`standard`、`elevated`。standard 表示 TokenElevation 未提权，不推断账号所属用户组。

采集使用 `PROCESS_QUERY_LIMITED_INFORMATION`、`TOKEN_QUERY` 和 `GetTokenInformation(TokenElevation)`，只读 Windows 提权字段，不读取进程内存、启动参数、LCU 鉴权或登录资料。句柄在查询结束关闭。无法打开进程/令牌、长度异常或目标缺失都返回 unknown，不能当作普通权限。

同一角色、PID 与窗口的查询缓存五秒；进程/窗口改变立即失效，失败也缓存，避免每帧反复失败。缓存仅保留自身/客户端/游戏三个槽位，不把 PID、窗口句柄或系统错误输出到诊断 DTO。角色丢失立即显示 unknown，不沿用旧冲突。

已有窗口捕获循环只在客户端活动阶段运行，空闲不扫描。游戏在前台时复用已经核验的窗口；游戏阶段 Alt+Tab 后最多五秒枚举一次游戏窗口，缓存内先检查窗口/PID。没有游戏阶段信息时不新增后台游戏枚举；最小化/不可见、受保护进程等可能返回 unknown。权限查询不进入按键钩子回调。

`elevationMismatch=true` 仅说明助手未提权而已观测的客户端/游戏已提权。它不是热键必然失败的证明，也不能证明相同提权状态必然可用。UIPI、UIAccess、游戏模式与实际输入投递仍需 G3 实测。

当前只完成后端状态与 TypeScript 契约。没有接诊断面板、主动 UAC 入口或应用重启；未知状态不触发提权。独占全屏识别、Win11 Snap 和实际 WeGame 权限矩阵仍未完成，不据此将 P2 或 G1–G3 标为已验收。

客户端侧栏已按当前LCU私有身份绑定；游戏侧新增GameBinding复核进程树和目标版本，权限缓存也包含相应创建身份。失败不按同名窗口猜选。见 [HOST_CLIENT_BINDING.md](HOST_CLIENT_BINDING.md) 和 [HOST_GAME_BINDING.md](HOST_GAME_BINDING.md)。客户端切换入口与真实WeGame覆盖仍未完成，不能宣称多开权限适配全部完成；缓存不替代未来UAC执行前的核验。

自动化：通用测试验证查询限流、缓存失效、并发合并、失败不变成标准权限及目标丢失；Windows 专用测试只读取测试进程自身令牌并验证无效进程返回 unknown。Linux 交叉编译不等于已执行 Windows 原生用例，具体 CI 结果另记。
