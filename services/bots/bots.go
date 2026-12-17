package bots

import (
	"Badelgram/i18n"
	"Badelgram/model"
	"Badelgram/services/verification"
	"Badelgram/utils"
	"context"
	"fmt"

	botapi "github.com/OvyFlash/telegram-bot-api"
	"gitlab.com/CoiaPrant/clog"
)

var (
	bot      *Bot
	shutdown context.CancelFunc
)

func Load(botConfig *model.BotConfig, captcha verification.Config) error {
	if err := captcha.Prepare(); err != nil {
		return err
	}
	var hook *webhook
	if botConfig.Webhook != nil {
		var err error
		if hook, err = newWebhook(botConfig.Webhook); err != nil {
			return err
		}
	}
	options := make([]botapi.BotAPIOption, 0, 3)
	options = append(options, botapi.WithHTTPClient(utils.BotClient))
	if clog.Level() == clog.LevelDebug {
		options = append(options,
			botapi.WithDebug(true),
			botapi.WithLogger(clog.Printer(2, "Bot", clog.LevelDebug)),
		)
	} else {
		options = append(options, botapi.WithLoggingDisabled())
	}

	b, err := botapi.NewBotAPIWithOptions(botConfig.Token, options...)
	if err != nil {
		return err
	}

	{
		chatConfig := botapi.ChatConfig{
			ChatID: botConfig.GroupId,
		}

		chat, err := b.GetChat(botapi.ChatInfoConfig{
			ChatConfig: chatConfig,
		})
		if err != nil {
			return err
		}

		if !chat.IsForum {
			return fmt.Errorf("[Group %d] Topic mode required", botConfig.GroupId)
		}

		member, err := b.GetChatMember(botapi.GetChatMemberConfig{
			ChatConfig: chatConfig,
			UserID:     b.Self.ID,
		})
		if err != nil {
			return err
		}

		if member.Status != "administrator" {
			return fmt.Errorf("[Group %d] Group administrator required", botConfig.GroupId)
		}

		if !member.CanDeleteMessages || !member.CanPinMessages || !member.CanManageTopics {
			return fmt.Errorf("[Group %d] Permissions (delete_messages, pin_messages, manage_topics) required", botConfig.GroupId)
		}
	}

	i18n.Range(func(code string, translator i18n.Translator) {
		if code != "" && len(code) != 2 {
			return
		}

		b.Request(botapi.SetMyCommandsConfig{
			Commands: []botapi.BotCommand{
				{Command: "ban", Description: translator.CommandDescription_Ban()},
				{Command: "unban", Description: translator.CommandDescription_Unban()},
				{Command: "terminate", Description: translator.CommandDescription_Terminate()},
				{Command: "risklist", Description: "高风险词列表 · Risk words"},
				{Command: "riskadd", Description: "添加高风险词或更新原因 · 词组 | 原因"},
				{Command: "riskdel", Description: "删除高风险词 · Remove risk word"},
				{Command: "banlist", Description: "封禁词列表 · Ban words"},
				{Command: "banadd", Description: "添加封禁词或更新原因 · 词组 | 原因"},
				{Command: "bandel", Description: "删除封禁词 · Remove ban word"},
				{Command: "topicid", Description: "查看当前话题 ID · Topic ID"},
				{Command: "approve", Description: "通过待审核验证 · Approve"},
			},
			Scope: &botapi.BotCommandScope{
				Type:   "chat",
				ChatID: botConfig.GroupId,
			},
			LanguageCode: code,
		})
	})

	bot = &Bot{
		BotConfig: botConfig,
		BotAPI:    NewBotAPI(b),
		captcha:   captcha,
		riskWords: wordList{prefix: "risk", label: "高风险词", model: &model.RiskWord{}},
		banWords:  wordList{prefix: "ban", label: "封禁词", model: &model.BanWord{}},
	}

	if err := bot.riskWords.load(); err != nil {
		return err
	}
	if err := bot.banWords.load(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	if hook != nil {
		hook.handle = bot.handleUpdate
	}
	if err := bot.startHTTP(ctx, hook); err != nil {
		cancel()
		return err
	}
	if hook != nil {
		if err := hook.register(b); err != nil {
			cancel()
			return err
		}
	} else {
		go getUpdates(ctx, botapi.UpdateConfig{}, botConfig.DeleteWebhookOnConflict)
	}
	shutdown = cancel

	clog.Success("[Bot] Load completed")
	return nil
}

func Shutdown() {
	shutdown()
	clog.Infof("[Bot] Shutdown")
}
