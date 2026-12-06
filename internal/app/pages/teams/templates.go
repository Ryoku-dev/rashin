package teams

import (
	"gioui.org/layout"

	"github.com/Ryoku-dev/rashin/internal/app/env"
	"github.com/Ryoku-dev/rashin/internal/app/look"
	"github.com/Ryoku-dev/rashin/internal/app/pages/teamsui"
	"github.com/Ryoku-dev/rashin/internal/protocol"
)

// the ready-made teams as rows in the draft, grouped by level, the one it started from selected; picking one fills the form
type templateRows struct {
	rows teamsui.FlatRows
}

func (t *templateRows) layoutPick(gtx layout.Context, e *env.Env, templates []protocol.TeamTemplate, picked string, pick func(protocol.TeamTemplate)) layout.Dimensions {
	th := e.Theme
	if len(templates) == 0 {
		return look.SkeletonRows(gtx, th, 5, true)
	}
	return teamsui.LayoutGroups(gtx, th, templates, func(gtx layout.Context, template protocol.TeamTemplate) layout.Dimensions {
		row := t.rows.Row(template.ID)
		if row.Clicked(gtx) && template.ID != picked {
			pick(template)
		}
		content := teamsui.RowContent{Title: template.Name, Facts: teamsui.TemplateLine(template)}
		return row.Layout(gtx, th, content, template.ID == picked)
	})
}
