package gtkui

import (
	"strings"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"

	"github.com/evertonbazu/whats4/internal/i18n"
	"github.com/evertonbazu/whats4/internal/profiles"
)

// AccountOptions gives each GTK instance access to the shared profile list
// and lets the launcher start other accounts in their own processes.
type AccountOptions struct {
	Store   profiles.Store
	Current profiles.Profile
	Open    func(id string) error
}

func (u *ui) accountTitle() string {
	if u.opts.Accounts != nil && u.opts.Accounts.Current.ID != "" {
		return appName + " — " + u.opts.Accounts.Current.Name
	}
	return appName
}

func (u *ui) accountsButton() *gtk.Button {
	button := gtk.NewButtonWithLabel(i18n.T("Accounts"))
	button.AddCSSClass("flat")
	button.ConnectClicked(u.showAccounts)
	return button
}

func (u *ui) showAccounts() {
	accounts := u.opts.Accounts
	dialog := gtk.NewWindow()
	dialog.SetTitle(i18n.T("Whats4 accounts"))
	dialog.SetDefaultSize(420, 340)
	dialog.SetTransientFor(&u.window.Window)
	dialog.SetDestroyWithParent(true)
	dialog.SetModal(true)

	body := gtk.NewBox(gtk.OrientationVertical, 10)
	body.SetMarginTop(14)
	body.SetMarginBottom(14)
	body.SetMarginStart(14)
	body.SetMarginEnd(14)
	dialog.SetChild(body)

	form := gtk.NewBox(gtk.OrientationHorizontal, 6)
	entry := gtk.NewEntry()
	entry.SetHExpand(true)
	entry.SetPlaceholderText(i18n.T("New account name"))
	entry.SetMaxLength(48)
	form.Append(entry)
	add := gtk.NewButtonWithLabel(i18n.T("Add account"))
	add.AddCSSClass("suggested-action")
	add.SetSensitive(false)
	form.Append(add)
	body.Append(form)

	status := gtk.NewLabel("")
	status.SetWrap(true)
	status.SetXAlign(0)
	body.Append(status)

	rows := gtk.NewBox(gtk.OrientationVertical, 5)
	scroll := gtk.NewScrolledWindow()
	scroll.SetPolicy(gtk.PolicyNever, gtk.PolicyAutomatic)
	scroll.SetVExpand(true)
	scroll.SetChild(rows)
	body.Append(scroll)

	open := func(profile profiles.Profile) {
		if err := accounts.Open(profile.ID); err != nil {
			status.SetText(i18n.T("Could not open the account. Check if its window is already open."))
			return
		}
		dialog.Close()
	}

	appendAccount := func(profile profiles.Profile) {
		name := profile.Name
		if profile.ID == "" {
			name = i18n.T("Primary account")
		}
		active := profile.ID == accounts.Current.ID
		if active {
			name = i18n.Tf("%s (current account)", name)
		}
		button := gtk.NewButtonWithLabel(name)
		button.SetSensitive(!active)
		button.ConnectClicked(func() { open(profile) })
		rows.Append(button)
	}

	appendAccount(profiles.Profile{})
	list, err := accounts.Store.List()
	if err != nil {
		status.SetText(i18n.T("Could not load local accounts."))
	}
	for _, profile := range list {
		appendAccount(profile)
	}

	entry.ConnectChanged(func() { add.SetSensitive(strings.TrimSpace(entry.Text()) != "") })
	create := func() {
		if !add.IsSensitive() {
			return
		}
		profile, err := accounts.Store.Create(entry.Text())
		if err != nil {
			status.SetText(i18n.T("Could not create the account on this computer."))
			return
		}
		entry.SetText("")
		appendAccount(profile)
		open(profile)
	}
	entry.ConnectActivate(create)
	add.ConnectClicked(create)
	dialog.Present()
	entry.GrabFocus()
}
