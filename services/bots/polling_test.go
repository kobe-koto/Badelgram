package bots

import (
	"errors"
	"fmt"
	"testing"

	botapi "github.com/OvyFlash/telegram-bot-api"
)

func TestIsWebhookConflict(t *testing.T) {
	conflict := &botapi.Error{Code: 409, Message: "Conflict: can't use getUpdates method while webhook is active; use deleteWebhook to delete the webhook first"}
	other := &botapi.Error{Code: 409, Message: "Conflict: terminated by other getUpdates request; make sure that only one bot instance is running"}
	var wrapped error = conflict
	if !isWebhookConflict(conflict) || !isWebhookConflict(fmt.Errorf("wrapped: %w", wrapped)) {
		t.Error("webhook conflict not detected")
	}
	if isWebhookConflict(other) || isWebhookConflict(errors.New("timeout")) {
		t.Error("non-webhook error treated as webhook conflict")
	}
}
