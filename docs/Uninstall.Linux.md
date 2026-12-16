# Linux 卸载教程

```shell
curl -fsSL "https://raw.githubusercontent.com/kobe-koto/Badelgram/master/scripts/uninstall.sh" | bash
```

命令同时兼容 Bash 和 fish。需要交互输入（例如选择服务名）时，请先下载脚本，再用 `bash 脚本路径` 执行，避免管道占用标准输入。

新版动态用户 unit 的数据库位于 systemd 管理的 `/var/lib/服务名` 状态目录，卸载脚本会保留该目录。若要连同数据库一起删除，先备份所需数据，再在 unit 尚未删除时执行 `systemctl stop Topicgram.service` 和 `systemctl clean --what=state Topicgram.service`，最后运行卸载脚本。清理状态目录会永久删除其中的数据；自定义服务名需同步替换 `Topicgram`。
