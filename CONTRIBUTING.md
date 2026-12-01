# 贡献指南

## 分支

日常开发在 `dev` 分支。请把 PR 提给 `dev`，不要提给 `main`；`main` 只由维护者合并。

## 环境

- Windows amd64（产品目标平台）
- Go 1.26.10+（见 `go.mod`）
- Node 22+，按各 `package.json` 安装依赖
- Wails CLI（版本与 `go.mod` / `frontend/package.json` 锁定的一致）
- 打 Windows 安装器另需 NSIS 3.13.0

环境自检：`node scripts/environment.mjs doctor`（只报告，不安装）。

## 验证

改动后先跑：

```bash
bash scripts/verify.sh portable
```

涉及 Windows 构建、安装器或实机行为的，跑完整验证：

```bash
bash scripts/verify.sh
```

完整验证需要 Wails CLI 与 MinGW GCC；只跑 portable 子集时请在 PR 里注明。

## 提交信息

用 `类型(范围): 简述` 的格式，例如 `fix(engine): ...`、`docs(o7): ...`、`refactor(settings): ...`。一个提交只做一件事。

## 文档分工

- `README.md` 只保留使用与开发入口。
- 架构见 `docs/ARCHITECTURE.md`，验证入口见 `docs/TESTING.md`。
- 移动或重命名文档前，先确认 `scripts/workflow.mjs` 是否绑定了相关短语。

## 不要提交的内容

- Riot 游戏图片：仓库里只保留清单 JSON，图片由构建脚本从 Data Dragon 下载（见 `THIRD_PARTY_NOTICES.md`），不要把图片文件加进仓库。
- 凭据、私钥、token、证书导出文件。
