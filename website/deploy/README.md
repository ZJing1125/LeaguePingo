# 下载分发

官网继续由 GitHub Pages 托管。安装包、免安装版、构建说明、校验清单、使用说明和 SBOM 共六个附件通过上海 COS 默认 HTTPS 域名分发。GitHub Release 保留同版本备用下载。

发布目录为 `https://<桶名>.cos.ap-shanghai.myqcloud.com/dev/<Release 标签>/`，文件名与 Release 一致。测试目录 `dev/v0.0.0-test/` 独立保留。实际桶名见 `website/scripts/cos.mjs` 的 bucket 配置，不要把真实桶名写进文档。

1. 在 COS 为发布前缀配置匿名读取对象的权限。桶的写权限只授予发布身份。
2. 当前主仓库由外部同步服务将 Release 附件送入 COS。官网先在共享的 20 分钟窗口内等待对象出现并校验；源码注释记录上海服务约五分钟轮询。先核对 Actions、COS 对象和官网清单，不默认要求维护者手动上传。
3. 可选自动上传。在 GitHub 仓库 Settings → Secrets and variables → Actions → Secrets 添加 `COS_SECRET_ID`、`COS_SECRET_KEY`，来自仅对该桶 `dev/*` 有 `cos:PutObject` 权限的 CAM 子账号，并在 Variables 添加 `COS_AUTO_UPLOAD=true`。密钥在该选项开启后传给可信 dev 上传步骤。
4. 官网工作流先按原流程核验 Release，再核对每个源文件的大小、SHA-256。自动上传模式下，缺失对象使用单次 PUT 和 Content-MD5 上传。对默认 HTTPS 地址使用匿名 Range 读取，将返回的大小、单段 ETag 与源文件比对；无法用 ETag 证明一致时，读取完整对象核对 SHA-256。失败可在修复权限或补齐文件后重跑。上一版官网继续提供下载。

外部同步失败时可手动兜底：将该 Release 的六个原始附件 `BUILD-INFO.json`、`SHA256SUMS.txt`、`README.txt`、`leaguepingo-setup.exe`、`leaguepingo.exe`、`sbom.json` 按原名放入 `dev/<Release 标签>/`，再重跑官网任务。不能混入其他版本或漏掉 SBOM；校验完成前继续提供上一版下载。

上传签名由锁定的腾讯云 SDK 生成，经标准输入交给 curl。传输设置连接、总时长和低速超时，签名保留在进程内存中。日志记录文件名和阶段状态，GitHub Secrets 仅传给上传步骤。

2026-11-23 用户选择默认域名的免费上传路径，可接受发布较慢。历史 GitHub runner 曾观测到约 16 KB/s 跨境上传；可选 runner 上传保留单文件 90 分钟、整轮最多四小时的边界。2026-12-02 的 v0.2.0-dev.g5ba39ee9 已由现有同步链路自动完成六文件上传、匿名校验及官网部署，无需人工上传或收费加速。该批证据见 [CI 46818370435](https://github.com/ZJing1125/LeaguePingo/actions/runs/46818370435)；同步服务内部状态未通过 SSH 核验，也不以云机结果代替大陆玩家测速。

预览版按当前 dev 完整 first-parent 提交历史选择最近可达的已发布包，不能按 published_at 选择后发布的旧构建。官网 checkout 必须 fetch-depth=0；历史不完整、元数据/哈希异常时保留旧站，不猜测。清单附带从候选提交开始的最多512条 sourceCommits，供新版应用在国内镜像可用时确认更新方向；此扩展不改变 schemaVersion 或六附件约定。

历史 CI 重跑与当前构建分组；新脚本写标签前和公开草稿前核对 dev。采用历史旧脚本的任务仍可能发布旧 Release，网站的源码顺序选择是另一层保护。历史包保留，不删附件、不改发布时间。如果需要回退功能，在 dev 提交明确回退并产生新构建；不把重跑旧 CI 作为默认入口的回退手段。

在 [下载清单](https://lolpingo.top/downloads.json) 查看实际部署版本与地址。云开发机的下载验证不能代替大陆玩家线路测速。
