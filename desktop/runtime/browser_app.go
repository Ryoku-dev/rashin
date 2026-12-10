package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"ryoku/oni/runtime/internal/browserext"
)

const (
	ExitOK     = 0
	ExitUsage  = 2
	ExitAbsent = 4
)

type browserConfig struct {
	UID        int
	Stdout     io.Writer
	Stderr     io.Writer
	BrowserEnv *browserext.Env
}
type App struct{ cfg browserConfig }
type browserResult struct{ Code int }

func (a *App) failf(format string, args ...any) int {
	fmt.Fprintf(a.cfg.Stderr, "ryoni-service: "+format+"\n", args...)
	return 1
}
func (a *App) run(name string, args ...string) browserResult {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = a.cfg.Stdout
	cmd.Stderr = a.cfg.Stderr
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return browserResult{exit.ExitCode()}
		}
		return browserResult{1}
	}
	return browserResult{}
}
func browserCommand(args []string) int {
	env := browserext.DefaultEnv()
	env.Share = filepath.Join(desktopDir(), "..", "browser")
	env.Record = "/var/lib/ryoni/browser.json"
	env.UnsignedDir = "/var/lib/ryoni/browser"
	app := &App{cfg: browserConfig{UID: os.Getuid(), Stdout: os.Stdout, Stderr: os.Stderr, BrowserEnv: &env}}
	return app.OniHelper(args)
}
