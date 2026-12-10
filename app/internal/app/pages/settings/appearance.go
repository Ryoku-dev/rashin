package settings

import (
	"slices"

	"gioui.org/layout"

	"github.com/ryoku-dev/ryoku/docs/lithic/library/go/design"
	"github.com/ryoku-dev/ryoku/docs/lithic/library/go/kit"
	"github.com/ryoku-dev/ryoku/docs/lithic/library/go/palette"
	"ryoku-i18n"

	"ryoku/oni/app/internal/app/env"
	"ryoku/oni/app/internal/app/look"
	"ryoku/oni/app/internal/app/state"
)

// Ryoku owns the shared look when installed; elsewhere these controls change
// only Ryoni's preferences. Every design still wears Lithic's roles and cuts.
type appearancePanel struct {
	style                 kit.Plaque
	design, mode, colours look.Select
	motion                kit.Toggle
	zoom                  kit.Stepper
}

// the style the window wears now, in a few words: its design, its colours, light or dark
func styleSummary(th *look.Theme) string {
	desk := th.Desktop
	style := i18n.T("Lithic")
	switch desk.Design {
	case design.Material:
		style = i18n.T("Material")
	case design.Adwaita:
		style = i18n.T("Adwaita")
	case design.Fluent:
		style = i18n.T("Fluent")
	}
	colours := i18n.T("Ryoku colours")
	if desk.Colours == palette.Wallpaper {
		colours = i18n.T("wallpaper colours")
	}
	mode := i18n.T("light")
	if th.R.Dark {
		mode = i18n.T("dark")
	}
	return look.Clauses(style, colours, mode)
}

func (p *Page) layoutAppearance(gtx layout.Context, e *env.Env) layout.Dimensions {
	th := e.Theme
	a := &p.appearance
	var rows []look.Setting
	if e.SharedStyle {
		a.style.Kind, a.style.Small, a.style.Label, a.style.Icon = kit.PlaqueQuiet, true, i18n.T("Open Style"), look.Icon.OpenInNew
		if a.style.Clicked(gtx) {
			openStyle(e)
		}
		rows = append(rows, look.Setting{
			Title:   i18n.T("Style"),
			Detail:  i18n.Tf("%s, set for every Ryoku app in Ryoku Settings", styleSummary(th)),
			Control: func(gtx layout.Context) layout.Dimensions { return a.style.Layout(gtx, th.Theme) },
		})
	} else {
		rows = a.ownRows(e)
	}
	a.zoom.Value, a.zoom.Min, a.zoom.Max, a.zoom.Step, a.zoom.Unit = e.Zoom, state.MinZoom, state.MaxZoom, state.ZoomStep, i18n.T("%")
	rows = append(rows, look.Setting{
		Title:   i18n.T("Zoom"),
		Detail:  i18n.T("Ctrl + and Ctrl - change it anywhere, Ctrl 0 sets it back"),
		Changed: p.changed.zoom,
		Reset:   func() { e.SetZoom(state.DefaultZoom) },
		Control: func(gtx layout.Context) layout.Dimensions {
			dimensions := a.zoom.Layout(gtx, th.Theme)
			if a.zoom.Changed() {
				e.SetZoom(a.zoom.Value)
			}
			return dimensions
		},
	})
	return group(th, i18n.T("Look"), "", rows, nil)(gtx)
}

func (a *appearancePanel) ownRows(e *env.Env) []look.Setting {
	th := e.Theme
	preferences := e.Appearance
	set := func(change func(*look.Preferences)) {
		change(&preferences)
		e.SetAppearance(preferences)
	}
	mode := "light"
	if th.R.Dark {
		mode = "dark"
	}
	a.motion.Value = th.Desktop.ReduceMotion
	return []look.Setting{
		{
			Title: i18n.T("Style"), Detail: i18n.T("The design Ryoni wears, only in this app"),
			Changed: preferences.Design != "", Reset: func() { set(func(p *look.Preferences) { p.Design = "" }) },
			Control: appearanceSelect(e, &a.design, i18n.T("Style"),
				[]string{"lithic", "material", "adwaita", "fluent"},
				[]string{i18n.T("Lithic"), i18n.T("Material"), i18n.T("Adwaita"), i18n.T("Fluent")},
				th.Desktop.Design.String(), func(value string) { set(func(p *look.Preferences) { p.Design = value }) }),
		},
		{
			Title: i18n.T("Light or dark"), Detail: i18n.T("Change the app without changing the desktop"),
			Changed: preferences.Mode != "" && preferences.Mode != "follow", Reset: func() { set(func(p *look.Preferences) { p.Mode = "" }) },
			Control: appearanceSelect(e, &a.mode, i18n.T("Light or dark"),
				[]string{"light", "dark"}, []string{i18n.T("Light"), i18n.T("Dark")}, mode,
				func(value string) { set(func(p *look.Preferences) { p.Mode = value }) }),
		},
		{
			Title: i18n.T("Colours"), Detail: i18n.T("Ryoku's signature or the shared wallpaper palette"),
			Changed: preferences.Colours != "", Reset: func() { set(func(p *look.Preferences) { p.Colours = "" }) },
			Control: appearanceSelect(e, &a.colours, i18n.T("Colours"),
				[]string{"ryoku", "wallpaper"}, []string{i18n.T("Ryoku colours"), i18n.T("Wallpaper colours")},
				th.Desktop.Colours.String(), func(value string) { set(func(p *look.Preferences) { p.Colours = value }) }),
		},
		{
			Title: i18n.T("Reduce motion"), Detail: i18n.T("Keep the app's transitions still"),
			Changed: preferences.ReduceMotion != nil, Reset: func() { set(func(p *look.Preferences) { p.ReduceMotion = nil }) },
			Control: func(gtx layout.Context) layout.Dimensions {
				return namedSwitch(gtx, th, i18n.T("Reduce motion"), &a.motion, func(on bool) {
					set(func(p *look.Preferences) { p.ReduceMotion = &on })
				})
			},
		},
	}
}

func appearanceSelect(e *env.Env, selection *look.Select, name string, values, labels []string, current string, changed func(string)) layout.Widget {
	selection.Label, selection.Form = name, look.SelectQuiet
	return func(gtx layout.Context) layout.Dimensions {
		dimensions := selection.Layout(gtx, e.Theme, e.Overlays, labels, slices.Index(values, current))
		if index, ok := selection.Changed(); ok {
			changed(values[index])
		}
		return dimensions
	}
}
