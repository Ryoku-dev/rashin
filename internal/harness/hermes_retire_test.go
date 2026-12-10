package harness

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ryoku/oni/internal/harness/harnesstest"
)

func TestHermesActivationRetirementPreservesOtherBytes(t *testing.T) {
	for _, tc := range []struct{ name, before, want string }{
		{"flow first", "plugins: {enabled: [ryoku-oni, other], disabled: [another]} # keep\n", "plugins: {enabled: [ other], disabled: [another]} # keep\n"},
		{"flow last", "plugins:\n  enabled: [other, 'ryoku-oni']\n", "plugins:\n  enabled: [other ]\n"},
		{"flow only", "plugins: {enabled: [\"ryoku-oni\"], keep: true}\n", "plugins: {enabled: [], keep: true}\n"},
		{"flow repeated", "plugins: {enabled: [ryoku-oni, ryoku-oni, other, ryoku-oni]}\n", "plugins: {enabled: [  other ]}\n"},
		{"both lists", "plugins:\n  enabled: [other, ryoku-oni]\n  disabled: [ryoku-oni, third]\n", "plugins:\n  enabled: [other ]\n  disabled: [ third]\n"},
		{"block", "# mine\nplugins:\n  enabled:\n    - before\n    - ryoku-oni # preserve note\n    - after\nother: 1 # unchanged\n", "# mine\nplugins:\n  enabled:\n    - before\n     # preserve note\n    - after\nother: 1 # unchanged\n"},
		{"block only", "plugins:\n  enabled: # keep\n    - ryoku-oni\n", "plugins:\n  enabled: [] # keep\n"},
		{"indentless", "plugins:\n  enabled:\n  - ryoku-oni\n  disabled: [other]\n", "plugins:\n  enabled: []\n  disabled: [other]\n"},
		{"CRLF", "plugins:\r\n  enabled:\r\n    - ryoku-oni\r\n    - other\r\n", "plugins:\r\n  enabled:\r\n    - other\r\n"},
		{"unicode prefix", "plugins: {note: '日本語', enabled: [other, ryoku-oni]}\n", "plugins: {note: '日本語', enabled: [other ]}\n"},
		{"escaped string", "plugins: {enabled: [\"\\x72yoku-oni\", other]}\n", "plugins: {enabled: [ other]}\n"},
		{"unrelated own word", "unrelated: ryoku-oni\nplugins: {enabled: [other]}\n", "unrelated: ryoku-oni\nplugins: {enabled: [other]}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := dropHermesActivation([]byte(tc.before))
			if err != nil || string(got) != tc.want {
				t.Fatalf("got %q (%v), want %q", got, err, tc.want)
			}
			again, err := dropHermesActivation(got)
			if err != nil || !bytes.Equal(again, got) {
				t.Fatalf("second retirement changed config: %q (%v)", again, err)
			}
		})
	}
}

func TestHermesActivationAliasesAreConflicts(t *testing.T) {
	for _, content := range []string{
		"list: &shared [ryoku-oni, other]\nplugins: {enabled: *shared}\n",
		"plugins: {enabled: &shared [ryoku-oni, other]}\ncopy: *shared\n",
		"id: &oni ryoku-oni\nplugins: {enabled: [other, *oni]}\n",
		"base: &base {plugins: {enabled: [ryoku-oni]}}\n<<: *base\n",
		"base: &base {enabled: [ryoku-oni]}\nplugins: {<<: *base}\n",
		"plugins: {enabled: [ryoku-oni], enabled: [other]}\n",
	} {
		if _, err := dropHermesActivation([]byte(content)); err == nil {
			t.Fatalf("shared/ambiguous activation was not reported: %s", content)
		}
	}
}

func TestOfflineRetireHermesActivationAndLegacyFiles(t *testing.T) {
	home := harnesstest.Home(t)
	root := filepath.Join(home, "Hermes moved profile")
	t.Setenv("HERMES_HOME", root)
	rec, _ := Lookup("hermes")
	files := DriverFor(rec).Files(rec, home)
	for _, file := range files {
		if err := os.MkdirAll(filepath.Dir(file.Path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file.Path, []byte(file.Content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	config := filepath.Join(root, "config.yaml")
	before := "# personal\nplugins:\n  enabled: [other, ryoku-oni]\n  disabled: [third]\nmodel: {default: mine}\n"
	if err := os.WriteFile(config, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	if err := DisconnectAll(); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(config)
	if err != nil || string(after) != strings.Replace(before, ", ryoku-oni", " ", 1) {
		t.Fatalf("unrelated Hermes settings changed: %q (%v)", after, err)
	}
	for _, file := range files {
		if _, err := os.Stat(file.Path); !os.IsNotExist(err) {
			t.Fatalf("legacy integration left behind: %s (%v)", file.Path, err)
		}
	}
	if err := DisconnectAll(); err != nil {
		t.Fatal(err)
	}
}
