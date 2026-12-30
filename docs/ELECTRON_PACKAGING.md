# Electron 目录候选包

当前提供 Windows amd64 的受管目录包构建与离线启动验证，作为 P4 安装/更新前置工作。默认程序、NSIS 安装器、Release、COS 与官网下载仍走既有 Wails 链路。本入口不生成安装器、不上传候选、不切换用户程序，也不登记游戏验收。

## 构建与审计

在已有锁定 Electron Windows 运行时和完整开发工具的 Windows amd64 主机，先对同一干净提交执行 `bash scripts/build.sh`，再运行：

```bash
npm --prefix electron run package:candidate
node electron/scripts/smoke.cjs --packaged "artifacts/electron-candidate/$(git rev-parse HEAD)"
```

构建拒绝非 Windows/amd64、额外参数、脏工作树、未通过当前提交受管 Windows 构建的程序、已有输出和并行打包。目录为 `artifacts/electron-candidate/<完整提交>/`；失败产物保留供调查，不自动覆盖、删除或晋升。此目录和现有 `bin/artifacts.json` 分开管理，不伪装成通过游戏验收的交付物。

`electron-builder` 固定 26.18.0，只执行 `dir` 目标，运行时使用已安装的 Electron 45.5.0，不请求 NSIS、签名证书或系统工具。主EXE品牌资源由锁定builder内置JS编辑器写入，明确关闭签名（见BUG-0180）；目录包供验证，官网独立体验版另经安装验收流程和明确发布授权。锁文件对 tar 和 minimatch 指定已修复版本，保留旧版 minimatch 的调用约定；不运行 audit fix --force。后续更新须复核真实目录打包兼容性与依赖审计。

ASAR 输入通过新建暂存目录收窄为八个生产宿主模块、Vue 双入口及静态资源和锁定 `ws` 运行依赖。测试、smoke 辅助模块、源码、source map、协作文档和本机配置不进入暂存目录；资源树不允许符号链接。`leaguepingo-core.exe` 以 `windowsgui` 子系统编译，作为唯一自有外部资源直接放在安装资源目录，禁止向临时目录解压执行。

`CANDIDATE.json` 记录完整提交、版本、构建时间、工具版本、ASAR 每个源文件及目录包每个文件的 SHA-256 和字节数。审计检查文件集合、实际内容、缺失/额外文件、ASAR link/unpacked 项和固定生产文件白名单。该清单提供本机构建完整性核对，不是代码签名或第三方可信发布证明。

源码入口和目录包都从同一 VERSION 注入 Sidecar 元数据；打包启动必须从 `process.resourcesPath` 读取 Sidecar，不能回退 LP_CORE_PATH 或开发工作树。设置继续用 Electron 独立 core 目录，不导入旧 Wails 自动化开关。

## 验证和未完成项

通用 Node 测试创建真实 ASAR，覆盖意外文件、内容修改、重复暂存、缺少核心、私有文档、符号链接及错误验收标记；Linux 构建入口明确拒绝，不冒称 Windows 打包通过。

Windows CI 在同提交完整构建和源码原生烟测之后生成目录包，再启动实际包内 EXE。离线模式禁用游戏发现和输入钩子、使用独立配置；检查 `app.isPackaged`、sandbox、双入口、IPC 白名单、包内 Sidecar 的精确提交/版本/时间、关闭到托盘及旧更新器继续不可用。测试故意设置一个不存在的 LP_CORE_PATH，成功说明没有依赖开发 Sidecar 路径。该自动化不验证真实客户端或 G1–G4。

当前代码已含候选保留轮转、设置v1显式迁移、内部blockmap/更新清单，见下方专题；本批Windows结果单独记录。尚未完成：首启迁移UI/已有目标合并、可靠覆盖升级/回滚、实际差分下载、证书签名、独立公开通道和P4默认切换；G1–G4按collab分项保留实机缺口。目录包通过不能将整个 P4 标为完成，不能称已提供增量更新或保证增量体积。

## 独立候选 NSIS 安装器（BUG-0178）

目录候选审计通过后，新增 `npm --prefix electron run package:installer` 和 `npm --prefix electron run test:installer`。只支持同一干净提交的 Windows amd64，输出在该候选的 `installer/` 中；已有输出拒绝覆盖，失败证据保留。安装器包装已审计的 `win-unpacked`，结束后再次审计原目录，`INSTALLER.json` 绑定目录清单哈希、安装器字节数/SHA-256、完整提交、版本和工具归档哈希。不会上传该安装器或改变默认下载。

NSIS 工具须显式准备；安装器入口只验证已有工具，不自动安装。Windows CI 的独立 `node electron/scripts/nsis-tools.cjs` 步骤下载 electron-builder 官方 `nsis@1.2.1/nsis-bundle-3.12.tar.gz`，先验证 SHA-256 `56997fdefe25e7928a1a68b4583d08b240b66cf660234053b20131a74cc082f4`，再仅提取 Windows 常规文件、包装器与许可证，逐文件登记复核，拒绝链接与篡改。它是显式 CI 前置步骤，其他主机和产品命令不下载；默认 Wails 的 Chocolatey NSIS 3.13.0 保留。两者工具用途不同，不能混用插件目录。同一步骤还显式准备官方 `7zip@1.0.0/7zip-win-x64.tar.gz`，SHA-256 `be071f15bd6da2f78fe81c6ddef2009b0c4d8a51f36b780cb806c7e6df95e1b3`，仅保留原生EXE和许可证并登记哈希。构建通过环境路径使用原生NSIS编译器和已核验压缩器，避免官方cmd包装器二次解析引号及7zip隐式下载；两套工具缺失或变化均拒绝。此候选不请求签名工具或证书。

安装范围固定当前用户，名称 `LeaguePingo Candidate`、EXE `LeaguePingoCandidate.exe`，独立 appId/GUID、注册表和开始菜单快捷方式。首次默认目录是 `%LOCALAPPDATA%/Programs/leaguepingo-desktop`，不会使用 Wails 的安装目录。没有桌面快捷方式、提权或安装后自启动。安装/卸载图标使用现有 C 款 ICO；宿主EXE也已复用相同ICO并写入候选版本信息（BUG-0180）；系统实际外观仍需实机检查。

当前候选**不支持覆盖升级**。检测到已有候选注册、快捷方式或非空目标目录时停止；检测到候选或核心正在运行时返回 32，不结束进程；无法确认进程状态或安全条件不符返回 33。请正常退出后通过系统卸载，再安装新候选。它不是最终自动更新方案；内部blockmap见BUG-0185，不提供增量更新或体积承诺。载荷采用锁定 electron-builder 默认的7z及其可由安装期解码的压缩参数；此前试验的ZIP安装路径未通过，未作为交付方案。

卸载核验目录身份及精确提交，拒绝目录/受管路径的重解析点，按构建清单逐文件删除后仅移除空目录。额外文件及配置保留，`--delete-app-data` 参数明确拒绝。不会递归清除安装目录或导入/删除旧 Wails 配置。清单和标记用于避免工程误操作，不是抵御本机可写用户的安全边界。

`test:installer` 在带空格的独立目录执行实际静默安装，启动安装后的 Electron/Go 双入口，核验运行中拒绝安装/卸载、非空旧程序目录保护、重复安装拒绝、重解析点拒绝和实际卸载。卸载使用独有外部副本及最终未加引号 `_?=` 参数；先断言受管文件消失和配置/额外文件未变，才清理测试目录，失败保留证据。全程隔离配置、禁用游戏发现与输入钩子。这是 hosted Windows 离线验收，交互安装/UAC、杀软信任、Windows 10 和 G1–G4 仍需各自验证。

本节为安装器边界；最新保留/迁移/内部更新状态分别见CANDIDATE_RETENTION、SETTINGS_MIGRATION和ELECTRON_UPDATES，剩余整体缺口见上方。

依赖审计更新：本批 `npm audit --audit-level=high` 通过，但新增 glob 公告 GHSA-c6wh-w8c3-cv3g 使开发依赖链产生10项 moderate。不能把上批扫描套到当前，也不强制用不兼容的 glob14 覆盖 callback 调用的 glob7；ASAR输入先经本项目白名单复制，当前未使用该公告的 absolute-ignore 选项。依赖升级仍需真实打包回归，当前不宣称零漏洞。


## 安装缓存归属与保留（BUG-0179）

候选没有启用自动更新，成功安装后不保留上游自动复制的安装器。构建将 `APP_INSTALLER_STORE_FILE` 指向 `%LOCALAPPDATA%/LeaguePingoCandidateInstallCache/<完整提交>/installer.exe`。安装检查通过后用原生 `CreateDirectoryW` 独占预留叶目录；已有叶目录（包括空目录）或父/叶重解析点均拒绝。临时标记绑定appId、提交和当前安装器SHA-256，未能创建或记录时停止。

完成阶段重新核验标记及缓存文件SHA-256，只删除本次匹配副本与标记，再移除空目录。额外文件和兄弟目录保留；缺失/改动/归属不符或删除失败返回33并保留证据，不递归清理。早期原型遗留的 `leaguepingo-desktop-updater` 等已有缓存不自动接管或删除。安装回执中的 `installerCache: verified-copy-removed` 代表该构建策略，真实执行结果由原生验收核实，不是用户机器的清理收据。

前置微测使用同一生成策略及固定工具，10个场景实际运行合成NSIS；实际安装另核验未知/链接缓存拒绝、成功后叶目录消失及旧缓存/额外文件哈希不变。夹具先确认缓存命名空间不存在，再创建自有哨兵；断言完成后才删自建内容，不借测试清理伪造安装成功。生产安装允许旧updater缓存存在并保持原状，但测试不会覆盖开发机已有缓存；应在干净Windows CI运行。

协议1仅完成安装副本的归属和成功后保留策略；协议2的显式回收见BUG-0181。完整候选目录轮转另见BUG-0183；独立上传仍后置，配置和未知文件不能纳入自动清理。

## 主EXE品牌资源（BUG-0180）

目录构建使用正式C款ICO和现有CompanyName/版权；候选主程序名称与描述为`LeaguePingo Candidate`。明确`signExecutable:false`，保留builder 26.18.0内置resedit 1.7.2资源编辑，不设置跳过编辑的`signAndEditExecutable:false`。不新增外部资源编辑器、证书发现或下载。只编辑新复制到候选目录的EXE；NSIS仍包装已审计的原字节。

字符串FileVersion为完整VERSION（当前`0.2.0-dev`），固定文件/产品版本及字符串ProductVersion为`0.2.0.0`；buildNumber固定为0，不取环境构建序号。完整Git身份仍由Sidecar构建信息和清单核对。ASAR内author仅复用现有LeaguePingo身份，不包含证书或个人资料。

CANDIDATE记录图标哈希、设计/尺寸、预期字段与版本。目录和安装后审计检查实际PE：十帧主图标原始字节、字段及固定版本、asInvoker manifest和无证书表；品牌输入或PE修改即使重写文件清单也拒绝。包内及安装后离线烟测另用Windows原生FileVersionInfo独立读取版本字段，再保留原双入口/Sidecar启动断言。普通运行不加载构建用resedit或这些检查脚本。

通用测试使用锁定builder真实资源编辑函数和合成PE，覆盖元数据、图标、提权声明与记录篡改；Windows CI才验证真实Electron EXE和原生读取。自动化不证明任务栏、文件管理器图标缓存、真实多屏DPI外观或游戏性能。候选仍未签名、不上传、不接替默认Wails下载。证书签名、覆盖升级/回滚和G1–G4缺口仍保留；轮转、显式迁移与内部更新校验见下方最新专题。

## 已停止安装的缓存维护（BUG-0181）

协议2在预留叶目录后新建空`.install.lock`，用Windows独占读写句柄持有整个安装过程；成功时最后关闭/删除，失败退出时仅由系统释放句柄。标记增加`Protocol=2`，INSTALLER.json绑定`cacheProtocol:2`。协议1缓存不自动迁入或接管。

仅在Windows amd64开发环境显式执行一个完整提交（40位小写十六进制）：

```bash
npm --prefix electron run cache:manage -- inspect <完整提交>
npm --prefix electron run cache:manage -- clean <完整提交> --apply
```

入口固定使用当前用户系统LocalApplicationData及候选缓存命名空间，不接受自定根目录、通配符、全扫、force或远程路径。不会在产品启动、安装、卸载或更新时自动运行，不增加前端方法、后台轮询、提权或进程终止。

inspect也必须短暂取得安装器同一独占锁，释放后不改变文件内容。检查全部祖先与受管路径无重解析点、精确文件集合、协议/候选appId/提交与SHA-256；可处理安装器在生成副本前退出留下的有效标记和空锁。副本与标记保持读写句柄到删除，阻止并发执行/写入。只有clean加--apply才移除匹配副本、标记、锁和空目录，兄弟目录保留。

结果为`absent`、`ready`、`removed`或`preserved`及固定原因码，不输出本机路径、进程信息或文件内容。apply拒绝时进程返回2，非法参数/不支持主机等返回1。锁忙/无法读写、旧协议或无证明的标记、非空锁、哈希变化、额外文件/配置和路径链接全部保留；不扫描旧updater、不修改注册表或安装目标，也不表示失败安装已经回滚。I/O中途失败报告`partial-cleanup`并保留未删除内容，不能宣称文件系统事务。

原生前置测试使用实际NSIS协议生成残留和握手信号，11个回收场景覆盖活动安装锁、退出后回收、无副本、只检查/幂等以及损坏/错归属/旧协议/额外配置/链接等保留；既有10策略场景及完整安装10场景继续执行。夹具预先拒绝已有测试命名空间，先断言真实维护结果再清理自有文件。Linux参数/策略测试不代替Windows验证；真实用户失败安装恢复、交互安装、G1–G4仍需实机证据。候选轮转、显式配置迁移与内部更新代码见后续专题，覆盖/回滚及公开更新仍待完成。


BUG-0181/0182验证：c1642f7的[CI48854564713](https://github.com/ZJing1125/LeaguePingo/actions/runs/48854564713)全部6任务成功，Windows job150231298699实际执行11个恢复、原10个策略/缓存和10个完整安装场景；Go安全门禁已通过提升到1.26.12修复。此结果是隔离Windows自动化，不证明真实用户失败安装或游戏条件。

## 工作区归属与轮转（BUG-0183）

新候选完整安装验收后封存WORKSPACE.json，包装/NSIS/验证/清理共用操作锁；当前及回退保留项不进入删除队列。仅清理新协议登记且集合/哈希完整的旧工作区，实际Windows句柄保护在用EXE与未知数据；旧版无清单或失败目录继续保留。维护入口和物理I/O失败边界见[CANDIDATE_RETENTION](CANDIDATE_RETENTION.md)。这是开发机保留管理，不是用户安装升级或游戏验收。


BUG-0185起NSIS启用普通differentialPackage:true，生成独立blockmap与internal更新清单，安装回执协议2绑定二者；普通7z/installTimeDecodable和原生安装保护不变。实际逐块核验、已封存候选方向预检与尚未实现的覆盖/回滚见[ELECTRON_UPDATES](ELECTRON_UPDATES.md)，不启用产品更新、不发布候选。
