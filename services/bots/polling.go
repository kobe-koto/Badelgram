package bots

import (
	"context"
	"time"

	botapi "github.com/OvyFlash/telegram-bot-api"
	"gitlab.com/CoiaPrant/clog"
)

func getUpdates(ctx context.Context, config botapi.UpdateConfig) {
	for {
		updates, err := bot.GetUpdatesWithContext(ctx, config)
		if err != nil {
			if ctx.Err() == nil {
				clog.Errorf("Failed to get updates (%s), retrying in 3 seconds...", err)
				time.Sleep(time.Second * 3)
				continue
			}
			return
		}

		for _, update := range updates {
			if update.UpdateID >= config.Offset {
				config.Offset = update.UpdateID + 1
				go bot.handleUpdate(&update)
			}
		}
	}
}
