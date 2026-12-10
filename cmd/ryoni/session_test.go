package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ryoku/oni/wire"
)

const shieldedOnly = "This command is for the person at the desktop. Inside a shielded session only the agent commands work: context, ask, tool, http, run, fill, kura, saved, bot."

// TestUserVerbsInsideAShieldFailAtOnce plays a shield: a session token in
// the environment and only the agent socket in the runtime directory.
func TestUserVerbsInsideAShieldFailAtOnce(t *testing.T) {
	isolate(t)
	writeSettings(t, map[string]any{"on": true})
	t.Setenv("ONI_SESSION", "oni-session-token")
	f := newFakeOniOn(t, answer(map[string]any{wire.OpKuraNames: wire.KuraNamesResult{Items: []wire.NameEntry{}}}), wire.SideAgent)
	knocks := fakeStart(t, "ok")
	settingsFile := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "ryoku", "shell.json")
	before, _ := os.ReadFile(settingsFile)
	for _, args := range [][]string{
		{"status"},
		{"on"},
		{"off"},
		{"app"},
		{"harness", "list"},
		{"gate", "status"},
		{"approvals"},
		{"kura", "status"},
		{"kura", "lock"},
	} {
		start := time.Now()
		code, stdout, stderr := ryoni(t, "", args...)
		if code != 1 || stdout != "" || stderr != "ryoni: "+shieldedOnly+"\n" {
			t.Fatalf("%v: exit %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Fatalf("%v took %s to refuse", args, elapsed)
		}
	}
	if after, _ := os.ReadFile(settingsFile); string(after) != string(before) {
		t.Fatal("a refused verb changed the settings")
	}
	if knocks.Load() != 0 || f.dialled(wire.SideAgent) != 0 {
		t.Fatal("a refused verb knocked on the shell or dialled onid")
	}
	if code, _, stderr := ryoni(t, "", "kura"); code != 0 {
		t.Fatalf("an agent verb failed inside the shield: %s", stderr)
	}
}

func TestOutsideASessionAMissingAdminSocketAsksTheService(t *testing.T) {
	isolate(t)
	knocks := fakeStart(t, "error")
	code, stdout, stderr := ryoni(t, "", "harness", "list")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "service") || strings.Contains(stderr, "dial unix") || knocks.Load() == 0 {
		t.Fatalf("exit %d, stderr %q, knocks %d", code, stderr, knocks.Load())
	}
}

func TestStartFailuresHideSocketTransportDetails(t *testing.T) {
	for _, detail := range []string{
		"could not start Oni through its desktop service: dial unix /run/user/1000/onid/start.sock: connect: no such file or directory",
		"could not start Oni through its desktop service: dial unix /run/user/1000/onid/start.sock: connect: connection refused",
		"could not start Oni through its desktop service: Oni's desktop service sent an invalid startup response",
	} {
		got := sentence(wire.NewError(wire.CodeUnavailable, detail))
		if strings.Contains(got, "dial unix") || strings.Contains(got, "/run/user/") || !strings.Contains(got, "desktop service") {
			t.Errorf("startup failure is not a service-level diagnostic: %q", got)
		}
	}
}
