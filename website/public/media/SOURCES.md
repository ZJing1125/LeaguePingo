# 产品演示素材

2026-12-01（O2 收尾）：官网截图原为 2026-11-17 从前端生产构建采集的产品界面截图，画面中间接包含 Riot 游戏美术，已全部替换为中性占位图（深色渐变 + 文字说明，不含任何游戏美术）。占位图用 Pillow + Noto CJK 生成，尺寸与原图一致，页面引用与布局未变。

| WebP | 占位文字 | 尺寸 |
| --- | --- | --- |
| overview.webp | 产品界面示意 / LeaguePingo · 战绩总览 | 1280×900 |
| pregame.webp | 选人阶段 / 玩家资料侧栏示意 | 320×720 |
| ingame.webp | 局内快览 / 双方玩家资料示意 | 1100×640 |
| review.webp | 赛后复盘 / 双方详情记分板示意 | 1280×900 |
| mayhem.webp | 海克斯大乱斗 / 强化攻略示意 | 1100×640 |

历史记录（已替换的原图来源）：原图为 2026-11-17 从当前前端生产构建采集，匿名合成桥接数据，不连接真实账号；原始 PNG/HTML 与日志保留于忽略的 artifacts/website-capture/。原图与前端测试夹具的对应关系：overview ← player-analysis.cjs analysis-history-dark.png；pregame ← companion-browser.cjs companion-sidebar-ranked.png；ingame ← companion-browser.cjs companion-loading-preview.png；review ← player-analysis.cjs analysis-scoreboard-dark.png；mayhem ← guides.cjs guide-mayhem-overlay.png。仅转码为 WebP，未改动产品显示数值或绘制虚构界面。画面中的玩家及强化条目为功能测试夹具，不代表线上实时数据或当前攻略推荐。品牌与产品内第三方素材归属见仓库 THIRD_PARTY_NOTICES.md。
