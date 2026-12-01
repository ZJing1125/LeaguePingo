# 第三方资源

## Riot 游戏素材（Data Dragon 16.20.1）

游戏内图片（英雄原画、符文图标、段位徽章、召唤师峡谷小地图、雪碧图）来自 Riot Games Data Dragon 16.20.1，权利属于 Riot Games，不作为 LeaguePingo 原创内容授权。

仓库里**不保存**这些图片文件，只保存 11 个清单 JSON（`frontend/src/assets/game/` 下的 5 个 `manifest.json`、`catalog.json`、`match-augments.json`、`match-augments-sources.json`、`rune-names.json`、`shards/config.json`、`analysis/runes.json`），每个清单记录图片的来源 URL、字节数与 SHA-256。构建前由 `scripts/download-game-images.mjs` 按清单从 Data Dragon 下载并校验 SHA-256（不匹配即失败）；下载的图片随构建产物打包，程序运行与对局中不访问 CDN。共 449 张图，约 49 MB：

| 类别 | 数量 | 来源 | 清单 |
| --- | --- | --- | --- |
| 英雄载入原画 | 173 张 | `ddragon.leagueoflegends.com/cdn/img/champion/loading/{英文名}_0.jpg` | `frontend/src/assets/game/portraits/manifest.json` |
| 英雄横版原画 | 173 张 | `ddragon.leagueoflegends.com/cdn/img/champion/splash/{英文名}_0.jpg` | `frontend/src/assets/game/splashes/manifest.json` |
| 符文树与小地图 | 68 张 | Data Dragon `/cdn/16.20.1/data/zh_CN/runesReforged.json`、`/cdn/img/{icon}`、`/cdn/16.20.1/img/map/map11.png` | `frontend/src/assets/game/analysis/manifest.json` |
| 段位徽章 | 10 张 | Riot 开发者文档链接的 `ranked-emblems-latest.zip` | `frontend/src/assets/game/ranks/manifest.json` |
| 雪碧图 | 16 张 | Data Dragon `/cdn/16.20.1/img/sprite/{图名}` | `frontend/src/assets/game/catalog.json` |
| 属性碎片图标 | 9 张 | Data Dragon `/cdn/img/perk-images/StatMods/{图名}` | `frontend/src/assets/game/shards/manifest.json` |

清单维护脚本（只用于更新清单，不进入正常构建与运行）：`scripts/sync-game-assets.mjs`、`scripts/sync-analysis-assets.py`、`scripts/sync-champion-portraits.mjs`、`scripts/sync-ui-assets.py`、`scripts/sync-rune-metadata.mjs`。

游戏中文名称、英雄/装备/召唤师技能图标及符文名称来自 Data Dragon `16.20.1`，仅作游戏资料识别。发布产物打包这些素材的政策评估见 `docs/RIOT_ASSET_PACKAGING.md`。

### Riot 根证书测试夹具（S9）

测试夹具保存 Riot 官方公开 Game Client 根证书 PEM 内容（Git 归一化行尾，DER 内容固定），来源 `https://static.developer.riotgames.com/docs/lol/riotgames.pem`，获取日期 2026-11-04；DER SHA-256 及使用边界见 `docs/LCU_TLS.md`。只由测试程序嵌入作候选核验，产品未嵌入/安装它，不表示 Riot 或腾讯已保证 LCU 兼容，也不替代整体授权审阅。

## 开源依赖

依赖的完整清单与许可证结论见 `docs/DEPENDENCY_LICENSES.md`（O1 依赖许可证报告）：Go 实际引入的 10 个第三方模块全部是宽松许可证（MIT / ISC / BSD）；npm 前端 76 个包、官网 268 个包，直接依赖全部是 MIT / Apache-2.0 / ISC；仅有的两组弱 copyleft 依赖（MPL-2.0 的 lightningcss、LGPL-3.0 的 sharp libvips）只是构建时工具，不随发布产物分发。

组件预览使用独立的 Histoire / Vue / Vite 开发工具链，版本与完整依赖树见 `frontend/preview/package-lock.json`，适用各依赖自身许可证。预览工具及合成样例不进入产品运行时。本批外部仓库仅作工程与设计参考，未复制同类助手源码；参考与采用范围见 `docs/FRONTEND_GUIDE.md`。

LeaguePingo 是独立原型，不由 Riot Games 或腾讯赞助或认可。游戏名称、图标及相关素材权利属于其权利人。正式发布前需复核 Riot Games Legal Jibber Jabber、适用开发者政策及腾讯国服相关条款；本文件不等同于获得商业分发许可。
