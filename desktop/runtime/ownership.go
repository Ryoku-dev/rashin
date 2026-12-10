package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Neither a live broker nor a live onid lock may be stolen during migration.
// The service's singleton lock is already held when this runs, so any live
// broker here belongs to another supervisor, including a legacy Hyperion shell.
func ensureBrokerAvailable() error {
	path := filepath.Join(oniRuntimeDir(), "start.sock")
	conn, err := net.DialTimeout("unix", path, 200*time.Millisecond)
	if err == nil {
		defer conn.Close()
		pid := busPeerPID(conn)
		program, _ := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
		return fmt.Errorf("another supervisor owns Oni's start socket (pid %d, %s); stop or update that supervisor before starting Ryoni", pid, program)
	}
	if !errors.Is(err, os.ErrNotExist) && !errors.Is(err, syscall.ECONNREFUSED) {
		return err
	}
	fd, err := syscall.Open(filepath.Join(oniRuntimeDir(), "onid.lock"), syscall.O_RDWR|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer syscall.Close(fd)
	if err = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return errors.New("another Oni daemon still owns its state; wait for its supervisor to stop it before starting Ryoni")
	}
	return syscall.Flock(fd, syscall.LOCK_UN)
}
