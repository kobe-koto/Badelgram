# 安装、升级与卸载

要求：Linux amd64 / arm64，systemd 247+，以 root 运行脚本。

## 安装

```shell
curl -fsSL "https://raw.githubusercontent.com/kobe-koto/Badelgram/master/scripts/install.sh" -o badelgram-install.sh && bash badelgram-install.sh
```

脚本会把程序装到 `/opt/Badelgram/`，安装 `Badelgram.service`，**但不会启动服务**。接着：

1. 按 [配置指南](Configuration.md) 创建 `/opt/Badelgram/config.json`。
2. 启动并设为开机自启：

   ```shell
   systemctl enable --now Badelgram
   ```

数据库等运行数据保存在 `/var/lib/Badelgram`。

### 脚本参数

| 参数 | 适用脚本 | 说明 |
| --- | --- | --- |
| `--service 名称` | 安装、升级、卸载 | 服务名，默认 `Badelgram`。升级、卸载时可填 `all` 处理全部实例 |
| `--version 版本` | 安装、升级 | 如 `2.0.0`，默认最新正式版 |
| `--offline` | 安装、升级 | 不联网下载，需先把发布包放到 `/tmp/Badelgram.tar.gz` |

### 多实例

一台主机运行多个 Bot 时，每个实例用不同的服务名：

```shell
bash badelgram-install.sh --service SupportBot
```

对应路径变为 `/opt/SupportBot` 和 `/var/lib/SupportBot`。启用 Mini App 或 Webhook 时，各实例的 `Listen` 端口不能相同。

## 升级

```shell
curl -fsSL "https://raw.githubusercontent.com/kobe-koto/Badelgram/master/scripts/update.sh" -o badelgram-update.sh && bash badelgram-update.sh
```

只替换程序文件并重启服务，不改动配置和 systemd unit。有多个实例时会询问升级哪一个。

> 从 Topicgram 或旧版 unit 升级，请先看 [旧实例迁移](Systemd.md#旧实例迁移)。

## 卸载

**以下操作不可逆。**

卸载脚本会停止服务，删除 `/opt/服务名`（含 `config.json`）和 unit 文件，但**保留数据库目录** `/var/lib/服务名`。

如果连数据库也要删，先在卸载**之前**执行：

```shell
systemctl stop Badelgram
systemctl clean --what=state Badelgram
```

然后卸载：

```shell
curl -fsSL "https://raw.githubusercontent.com/kobe-koto/Badelgram/master/scripts/uninstall.sh" -o badelgram-uninstall.sh && bash badelgram-uninstall.sh
```
