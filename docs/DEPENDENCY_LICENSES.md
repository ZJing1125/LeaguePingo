# 依赖许可证报告（O1）

生成日期：2026-12-01。对应 O1 剩余子项“依赖许可证报告”。本项目许可证为 MIT（根目录 LICENSE，`Copyright (c) 2026 ZHANG JING`；`frontend/package.json`、`website/package.json`、`frontend/preview/package.json` 均已声明 `"license": "MIT"`）。

## 结论

- **无 GPL/AGPL、无专有依赖，无需采取行动。** 全部直接依赖均为 MIT / Apache-2.0 / ISC。
- 仅有的两组弱 copyleft 依赖（MPL-2.0 的 lightningcss、LGPL-3.0 的 sharp libvips）**都只是构建时工具，不随发布产物分发**，不触发 copyleft 义务。
- `frontend@0.0.0` 在工具输出里显示 UNLICENSED 是 license-checker 的误报（见 §4.3），不是真实缺口。

## 方法与口径

- Go：`go-licenses v1.6.0`（`go install github.com/google/go-licenses@latest`），Linux 与 Windows 各跑一次（`GOOS=windows go-licenses report ./...`），因为两个平台导入的模块不同。口径是**实际导入的模块集合**，不是 `go.mod` 的全图：`go list -m all` 有 157 个模块（含 Wails 传递需求等未实际导入的模块），本报告只列构建真正导入的 10 个；测试依赖未引入额外模块（`go list -test -deps` 核对过，集合相同）。
- npm：`license-checker`（npx），`frontend/` 76 个包、`website/` 268 个包，均为直接 + 间接依赖。
- 未覆盖：`frontend/preview/`（Histoire 组件工作台，仅开发用、不随产品分发，有独立的 package.json 与 node_modules）本次未扫；如需补扫再加。
- 原始工具输出不在仓库内，存于工作区 `~/workspace/leaguepingo-license-raw/`（`lc-frontend.json`、`lc-website.json`、`go-licenses.csv`、`go-licenses-win.csv`、`go-modules.txt`）。

## 1. Go 依赖（10 个模块，全部宽松）

| 模块 | 版本 | 许可证 | 平台 | 用途 |
| --- | --- | --- | --- | --- |
| github.com/wailsapp/wails/v3 | v3.0.0-beta.29 | MIT | 全平台 | 应用框架 |
| github.com/wailsapp/wails/v3/internal/go-common-file-dialog/cfd | v3.0.0-beta.29 | MIT | Windows | Wails 内部文件对话框 |
| github.com/wailsapp/wails/v3/internal/webview2/webviewloader | v3.0.0-beta.29 | ISC | Windows | Wails 内部 WebView2 加载器 |
| github.com/adrg/xdg | v0.5.3 | MIT | 全平台 | 系统目录 |
| github.com/coder/websocket | v1.8.15 | ISC | 全平台 | WebSocket（OP.GG MCP 等） |
| github.com/go-ole/go-ole | v1.3.0 | MIT | Windows | Windows COM |
| github.com/godbus/dbus/v5 | v5.2.2 | BSD-2-Clause | Linux | D-Bus |
| github.com/mattn/go-colorable | v0.1.14 | MIT | Windows | 终端着色 |
| github.com/mattn/go-isatty | v0.0.20 | MIT | 全平台 | 终端检测 |
| golang.org/x/sys | v0.50.0 | BSD-3-Clause | 全平台 | 系统调用（unix / windows 子包） |

## 2. npm 依赖 — frontend（76 个包）

- 分布：MIT 63、Apache-2.0 5、MPL-2.0 3、BSD-2-Clause 1、BSD-3-Clause 1、ISC 1、CC0-1.0 1、UNLICENSED 1（误报，见 §4.3）。
- 直接依赖（9 个）：@wailsio/runtime 3.0.0-beta.29（MIT）、vue 3.5.46（MIT）、@vitejs/plugin-vue 6.0.11（MIT）、css-tree 3.2.1（MIT）、playwright 1.65.1（Apache-2.0）、typescript 5.9.3（Apache-2.0）、vite 8.4.0（MIT）、vitest 5.1.2（MIT）、vue-tsc 3.3.14（MIT）。
- 需注意的非宽松项：
  - `lightningcss@1.33.0`、`lightningcss-linux-x64-gnu@1.33.0`、`lightningcss-linux-x64-musl@1.33.0`（MPL-2.0）：Vite 的 CSS 处理，**仅构建时使用**，不打包进应用；MPL-2.0 的文件级 copyleft 不影响构建产物。

## 3. npm 依赖 — website（268 个包）

- 分布：MIT 216、Apache-2.0 14、ISC 10、BSD-2-Clause 8、BSD-3-Clause 6、BlueOak-1.0.0 3、MPL-2.0 3、LGPL-3.0-or-later 2、CC0-1.0 2、0BSD 1、Unlicense 1，另有 2 个多许可包（见下）。
- 直接依赖（3 个）：astro 7.4.13（MIT）、cos-nodejs-sdk-v5 3.0.0（ISC）、playwright 1.65.1（Apache-2.0）。
- 需注意的非宽松项：
  - `@img/sharp-libvips-linux-x64@1.3.4`、`@img/sharp-libvips-linuxmusl-x64@1.3.4`（LGPL-3.0-or-later）：Astro 图片处理的原生库，**仅在 CI 构建机上运行**，不进入部署的静态站点；未发生 LGPL 意义上的分发。
  - `@img/sharp-wasm32@0.35.5`（Apache-2.0 AND LGPL-3.0-or-later AND MIT）：三许可并列，可按 Apache-2.0 或 MIT 使用，实际按宽松许可处理。
  - `json-schema@0.4.0`（(AFL-2.1 OR BSD-3-Clause)）：双许可，可按 BSD-3-Clause 使用。
  - `lightningcss@1.33.0` 及两个平台包（MPL-2.0）：与 frontend 同理，仅构建时使用。
  - `common-ancestor-path@2.0.0`、`lru-cache@11.5.3`、`sax@1.6.1`（BlueOak-1.0.0）、`tslib@2.9.1`（0BSD）、`tweetnacl@0.14.5`（Unlicense）、`mdn-data@2.0.28` 与 `mdn-data@2.27.1`（CC0-1.0）：均为宽松许可或公共领域献辞，无 copyleft 义务。
- 附注：license-checker 本次输出未包含 website 根包（工具行为，根包有时被省略）；`website/package.json` 已声明 MIT，与 frontend 根包一致。

## 4. 需要说明的三点

### 4.1 弱 copyleft 只在构建时出现

lightningcss（MPL-2.0）与 sharp libvips（LGPL-3.0）都是构建工具链的一部分：前者是 Vite/Astro 的 CSS 处理，后者是 Astro 的图片处理原生库。它们在 CI 构建机上运行，其代码不进入 `leaguepingo.exe`、安装器或部署的静态站点。MPL-2.0 只对“分发该 MPL 文件本身”设义务，LGPL-3.0 只对“分发该 LGPL 库”设义务；本次两者均未被分发，故无义务触发。**结论：无需替换、无需附加声明。** 若未来把其中任何一个打进发布产物，需重新评估。

### 4.2 没有需要替换的依赖

全部直接依赖均为 MIT / Apache-2.0 / ISC；传递依赖中没有 GPL、AGPL、SSPL、BUSL 等强 copyleft 或商业限制许可证。本项目 MIT 与全部依赖许可证兼容。

### 4.3 `frontend@0.0.0` 显示 UNLICENSED 是工具误报

license-checker 把 `frontend/README.md` 当作该包的许可证文件读取，因其中无许可证文本而报 UNLICENSED；但 `frontend/package.json` 已声明 `"license": "MIT"`，仓库根目录也有 MIT LICENSE。不是真实缺口。可选的 cosmetic 修复是在 `frontend/` 内放一份 LICENSE 副本（与根目录相同内容），使工具输出干净；本次未做，需要时再加。

## 5. 复核命令

```bash
# Go（工具链 ~/workspace/go1.26.11，go-licenses 在 ~/go/bin/go-licenses）
export PATH=$HOME/workspace/go1.26.11/bin:$PATH:$HOME/go/bin GOTOOLCHAIN=local
go-licenses report ./...
GOOS=windows go-licenses report ./...

# npm（需先 npm ci）
npx -y license-checker --json --out /tmp/lc-frontend.json   # 在 frontend/
npx -y license-checker --json --out /tmp/lc-website.json    # 在 website/
```
