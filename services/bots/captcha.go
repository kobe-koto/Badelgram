package bots

import (
	"Topicgram/i18n"
	"Topicgram/model"
	"Topicgram/services/captcha"
	"crypto/rand"
	"encoding/binary"
	"strings"
	"time"

	botapi "github.com/OvyFlash/telegram-bot-api"
	"gitlab.com/CoiaPrant/clog"
)

const CAPTCHA_OLDER_USER_ID = 1000000000

func (bot *Bot) shouldSendCaptcha(msg *botapi.Message) bool {
	// Premium bypass
	if msg.From.IsPremium {
		clog.Debugf("[Bot %d] user %d is premium, bypass the captcha", bot.Self.ID, msg.From.ID)
		return false
	}

	// Older user bypass
	if msg.From.ID <= CAPTCHA_OLDER_USER_ID {
		clog.Debugf("[Bot %d] user %d is older user, bypass the captcha", bot.Self.ID, msg.From.ID)
		return false
	}

	chat, _ := bot.GetChat(botapi.ChatInfoConfig{
		ChatConfig: msg.Chat.ChatConfig(),
	})

	// NFT user bypass
	if len(chat.ActiveUsernames) > 1 {
		clog.Debugf("[Bot %d] user %d assigns NFT username %v, bypass the captcha", bot.Self.ID, msg.From.ID, chat.ActiveUsernames)
		return false
	}

	return true
}

func (bot *Bot) issueChallenge(msg *botapi.Message, chat botapi.BaseChat, topic *model.Topic) {
	translator := i18n.GetOrDefault(msg.From.LanguageCode)
	previous := *topic
	var random [8]byte
	rand.Read(random[:])
	topic.ChallangeId = binary.LittleEndian.Uint64(random[:])>>1 | 1
	problem, replyMarkup := captcha.NewMath(bot.Token, topic.ChallangeId)
	chat.ReplyMarkup = replyMarkup
	text, entities := translator.Captcha(translator.CaptchaMath(bot.captcha.Duration(), problem))
	prompt, err := bot.Send(botapi.MessageConfig{BaseChat: chat, Text: text, Entities: entities})
	if err != nil {
		return
	}
	topic.UserId = msg.From.ID
	topic.Verification = model.VerificationNotCompleted
	topic.ChallangeSent = time.Now().Unix()
	topic.LanguageCode = msg.From.LanguageCode
	topic.PromptId = prompt.MessageID
	topic.ReviewId = 0
	if err := saveTopic(topic); err != nil {
		bot.deletePrompt(topic)
		bot.sendDatabaseError(botapi.BaseChat{ChatID: topic.UserId}, translator, err)
		return
	}
	bot.deletePrompt(&previous)
	bot.closeReview(previous, "已重新出题")
	bot.sendReview(topic)
}

func (bot *Bot) deletePrompt(topic *model.Topic) {
	if topic.PromptId != 0 {
		bot.Request(botapi.DeleteMessageConfig{
			ChatConfig: botapi.ChatConfig{ChatID: topic.UserId}, MessageID: topic.PromptId,
		})
	}
}

func (bot *Bot) completeVerification(topic *model.Topic) error {
	pending := *topic
	topic.MarkVerified()
	if topic.RiskDigest != "" {
		topic.RiskUntil = time.Now().Unix() + int64(bot.captcha.Timeout)
	}
	if err := saveTopic(topic); err != nil {
		return err
	}
	bot.deletePrompt(&pending)
	bot.closeReview(pending, "已通过")
	bot.sendCaptchaCompleted(botapi.BaseChat{ChatID: topic.UserId}, i18n.GetOrDefault(topic.LanguageCode))
	if topic.TopicId != 0 {
		bot.sendCaptchaCompletedNotify(botapi.BaseChat{ChatID: bot.GroupId, MessageThreadID: topic.TopicId}, i18n.GetOrDefault(bot.LanguageCode))
	}
	return nil
}

func (bot *Bot) sendRetry(chat botapi.BaseChat, language string, failed bool) {
	text := "Please finish verification first. Send /retry once the challenge expires."
	if failed {
		text = "Verification failed or expired. Send /retry or resend your message to try again."
	}
	if strings.HasPrefix(language, "zh") {
		text = "请先完成验证。超时后可发送 /retry 重新验证。"
		if failed {
			text = "验证失败或已超时，发送 /retry 或重发消息即可重新验证。"
		}
	}
	bot.Send(botapi.MessageConfig{BaseChat: chat, Text: text})
}
