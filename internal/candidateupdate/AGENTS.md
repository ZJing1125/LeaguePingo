# 候选下载与升级

遵循[Go 规则](../AGENTS.md)及[下载协议](../../docs/CANDIDATE_DOWNLOAD.md)、[更新清单](../../docs/ELECTRON_UPDATES.md)。

- 可信调用方固定清单、来源和源码方向。禁止清单指定任意 URL、重定向和默认公开源。严格核对 TLS、Range、大小与双哈希。所有来源共用请求、字节和时间预算，整包回退限一次。
- 基线只读，暂存目录独占，验证后仅新建发布。不得覆盖未知文件、执行下载物或复用 Wails 单文件更新器。候选的四个产品更新入口保持不可用，直至完成独立升级验收与切换决策。
- 验证 go test -race ./internal/candidateupdate ./internal/releaseversion ./internal/updatecheck，Windows 包装后运行 npm --prefix electron run test:update-download。派生旧包只能验证重建算法，真实跨版、公开来源、签名、替换与中断恢复需单独证据。
