package cmd

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/evertonbazu/whats4/internal/fileopen"
	"github.com/evertonbazu/whats4/internal/misc"
	"github.com/evertonbazu/whats4/internal/profiles"
)

func profileDirs(base dataDirs, id string) dataDirs {
	if id == "" {
		return base
	}
	return dataDirs{
		config: filepath.Join(base.config, "profiles", id),
		cache:  filepath.Join(base.cache, "profiles", id),
	}
}

// openProfile starts a separate process so the selected account owns its
// settings, cache and connection for the lifetime of the window.
func openProfile(base dataDirs, store profiles.Store, id string) error {
	args := []string{}
	if id != "" {
		if _, err := store.Load(id); err != nil {
			return err
		}
		args = append(args, "--profile", id)
	}
	dirs := profileDirs(base, id)
	if err := misc.EnsurePrivateDir(dirs.config); err != nil {
		return err
	}
	lock, err := fileopen.Lock(filepath.Join(dirs.config, "instance.lock"))
	if err != nil {
		return errors.New("account profile is in use")
	}
	// Feedback for already open accounts. The child still takes the lock
	// upon startup to exclude launches that race with this check.
	if err := lock.Close(); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	child := exec.Command(exe, args...)
	child.Stderr = os.Stderr
	if err := child.Start(); err != nil {
		return err
	}
	go func() { _ = child.Wait() }()
	return nil
}
