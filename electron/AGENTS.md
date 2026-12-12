# Electron 宿主与候选包

遵循[根规则](../AGENTS.md)和[宿主说明](README.md)。候选打包同时读[构建规则](../scripts/AGENTS.md)。

- LCU、SGP、2999、统计和缓存留给 Go。主进程管理生命周期、可信 IPC、窗口及托盘。保留隔离、沙箱、导航限制、主 frame 与发送方校验。Sidecar 随父进程退出，写入结果未知时不得盲目重试。
- 对局隐藏主窗，隐藏页有界合并。按住与预览模式纯穿透、不可聚焦。禁止常驻全屏鼠标转发。仅 HUD 仍在前台时允许向已核验游戏归还焦点。按代次拒绝迟到关闭和旧授权。参阅[客户端绑定](../docs/HOST_CLIENT_BINDING.md)、[游戏归属](../docs/HOST_GAME_BINDING.md)、[权限](../docs/HOST_ACCESS.md)、[资源计量](../docs/HOST_RESOURCES.md)。
- 依照[打包规范](../docs/ELECTRON_PACKAGING.md)与[候选保留](../docs/CANDIDATE_RETENTION.md)执行同提交包装、安装验证、封存和回退保护。保护未知目录、旧安装与用户配置。设置仅按[显式迁移](../docs/SETTINGS_MIGRATION.md)处理。
- 更新另读[候选更新](../internal/candidateupdate/AGENTS.md)。运行 npm --prefix electron test，原生变更补 Windows 源码、目录包与安装后验证。
