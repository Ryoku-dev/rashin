package look

import (
	"testing"

	"github.com/ryoku-dev/ryoku/docs/lithic/library/go/design"
)

func TestAppearanceDefaultsKeepTheLegacyDesktopReading(t *testing.T) {
	desktop(t)
	live := Read(Choice{})
	if got := (Preferences{}).Apply(live); !got.Equal(live) {
		t.Fatal("absent app preferences changed the legacy reading")
	}
	// A bad stored word must not erase the other preferences or black out the app.
	preferences := (Preferences{Choice: Choice{Design: "missing", Mode: "dark", Colours: "wallpaper"}}).Normalize()
	got := preferences.Apply(live)
	if got.Design != design.Material || !got.Roles.Dark || got.Colours.String() != "wallpaper" {
		t.Fatalf("invalid style lost valid choices: %+v", got)
	}
}

func TestAppearanceKeepsUnownedDesktopSettings(t *testing.T) {
	desktop(t)
	live := Read(Choice{})
	live.Gloss, live.ReduceMotion = false, true
	preferences := Preferences{Choice: Choice{Design: "adwaita"}}
	got := preferences.Apply(live)
	if got.Design != design.Adwaita || got.Gloss || !got.ReduceMotion || got.Roles.Dark != live.Roles.Dark {
		t.Fatal("choosing a design discarded unowned desktop settings")
	}
	reduce := false
	preferences.ReduceMotion = &reduce
	if preferences.Apply(live).ReduceMotion {
		t.Fatal("an explicit motion preference could not override reduced motion")
	}
	if !live.ReduceMotion || live.Design != design.Material {
		t.Fatal("app preferences mutated the desktop reading")
	}
}
