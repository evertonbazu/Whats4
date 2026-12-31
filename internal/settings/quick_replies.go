package settings

import (
	"errors"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const quickRepliesKey = "quickReplies"
const MaxQuickReplyShortcut = 32
const MaxQuickReplyMessage = 4096

type QuickReply struct {
	Shortcut string
	Message  string
}

// QuickReplyQuery accepts only a draft containing a single slash command.
func QuickReplyQuery(draft string) (string, bool) {
	query, ok := strings.CutPrefix(draft, "/")
	query = strings.ToLower(query)
	return query, ok && validQuickReplyShortcut(query)
}

func validQuickReplyShortcut(shortcut string) bool {
	return utf8.ValidString(shortcut) && utf8.RuneCountInString(shortcut) <= MaxQuickReplyShortcut &&
		strings.IndexFunc(shortcut, func(r rune) bool {
			return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_')
		}) == -1
}

// QuickReplies returns the current profile's templates in shortcut order.
func QuickReplies(query string) []QuickReply {
	raw, _ := Snapshot()[quickRepliesKey].(map[string]any)
	var replies []QuickReply
	for shortcut, data := range raw {
		if text, ok := data.(string); ok && strings.HasPrefix(shortcut, query) && validQuickReply(shortcut, text) {
			replies = append(replies, QuickReply{shortcut, text})
		}
	}
	sort.Slice(replies, func(i, j int) bool { return replies[i].Shortcut < replies[j].Shortcut })
	return replies
}

func validQuickReply(shortcut, text string) bool {
	return shortcut != "" && validQuickReplyShortcut(shortcut) && strings.TrimSpace(text) != "" &&
		utf8.ValidString(text) && utf8.RuneCountInString(text) <= MaxQuickReplyMessage && !strings.ContainsRune(text, 0)
}

// SaveQuickReply uses the same atomic settings persistence as other local
// preferences. It clones the nested map before publishing any changes.
func SaveQuickReply(shortcut, text string) error {
	shortcut = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(shortcut), "/"))
	if !validQuickReply(shortcut, text) {
		return errors.New("invalid quick reply")
	}
	return Update(func(data map[string]any) {
		raw, _ := data[quickRepliesKey].(map[string]any)
		next := make(map[string]any, len(raw)+1)
		for k, v := range raw {
			next[k] = v
		}
		next[shortcut] = text
		data[quickRepliesKey] = next
	})
}
