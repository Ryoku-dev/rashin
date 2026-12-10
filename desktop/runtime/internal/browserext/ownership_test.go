package browserext

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveHostKeepsModifiedAndRyokuManifests(t *testing.T) {
	env := testEnv(t, "chromium")
	browser, _ := ByID("chromium")
	if _, err := env.EnsureHost(browser); err != nil {
		t.Fatal(err)
	}
	path := env.HostManifestPaths(browser)[0]
	modified := env.HostManifest(browser)
	modified["description"] = "My own bridge settings"
	if err := writeJSON(path, modified, 0600); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(filepath.Dir(path), "ryoku_theme.json")
	write(t, foreign, `{"name":"ryoku_theme","path":"/unrelated/ryoku-browser-host"}`)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = env.RemoveHost(browser); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != string(before) {
		t.Fatalf("modified host was changed: %v", err)
	}
	if data, err := os.ReadFile(foreign); err != nil || string(data) != `{"name":"ryoku_theme","path":"/unrelated/ryoku-browser-host"}` {
		t.Fatalf("foreign native host changed: %s, %v", data, err)
	}
}

func TestRemoveUserKeepsModifiedExternalExtension(t *testing.T) {
	env := testEnv(t, "chromium")
	shipPackage(t, env, "1.1.0")
	browser, _ := ByID("chromium")
	if _, err := env.InstallUser(browser); err != nil {
		t.Fatal(err)
	}
	path := env.userExternalPath(browser)
	write(t, path, `{"external_crx":"/my/other-extension.crx","external_version":"2"}`)
	if err := env.RemoveUser(browser); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != `{"external_crx":"/my/other-extension.crx","external_version":"2"}` {
		t.Fatalf("modified extension registration changed: %s, %v", data, err)
	}
	for _, host := range env.HostManifestPaths(browser) {
		if _, err := os.Stat(host); !os.IsNotExist(err) {
			t.Fatalf("unchanged native host remains: %v", err)
		}
	}
}

func TestRemoveRyoniPreservesRyokuPolicy(t *testing.T) {
	env := testEnv(t)
	shipPackage(t, env, "1.1.0")
	firefoxRoot(t, env)
	browser, _ := ByID("firefox")
	path := env.Sys("/etc/firefox/policies/policies.json")
	write(t, path, `{"policies":{"ExtensionSettings":{"ryoku-theme@ryoku.arch":{"install_url":"file:///usr/share/ryoku/browser/ryoku-theme.xpi","installation_mode":"normal_installed"}}}}`)
	if err := env.InstallSystem(browser); err != nil {
		t.Fatal(err)
	}
	if err := env.RemoveSystem(browser); err != nil {
		t.Fatal(err)
	}
	policies := readJSON(t, path)["policies"].(map[string]any)
	extensions := policies["ExtensionSettings"].(map[string]any)
	if _, ok := extensions[FirefoxExtID]; ok {
		t.Fatal("unchanged Ryoni policy remains")
	}
	other, ok := extensions["ryoku-theme@ryoku.arch"].(map[string]any)
	if !ok || other["install_url"] != "file:///usr/share/ryoku/browser/ryoku-theme.xpi" {
		t.Fatalf("Ryoku policy was changed: %v", extensions)
	}
}
