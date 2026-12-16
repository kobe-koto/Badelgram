# GitHub CI 与发布

工作流位于 [`.github/workflows/release.yml`](../.github/workflows/release.yml)。GoReleaser 统一负责构建、打包及生成校验值，配置位于 [`.goreleaser.yml`](../.goreleaser.yml)；GitHub Actions 负责检查、版本选择及发布。使用 GitHub 自动提供的 `GITHUB_TOKEN` 发布，无需配置额外 Secret。

| 触发方式 | 检查与构建 | GitHub Release |
| --- | --- | --- |
| 任意分支 push | `go test`、`go vet`、Linux amd64 / arm64 构建 | 不发布；构建产物保留 7 天 |
| push `v1.2.3` 等版本标签 | 相同检查与构建 | 创建正式发布，标记为 Latest |
| push `v1.2.3-rc.1` 等预发布标签 | 相同检查与构建 | 不发布；需手动触发标签预发布 |
| 手动运行，不填写 `tag` | 检出所选分支或引用，执行相同检查与构建 | 创建 `v<基准版本>-dev.<完整 SHA>` 开发预发布，不更新 Latest |
| 手动运行，填写已有版本标签 | 检出标签实际指向的提交，执行相同检查与构建 | 正式标签发布为 Latest，RC 等标签发布为预发布 |
| Pull request | 相同检查与构建 | 不发布；构建产物保留 7 天 |

分支 push 一次包含多个提交时，检查与构建该次 push 的最后一个提交。同一提交同时推送分支与正式版本标签时，两条工作流都会执行检查，但只有正式标签工作流自动发布 Release。所有预发布均需手动触发。

手动发布的不同提交各自保留独立开发预发布；相同提交共用一个开发预发布。已公开的历史 Release 保持原产物。

开发版以当前提交可达的最高版本标签为基准，取其中的主、次、修订版本号；例如 `v2.0.0` 和 `v2.0.0-rc.1` 都生成 `v2.0.0-dev.<完整 SHA>`。自动生成的 `*-dev.*` 标签、格式不符的标签和其他分支上不可达的标签不参与基准选择；没有可用版本标签时才使用 `0.0.0`。CI 检出完整历史和标签，Release 标题、标签、安装包名称和程序内嵌版本采用相同版本号。

## 发布产物

每次发布包含以下文件，其中版本号不含标签开头的 `v`：

- `Badelgram_<版本>_linux_amd64.tar.gz`
- `Badelgram_<版本>_linux_arm64.tar.gz`
- `checksums.txt`：两个压缩包的 SHA-256 校验值。

压缩包包含 `Badelgram`、`README.md`、`LICENSE`、`docs/`、`examples/` 和 `systemd/`，与安装及更新脚本兼容。程序的 `--version` 输出对应版本号。构建使用 `go.mod` 指定的 Go 版本和固定的 GoReleaser `v2.20.6`、禁用 CGO，并递归检出仓库的 `i18n` 子模块。依赖使用只读模式，不自动修改 `go.mod` 或 `go.sum`。

CI 在构建后及发布前检查 GoReleaser 生成的 SHA-256 校验值，并实际运行 amd64 包中的 `Badelgram --version`，确认嵌入版本与发布版本一致。

首次品牌更名发布后，安装及更新脚本需要选择包含 `Badelgram_<版本>_linux_<架构>.tar.gz` 的版本；旧发布包中的 `Topicgram` 产物不会自动重命名。旧实例升级方式参见 [systemd 文档](Systemd.md#从旧品牌升级)。

先创建草稿并上传完整产物，再公开发布。失败后可在 Actions 中重新运行；已有草稿会继续上传，已公开的发布保持原产物。如果需要修复已发布版本，请使用新提交或新版本标签。

## 创建正式版本

将需要发布的提交推送到 GitHub，然后创建并推送版本标签：

```shell
git tag v1.2.3
git push origin v1.2.3
```

标签必须采用 `v主版本.次版本.修订版本` 格式，可追加 `-rc.1` 等预发布后缀。正式版本会成为 Latest，安装和更新脚本默认下载该版本。预发布不影响默认安装；指定版本可使用 `--version 2.0.0-dev.<完整 SHA>` 或 `--version 1.2.3-rc.1`。

如果远端已有标签，但 Actions 没有对应标签的运行记录，重复 push 同一标签不会产生新的 push 事件；重新运行分支任务也不会代替标签发布。请使用下方的手动入口补发正式版本。GitHub [不会为一次推送超过三个标签生成标签 push 事件](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#push)，因此建议逐个推送版本标签。

## 手动发布

在 Actions → CI and releases → Run workflow 中选择需要构建的分支。不填写 `tag` 时，为所选引用的提交创建开发预发布；例如：

```shell
gh workflow run release.yml --ref master
```

补发已有标签时，在 Actions → CI and releases → Run workflow 中选择包含最新工作流的 `master` 分支，并将 `tag` 填为 `v2.0.0`。也可使用 GitHub CLI：

```shell
gh workflow run release.yml --ref master -f tag=v2.0.0
```

发布 RC 等预发布标签时，同样填写 `tag`：

```shell
gh workflow run release.yml --ref master -f tag=v2.0.2-rc.1
```

手动入口需要先将本工作流推送到默认分支。填写 `tag` 后，构建源代码、Go 版本、GoReleaser 配置和发布说明中的提交均取自指定标签实际指向的提交；工作流所在分支后续新增的提交不会被混入该版本。不填写 `tag` 时使用所选引用的提交。不存在的标签或格式不符的版本会失败，已公开的同名 Release 保持原产物。

## 本地构建

安装与 CI 相同版本的 GoReleaser，在仓库目录运行：

```shell
goreleaser check
env GORELEASER_CURRENT_TAG=v2.0.0 goreleaser release --clean --snapshot
```

产物位于 `dist/`，上述示例版本号为 `2.0.0-dev.<完整 SHA>`。请将 `GORELEASER_CURRENT_TAG` 改为实际使用的基准标签；不指定时由 GoReleaser 自动选择 Git 标签。snapshot 模板会提取版本号的主、次、修订部分，再追加一次 `-dev.<完整 SHA>`。snapshot 模式只构建，不发布。标签构建在对应标签上运行 `goreleaser release --clean --skip=publish`；CI 会显式指定 `GORELEASER_CURRENT_TAG`，避免同一提交上的开发标签影响版本选择。

`.goreleaser.yml` 不再指定上游 GitLab 仓库，发布仓库由当前 GitHub workflow 确定。直接使用 GoReleaser 发布时默认根据 Git remote 选择仓库，并创建草稿；正式公开发布由 GitHub Actions 完成。旧 `.gitlab-ci.yml` 已移除。

工作流仅在发布 job 中申请 `contents: write`，PR 和检查、构建 job 使用只读权限。仓库或组织策略需要允许 Actions 创建 Release。
