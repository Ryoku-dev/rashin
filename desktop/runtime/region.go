package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	wm "ryoku-wm"
)

// The selector and capture are Wayland clients, not a distribution screenshot
// command. Only a cut wholly within one output is handed to the helper, whose
// anchor is in that output's logical coordinates.
func captureRegion() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := regionAllowed(); err != nil {
		return err
	}
	raw, err := exec.CommandContext(ctx, "slurp", "-f", "%x %y %w %h").Output()
	if err != nil {
		return err
	}
	var x, y, w, h int
	if _, err = fmt.Sscanf(strings.TrimSpace(string(raw)), "%d %d %d %d", &x, &y, &w, &h); err != nil || w <= 0 || h <= 0 {
		return errors.New("no screen region was selected")
	}
	client := wm.Open()
	defer client.Close()
	state, err := client.StateContext(ctx)
	if err != nil {
		return err
	}
	output := ""
	localX, localY := 0, 0
	for _, screen := range state.Outputs {
		if x >= screen.X && y >= screen.Y && x+w <= screen.X+screen.Width && y+h <= screen.Y+screen.Height {
			output = screen.Name
			localX = x - screen.X
			localY = y - screen.Y
			break
		}
	}
	if output == "" {
		return errors.New("select a region inside one display")
	}
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	if runtime == "" {
		return errors.New("XDG_RUNTIME_DIR is required for region capture")
	}
	geometry := fmt.Sprintf("%d,%d %dx%d", x, y, w, h)
	capture := exec.CommandContext(ctx, "grim", "-g", geometry, "-")
	pipe, err := capture.StdoutPipe()
	if err != nil {
		return err
	}
	if err = capture.Start(); err != nil {
		return err
	}
	pixels, readErr := io.ReadAll(io.LimitReader(pipe, oniScreenCaptureLimit+1))
	if len(pixels) > oniScreenCaptureLimit {
		_ = capture.Process.Kill()
	}
	waitErr := capture.Wait()
	if readErr != nil || waitErr != nil || len(pixels) > oniScreenCaptureLimit {
		return errors.New("could not capture the region")
	}
	image, err := oniScreenImage(pixels)
	clear(pixels)
	if err != nil {
		return err
	}
	prepared, err := base64.StdEncoding.DecodeString(image)
	if err != nil {
		return err
	}
	defer clear(prepared)
	if err = regionAllowed(); err != nil {
		return err
	}
	file, err := os.CreateTemp(runtime, "oni-shot-*.png")
	if err != nil {
		return err
	}
	path := file.Name()
	handed := false
	defer func() {
		if !handed {
			_ = os.Remove(path)
		}
	}()
	_, err = file.Write(prepared)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	value, err := roundTrip(encodeIPCRequest([]string{"call", "oni", "region", path, output, strconv.Itoa(localX), strconv.Itoa(localY), strconv.Itoa(w), strconv.Itoa(h)}))
	if err != nil {
		return err
	}
	if _, err = runResult(value); err != nil {
		return err
	}
	// QML owns the staged picture until runImages consumes it or the person
	// dismisses it. Never discard the file immediately after the IPC ack.
	handed = true
	return nil
}

func regionAllowed() error {
	value, err := roundTrip("call oni.capture.allowed {}")
	if err != nil {
		return err
	}
	var reply struct {
		OK     bool `json:"ok"`
		Result bool `json:"result"`
	}
	if json.Unmarshal([]byte(value), &reply) != nil || !reply.OK || !reply.Result {
		return errors.New("unlock your session and enable Oni Helper before capturing a region")
	}
	return nil
}
