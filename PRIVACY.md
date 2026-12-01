# 隐私说明

LeaguePingo 是本地桌面助手，不设账号、不遥测、不向开发者上传数据。本文件只写代码里已核实的行为；未核实的内容列在文末“待确认”。

## 本地存储（Windows `%APPDATA%\LeaguePingo`）

| 文件 | 内容 | 说明 |
| --- | --- | --- |
| `settings.json` | 开关、延迟、快捷键、窗口位置等设置 | 无身份信息 |
| `history-cache.json` | 去身份化战绩摘要（schema 3，上限 8 MiB、64 个身份、每人 50 页） | 阵容姓名已移除；不含 PUUID、Riot ID、授权、原始响应 |
| `history-cache.json.key` | 本地 32 字节随机密钥 | 只用于战绩缓存的 HMAC-SHA256 索引；密钥丢失则旧缓存丢弃重建 |
| `guide-cache/` | OP.GG 公开攻略缓存（128 条，保留 7 天） | 只含公开攻略内容，无玩家标识 |
| `diagnostics/` | 用户显式导出的诊断文件 | 见下 |

## 对外请求

### 腾讯 SGP（战绩与段位）

战绩请求发往 `https://<平台>-sgp.lol.qq.com:21019`（平台取自当前客户端大区），路径为 `/match-history-query/v1/products/lol/player/<PUUID>/SUMMARY`，参数只有分页（`startIndex`、`count`）与队列标签（`tag=q_<队列号>`）。授权来自当前英雄联盟客户端会话（league-session）。除 PUUID 与队列/分页参数外，不发送召唤师名、聊天内容或客户端鉴权 token。

### OP.GG（英雄攻略）

攻略请求发往 `https://mcp-api.op.gg/mcp`（JSON-RPC）。只发公开对局参数：模式、英雄 ID、分路、对位英雄 ID、补丁版本。不发玩家身份、房间、比赛或客户端授权。

### 更新检查

更新检查只发无正文的 GET 请求，请求头只有 `Accept: application/json` 与 `User-Agent: LeaguePingo-UpdateCheck/2`，不带任何身份信息。来源固定为 `lolpingo.top` / `zjing1125.github.io` 的 `downloads.json` 与 GitHub Releases 公开 API；用户主动下载更新时才请求安装包地址（上海 COS 镜像优先，GitHub Releases 回退），下载前校验 SHA-256。

## 客户端鉴权

英雄联盟客户端鉴权 token（`--remoting-auth-token`）只从本机客户端进程参数读入内存，用于与本机客户端通信；不写磁盘、不记日志、不进诊断文件、不随错误返回。生产传输的证书校验状态见 `docs/LCU_TLS.md`（S9 准备中）。

## 诊断导出

诊断报告只在用户于设置页显式导出时生成，写到 `%APPDATA%\LeaguePingo\diagnostics\leaguepingo-*.json`，不自动生成、不自动上传、不自动轮转；删除需手动操作。报告只含固定错误码计数、生成时间、应用版本信息、性能聚合与窗口伴侣诊断，不含玩家快照、原始错误原文、进程路径或凭据。

## 选人简报

选人简报默认关闭。开启后，简报文本只在当前对局选人阶段发送到游戏聊天（同队可见），正文、聊天室 ID 与身份不落盘、不进诊断。

## 待确认

- 腾讯 SGP 其余通道（段位、详情、组队）的请求参数未逐项核对；已核对的只有战绩 SUMMARY 通道（见上）。
