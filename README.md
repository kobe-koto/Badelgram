# Badelgram (forked from Topicgram)

一个 Telegram PM Bot，使用 Topic/话题 区分用户。

- 每位私聊用户对应管理群中的一个话题，管理员在话题内直接回复即可。
- 默认通过 `getUpdates` 拉取消息，无需公网端口；也可选用 Webhook（需自备 HTTPS 反向代理）。
- 新用户验证：私聊数学题，或 Mini App（数独、Cloudflare Turnstile、可选生物识别）。
- 高风险词触发验证、封禁词自动封禁，支持审核话题人工通过。
- 支持 SQLite、MySQL、PostgreSQL 和 Oracle。

## 快速开始

```shell
curl -fsSL "https://raw.githubusercontent.com/kobe-koto/Badelgram/master/scripts/install.sh" | bash
```

安装后按 [config.json 配置指南](docs/Configuration.md) 创建配置并启动服务。

## 文档

- [文档目录](docs/README.md)
- [安装、升级与卸载](docs/Install.md)
- [config.json 配置指南](docs/Configuration.md)
- [验证、风险词、封禁词与人工审核](docs/Verification.md)
- [systemd 服务加固与迁移](docs/Systemd.md)（含[从 Topicgram 升级](docs/Systemd.md#从旧品牌升级)）
- [GitHub CI 与发布](docs/Releases.md)

## 版权

本项目以 AGPL v3 协议开源，请勿用于商业用途！
