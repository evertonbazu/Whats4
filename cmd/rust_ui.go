package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/evertonbazu/whats4/internal/fileopen"
	"github.com/evertonbazu/whats4/internal/misc"
	"github.com/evertonbazu/whats4/internal/model"
	"github.com/evertonbazu/whats4/internal/settings"
	"github.com/evertonbazu/whats4/internal/uibridge"
)

const flagRustUI = "rust-ui"
const flagUIBridge = "ui-bridge"

func runRustUI(cfg gtkConfig) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	path := filepath.Join(filepath.Dir(exe), "Whats4UI.exe")
	args := []string{"--theme", cfg.opts.Theme, "--size", fmt.Sprintf("%dx%d", cfg.opts.Width, cfg.opts.Height)}
	if cfg.opts.SelectChat != "" {
		args = append(args, "--select", cfg.opts.SelectChat)
	}
	if cfg.scenario != "" {
		args = append(args, "--fake", cfg.scenario, "--seed", strconv.FormatInt(cfg.seed, 10), "--incoming", cfg.incoming.String())
	}
	gui := exec.Command(path, args...)
	gui.Stdout, gui.Stderr = os.Stderr, os.Stderr
	if err := gui.Run(); errors.Is(err, os.ErrNotExist) {
		return errors.New("Whats4UI.exe não foi encontrado ao lado de Whats4.exe")
	} else {
		return err
	}
}

func runUIBridge(cfg gtkConfig) error {
	var b model.Backend
	var err error
	if cfg.scenario != "" {
		b, err = newFakeBackend(cfg.scenario, cfg.seed, cfg.incoming)
	} else {
		dirs, dirErr := defaultDataDirs()
		if dirErr != nil {
			return dirErr
		}
		if err := misc.EnsurePrivateDir(dirs.config); err != nil {
			return err
		}
		lock, lockErr := fileopen.Lock(filepath.Join(dirs.config, "instance.lock"))
		if lockErr != nil {
			return errors.New("não foi possível bloquear o perfil. Feche a outra janela do Whats4")
		}
		defer lock.Close()
		b, err = openReal(dirs, newTextLogger(os.Stderr, "RustUI", settings.GetLogLevel()))
		if err != nil {
			return err
		}
	}
	if err != nil {
		return err
	}
	defer b.Close()
	return uibridge.Serve(context.Background(), b, os.Stdin, os.Stdout)
}
