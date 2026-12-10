package shell

import (
	"image"
	"testing"

	"github.com/ryoku-dev/ryoku/docs/lithic/library/go/design"

	"ryoku/oni/app/internal/app/look"
	"ryoku/oni/app/internal/app/state"
)

func TestAppearanceSavedChoiceAppliesAtStandaloneStartup(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	preferences := look.Preferences{Choice: look.Choice{Design: "fluent", Mode: "light", Colours: "ryoku"}}
	stage := newStage(t, image.Pt(1440, 900), Options{Preferences: state.AppPreferences{Appearance: preferences}})
	desktop := stage.runtime.Theme().Desktop
	if desktop.Design != design.Fluent || desktop.Roles.Dark || desktop.Colours.String() != "ryoku" {
		t.Fatalf("saved appearance opened as %s on %s, dark %v", desktop.Design, desktop.Colours, desktop.Roles.Dark)
	}
}
