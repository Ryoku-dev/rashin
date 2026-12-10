package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"ryoku-i18n"
)

func TestChildrenFindInstalledSiblingsBeforeSessionCommands(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// The test executable stands for any installed sibling. The session has
	// a different executable under the same name and no installation directory.
	session := t.TempDir()
	name := filepath.Base(executable)
	if err := os.WriteFile(filepath.Join(session, name), []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", session)
	if err := prepareEnvironment(); err != nil {
		t.Fatal(err)
	}
	found, err := exec.LookPath(name)
	if err != nil || found != executable {
		t.Fatalf("child lookup = %q, %v; want installed sibling %q", found, err, executable)
	}
	want := filepath.Dir(executable) + string(os.PathListSeparator) + session
	if got := os.Getenv("PATH"); got != want {
		t.Fatalf("child PATH = %q, want %q", got, want)
	}
}

func TestInstalledCatalogEnvironment(t *testing.T) {
	for _, name := range []string{"custom prefix", "share override", "explicit catalog", "explicit empty catalog", "shared desktop catalog"} {
		t.Run(name, func(t *testing.T) {
			prefix := t.TempDir()
			t.Setenv("PATH", "")
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(prefix, "config"))
			t.Setenv("RYONI_SHARE", "")
			t.Setenv("RYOKU_I18N_DIR", "")
			if err := os.Unsetenv("RYOKU_I18N_DIR"); err != nil {
				t.Fatal(err)
			}
			share := filepath.Join(prefix, "share", "ryoni")
			if name == "share override" {
				share = filepath.Join(prefix, "resources")
				t.Setenv("RYONI_SHARE", share)
			}
			catalog := filepath.Join(share, "i18n")
			writeCatalog := func(directory, text string) {
				t.Helper()
				if err := os.MkdirAll(directory, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(directory, "de.json"), []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if name != "shared desktop catalog" {
				writeCatalog(catalog, `{"Standalone catalog probe":"Gebündelter Katalog"}`)
			}
			want := catalog
			translation := "Gebündelter Katalog"
			switch name {
			case "explicit catalog":
				want = filepath.Join(prefix, "user-catalog")
				writeCatalog(want, `{"Standalone catalog probe":"Eigener Katalog"}`)
				t.Setenv("RYOKU_I18N_DIR", want)
				translation = "Eigener Katalog"
			case "explicit empty catalog":
				t.Setenv("RYOKU_I18N_DIR", "")
				want = ""
			case "shared desktop catalog":
				want = ""
			}
			if err := prepareEnvironmentAt(filepath.Join(prefix, "bin")); err != nil {
				t.Fatal(err)
			}
			got, set := os.LookupEnv("RYOKU_I18N_DIR")
			if got != want || set != (name != "shared desktop catalog") {
				t.Fatalf("catalog environment = %q (set %v), want %q", got, set, want)
			}
			if want != "" {
				defer i18n.Use("en")
				i18n.Use("de")
				if got := i18n.T("Standalone catalog probe"); got != translation {
					t.Fatalf("installed catalog lookup = %q, want %q", got, translation)
				}
			}
		})
	}
}
