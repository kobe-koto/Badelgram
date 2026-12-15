package bots

import (
	. "Topicgram/database"
	"Topicgram/i18n"
	"Topicgram/model"
	"crypto/sha256"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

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

func (bot *Bot) handleManagement(msg *botapi.Message) bool {
	review := bot.isReviewTopic(msg.MessageThreadID)
	command, argument, _ := strings.Cut(strings.TrimSpace(msg.Text), " ")
	command = strings.TrimSuffix(command, "@"+bot.Self.UserName)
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
	case "/riskadd", "/riskdel", "/risklist", "/topicid", "/approve":
	default:
		return review
	}
	chat := botapi.BaseChat{ChatID: bot.GroupId, MessageThreadID: msg.MessageThreadID}
	if msg.From == nil || !bot.isAdmin(msg.From.ID) {
		bot.Send(botapi.MessageConfig{BaseChat: chat, Text: "仅群主或管理员可用，请使用个人身份操作。"})
		return true
	}
	argument = strings.TrimSpace(argument)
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
	bot.Send(botapi.MessageConfig{BaseChat: chat, Text: result})
	return true
}

func (bot *Bot) manageWords(command, argument string) string {
	bot.topic.Lock()
	defer bot.topic.Unlock()

	if command == "/risklist" {
		const size = 15
		pages := max(1, (len(bot.riskWords)+size-1)/size)
		page, _ := strconv.Atoi(argument)
		page = min(pages, max(1, page))
		start := (page - 1) * size
		var text strings.Builder
		fmt.Fprintf(&text, "高风险词 · 共 %d 个 · 第 %d/%d 页\n", len(bot.riskWords), page, pages)
		for _, word := range bot.riskWords[start:min(start+size, len(bot.riskWords))] {
			fmt.Fprintf(&text, "\n• %s", word.Term)
		}
		text.WriteString("\n\n/riskadd 词语\n/riskdel 词语\n/risklist 页码")
		return text.String()
	}
	term := strings.ToLower(argument)
	if term == "" || utf8.RuneCountInString(term) > 100 || strings.ContainsAny(term, "\r\n\x00") {
		return "请在命令后加空格和一个词组，最多 100 个字符。"
	}
	index := slices.IndexFunc(bot.riskWords, func(word model.RiskWord) bool { return word.Term == term })
	if command == "/riskdel" {
		if index < 0 {
			return "未找到该词。"
		}
		if err := DB().Delete(&bot.riskWords[index]).Error; err != nil {
			return "删除失败，请检查数据库。"
		}
		bot.riskWords = slices.Delete(bot.riskWords, index, index+1)
		return "已删除高风险词。"
	}
	if index >= 0 {
		return "该词已在列表中。"
	}
	word := model.RiskWord{Term: term}
	if err := DB().Create(&word).Error; err != nil {
		return "添加失败，请检查数据库。"
	}
	bot.riskWords = append(bot.riskWords, word)
	return "已添加高风险词。"
}

func (bot *Bot) checkRisk(msg *botapi.Message, group *MediaGroup, chat botapi.BaseChat, topic *model.Topic) bool {
	if len(bot.riskWords) == 0 {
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
	for _, word := range bot.riskWords {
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
	chat := botapi.BaseChat{ChatID: bot.GroupId, MessageThreadID: bot.captcha.ReviewTopicId}
	chat.ReplyMarkup = reviewKeyboard(topic)
	card, err := bot.Send(botapi.MessageConfig{BaseChat: chat, Text: reviewText(topic, "待审核")})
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

func reviewText(topic *model.Topic, status string) string {
	reason := "首次验证"
	if topic.RiskTerm != "" {
		reason = "命中高风险词「" + topic.RiskTerm + "」"
	}
	return fmt.Sprintf("%s · %s\n用户 ID %d", status, reason, topic.UserId)
}

func (bot *Bot) updateReview(topic *model.Topic, status string) {
	if topic.ReviewId == 0 {
		return
	}
	keyboard := reviewKeyboard(topic)
	bot.Request(botapi.EditMessageTextConfig{
		BaseEdit: botapi.BaseEdit{ChatID: bot.GroupId, MessageID: topic.ReviewId, ReplyMarkup: &keyboard},
		Text:     reviewText(topic, status),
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
