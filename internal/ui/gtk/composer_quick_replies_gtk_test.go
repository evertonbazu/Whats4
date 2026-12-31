//go:build !race

package gtkui

import (
	"testing"

	"github.com/diamondburned/gotk4/pkg/gdk/v4"

	"github.com/evertonbazu/whats4/internal/misc"
	"github.com/evertonbazu/whats4/internal/model"
	"github.com/evertonbazu/whats4/internal/settings"
)

func TestComposerSlashQuickReplyInsertsWithoutSending(t *testing.T) {
	before := misc.ConfigDir
	misc.ConfigDir = t.TempDir()
	t.Cleanup(func() {
		misc.ConfigDir = before
		_ = settings.LoadSettings()
	})
	if err := settings.LoadSettings(); err != nil {
		t.Fatal(err)
	}
	if err := settings.SaveQuickReply("ola", "Olá! Como posso ajudar?"); err != nil {
		t.Fatal(err)
	}
	k, sent := emojiSuggestComposer(t)
	k.setChat(model.Chat{ID: "alice@s.whatsapp.net", Kind: model.ChatDirect})
	emojiSuggestType(k, "/")
	if !k.quickPop.visible() {
		t.Fatal("slash popup did not open")
	}
	emojiSuggestType(k, "ol")
	if !k.key(gdk.KEY_Return, 0) || k.displayText() != "Olá! Como posso ajudar?" || len(*sent) != 0 {
		t.Fatalf("draft = %q, sent = %q", k.displayText(), *sent)
	}
	k.buf.Undo()
	if k.displayText() != "/ol" || k.quickPop.visible() {
		t.Fatalf("undo state = %q, popup = %v", k.displayText(), k.quickPop.visible())
	}
	k.setText("")
	emojiSuggestType(k, "https://example.test")
	if k.quickPop.visible() {
		t.Fatal("popup opened while typing a link")
	}
}
