package cmd

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/urfave/cli"

	"github.com/evertonbazu/whats4/internal/logredact"
	"github.com/evertonbazu/whats4/internal/misc"
	"github.com/evertonbazu/whats4/internal/profiles"
	"github.com/evertonbazu/whats4/internal/settings"
	gtkui "github.com/evertonbazu/whats4/internal/ui/gtk"
)

// logOutput is where the log goes (a seam for tests).
var logOutput io.Writer = os.Stderr

// Seam for tests: the real run path (it touches the user's data dirs).
var startReal = func(cfg gtkConfig) int {
	dirs, err := defaultDataDirs()
	if err != nil {
		fmt.Fprintf(cli.ErrWriter, "%s: %v\n", APP_NAME, err)
		return 1
	}
	base := dirs
	store := profiles.Store(filepath.Join(base.config, "profiles"))
	var current profiles.Profile
	if cfg.profile != "" {
		current, err = store.Load(cfg.profile)
		if err != nil {
			fmt.Fprintf(cli.ErrWriter, "%s: perfil de conta inválido ou indisponível\n", APP_NAME)
			return 1
		}
		dirs = profileDirs(base, current.ID)
		previousConfig := misc.ConfigDir
		misc.ConfigDir = dirs.config
		settings.ReloadStartupSettings()
		defer func() {
			misc.ConfigDir = previousConfig
			settings.ReloadStartupSettings()
		}()
	}
	if cfg.opts.Screenshot == "" {
		cfg.opts.Accounts = &gtkui.AccountOptions{
			Store: store, Current: current,
			Open: func(id string) error { return openProfile(base, store, id) },
		}
	}
	bootRealOptions(&cfg)
	log := newTextLogger(logOutput, "Main", settings.GetLogLevel())
	applyGLDisable(&cfg.opts, filepath.Join(dirs.cache, rendererHintFile), lookupEnv, setEnv, log.Debugf)
	return runReal(cfg, dirs, log)
}

func run() cli.ActionFunc {
	return func(ctx *cli.Context) error {
		log.SetOutput(logredact.NewWriter(logOutput)) // the UI and libraries log chat IDs, also in errors
		cfg, err := gtkConfigFrom(ctx)
		if err != nil {
			return cli.NewExitError(fmt.Sprintf("%s: %v", APP_NAME, err), exitUsage)
		}
		cfg.opts.AutoRenderer = autoRenderer(lookupEnv)
		stopProfiling := startProfiling(lookupEnv, cli.ErrWriter) // WHATS4_PPROF
		defer stopProfiling()
		if cfg.scenario != "" {
			return exitErr(runFake(cfg))
		}
		return exitErr(startReal(cfg))
	}
}
