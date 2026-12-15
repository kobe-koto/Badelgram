package bots

import (
	. "Topicgram/database"
	"Topicgram/i18n"
	"Topicgram/model"
	"crypto/sha256"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	botapi "github.com/OvyFlash/telegram-bot-api"
	"gitlab.com/CoiaPrant/clog"
)

func (bot *Bot) isReviewTopic(thread int) bool {
	return thread > 0 && thread == bot.captcha.ReviewTopicId
}

func (bot *Bot) isAdmin(userID int64) bool {
	member, err := bot.GetChatMember(botapi.GetChatMemberConfig{
		ChatConfig: botapi.ChatConfig{ChatID: bot.GroupId}, UserID: userID,
	})
	return err == nil && (member.Status == "creator" || member.Status == "administrator")
}

func managementCommand(msg *botapi.Message) (string, string, string) {
	text := strings.TrimSpace(msg.Text)
	if text == "" {
		text = strings.TrimSpace(msg.Caption)
	}
	var argument string
	if index := strings.IndexFunc(text, unicode.IsSpace); index >= 0 {
		argument = strings.TrimSpace(text[index:])
		text = text[:index]
	}
	command, target, _ := strings.Cut(text, "@")
	return command, target, argument
}

func isWordCommand(msg *botapi.Message) bool {
	command, _, _ := managementCommand(msg)
	switch command {
	case "/riskadd", "/riskdel", "/risklist":
		return true
	}
	return false
}

func (bot *Bot) handleManagement(msg *botapi.Message) bool {
	review := bot.isReviewTopic(msg.MessageThreadID)
	command, target, argument := managementCommand(msg)
	if target != "" && !strings.EqualFold(target, bot.Self.UserName) {
		return review || isWordCommand(msg)
	}
	switch command {
	case "/unban":
		if review {
			return true
		}
		if msg.From != nil && bot.isAdmin(msg.From.ID) {
			return false
		}
		bot.Send(botapi.MessageConfig{
			BaseChat: botapi.BaseChat{ChatID: bot.GroupId, MessageThreadID: msg.MessageThreadID},
			Text:     "仅群主或管理员可以解封。",
		})
		return true
	case "/topicid", "/approve":
	default:
		if !isWordCommand(msg) {
			return review
		}
	}
	chat := botapi.BaseChat{ChatID: bot.GroupId, MessageThreadID: msg.MessageThreadID}
	if msg.From == nil || !bot.isAdmin(msg.From.ID) {
		bot.Send(botapi.MessageConfig{BaseChat: chat, Text: "仅群主或管理员可用，请使用个人身份操作。"})
		return true
	}
	var result string
	switch command {
	case "/topicid":
		result = fmt.Sprintf("当前话题 ID 为 %d。请使用独立话题作为审核区。", msg.MessageThreadID)
	case "/approve":
		userID, err := strconv.ParseInt(argument, 10, 64)
		if !review || err != nil || userID <= 0 {
			result = "请在审核话题使用 /approve 用户ID，或直接点击审核卡片。"
		} else {
			result = bot.approve(userID, 0, 0)
		}
	default:
		result = bot.manageWords(command, argument)
	}
	chat.ProtectContent = true
	bot.Send(botapi.MessageConfig{BaseChat: chat, Text: result, LinkPreviewOptions: botapi.LinkPreviewOptions{IsDisabled: true}})
	return true
}

func (bot *Bot) manageWords(command, argument string) string {
	bot.topic.Lock()
	defer bot.topic.Unlock()

	return bot.riskWords.manage(command, argument)
}

func (bot *Bot) checkRisk(msg *botapi.Message, group *MediaGroup, chat botapi.BaseChat, topic *model.Topic) bool {
	if len(bot.riskWords.entries) == 0 {
		return false
	}
	text := msg.Text + "\n" + msg.Caption
	if group != nil {
		var captions []string
		group.Lock()
		for _, item := range group.Messages {
			captions = append(captions, item.Caption)
		}
		group.Unlock()
		text = strings.Join(captions, "\n")
	}
	text = strings.ToLower(text)
	for _, word := range bot.riskWords.entries {
		if !strings.Contains(text, word.Term) {
			continue
		}
		digest := fmt.Sprintf("%x", sha256.Sum256([]byte(text)))
		if topic.RiskDigest == digest && topic.RiskUntil > time.Now().Unix() && topic.Verification == model.VerificationCompleted {
			topic.ClearRisk()
			if err := saveTopic(topic); err != nil {
				bot.sendDatabaseError(chat, i18n.GetOrDefault(msg.From.LanguageCode), err)
				return true
			}
			return false
		}
		topic.RiskDigest = digest
		topic.RiskTerm = word.Term
		topic.RiskUntil = 0
		bot.issueChallenge(msg, chat, topic)
		return true
	}
	return false
}

func (bot *Bot) sendReview(topic *model.Topic) {
	if bot.captcha.ReviewTopicId == 0 {
		if topic.TopicId != 0 {
			text, entities := i18n.GetOrDefault(bot.LanguageCode).CaptchaNotify()
			chat := botapi.BaseChat{ChatID: bot.GroupId, MessageThreadID: topic.TopicId}
			bot.Send(botapi.MessageConfig{BaseChat: chat, Text: text, Entities: entities})
		}
		return
	}
	chat := botapi.BaseChat{ChatID: bot.GroupId, MessageThreadID: bot.captcha.ReviewTopicId, ProtectContent: true}
	chat.ReplyMarkup = reviewKeyboard(topic)
	card, err := bot.Send(botapi.MessageConfig{BaseChat: chat, Text: bot.reviewText(topic, "待审核"), LinkPreviewOptions: botapi.LinkPreviewOptions{IsDisabled: true}})
	if err != nil {
		return
	}
	topic.ReviewId = card.MessageID
	topic.ReviewThread = bot.captcha.ReviewTopicId
	if err := saveTopic(topic); err != nil {
		clog.Errorf("Unable to save review card: %s", err)
		bot.closeReview(*topic, "保存失败，请用 /approve")
	}
}

func reviewKeyboard(topic *model.Topic) botapi.InlineKeyboardMarkup {
	data := fmt.Sprintf("approve:%d:%d", topic.UserId, topic.ChallangeId)
	return botapi.NewInlineKeyboardMarkup(botapi.NewInlineKeyboardRow(
		botapi.NewInlineKeyboardButtonData("✓ 通过 · Approve", data),
	))
}

func (bot *Bot) reviewText(topic *model.Topic, status string) string {
	reason := "首次验证"
	if topic.RiskTerm != "" {
		reason = "命中高风险词「" + topic.RiskTerm + "」"
		if index := bot.riskWords.index(topic.RiskTerm); index >= 0 {
			reason += wordReason(bot.riskWords.entries[index])
		}
	}
	return fmt.Sprintf("%s · %s\n用户 ID %d", status, reason, topic.UserId)
}

func (bot *Bot) updateReview(topic *model.Topic, status string) {
	if topic.ReviewId == 0 {
		return
	}
	keyboard := reviewKeyboard(topic)
	bot.Request(botapi.EditMessageTextConfig{
		BaseEdit:           botapi.BaseEdit{ChatID: bot.GroupId, MessageID: topic.ReviewId, ReplyMarkup: &keyboard},
		Text:               bot.reviewText(topic, status),
		LinkPreviewOptions: botapi.LinkPreviewOptions{IsDisabled: true},
	})
}

func (bot *Bot) closeReview(topic model.Topic, status string) {
	if topic.ReviewId == 0 {
		return
	}
	bot.Request(botapi.EditMessageTextConfig{
		BaseEdit: botapi.BaseEdit{ChatID: bot.GroupId, MessageID: topic.ReviewId},
		Text:     fmt.Sprintf("%s · 用户 ID %d", status, topic.UserId),
	})
}

func (bot *Bot) handleReviewButton(callback *botapi.CallbackQuery) {
	msg := callback.Message
	if msg == nil || msg.Chat.ID != bot.GroupId || bot.captcha.ReviewTopicId == 0 || !strings.HasPrefix(callback.Data, "approve:") {
		return
	}
	result := "仅管理员可审核。"
	if bot.isAdmin(callback.From.ID) {
		var userID int64
		var challenge uint64
		if _, err := fmt.Sscanf(callback.Data, "approve:%d:%d", &userID, &challenge); err != nil || challenge == 0 || msg.MessageID == 0 {
			result = "无效的审核卡片。"
		} else {
			result = bot.approve(userID, challenge, msg.MessageID)
		}
	}
	bot.Request(botapi.NewCallback(callback.ID, result))
}

func (bot *Bot) approve(userID int64, challenge uint64, cardID int) string {
	bot.bot.RLock()
	defer bot.bot.RUnlock()
	bot.topic.Lock()
	defer bot.topic.Unlock()

	var topic model.Topic
	if err := DB().Where("user_id", userID).Find(&topic).Error; err != nil {
		return "无法读取验证，请稍后重试。"
	}
	if topic.Id == 0 || topic.Verification != model.VerificationNotCompleted || topic.IsBan ||
		(cardID != 0 && (topic.ReviewId != cardID || !bot.isReviewTopic(topic.ReviewThread) || topic.ChallangeId != challenge)) {
		return "没有对应的待审核验证。"
	}
	if err := bot.completeVerification(&topic); err != nil {
		return "保存失败，请稍后重试。"
	}
	return fmt.Sprintf("已通过用户 %d 的验证。", userID)
}
