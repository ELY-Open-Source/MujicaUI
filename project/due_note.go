package project

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// projectNote is a due text with its look.
type projectNote struct {
	text, icon string
	fg         s.Color
}

// projectDueNote shows a date note with an icon; met replaces it when done holds and is set.
func projectDueNote(due, today func() core.Date, done func() bool, met string) {
	k := core.Tokens()
	d := core.Density()
	ui.DynamicOn(func() projectNote {
		finished := done != nil && done()
		text, late := projectDueText(due(), today(), finished)
		switch {
		case finished && met != "":
			return projectNote{met, "circle-check", k.Success}
		case late:
			return projectNote{text, "triangle-alert", k.Danger}
		}
		return projectNote{text, "calendar", k.TextMuted}
	}, func(n projectNote) {
		if n.text == "" {
			return
		}
		ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center), s.TextColor(n.fg)).Role(ui.RoleStatus).Children(func() {
			ui.Icon(icons.Must(n.icon)).Style(s.Size(14, 14))
			ui.Text(n.text).Style(s.FontSize(core.FontSize(theme.CaptionSize)))
		})
	})
}
