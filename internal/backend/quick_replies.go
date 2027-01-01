package backend

import (
	"slices"
	"strings"
	"sync"

	"github.com/evertonbazu/whats4/internal/settings"
	"go.mau.fi/whatsmeow/types/events"
)

type quickRepliesKey struct{}

type quickRepliesState struct {
	mu    sync.Mutex
	items map[string]string
}

func (b *Backend) quickRepliesState() *quickRepliesState {
	return sessionValue(b.cur(), quickRepliesKey{}, func() *quickRepliesState {
		return &quickRepliesState{items: make(map[string]string)}
	})
}

// QuickReplies returns the current WhatsApp account's synchronized saved
// replies, filtered by the typed shortcut prefix.
func (b *Backend) QuickReplies(query string) []settings.QuickReply {
	s := b.quickRepliesState()
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]settings.QuickReply, 0, len(s.items))
	for shortcut, message := range s.items {
		if strings.HasPrefix(shortcut, query) {
			items = append(items, settings.QuickReply{Shortcut: shortcut, Message: message})
		}
	}
	slices.SortFunc(items, func(a, b settings.QuickReply) int { return strings.Compare(a.Shortcut, b.Shortcut) })
	return items
}

func (b *Backend) quickReplyAction(ev *events.AppState) {
	if ev == nil || ev.GetQuickReplyAction() == nil {
		return
	}
	a := ev.GetQuickReplyAction()
	shortcut := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(a.GetShortcut()), "/"))
	if shortcut == "" {
		return
	}
	s := b.quickRepliesState()
	s.mu.Lock()
	if a.GetDeleted() || strings.TrimSpace(a.GetMessage()) == "" {
		delete(s.items, shortcut)
	} else {
		s.items[shortcut] = a.GetMessage()
	}
	s.mu.Unlock()
}
