package cmd

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/urfave/cli"

	"github.com/evertonbazu/whats4/internal/logredact"
	"github.com/evertonbazu/whats4/internal/settings"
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
		if ctx.IsSet(flagUIProfile) && !ctx.Bool(flagUIBridge) {
			return cli.NewExitError("Whats4: a seleção de perfil requer a interface Rust", exitUsage)
		}
		if ctx.Bool(flagRustUI) || ctx.Bool(flagUIBridge) {
			if ctx.Bool(flagRustUI) && ctx.Bool(flagUIBridge) || cfg.opts.CSSDevDir != "" || cfg.opts.Screenshot != "" || cfg.opts.Page != "" {
				return cli.NewExitError("Whats4: opções incompatíveis com a interface Rust", exitUsage)
			}
			if ctx.Bool(flagUIBridge) {
				err = runUIBridge(cfg, ctx.String(flagUIProfile))
			} else {
				err = runRustUI(cfg)
			}
			if err != nil {
				return cli.NewExitError(fmt.Sprintf("%s: %v", APP_NAME, err), 1)
			}
			return nil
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
