package cmd

import (
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"

	"github.com/evertonbazu/whats4/internal/misc"
	gtkui "github.com/evertonbazu/whats4/internal/ui/gtk"
)

func bootTestWrite(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "app_settings.json")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestApplyDefaultRendererPreferred(t *testing.T) {
	type res struct {
		auto bool
		env  map[string]string
		tr   []string
	}
	for _, c := range []struct {
		name      string
		env       map[string]string
		preferred string
		failSet   bool
		want      res
	}{
		{"empty: auto", nil, "", false, res{true, map[string]string{}, nil}},
		{"auto", nil, "auto", false, res{true, map[string]string{}, nil}},
		{"cairo", nil, "cairo", false, res{false, map[string]string{envRenderer: "cairo"}, []string{envRenderer}}},
		{"gl", nil, "gl", false, res{false, map[string]string{envRenderer: "gl"}, []string{envRenderer}}},
		{"vulkan", nil, "vulkan", false, res{false, map[string]string{envRenderer: "vulkan"}, []string{envRenderer}}},
		{"unknown value is auto", nil, "metal", false, res{true, map[string]string{}, nil}},
		{"env set wins", map[string]string{envRenderer: "ngl"}, "cairo", false, res{false, map[string]string{envRenderer: "ngl"}, nil}},
		{"empty env is the user's", map[string]string{envRenderer: ""}, "gl", false, res{false, map[string]string{envRenderer: ""}, nil}},
		{"setenv fails: auto", nil, "gl", true, res{true, map[string]string{}, nil}},
	} {
		t.Run(c.name, func(t *testing.T) {
			env := map[string]string{}
			for k, v := range c.env {
				env[k] = v
			}
			lookup := func(k string) (string, bool) { v, ok := env[k]; return v, ok }
			setenv := func(k, v string) error {
				if c.failSet {
					return syscall.EINVAL
				}
				env[k] = v
				return nil
			}
			opts := gtkui.Options{AutoRenderer: !c.want.auto} // must be overwritten
			applyDefaultRenderer(&opts, c.preferred, lookup, setenv)
			got := res{opts.AutoRenderer, env, opts.TransientEnv}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

// The real run reads the saved renderer from <ConfigDir>/app_settings.json.
func TestBootRealOptions(t *testing.T) {
	orig := misc.ConfigDir
	t.Cleanup(func() { misc.ConfigDir = orig })
	misc.ConfigDir = t.TempDir()
	if err := os.WriteFile(filepath.Join(misc.ConfigDir, "app_settings.json"), []byte(`{"renderer":"cairo"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	prevLookup, prevSet := lookupEnv, setEnv
	t.Cleanup(func() { lookupEnv, setEnv = prevLookup, prevSet })
	env := map[string]string{}
	lookupEnv = func(k string) (string, bool) { v, ok := env[k]; return v, ok }
	setEnv = func(k, v string) error { env[k] = v; return nil }
	cfg := gtkConfig{opts: gtkui.Options{AutoRenderer: true}}
	bootRealOptions(&cfg)
	if cfg.opts.AutoRenderer || env[envRenderer] != "cairo" || !reflect.DeepEqual(cfg.opts.TransientEnv, []string{envRenderer}) {
		t.Fatalf("opts %+v env %v", cfg.opts, env)
	}
	// No file: the UI picks.
	misc.ConfigDir = t.TempDir()
	env = map[string]string{}
	cfg = gtkConfig{}
	bootRealOptions(&cfg)
	if !cfg.opts.AutoRenderer || len(env) != 0 {
		t.Fatalf("opts %+v env %v", cfg.opts, env)
	}
}
