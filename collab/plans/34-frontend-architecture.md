# U4 · 全新产品前端架构与视觉重构基准（Greenfield）

2026-12-16 · 对应离线交互原型 [34-frontend-architecture.html](34-frontend-architecture.html) 与离线校验/出图脚本 [34-frontend-architecture.mjs](34-frontend-architecture.mjs)。承接 [U1 产品盘点](25-u1.md)、[53 接口验收基准](25-u1-checks.md)、[U2 决策对照](32-decisions.md) 与 [U3 局内视野原型](33-hud.html)。

> [!IMPORTANT]
> 本方案为**从零设计的全新桌面与伴侣前端骨架**，不继承旧版四顶栏网页导航、十张套娃方卡（30 圆环）或独立“游戏辅助”整页空卡片。局内 HUD 严格沿用 U3 已选定的 **C 轻字幕（原位 `top: 19%, left: 1.4%` 不动）+ 重点高亮十人快览**，不做位置改动。数据均为离线合成样例，不代表当前分支已完成 Vue 替换。

---

## 1. 核心架构取舍（推倒旧网页模板）

| 旧版结构（废弃） | 新版架构（落地目标） | 解决的玩家真实痛点 |
| --- | --- | --- |
| 顶部 64px 横栏堆砌 12 组控件（4 页签 + 搜索框 + 主题下拉 + 状态点 + 开关） | **左侧 Linear / Arc 式会话工作树（218px）+ `Ctrl+K` 全局命令中心** | 区分“高频工作区切换”“瞬时全局检索”与“低频偏好设置”；释放纵向首屏高度 |
| 手动在“首页”与“对局室”切换；上下两排 10 张高卡 + 30 个圆环，1280×800 下裁切敌方 | **本局舞台（Live Stage）：5v5 左右对位账本 + 右侧非模态原地检视栏（Inspector）** | 同一舞台自动贯穿「选人 → 局内 → 赛后对照」；十人一屏完整对齐；点任意选手右侧即刻展开依据，零黑遮罩弹窗打断 |
| 查他人战绩时若进入选人，旧单页状态易互相争抢 | **左侧「已固定查询」独立会话栈 + 顶部单行柔和提醒条** | 严格落实 U1 冲突推演：玩家查战绩时排进选人，只提示“选人进行中，侧栏已就绪”，绝不强切覆盖当前阅读 |
| 首页巨幅海报 + 左 5 盒 + 右列表 + 点单场弹大模态框 | **我的档案与复盘：左右主从双栏解剖（Master-Detail Split View）** | 左栏紧凑战绩时间流，点选任一场右栏原地即时切换经济走势曲线、关键时间线与十人终局表 |
| 独立“游戏辅助”整页只放两三张开关大卡片 | **左下角常驻状态坞 + Raycast 式轻量自动化浮层（Ambient Popover）** | 显式授权开关随手可控，平时隐形；执行倒计时期间原位展示「跳过/取消本次」 |
| 客户端选人侧栏 5 张厚框卡片内套 3 个小方格，攻略需来回切标签 | **无框极细分割流（Hairline Stream）+ 微进度条 + 底部常驻本英雄主流路线** | 消除框套框视觉噪音；720p 侧栏五名队友免滚动同屏，选人最后 10 秒同屏看清队友五马与本人三件套 |
| 海克斯大乱斗沿用排位页面结构 | **独立「海克斯限时速查」辨认台** | 移除峡谷分路、野怪计时与违规胜率；支持关键词即时过滤梯度、品质、机制短标签与英雄适配场景 |

---

## 2. 统一视觉与动效 Token（与 U3 同源）

全产品消除旧版“紫 + 陶土橙 + 墨绿 + 荧光绿图标”多色板混用，统一收敛至与 C 款黑绿侦察员图标及 U3 相同的冷黑青色阶：

### 色彩层级
- **深色（默认 · Obsidian Mint）**：
  - 背景阶梯：`--canvas: #090c10` → `--rail: #0c1015` → `--surface: #0f141b` → `--elevated: #151c25`
  - 分割线：`--line: rgba(255, 255, 255, 0.065)`（`1px` 极细线取代厚实色块边框），强调边 `--line-strong: rgba(255, 255, 255, 0.13)`
  - 文本阶梯：`--ink: #eef2f6` / `--ink-2: #b9c4cf` / `--muted: #6f7d8c`
- **浅色（Paper Pine）**：
  - 背景阶梯：`--canvas: #f6f7f5` → `--rail: #eff1ee` → `--surface: #ffffff` → `--elevated: #f1f4f1`
  - 主品牌色自动加深至 `--accent: #0c7a5f`，确保正文对比度 `>= 4.5:1`
- **固定语义色（严禁装饰性滥用）**：
  - 我方 / 本人 / 优势 / 品牌焦点：`#85efd4`（浅色 `#0c7a5f`）
  - 敌方 / 主要威胁 / 失利：`#ff9e8a`（浅色 `#c9462c`）
  - 金币 / 资源倒计时：`#ffd98e`（浅色 `#9a6500`）

### 排版与动效红线
- **全量等宽数字**：KDA、胜率、场数、LP、金币差、倒计时统一开启 `font-variant-numeric: tabular-nums`，杜绝刷新跳位。
- **动效分级（遵循 `emil-design-eng` 与 U2 免打扰约束）**：
  - **高频键盘触发（`~` 按住快览、`Ctrl+K` 命令面板、导航切换）**：**`0ms` 零开合动画**，按下首帧必须完整可读，释放即刻隐藏。
  - **指针点击反馈**：仅对 `transform` 与 `opacity` 做合成器过渡，按钮/行点击 `:active` 使用 `transform: scale(0.97)`（`140ms cubic-bezier(0.23, 1, 0.32, 1)`），并尊重 `prefers-reduced-motion: reduce`。
  - **局内窗口禁令**：局内 HUD 与快览窗口继续严禁 `backdrop-filter: blur()`，避免与游戏争抢 DWM 合成资源。

---

## 3. 现有 53 接口与双入口映射（零后端破坏）

前端重构完全复用现有 Go Sidecar / Wails 的 [53 个前端契约](25-u1-checks.md) 与双 HTML 入口（`index.html` 主工作台 + `hud.html` 辅助窗），不手改 `bindings`：

1. **`index.html`（主工作台）**：
   - **左侧会话树 (`WorkspaceRail`)**：消费 `Snapshot`、`CurrentPlayer`、`Info`、`UpdateStatus`；管理激活视图与最多 8 个内存固定查询标签（复用 `usePlayerWorkspace` 的连接/会话代次隔离）。
   - **全局命令面板 (`CommandPalette`, `Ctrl+K`)**：统一调度 `Lookup` / `LookupPlayer`、本局席位快跳、英雄攻略切换与海克斯关键词直达；在途繁忙时沿用单槽可取消等待策略。
   - **本局舞台 (`LiveStageView`)**：按 `Snapshot.stage` 自动编排选人/载入、局内同步、赛后复盘三态；右侧 `SeatInspector` 消费 `Participant`、`PrioritizePlayer`、`SetScoutQueue`、`GuideStatus`、`Review`。
   - **档案与单场解剖 (`PlayerArchiveSplit`)**：左栏消费 `HistoryPage` / `HistoryPageForQueue` / `RefreshHistory`；右栏原地消费 `MatchDetail` + `MatchTimeline`（保持单场点选才按需拉取、切人即停、晚到拒收）。
   - **海克斯辨认台 (`HextechTriageView`)**：复用本地 `match-augments.json` 与来源版本标记，专注限时检索与当前英雄适配。
   - **轻量自动化浮层 (`AutomationPopover`)**：聚合 `AutoAccept*`、`PostGame*`、`AnalysisBrief*`，严格保留草稿/已保存区分、默认关闭及倒计时跳过/取消入口。
2. **`hud.html`（辅助窗，对局中主窗隐藏休眠）**：
   - **赛前态 (`ClientCompanion`)**：无框五人极细分割流 + 底部常驻当前英雄主流路线，消费 `SetSidebarCollapsed`、`SetScoutQueue`、`GuideStatus`。
   - **局内态（U3 原案落地）**：常驻 **C 轻字幕（`top: 19%, left: 1.4%`）** + 按住 **重点高亮十人快览**（沿用 `QuickGate` 冻结帧与 `AuxiliaryReady` / `acknowledgeQuick` 先回执再显示机制，退出交互态按顺序归还游戏焦点）。

---

## 4. 建议分批落地顺序

1. **Batch 1 · Design Tokens 与新主框架壳层**：建立统一 CSS 变量（`Obsidian Mint` / `Paper Pine`），落地左侧会话树 + `Ctrl+K` 命令中心 + 轻量自动化浮层，保持全部既有单元测试与状态隔离门禁通过。
2. **Batch 2 · 本局舞台（5v5 对位账本 + 右侧原地检视栏）与无框选人伴侣**：替换旧 `MatchRoom` 十卡网格与旧 `ClientSidebar` 套娃卡，完成 1280×800 / 880×620 / 320×720 几何回归。
3. **Batch 3 · 左右主从战绩解剖与海克斯限时辨认台**：替换旧 `HomeView` / `PlayerView` 弹窗详情链，验证分页、切号撤回与迟到隔离。
4. **Batch 4 · U3 局内常驻轻字幕与重点高亮快览接入 `hud.html`**：打通 Go 同帧摘要/冻结快照到 Vue 组件，在本机国服训练营与实战复测 G1–G3 焦点、穿透与 P99 帧时间。

---

## 5. 离线预览与效果图生成

- **直接交互预览**：用任意现代浏览器离线打开 `collab/plans/34-frontend-architecture.html`（零外部 CDN 请求；支持点击顶部切换「桌面工作台 / 选人伴侣 / U3 局内联调」、右侧切换深浅主题、按 `Ctrl+K` 呼出命令面板、在 U3 页按住 `Space` 预览快览）。
- **离线自动化校验与导出高清效果图**：
  ```bash
  CHROMIUM_PATH="$BROWSER_EXECUTABLE" node collab/plans/34-frontend-architecture.mjs
  ```
  脚本离线断言零外部请求、零横向溢出、全部交互状态切换正确，并将 7 张 2x 高清效果图输出至受 `.gitignore` 忽略的 `artifacts/design/frontend-architecture/`（遵守根规范第 7 节“不向 Git 提交二进制截图”）。
