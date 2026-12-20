package bots

import (
	. "Badelgram/database"
	"Badelgram/i18n"
	"Badelgram/model"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	botapi "github.com/OvyFlash/telegram-bot-api"
	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
)

type wordList struct {
	prefix  string
	kind    model.WordList
	model   any
	entries []model.Word
}

func (list *wordList) load() error {
	return DB().Model(list.model).Order("id").Find(&list.entries).Error
}

func (list *wordList) index(term string) int {
	return slices.IndexFunc(list.entries, func(word model.Word) bool { return word.Term == term })
}

func (bot *Bot) wordText(msg *botapi.Message, group *MediaGroup) string {
	if len(bot.banWords.entries) == 0 && len(bot.riskWords.entries) == 0 {
		return ""
	}
	if group == nil {
		return strings.ToLower(msg.Text + "\n" + msg.Caption)
	}
	group.Lock()
	defer group.Unlock()
	captions := make([]string, 0, len(group.Messages))
	for _, item := range group.Messages {
		captions = append(captions, item.Caption)
	}
	return strings.ToLower(strings.Join(captions, "\n"))
}

func (list *wordList) match(text string) *model.Word {
	for index := range list.entries {
		word := &list.entries[index]
		if strings.Contains(text, word.Term) {
			return word
		}
	}
	return nil
}

func (list *wordList) page(translator i18n.Translator, argument string) *formatter.Builder {
	const size = 6
	pages := max(1, (len(list.entries)+size-1)/size)
	page, _ := strconv.Atoi(argument)
	page = min(pages, max(1, page))
	start := (page - 1) * size
	text, entities := translator.WordList_Page(list.kind, list.prefix, list.entries[start:min(start+size, len(list.entries))], page, pages, len(list.entries))
	return formatter.NewBuilder().AppendFrom(text, entities)
}

func (bot *Bot) manageWords(list *wordList, command, argument string) *formatter.Builder {
	bot.topic.Lock()
	defer bot.topic.Unlock()

	translator := i18n.GetOrDefault(bot.LanguageCode)
	builder := formatter.NewBuilder()
	action := strings.TrimPrefix(command, "/"+list.prefix)
	if action == "list" {
		return list.page(translator, argument)
	}
	term := argument
	var reason string
	var setReason bool
	if action == "add" {
		term, reason, setReason = strings.Cut(argument, "|")
		reason = strings.TrimSpace(reason)
	}
	term = strings.ToLower(strings.TrimSpace(term))
	if term == "" || utf8.RuneCountInString(term) > 100 || strings.ContainsAny(argument, "\r\n\x00") {
		return builder.Text(translator.WordList_InvalidTerm())
	}
	if utf8.RuneCountInString(reason) > 200 {
		return builder.Text(translator.WordList_ReasonTooLong())
	}
	index := list.index(term)
	if action == "del" {
		if index < 0 {
			return builder.Text(translator.WordList_NotFound())
		}
		if err := DB().Delete(list.model, list.entries[index].Id).Error; err != nil {
			return builder.Text(translator.WordList_DeleteFailed())
		}
		list.entries = slices.Delete(list.entries, index, index+1)
		return builder.Text(translator.WordList_Deleted(list.kind))
	}
	if index >= 0 {
		word := &list.entries[index]
		if !setReason || word.Reason == reason {
			return builder.Text(translator.WordList_Exists())
		}
		if err := DB().Model(list.model).Where("id = ?", word.Id).Update("reason", reason).Error; err != nil {
			return builder.Text(translator.WordList_UpdateFailed())
		}
		word.Reason = reason
		return builder.Text(translator.WordList_ReasonUpdated(list.kind))
	}
	word := model.Word{Term: term, Reason: reason}
	if err := DB().Model(list.model).Create(&word).Error; err != nil {
		return builder.Text(translator.WordList_AddFailed())
	}
	list.entries = append(list.entries, word)
	return builder.Text(translator.WordList_Added(list.kind))
}
