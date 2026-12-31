// GTK display tests of turning GL off under Cairo (glinit.go; see
// sidebar_gtk_test.go for why they skip -race).

//go:build !race

package gtkui

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

// The init-only variables are gone once the application has started up,
// before anything (such as link handlers) can be launched.
func TestScrubInitEnvOnStartup(t *testing.T) {
	testUI(t)
	const key = "WHATS4_TEST_INIT_ONLY"
	t.Setenv(key, "gl")
	app := gtk.NewApplication(fmt.Sprintf("%s.initenv%d", AppID, time.Now().UnixNano()), gio.ApplicationNonUnique)
	scrubInitEnvOnStartup(app, []string{key})
	scrubInitEnvOnStartup(app, nil) // nothing to scrub: no handler
	if _, set := os.LookupEnv(key); !set {
		t.Fatal("unset before startup")
	}
	if err := app.Register(context.Background()); err != nil {
		t.Fatal(err)
	}
	if v, set := os.LookupEnv(key); set {
		t.Fatalf("%s=%q still set after startup", key, v)
	}
}
