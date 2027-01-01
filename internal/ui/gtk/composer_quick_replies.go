package gtkui

import (
	"strings"
	"unicode/utf8"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"

	"github.com/evertonbazu/whats4/internal/i18n"
	"github.com/evertonbazu/whats4/internal/settings"
)

func (k *composer) refreshQuickReplies(text string) {
	query, ok := settings.QuickReplyQuery(text)
	if !ok {
		k.quickClosed = false
	}
	p := k.quickPop
	if !ok || k.quickClosed || k.batch != nil || k.held || k.locked || k.chat.ID == "" || k.cursor() != utf8.RuneCountInString(text) {
		p.hide()
		return
	}
	if p.visible() && k.quickQuery == query {
		return
	}
	k.quickQuery = query
	items := settings.QuickReplies(query)
	managedLocally := true
	if source, ok := k.c.host().Backend().(interface {
		QuickReplies(string) []settings.QuickReply
	}); ok {
		items = source.QuickReplies(query)
		managedLocally = false
	}
	if !managedLocally && len(items) == 0 {
		p.hide()
		return
	}
	p.picked = func(i int) {
		if i == len(items) {
			if managedLocally {
				k.dismissQuickReplies()
				k.manageQuickReplies()
			}
			return
		}
		k.insertQuickReply(items[i].Message)
	}
	rows := len(items)
	if managedLocally {
		rows++
	}
	p.setRows(rows, func(i int) *gtk.ListBoxRow {
		box := gtk.NewBox(gtk.OrientationHorizontal, 8)
		title := i18n.T("Manage quick replies")
		if i < len(items) {
			item := items[i]
			title = "/" + item.Shortcut
			preview := suggestNameLabel(strings.Join(strings.Fields(item.Message), " "))
			preview.RemoveCSSClass("mention-name")
			preview.AddCSSClass("mention-number")
			box.Append(suggestNameLabel(title))
			box.Append(preview)
		} else {
			box.Append(suggestNameLabel(title))
		}
		return suggestRow(box, title)
	})
	p.showAt(k.caretRect(0))
}

func (k *composer) dismissQuickReplies() {
	_, k.quickClosed = settings.QuickReplyQuery(k.displayText())
	k.quickPop.hide()
}

func (k *composer) insertQuickReply(message string) {
	if _, ok := settings.QuickReplyQuery(k.displayText()); !ok || k.held || k.locked || k.batch != nil {
		return
	}
	k.quiet++
	k.buf.BeginUserAction()
	start, end := k.buf.Bounds()
	k.buf.Delete(start, end)
	k.buf.Insert(k.buf.StartIter(), message)
	k.buf.EndUserAction()
	k.quickClosed = true
	k.quiet--
	k.sync()
	k.typing.keystroke(k.presenceChat())
	k.focus()
}

func (k *composer) manageQuickReplies() {
	h := k.c.host()
	if h == nil || h.u == nil || h.u.window == nil {
		return
	}
	dialog := gtk.NewWindow()
	dialog.SetTitle(i18n.T("Manage quick replies"))
	dialog.SetDefaultSize(435, 345)
	dialog.SetTransientFor(&h.u.window.Window)
	dialog.SetDestroyWithParent(true)
	dialog.SetModal(true)

	body := gtk.NewBox(gtk.OrientationVertical, 9)
	body.SetMarginTop(14)
	body.SetMarginBottom(14)
	body.SetMarginStart(14)
	body.SetMarginEnd(14)
	dialog.SetChild(body)

	items := settings.QuickReplies("")
	labels := []string{i18n.T("New quick reply")}
	for _, item := range items {
		labels = append(labels, "/"+item.Shortcut)
	}
	picker := gtk.NewDropDownFromStrings(labels)
	body.Append(picker)

	shortcut := gtk.NewEntry()
	shortcut.SetPlaceholderText(i18n.T("Shortcut, for example hello"))
	shortcut.SetMaxLength(settings.MaxQuickReplyShortcut)
	if k.quickQuery != "" {
		shortcut.SetText(k.quickQuery)
	}
	body.Append(shortcut)

	editor := gtk.NewTextView()
	editor.SetWrapMode(gtk.WrapWordChar)
	scroll := gtk.NewScrolledWindow()
	scroll.SetPolicy(gtk.PolicyNever, gtk.PolicyAutomatic)
	scroll.SetVExpand(true)
	scroll.SetChild(editor)
	body.Append(infoLabel(i18n.T("Message"), "info-muted"))
	body.Append(scroll)

	status := infoLabel("", "info-muted")
	body.Append(status)
	save := gtk.NewButtonWithLabel(i18n.T("Save"))
	save.AddCSSClass("suggested-action")
	save.SetHAlign(gtk.AlignEnd)
	body.Append(save)
	picker.NotifyProperty("selected", func() {
		i := int(picker.Selected())
		if i > 0 && i <= len(items) {
			shortcut.SetText(items[i-1].Shortcut)
			shortcut.SetEditable(false)
			editor.Buffer().SetText(items[i-1].Message)
		} else {
			shortcut.SetEditable(true)
			shortcut.SetText("")
			editor.Buffer().SetText("")
		}
		status.SetText("")
	})
	saving := false
	dialog.ConnectCloseRequest(func() bool { return saving })
	save.ConnectClicked(func() {
		buf := editor.Buffer()
		from, to := buf.Bounds()
		text := buf.Text(from, to, false)
		name := strings.TrimPrefix(strings.TrimSpace(shortcut.Text()), "/")
		validated, valid := settings.QuickReplyQuery("/" + name)
		if !valid || validated == "" || strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > settings.MaxQuickReplyMessage {
			status.SetText(i18n.T("Use a shortcut with letters, numbers, hyphens or underscores, and enter a message of up to 4096 characters."))
			return
		}
		if picker.Selected() == 0 {
			for _, item := range items {
				if item.Shortcut == validated {
					status.SetText(i18n.T("Select the existing shortcut to edit it."))
					return
				}
			}
		}
		saving = true
		body.SetSensitive(false)
		post := hostPost(h)
		go func() {
			err := settings.SaveQuickReply(validated, text)
			post(func() {
				saving = false
				if err != nil {
					body.SetSensitive(true)
					status.SetText(i18n.T("Could not save the quick reply."))
					return
				}
				dialog.Close()
				// Make the updated list available for the current command.
				k.quickClosed = false
				k.focus()
				k.refreshQuickReplies(k.displayText())
			})
		}()
	})
	dialog.Present()
	shortcut.GrabFocus()
}
