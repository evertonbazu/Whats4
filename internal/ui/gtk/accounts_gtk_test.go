//go:build !race

package gtkui

import (
	"path/filepath"
	"testing"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"

	"github.com/evertonbazu/whats4/internal/i18n"
	"github.com/evertonbazu/whats4/internal/profiles"
)

func TestAccountsButtonCreatesAndOpensProfile(t *testing.T) {
	store := profiles.Store(filepath.Join(t.TempDir(), "profiles"))
	var opened string
	opts := Options{Accounts: &AccountOptions{
		Store: store,
		Open:  func(id string) error { opened = id; return nil },
	}}
	runUISteps(t, newSearchUIBackend(), opts, stepLoaded,
		uiStep{"open accounts from the sidebar", func(u *ui) bool {
			button, ok := u.sidebar.header.LastChild().(*gtk.Button)
			if !ok || button.Label() != i18n.T("Accounts") {
				failf("account button missing from the sidebar")
				return false
			}
			button.Emit("clicked")
			return true
		}},
		uiStep{"create the account", func(u *ui) bool {
			for _, top := range gtk.WindowListToplevels() {
				dialog, ok := top.(*gtk.Window)
				if !ok || dialog.Title() != i18n.T("Whats4 accounts") {
					continue
				}
				entry, ok := findCSS(dialog.Child(), "entry").(*gtk.Entry)
				if !ok {
					failf("account name field missing")
					return false
				}
				entry.SetText("Loja")
				entry.Emit("activate")
				return true
			}
			return false
		}},
		uiStep{"open the stored account", func(u *ui) bool {
			p, err := store.Load(opened)
			if err != nil || p.Name != "Loja" {
				failf("opened account = %+v, %v", p, err)
			}
			return true
		}},
	)
}
