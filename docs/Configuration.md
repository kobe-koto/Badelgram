# Badelgram 的 config.json 配置指南

本文适用于使用 `getUpdates` 接收消息、支持 Mini App 验证的 Badelgram。默认服务名为 `Badelgram`，程序和原始配置位于 `/opt/Badelgram`。新版 systemd unit 以动态用户运行，工作目录为 `/var/lib/Badelgram`，启动时通过 systemd 凭据读取 `/opt/Badelgram/config.json` 的只读副本。修改配置后需要重启服务；旧实例请先阅读[名称兼容说明](Systemd.md#从旧品牌升级)，更换 unit 前按 [systemd 迁移说明](Systemd.md#现有实例迁移)迁移数据，避免启动空数据库。

## 首次配置怎么选

| 现有条件 | 配置方式 | 需要填写的值 |
| --- | --- | --- |
| 已有可用的 HTTPS 站点 | [Mini App + SQLite](#使用-mini-app-验证) | `Bot.Token`、`Bot.GroupId`、`Captcha.MiniApp.PublicURL`，并配置 `/verify/` 反向代理 |
| 暂时没有域名或证书 | [私聊数学题 + SQLite](#使用私聊数学题) | `Bot.Token`、`Bot.GroupId` |
| 希望管理员也能手动通过验证 | 任选上面一种，启动后再[设置审核话题](#设置审核话题) | 首次启动保留 `Captcha.ReviewTopicId` 为 `0` |

可以直接修改 [Mini App 模板](../examples/mini_app_sqlite3.json) 或[数学题模板](../examples/sqlite3.json)，其他数据库的模板见 [`examples/`](../examples)。首次使用建议先保留 `Turnstile: null` 和 `TrustBiometrics: false`，用数独完成一次收发测试，再按需增加验证方式。

**从旧版迁移时**，当前程序不读取旧配置里的 `Web`，也不再加载网站证书或监听 Unix Socket。旧的 `Bot.WebHook`（含 `Host`）**必须删除**：字段名不区分大小写，保留它会被当作新版 `Bot.Webhook` 并因缺少 `Endpoint` 启动失败。需要 Webhook 时请按 [Webhook 模式](#webhook-模式可选)重新配置。

[准备工作](#准备机器人和管理群) · [编辑配置](#编辑配置文件) · [反向代理](#配置-https-反向代理) · [启动检查](#启动并检查服务) · [参数说明](#参数说明) · [数据库](#数据库配置) · [故障排查](#故障排查)

## 准备机器人和管理群

1. 在 Telegram 打开 [@BotFather](https://t.me/BotFather)，通过 `/newbot` 创建机器人，或在 `/mybots` 中选择已有机器人。将完整的 API Token 填入 `Bot.Token`，保留中间的冒号。
2. 创建或选择一个超级群，在群设置中开启「话题」。机器人会为不同的私聊用户创建会话话题。群成员可以看到转发的消息，建议只邀请负责接待的人员。
3. 将机器人加入群并设为管理员，同时授予 **删除消息、置顶消息、管理话题** 三项权限。程序启动时逐项检查。
4. 获取开启话题后的群 ID，填入 `Bot.GroupId`。保留负号，使用 JSON 整数，不能加引号。
5. 如果这个 Bot 以前接入过其他服务，先确认旧实例已停止拉取更新，且已解除原来的 Telegram Webhook。同一个 Token 只运行一个轮询实例。

### 区分群 ID 和话题 ID

| 字段 | 例值 | 获取方式 |
| --- | --- | --- |
| `Bot.GroupId` | `-1001234567890` | 管理群的 Telegram Bot API `chat.id`，首次启动前填写 |
| `Captcha.ReviewTopicId` | `42` | 启动后在专用审核话题中发送 `/topicid` 获得的正整数 |

私有超级群可以复制一条群内消息的链接。例如 `https://t.me/c/1234567890/42/87` 中，`/c/` 后的第一段 `1234567890` 对应群 ID `-1001234567890`。这个例子适用于该格式的 10 位内部编号。公开群的用户名链接无法这样换算，请使用可信的 Telegram 客户端或管理工具显示的 Bot API 群 ID。不要把 Token 提交给第三方查号网站。

## 编辑配置文件

以下命令按默认的 Linux systemd 安装编写，在服务器上执行。若使用自定义或旧版服务名，请同步替换命令中的 `Badelgram` 和路径。

```shell
cd /opt/Badelgram
./Badelgram --version
```

已有 `config.json` 时，先备份再编辑。下面的 `cp -i` 遇到同名备份会询问是否覆盖。需要保留旧备份时请换一个文件名。

```shell
chmod 600 config.json
cp -ip config.json config.json.bak
nano config.json
```

如果还没有 `config.json`，可用 `install -m 600 examples/mini_app_sqlite3.json config.json` 创建后再编辑。**该命令会覆盖同名文件，仅限首次创建。** 配置操作应以 root 执行，原始配置保留 `root:root`、`0600` 权限；systemd 会为动态用户提供只读凭据副本，无需把 Token 开放给 `nobody` 或其他用户。数据库状态目录由 systemd 创建并管理，勿手动绑定临时 UID。

使用 UTF-8 编码的标准 JSON。键名和字符串用双引号，布尔值写 `true` 或 `false`，不要加入注释、尾逗号或重复字段。程序会忽略未知字段，字段拼错可能不会报错。请勿把真实配置、备份或密钥提交到 Git。

### 使用 Mini App 验证

以下是完整配置。替换 Token、示例群 ID 和 `https://verify.example.com`。若使用现成模板，SQLite 的 `BusyTimeout` 和 `JournalMode` 可以省略，默认值与下面一致。

```json
{
  "Database": {
    "Type": "sqlite3",
    "SQLite3": {
      "File": "sqlite.db",
      "BusyTimeout": 5000,
      "JournalMode": "WAL"
    }
  },
  "Bot": {
    "Token": "替换为完整的 Bot Token",
    "GroupId": -1001234567890,
    "LanguageCode": "zh-hans"
  },
  "Captcha": {
    "Timeout": 300,
    "ReviewTopicId": 0,
    "MiniApp": {
      "PublicURL": "https://verify.example.com",
      "Listen": "127.0.0.1:8080",
      "TrustBiometrics": false,
      "Turnstile": null,
      "Sudoku": {
        "Difficulty": "easy"
      }
    }
  },
  "Security": {
    "InsecureSkipVerify": false
  },
  "Proxy": ""
}
```

保存后继续[配置 HTTPS 反向代理](#配置-https-反向代理)。程序会在私聊中发送「打开验证」按钮，点击后打开同一页面里的可用验证方式。页面不可访问时不会自动切换到数学题。

### 使用私聊数学题

以下是完整的最小配置。机器人直接在 Telegram 私聊中出题，无需域名、入站端口和网站证书。保存后可以直接[启动并检查服务](#启动并检查服务)。

```json
{
  "Database": {
    "Type": "sqlite3",
    "SQLite3": { "File": "sqlite.db" }
  },
  "Bot": {
    "Token": "替换为完整的 Bot Token",
    "GroupId": -1001234567890,
    "LanguageCode": "zh-hans"
  }
}
```

从 Mini App 切换过来时，如果要保留人工审核，只需把 `Captcha.MiniApp` 改为 `null`，保留 `ReviewTopicId`。显式设置的 `Timeout` 仍然有效。要恢复数学题默认的 60 秒，删除 `Timeout` 或将它改为 `0`。空对象 `"MiniApp": {}` 会启用 Mini App 并触发 `PublicURL` 校验。

## 配置 HTTPS 反向代理

只在启用 Mini App 时执行。本例假设 Nginx 和 Badelgram 运行在同一台主机上。

1. 将验证域名解析到提供 HTTPS 服务的入口，为该域名部署 Telegram 客户端信任的证书。确保客户端能访问该站点。
2. `PublicURL` 填站点根地址，例如 `https://verify.example.com`。末尾的 `/` 可以省略。程序自动拼接 `/verify/?challenge=…`，请勿附加 `/verify/`、其他路径、查询参数、片段或登录信息。
3. `Listen` 填本机 TCP 地址，例如 `127.0.0.1:8080`。Badelgram 在此提供 HTTP 服务。HTTPS 证书由反向代理管理，无需把 8080 端口开放到公网。
4. 在该域名已有的 HTTPS `server` 块中加入以下配置。如果调整了 `Listen` 端口，请一并更新 `proxy_pass`。

```nginx
location ^~ /verify/ {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
}
```

`proxy_pass` 的端口后面不要加 `/`，以便原样保留 `/verify/` 前缀和查询参数。该路径下包含首页、`app.js`、`style.css` 和 `POST /verify/api`。使用 CDN 时，确保这些请求都能到达程序，避免缓存、重写路径或返回额外的登录页面。页面资源已嵌入程序，无需另行上传静态文件。

通过系统服务管理 Nginx 时，可以检查配置并在通过后重载。

```shell
nginx -t && systemctl reload nginx
```

## 启动并检查服务

先在 `/opt/Badelgram` 下检查 JSON 语法。此命令需要 Python 3，成功时没有输出，也不会打印配置内容。它不检查 Token、群权限或字段拼写。

```shell
python3 -m json.tool config.json >/dev/null
```

首次启动使用 `systemctl start Badelgram`。服务已经运行时，修改配置后使用 `systemctl restart Badelgram`。只修改 JSON 无需执行 `daemon-reload`。

```shell
systemctl start Badelgram
systemctl status Badelgram --no-pager
journalctl -u Badelgram -n 50 --no-pager
```

正常启动时，日志中应先后出现 `[Database] connected database`、`[Bot] Load completed` 和 `[CronJob] Start all cron jobs`。再观察是否持续出现 `Failed to get updates`。后者表示轮询失败，即使服务显示 `active` 也可能收不到消息。排错时可用 `journalctl -u Badelgram -f` 跟踪日志，分享前请遮盖 Token、密钥、用户信息和数据库连接信息。

Mini App 启动后，分别检查本机监听和公网入口。第二条命令请换成自己的域名，最好从另一台可访问公网的设备再试一次。

```shell
curl -fsS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/verify/
curl -fsS -o /dev/null -w '%{http_code}\n' https://verify.example.com/verify/
```

两次预期都返回 `200`。普通浏览器直接访问时显示「请从 Telegram 打开」是正常现象。完整验证需要从机器人私聊里的最新按钮进入。

### 测试消息收发

1. 用个人账号私聊机器人，发送 `/start`，确认收到欢迎消息。再发送一条普通文本，观察是否出现数学题或「打开验证」按钮。
2. 如果出现验证，完成后**重新发送原消息**。验证前的消息不会自动转发。等待验证超时后可以发 `/retry` 或重发消息获取新题，旧题随之失效。
3. 确认管理群中出现该用户的会话话题，在该话题内回复一条消息，确认私聊端能收到。
4. 若账号已有验证记录或符合常规免验证条件，普通消息可能直接转发。需要稳定测试出题时，可按[风险词测试](#风险词测试)操作。

确认收发正常后，如需开机自启，执行 `systemctl enable Badelgram`，再用 `systemctl is-enabled Badelgram` 确认返回 `enabled`。仓库提供的服务单元含有 `[Install]` 段。若提示缺少安装配置，请先核对 `systemctl cat Badelgram` 中是否有 `WantedBy=multi-user.target`。

## 设置审核话题

数学题和 Mini App 都支持人工审核。第一次部署时，等机器人正常回复消息后再设置即可。

1. 在 `Bot.GroupId` 指向的管理群中新建一个独立话题，例如「验证审核」。保留普通用户的会话话题用于收发消息。
2. 群主或管理员以个人身份在新话题中发送 `/topicid`。如果机器人回复「当前话题 ID 为 42」，就将 `Captcha.ReviewTopicId` 设为数字 `42`。如果返回 `0`，请切换到刚创建的独立话题。
3. 保存并执行 `systemctl restart Badelgram`。之后触发的新验证会在该话题生成审核卡片，显示昵称、`@username`、用户 ID 和原因，并在机器人可读取头像时展示头像。无头像或头像不可用时会使用文字卡片；未设置用户名也不影响审批。命中风险词时会显示该词，卡片不含完整私聊正文。
4. 管理员可点击卡片上的「通过」，或在审核话题内发送 `/approve 用户ID`。用户验证超时后仍可人工通过。重新出题后原卡片失效，封禁中的用户不能通过审核。

例如使用数学题并指定审核话题时，可以把下面的 `Captcha` 加入已有的顶层对象，保留 `Database` 和 `Bot`。使用 Mini App 时只需修改现有的 `ReviewTopicId`，避免重复定义 `Captcha`。

```json
{
  "Captcha": {
    "Timeout": 60,
    "ReviewTopicId": 42
  }
}
```

审核话题不转发普通会话消息。如果用户已有会话话题且正在等待验证，管理员在该用户的**会话话题**中直接回复普通消息，也会通过该用户的验证并发送回复。

### 风险词测试

风险词保存在数据库中，管理员在管理群里修改后立即生效，无需编辑 JSON 或重启。可以用一个不易误触发的临时词测试完整流程。

| 操作位置 | 操作 | 预期结果 |
| --- | --- | --- |
| 管理群 | 管理员发送 `/riskadd tgcheck8426` | 添加临时风险词。用 `/risklist` 确认已保存 |
| 私聊 | 测试账号发送 `tgcheck8426` | 暂停转发并发出验证。开启审核话题后应同步出现卡片 |
| 私聊或审核话题 | 测试账号自助完成，或管理员点击「通过」 | 收到验证成功通知 |
| 私聊 | 在 `Captcha.Timeout` 秒内再次发送完全相同的 `tgcheck8426` | 本次消息可转发到用户会话话题 |
| 管理群 | 管理员发送 `/riskdel tgcheck8426` | 删除临时词，结束测试 |

每个词组限 1 至 100 个字符，不含换行。匹配时忽略大小写，检查文本和媒体说明，包括相册说明。通过后仅允许匹配的原内容在有效期内重发一次。可用 `/riskadd tgcheck8426 | 验证流程测试` 添加仅管理群可见的原因。

`/banadd`、`/bandel` 和 `/banlist` 管理独立的封禁词表。封禁词优先于风险词和普通验证，命中即封禁，删词不会自动解封。详见[风险词和封禁词](Verification.md#风险词和封禁词)。

## 参数说明

表格里的点号表示 JSON 的嵌套层级，例如 `Bot.GroupId` 表示 `Bot` 对象中的 `GroupId`。请按完整示例组织字段。

### 机器人与验证

| 字段 | 类型 | 默认值或要求 | 用途 |
| --- | --- | --- | --- |
| `Bot.Token` | 字符串 | 必填，不能为空 | BotFather 签发的完整 Token。程序不展开 `${BOT_TOKEN}` 等环境变量占位符 |
| `Bot.GroupId` | 64 位整数 | 必填，不能为 `0` | 开启话题的管理群 ID。群迁移后请按新群 ID 更新配置 |
| `Bot.LanguageCode` | 字符串 | 未设置时使用默认英文翻译 | `zh-hans` 或 `zh` 使用简体中文翻译。影响部分管理群通知，私聊提示主要跟随用户的 Telegram 语言 |
| `Bot.Webhook` | 对象或 `null` | `null` | 提供对象时改用 Webhook 接收更新，不再轮询，见 [Webhook 模式](#webhook-模式可选) |
| `Bot.Webhook.Endpoint` | 字符串 | 启用时必填 | 注册给 Telegram 的公网 HTTPS 地址，例如 `https://bot.example.com/telegram` |
| `Bot.Webhook.Listen` | 字符串 | `127.0.0.1:8080` | 本机明文 HTTP 监听地址，`主机:端口` 格式。与 `Captcha.MiniApp.Listen` 相同时共用一个服务 |
| `Bot.DeleteWebhookOnConflict` | 布尔值 | `false` | 仅轮询模式有效。设为 `true` 时，若 `getUpdates` 因该 Bot 仍设置着 Webhook 被拒绝，程序会自动调用 `deleteWebhook` 后继续轮询 |
| `Captcha` | 对象 | 可省略 | 省略时使用私聊数学题，关闭专用审核卡片 |
| `Captcha.Timeout` | 整数，秒 | `1` 至 `86400`。省略或填 `0` 时，数学题为 `60`，Mini App 为 `300` | 单次验证有效期，也用于风险词验证通过后的重发窗口 |
| `Captcha.ReviewTopicId` | 整数 | `0` | `0` 关闭专用审核卡片，正整数指定同群审核话题，负数会导致启动失败 |
| `Captcha.MiniApp` | 对象或 `null` | `null` | 提供对象时启用网页验证。省略或设为 `null` 使用私聊数学题 |

验证有效期从机器人发题时开始计算。到期后原题立即失效，后台任务每 15 秒检查一次并分批发送超时通知，因此提示可能稍晚到达。有效期内发送 `/retry` 只会提醒用户完成现有验证。

### Mini App 选项

以下字段均位于 `Captcha.MiniApp` 内。各项验证方式可以任选其一完成，当前配置没有强制完成多项验证的开关。

| 字段 | 类型 | 默认值或要求 | 用途 |
| --- | --- | --- | --- |
| `PublicURL` | 字符串 | 启用时必填 | 客户端访问的 HTTPS 站点根地址，例如 `https://verify.example.com` |
| `Listen` | 字符串 | `127.0.0.1:8080` | 服务器监听的 HTTP 地址，采用 `主机:端口` 格式。同机多实例请分配不同端口 |
| `TrustBiometrics` | 布尔值 | `false` | 开启后，支持该能力的 Telegram 客户端可以使用指纹或面容。服务端只能信任客户端报告的结果，建议默认关闭 |
| `Turnstile` | 对象或 `null` | `null` | 配置后增加 Cloudflare Turnstile 选项，缺少任一密钥会导致启动失败 |
| `Turnstile.SiteKey` | 字符串 | 启用 Turnstile 时必填 | 站点公钥，提供给验证页面 |
| `Turnstile.SecretKey` | 字符串 | 启用 Turnstile 时必填 | 仅用于服务端请求 Cloudflare，保存在受限的配置文件中 |
| `Sudoku.Difficulty` | 字符串 | `easy` | 管理员固定指定的数独难度，使用小写英文；修改后重启生效，用户端不可选择 |

| 配置难度 | 用户答题盘面 |
| --- | --- |
| `easy` | 4×4 |
| `medium` | 6×6 |
| `hard` | 9×9 |

### 启用 Cloudflare Turnstile

1. 在 Cloudflare Turnstile 中创建 Widget，添加 `PublicURL` 中的主机名，例如 `verify.example.com`。网站域名处只填主机名。
2. 将 `MiniApp` 下面的 `"Turnstile": null` 改成包含两个键的对象。下面是 `Turnstile` 字段的**值**，不要重复嵌套 `Turnstile`。

   ```json
   {
     "SiteKey": "替换为站点公钥",
     "SecretKey": "替换为服务端密钥"
   }
   ```

3. 重启 Badelgram，从 Telegram 私聊打开新验证，选择「Cloudflare Turnstile」。客户端需要加载 Cloudflare 脚本，服务器也需要能访问 `https://challenges.cloudflare.com/turnstile/v0/siteverify`。

开启 Turnstile 后仍可选数独。若网页能打开但没有 Turnstile 选项，请检查配置层级和服务是否已重启。若检查失败，请确认两个键属于同一个 Widget，且站点域名一致。

### 出站代理与 TLS

| 顶层字段或路径 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `Proxy` | 字符串 | `""` | 留空直连。代理 URL 示例为 `socks5://127.0.0.1:1080`。支持 `socks5`、`socks5h`、`http`、`https`、`ssh` 方案 |
| `Security.InsecureSkipVerify` | 布尔值 | `false` | 保留证书校验。设为 `true` 会削弱 Telegram API 和部分数据库 TLS 连接的证书校验 |

`Proxy` 会影响 Telegram 请求以及 MySQL、PostgreSQL、Oracle 的 TCP 连接。本地 SQLite 不受影响。Turnstile 服务端验证使用独立的 HTTP 客户端，不读取此处的 `Proxy` 和 `Security.InsecureSkipVerify`。如遇 HTTPS 证书问题，请检查主机名、服务器时间和 CA 证书链。

### Webhook 模式（可选）

默认使用 `getUpdates` 轮询，不需要任何入站端口。在 `Bot` 中加入 `Webhook` 对象即改用 Webhook，此时程序不再轮询：

```json
{
  "Bot": {
    "Token": "替换为完整的 Bot Token",
    "GroupId": -1001234567890,
    "LanguageCode": "zh-hans",
    "Webhook": {
      "Endpoint": "https://bot.example.com/telegram",
      "Listen": "127.0.0.1:8080"
    }
  }
}
```

- **程序只提供明文 HTTP**，HTTPS 必须由你自行配置的反向代理终结。
- `Endpoint` 是 Telegram 推送的完整 HTTPS 地址。端口只能是 `443`、`88` 或 `8443`（Telegram 限制）；路径只能包含字母、数字和 `- . _ ~ /`，不能位于 `/verify/` 之下，也不能带查询参数或片段。反向代理必须**原样转发该路径**，程序按同一路径接收。
- `Listen` 与 `Endpoint` 相互独立，只决定本机监听地址。与 `Captcha.MiniApp.Listen` 相同时（两者默认都是 `127.0.0.1:8080`），Webhook 和 Mini App 共用一个 HTTP 服务；不同时分别监听。
- 每次启动时程序调用 `setWebhook` 并生成随机的 `secret_token`，请求头 `X-Telegram-Bot-Api-Secret-Token` 不匹配的请求一律返回 `403`。退出时不删除 Webhook，重启期间的更新由 Telegram 暂存。

反向代理示例（与 Mini App 共用 `127.0.0.1:8080`，`proxy_pass` 末尾不要加 `/`）：

```nginx
location = /telegram {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
}
```

从 Webhook 切回轮询时，删除 `Bot.Webhook` 后还需解除 Telegram 端的 Webhook，否则 `getUpdates` 会被拒绝。可以临时设置 `"DeleteWebhookOnConflict": true`，让程序在遇到冲突时自动解除。该选项默认关闭：它会删除这个 Token 上**任何**已设置的 Webhook，包括其他服务正在使用的，请确认这个 Token 只给 Badelgram 使用。

## 数据库配置

`Database.Type` 必填。按下表选择一种类型，并在同一层提供对应的配置对象。启动时程序会创建或更新话题、消息映射、风险词和封禁词表。升级或切换数据库前先备份，切换连接不会自动转移旧数据。

| `Database.Type` | 配置对象 | 常用端口 |
| --- | --- | --- |
| `sqlite3` | `Database.SQLite3` | 无 |
| `mysql` | `Database.MySQL` | `3306` |
| `postgres` | `Database.Postgres` | `5432` |
| `oracle` | `Database.Oracle` | `1521` |

### SQLite

单机部署可以直接沿用任一完整示例的 `Database`。首次启动时程序会创建数据库文件，所在目录需要存在且可写。

| `Database.SQLite3` 下的字段 | 类型 | 说明 |
| --- | --- | --- |
| `File` | 字符串 | 指定数据库文件路径。示例中的 `sqlite.db` 在新版默认服务下指向 `/var/lib/Badelgram/sqlite.db`；旧实例应核对原有工作目录，不自动移动数据库 |
| `BusyTimeout` | 非负整数，毫秒 | 遇到数据库锁时等待的时间。省略或填 `0` 使用 `5000` 毫秒 |
| `JournalMode` | 字符串 | SQLite 日志模式，省略或留空使用 `WAL` |

相对路径从进程工作目录解析。即使通过 `--config` 指定了另一个目录中的 JSON 文件，数据库路径仍以工作目录为准。新版 unit 使用 `StateDirectory`，在主机上通常以 `/var/lib/Badelgram` 链接到 `/var/lib/private/Badelgram`，服务停止后仍保留数据。运行中的 WAL 数据库可能有尚未合并到主文件的记录，在线备份可使用 SQLite 的 `.backup` 命令。请将备份保存在访问受限的目录中。使用自定义绝对路径前请阅读 [systemd 路径限制](Systemd.md#自定义路径及兼容性)。

### MySQL、PostgreSQL 和 Oracle

先创建数据库或准备 Oracle 服务，并给程序账户读写数据、建表及更新表结构所需的权限。请显式填写端口。下面三个示例分别是 `Database` 的**值**，替换完整配置里的 `Database` 对象即可。示例假设数据库服务端已配置 TLS，请按实际数据库主机名和端口填写。

**MySQL**

```json
{
  "Type": "mysql",
  "MySQL": {
    "Host": "mysql.example.com",
    "Port": 3306,
    "User": "badelgram",
    "Password": "替换为数据库密码",
    "Name": "badelgram",
    "TLS": true
  }
}
```

**PostgreSQL**

```json
{
  "Type": "postgres",
  "Postgres": {
    "Host": "pg.example.com",
    "Port": 5432,
    "User": "badelgram",
    "Password": "替换为数据库密码",
    "Name": "badelgram",
    "TLS": true
  }
}
```

**Oracle**

```json
{
  "Type": "oracle",
  "Oracle": {
    "Host": "oracle.example.com",
    "Port": 2484,
    "User": "badelgram",
    "Password": "替换为数据库密码",
    "Service": "替换为 Oracle 服务名",
    "TLS": true
  }
}
```

| 字段 | 适用数据库 | 说明 |
| --- | --- | --- |
| `Host`、`Port` | 三者 | 主机名或 IP 字符串，端口填 `1` 至 `65535` 的整数。Oracle 示例使用 TCPS 端口 `2484` |
| `User`、`Password` | 三者 | 数据库用户名和密码字符串 |
| `TLS` | 三者 | 布尔值，默认 `false`。远程连接建议启用，并确认服务器信任签发数据库证书的 CA |
| `Name` | MySQL、PostgreSQL | 数据库名称 |
| `Cert`、`Key` | MySQL、PostgreSQL | TLS 客户端证书文件和私钥文件路径。仅在数据库需要客户端证书时成对填写 |
| `ServerName` | MySQL | TLS 服务端名称，默认使用 `Host` |
| `Service` | Oracle | Oracle 服务名 |
| `AuthType` | Oracle | 可选的认证方式字符串，按数据库要求设置 |
| `WalletPath`、`WalletPassword` | Oracle | 使用 Oracle Wallet 时填写钱包路径及对应密码 |

## 故障排查

先查看最近一次启动的日志。默认 systemd 单元会在进程退出约 20 秒后尝试重启。若配置错误导致反复重启，可先执行 `systemctl stop Badelgram`，修正配置后再启动。

| 日志或现象 | 检查方法 |
| --- | --- |
| `Unable to read config file` 或 `CREDENTIALS` 启动错误 | 用 `systemctl cat Badelgram` 核对 `LoadCredential`、`ExecStart` 和原始配置路径；原始文件应由 root 持有且可读 |
| `Unable to parse config file` | 检查 JSON 语法、编码和字段类型，尤其是带引号的数字及布尔值 |
| `Unknown database type` 或数据库初始化失败 | 检查 `Database.Type` 小写拼写、配套对象、SQLite 目录权限，或外部数据库连接与建表权限 |
| `Invalid Bot Token` 或 `Unauthorized` | 确认已填完整的有效 Token，未残留占位符、空格或换行 |
| `Invalid Bot Group Id` 或 `chat not found` | 检查数字与负号、群迁移后的 ID 和机器人是否在该群中 |
| `Topic mode required` | 在管理群中开启话题功能 |
| `Group administrator required` 或 `Permissions ... required` | 将机器人设为管理员，逐项检查删除消息、置顶消息、管理话题权限 |
| `Failed to get updates` 或 `Conflict` | 检查 Telegram API 网络连通性、出站代理及其他使用同一 Token 的轮询进程 |
| `getUpdates is rejected because a webhook is still set` | 该 Token 仍设有 Webhook。改用 `Bot.Webhook`，手动解除，或设置 `Bot.DeleteWebhookOnConflict` 为 `true` |
| `Captcha.MiniApp.PublicURL must be an HTTPS origin` | 填写 HTTPS 根地址。暂不使用 Mini App 时把 `MiniApp` 设为 `null` |
| `address already in use` | 为 `Listen` 选择空闲端口，并同步修改反向代理目标 |
| 本机 `/verify/` 正常，公网返回 `404` 或 `502` | 检查站点域名、反向代理目标、`/verify/` 前缀和 `proxy_pass` 末尾的斜杠 |
| 页面显示「本次验证已结束」 | 从 Telegram 私聊打开最新按钮，确认未超时、未重新出题且服务器时间准确。过期后发送 `/retry` |
| 审核区没有新卡片 | 在专用话题用个人身份重新发送 `/topicid`，核对 `ReviewTopicId`，重启后触发一次新验证 |

如果修改前已保存一份可用的 `config.json.bak`，可以在 `/opt/Badelgram` 下恢复配置。请先确认备份内容和版本，恢复会覆盖当前配置，数据库内容保持不变。

```shell
install -m 600 config.json.bak config.json
systemctl restart Badelgram
journalctl -u Badelgram -n 30 --no-pager
```

配置定义可查阅[程序入口](../cmd/Badelgram/config.go)、[机器人参数](../model/type_bot_config.go)、[验证参数和默认值](../services/verification/config.go)及[数据库适配器](../config/)。
