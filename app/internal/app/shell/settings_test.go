package shell

import (
	"image"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/pointer"

	"github.com/ryoku-dev/ryoku/docs/lithic/library/go/design"

	"ryoku/oni/app/internal/app/look"
	"ryoku/oni/app/internal/app/state"
	"ryoku/oni/app/internal/protocol"
)

// Every switch in Settings is driven here by the pointer. One that reads its
// own flip a frame late sends back the value it had, and looks fine doing it.
func TestSettingsSwitchesChangeWhatTheyName(t *testing.T) {
	stage := newStage(t, image.Pt(1440, 1300))
	settings := func() protocol.Settings { return stage.runtime.store.Snapshot().Settings }

	stage.open("settings/ask")
	habits := settings().Ask.Habits
	stage.click("More options")
	stage.click("Learn from the shell")
	stage.await("Learn from the shell flips", func() bool { return settings().Ask.Habits != habits })

	stage.open("settings/index")
	system, semantic := settings().Index.System, settings().Index.Semantic
	stage.click("Read this system")
	stage.await("Read this system flips", func() bool { return settings().Index.System != system })
	stage.click("Search by meaning")
	stage.await("Search by meaning flips", func() bool { return settings().Index.Semantic != semantic })

	stage.open("settings/agents")
	if stage.shell.preferences.MuteNotices {
		t.Fatal("notices start on")
	}
	stage.click("Tell me when an agent needs me")
	if !stage.shell.preferences.MuteNotices {
		t.Fatal("the notices switch did not turn them off")
	}

}

func TestAppearanceHandsTheDesktopLookToRyokuSettings(t *testing.T) {
	directory := t.TempDir()
	t.Setenv("PATH", directory)
	if err := os.WriteFile(filepath.Join(directory, "ryoku-shell"), []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	stage := newStage(t, image.Pt(1440, 900), Options{Preferences: state.AppPreferences{
		Appearance: look.Preferences{Choice: look.Choice{Design: "fluent", Mode: "light"}},
	}})
	if !stage.runtime.Theme().Desktop.Equal(stage.runtime.desktop) {
		t.Fatal("saved app preferences overrode Ryoku's shared style at startup")
	}
	stage.open("settings/appearance")
	for _, name := range []string{"Colours", "Light or dark", "Reduce motion"} {
		if _, ok := stage.named(name); ok {
			t.Fatalf("shared desktop offers a duplicate %q control", name)
		}
	}
	before := stage.runtime.Theme().Desktop
	stage.shell.setAppearance(look.Preferences{Choice: look.Choice{Design: "fluent"}})
	stage.settle()
	if !stage.runtime.Theme().Desktop.Equal(before) {
		t.Fatal("app preferences overrode Ryoku's shared style")
	}
	stage.click("Open Style")
	if len(stage.argv) != 1 {
		t.Fatalf("appearance launched %v, want Ryoku Settings", stage.argv)
	}
	want := []string{"ryoku-shell", "hub", "open", "style"}
	if !slices.Equal(stage.argv[0], want) {
		t.Fatalf("appearance argv = %q, want %q", stage.argv[0], want)
	}
}

func TestAppearanceStandaloneChangesTheOpenWindowWithoutChangingTheDesktop(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, name := range []string{"LITHIC_DESIGN", "LITHIC_MODE", "LITHIC_PALETTE_JSON"} {
		t.Setenv(name, "")
	}
	stage := newStage(t, image.Pt(1440, 1100))
	stage.open("settings/appearance")
	if _, ok := stage.named("Open Style"); ok {
		t.Fatal("ordinary desktop offers a missing Ryoku launcher")
	}
	theme := stage.runtime.Theme()
	if theme.Desktop.Design != design.Lithic || !theme.R.Dark {
		t.Fatalf("standalone default = %s, dark %v", theme.Desktop.Design, theme.R.Dark)
	}
	path := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "ryoku", "shell.json")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	shaper := theme.Shaper
	current := "Lithic"
	for _, style := range []string{"Material", "Adwaita", "Fluent", "Lithic"} {
		stage.click("Style: " + current)
		stage.click(style)
		want, _ := design.Parse(strings.ToLower(style))
		if theme.Desktop.Design != want || theme.Shaper != shaper {
			t.Fatalf("picking %s wears %s or reloads the faces", style, theme.Desktop.Design)
		}
		current = style
	}
	darkGround := theme.R.Ground
	stage.click("Light or dark: Dark")
	stage.click("Light")
	if theme.R.Dark || theme.R.Ground == darkGround {
		t.Fatal("Light did not change the open window's roles")
	}
	stage.click("Colours: Ryoku colours")
	stage.click("Wallpaper colours")
	if theme.Desktop.Colours.String() != "wallpaper" || theme.R.Dark {
		t.Fatal("wallpaper colours did not keep the chosen light tone")
	}
	stage.click("Light or dark: Light")
	stage.click("Dark")
	if !theme.R.Dark {
		t.Fatal("Dark did not change the open window's roles")
	}
	stage.click("Colours: Wallpaper colours")
	stage.click("Ryoku colours")
	if theme.Desktop.Colours.String() != "ryoku" {
		t.Fatal("signature colours were not restored")
	}
	stage.moving = true
	stage.click("Reduce motion")
	if theme.Desktop.ReduceMotion {
		t.Fatal("motion stayed reduced after switching it on")
	}
	stage.click("Reduce motion")
	stage.moving = false
	if !theme.Desktop.ReduceMotion {
		t.Fatal("motion did not become still again")
	}
	// A palette watcher update must not discard the app's choices.
	fresh := stage.runtime.desktop
	fresh.Design, fresh.Gloss = design.Adwaita, false
	stage.runtime.offerDesktop(fresh)
	stage.settle()
	if theme.Desktop.Design != design.Lithic || theme.Desktop.Gloss {
		t.Fatal("watcher discarded app preferences or stopped following unowned settings")
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != string(before) {
		t.Fatalf("app appearance changed shared config: %q, %v", after, err)
	}
	preferences := stage.shell.persistedPreferences(state.AppPreferences{Width: 1440, Height: 1100})
	if err := state.SaveAppPreferences(preferences); err != nil {
		t.Fatal(err)
	}
	if got := state.LoadAppPreferences(); !reflect.DeepEqual(got.Appearance, stage.shell.preferences.Appearance) {
		t.Fatalf("appearance did not survive saving: %+v", got.Appearance)
	}
	if len(stage.argv) != 0 {
		t.Fatalf("standalone appearance launched a desktop command: %v", stage.argv)
	}
}

func TestSettingsSteppersChangeWhatTheyName(t *testing.T) {
	stage := newStage(t, image.Pt(1440, 900))
	stage.open("settings/agents")
	before := stage.runtime.store.Snapshot().Settings.Agent.IdleStopMinutes
	stage.scrollToFeatureControl("Increase")
	stage.click("Increase")
	stage.await("the idle stop grows by a minute", func() bool {
		return stage.runtime.store.Snapshot().Settings.Agent.IdleStopMinutes == before+1
	})
}

// The sections stand in a column in the middle of the pane. The wheel used
// to move them only with the pointer over that column.
func TestTheWheelMovesSettingsFromBesideItsColumn(t *testing.T) {
	for _, size := range []image.Point{{1440, 900}, {700, 800}} {
		stage := newStage(t, size)
		stage.open("settings/chats")
		top, ok := stage.named("Prompt library")
		if !ok {
			t.Fatalf("at %v Settings does not show its first switch: %v", size, stage.names())
		}
		// beside the column, near the window's far edge
		beside := f32.Pt(float32(size.X-12), float32(size.Y/2))
		stage.queue(
			pointer.Event{Kind: pointer.Move, Position: beside},
			pointer.Event{Kind: pointer.Scroll, Position: beside, Scroll: f32.Pt(0, 240)},
		)
		stage.settle()
		if moved, still := stage.named("Prompt library"); still && moved.Desc.Bounds.Min.Y >= top.Desc.Bounds.Min.Y {
			t.Fatalf("at %v the wheel beside the column left the first switch at %d", size, moved.Desc.Bounds.Min.Y)
		}
	}
}
