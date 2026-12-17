# Linux 安装、升级与卸载

Badelgram 以 systemd 服务运行，默认通过 `getUpdates` 主动向 Telegram 拉取消息，**不需要入站端口或网站证书**。只有启用 Mini App 验证或可选的 [Webhook 模式](Configuration.md#webhook-模式可选)时，才需要自行配置 HTTPS 反向代理。

脚本需要以 root 运行，要求 systemd 247 或更新版本（可用 `systemctl --version` 检查）。发布包提供 Linux amd64 和 arm64 两种架构。

下文的单行命令同时兼容 Bash 和 fish。需要交互输入（例如选择服务名）时，请先下载脚本，再用 `bash 脚本路径 参数…` 执行，避免管道占用标准输入。

## 安装

```shell
curl -fsSL "https://raw.githubusercontent.com/kobe-koto/Badelgram/master/scripts/install.sh" | bash
```

安装脚本会：

1. 下载最新正式版本，安装程序到 `/opt/服务名/Badelgram`，并复制 `examples/` 配置模板。
2. 安装 `/etc/systemd/system/服务名.service` 并执行 `daemon-reload`，**不会自动启动服务**。

安装完成后，按 [config.json 配置指南](Configuration.md) 创建 `/opt/Badelgram/config.json`（root 所有、权限 `0600`），然后启动服务：

```shell
systemctl enable --now Badelgram
```

服务以 systemd 动态用户运行，SQLite 等相对路径数据保存在 `/var/lib/服务名`，详见 [systemd 服务加固](Systemd.md)。

### 脚本参数

| 参数 | 适用脚本 | 说明 |
| --- | --- | --- |
| `--service 名称` | 安装、升级、卸载 | 服务名，默认 `Badelgram`。同一台主机运行多个 Bot 时，为每个实例使用不同的服务名；升级和卸载时可填 `all` 处理全部已安装实例 |
| `--version 版本` | 安装、升级 | 指定版本，例如 `2.0.0` 或 `1.2.3-rc.1`；默认使用 GitHub 上的 Latest 正式版本 |
| `--offline` | 安装、升级 | 不联网下载，提示你将发布包手动上传为 `/tmp/Badelgram.tar.gz` |

例如安装第二个实例：

```shell
curl -fsSL "https://raw.githubusercontent.com/kobe-koto/Badelgram/master/scripts/install.sh" -o install.sh
bash install.sh --service SupportBot
```

服务名已存在时，安装脚本会要求输入新的名称。多实例使用 Mini App 时，还需为每个实例的 `Captcha.MiniApp.Listen` 分配不同端口。

## 升级

```shell
curl -fsSL "https://raw.githubusercontent.com/kobe-koto/Badelgram/master/scripts/update.sh" | bash
```

升级脚本在 `/opt` 下查找已安装实例（同时识别旧的 `Topicgram` 可执行文件），只替换程序文件并重启服务。存在多个实例时会询问要升级哪一个，也可以用 `--service` 直接指定。

升级脚本**不会覆盖已安装的 systemd unit 和配置**。旧实例如需切换到新版动态用户 unit，请先阅读 [systemd 迁移说明](Systemd.md#现有实例迁移)，停止服务并迁移 SQLite 数据后再替换 unit；不能直接更换工作目录后启动，否则会创建空数据库。由 Topicgram 升级的实例请参考[从旧品牌升级](Systemd.md#从旧品牌升级)。

## 卸载

```shell
curl -fsSL "https://raw.githubusercontent.com/kobe-koto/Badelgram/master/scripts/uninstall.sh" | bash
```

卸载脚本会停止并禁用服务，删除 `/opt/服务名`（包括 `config.json`）和 unit 文件。

动态用户 unit 的数据库位于 systemd 管理的 `/var/lib/服务名` 状态目录，**卸载脚本会保留该目录**。若要连同数据库一起删除，先备份所需数据，然后在运行卸载脚本**之前**执行：

```shell
systemctl stop Badelgram.service
systemctl clean --what=state Badelgram.service
```

清理状态目录会永久删除其中的数据；自定义或旧版服务名需同步替换 `Badelgram`。
