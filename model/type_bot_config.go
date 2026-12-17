package model

type BotConfig struct {
	Token        string
	GroupId      int64
	LanguageCode string

	// Webhook enables webhook mode when non-nil; getUpdates polling is used otherwise.
	Webhook *WebhookConfig
	// DeleteWebhookOnConflict lets polling mode call deleteWebhook when getUpdates
	// is rejected because a webhook is still set. Ignored in webhook mode.
	DeleteWebhookOnConflict bool
}

type WebhookConfig struct {
	// Endpoint is the public HTTPS URL registered with Telegram, e.g. https://bot.example.com/telegram.
	// HTTPS must be terminated by a reverse proxy; its path is served locally as-is.
	Endpoint string
	// Listen is the local plain-HTTP address (host:port). It may equal Captcha.MiniApp.Listen to share one server.
	Listen string
}
