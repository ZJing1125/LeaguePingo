# 工程入口与分发

遵循[根规则](../AGENTS.md)。参阅[测试](../docs/TESTING.md)、[云构建](../docs/CLOUD_BUILDS.md)、[安装](../docs/INSTALLATION.md)及[官网部署](../website/deploy/README.md)。

- 保持构建锁、校验、登记、回退保护、审计顺序。Wails 构建别名统一转到 bash scripts/build.sh。新入口同步更新 workflow.mjs 和变异测试。质量检查从 go.mod 读工具链，安全下限与降级测试一起维护。独立任务必须生成真实嵌入资源。
- dev 推送按工作流自动预发布。PR 不上传程序。发布前核对 dev 与源码顺序，历史重跑不能倒置版本。默认六附件、清单哈希、匿名 COS 访问、官网按钮按同一版本核验。仅可信发布任务可访问写凭据，不启用付费加速。
- 官网只使用匿名合成的公开展示 WebP 与来源说明，不带原始截图、测试 HTML 或客户端数据。Pages 部署权限仅给部署任务。保留软件和官网工作流隔离。
- 改工程规则运行 node --test scripts/workflow.test.mjs scripts/environment.test.mjs scripts/artifacts.test.mjs。涉及 NSIS 须核验真实安装、启动、卸载与配置保护。热重载不得用于交付。

- 禁止直接执行 `go build -o bin/...`、调用旧模板或临时修改脚本绕过验证来交付；不要覆盖旧文件、手工冒填构建清单或以脏构建冒称干净提交。

- 交付链路：入口检查 → 完整验证 → 编译 → 登记 SHA-256/提交 → 清理过期产物 → 只读交付审计。出错停止并报告，不能把失败步骤当作已完成。

- 正常只保留当前版与最近已验收回退版。待验收候选的修复构建替换旧候选，不淘汰最后已验收版；用户明确验收通过才执行 `artifacts.mjs accept ... --apply`。

- 每次成功构建自动永久清理过期受管程序和证据；运行中的旧版跳过并说明暂留原因。不自动删除未知文件、配置或工具缓存。详情见 `docs/ARTIFACTS.md`。

- 交付前运行 `node scripts/artifacts.mjs audit`，确认文件完整、无未知二进制、超额留存仅为运行中保护；报告程序路径、内嵌提交及实际验证范围。工作流审计不是防止拥有本机权限的人手动绕过编译器的安全沙箱。

- 热重载只用 `wails3 task dev` 或 `wails3 dev -config ./build/config.yml`；编译到独立 `artifacts/hot-reload/`，不登记交付版本、不执行双版本清理。热重载程序不能交付验收；单实例冲突需用户自行退出旧助手，不替用户结束进程。

- 默认Wails的Windows NSIS安装器与证书存储签名只走U3受管脚本；工具和证书仍由维护者显式准备，不自动下载、安装、导入证书或发布。BUG-0178候选NSIS只允许其显式CI前置步骤准备固定哈希官方工具，不触及证书或默认交付。macOS/跨平台打包、Docker构建与MSIX仍应明确拒绝。
