package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"
)

// The original full shell schema is intentionally not imported: Oni must keep
// every other writer's settings verbatim and must never apply desktop defaults.
type settingsStore struct {
	mu       sync.Mutex
	path     string
	raw      map[string]any
	onChange func([]byte)
}

func newSettingsStore(path string) *settingsStore {
	s := &settingsStore{path: path, raw: map[string]any{}}
	s.readLocked()
	return s
}
func (s *settingsStore) readLocked() {
	raw := map[string]any{}
	if data, err := os.ReadFile(s.path); err == nil && json.Unmarshal(data, &raw) == nil && raw != nil {
		s.raw = raw
	} else {
		s.raw = map[string]any{}
	}
}
func (s *settingsStore) frameLocked() []byte { data, _ := json.Marshal(s.raw); return data }
func getByPath(root map[string]any, segs []string) (any, error) {
	var value any = root
	for _, seg := range segs {
		object, ok := value.(map[string]any)
		if !ok {
			return nil, errors.New("settings path is not an object")
		}
		value, ok = object[seg]
		if !ok {
			return nil, os.ErrNotExist
		}
	}
	return value, nil
}
func setByPath(root map[string]any, segs []string, value json.RawMessage, create bool) error {
	var decoded any
	if err := json.Unmarshal(value, &decoded); err != nil {
		return err
	}
	if len(segs) == 0 {
		return errors.New("empty settings path")
	}
	for _, seg := range segs {
		if seg == "" || seg == "__proto__" || seg == "constructor" || seg == "prototype" {
			return errors.New("invalid settings path")
		}
	}
	object := root
	for _, seg := range segs[:len(segs)-1] {
		child, ok := object[seg].(map[string]any)
		if !ok {
			if _, exists := object[seg]; exists || !create {
				return errors.New("settings path is not an object")
			}
			child = map[string]any{}
			object[seg] = child
		}
		object = child
	}
	object[segs[len(segs)-1]] = decoded
	return nil
}
func lockSettingsFile(path string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX); err != nil {
		file.Close()
		return nil, err
	}
	return func() { _ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN); _ = file.Close() }, nil
}
func (s *settingsStore) patch(path string, value json.RawMessage) error {
	s.mu.Lock()
	unlock, err := lockSettingsFile(s.path)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	defer unlock()
	full := map[string]any{}
	if data, readErr := os.ReadFile(s.path); readErr == nil {
		if err = json.Unmarshal(data, &full); err != nil || full == nil {
			s.mu.Unlock()
			return errors.New("could not read existing settings; nothing was overwritten")
		}
	} else if !os.IsNotExist(readErr) {
		s.mu.Unlock()
		return readErr
	}
	if err = setByPath(full, strings.Split(path, "."), value, true); err != nil {
		s.mu.Unlock()
		return err
	}
	data, err := json.MarshalIndent(full, "", "  ")
	if err != nil {
		s.mu.Unlock()
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(s.path), ".ryoni-settings-*")
	if err != nil {
		s.mu.Unlock()
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if err = file.Chmod(0600); err == nil {
		_, err = file.Write(append(data, '\n'))
	}
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(name, s.path)
	}
	if err != nil {
		s.mu.Unlock()
		return err
	}
	s.raw = full
	frame := s.frameLocked()
	callback := s.onChange
	s.mu.Unlock()
	if callback != nil {
		callback(frame)
	}
	return nil
}
func (s *settingsStore) reload() {
	s.mu.Lock()
	s.readLocked()
	frame := s.frameLocked()
	callback := s.onChange
	s.mu.Unlock()
	if callback != nil {
		callback(frame)
	}
}
func (d *daemon) startSettings() {
	s := newSettingsStore(filepath.Join(ryokuConfigDir(), "shell.json"))
	d.settings = s
	topic := d.registerTopic("settings")
	s.onChange = func(frame []byte) { topic.publish(frame); d.syncOni(frame) }
	s.mu.Lock()
	frame := s.frameLocked()
	s.mu.Unlock()
	topic.publish(frame)
	d.registerCall("settings.get", func(json.RawMessage) (any, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		return json.RawMessage(s.frameLocked()), nil
	})
	d.registerCall("settings.patch", func(raw json.RawMessage) (any, error) {
		var request struct {
			Path  string          `json:"path"`
			Value json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(raw, &request); err != nil {
			return nil, err
		}
		return nil, s.patch(request.Path, request.Value)
	})
}
func (s *settingsStore) watch(quit <-chan struct{}) {
	if os.MkdirAll(filepath.Dir(s.path), 0755) != nil {
		return
	}
	fd, err := unix.InotifyInit1(unix.IN_CLOEXEC | unix.IN_NONBLOCK)
	if err != nil {
		return
	}
	defer unix.Close(fd)
	if _, err = unix.InotifyAddWatch(fd, filepath.Dir(s.path), unix.IN_CLOSE_WRITE|unix.IN_MOVED_TO|unix.IN_DELETE|unix.IN_CREATE); err != nil {
		return
	}
	wake, cancel, err := quitEventFD(quit)
	if err != nil {
		return
	}
	defer unix.Close(wake)
	defer cancel()
	buffer := make([]byte, 8192)
	s.reload()
	for {
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}, {Fd: int32(wake), Events: unix.POLLIN}}
		if _, err = unix.Poll(fds, -1); err == unix.EINTR {
			continue
		} else if err != nil || fds[1].Revents != 0 {
			return
		}
		n, err := unix.Read(fd, buffer)
		if err == unix.EAGAIN {
			continue
		}
		if err != nil {
			return
		}
		for _, event := range decodeFileEvents(buffer[:n]) {
			if event.name == filepath.Base(s.path) {
				s.reload()
				break
			}
		}
	}
}

// stringsAt filters hand-edited lists without changing their stored value.
func (s *settingsStore) stringsAt(path string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, err := getByPath(s.raw, strings.Split(path, "."))
	if err != nil {
		return nil
	}
	list, ok := value.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		if text, ok := item.(string); ok && text != "" {
			out = append(out, text)
		}
	}
	return out
}

func (s *settingsStore) boolAt(path string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, err := getByPath(s.raw, strings.Split(path, "."))
	if err != nil {
		return false
	}
	enabled, _ := value.(bool)
	return enabled
}
