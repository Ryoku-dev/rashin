package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ryoku/oni/internal/harness/harnesstest"
	"ryoku/oni/internal/paths"
)

func TestOfflineRetireEveryHarnessAndReinstall(t *testing.T) {
	home := harnesstest.Home(t)
	harnesstest.Settings(t, home, map[string]any{"on": false})
	for _, files := range odd {
		writeFiles(t, home, files)
	}
	custom := Record{ID: "custom", Name: "Custom", Command: "custom-cli", Driver: DriverGeneric, SkillDir: ".custom/skills", HookFile: ".custom/extensions/oni.ts"}
	if _, err := Add(custom); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "bin", custom.Command), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, home)
	for range 2 {
		list, err := List()
		if err != nil {
			t.Fatal(err)
		}
		for _, rec := range list {
			if err := Connect(rec.ID, Deps{}); err != nil {
				t.Fatal(err)
			}
			if rec.ID != "custom" {
				if _, err := DriverFor(rec).Wire(rec, home, Endpoint{URL: "http://127.0.0.1:4102", Token: "oni-" + strings.Repeat("A", 32)}); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := DisconnectAll(); err != nil {
			t.Fatal(err)
		}
		sameTree(t, "offline retire", snapshot(t, home), before)
		if err := DisconnectAll(); err != nil {
			t.Fatalf("second retire: %v", err)
		}
		sameTree(t, "second retire", snapshot(t, home), before)
	}
}

func TestOfflineRetireRelocatedHarnesses(t *testing.T) {
	for _, tc := range []struct{ id, env string }{
		{"claude", "CLAUDE_CONFIG_DIR"}, {"codex", "CODEX_HOME"},
		{"omp", "PI_CODING_AGENT_DIR"}, {"pi", "PI_CODING_AGENT_DIR"}, {"hermes", "HERMES_HOME"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			home := harnesstest.Home(t)
			root := filepath.Join(home, "relocated config with spaces")
			t.Setenv(tc.env, root)
			if err := os.MkdirAll(root, 0700); err != nil {
				t.Fatal(err)
			}
			marker := filepath.Join(root, "keep.txt")
			if err := os.WriteFile(marker, []byte("mine"), 0600); err != nil {
				t.Fatal(err)
			}
			before := snapshot(t, home)
			if err := Connect(tc.id, Deps{}); err != nil {
				t.Fatal(err)
			}
			rec, _ := Lookup(tc.id)
			if _, err := DriverFor(rec).Wire(rec, home, Endpoint{URL: "http://127.0.0.1:4102", Token: "oni-" + strings.Repeat("A", 32)}); err != nil {
				t.Fatal(err)
			}
			if err := DisconnectAll(); err != nil {
				t.Fatal(err)
			}
			sameTree(t, "retire relocated", snapshot(t, home), before)
		})
	}
}

func TestOfflineRetireKeepsModifiedSkillAndCleansOtherHarnesses(t *testing.T) {
	home := harnesstest.Home(t)
	for _, id := range []string{"claude", "codex", "omp", "pi", "hermes"} {
		if err := Connect(id, Deps{}); err != nil {
			t.Fatal(err)
		}
	}
	rec, _ := Lookup("claude")
	skill := DriverFor(rec).Files(rec, home)[0].Path
	if err := os.WriteFile(skill, []byte("my changes"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := DisconnectAll(); err == nil {
		t.Fatal("modified skill was not reported")
	}
	if got, err := os.ReadFile(skill); err != nil || string(got) != "my changes" {
		t.Fatalf("modified skill not preserved: %q, %v", got, err)
	}
	for _, id := range []string{"codex", "omp", "pi", "hermes"} {
		rec, _ := Lookup(id)
		for _, f := range DriverFor(rec).Files(rec, home) {
			if f.entry == nil {
				if _, err := os.Stat(f.Path); !os.IsNotExist(err) {
					t.Fatalf("%s integration survived conflict in another harness: %s (%v)", id, f.Path, err)
				}
			}
		}
	}
}

func TestOfflineRetireReportsBrokenRegistryButStillDisconnects(t *testing.T) {
	home := harnesstest.Home(t)
	if err := Connect("claude", Deps{}); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(paths.ShellJSON()), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.ShellJSON(), []byte(`{"oni":{"harnesses":[42]}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := DisconnectAll(); err == nil {
		t.Fatal("broken registry error was lost")
	}
	if _, err := os.Stat(filepath.Join(home, ".claude/skills/ryoku-oni/SKILL.md")); !os.IsNotExist(err) {
		t.Fatalf("broken registry kept built-in integration installed: %v", err)
	}
}
