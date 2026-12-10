package main

import (
	"net"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestStandaloneRejectsForeignBrokerWithoutStealing(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	if err := os.Mkdir(oniRuntimeDir(), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(oniRuntimeDir(), "start.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = ensureBrokerAvailable(); err == nil {
		t.Fatal("accepted another supervisor's live start socket")
	}
	after, err := os.Lstat(path)
	if err != nil || !os.SameFile(before, after) {
		t.Fatalf("foreign socket was replaced: %v", err)
	}
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatalf("foreign supervisor was interrupted: %v", err)
	}
	conn.Close()
}

func TestStandaloneRejectsOrphanDaemonLock(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	if err := os.Mkdir(oniRuntimeDir(), 0700); err != nil {
		t.Fatal(err)
	}
	file, err := holdDaemonLock(filepath.Join(oniRuntimeDir(), "onid.lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err = ensureBrokerAvailable(); err == nil {
		t.Fatal("accepted an onid still owning its state")
	}
	if err = syscall.Flock(int(file.Fd()), syscall.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	if err = ensureBrokerAvailable(); err != nil {
		t.Fatalf("released daemon lock rejected: %v", err)
	}
}
