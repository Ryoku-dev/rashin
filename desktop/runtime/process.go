package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type presenceFrame struct {
	Locked bool `json:"locked"`
}

func parentPid(pid int) (int, error) {
	raw, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil {
		return 0, err
	}
	end := strings.LastIndexByte(string(raw), ')')
	if end < 0 || end+2 >= len(raw) {
		return 0, fmt.Errorf("invalid process stat for %d", pid)
	}
	fields := strings.Fields(string(raw[end+2:]))
	if len(fields) < 2 {
		return 0, fmt.Errorf("short stat for %d", pid)
	}
	return strconv.Atoi(fields[1])
}
func readKBField(r io.Reader, field string) (uint64, bool) {
	scan := bufio.NewScanner(r)
	prefix := field + ":"
	for scan.Scan() {
		line := scan.Text()
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		fields := strings.Fields(line[len(prefix):])
		if len(fields) == 0 {
			return 0, false
		}
		kb, err := strconv.ParseUint(fields[0], 10, 64)
		return kb << 10, err == nil
	}
	return 0, false
}
