package cmd

import (
	"path/filepath"
	"testing"
)

func TestProfileDataDirs(t *testing.T) {
	base := dataDirs{config: t.TempDir(), cache: t.TempDir()}
	ids := []string{"00112233445566778899aabbccddeeff", "11112233445566778899aabbccddeeff"}
	dirs := make([]dataDirs, 0, len(ids))
	for _, id := range ids {
		got, err := profileDataDirs(base, id)
		if err != nil {
			t.Fatal(err)
		}
		want := dataDirs{config: filepath.Join(base.config, "profiles", id), cache: filepath.Join(base.cache, "profiles", id)}
		if got != want {
			t.Fatalf("profile paths = %+v, want %+v", got, want)
		}
		dirs = append(dirs, got)
	}
	if dirs[0].config == dirs[1].config || dirs[0].cache == dirs[1].cache {
		t.Fatal("profiles share a data directory")
	}
	for _, invalid := range []string{"../other", "CON", "00112233445566778899AABBCCDDEEFF"} {
		if _, err := profileDataDirs(base, invalid); err == nil {
			t.Fatalf("invalid profile accepted: %q", invalid)
		}
	}
}
