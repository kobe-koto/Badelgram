# Badelgram 文档

推荐按以下顺序阅读：

1. [安装、升级与卸载](Install.md)：Linux 一键脚本、多实例、宝塔面板。
2. [config.json 配置指南](Configuration.md)：首次配置、数据库、Mini App 反向代理、启动检查和故障排查。
3. [验证、风险词、封禁词与人工审核](Verification.md)：验证流程、审核话题和管理群命令。

进阶与维护：

- [systemd 服务加固](Systemd.md)：动态用户、沙箱、可写目录，以及旧实例和 Topicgram 的迁移方式。
- [GitHub CI 与发布](Releases.md)：分支检查、版本标签发布、开发预发布和本地构建。

配置模板位于 [`examples/`](../examples)：

| 文件 | 用途 |
| --- | --- |
| [`mini_app_sqlite3.json`](../examples/mini_app_sqlite3.json) | SQLite + Mini App 验证 |
| [`sqlite3.json`](../examples/sqlite3.json) | SQLite + 私聊数学题（最小配置） |
| [`mysql.json`](../examples/mysql.json) | MySQL |
| [`postgres.json`](../examples/postgres.json) | PostgreSQL |
| [`oracle.json`](../examples/oracle.json) | Oracle |
