package bots

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	botapi "github.com/OvyFlash/telegram-bot-api"
	"gitlab.com/CoiaPrant/clog"
)

// isWebhookConflict reports whether getUpdates was rejected because a webhook is still set.
func isWebhookConflict(err error) bool {
	var apiErr *botapi.Error
	return errors.As(err, &apiErr) && apiErr.Code == http.StatusConflict &&
		strings.Contains(strings.ToLower(apiErr.Message), "webhook")
}

func getUpdates(ctx context.Context, config botapi.UpdateConfig, deleteWebhookOnConflict bool) {
	for {
		updates, err := bot.GetUpdatesWithContext(ctx, config)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			switch {
			case !isWebhookConflict(err):
				clog.Errorf("Failed to get updates (%s), retrying in 3 seconds...", err)
			case deleteWebhookOnConflict:
				clog.Warn("[Bot] A webhook is still set for this bot; deleting it to use getUpdates")
				if _, err := bot.BotAPI.BotAPI.Request(botapi.DeleteWebhookConfig{}); err == nil {
					continue
				} else {
					clog.Errorf("[Bot] Failed to delete webhook (%s), retrying in 3 seconds...", err)
				}
			default:
				clog.Error("[Bot] getUpdates is rejected because a webhook is still set. " +
					"Configure Bot.Webhook, delete the webhook, or set Bot.DeleteWebhookOnConflict to true")
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(3 * time.Second):
			}
			continue
		}

		for _, update := range updates {
			if update.UpdateID >= config.Offset {
				config.Offset = update.UpdateID + 1
				go bot.handleUpdate(&update)
			}
		}
	}
}
