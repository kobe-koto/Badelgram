# Badelgram (forked from Topicgram)

一个 Telegram 私聊机器人，用群组话题区分用户：每位私聊用户对应管理群中的一个话题，管理员在话题内回复即可。

- 默认轮询，无需公网端口；也支持 Webhook
- 新用户验证：私聊数学题，或 Mini App（数独、Cloudflare Turnstile）
- 风险词触发验证、封禁词自动封禁，支持人工审核
- 支持 SQLite、MySQL、PostgreSQL、Oracle

## 快速开始

```shell
curl -fsSL "https://raw.githubusercontent.com/kobe-koto/Badelgram/master/scripts/install.sh" -o badelgram-install.sh && bash badelgram-install.sh
```

然后按 [配置指南](docs/Configuration.md#快速上手) 写好配置并启动。

## 文档

- [安装、升级与卸载](docs/Install.md)
- [配置指南](docs/Configuration.md)
- [验证与风控](docs/Verification.md)
- [systemd 服务说明](docs/Systemd.md)
- [发布流程](docs/Releases.md)

## 版权

本项目以 AGPL v3 协议开源，请勿用于商业用途！
