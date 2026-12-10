// Command ryoni-app is Ryoni: the window where Ryoku's assistant is asked,
// set to work and watched, with Oni's own pages, and the small window Kura
// asks its passphrase in.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"ryoku-i18n"

	"ryoku/oni/app/internal/app/entry"
	"ryoku/oni/app/internal/oni/harden"
)

func main() {
	if err := prepareEnvironment(); err != nil {
		fmt.Fprintln(os.Stderr, i18n.Tf("ryoni-app: %v", err))
	}
	// first of all, in the window and in the passphrase window alike: both show secrets
	if err := harden.NoDumps(); err != nil {
		fmt.Fprintln(os.Stderr, i18n.Tf("ryoni-app: %v", err))
	}
	code, err := entry.Run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, i18n.Tf("ryoni-app: %v", err))
	}
	if code != 0 {
		os.Exit(code)
	}
}

// Installed siblings and catalogs must be found even when a desktop entry
// starts Ryoni through an absolute path outside the session's PATH.
func prepareEnvironment() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	return prepareEnvironmentAt(filepath.Dir(executable))
}

func prepareEnvironmentAt(directory string) error {
	path := directory
	if current := os.Getenv("PATH"); current != "" {
		path += string(os.PathListSeparator) + current
	}
	if err := os.Setenv("PATH", path); err != nil {
		return err
	}
	if _, explicit := os.LookupEnv("RYOKU_I18N_DIR"); explicit {
		return nil
	}
	share := os.Getenv("RYONI_SHARE")
	if share == "" {
		share = filepath.Join(directory, "..", "share", "ryoni")
	}
	catalog := filepath.Join(share, "i18n")
	if info, err := os.Stat(catalog); err == nil && info.IsDir() {
		return os.Setenv("RYOKU_I18N_DIR", catalog)
	}
	// A shared-desktop package may provide only the library's system catalog.
	return nil
}
