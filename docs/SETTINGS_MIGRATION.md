# Electron 候选设置显式迁移

此入口只迁移当前用户的 Wails 设置 v1 到独立 Electron core 配置；不是安装启动钩子、自动合并或公开 Electron 发布。默认 Wails 与四个 Electron 更新入口保持原状。

在 Windows amd64 仓库根目录，使用已配置的 Go：

```bash
go run ./cmd/migrate-settings inspect
go run ./cmd/migrate-settings apply --source-sha256 <inspect返回的64位小写哈希>
```

不接受文件/目录参数、force、全扫或隐式覆盖。源为 Windows Known Folder RoamingAppData 下的 `LeaguePingo/settings.json`，目标为 `leaguepingo-desktop/core/settings.json`；不使用其他机器路径，也不把 APPDATA 环境覆盖当迁移根。Electron 源码和包内宿主显式固定相同 profile，离线烟测继续使用隔离目录。用户自定义启动/开发覆盖目录不由此入口迁移。

`inspect` 只读源与目标状态，不创建目录/锁；输出源 SHA-256、schema、目标是否存在及字段名，不输出路径、具体偏好、账号或原文件内容。`apply` 重新读取来源并核对哈希，已有目标无论内容是否相同均拒绝；不删除用户配置来“重试”。源文件始终不写入。

## 导入范围

- 归一化并导入：简报受众/是否包含本人、接受与排队延迟、快捷键、置顶、按住键、侧栏/预览开关及宽度、攻略开关。
- 强制关闭：自动简报、赛后点赞/流程、自动返回/排队、自动接受、按住快览。不会因旧设置开启客户端写动作；后续由用户在候选中重新选择。
- 主窗与浮窗尺寸/坐标重置为当前默认，避免将旧 DPI/屏幕位置带入新窗口模型。
- 不复制历史战绩、攻略缓存、鉴权/身份、WebView localStorage 或未知字段。主题等 WebView 偏好不在此设置文件内，也不宣称已迁移。

源限 64 KiB、明确 schema=1、现有字段及类型，拒绝重复字段（含嵌套）、未知/大小写别名和损坏内容；使用与 Store.Open 相同的 Normalize 校验器。未知/未来格式保留，不猜测转换。

## 并发与失败

Sidecar 从读取配置前到完全退出持有 `.profile.lock`；迁移 apply 使用同一锁。Windows 对配置祖先目录持防改名句柄，租约文件独占且须为空；运行中的候选、链接/重解析点、非空未知锁均拒绝。不终止进程、不提权、不删除陈旧锁；空锁在退出后可重新获取。

完整配置先写入同目录临时文件并 fsync/close，再通过 hard-link 的仅新建语义发布 `settings.json`；目标若被并发创建或文件系统不支持 hard-link，明确失败，不回退到覆盖 rename。保留源与已有目标；失败可能留下新建目录、空租约或因物理I/O无法移除的自建临时文件，不递归回收。无需文件系统事务即可保证目标不被此入口覆盖；不宣称防御同用户恶意进程的任意文件替换。

自动化覆盖实际临时目录的预览只读、归一化、动作关闭、源哈希变化、已有/并发目标保护、租约互斥与重新获取；Windows 另测目录改名/junction 拒绝和 NTFS 发布。Linux 逻辑与 Windows 原生结果分别记录。已有候选的偏好合并、首启导入 UI、跨账号/多客户端选择仍待后续，不把开发命令当完整迁移体验。
