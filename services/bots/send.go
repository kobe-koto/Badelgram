package bots

import (
	"Topicgram/i18n"
	"slices"
	"strings"

	botapi "github.com/OvyFlash/telegram-bot-api"
)

func (bot *BotAPI) sendSuccess(baseChat botapi.BaseChat, translator i18n.Translator) error {
	text, entities := translator.Success()
	_, err := bot.Send(botapi.MessageConfig{
		BaseChat: baseChat,
		Text:     text,
		Entities: entities,
	})
	return err
}

func (bot *Bot) getWelcome(translator i18n.Translator, user_id int64) (string, []botapi.MessageEntity) {
	return translator.Welcome(false, "")
}

func (bot *Bot) sendWelcome(baseChat botapi.BaseChat, translator i18n.Translator, user_id int64) error {
	text, entities := bot.getWelcome(translator, user_id)
	_, err := bot.Send(botapi.MessageConfig{
		BaseChat: baseChat,
		Text:     text,
		Entities: entities,
	})
	return err
}

func (bot *BotAPI) sendCaptchaCompleted(baseChat botapi.BaseChat, translator i18n.Translator) error {
	text, entities := translator.CaptchaCompleted()
	messageConfig := botapi.MessageConfig{
		BaseChat: baseChat,
		Text:     text,
		Entities: entities,
	}

	_, err := bot.Send(messageConfig)
	return err
}

func (bot *BotAPI) sendBanned(baseChat botapi.BaseChat, language string, contentRisk bool) error {
	text := "You have been banned because your chat content or account characteristics triggered risk control rules."
	if contentRisk {
		text = "You have been banned because your chat content triggered risk control rules."
	}
	if strings.HasPrefix(language, "zh") {
		text = "由于聊天内容或账号特征触发风控规则，你已被封禁。"
		if contentRisk {
			text = "由于聊天内容触发风控规则，你已被封禁。"
		}
	}
	_, err := bot.Send(botapi.MessageConfig{
		BaseChat: baseChat,
		Text:     text,
	})
	return err
}

func (bot *BotAPI) sendUnbanned(baseChat botapi.BaseChat, language string) error {
	text := "The administrator has unbanned you. You can send messages again."
	if strings.HasPrefix(language, "zh") {
		text = "管理员已解除你的封禁，你可以重新发送消息了。"
	}
	_, err := bot.Send(botapi.MessageConfig{
		BaseChat: baseChat,
		Text:     text,
	})
	return err
}

func (bot *BotAPI) sendBlocked(baseChat botapi.BaseChat, translator i18n.Translator, user_id int64) error {
	text, entities := translator.Blocked(user_id)
	_, err := bot.Send(botapi.MessageConfig{
		BaseChat: baseChat,
		Text:     text,
		Entities: entities,
	})
	return err
}

func (bot *BotAPI) sendTerminated(baseChat botapi.BaseChat, translator i18n.Translator) error {
	text, entities := translator.Terminated()
	_, err := bot.Send(botapi.MessageConfig{
		BaseChat: baseChat,
		Text:     text,
		Entities: entities,
	})
	return err
}

func (bot *BotAPI) sendSender(baseChat botapi.BaseChat, translator i18n.Translator, user *botapi.User) (botapi.Message, error) {
	chat, err := bot.GetChat(botapi.ChatInfoConfig{
		ChatID: user.ID,
	})
	if err != nil {
		return botapi.Message{}, err
	}

	text, entities, markup := translator.Sender(user, &chat)
	baseChat.ReplyMarkup = markup
	if chat.Photo != nil {
		photos, err := bot.GetUserProfilePhotos(botapi.UserProfilePhotosConfig{
			UserID: user.ID,
			Limit:  1,
		})
		if err != nil {
			goto textOnly
		}

		if len(photos.Photos) < 1 || len(photos.Photos[0]) < 1 {
			goto textOnly
		}

		photo := slices.MaxFunc(photos.Photos[0], func(a, b botapi.PhotoSize) int {
			return a.FileSize - b.FileSize
		})
		return bot.Send(botapi.PhotoConfig{
			BaseChat:        baseChat,
			File:            botapi.FileID(photo.FileID),
			Caption:         text,
			CaptionEntities: entities,
		})
	}

textOnly:
	return bot.Send(botapi.MessageConfig{
		BaseChat: baseChat,
		Text:     text,
		Entities: entities,
	})
}

func (bot *BotAPI) sendCaptchaCompletedNotify(baseChat botapi.BaseChat, translator i18n.Translator) error {
	text, entities := translator.CaptchaCompletedNotify()
	messageConfig := botapi.MessageConfig{
		BaseChat: baseChat,
		Text:     text,
		Entities: entities,
	}

	_, err := bot.Send(messageConfig)
	return err
}

func (bot *BotAPI) sendBanUser(baseChat botapi.BaseChat, translator i18n.Translator, user_id int64) error {
	text, entities := translator.BanUser(user_id)
	_, err := bot.Send(botapi.MessageConfig{
		BaseChat: baseChat,
		Text:     text,
		Entities: entities,
	})
	return err
}

func (bot *BotAPI) sendUnbanUser(baseChat botapi.BaseChat, translator i18n.Translator, user_id int64) error {
	text, entities := translator.UnbanUser(user_id)
	_, err := bot.Send(botapi.MessageConfig{
		BaseChat: baseChat,
		Text:     text,
		Entities: entities,
	})
	return err
}
