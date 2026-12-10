package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"ryoku/oni/internal/settings"
)

func TestFailedServiceStartRestoresPreviousSwitch(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(map[bool]string{false: "disabled", true: "enabled"}[enabled], func(t *testing.T) {
			runtime := isolate(t)
			writeSettings(t, map[string]any{"on": enabled, "harness": "omp"})
			previous := serviceLifecycle
			t.Cleanup(func() { serviceLifecycle = previous })
			serviceLifecycle = func(_ context.Context, verb string) error { return errors.New("startup failed") }
			code, stdout, stderr := ryoni(t, "", "on")
			if code == 0 || stdout != "" || !strings.Contains(stderr, "startup failed") {
				t.Fatalf("failed start: %d %q %q", code, stdout, stderr)
			}
			stored, err := settings.Read()
			if err != nil || stored.On != enabled || stored.Harness != "omp" {
				t.Fatalf("rollback lost settings: %+v %v", stored, err)
			}
			noDaemonTouched(t, runtime)
		})
	}
}

func TestFailedServiceStopLeavesOniDisabled(t *testing.T) {
	runtime := isolate(t)
	writeSettings(t, map[string]any{"on": true, "harness": "omp"})
	previous := serviceLifecycle
	t.Cleanup(func() { serviceLifecycle = previous })
	serviceLifecycle = func(_ context.Context, verb string) error { return errors.New("stop failed") }
	code, stdout, stderr := ryoni(t, "", "off")
	if code == 0 || stdout != "" || !strings.Contains(stderr, "stop failed") || settings.Enabled() {
		t.Fatalf("failed stop: %d %q %q enabled=%v", code, stdout, stderr, settings.Enabled())
	}
	noDaemonTouched(t, runtime)
}
