package input

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// BulkActionBar shows while selected > 0 with the count, actions and a clear button; OnChange hears a clear, which the caller carries out.
func BulkActionBar(selected func() int, actions func()) ui.Element {
	if selected == nil {
		panic("mujica: BulkActionBar requires non-nil selected")
	}
	n := ui.NewMemo(func() int {
		n := selected()
		if n < 0 {
			panic(fmt.Sprintf("mujica: BulkActionBar selected %d is negative", n))
		}
		return n
	})
	k, d, c := core.Tokens(), core.Density(), ui.Current()
	u := d.Unit()
	count := func() string { return fmt.Sprintf(core.Msg("bulk_action_bar.selected"), n.Get()) }
	shown := ui.NewMemo(func() bool { return n.Get() > 0 })
	ui.Watch(n.Get, func(now, _ int) {
		if now > 0 {
			c.Announce(count())
		}
	})
	// Hidden, so that it takes no gap while nothing is selected.
	root := ui.Column().Hidden(func() bool { return !shown.Get() })
	clear := func() {
		slog.Debug("mujica: bulk_action_bar clear", "selected", n.Peek())
		root.SetChanged()
	}
	return root.Children(func() {
		ui.Show(shown, func() {
			bar := ui.Row().Style(core.OverlayStyle(), s.Gap(u*3), s.Padding(u*2, u*2, u*2, u*4), s.MinHeight(d.ControlHeight()+4*u)).
				Role(ui.RoleToolbar).Label(count).OnShortcut(0, ui.KeyEscape, clear)
			bar.Children(func() {
				ui.Text(count).Style(s.FontWeight(s.Bold), s.TextColor(k.Text), s.SingleLine(true))
				ui.Box().Style(s.Width(theme.BorderWidth), s.Height(u*5), s.Background(k.Border)).Role(ui.RoleNone)
				ui.Row().Style(s.Gap(u*2), s.Grow(1)).Children(func() {
					if actions != nil {
						actions()
					}
				})
				Button(core.Msg("bulk_action_bar.clear"), clear, ButtonOptions{
					Variant: func() ButtonVariant { return Ghost },
					Icon:    func() *ui.SVG { return icons.Must("x") },
				})
			})
		})
	})
}
