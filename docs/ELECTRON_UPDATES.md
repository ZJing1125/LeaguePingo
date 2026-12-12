# Electron 内部更新链路

当前代码包含内部NSIS/blockmap、完整性/方向预检，以及BUG-0186的独立Go受限下载/重建模块（尚未接入产品或公共通道）。安装器仍拒绝覆盖已有候选，四个产品更新入口保持不可用；默认 Wails 更新器和六附件发布流程不改变。不能把本页能力称为自动更新已完成。

## 已实现范围

锁定 electron-builder 使用普通 `differentialPackage:true`、7z 和现有 installTimeDecodable，不使用新 store-asar 模式或未通过的 ZIP 路径。builder 为实际安装器生成 `leaguepingo-candidate-setup.exe.blockmap`，不下载新工具或增加产品运行依赖。

`INSTALLER.json` 协议2绑定目录回执、安装器与 blockmap。独立解析 gzip 的 blockmap-v2，严格核对单文件/offset=0、大小/块数预算、每块 BLAKE2b-144 与总覆盖字节；不能只比较两份相互引用的回执哈希。安装器限 512 MiB，图压缩限 4 MiB、解压限 8 MiB、最多70000块，每块最多32768字节。当前格式由锁定 builder 生成，未来格式升级须单独实现，未知格式拒绝。

`installer/CANDIDATE-UPDATE.json` 为独立 `electron-internal-update-candidate` 类型，固定 internal/windows-amd64，包含完整源码提交/版本、目录及安装回执SHA-256，以及安装器/图的精确大小、SHA-256、SHA-512。没有公共URL、凭据或“已签名/已验收/支持升级”的乐观声明。它与图一起进入成功安装/卸载后的工作区封存；collab和工具源码不进安装器。

## 显式比较

两份均按新流程完成本机原生安装/卸载并封存后，在仓库运行：

```bash
npm --prefix electron run updates:inspect -- --from <旧候选40位提交> --to <新候选40位提交>
```

共享工作区操作锁，固定 artifacts/electron-candidate，不支持根目录、force、远程清单或 download/apply。先核对完整工作区集合/哈希、真实 Git 祖先方向及版本不降级，再独立核验两份内部清单和块图。旧版无内部清单的候选仍保留，不伪造图来接管。

输出安装器总量、可复用字节、待取字节、图大小和合并抓取范围数；只计算，不打开网络、不写下载缓存、不执行安装器。待取字节不包含blockmap/清单/HTTP开销；不能把某次内部字节复用量当作实际大陆下载速度或更新节省承诺。真实安装器的压缩变化也可能导致复用较少。

合成测试使用锁定 builder 实际生成两份块图，再用旧块与目标抓取范围重建完整新文件，核对全字节与SHA-256/SHA-512；另覆盖损坏图/压缩炸弹/伪造块、串型清单、公共URL注入、源码倒退和版本降级。Windows实际NSIS与完整CI单独记证据，不拿合成文件当真实差分安装测试。

## 仍待实现

- 独立公开Electron通道、认证清单与主机来源配置、产品显式下载入口；通用HTTPS/禁重定向/预算/受限回退已编码，实际CDN与公开发布未验证。不能读取默认Wails清单作为Electron更新。
- 已安装候选的可靠覆盖替换、配置保护、失败回滚和中断恢复，以及已发布跨版本的差分下载/重建与安装闭环验收。
- 发布者代码签名/信任、产品内更新状态及交互、跨版本与干净Windows机器验证。
- 公开上传、默认交付切换与main合并仍按原约定后置；现有内部候选不发布。当前没有待维护者立即选择的新通道或收费方案。


独立Go下载与真实NSIS回环探针的当前实现/限制见[CANDIDATE_DOWNLOAD](CANDIDATE_DOWNLOAD.md)。
