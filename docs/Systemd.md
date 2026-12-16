# systemd 服务加固

新版 unit 要求 **systemd 247 或更新版本**（需要 `LoadCredential`），可用 `systemctl --version` 检查。发布包中的 `systemd/Badelgram.service` 是安装脚本使用的唯一 unit 模板。默认服务名为 `Badelgram`；自定义服务名时，安装脚本只更改 unit 文件名，模板中的 `%N` 会展开为不带 `.service` 后缀的完整服务名。例如 `SupportBot.service` 使用 `/opt/SupportBot` 和 `/var/lib/SupportBot`，可执行文件仍为 `Badelgram`。

## 动态用户与目录

服务使用 `DynamicUser=yes`，不需要执行 `useradd`，也不共享 `nobody`。systemd 为每个服务管理临时 UID/GID；不要记录或手动使用该数字，它可能在重启后变化。也不要预先创建与服务同名的账户，以免 systemd 复用该账户。

| 路径（默认服务名） | 用途与权限 |
| --- | --- |
| `/opt/Badelgram` | root 所有的安装目录，模式 `0755`，允许动态用户遍历；不能授予服务写权限 |
| `/opt/Badelgram/Badelgram` | root 所有的可执行文件，建议 `0755`；服务只能读取和执行 |
| `/opt/Badelgram/config.json` | root 所有的原始配置，保留 `0600`；由 systemd 读取，不直接授权给动态 UID |
| `$CREDENTIALS_DIRECTORY/config.json` | systemd 为服务提供的只读配置副本，启动命令通过环境变量读取；重启时重新加载 |
| `/var/lib/Badelgram` | `StateDirectory` 管理的持久状态目录，模式 `0700`，也是工作目录；默认 SQLite 相对路径及其 WAL、SHM 文件保存在这里 |

动态用户的状态目录在主机上通常位于 `/var/lib/private/Badelgram`，并通过 `/var/lib/Badelgram` 链接访问。systemd 管理目录所有权或 UID 映射，服务停止和 UID 回收不会删除数据库。不要手动 `chown` 给临时 UID，也不要将 `/opt/Badelgram` 设置为服务可写。

## 加固范围

- 清空 Linux capabilities，禁止通过 setuid、文件 capabilities 等获得新权限；限制命名空间、实时调度、SUID/SGID 文件及可写可执行内存。
- 将文件系统设为只读，只开放 systemd 管理的状态目录和私有临时目录写入；`/opt/%N` 下的程序和配置不允许服务修改。
- 隐藏用户家目录，提供独立的临时目录和设备视图，保护内核参数、模块、日志、时钟和 cgroup，并限制其他账户进程的 `/proc` 可见性。
- 仅允许 Unix、IPv4 和 IPv6 套接字，保留 DNS、HTTPS、出站代理、外部数据库及 Mini App 本地 HTTP 监听。使用 systemd 的 `@system-service` 系统调用允许列表，并限制为本机 ABI。
- 新文件使用 `0077` 掩码；禁用 core dump，最多使用 512 个进程/线程和 65536 个文件描述符。其余资源上限继承系统默认值，不再全部设为无限制。

以上保护依赖主机内核、systemd 版本及容器权限；不支持的选项可能被忽略，受限容器也可能在创建沙箱时失败。部署后应检查日志和实际生效的配置，而不是仅凭离线评分判断安全性。

## 新安装

使用包含新版 unit 的发布包安装时会自动应用。以 root 创建 `/opt/服务名/config.json` 并设为 `0600`，然后按[配置指南](Configuration.md)启动。无需提前创建 `/var/lib/服务名` 或设置动态 UID。如果程序使用相对路径 `sqlite.db`，新数据库将在状态目录中创建，不再写入 `/opt/服务名`。

## 从旧品牌升级

项目名称为 Badelgram，上游项目仍署名 Topicgram。新安装使用 `Badelgram` 可执行文件、`Badelgram.service` 和 `/opt/Badelgram`；更新及卸载脚本同时识别旧的 `Topicgram` 可执行文件，**不会自动重命名旧服务、目录或数据库**。

已有 `Topicgram.service` 的实例可继续使用原服务名，运行新版更新脚本时指定 `--service Topicgram`。脚本将新版 `Badelgram` 程序安装进原目录；若旧的 `Topicgram` 可执行文件存在，也会同步更新该路径，保证旧 unit 的 `ExecStart` 仍可使用。自定义服务名同理，数据库及现有 unit 不会被覆盖。应选择已发布 Badelgram 产物的新版本，不能使用仍只有旧文件名的发布包。

如需采用新版动态用户 unit，可将发布包内的 `systemd/Badelgram.service` 安装为现有的 `/etc/systemd/system/Topicgram.service`，保留服务名和状态目录；新版 unit 会执行 `/opt/Topicgram/Badelgram`。更换 unit 前必须核对旧工作目录：已使用动态用户的实例保持 `/var/lib/Topicgram`，不需要因品牌更名再次迁移；仍以 root 在 `/opt/Topicgram` 写数据库的实例则需按下节迁移，并将示例中的服务名和目录部分 `Badelgram` 替换为 `Topicgram`，但新程序文件名仍为 `Badelgram`。

不要同时启动同一 Bot Token 的新旧服务，也不要仅改服务名便指向空的状态目录。若确实要将服务名改为 `Badelgram`，应单独安排停机、配置及状态目录迁移，并核对绝对数据库路径、drop-in、反向代理和 `/run/credentials/旧服务名.service` 等引用。

## 现有实例迁移

**不能只替换 unit 后直接启动**：工作目录从 `/opt/服务名` 改为 `/var/lib/服务名`，相对 SQLite 路径会指向新位置。必须先停机备份并迁移数据库，否则会创建空数据库，丢失现有会话映射和风控记录的可见性。更新脚本只替换程序，不覆盖现有 unit 或 drop-in，因此不会自动触发迁移。

以下按默认服务名、默认数据库文件 `sqlite.db`、首次迁移且目标状态目录不存在编写，在解压后的发布包目录内以 root 执行。自定义实例请替换所有服务名和路径；使用远程数据库时跳过 SQLite 复制，但仍需检查其他相对文件路径。任何步骤失败时应停止后续操作，不要继续重启。

1. 用 `systemctl cat Badelgram.service` 检查现有 unit 和 drop-in，记录自定义项。停止服务，备份 unit、配置和数据库。备份目录应为 root 专用；SQLite 如有 `-wal`、`-shm` 文件，停机后也要一起保存。

```shell
systemctl stop Badelgram.service
backup_dir=$(mktemp -d /root/Badelgram-migration.XXXXXX)
cp -p /etc/systemd/system/Badelgram.service "$backup_dir/"
cp -p /opt/Badelgram/config.json "$backup_dir/"
cp -p /opt/Badelgram/sqlite.db "$backup_dir/"
for suffix in -wal -shm; do
    if [ -f "/opt/Badelgram/sqlite.db$suffix" ]; then
        cp -p "/opt/Badelgram/sqlite.db$suffix" "$backup_dir/"
    fi
done
```

2. 确认 `/var/lib/Badelgram`（包括符号链接）和 `/var/lib/private/Badelgram` 均不存在；已有状态目录时不要覆盖，先核实其数据。创建 root 专用目录并复制数据库及附属文件，保留旧文件用于回滚。首次启动时 systemd 会处理目录所有权或 UID 映射。

```shell
install -d -m 700 /var/lib/private /var/lib/private/Badelgram
cp -p "$backup_dir/sqlite.db" /var/lib/private/Badelgram/
for suffix in -wal -shm; do
    if [ -f "$backup_dir/sqlite.db$suffix" ]; then
        cp -p "$backup_dir/sqlite.db$suffix" /var/lib/private/Badelgram/
    fi
done
chown root:root /opt/Badelgram /opt/Badelgram/Badelgram /opt/Badelgram/config.json
chmod 755 /opt/Badelgram /opt/Badelgram/Badelgram
chmod 600 /opt/Badelgram/config.json
```

如果配置中写的是旧数据库的绝对路径，应将 `Database.SQLite3.File` 改为 `sqlite.db` 或新的状态目录路径。JSON 中不会展开 `%N` 或环境变量。数据库以外的相对证书、密钥、Wallet 等路径也应调整，见下节。

3. 安装新版 unit，移除或调整 drop-in 中旧的 `User`、`Group`、`WorkingDirectory`、`ExecStart` 和写入例外。尤其不能保留 `User=root`、`User=nobody` 或指向旧配置的启动命令。检查通过后再重启：

```shell
install -m 644 systemd/Badelgram.service /etc/systemd/system/Badelgram.service
systemd-analyze verify /etc/systemd/system/Badelgram.service
systemctl daemon-reload
systemctl restart Badelgram.service
systemctl status Badelgram.service --no-pager
journalctl -u Badelgram.service -n 50 --no-pager
systemd-analyze security Badelgram.service
```

上线后应实际检查旧会话、风险词、数据库读写、Telegram 收发、验证码和 Mini App 的反向代理访问。这里的仓库校验不能代替目标主机上的启动测试。回滚时先停止服务，再恢复备份 unit、配置及相匹配的数据库；新旧数据库不会自动同步，不能仅换回旧 unit 后继续使用过时数据。

## 自定义路径及兼容性

持久可写数据应放进 `StateDirectory`。额外的状态目录可用 `systemctl edit Badelgram.service` 追加，例如：

```ini
[Service]
StateDirectory=Badelgram-extra
```

这会额外管理 `/var/lib/Badelgram-extra`，不替换原来的状态目录或工作目录；JSON 中可以填写该目录下的绝对数据库路径。自定义实例应使用不冲突的目录名。不要向动态用户直接开放任意 `ReadWritePaths`：动态 UID 会回收，遗留在受管理目录外的文件可能被之后复用该 UID 的服务访问。

`ProtectHome=yes` 会隐藏 `/root`、`/home` 和 `/run/user`。TLS 客户端私钥等 root 专用文件可通过额外的 `LoadCredential` 提供，例如 `LoadCredential=mysql-key:/opt/Badelgram/client.key`，并在 JSON 中将密钥路径设为 `/run/credentials/Badelgram.service/mysql-key`（自定义服务名需替换）。不要为了读取密钥而放宽到全局可读。相对文件路径均从状态目录解析，不再从 `/opt/服务名` 解析。

`PrivateTmp=yes` 意味着主机 `/tmp` 中的代理 Unix Socket 等文件对服务不可见，应改用 `/run` 下动态用户有权连接的专用套接字；同样不要依赖主机的临时目录传递配置或数据。网络没有被隔离，反向代理仍可连接 `127.0.0.1` 上的 Mini App。

capabilities 已全部清空，不再授予绑定低端口所需的 `CAP_NET_BIND_SERVICE`。Mini App 建议监听 `127.0.0.1:8080`，由 Nginx 等反向代理提供公网 HTTPS。主机是否允许无 capability 绑定低端口还取决于其 `net.ipv4.ip_unprivileged_port_start` 设置。

修改 drop-in 后执行 `systemctl daemon-reload` 和 `systemctl restart Badelgram.service`。遇到 `Read-only file system`，先检查是否写入状态目录之外；遇到 `CREDENTIALS` 错误，检查原始配置路径、root 读取权限及 systemd 版本；遇到 `Permission denied`，检查文件权限、家目录隐藏及套接字路径；遇到 `NAMESPACE`、`SECCOMP` 等启动错误，检查主机或容器对相应沙箱功能的支持，避免直接清空全部加固项。
