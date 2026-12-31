package profiles

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStorePreservesExistingAccounts(t *testing.T) {
	root := filepath.Join(t.TempDir(), "profiles")
	store := Store(root)
	oldID := "00112233445566778899aabbccddeeff"
	old := filepath.Join(root, oldID)
	if err := os.MkdirAll(old, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, nameFile), []byte("Loja"), 0o600); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(old, "session.db")
	if err := os.WriteFile(db, []byte("existing session"), 0o600); err != nil {
		t.Fatal(err)
	}
	added, err := store.Create("  Pessoal  ")
	if err != nil {
		t.Fatal(err)
	}
	list, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0] != (Profile{ID: oldID, Name: "Loja"}) || list[1] != added || added.Name != "Pessoal" {
		t.Fatalf("accounts = %+v, new = %+v", list, added)
	}
	if data, err := os.ReadFile(db); err != nil || string(data) != "existing session" {
		t.Fatalf("existing session changed: %q, %v", data, err)
	}
	if _, err := store.Load("../outside"); err == nil {
		t.Fatal("accepted a profile outside the store")
	}
	if _, err := store.Create(" \n "); err == nil {
		t.Fatal("accepted an empty name")
	}
}
