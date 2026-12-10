package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// An explicit private-compositor proof, never a live-desktop test. The fixture
// supplies local selection/approval events, not a model or a real credential.
func TestStandaloneSurfaceProof(t *testing.T) {
	if os.Getenv("RYOKU_LIVE_DBUS") != "standalone-surface-proof" {
		t.Skip("requires an explicit private Wayland compositor")
	}
	useLiveSession(t)
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	if !strings.HasPrefix(runtime, "/tmp/ryoni-ui-proof.") || !strings.HasPrefix(os.Getenv("NIRI_SOCKET"), runtime+"/") {
		t.Fatal("refusing a non-private compositor")
	}
	wayland := os.Getenv("WAYLAND_DISPLAY")
	if !filepath.IsAbs(wayland) {
		wayland = filepath.Join(runtime, wayland)
	}
	if !strings.HasPrefix(wayland, runtime+"/") {
		t.Fatal("refusing a non-private Wayland display")
	}
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	for _, key := range []string{"LITHIC_MODE", "LITHIC_DESIGN", "LITHIC_PALETTE_JSON"} {
		t.Setenv(key, "")
	}
	preferencesPath := filepath.Join(os.Getenv("XDG_STATE_HOME"), "ryoku", "ryoni.json")
	if err := os.MkdirAll(filepath.Dir(preferencesPath), 0700); err != nil {
		t.Fatal(err)
	}
	newOniHelperFake(t)
	d, helper := newOniHelperTest(t, true)
	d.quit = make(chan struct{})
	d.proc = map[string]*exec.Cmd{}
	topic := d.registerTopic("settings")
	d.settings.mu.Lock()
	frame := d.settings.frameLocked()
	d.settings.mu.Unlock()
	topic.publish(frame)
	path := filepath.Join(t.TempDir(), "proof.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	defer close(d.quit)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go d.handle(conn)
		}
	}()
	work, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	desktop := filepath.Dir(work)
	logPath := filepath.Join(t.TempDir(), "qml.log")
	output, err := os.Create(logPath)
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	cmd := exec.Command("/usr/bin/qs", "--no-color", "-p", filepath.Join(desktop, "shell.qml"))
	cmd.Env = append(os.Environ(), "RYONI_BUS_SOCKET="+path, "QML_XHR_ALLOW_FILE_READ=1", "RYOKU_I18N_DIR="+filepath.Join(desktop, "..", "lib", "i18n", "catalog"), "QML_IMPORT_PATH="+filepath.Join(work, "qml"))
	cmd.Env = append(cmd.Env, "QML2_IMPORT_PATH="+filepath.Join(work, "qml"), "RYONI_SHARED_STYLE=0")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGTERM}
	cmd.Stdout, cmd.Stderr = output, output
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	d.mu.Lock()
	d.proc["shell"] = cmd
	d.mu.Unlock()
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		data, _ := os.ReadFile(logPath)
		if strings.Contains(string(data), "ERROR") || strings.Contains(string(data), "ReferenceError") || strings.Contains(string(data), "TypeError") {
			t.Errorf("QML surface errors:\n%s", data)
		}
	}()
	if !busAwaitServing("shell", "oni", 4*time.Second) {
		data, _ := os.ReadFile(logPath)
		t.Fatalf("Oni UI did not register:\n%s", data)
	}
	epoch, err := helper.access()
	if err != nil {
		t.Fatal(err)
	}
	selection := oniHelperSelection{Text: "The standalone Ryoni desktop assistant works independently of the desktop shell.", Mode: "read", Source: "selection", App: "org.example.Editor", Title: "Private proof document"}
	anchor := oniHelperAnchor{Output: "winit", X: 320, Y: 240, Kind: "selection", Rect: &oniHelperRect{X: 200, Y: 210, W: 240, H: 28}}
	if err = helper.present(epoch, selection, nil, anchor, true); err != nil {
		t.Fatal(err)
	}
	shot := func(name string) {
		// Let the actual entrance animation complete before asking the compositor
		// for pixels. This is a bounded presentation delay, not process polling.
		timer := time.NewTimer(650 * time.Millisecond)
		<-timer.C
		path := filepath.Join(filepath.Dir(runtime), name+".png")
		if data, err := exec.Command("/usr/bin/grim", "-o", "winit", path).CombinedOutput(); err != nil {
			t.Fatalf("capture: %v: %s", err, data)
		}
		t.Log("surface proof:", path)
	}
	shot("ryoni-helper-composer")
	ours, peer := net.Pipe()
	peerDone := make(chan struct{})
	request := oniApprovalRequest{ID: "0123456789abcdef0123456789abcdef", Kind: "tool", Title: "Allow this command?", Subject: "ls -- /tmp/private-proof", Detail: []string{"Requested by the private UI proof fixture.", "No command is executed by this proof."}, Risk: "normal", Requester: "Private proof", Options: []string{"deny", "once"}, Expires: time.Now().Add(2 * time.Minute).Unix()}
	go func() {
		defer close(peerDone)
		reader := bufio.NewReader(peer)
		_, _ = reader.ReadString('\n')
		message, _ := json.Marshal(struct {
			T string `json:"t"`
			oniApprovalRequest
		}{"approval", request})
		_, _ = fmt.Fprintln(peer, string(message))
		_, _ = reader.ReadString('\n')
	}()
	link := startOniLink(ours, d.oni.board, nil, nil, nil, nil)
	defer func() { link.close(); peer.Close(); <-peerDone }()
	for _, design := range []string{"lithic", "material", "adwaita", "fluent"} {
		var darkGround string
		for _, mode := range []string{"dark", "light"} {
			for _, colours := range []string{"ryoku", "wallpaper"} {
				reduce := mode == "light"
				value, _ := json.Marshal(map[string]any{"appearance": map[string]any{"design": design, "mode": mode, "colours": colours, "reduceMotion": reduce}})
				if err := os.WriteFile(preferencesPath+".tmp", value, 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(preferencesPath+".tmp", preferencesPath); err != nil {
					t.Fatal(err)
				}
				var reading struct {
					Design   string  `json:"design"`
					Dark     bool    `json:"dark"`
					Colours  string  `json:"colours"`
					Source   string  `json:"source"`
					Ground   string  `json:"ground"`
					Corner   float64 `json:"corner"`
					Motion   int     `json:"motion"`
					UiMotion int     `json:"uiMotion"`
				}
				wantMotion := 100
				if reduce {
					wantMotion = 0
				}
				deadline := time.Now().Add(2 * time.Second)
				for {
					value, callErr := ipcInvoke("shell", "oni", "appearance", "", nil)
					if callErr != nil {
						t.Fatal(callErr)
					}
					if err := json.Unmarshal([]byte(value), &reading); err != nil {
						t.Fatal(err)
					}
					if reading.Design == design && reading.Dark == (mode == "dark") && reading.Colours == colours && reading.Motion == wantMotion && reading.UiMotion == wantMotion {
						break
					}
					if time.Now().After(deadline) {
						t.Fatalf("appearance %s/%s/%s did not reach live tokens: %+v", design, mode, colours, reading)
					}
					time.Sleep(20 * time.Millisecond)
				}
				corner := reading.Corner - map[string]float64{"lithic": 12, "material": 28, "adwaita": 14, "fluent": 8}[design]
				if corner < -0.001 || corner > 0.001 {
					t.Fatalf("style corner did not change: %+v", reading)
				}
				if colours == "wallpaper" && reading.Source != "wallpaper" {
					t.Fatalf("wallpaper roles were not applied: %+v", reading)
				}
				if colours == "ryoku" {
					if mode == "dark" {
						darkGround = reading.Ground
					} else if reading.Ground == darkGround {
						t.Fatal("light mode did not change the surface ink")
					}
				}
				t.Logf("live appearance: %s/%s/%s motion=%d corner=%.1f ground=%s", design, mode, colours, reading.Motion, reading.Corner, reading.Ground)
			}
		}
	}
	shot("ryoni-helper-and-approval")
	helper.dismiss()
	if _, err = ipcInvoke("shell", "oni", "open", "", []string{"How can I inspect the current desktop?"}); err != nil {
		t.Fatal(err)
	}
	shot("ryoni-machine-ask")
}
