package gtkui

// Desktop notifications. The backend decides which messages notify and
// publishes EventNotify; the UI shows each as a GNotification whose default
// action, app.open-chat, presents the window and opens the chat (on
// Windows as a native toast: notify_toast.go).

import (
	"log"
	"os"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"

	"github.com/evertonbazu/whats4/internal/model"
)

const (
	actionOpenChat = "open-chat" // app.open-chat(s chatID)
	notifyIDPrefix = "chat:"     // one notification per chat; a newer one replaces it
	notifyCategory = "im.received"
)

// notificationID is the GNotification ID of a chat's notification.
func notificationID(chatID string) string { return notifyIDPrefix + chatID }

var appNameOnce sync.Once

// scrubEnv unsets Options.TransientEnv once the variables have been read:
// GTK reads GSK_RENDERER when it creates its first renderer. Programs
// the app launches (link handlers) then get the user's own environment.
// Main thread.
func (u *ui) scrubEnv() {
	if len(u.opts.TransientEnv) == 0 {
		return
	}
	if !u.window.Realized() {
		u.window.ConnectRealize(func() { u.scrubEnv() })
		return
	}
	for _, k := range u.opts.TransientEnv {
		if err := os.Unsetenv(k); err != nil {
			log.Printf("env: unset %s: %v", k, err)
		}
	}
	u.opts.TransientEnv = nil
}

// installNotificationActions registers app.open-chat. Main thread.
func (u *ui) installNotificationActions(app *gtk.Application) {
	open := gio.NewSimpleAction(actionOpenChat, glib.NewVariantType("s"))
	open.ConnectActivate(func(p *glib.Variant) {
		if p == nil {
			return
		}
		u.openChatFromNotification(p.String())
	})
	app.AddAction(open)
	u.installToastActions()
}

// openChatFromNotification presents the window (also from the tray) and
// opens the chat. Main thread.
func (u *ui) openChatFromNotification(chatID string) {
	u.windowCommand(model.WindowShow)
	if chatID == "" || u.pages.VisibleChildName() != PageMain {
		return
	}
	u.sidebar.Select(chatID)
}

// notify announces n: the incoming sound when "Incoming sounds" is on
// (settings_sounds.go: throttled, silent in do-not-disturb), and a
// desktop notification with the chat's avatar as icon when "Message
// notifications" is on (the backend announces messages whatever that
// switch says, so the sound can play without banners). The avatar lookup
// runs off the main thread. Screenshot runs never notify.
func (u *ui) notify(n *model.Notification) {
	if n == nil || n.ChatID == "" || u.opts.Screenshot != "" {
		return
	}
	prefs := u.c.host().Prefs()
	if prefs.IncomingSounds {
		notifyPrefSound(u.c.host(), soundIncoming)
	}
	if !prefs.MessageNotifications {
		return
	}
	nn, epoch := *n, u.logouts
	go func() {
		avatar, err := u.b.AvatarPath(u.ctx, nn.ChatID)
		if err != nil {
			avatar = ""
		}
		if u.toasts != nil {
			reply := u.toastReplyable(nn)
			u.poster.post(func() { u.sendToast(nn, avatar, reply, epoch) })
			return
		}
		u.poster.post(func() { u.sendNotification(nn, avatar, epoch) })
	}()
}

// sendNotification sends the GNotification, unless the app is quitting or
// the account logged out since the notification was prepared (epoch is
// u.logouts at EventNotify). Main thread.
func (u *ui) sendNotification(n model.Notification, avatar string, epoch int) {
	if u.ctx.Err() != nil || epoch != u.logouts {
		return
	}
	title, body := notifyPrefText(n.Title, n.Body, false)
	gn := gio.NewNotification(title)
	gn.SetBody(body)
	gn.SetCategory(notifyCategory)
	gn.SetDefaultActionAndTarget("app."+actionOpenChat, glib.NewVariantString(n.ChatID))
	if avatar != "" {
		gn.SetIcon(gio.NewFileIcon(gio.NewFileForPath(avatar)))
	}
	notifyPrefSend(u.app, notificationID(n.ChatID), gn)
	u.recordNotified(n.ChatID, n.MessageID)
}

// recordNotified remembers the chat's shown notification (withdrawStale).
func (u *ui) recordNotified(chatID, messageID string) {
	if u.notified == nil {
		u.notified = map[string]string{}
	}
	u.notified[chatID] = messageID
}

// Caps of notification text, in runes: a title is a name, a body one
// preview line (previewText's cap).
const (
	notifyPrefTitleMax = 64
	notifyPrefBodyMax  = 120
)

// notifyPrefText is the one choke point for the text of message,
// reaction, security and summary notifications (names, previews and
// counts all come from other people): invalid UTF-8 is replaced; control
// and format characters (bidi overrides, zero-width and tag characters)
// are removed except the emoji joiner (U+200D) and the tags of a
// subdivision flag (the emoji variation selector U+FE0F is not a format
// character and stays); line breaks and other whitespace runs become one
// space; the title is capped at notifyPrefTitleMax runes and the body at
// notifyPrefBodyMax (then "…"), never inside a grapheme cluster.
// With bodyMarkup the body's & < > are escaped: the freedesktop
// notification spec lets servers read the body as markup (GLib's
// freedesktop backend passes it unchanged), while the summary is plain
// text. Pure.
func notifyPrefText(title, body string, bodyMarkup bool) (string, string) {
	title, body = notifyPrefClean(title, notifyPrefTitleMax), notifyPrefClean(body, notifyPrefBodyMax)
	if bodyMarkup {
		body = notifyPrefEscaper.Replace(body)
	}
	return title, body
}

var notifyPrefEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// notifyPrefMaxTags caps the tag characters of one emoji tag sequence
// (the longest RGI subdivision flag has 6, including the cancel tag).
const notifyPrefMaxTags = 32

// notifyPrefClean is notifyPrefText for one string capped at max runes.
// Tag characters (U+E0020–E007F) are kept only inside an emoji tag
// sequence: right after the black flag U+1F3F4 or a kept tag, at most
// notifyPrefMaxTags of them (subdivision flags such as Scotland's). The
// cap never splits a grapheme cluster (notifyPrefCut).
func notifyPrefClean(s string, max int) string {
	out := make([]rune, 0, len(s))
	space := false
	tags := -1 // tags kept in the current tag sequence; -1 outside one
	for _, r := range strings.ToValidUTF8(s, "\uFFFD") {
		if notifyPrefIsTag(r) {
			if tags < 0 || tags >= notifyPrefMaxTags || space || (r == 0xE007F && tags == 0) {
				continue
			}
			out = append(out, r)
			tags++
			if r == 0xE007F { // cancel tag: the sequence ends
				tags = -1
			}
			continue
		}
		tags = -1
		switch {
		case unicode.IsSpace(r):
			space = len(out) > 0
			continue
		case r == 0x200D:
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r):
			continue
		}
		if space {
			out = append(out, ' ')
			space = false
		}
		out = append(out, r)
		if r == 0x1F3F4 {
			tags = 0
		}
	}
	if len(out) > max {
		return strings.TrimRight(string(out[:notifyPrefCut(out, max)]), " ") + "…"
	}
	return string(out)
}

func notifyPrefIsTag(r rune) bool { return r >= 0xE0020 && r <= 0xE007F }

// notifyPrefCut is where to cut out to at most max runes without splitting
// a grapheme cluster: max, moved back to the start of the cluster it falls
// in (combining marks, ZWJ sequences, variation selectors, skin tones,
// keycaps, tag sequences, regional-indicator pairs, Hangul jamo). A
// single cluster longer than max is cut at max (better than nothing).
func notifyPrefCut(out []rune, max int) int {
	for cut := max; cut > 0; cut-- {
		if !notifyPrefExtends(out, cut) {
			return cut
		}
	}
	return max
}

// notifyPrefExtends reports whether out[i] continues the cluster of
// out[i-1] (an approximation of UAX #29's extended grapheme clusters for
// the cases names and previews contain). 0 < i < len(out).
func notifyPrefExtends(out []rune, i int) bool {
	r, prev := out[i], out[i-1]
	switch {
	case unicode.In(r, unicode.Mn, unicode.Me, unicode.Mc),
		r == 0x200D, prev == 0x200D,
		r >= 0xFE00 && r <= 0xFE0F, r >= 0xE0100 && r <= 0xE01EF,
		r >= 0x1F3FB && r <= 0x1F3FF,
		notifyPrefIsTag(r):
		return true
	case notifyPrefIsRI(r):
		n := 0 // regional indicators right before r
		for j := i - 1; j >= 0 && notifyPrefIsRI(out[j]); j-- {
			n++
		}
		return n%2 == 1
	case notifyPrefJamoVT(r):
		return notifyPrefHangul(prev)
	}
	return false
}

func notifyPrefIsRI(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF }

// notifyPrefJamoVT: Hangul vowel and trailing-consonant jamo, which join
// the syllable before them.
func notifyPrefJamoVT(r rune) bool {
	return (r >= 0x1160 && r <= 0x11FF) || (r >= 0xD7B0 && r <= 0xD7FF)
}

func notifyPrefHangul(r rune) bool {
	return (r >= 0x1100 && r <= 0x11FF) || (r >= 0xAC00 && r <= 0xD7A3) || (r >= 0xD7B0 && r <= 0xD7FF)
}

// notifyPrefSend sends a message notification (tests record it instead).
var notifyPrefSend = func(app *gtk.Application, id string, n *gio.Notification) { app.SendNotification(id, n) }

// notificationsToWithdraw lists the chats whose shown notification (shown:
// chat ID -> message ID) event ev makes stale: all of them on logout (the
// next account must not see them), the chat whose notified message was
// revoked, and a chat that was read (its unread count dropped to zero:
// here, once the open chat's receipts flush, or on another device). A
// message notifies only when unseen, and then it also counts as unread
// (one "seen" rule), so a zero count always means it was read. Pure.
func notificationsToWithdraw(shown map[string]string, ev model.Event) []string {
	if len(shown) == 0 {
		return nil
	}
	var out []string
	switch ev.Type {
	case model.EventLoggedOut:
		for chat := range shown {
			out = append(out, chat)
		}
		slices.Sort(out)
	case model.EventMessageDeleted:
		if msg, ok := shown[ev.ChatID]; ok && slices.Contains(ev.MessageIDs, msg) {
			out = append(out, ev.ChatID)
		}
	case model.EventChatUpdate:
		if c := ev.Chat; c != nil && c.Unread == 0 {
			if _, ok := shown[c.ID]; ok {
				out = append(out, c.ID)
			}
		}
	}
	return out
}

// withdrawStale withdraws the notifications ev makes stale. Main thread.
func (u *ui) withdrawStale(ev model.Event) {
	if len(u.notified) == 0 {
		return // the common case: nothing shown, nothing to look up
	}
	for _, chat := range notificationsToWithdraw(u.notified, ev) {
		u.withdrawNotification(chat)
	}
}

// withdrawNotification removes the chat's notification (once it is opened,
// read or revoked). Only chats this process notified are withdrawn
// (withdrawing creates GLib's notification backend). Main thread.
func (u *ui) withdrawNotification(chatID string) {
	if _, ok := u.notified[chatID]; !ok {
		return
	}
	delete(u.notified, chatID)
	if u.toasts != nil {
		u.toasts.Withdraw(notificationID(chatID))
		return
	}
	u.app.WithdrawNotification(notificationID(chatID))
}

// withdrawAllNotifications clears what this process showed (on quit:
// their actions would have no window to open). Main thread.
func (u *ui) withdrawAllNotifications() {
	if u.toasts != nil {
		u.toasts.Close()
		u.notified = nil
		return
	}
	for chat := range u.notified {
		u.app.WithdrawNotification(notificationID(chat))
	}
	u.notified = nil
}
