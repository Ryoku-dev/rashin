package look

import (
	"os/exec"

	"github.com/ryoku-dev/ryoku/docs/lithic/library/go/palette"
)

// Preferences override only the app's reading, never the desktop's files.
// An absent field keeps following the shared palette, including legacy paths.
type Preferences struct {
	Choice
	ReduceMotion *bool `json:"reduceMotion,omitempty"`
}

// Normalize leaves unknown choices following the desktop instead.
func (p Preferences) Normalize() Preferences {
	if (Choice{Mode: p.Mode}).Validate() != nil {
		p.Mode = ""
	}
	if (Choice{Design: p.Design}).Validate() != nil {
		p.Design = ""
	}
	if (Choice{Colours: p.Colours}).Validate() != nil {
		p.Colours = ""
	}
	return p
}

// Apply reuses Choice's Lithic palette resolution, preserving unowned parts
// of the desktop reading. Call only when the reading or preferences change.
func (p Preferences) Apply(desktop palette.Desktop) palette.Desktop {
	desktop = readChoice(p.Choice, desktop)
	if p.ReduceMotion != nil {
		desktop.ReduceMotion = *p.ReduceMotion
	}
	return desktop
}

// SharedStyleAvailable requires the actual settings launcher. Legacy Ryoku
// config alone is not evidence of a Ryoku desktop: Oni shares those paths.
func SharedStyleAvailable() bool {
	_, err := exec.LookPath("ryoku-shell")
	return err == nil
}
