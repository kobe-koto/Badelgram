# 验证、风险词与人工审核

默认保留私聊数学题；已有配置无需修改。机器人仍通过 `getUpdates` 接收更新，Mini App 不需要 Telegram Webhook。

## 启用 Mini App

参照 `examples/mini_app_sqlite3.json`，将 `Captcha` 合并到 `config.json`，填写 Bot Token、管理群 ID 和 `Captcha.MiniApp.PublicURL`。`PublicURL` 必须是 Telegram 客户端可访问的 HTTPS 站点根地址。把该站点的 `/verify/`（包含子路径）反向代理到 `Captcha.MiniApp.Listen`，保留 URI。可用以下 Nginx 配置片段：

```nginx
location /verify/ {
    proxy_pass http://127.0.0.1:8080;
}
```

重启机器人后，私聊挑战会发出 Mini App 按钮。页面按下列顺序展示可用方法，任选一种即可；不配置 `MiniApp` 就继续使用数学题。

1. **生物识别**：显式开启 `TrustBiometrics` 后，支持的 Telegram 客户端才显示。它触发系统指纹或面容提示，但后端只能信任客户端报告，**无法独立证明硬件或本次生物识别**。若要防自动化，不要把它当作强验证或默认开启。应用不收集生物数据、设备 ID 或生物识别令牌。
2. **Turnstile**：在 Cloudflare 为 `PublicURL` 的域名创建 Widget，将 `Turnstile` 从 `null` 改成 `{"SiteKey":"站点公钥","SecretKey":"服务端密钥"}`。页面只收到公钥，服务端验证令牌、域名、用途及挑战 ID。部署后请在目标 Telegram 客户端试用；Cloudflare 加载失败时仍可选择数独。
3. **数独**：`Sudoku.Difficulty` 配置最低难度（`easy` = 4×4，`medium` = 6×6，`hard` = 9×9）；用户可在页面选择配置允许的难度。题目有唯一解，服务端判分，但数独可被程序自动解出。由于任选一种即通过，启用 Turnstile 并不意味着每位用户都会完成浏览器检查。

`Captcha.Timeout` 使用秒（1–86400），默认数学题 60 秒、Mini App 300 秒。超时后用户可发送 `/retry` 或重发消息获得新题；原挑战立即失效。后台会补发超时提示。通过后需重新发送上一条消息，原消息不会自动转发。

## 审核话题与风险词

1. 在管理群新建一个专用论坛话题，群主或管理员用个人身份发送 `/topicid`，将数字填入 `Captcha.ReviewTopicId` 并重启。`0` 表示不发送审核卡片。
2. 开启后，挑战会在专用话题生成审核卡，包含用户 ID 和触发原因，不含私聊正文。群主或管理员可以点击 **通过 · Approve**，或在审核话题发送 `/approve 用户ID`。超时后仍可人工通过；用户重新出题时旧卡失效。封禁中的用户不能通过审批。不要把审核话题用作普通会话话题。
3. 群主或管理员可在管理群使用 `/riskadd 词组`、`/riskdel 词组`、`/risklist [页码]`，每条词组最多 100 个字符。列表保存在数据库中，重启不丢失。

高风险词按不区分大小写的子串匹配普通文本和媒体说明，包括相册说明。即便用户曾验证或符合常规免验证条件，命中时也会触发新挑战，并暂停转发。通过后，在配置的超时窗口内重发匹配内容可放行一次。检测不扫描图片内容、文件或链接目标。
