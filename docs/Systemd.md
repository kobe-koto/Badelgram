# systemd 服务说明

普通用户无需阅读本文，安装脚本已配置好一切。本文面向需要自定义服务或迁移旧实例的用户。

## 服务如何运行

unit 模板为 [`systemd/Badelgram.service`](../systemd/Badelgram.service)，其中 `%N` 展开为服务名。

| 路径 | 说明 |
| --- | --- |
| `/opt/服务名/Badelgram` | 程序，root 所有，服务只读 |
| `/opt/服务名/config.json` | 配置，root 所有、`0600`；systemd 以只读凭据的形式交给服务 |
| `/var/lib/服务名` | 工作目录，存放数据库等运行数据，停止服务后仍保留 |

服务使用 `DynamicUser=yes`（systemd 自动分配临时用户），无需 `useradd`，也不要手动 `chown` 数据目录。此外启用了常见的沙箱加固：文件系统只读、清空 capabilities、隐藏 `/home` 和 `/root`、独立 `/tmp` 等。

由此带来的限制：

- **只能写入 `/var/lib/服务名`。** 配置中的相对路径都基于此目录。
- **读不到 `/root`、`/home` 和主机 `/tmp`。** 证书、私钥等文件可通过额外的 `LoadCredential` 提供，例如：

  ```ini
  # systemctl edit Badelgram
  [Service]
  LoadCredential=mysql-key:/opt/Badelgram/client.key
  ```

  然后在 JSON 中把路径写为 `/run/credentials/Badelgram.service/mysql-key`。
- **不能绑定 1024 以下端口。** 请监听 `127.0.0.1:8080` 等高端口，由反向代理对外提供 HTTPS。

修改 drop-in 后执行 `systemctl daemon-reload && systemctl restart Badelgram`。

## 旧实例迁移

适用于两种情况：

- **从 Topicgram 升级**：升级脚本可以直接更新旧实例，运行时加上 `--service Topicgram` 即可，服务名、目录和数据库都不会被改动。
- **旧版 unit**（以 root 运行，数据库在 `/opt/服务名`）：升级脚本不会替换 unit。如果想换成新版 unit，需要按下面的步骤迁移数据库。

> **不要直接替换 unit 后启动。** 新 unit 的工作目录改为 `/var/lib/服务名`，程序找不到原数据库，会新建一个空库。

以下以服务名 `Badelgram`、数据库 `sqlite.db` 为例，在解压后的发布包目录中以 root 执行。其他服务名（如 `Topicgram`）请替换命令中的服务名和目录名，但程序文件名始终是 `Badelgram`。使用远程数据库时跳过复制数据库这一步。

**1. 停止服务并备份**

```shell
systemctl stop Badelgram
backup_dir=$(mktemp -d /root/Badelgram-migration.XXXXXX)
cp -p /etc/systemd/system/Badelgram.service /opt/Badelgram/config.json /opt/Badelgram/sqlite.db* "$backup_dir/"
```

**2. 复制数据库到新位置**（确认 `/var/lib/Badelgram` 和 `/var/lib/private/Badelgram` 都不存在）

```shell
install -d -m 700 /var/lib/private /var/lib/private/Badelgram
cp -p "$backup_dir"/sqlite.db* /var/lib/private/Badelgram/
chown root:root /opt/Badelgram /opt/Badelgram/Badelgram /opt/Badelgram/config.json
chmod 755 /opt/Badelgram /opt/Badelgram/Badelgram
chmod 600 /opt/Badelgram/config.json
```

如果配置中 `Database.SQLite3.File` 写的是绝对路径，请改回 `sqlite.db`。

**3. 安装新 unit 并启动**

先用 `systemctl cat Badelgram` 检查是否有 drop-in，如有请删除其中的 `User`、`Group`、`WorkingDirectory`、`ExecStart` 设置。

```shell
install -m 644 systemd/Badelgram.service /etc/systemd/system/Badelgram.service
systemctl daemon-reload
systemctl restart Badelgram
journalctl -u Badelgram -n 50 --no-pager
```

启动后检查旧会话和风险词是否都还在。如需回滚，停止服务后从 `$backup_dir` 恢复 unit 和数据库。
