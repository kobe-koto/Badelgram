package bots

import (
	. "Badelgram/database"
	"Badelgram/i18n"
	"Badelgram/model"
	"crypto/sha256"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	botapi "github.com/OvyFlash/telegram-bot-api"
	"gitlab.com/CoiaPrant/clog"
	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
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
	return strings.ToLower(command), target, argument
}

func (bot *Bot) listForCommand(command string) *wordList {
	switch command {
	case "/riskadd", "/riskdel", "/risklist":
		return &bot.riskWords
	case "/banadd", "/bandel", "/banlist":
		return &bot.banWords
	}
	return nil
}

func (bot *Bot) handleManagement(msg *botapi.Message) bool {
	review := bot.isReviewTopic(msg.MessageThreadID)
	command, target, argument := managementCommand(msg)
	list := bot.listForCommand(command)
	if target != "" && !strings.EqualFold(target, bot.Self.UserName) {
		return review || list != nil
	}
	switch command {
	case "/ban", "/unban", "/terminate":
		if review {
			return true
		}
		if msg.From != nil && bot.isAdmin(msg.From.ID) {
			return false
		}
		bot.Send(botapi.MessageConfig{
			BaseChat: botapi.BaseChat{ChatID: bot.GroupId, MessageThreadID: msg.MessageThreadID},
			Text:     i18n.GetOrDefault(bot.LanguageCode).Management_AdminOnly(),
		})
		return true
	case "/topicid", "/approve":
	default:
		if list == nil {
			return review
		}
	}
	translator := i18n.GetOrDefault(bot.LanguageCode)
	chat := botapi.BaseChat{ChatID: bot.GroupId, MessageThreadID: msg.MessageThreadID}
	if msg.From == nil || !bot.isAdmin(msg.From.ID) {
		bot.Send(botapi.MessageConfig{BaseChat: chat, Text: translator.Management_AdminOnly()})
		return true
	}
	builder := formatter.NewBuilder()
	switch command {
	case "/topicid":
		builder.AppendFrom(translator.Management_TopicId(msg.MessageThreadID))
	case "/approve":
		userID, err := strconv.ParseInt(argument, 10, 64)
		if !review || err != nil || userID <= 0 {
			builder.AppendFrom(translator.Management_ApproveUsage())
		} else {
			builder.Text(bot.approve(userID, 0, 0, model.VerificationMethodReviewCommand))
		}
	default:
		builder = bot.manageWords(list, command, argument)
	}
	text, entities := builder.Build()
	chat.ProtectContent = true
	bot.Send(botapi.MessageConfig{BaseChat: chat, Text: text, Entities: entities, LinkPreviewOptions: botapi.LinkPreviewOptions{IsDisabled: true}})
	return true
}

func (bot *Bot) checkBan(msg *botapi.Message, text string, chat botapi.BaseChat, topic *model.Topic) bool {
	if topic.IsBan {
		bot.sendBanned(chat, msg.From.LanguageCode, topic.BanReason)
		return true
	}
	word := bot.banWords.match(text)
	if word == nil {
		return false
	}
	topic.UserId = msg.From.ID
	topic.LanguageCode = msg.From.LanguageCode
	translator := i18n.GetOrDefault(topic.LanguageCode)
	if err := bot.banTopic(topic, model.BanReasonContent); err != nil {
		bot.sendDatabaseError(chat, translator, err)
		return true
	}
	bot.sendBanned(chat, topic.LanguageCode, model.BanReasonContent)
	if topic.TopicId != 0 {
		bot.Request(botapi.CloseForumTopicConfig{BaseForum: botapi.BaseForum{
			ChatConfig: botapi.ChatConfig{ChatID: bot.GroupId}, MessageThreadID: topic.TopicId,
		}})
	}
	text, entities := i18n.GetOrDefault(bot.LanguageCode).Management_AutoBanned(word.Term, word.Reason, topic.UserId)
	bot.Send(botapi.MessageConfig{
		BaseChat:           botapi.BaseChat{ChatID: bot.GroupId, MessageThreadID: bot.captcha.ReviewTopicId, ProtectContent: true},
		Text:               text,
		Entities:           entities,
		LinkPreviewOptions: botapi.LinkPreviewOptions{IsDisabled: true},
	})
	return true
}

func (bot *Bot) checkRisk(msg *botapi.Message, text string, chat botapi.BaseChat, topic *model.Topic) bool {
	word := bot.riskWords.match(text)
	if word == nil {
		return false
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
	chat.ReplyMarkup = bot.reviewKeyboard(topic)
	card, photo, err := bot.sendReviewCard(chat, topic)
	if err != nil {
		return
	}
	topic.ReviewId = card.MessageID
	topic.ReviewThread = bot.captcha.ReviewTopicId
	topic.ReviewPhoto = photo
	if err := saveTopic(topic); err != nil {
		clog.Errorf("Unable to save review card: %s", err)
		bot.closeReview(*topic, model.ReviewStatusSaveFailed)
	}
}

func (bot *Bot) sendReviewCard(chat botapi.BaseChat, topic *model.Topic) (botapi.Message, bool, error) {
	text, entities := bot.reviewText(topic, model.ReviewStatusPending, model.VerificationMethodUnknown)
	photos, err := bot.GetUserProfilePhotos(botapi.UserProfilePhotosConfig{UserID: topic.UserId, Limit: 1})
	if err == nil && len(photos.Photos) > 0 {
		var photo botapi.PhotoSize
		for _, candidate := range photos.Photos[0] {
			if candidate.FileID != "" && (photo.FileID == "" || candidate.Width*candidate.Height > photo.Width*photo.Height) {
				photo = candidate
			}
		}
		if photo.FileID != "" {
			card, err := bot.Send(botapi.PhotoConfig{BaseChat: chat, File: botapi.FileID(photo.FileID), Caption: text, CaptionEntities: entities})
			if err == nil {
				return card, true, nil
			}
		}
	}
	card, err := bot.Send(botapi.MessageConfig{BaseChat: chat, Text: text, Entities: entities, LinkPreviewOptions: botapi.LinkPreviewOptions{IsDisabled: true}})
	return card, false, err
}

func (bot *Bot) reviewKeyboard(topic *model.Topic) botapi.InlineKeyboardMarkup {
	translator := i18n.GetOrDefault(bot.LanguageCode)
	data := fmt.Sprintf("approve:%d:%d", topic.UserId, topic.ChallangeId)
	return botapi.NewInlineKeyboardMarkup(botapi.NewInlineKeyboardRow(
		botapi.NewInlineKeyboardButtonData(translator.ReviewApproveButton(), data),
		botapi.NewInlineKeyboardButtonURL(translator.ReviewProfileButton(), fmt.Sprintf("tg://user?id=%d", topic.UserId)),
	))
}

func (bot *Bot) reviewText(topic *model.Topic, status model.ReviewStatus, method model.VerificationMethod) (string, []botapi.MessageEntity) {
	card := model.ReviewCard{
		Status:   status,
		Method:   method,
		UserId:   topic.UserId,
		Name:     topic.ReviewName,
		Username: topic.ReviewUsername,
		RiskTerm: topic.RiskTerm,
	}
	if topic.RiskTerm != "" {
		if index := bot.riskWords.index(topic.RiskTerm); index >= 0 {
			card.RiskReason = bot.riskWords.entries[index].Reason
		}
	}
	return i18n.GetOrDefault(bot.LanguageCode).ReviewCard(card)
}

func (bot *Bot) updateReview(topic *model.Topic, status model.ReviewStatus) {
	keyboard := bot.reviewKeyboard(topic)
	bot.editReview(topic, status, model.VerificationMethodUnknown, keyboard)
}

func (bot *Bot) closeReview(topic model.Topic, status model.ReviewStatus) {
	bot.closeReviewWith(topic, status, model.VerificationMethodUnknown)
}

func (bot *Bot) closeReviewWith(topic model.Topic, status model.ReviewStatus, method model.VerificationMethod) {
	bot.editReview(&topic, status, method, botapi.InlineKeyboardMarkup{InlineKeyboard: [][]botapi.InlineKeyboardButton{}})
}

func (bot *Bot) editReview(topic *model.Topic, status model.ReviewStatus, method model.VerificationMethod, keyboard botapi.InlineKeyboardMarkup) {
	if topic.ReviewId == 0 {
		return
	}
	edit := botapi.BaseEdit{ChatID: bot.GroupId, MessageID: topic.ReviewId, ReplyMarkup: &keyboard}
	text, entities := bot.reviewText(topic, status, method)
	if topic.ReviewPhoto {
		bot.Request(botapi.EditMessageCaptionConfig{BaseEdit: edit, Caption: text, CaptionEntities: entities})
		return
	}
	bot.Request(botapi.EditMessageTextConfig{
		BaseEdit:           edit,
		Text:               text,
		Entities:           entities,
		LinkPreviewOptions: botapi.LinkPreviewOptions{IsDisabled: true},
	})
}

func (bot *Bot) handleReviewButton(callback *botapi.CallbackQuery) {
	msg := callback.Message
	if msg == nil || msg.Chat.ID != bot.GroupId || bot.captcha.ReviewTopicId == 0 || !strings.HasPrefix(callback.Data, "approve:") {
		return
	}
	translator := i18n.GetOrDefault(bot.LanguageCode)
	result := translator.Review_AdminOnly()
	if bot.isAdmin(callback.From.ID) {
		var userID int64
		var challenge uint64
		if _, err := fmt.Sscanf(callback.Data, "approve:%d:%d", &userID, &challenge); err != nil || challenge == 0 || msg.MessageID == 0 {
			result = translator.Review_InvalidCard()
		} else {
			result = bot.approve(userID, challenge, msg.MessageID, model.VerificationMethodReviewButton)
		}
	}
	bot.Request(botapi.NewCallback(callback.ID, result))
}

func (bot *Bot) approve(userID int64, challenge uint64, cardID int, method model.VerificationMethod) string {
	bot.bot.RLock()
	defer bot.bot.RUnlock()
	bot.topic.Lock()
	defer bot.topic.Unlock()

	translator := i18n.GetOrDefault(bot.LanguageCode)
	var topic model.Topic
	if err := DB().Where("user_id", userID).Find(&topic).Error; err != nil {
		return translator.Review_LoadFailed()
	}
	if topic.Id == 0 || topic.Verification != model.VerificationNotCompleted || topic.IsBan ||
		(cardID != 0 && (topic.ReviewId != cardID || !bot.isReviewTopic(topic.ReviewThread) || topic.ChallangeId != challenge)) {
		return translator.Review_NotPending()
	}
	if err := bot.completeVerification(&topic, method); err != nil {
		return translator.Review_SaveFailed()
	}
	return translator.Review_Approved(userID)
}
