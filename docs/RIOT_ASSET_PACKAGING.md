# Riot 素材打包政策评估（O2）

评估日期：2026-12-01。结论先说：**当前做法（构建时从 Data Dragon 下载图片、打进发布产物）在 Riot 政策下处于灰色地带，不是明确合规；建议接受残余风险并补齐 §6 原文声明，不为此改打包行为。** 本文件是工程评估，不是法律建议。

## 1. 事实：现在到底打包了什么

- 构建时 `scripts/download-game-images.mjs` 从 Riot Data Dragon（`ddragon.leagueoflegends.com`）下载 449 张图（精灵图、英雄载入原画、原画、段位框、符文、地图），按 manifest 的 URL + SHA-256 校验；段位徽标另从 `static.developer.riotgames.com` 的 ranked-emblems ZIP 解出。
- 图片不在仓库里（O2 工作树与历史清理已完成），但构建产物会把它们打进 `frontend/dist`，再随 Wails 嵌进 `leaguepingo.exe` / `leaguepingo-setup.exe` 一起分发。
- 分发渠道：GitHub Releases 预发布（免费下载）+ 官网（GitHub Pages）链接到上海 COS 的同版本文件。不上架 Apple Store / Google Play，不收费、不设 paywall、不众筹。
- 免责声明已有三处（README、应用内设置页、官网页脚），措辞是“独立开发的本地助手，与 Riot Games、腾讯或 OP.GG 无隶属关系”。

## 2. Riot 政策原文（Legal Jibber Jabber，2018-08，riotgames.com/en/legal）

- §1：Riot 授予个人、非独占、不可转让、可撤销的有限许可，允许在**免费、非商业的社区项目**中使用、展示 Riot IP 及创作衍生作品；Riot 可随时以任何理由收回。
- §2：禁止商业项目（众筹、涉及商业实体、paywall），三个例外均不适用本项目（无广告收入、无直播打赏、无 Riot API key）。
- §3：**“We prohibit the use of our IP in games or apps.”** 不允许把 IP 的任何部分（角色外观、技能、地图、图标、物品等）用在游戏或应用里；随后一句澄清的重点是不允许上架 Apple Store / Google Play（除非有书面许可或有效 Riot API key 且遵守 API 条款）。
- §5：未获书面许可不得使用 Riot 的 logo 或商标。
- §6：对外分享项目时须**醒目地**附上这句声明：“[项目名] was created under Riot Games' "Legal Jibber Jabber" policy using assets owned by Riot Games. Riot Games does not endorse or sponsor this project.”

## 3. 分析

- **§3 有两种读法。** 严格按第一句字面读，任何应用内使用 Riot 美术（包括本项目这种桌面助手）都被禁止；按澄清句读，禁令的操作重心是应用商店上架，而本项目是 Windows 桌面程序、走 GitHub Releases 与自有官网分发，不进商店。哪种读法为准，政策文本本身没有定论。
- **Data Dragon 不能当作授权。** Data Dragon 是 Riot 面向社区开发者提供的公开数据服务，从它下载不改变图片的权利归属；构建时下载（而非提交进仓库）只解决“源码仓库是否分发素材”的问题，不解决“发布产物是否展示素材”的问题。
- **改成运行时下载同样不解决问题。** Akari 等同类工具在运行时拉取图片，那只是换了分发载体，应用内展示 Riot 美术这一事实不变，§3 的问题原样存在。唯一能彻底消除 §3 风险的做法是不展示 Riot 美术（只用文字/占位 UI），那会直接砍掉五马分析等核心界面的可读性，产品上不可接受。
- **先例只是执行层面的参考，不是授权。** League Akari（约 4.9k stars，MIT）同样在界面内展示英雄美术且未被叫停；OP.GG、Blitz 等商业工具则走 Riot API 许可。先例说明 Riot 目前对免费社区助手采取容忍姿态，但 §1 明确写了 Riot 可随时收回许可——容忍不等于权利。
- **腾讯国服还有一层未核实。** Riot 的政策是全球政策；本项目面向腾讯运营的国服客户端，腾讯对第三方工具的客户端相关条款是另一层约束，本次未从腾讯官方来源核实到结论，列为待查项，不做判断。
- **现有声明与 §6 要求有差距。** 三处声明都只说了“无隶属关系”，没有采用 §6 要求的原文格式（“was created under Riot Games' "Legal Jibber Jabber" policy using assets owned by Riot Games”）。这是本次评估发现的最具体、最便宜的合规缺口。

## 4. 建议

1. **接受残余风险，继续当前打包行为。** 免费、非商业、不上架商店、构建时下载、不进仓库——在现有姿态下，§3 风险是真实存在但有限的；Riot 的常规处理是先发下架要求而非直接追责。不要为此把图片改成运行时下载（不解决问题），也不要去掉图片（伤产品）。
2. **补齐 §6 原文声明（建议尽快做，不在本次 O2 范围内改代码）。** 在 README、官网页脚、应用内关于页三处，把现有声明改成或追加 §6 要求的英文原文格式，明确写出是按 "Legal Jibber Jabber" 政策使用 Riot 拥有的素材。这一步零成本，且是政策明文要求的。
3. **保持红线不变。** 不收费、不设 paywall、不众筹、不接广告、不把项目做成商业实体、不上架应用商店；一旦未来有商业化或上架计划，必须先取得 Riot 书面许可再动手。
4. **腾讯国服条款单独核查。** 在与腾讯相关的合规结论出来前，不要对外宣称“国服合规已确认”。

## 5. 与 O2 其他工作的关系

- 仓库与历史清理（O2 核心）已完成，与本评估无关。
- 官网截图已换成中性占位图（同批 O2），官网不再展示 Riot 美术，只剩应用内展示。
- `THIRD_PARTY_NOTICES.md:15` 已写明“正式发布前需复核 Riot Games Legal Jibber Jabber、适用开发者政策及腾讯国服相关条款；本文件不等同于获得商业分发许可”——与本评估结论一致，无需改动。
