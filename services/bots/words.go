package bots

import (
	. "Topicgram/database"
	"Topicgram/model"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	botapi "github.com/OvyFlash/telegram-bot-api"
	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
)

type wordList struct {
	prefix  string
	label   string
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

func wordReason(word model.Word) string {
	if word.Reason == "" {
		return ""
	}
	return " · 原因「" + word.Reason + "」"
}

func (list *wordList) page(argument string) *formatter.Builder {
	const size = 6
	pages := max(1, (len(list.entries)+size-1)/size)
	page, _ := strconv.Atoi(argument)
	page = min(pages, max(1, page))
	start := (page - 1) * size
	builder := formatter.NewBuilder()
	builder.Textfln("%s · 共 %d 个 · 第 %d/%d 页", list.label, len(list.entries), page, pages)
	for _, word := range list.entries[start:min(start+size, len(list.entries))] {
		builder.Textf("\n• %s%s", word.Term, wordReason(word))
	}
	builder.EOL().EOL()
	builder.Codef("/%sadd 词组 | 原因", list.prefix).Textln("（选填）")
	builder.Codefln("/%sdel 词组", list.prefix)
	builder.Codef("/%slist 页码", list.prefix)
	return builder
}

func (bot *Bot) manageWords(list *wordList, command, argument string) *formatter.Builder {
	bot.topic.Lock()
	defer bot.topic.Unlock()

	builder := formatter.NewBuilder()
	action := strings.TrimPrefix(command, "/"+list.prefix)
	if action == "list" {
		return list.page(argument)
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
		return builder.Text("请提供单行词组，最多 100 个字符。")
	}
	if utf8.RuneCountInString(reason) > 200 {
		return builder.Text("原因最多 200 个字符。")
	}
	index := list.index(term)
	if action == "del" {
		if index < 0 {
			return builder.Text("未找到该词。")
		}
		if err := DB().Delete(list.model, list.entries[index].Id).Error; err != nil {
			return builder.Text("删除失败，请检查数据库。")
		}
		list.entries = slices.Delete(list.entries, index, index+1)
		return builder.Text("已删除", list.label, "。")
	}
	if index >= 0 {
		word := &list.entries[index]
		if !setReason || word.Reason == reason {
			return builder.Text("该词已在列表中。")
		}
		if err := DB().Model(list.model).Where("id = ?", word.Id).Update("reason", reason).Error; err != nil {
			return builder.Text("更新失败，请检查数据库。")
		}
		word.Reason = reason
		return builder.Text("已更新", list.label, "的原因。")
	}
	word := model.Word{Term: term, Reason: reason}
	if err := DB().Model(list.model).Create(&word).Error; err != nil {
		return builder.Text("添加失败，请检查数据库。")
	}
	list.entries = append(list.entries, word)
	return builder.Text("已添加", list.label, "。")
}
