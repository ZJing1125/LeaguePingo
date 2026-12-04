# Electron 目录候选包

当前提供 Windows amd64 的受管目录包构建与离线启动验证，作为 P4 安装/更新前置工作。默认程序、NSIS 安装器、Release、COS 与官网下载仍走既有 Wails 链路。本入口不生成安装器、不上传候选、不切换用户程序，也不登记游戏验收。

## 构建与审计

在已有锁定 Electron Windows 运行时和完整开发工具的 Windows amd64 主机，先对同一干净提交执行 `bash scripts/build.sh`，再运行：

```bash
npm --prefix electron run package:candidate
node electron/scripts/smoke.cjs --packaged "artifacts/electron-candidate/$(git rev-parse HEAD)"
```

构建拒绝非 Windows/amd64、额外参数、脏工作树、未通过当前提交受管 Windows 构建的程序、已有输出和并行打包。目录为 `artifacts/electron-candidate/<完整提交>/`；失败产物保留供调查，不自动覆盖、删除或晋升。此目录和现有 `bin/artifacts.json` 分开管理，不伪装成通过游戏验收的交付物。

`electron-builder` 固定 26.18.0，只执行 `dir` 目标，运行时使用已安装的 Electron 45.5.0，不请求 NSIS、签名证书或系统工具。暂不编辑/签名宿主 EXE，因此仍可能显示上游 Electron 图标/文件资源；这是内部目录候选，不作为品牌安装包交付。锁文件对 tar 和 minimatch 指定已修复版本，保留旧版 minimatch 的调用约定；不运行 audit fix --force。后续更新须复核真实目录打包兼容性与依赖审计。

ASAR 输入通过新建暂存目录收窄为八个生产宿主模块、Vue 双入口及静态资源和锁定 `ws` 运行依赖。测试、smoke 辅助模块、源码、source map、协作文档和本机配置不进入暂存目录；资源树不允许符号链接。`leaguepingo-core.exe` 以 `windowsgui` 子系统编译，作为唯一自有外部资源直接放在安装资源目录，禁止向临时目录解压执行。

`CANDIDATE.json` 记录完整提交、版本、构建时间、工具版本、ASAR 每个源文件及目录包每个文件的 SHA-256 和字节数。审计检查文件集合、实际内容、缺失/额外文件、ASAR link/unpacked 项和固定生产文件白名单。该清单提供本机构建完整性核对，不是代码签名或第三方可信发布证明。

源码入口和目录包都从同一 VERSION 注入 Sidecar 元数据；打包启动必须从 `process.resourcesPath` 读取 Sidecar，不能回退 LP_CORE_PATH 或开发工作树。设置继续用 Electron 独立 core 目录，不导入旧 Wails 自动化开关。

## 验证和未完成项

通用 Node 测试创建真实 ASAR，覆盖意外文件、内容修改、重复暂存、缺少核心、私有文档、符号链接及错误验收标记；Linux 构建入口明确拒绝，不冒称 Windows 打包通过。

Windows CI 在同提交完整构建和源码原生烟测之后生成目录包，再启动实际包内 EXE。离线模式禁用游戏发现和输入钩子、使用独立配置；检查 `app.isPackaged`、sandbox、双入口、IPC 白名单、包内 Sidecar 的精确提交/版本/时间、关闭到托盘及旧更新器继续不可用。测试故意设置一个不存在的 LP_CORE_PATH，成功说明没有依赖开发 Sidecar 路径。该自动化不验证真实客户端或 G1–G4。

尚未完成：Electron NSIS 安装/卸载与已有程序保护、品牌资源和证书签名、blockmap/更新清单与差异下载校验、旧配置显式迁移、候选保留清理与独立上传规则、P4 默认构建切换及 G1–G4。目录包通过不能将整个 P4 标为完成，不能称已提供增量更新或保证增量体积。
