package bots

import (
	. "Badelgram/database"
	"Badelgram/i18n"
	"Badelgram/model"
	"Badelgram/services/captcha"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"strings"
	"time"

	botapi "github.com/OvyFlash/telegram-bot-api"
	"gitlab.com/CoiaPrant/clog"
	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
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
	prompt, err := bot.sendChallenge(msg, chat, topic.ChallangeId, topic.RiskTerm != "")
	if err != nil {
		return
	}
	topic.UserId = msg.From.ID
	topic.Verification = model.VerificationNotCompleted
	topic.ChallangeSent = time.Now().Unix()
	topic.LanguageCode = msg.From.LanguageCode
	topic.PromptId = prompt.MessageID
	topic.WebPrompt = bot.captcha.MiniApp != nil
	topic.ReviewId = 0
	topic.ReviewThread = 0
	topic.ReviewName = strings.Join(strings.Fields(msg.From.FirstName+" "+msg.From.LastName), " ")
	topic.ReviewUsername = msg.From.UserName
	topic.ReviewPhoto = false
	if err := saveTopic(topic); err != nil {
		bot.deletePrompt(topic)
		bot.sendDatabaseError(botapi.BaseChat{ChatID: topic.UserId}, translator, err)
		return
	}
	bot.deletePrompt(&previous)
	bot.closeReview(previous, model.ReviewStatusRechallenged)
	bot.sendReview(topic)
}

func (bot *Bot) sendChallenge(msg *botapi.Message, chat botapi.BaseChat, challenge uint64, contentRisk bool) (botapi.Message, error) {
	translator := i18n.GetOrDefault(msg.From.LanguageCode)
	builder := formatter.NewBuilder()
	builder.Textln(translator.CaptchaRiskNotice(contentRisk)).EOL()
	if app := bot.captcha.MiniApp; app != nil {
		builder.AppendBuilder(translator.CaptchaMiniApp(int(bot.captcha.Timeout)))
		chat.ReplyMarkup = map[string]any{"inline_keyboard": [][]map[string]any{{{
			"text": translator.CaptchaMiniAppButton(), "web_app": map[string]string{"url": fmt.Sprintf("%s/verify/?challenge=%d", app.PublicURL, challenge)},
		}}}}
	} else {
		problem, keyboard := captcha.NewMath(bot.Token, challenge)
		chat.ReplyMarkup = keyboard
		builder.AppendBuilder(translator.CaptchaMath(bot.captcha.Duration(), problem))
	}
	text, entities := builder.Build()
	return bot.Send(botapi.MessageConfig{BaseChat: chat, Text: text, Entities: entities})
}

func (bot *Bot) deletePrompt(topic *model.Topic) {
	if topic.PromptId != 0 {
		bot.Request(botapi.DeleteMessageConfig{
			ChatConfig: botapi.ChatConfig{ChatID: topic.UserId}, MessageID: topic.PromptId,
		})
	}
}

func (bot *Bot) completeVerification(topic *model.Topic, method model.VerificationMethod) error {
	pending := *topic
	topic.MarkVerified()
	if topic.RiskDigest != "" {
		topic.RiskUntil = time.Now().Unix() + int64(bot.captcha.Timeout)
	}
	if err := saveTopic(topic); err != nil {
		return err
	}
	bot.deletePrompt(&pending)
	bot.closeReviewWith(pending, model.ReviewStatusPassed, method)
	bot.sendCaptchaCompleted(botapi.BaseChat{ChatID: topic.UserId}, i18n.GetOrDefault(topic.LanguageCode))
	if topic.TopicId != 0 {
		bot.sendCaptchaCompletedNotify(botapi.BaseChat{ChatID: bot.GroupId, MessageThreadID: topic.TopicId}, i18n.GetOrDefault(bot.LanguageCode), method)
	}
	return nil
}

func (bot *Bot) sendRetry(chat botapi.BaseChat, language string, failed bool, contentRisk bool) {
	translator := i18n.GetOrDefault(language)
	builder := formatter.NewBuilder()
	builder.Textln(translator.CaptchaRiskNotice(contentRisk)).EOL()
	builder.AppendBuilder(translator.CaptchaRetry(failed))
	text, entities := builder.Build()
	bot.Send(botapi.MessageConfig{BaseChat: chat, Text: text, Entities: entities})
}

func ExpireChallenges() {
	cutoff := time.Now().Unix() - int64(bot.captcha.Timeout)
	var pending []model.Topic
	err := DB().Where("verification = ? AND challange_sent > 0 AND challange_sent <= ?", model.VerificationNotCompleted, cutoff).
		Limit(100).Find(&pending).Error
	if err != nil {
		clog.Errorf("Unable to load expired challenges: %s", err)
		return
	}
	for _, topic := range pending {
		bot.expireChallenge(topic)
	}
}

func (bot *Bot) expireChallenge(topic model.Topic) {
	bot.bot.RLock()
	defer bot.bot.RUnlock()
	bot.topic.Lock()
	defer bot.topic.Unlock()
	result := DB().Model(&model.Topic{}).Where("id = ? AND verification = ? AND challange_id = ? AND challange_sent = ?",
		topic.Id, model.VerificationNotCompleted, topic.ChallangeId, topic.ChallangeSent).
		Updates(map[string]any{"challange_sent": 0, "prompt_id": 0})
	if result.Error != nil {
		clog.Errorf("Unable to expire challenge: %s", result.Error)
		return
	}
	if result.RowsAffected == 0 || topic.PromptId == 0 || topic.IsBan {
		return
	}
	bot.deletePrompt(&topic)
	bot.updateReview(&topic, model.ReviewStatusExpired)
	bot.sendRetry(botapi.BaseChat{ChatID: topic.UserId}, topic.LanguageCode, true, topic.RiskTerm != "")
}
