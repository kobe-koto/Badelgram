# Linux 升级教程

```shell
curl -fsSL "https://raw.githubusercontent.com/kobe-koto/Badelgram/master/scripts/update.sh" | bash
```

命令同时兼容 Bash 和 fish。需要交互输入（例如选择服务名）时，请先下载脚本，再用 `bash 脚本路径` 执行，避免管道占用标准输入。

更新脚本不会覆盖已安装的 systemd unit。旧实例如需切换到动态用户和新版沙箱，请先阅读 [systemd 迁移说明](Systemd.md#现有实例迁移)，停止服务并迁移 SQLite 数据后再替换 unit；不能直接更换工作目录后启动。
