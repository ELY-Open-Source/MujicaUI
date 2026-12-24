package chat

import (
	"log/slog"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// StopGeneratingButtonOptions configure a StopGeneratingButton.
type StopGeneratingButtonOptions struct {
	// Generating shows the button; it hides once generation ends. Nil is not generating.
	Generating func() bool
}

// StopGeneratingButton asks to stop generating; Mod+. does too.
func StopGeneratingButton(onStop func(), opts StopGeneratingButtonOptions) ui.Element {
	if onStop == nil {
		panic("mujica: StopGeneratingButton requires non-nil onStop")
	}
	k := core.Tokens()
	d := core.Density()
	mods := ui.Ctrl
	if runtime.GOOS == "darwin" {
		mods = ui.Cmd
	}
	root := ui.Row().Style(s.NoShrink(true))
	off := core.Disabled(root)
	stop := func() {
		if !off() {
			slog.Debug("mujica: stop_generating_button stop")
			onStop()
		}
	}
	return root.Children(func() {
		ui.Show(func() bool { return opts.Generating != nil && opts.Generating() }, func() {
			ui.Shortcut(mods, ui.KeyPeriod, stop)
			b := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.MinHeight(max(theme.MinHitSize, d.ControlHeight()-4)),
				s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*2), s.Radius(theme.ControlRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth),
				s.BorderColor(k.ControlBorder), s.Hover(s.Background(k.SurfaceHover)), core.ColorFade).Label(core.Msg("stop_generating_button.stop"))
			b.OnClick(stop)
			b.Children(func() {
				ui.Box().Style(s.Size(10, 10), s.NoShrink(true), s.Background(k.Text), s.Radius(1))
				ui.Text(core.Msg("stop_generating_button.stop")).Style(s.SingleLine(true))
				display.Kbd([]string{"Mod", "."})
			})
		})
	})
}
