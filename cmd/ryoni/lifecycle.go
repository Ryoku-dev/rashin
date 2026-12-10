package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var serviceLifecycle = func(ctx context.Context, verb string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, filepath.Join(filepath.Dir(self), "ryoni-service"), verb)
	out, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("could not %s Ryoni's service: %w: %s", verb, err, strings.TrimSpace(string(out)))
	}
	return nil
}
