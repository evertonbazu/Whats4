package settings

import "testing"

func TestQuickRepliesPersistWithProfileSettings(t *testing.T) {
	withConfigDir(t)
	if err := LoadSettings(); err != nil {
		t.Fatal(err)
	}
	if err := SaveQuickReply("/Olá", "Bom dia!\nComo posso ajudar?"); err != nil {
		t.Fatal(err)
	}
	if err := SaveQuickReply("preco", "O valor é R$ 20."); err != nil {
		t.Fatal(err)
	}
	if err := SaveSettings(map[string]any{"theme": "light"}); err != nil {
		t.Fatal(err)
	}
	if err := LoadSettings(); err != nil {
		t.Fatal(err)
	}
	replies := QuickReplies("ol")
	if len(replies) != 1 || replies[0] != (QuickReply{"olá", "Bom dia!\nComo posso ajudar?"}) || len(QuickReplies("")) != 2 {
		t.Fatalf("loaded replies = %+v", replies)
	}
	for _, text := range []string{"https://example.test", "/bom dia", "//nas", "/dir/file"} {
		if _, ok := QuickReplyQuery(text); ok {
			t.Fatalf("ordinary draft recognised as command: %q", text)
		}
	}
	if _, ok := QuickReplyQuery("/"); !ok {
		t.Fatal("bare slash should list all shortcuts")
	}
}
