# GitHub CI 与发布

工作流位于 [`.github/workflows/release.yml`](../.github/workflows/release.yml)。使用 GitHub 自动提供的 `GITHUB_TOKEN` 发布，无需配置额外 Secret。

| 触发方式 | 检查与构建 | GitHub Release |
| --- | --- | --- |
| 任意分支 push | `go test`、`go vet`、Linux amd64 / arm64 构建 | 为 push 的提交创建 `v0.0.0-dev.<完整 SHA>` 预发布 |
| push `v1.2.3` 等版本标签 | 相同检查与构建 | 创建正式发布，标记为 Latest |
| push `v1.2.3-rc.1` 等预发布标签 | 相同检查与构建 | 创建对应标签的预发布，不更新 Latest |
| Pull request | 相同检查与构建 | 不发布；构建产物保留 7 天 |

分支 push 一次包含多个提交时，为该次 push 的最后一个提交发布。不同提交各自保留独立预发布，不会因后续 push 被覆盖或取消。相同提交推送到多个分支时共用一个预发布。

## 发布产物

每次发布包含以下文件，其中版本号不含标签开头的 `v`：

- `Topicgram_<版本>_linux_amd64.tar.gz`
- `Topicgram_<版本>_linux_arm64.tar.gz`
- `checksums.txt`：两个压缩包的 SHA-256 校验值。

压缩包包含 `Topicgram`、`README.md`、`LICENSE`、`docs/`、`examples/` 和 `systemd/`，与安装及更新脚本兼容。程序的 `--version` 输出对应版本号。构建使用 `go.mod` 指定的 Go 版本、禁用 CGO，并递归检出仓库的 `i18n` 子模块。依赖使用只读模式，不自动修改 `go.mod` 或 `go.sum`。

先创建草稿并上传完整产物，再公开发布。失败后可在 Actions 中重新运行；已有草稿会继续上传，已公开的发布保持原产物。如果需要修复已发布版本，请使用新提交或新版本标签。

## 创建正式版本

将需要发布的提交推送到 GitHub，然后创建并推送版本标签：

```bash
git tag v1.2.3
git push origin v1.2.3
```

标签必须采用 `v主版本.次版本.修订版本` 格式，可追加 `-rc.1` 等预发布后缀。正式版本会成为 Latest，安装和更新脚本默认下载该版本。预发布不影响默认安装；指定版本可使用 `--version 0.0.0-dev.<完整 SHA>` 或 `--version 1.2.3-rc.1`。

工作流仅在发布 job 中申请 `contents: write`，PR 和检查、构建 job 使用只读权限。仓库或组织策略需要允许 Actions 创建 Release。原有 `.gitlab-ci.yml` 和 `.goreleaser.yml` 保留，GitHub 工作流独立构建与发布。
