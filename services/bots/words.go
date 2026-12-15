package bots

import (
	. "Topicgram/database"
	"Topicgram/model"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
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

func wordReason(word model.Word) string {
	if word.Reason == "" {
		return ""
	}
	return " · 原因「" + word.Reason + "」"
}

func (list *wordList) page(argument string) string {
	const size = 6
	pages := max(1, (len(list.entries)+size-1)/size)
	page, _ := strconv.Atoi(argument)
	page = min(pages, max(1, page))
	start := (page - 1) * size
	var text strings.Builder
	fmt.Fprintf(&text, "%s · 共 %d 个 · 第 %d/%d 页\n", list.label, len(list.entries), page, pages)
	for _, word := range list.entries[start:min(start+size, len(list.entries))] {
		fmt.Fprintf(&text, "\n• %s%s", word.Term, wordReason(word))
	}
	fmt.Fprintf(&text, "\n\n/%[1]sadd 词组 | 原因（选填）\n/%[1]sdel 词组\n/%[1]slist 页码", list.prefix)
	return text.String()
}

func (list *wordList) manage(command, argument string) string {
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
		return "请提供单行词组，最多 100 个字符。"
	}
	if utf8.RuneCountInString(reason) > 200 {
		return "原因最多 200 个字符。"
	}
	index := list.index(term)
	if action == "del" {
		if index < 0 {
			return "未找到该词。"
		}
		if err := DB().Delete(list.model, list.entries[index].Id).Error; err != nil {
			return "删除失败，请检查数据库。"
		}
		list.entries = slices.Delete(list.entries, index, index+1)
		return "已删除" + list.label + "。"
	}
	if index >= 0 {
		word := &list.entries[index]
		if !setReason || word.Reason == reason {
			return "该词已在列表中。"
		}
		if err := DB().Model(list.model).Where("id = ?", word.Id).Update("reason", reason).Error; err != nil {
			return "更新失败，请检查数据库。"
		}
		word.Reason = reason
		return "已更新" + list.label + "的原因。"
	}
	word := model.Word{Term: term, Reason: reason}
	if err := DB().Model(list.model).Create(&word).Error; err != nil {
		return "添加失败，请检查数据库。"
	}
	list.entries = append(list.entries, word)
	return "已添加" + list.label + "。"
}
