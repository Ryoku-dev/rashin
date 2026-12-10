package main

import (
	"errors"
	"os"
	"strconv"
	"testing"

	wm "ryoku-wm"
)

func TestOniLiveFocusedContext(t *testing.T) {
	if os.Getenv("RYOKU_LIVE_DBUS") != "oni-context-fixture" {
		t.Skip("requires the explicit Oni text-field fixture")
	}
	useLiveSession(t)
	fixturePID, err := strconv.Atoi(os.Getenv("RYOKU_ONI_FIXTURE_PID"))
	if err != nil || fixturePID <= 0 {
		t.Fatal("fixture PID is required")
	}
	client := wm.Open()
	state, err := client.State()
	client.Close()
	if err != nil {
		t.Fatal("cannot check focused fixture")
	}
	fixtureFocused := false
	fixtureWindow := os.Getenv("RYOKU_ONI_FIXTURE_WINDOW")
	for _, window := range state.Windows {
		if window.FocusOrder == 0 && window.Pid == fixturePID && (fixtureWindow == "" || window.ID == fixtureWindow) {
			fixtureFocused = true
		}
		if window.FocusOrder == 0 {
			t.Logf("provider focused pid=%d", window.Pid)
		}
	}
	if !fixtureFocused {
		t.Fatal("fixture is not the focused app in the Ryoku provider state")
	}
	got, err := oniFocusedContext()
	expectedSource := os.Getenv("RYOKU_ONI_FIXTURE_SOURCE")
	if expectedSource == "protected" {
		if !errors.Is(err, errOniProtectedField) {
			t.Fatalf("protected fixture: %v", err)
		}
		return
	}
	if expectedSource == "" {
		expectedSource = "field"
	}
	expectedText := "A short synthetic sentence for Oni."
	if fixtureWindow != "" {
		expectedText = "A synthetic browser draft for Oni."
		if expectedSource == "selection" {
			expectedText = "A separate highlighted test phrase."
		}
	}
	if os.Getenv("RYOKU_ONI_FIXTURE_ELECTRON") == "1" {
		expectedText = "A synthetic Electron draft for Oni."
	}
	if os.Getenv("RYOKU_ONI_FIXTURE_RICH") == "1" {
		expectedText = "A synthetic rich text draft.\nA second synthetic paragraph."
		if expectedSource == "selection" {
			expectedText = "rich text"
		}
	}
	if err != nil || got.Source != expectedSource || got.Text != expectedText {
		t.Fatalf("focused fixture context unavailable: source=%q length=%d expectedLength=%d err=%v", got.Source, len(got.Text), len(expectedText), err)
	}
}
