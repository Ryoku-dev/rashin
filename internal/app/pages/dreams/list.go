package dreams

import (
	"gioui.org/layout"

	"github.com/Ryoku-dev/rashin/internal/app/env"
	"github.com/Ryoku-dev/rashin/internal/app/look"
)

// List leaves the sidebar's list empty: the dreams stand as rows in the page itself, beside the one selected.
func (p *Page) List(gtx layout.Context, e *env.Env) look.ListDimensions {
	return look.ListDimensions{}
}
