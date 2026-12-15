package bots

import (
	"Topicgram/i18n"
	"Topicgram/model"
	"Topicgram/services/captcha"
	"crypto/rand"
	"encoding/binary"
	"fmt"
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
	prompt, err := bot.sendChallenge(msg, chat, topic.ChallangeId)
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

func (bot *Bot) sendChallenge(msg *botapi.Message, chat botapi.BaseChat, challenge uint64) (botapi.Message, error) {
	if app := bot.captcha.MiniApp; app != nil {
		button := "Open verification"
		text := fmt.Sprintf("Please verify within %d seconds. You can choose any available method.", bot.captcha.Timeout)
		if strings.HasPrefix(msg.From.LanguageCode, "zh") {
			button = "打开验证"
			text = fmt.Sprintf("请选择任意可用方式，在 %d 秒内完成验证。", bot.captcha.Timeout)
		}
		chat.ReplyMarkup = map[string]any{"inline_keyboard": [][]map[string]any{{{
			"text": button, "web_app": map[string]string{"url": fmt.Sprintf("%s/verify/?challenge=%d", app.PublicURL, challenge)},
		}}}}
		return bot.Send(botapi.MessageConfig{BaseChat: chat, Text: text})
	}
	translator := i18n.GetOrDefault(msg.From.LanguageCode)
	problem, keyboard := captcha.NewMath(bot.Token, challenge)
	chat.ReplyMarkup = keyboard
	text, entities := translator.Captcha(translator.CaptchaMath(bot.captcha.Duration(), problem))
	return bot.Send(botapi.MessageConfig{BaseChat: chat, Text: text, Entities: entities})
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
