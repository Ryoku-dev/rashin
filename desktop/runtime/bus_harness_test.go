package main

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type busMsg struct {
	Op      string          `json:"op"`
	V       int             `json:"v"`
	Topics  []string        `json:"topics"`
	Methods []string        `json:"methods"`
	Topic   string          `json:"topic"`
	Rev     uint64          `json:"rev"`
	Base    uint64          `json:"base"`
	Seq     uint64          `json:"seq"`
	Dropped int             `json:"dropped"`
	Data    json.RawMessage `json:"data"`
	Patch   json.RawMessage `json:"patch"`
	ID      json.RawMessage `json:"id"`
	OK      bool            `json:"ok"`
	Result  json.RawMessage `json:"result"`
	Error   string          `json:"error"`
	Target  string          `json:"target"`
	Fn      string          `json:"fn"`
	Args    []string        `json:"args"`
}

type busTestClient struct {
	t    *testing.T
	conn net.Conn
	r    *bufio.Reader
}

func dialBus(t *testing.T, d *daemon, handshake string, pipelined ...any) *busTestClient {
	t.Helper()
	client, server := net.Pipe()
	go d.handle(server)
	t.Cleanup(func() { _ = client.Close() })
	payload := "bus " + handshake + "\n"
	for _, p := range pipelined {
		b, _ := json.Marshal(p)
		payload += string(b) + "\n"
	}
	_ = client.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if _, err := client.Write([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	return &busTestClient{t: t, conn: client, r: bufio.NewReader(client)}
}

func (c *busTestClient) send(v any) {
	c.t.Helper()
	b, _ := json.Marshal(v)
	_ = c.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if _, err := c.conn.Write(append(b, '\n')); err != nil {
		c.t.Fatal(err)
	}
}

func (c *busTestClient) next() busMsg {
	c.t.Helper()
	m, err := c.read(2 * time.Second)
	if err != nil {
		c.t.Fatalf("reading bus message: %v", err)
	}
	return m
}

func (c *busTestClient) read(wait time.Duration) (busMsg, error) {
	_ = c.conn.SetReadDeadline(time.Now().Add(wait))
	line, err := c.r.ReadBytes('\n')
	if err != nil {
		return busMsg{}, err
	}
	var m busMsg
	if err := json.Unmarshal(line, &m); err != nil {
		c.t.Fatalf("bad bus line %q: %v", line, err)
	}
	return m, nil
}

func (c *busTestClient) quiet() {
	c.t.Helper()
	if m, err := c.read(80 * time.Millisecond); err == nil {
		c.t.Fatalf("unexpected message %+v", m)
	}
}

func shellHello(t *testing.T, d *daemon, pipelined ...any) *busTestClient {
	t.Helper()
	c := dialBus(t, d, `{"v":1,"client":"shell","pid":4242}`, pipelined...)
	if m := c.next(); m.Op != "hello" {
		t.Fatalf("first message = %+v, want hello", m)
	}
	return c
}

func busWaitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func pidAlive(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	if err := p.Signal(syscall.Signal(0)); err != nil {
		return false
	}
	st, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil {
		return false
	}
	if i := strings.LastIndexByte(string(st), ')'); i > 0 {
		fields := strings.Fields(string(st)[i+1:])
		if len(fields) > 0 && fields[0] == "Z" {
			return false
		}
	}
	return true
}
