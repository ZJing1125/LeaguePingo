# LeaguePingo

[English version](README_EN.md)

> 独立开发的本地助手，与 Riot Games、腾讯或 OP.GG 无隶属关系。产品画面使用演示数据。
>
> LeaguePingo was created under Riot Games' "Legal Jibber Jabber" policy using assets owned by Riot Games. Riot Games does not endorse or sponsor this project.

LeaguePingo 是面向《英雄联盟》腾讯国服的本地桌面助手，帮你在选人、加载和对局间隙快速了解双方战绩、段位与英雄熟练度。目标平台为 **Windows amd64**，用 Go、Wails 3 与 Vue 3 构建。

## 下载安装

从官网 [lolpingo.top](https://lolpingo.top) 或 [GitHub Releases](https://github.com/ZJing1125/LeaguePingo/releases) 下载最新测试版。展开最新版本的 **Assets**：

- `leaguepingo.exe`：下载后直接运行，无需安装。
- `leaguepingo-setup.exe`：安装器版本，按提示安装。

每次 dev 更新通过完整 CI 后都会自动发布新测试版。无需在游戏电脑上构建。[完整下载说明](docs/CLOUD_BUILDS.md)。

## 功能一览

- **玩家概览与战绩**：单双排/灵活排位段位、近期表现、常用英雄、熟练度、模式筛选、分页和双方详情。
- **对局辅助**：客户端外侧栏、加载/局内快览、当前资料与上一局复盘。按住 `~` 临时查看，也可用 `Ctrl+Shift+P` 或主窗/托盘手动切换。
- **英雄攻略**：海克斯大乱斗强化/出装，以及其他已支持模式的公共攻略（[来源与范围](docs/HERO_GUIDES.md)）。组队标记只使用来源实际返回的字段。
- **可选自动化**：自动接受、跳过点赞、返回房间及排队均默认关闭，在“游戏辅助”中独立设置或一键停用（[行为边界](docs/POST_GAME.md)）。

启动腾讯国服客户端并完成登录，保持助手运行即可等待连接。首次未连接时首页提供三步指引。关闭主窗后驻留托盘，退出使用托盘菜单。

## 截图

以下为界面示意（占位图），实际界面以当前版本为准：

![战绩总览](website/public/media/overview.webp)
![选人阶段玩家资料侧栏](website/public/media/pregame.webp)
![局内快览](website/public/media/ingame.webp)
![赛后复盘](website/public/media/review.webp)
![海克斯大乱斗强化攻略](website/public/media/mayhem.webp)

## 限制与说明

- 产品仍在开发中，国服实机联调正在进行（[验收记录](docs/internal/ACCEPTANCE.md)）。
- 不注入游戏、不读游戏内存、不模拟点击；不遥测、不上传诊断数据。战绩摘要只保存在本机，授权与原始身份不落盘。
- 自动化动作全部默认关闭，不会替你接受对局、选择英雄或投票。

## 构建

想参与开发，先读 [AGENTS.md](AGENTS.md) 与[当前主机约定](docs/ENVIRONMENTS.md)，再按[安装说明](docs/INSTALLATION.md)配置环境。Windows 完整构建需要 Go 1.26.12+、Node 22+ 与锁定的 Wails CLI：

```bash
# Windows amd64：完整验证、构建及本机产物审计
bash scripts/build.sh
# Linux/macOS 开发：显式通用子集，不生成 Windows 产品
bash scripts/verify.sh portable
```

工程结构见[工程结构](docs/PROJECT_STRUCTURE.md)，架构见[架构](docs/ARCHITECTURE.md)，测试入口见[测试入口](docs/TESTING.md)。贡献方式见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 许可证、隐私与安全

本项目采用 [MIT 许可证](LICENSE)。隐私说明见 [PRIVACY.md](PRIVACY.md)，第三方资源声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。发现安全问题请通过 GitHub 私下报告，见 [SECURITY.md](SECURITY.md)。
