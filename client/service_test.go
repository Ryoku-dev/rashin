package client

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ryoku/oni/wire"
)

func serviceSettings(t *testing.T, on bool) {
	t.Helper()
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	if err := os.Mkdir(filepath.Join(config, "ryoku"), 0700); err != nil {
		t.Fatal(err)
	}
	body := `{"oni":{"on":false}}`
	if on {
		body = `{"oni":{"on":true}}`
	}
	if err := os.WriteFile(filepath.Join(config, "ryoku", "shell.json"), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}
func TestDialAdminBootstrapsStandaloneService(t *testing.T) {
	dir := runtimeDir(t)
	serviceSettings(t, true)
	old := startService
	t.Cleanup(func() { startService = old })
	startService = func(context.Context) error {
		fakeStart(t, dir, func(int64) string { return "ok" })
		serve(t, wire.SideAdmin, requests(statusServer))
		return nil
	}
	conn, err := Dial(t.Context(), wire.SideAdmin)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var status wire.Status
	if err = conn.Call(t.Context(), wire.OpStatus, nil, &status); err != nil || status.Version != "test" {
		t.Fatalf("bootstrapped server unavailable: %+v, %v", status, err)
	}
}
func TestDialDisabledDoesNotStartDesktopService(t *testing.T) {
	runtimeDir(t)
	serviceSettings(t, false)
	old := startService
	t.Cleanup(func() { startService = old })
	startService = func(context.Context) error { t.Fatal("started a disabled service"); return nil }
	if _, err := Dial(t.Context(), wire.SideAdmin); wire.CodeOf(err) != wire.CodeDisabled {
		t.Fatalf("disabled dial: %v", err)
	}
}
func TestDialAgentCannotLaunchDesktopService(t *testing.T) {
	runtimeDir(t)
	serviceSettings(t, true)
	old := startService
	t.Cleanup(func() { startService = old })
	startService = func(context.Context) error { t.Fatal("agent side launched a host program"); return nil }
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if conn, err := Dial(ctx, wire.SideAgent); err == nil {
		conn.Close()
		t.Fatal("agent connected without an existing supervisor")
	}
}
