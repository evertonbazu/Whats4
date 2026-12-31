//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"

	"github.com/evertonbazu/whats4/cmd"
)

//go:embed VERSION
var sourceVersion string

// The packaging workflow can override these values at link time.
var (
	version   string
	commit    string
	date      string
	buildType string = "release"
)

func main() {
	os.Exit(runMain(os.Args, run))
}

func run(args []string) error {
	if version == "" {
		version = strings.TrimSpace(sourceVersion)
	}
	return cmd.Execute(args, cmd.BuildArgs{
		Version:   version,
		Commit:    commit,
		Date:      date,
		BuildType: buildType,
	})
}

func runMain(args []string, runFunc func([]string) error) int {
	if err := runFunc(args); err != nil {
		fmt.Printf("%s: %s\n", cmd.APP_NAME, err.Error())
		return 1
	}
	return 0
}
