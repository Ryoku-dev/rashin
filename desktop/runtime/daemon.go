package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	wm "ryoku-wm"
	"ryoku-wm/hyprland"
	"ryoku-wm/niri"
)

// The standalone adapter owns only Oni, its control bus and its QML surfaces.
// Compositor providers run as subcommands of this same executable; no desktop
// distribution's shell or host daemon participates in the trust chain.
type daemon struct {
	mu           sync.Mutex
	proc         map[string]*exec.Cmd
	quit         chan struct{}
	closed       bool
	ln           net.Listener
	stopOnce     sync.Once
	stopped      chan struct{}
	clients      sync.WaitGroup
	stopErr      error
	uiDone       chan struct{}
	topicsMu     sync.Mutex
	topics       map[string]*stateTopic
	callsMu      sync.Mutex
	calls        map[string]callFunc
	callLanes    map[string]string
	settings     *settingsStore
	oni          *oniService
	oniMachine   *oniMachine
	oniHelper    *oniHelper
	wmc          *wm.Client
	wmMu         sync.Mutex
	activeMon    string
	wmOutputs    []wm.Output
	wmWorkspaces []wm.Workspace
	wmWindows    []wm.Window
	wmKbdLayout  string
	wmKbdList    []string
	wmOverview   bool
	wmReady      bool
	wmVersions   map[string]int
	wmTopic      *stateTopic
	wmFocusTopic *stateTopic
	dictTopic    *stateTopic
	dictConn     *dictateConn
	dictateMu    sync.Mutex
	dictFrame    dictationFrame
	voiceMu      sync.Mutex
	sleep        sleepCycle
	locked       atomic.Bool
}

type sleepCycle struct{ sleeping atomic.Bool }

func (s *sleepCycle) sleepInProgress() bool             { return s.sleeping.Load() }
func (d *daemon) currentSleepCycle() *sleepCycle        { return &d.sleep }
func capDur(value, ceiling time.Duration) time.Duration { return min(value, ceiling) }
func stateDir() string {
	if path := os.Getenv("XDG_STATE_HOME"); path != "" {
		return path
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state")
}
func ryokuConfigDir() string {
	path := os.Getenv("XDG_CONFIG_HOME")
	if path == "" {
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, ".config")
	}
	return filepath.Join(path, "ryoku")
}
func serviceDir() string {
	path := os.Getenv("XDG_RUNTIME_DIR")
	if path == "" {
		return filepath.Join(os.TempDir(), fmt.Sprintf("ryoni-%d", os.Getuid()))
	}
	return filepath.Join(path, "ryoni")
}
func sockPath() string { return filepath.Join(serviceDir(), "service.sock") }
func desktopDir() string {
	if path := os.Getenv("RYONI_DESKTOP_DIR"); path != "" {
		return path
	}
	exe, _ := os.Executable()
	exe, _ = filepath.EvalSymlinks(exe)
	return filepath.Join(filepath.Dir(exe), "..", "share", "ryoni", "desktop")
}
func sibling(name string) string {
	exe, err := os.Executable()
	if err != nil {
		return name
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return name
	}
	return filepath.Join(filepath.Dir(exe), name)
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	_ = os.Setenv("RYONI_WM_EXECUTABLE", exe)
	_ = os.Setenv("PATH", filepath.Dir(exe)+string(os.PathListSeparator)+os.Getenv("PATH"))
	// Match the app's SharedStyleAvailable criterion, without invoking it.
	sharedStyle := "0"
	if _, err := exec.LookPath("ryoku-shell"); err == nil {
		sharedStyle = "1"
	}
	_ = os.Setenv("RYONI_SHARED_STYLE", sharedStyle)
	if len(os.Args) >= 3 && os.Args[1] == "wm-provider" {
		provider := os.Args[2]
		os.Args = append([]string{os.Args[0]}, os.Args[3:]...)
		switch provider {
		case "hyprland":
			hyprland.Run()
		case "niri":
			niri.Run()
		default:
			log.Fatalf("unsupported compositor %q", provider)
		}
		return
	}
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: ryoni-service start|daemon|stop|native-host|browser|wm|ipc|call|ask|region")
		os.Exit(2)
	}
	args := os.Args[2:]
	switch os.Args[1] {
	case "daemon":
		err = runDaemon()
	case "start":
		err = startDaemon()
	case "region":
		err = captureRegion()
	case "stop":
		err = stopDaemon()
	case "native-host":
		os.Exit(runBrowserHost())
	case "browser":
		os.Exit(browserCommand(args))
	case "wm":
		err = runWM(args)
	case "ipc":
		var value string
		value, err = roundTrip(encodeIPCRequest(args))
		if err == nil {
			value, err = runResult(value)
			if value != "" {
				fmt.Println(strings.TrimPrefix(value, "ok\n"))
			}
		}
	case "call":
		if len(args) < 1 || len(args) > 2 {
			err = errors.New("call: expected method [JSON]")
			break
		}
		raw := "{}"
		if len(args) == 2 {
			raw = args[1]
		}
		var value string
		value, err = roundTrip("call " + args[0] + " " + raw)
		if err == nil {
			fmt.Println(value)
		}
	case "ask":
		words := append([]string{"call", "oni", "open"}, args...)
		var value string
		value, err = roundTrip(encodeIPCRequest(words))
		if err == nil {
			_, err = runResult(value)
		}
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ryoni-service:", err)
		os.Exit(1)
	}
}

func runWM(args []string) error {
	if len(args) == 0 {
		return errors.New("wm: expected state, caps, act or watch")
	}
	detection := wm.Detect()
	switch detection.Name {
	case "hyprland", "niri":
	default:
		return wm.ErrNoProvider
	}
	// Keep the provider's complete existing CLI without exposing it on the bus.
	cmd := exec.Command(sibling("ryoni-service"), append([]string{"wm-provider", detection.Name}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func holdDaemonLock(path string) (*os.File, error) {
	fd, err := syscall.Open(path, syscall.O_CREAT|syscall.O_RDWR|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	var st syscall.Stat_t
	if err = syscall.Fstat(fd, &st); err != nil || st.Uid != uint32(os.Getuid()) || st.Mode&syscall.S_IFMT != syscall.S_IFREG {
		f.Close()
		return nil, errors.New("unsafe runtime lock")
	}
	if err = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func runDaemon() error {
	if _, err := exec.LookPath("qs"); err != nil {
		return errors.New("Quickshell (qs) is required for Oni's approval and helper surfaces")
	}
	if _, err := os.Stat(filepath.Join(desktopDir(), "shell.qml")); err != nil {
		return err
	}
	if err := secureServiceDir(); err != nil {
		return err
	}
	lock, err := holdDaemonLock(filepath.Join(serviceDir(), "service.lock"))
	if err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil
		}
		return err
	}
	defer lock.Close()
	if err = ensureBrokerAvailable(); err != nil {
		return err
	}
	if fi, err := os.Lstat(sockPath()); err == nil {
		if fi.Mode()&os.ModeSocket == 0 || fi.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
			return errors.New("unsafe service socket")
		}
		if err = os.Remove(sockPath()); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	ln, err := net.Listen("unix", sockPath())
	if err != nil {
		return err
	}
	defer ln.Close()
	if err = os.Chmod(sockPath(), 0600); err != nil {
		return err
	}
	d := &daemon{proc: map[string]*exec.Cmd{}, quit: make(chan struct{}), stopped: make(chan struct{}), uiDone: make(chan struct{}), ln: ln, wmc: wm.Open()}
	defer d.wmc.Close()
	if err := os.MkdirAll(filepath.Join(stateDir(), "ryoku"), 0700); err != nil {
		return err
	}
	d.startSettings()
	d.startPresence()
	d.startWM()
	d.startDictation()
	d.startOni()
	d.registerCall("oni.capture.allowed", func(json.RawMessage) (any, error) {
		if d.oniHelper == nil {
			return false, nil
		}
		_, err := d.oniHelper.access()
		return err == nil && !isLocked(), nil
	})
	if err = d.oni.activateBroker(); err != nil {
		d.signalQuit()
		d.oni.stopBroker()
		return err
	}
	go d.settings.watch(d.quit)
	go d.superviseUI()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(signals)
	go func() {
		select {
		case <-signals:
			d.shutdown()
		case <-d.quit:
		}
	}()
	for {
		conn, err := ln.Accept()
		if err == nil && busPeerPID(conn) <= 0 {
			conn.Close()
			continue
		}
		if err != nil {
			select {
			case <-d.quit:
				<-d.stopped
				d.clients.Wait()
				return d.stopErr
			default:
				d.shutdown()
				return err
			}
		}
		d.clients.Add(1)
		go func() { defer d.clients.Done(); d.handle(conn) }()
	}
}

func (d *daemon) superviseUI() {
	defer close(d.uiDone)
	for {
		select {
		case <-d.quit:
			return
		default:
		}
		cmd := exec.Command("qs", "-p", filepath.Join(desktopDir(), "shell.qml"))
		cmd.Env = append(os.Environ(), "RYONI_BUS_SOCKET="+sockPath(), "RYOKU_I18N_DIR="+filepath.Join(desktopDir(), "..", "i18n"), "QML_IMPORT_PATH="+qmlDir()+string(os.PathListSeparator)+os.Getenv("QML_IMPORT_PATH"))
		cmd.Env = append(cmd.Env, "QML2_IMPORT_PATH="+qmlDir()+string(os.PathListSeparator)+os.Getenv("QML2_IMPORT_PATH"))
		cmd.Env = append(cmd.Env, "RYONI_SERVICE="+sibling("ryoni-service"), "QML_XHR_ALLOW_FILE_READ=1")
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGTERM}
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		d.mu.Lock()
		if d.closed {
			d.mu.Unlock()
			return
		}
		err := cmd.Start()
		if err == nil {
			d.proc["shell"] = cmd
		}
		d.mu.Unlock()
		if err == nil {
			err = cmd.Wait()
		}
		d.mu.Lock()
		delete(d.proc, "shell")
		d.mu.Unlock()
		if err != nil {
			log.Printf("Oni UI: %v", err)
		}
		select {
		case <-d.quit:
			return
		case <-time.After(time.Second):
		}
	}
}

func (d *daemon) signalQuit() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.closed {
		d.closed = true
		close(d.quit)
		if d.ln != nil {
			d.ln.Close()
		}
	}
}
func (d *daemon) shutdown() {
	d.stopOnce.Do(func() {
		d.signalQuit()
		if d.oni != nil {
			d.oni.mu.Lock()
			unwire := d.oni.gate.seen && d.oni.gate.oniOn
			d.oni.brokerStopped = true
			d.oni.mu.Unlock()
			d.oni.stopBroker()
			d.oni.mu.Lock()
			exited := d.oni.childExit
			d.oni.mu.Unlock()
			if exited != nil {
				<-exited
			}
			d.oni.retireWG.Wait()
			if unwire {
				path, err := onidExecutable()
				if err != nil {
					d.stopErr = err
				} else {
					d.stopErr = d.oni.runRetire(exec.Command(path, "unwire"))
				}
			}
		}
		if d.oniHelper != nil {
			d.oniHelper.configure(false, nil)
		}
		if d.dictConn != nil {
			d.dictConn.close()
		}
		d.mu.Lock()
		cmd := d.proc["shell"]
		d.mu.Unlock()
		if cmd != nil && cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
			select {
			case <-d.uiDone:
			case <-time.After(3 * time.Second):
				_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
				<-d.uiDone
			}
		}
		close(d.stopped)
	})
}
func (d *daemon) handle(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	r := bufio.NewReader(conn)
	line, err := readBusLine(r, 4<<20)
	if err != nil {
		return
	}
	cmd := strings.TrimSpace(string(line))
	switch {
	case cmd == "stop":
		d.shutdown()
		if d.stopErr != nil {
			fmt.Fprintln(conn, "err "+d.stopErr.Error())
		} else {
			fmt.Fprintln(conn, "ok")
		}
	case cmd == "status":
		if d.uiReady() {
			fmt.Fprintln(conn, "ok")
		} else {
			fmt.Fprintln(conn, "err Oni's desktop surfaces are not ready")
		}
	case strings.HasPrefix(cmd, "bus "):
		d.serveBus(conn, r, strings.TrimPrefix(cmd, "bus "))
	case strings.HasPrefix(cmd, "subscribe "):
		d.serveSubscription(conn, cmd)
	case strings.HasPrefix(cmd, "call "):
		d.serveCalls(conn, r, cmd)
	case strings.HasPrefix(cmd, "ipc "):
		fmt.Fprintln(conn, ipcRequest(strings.TrimPrefix(cmd, "ipc ")))
	default:
		fmt.Fprintln(conn, d.dispatch(cmd))
	}
}
func (d *daemon) dispatch(line string) string {
	switch {
	case strings.HasPrefix(line, "call "):
		return d.handleCall(line)
	case strings.HasPrefix(line, "ipc "):
		return ipcRequest(strings.TrimPrefix(line, "ipc "))
	default:
		return "err unknown runtime command"
	}
}

func roundTrip(line string) (string, error) {
	conn, err := net.DialTimeout("unix", sockPath(), time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	if err = admitService(conn); err != nil {
		return "", err
	}
	if _, err = fmt.Fprintln(conn, line); err != nil {
		return "", err
	}
	if uc, ok := conn.(*net.UnixConn); ok {
		_ = uc.CloseWrite()
	}
	body, err := io.ReadAll(conn)
	return strings.TrimRight(string(body), "\n"), err
}
func stopDaemon() error {
	value, err := roundTrip("stop")
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = runResult(value)
	return err
}
func admitService(conn net.Conn) error {
	pid := busPeerPID(conn)
	if pid <= 0 {
		return errors.New("untrusted runtime socket")
	}
	want, err := os.Stat(sibling("ryoni-service"))
	if err != nil {
		return err
	}
	got, err := os.Stat(fmt.Sprintf("/proc/%d/exe", pid))
	if err == nil && os.SameFile(want, got) {
		return nil
	}
	path, _ := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
	if path == sibling("ryoni-service")+" (deleted)" {
		return nil
	}
	return errors.New("something else is answering on the Ryoni runtime socket")
}

func isLocked() bool { return runtimeLocked.Load() }

var runtimeLocked atomic.Bool

func qmlDir() string {
	local := filepath.Join(desktopDir(), "runtime", "qml")
	if _, err := os.Stat(local); err == nil {
		return local
	}
	return filepath.Join(desktopDir(), "..", "qml")
}
