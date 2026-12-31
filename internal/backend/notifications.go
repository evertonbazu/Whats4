package backend

import (
	"time"

	"github.com/evertonbazu/whats4/internal/i18n"
	"github.com/evertonbazu/whats4/internal/model"
	"github.com/evertonbazu/whats4/internal/settings"
)

// notifyState is what notifyRule needs besides the message and its chat.
type notifyState struct {
	Live       bool      // a live message (history sync never notifies)
	Focused    bool      // the main window has focus
	ActiveChat string    // the chat open in the window ("" = none)
	Now        time.Time // for timed mutes
}

// notifyRule decides whether an incoming message is announced
// (EventNotify): the message is live, not our own (sent from another
// device), a kind worth announcing, in a chat that is not a channel or
// broadcast, not archived and not muted, and not already on screen (window
// focused with that chat open). The global switch is not part of the rule:
// it only hides the banner, which the UI decides from
// Settings.MessageNotifications, while the incoming sound follows
// Settings.IncomingSounds either way. Pure.
func notifyRule(m model.Message, c model.Chat, s notifyState) bool {
	switch {
	case !s.Live, m.FromMe, m.Kind.IsNotice():
		return false
	case m.Kind == model.KindPoll, m.Kind == model.KindUnsupported, m.Kind == model.KindDeleted, m.Deleted:
		return false
	case c.Kind == model.ChatNewsletter, c.Kind == model.ChatBroadcast:
		return false
	case c.Archived, chatMuted(c, s.Now):
		return false
	case s.Focused && s.ActiveChat != "" && s.ActiveChat == m.ChatID:
		return false
	}
	return true
}

// chatMuted reports whether c is muted at now: forever (zero MutedUntil)
// or until a time still in the future.
func chatMuted(c model.Chat, now time.Time) bool {
	return c.Muted && (c.MutedUntil.IsZero() || c.MutedUntil.After(now))
}

// notificationFor builds the notification of message m in chat c: the
// chat's name as title; in groups the body names the sender. With
// notification previews off (settings.ShowPreviews) the body is just
// "New message".
func notificationFor(m model.Message, c model.Chat) model.Notification {
	title := c.Name
	if title == "" {
		title = m.SenderName
	}
	if title == "" {
		title = i18n.T("New message")
	}
	if !settings.ShowPreviews() {
		// Previews off: nothing of the message (nor its sender) shows.
		return model.Notification{ChatID: m.ChatID, MessageID: m.ID, Title: title, Body: i18n.T("New message")}
	}
	body := previewText(m)
	if c.Kind != model.ChatDirect && m.SenderName != "" && m.SenderName != title {
		body = m.SenderName + ": " + body
	}
	return model.Notification{ChatID: m.ChatID, MessageID: m.ID, Title: title, Body: body}
}

// NotificationsEnabled reports the global desktop notification switch.
func (b *Backend) NotificationsEnabled() bool { return settings.GetNotificationsEnabled() }

// SetNotificationsEnabled flips the global notification switch, persists
// it (app_settings.json), publishes EventNotificationsToggled; EventSettingsChanged follows so an open
// Settings page shows the new state.
// Performs disk I/O; never call it on the GTK main thread.
func (b *Backend) SetNotificationsEnabled(enabled bool) error {
	if err := settings.SetNotificationsEnabled(enabled); err != nil {
		return err
	}
	b.notificationsToggled(enabled)
	b.publishSettings(b.localSettings())
	return nil
}

// notificationsToggled announces a persisted switch change.
func (b *Backend) notificationsToggled(enabled bool) {
	b.publish(model.Event{Type: model.EventNotificationsToggled, Enabled: enabled})
}
