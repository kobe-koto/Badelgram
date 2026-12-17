# 发布流程

> 面向维护者。工作流见 [`.github/workflows/release.yml`](../.github/workflows/release.yml)，打包配置见 [`.goreleaser.yml`](../.goreleaser.yml)。

## 什么时候会发布

| 触发 | 结果 |
| --- | --- |
| push 分支 / 提交 PR | 只运行测试和构建，不发布 |
| push 正式标签，如 `v1.2.3` | 发布正式版，标记为 Latest |
| push 预发布标签，如 `v1.2.3-rc.1` | 不自动发布，需手动触发 |
| 手动运行，不填 `tag` | 发布开发版 `v<最近版本>-dev.<SHA>` |
| 手动运行，填写 `tag` | 发布该标签（正式标签为 Latest，其余为预发布） |

安装和升级脚本默认使用 Latest，其他版本可用 `--version` 指定。

## 发布正式版

```shell
git tag v1.2.3
git push origin v1.2.3
```

一次推送超过三个标签时 GitHub 不会触发工作流，请逐个推送。

## 手动发布

```shell
# 开发版
gh workflow run release.yml --ref master

# 预发布或补发已有标签
gh workflow run release.yml --ref master -f tag=v1.2.3-rc.1
```

填写 `tag` 时，构建的是该标签指向的提交。

## 发布产物

- `Badelgram_<版本>_linux_amd64.tar.gz`
- `Badelgram_<版本>_linux_arm64.tar.gz`
- `checksums.txt`

压缩包内含程序、`docs/`、`examples/` 和 `systemd/`。

## 本地构建

```shell
goreleaser check
env GORELEASER_CURRENT_TAG=v1.2.3 goreleaser release --clean --snapshot
```

产物位于 `dist/`，只构建不发布。
