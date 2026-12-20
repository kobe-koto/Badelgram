# 配置指南

配置文件为 `/opt/Badelgram/config.json`（标准 JSON，root 所有，权限 `0600`）。修改后执行 `systemctl restart Badelgram` 生效。

## 快速上手

### 1. 准备机器人和管理群

1. 在 [@BotFather](https://t.me/BotFather) 用 `/newbot` 创建机器人，记下 Token。
2. 创建一个超级群，在群设置中开启「话题」。
3. 把机器人拉进群并设为管理员，授予 **删除消息、置顶消息、管理话题** 权限。
4. 获取群 ID（形如 `-1001234567890`）。私有群可复制任意一条消息链接：`https://t.me/c/1234567890/42/87` 中的 `1234567890` 前面加 `-100` 即是群 ID。

> 同一个 Token 只能由一个实例使用。若之前接入过其他服务，请先停掉它。

### 2. 写配置

最小配置（新用户在私聊中做数学题验证）：

```shell
cd /opt/Badelgram
install -m 600 examples/sqlite3.json config.json   # 会覆盖同名文件，仅首次使用
nano config.json
```

```json
{
  "Database": {
    "Type": "sqlite3",
    "SQLite3": { "File": "sqlite.db" }
  },
  "Bot": {
    "Token": "123456:ABC-你的完整Token",
    "GroupId": -1001234567890,
    "LanguageCode": "zh-hans"
  }
}
```

`GroupId` 是整数，不要加引号。

### 3. 启动并测试

```shell
systemctl enable --now Badelgram
journalctl -u Badelgram -n 50 --no-pager
```

日志出现 `[Bot] Load completed` 即启动成功；若持续出现 `Failed to get updates`，见 [故障排查](#故障排查)。

用个人账号私聊机器人发一条消息：完成验证后**重新发送**该消息，管理群里应出现对应话题；在话题里回复，私聊端应能收到。

到这里就可以正常使用了。下面的内容都是可选的。

---

## 可选功能

### Mini App 验证

用网页验证（数独、Cloudflare Turnstile、生物识别）代替数学题。**需要一个 HTTPS 域名和反向代理。**

1. 在配置中加入 `Captcha`（也可以直接用 [`examples/mini_app_sqlite3.json`](../examples/mini_app_sqlite3.json)）：

   ```json
   "Captcha": {
     "MiniApp": {
       "PublicURL": "https://verify.example.com",
       "Listen": "127.0.0.1:8080"
     }
   }
   ```

   `PublicURL` 只填站点根地址，不要带 `/verify/` 等路径。

2. 在该域名的 HTTPS `server` 块中把 `/verify/` 转发给程序（`proxy_pass` 末尾**不要**加 `/`）：

   ```nginx
   location ^~ /verify/ {
       proxy_pass http://127.0.0.1:8080;
       proxy_set_header Host $host;
       proxy_set_header X-Forwarded-Proto $scheme;
   }
   ```

3. 重启服务后检查，两条都应返回 `200`：

   ```shell
   curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/verify/
   curl -s -o /dev/null -w '%{http_code}\n' https://verify.example.com/verify/
   ```

验证方式和各选项说明见 [验证与风控](Verification.md#验证方式)。

### Webhook 模式

默认使用 `getUpdates` 轮询，不需要公网入口。只有想改用 Webhook 时才配置：

```json
"Bot": {
  "Token": "...",
  "GroupId": -1001234567890,
  "Webhook": {
    "Endpoint": "https://bot.example.com/telegram",
    "Listen": "127.0.0.1:8080"
  }
}
```

```nginx
location = /telegram {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
}
```

- 程序只提供 HTTP，HTTPS 由反向代理负责；代理需原样转发 `Endpoint` 的路径。
- `Endpoint` 端口只能是 `443`、`88`、`8443`，路径不能在 `/verify/` 下，不能带查询参数。
- `Listen` 与 Mini App 相同时共用一个端口。
- 程序启动时自动调用 `setWebhook`，并用随机密钥校验请求。

**切回轮询**：删除 `Bot.Webhook` 后，Telegram 端的 Webhook 仍然存在，轮询会被拒绝。可临时加上 `"DeleteWebhookOnConflict": true`（放在 `Bot` 下）让程序自动删除。注意它会删除这个 Token 上的任何 Webhook。

### 出站代理

```json
"Proxy": "socks5://127.0.0.1:1080"
```

支持 `socks5`、`socks5h`、`http`、`https`、`ssh`。作用于 Telegram 请求和远程数据库连接。

### 其他数据库

默认 SQLite 即可满足单机使用，数据库文件位于 `/var/lib/Badelgram/sqlite.db`。如需使用 MySQL / PostgreSQL / Oracle，把 `Database` 换成对应模板：

- [`examples/mysql.json`](../examples/mysql.json)
- [`examples/postgres.json`](../examples/postgres.json)
- [`examples/oracle.json`](../examples/oracle.json)

账户需要建表和改表权限。切换数据库不会迁移旧数据。

---

## 参数参考

点号表示嵌套层级，例如 `Bot.GroupId` 即 `Bot` 对象中的 `GroupId`。

### Bot

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `Bot.Token` | 必填 | BotFather 给的完整 Token |
| `Bot.GroupId` | 必填 | 管理群 ID，整数 |
| `Bot.LanguageCode` | 英文 | `zh-hans` 使用简体中文（影响管理群通知、审核卡片、管理命令回复与命令菜单；私聊提示跟随用户语言） |
| `Bot.Webhook.Endpoint` | — | 填写即启用 Webhook，见上文 |
| `Bot.Webhook.Listen` | `127.0.0.1:8080` | Webhook 本机监听地址 |
| `Bot.DeleteWebhookOnConflict` | `false` | 轮询被残留 Webhook 拒绝时自动删除它 |

### Captcha

整个 `Captcha` 可省略，此时使用数学题、不开审核话题。

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `Captcha.Timeout` | 数学题 `60`，Mini App `300` | 验证有效期（秒，1–86400） |
| `Captcha.ReviewTopicId` | `0` | 审核话题 ID，`0` 为关闭。见 [审核话题](Verification.md#审核话题) |
| `Captcha.MiniApp` | `null` | 填写即启用 Mini App |
| `Captcha.MiniApp.PublicURL` | 必填 | HTTPS 站点根地址 |
| `Captcha.MiniApp.Listen` | `127.0.0.1:8080` | 本机监听地址 |
| `Captcha.MiniApp.Sudoku.Difficulty` | `easy` | `easy` 4×4 / `medium` 6×6 / `hard` 9×9 |
| `Captcha.MiniApp.Turnstile` | `null` | `{"SiteKey": "...", "SecretKey": "..."}` |
| `Captcha.MiniApp.TrustBiometrics` | `false` | 允许指纹/面容验证（结果由客户端报告，不建议开启） |

### Database

| 字段 | 说明 |
| --- | --- |
| `Database.Type` | `sqlite3`、`mysql`、`postgres` 或 `oracle` |
| `Database.SQLite3.File` | 数据库文件，相对路径基于 `/var/lib/服务名` |
| `Database.SQLite3.BusyTimeout` | 锁等待毫秒数，默认 `5000` |
| `Database.SQLite3.JournalMode` | 默认 `WAL` |
| `Host`、`Port`、`User`、`Password` | 远程数据库连接信息 |
| `Name` | 数据库名（MySQL、PostgreSQL） |
| `Service` | 服务名（Oracle） |
| `TLS` | 是否启用 TLS，默认 `false` |
| `Cert`、`Key` | TLS 客户端证书（MySQL、PostgreSQL，按需） |
| `ServerName` | TLS 服务端名称（MySQL，默认同 `Host`） |
| `AuthType`、`WalletPath`、`WalletPassword` | Oracle 认证选项（按需） |

### 其他

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `Proxy` | `""` | 出站代理 URL，留空直连 |
| `Security.InsecureSkipVerify` | `false` | 跳过 TLS 证书校验，不建议开启 |

---

## 故障排查

```shell
journalctl -u Badelgram -n 50 --no-pager
```

| 日志 / 现象 | 处理 |
| --- | --- |
| `Unable to parse config file` | JSON 语法错误。可用 `python3 -m json.tool config.json` 检查 |
| `Unable to read config file` / `CREDENTIALS` | 确认 `/opt/Badelgram/config.json` 存在 |
| `Invalid Bot Token` / `Unauthorized` | Token 不完整或有多余空格 |
| `Invalid Bot Group Id` / `chat not found` | 群 ID 错误，或机器人不在群里 |
| `Topic mode required` | 群里没开「话题」 |
| `Group administrator required` / `Permissions ... required` | 检查机器人的管理员权限 |
| `Failed to get updates` / `Conflict` | 网络或代理不通，或有其他进程在用同一个 Token |
| `getUpdates is rejected because a webhook is still set` | 见 [切回轮询](#webhook-模式) |
| `Bot.Webhook.Endpoint is required` | 旧版配置里的 `Bot.WebHook` 已不再支持，删掉它 |
| `PublicURL must be an HTTPS origin` | `PublicURL` 必须是 `https://` 根地址 |
| `address already in use` | `Listen` 端口被占用，换一个并同步修改反向代理 |
| Mini App 公网 `404` / `502` | 检查反向代理的域名、`/verify/` 路径和 `proxy_pass` 末尾斜杠 |
| 浏览器打开显示「请从 Telegram 打开」 | 正常，需从私聊中的按钮进入 |
