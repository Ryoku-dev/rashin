package browserext

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func receiptDigest(kind, path string) string {
	if kind == "dir" {
		return ""
	}
	if kind == "policy" {
		data, err := os.ReadFile(path)
		if err != nil {
			return ""
		}
		var doc map[string]any
		if json.Unmarshal(data, &doc) != nil {
			return ""
		}
		policies, _ := doc["policies"].(map[string]any)
		entries, _ := policies["ExtensionSettings"].(map[string]any)
		entry, ok := entries[FirefoxExtID]
		if !ok {
			return ""
		}
		data, err = json.Marshal(entry)
		if err != nil {
			return ""
		}
		digest := sha256.Sum256(data)
		return hex.EncodeToString(digest[:])
	}
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_CLOEXEC|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return ""
	}
	file := os.NewFile(uintptr(fd), path)
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	digest := sha256.New()
	if _, err = io.Copy(digest, file); err != nil {
		return ""
	}
	return hex.EncodeToString(digest.Sum(nil))
}

func launcherBody() ([]byte, error) {
	bin, err := os.Executable()
	if err != nil {
		return nil, err
	}
	bin, err = filepath.EvalSymlinks(bin)
	if err != nil {
		return nil, err
	}
	return []byte("#!/bin/sh\nexec '" + strings.ReplaceAll(bin, "'", "'\\''") + "' native-host \"$@\"\n"), nil
}

// RemoveHost removes only byte-equivalent manifest data naming our own host
// launcher. A browser/admin edit becomes theirs, and is never taken back.
func (e Env) RemoveHost(b Browser) error {
	want, _ := json.Marshal(e.HostManifest(b))
	for _, path := range e.HostManifestPaths(b) {
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		var got map[string]any
		if json.Unmarshal(data, &got) != nil {
			continue
		}
		encoded, _ := json.Marshal(got)
		if string(encoded) != string(want) {
			continue
		}
		if err = os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	// A launcher shared by several browsers stays while any manifest still
	// names it, including a modified manifest the user chose to retain.
	for _, browser := range Browsers {
		for _, path := range e.HostManifestPaths(browser) {
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			var manifest map[string]any
			if json.Unmarshal(data, &manifest) == nil && manifest["path"] == e.Launcher() {
				return nil
			}
		}
	}
	wantBody, err := launcherBody()
	if err != nil {
		return err
	}
	got, err := os.ReadFile(e.Launcher())
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if string(got) != string(wantBody) {
		return nil
	}
	if err = os.Remove(e.Launcher()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
