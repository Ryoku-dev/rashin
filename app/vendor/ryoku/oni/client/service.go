package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"ryoku/oni/wire"
)

func brokerMissing(err error) bool {
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED)
}

// Only an unsandboxed admin connection reaches this path. Agent/link sockets
// never spawn host programs. As with DaemonPath, resolve only a sibling, never
// PATH; replacing a startup helper with another user's program is not allowed.
var startService = func(ctx context.Context) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	path := filepath.Join(filepath.Dir(exe), "ryoni-service")
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, path, "start").CombinedOutput()
	if err != nil {
		return fmt.Errorf("could not start Oni's desktop service: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func ensureService(ctx context.Context) error {
	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		config = filepath.Join(home, ".config")
	}
	data, err := os.ReadFile(filepath.Join(config, "ryoku", "shell.json"))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var settings struct {
		Oni struct {
			On bool `json:"on"`
		} `json:"oni"`
	}
	if len(data) > 0 {
		if err = json.Unmarshal(data, &settings); err != nil {
			return err
		}
	}
	if !settings.Oni.On {
		return wire.NewError(wire.CodeDisabled, "Oni is turned off")
	}
	if err = startService(ctx); err != nil {
		return wire.NewError(wire.CodeUnavailable, err.Error())
	}
	return nil
}
