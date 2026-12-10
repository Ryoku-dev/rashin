package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

func secureServiceDir() error {
	if err := os.MkdirAll(serviceDir(), 0700); err != nil {
		return err
	}
	info, err := os.Lstat(serviceDir())
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || info.Mode().Perm() != 0700 || st.Uid != uint32(os.Getuid()) {
		return errors.New("Ryoni's runtime directory must be owned by this user with mode 0700")
	}
	return nil
}
func startDaemon() error {
	if err := secureServiceDir(); err != nil {
		return err
	}
	value, err := roundTrip("status")
	if err == nil && value == "ok" {
		return nil
	}
	logPath := filepath.Join(serviceDir(), "service.log")
	var cmd *exec.Cmd
	var done <-chan error
	if err != nil {
		var dial *net.OpError
		if !errors.As(err, &dial) || (!errors.Is(err, os.ErrNotExist) && !errors.Is(err, syscall.ECONNREFUSED)) {
			return err
		}
		if err = ensureBrokerAvailable(); err != nil {
			return err
		}
		fd, openErr := syscall.Open(logPath, syscall.O_CREAT|syscall.O_WRONLY|syscall.O_APPEND|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0600)
		if openErr != nil {
			return openErr
		}
		output := os.NewFile(uintptr(fd), logPath)
		cmd = exec.Command(sibling("ryoni-service"), "daemon")
		cmd.Stdout, cmd.Stderr = output, output
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		err = cmd.Start()
		output.Close()
		if err != nil {
			return err
		}
		exited := make(chan error, 1)
		done = exited
		go func() { exited <- cmd.Wait() }()
	}
	deadline := time.NewTimer(12 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	var candidateFailure error
	for {
		select {
		case candidateFailure = <-done:
			// A racing daemon may hold the singleton lock. Even an unsuccessful
			// candidate defers to the authenticated winner's readiness.
			done = nil
		case <-tick.C:
			value, readErr := roundTrip("status")
			if readErr == nil && value == "ok" {
				return nil
			}
			if readErr != nil {
				var dial *net.OpError
				if !errors.As(readErr, &dial) {
					return readErr
				}
			}
		case <-deadline.C:
			if cmd != nil && done != nil {
				_ = cmd.Process.Signal(syscall.SIGTERM)
			}
			if candidateFailure != nil {
				return fmt.Errorf("desktop service exited: %w (see %s)", candidateFailure, logPath)
			}
			return fmt.Errorf("desktop service did not become ready; see %s", logPath)
		}
	}
}
