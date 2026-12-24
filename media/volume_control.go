package media

import (
	"fmt"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// VolumeControl sets volume in 5% steps and toggles muted.
func VolumeControl(volume *ui.Signal[float64], muted *ui.Signal[bool]) ui.Element {
	need(volume, "mujica: VolumeControl requires non-nil value signal")
	need(muted, "mujica: VolumeControl requires non-nil value signal")
	ui.Effect(func() {
		if v := volume.Get(); v < 0 || v > 1 || math.IsNaN(v) {
			panic("mujica: VolumeControl volume outside 0..1")
		}
	})
	row := ui.Row().Role(ui.RoleGroup).Label(core.Msg("volume_control.label"))
	row.Style(s.Gap(core.Density().Unit()), s.Align(s.Center))
	report := func() {
		slog.Debug("mujica: volume changed", "volume", volume.Peek(), "muted", muted.Peek())
		row.SetChanged()
	}
	flip := func() {
		muted.Set(!muted.Peek())
		report()
	}
	row.OnShortcut(0, ui.KeyM, flip)
	mute, unmute := core.Msg("volume_control.mute"), core.Msg("volume_control.unmute")
	silent := func() bool { return muted.Get() || volume.Get() == 0 }
	return row.Children(func() {
		icon := func() *ui.SVG {
			if silent() {
				return core.MediaMute
			}
			return core.MediaVolume
		}
		label := func() string {
			if silent() {
				return unmute
			}
			return mute
		}
		MediaToggleAction(icon, label, muted.Get, flip)
		last := volume.Peek()
		ui.Watch(volume.Get, func(v, _ float64) { last = v })
		el := input.Slider(volume, input.SliderOptions{Min: 0, Max: 1, Step: 0.05, ShowValue: true, Label: core.Msg("volume_control.label"),
			Format: func(v float64) string { return fmt.Sprintf("%d%%", int(math.Round(v*100))) }})
		el.Style(s.Width(120))
		el.OnChange(func() {
			// Raising the volume while muted unmutes, as players do.
			if muted.Peek() && volume.Peek() > last {
				muted.Set(false)
			}
			last = volume.Peek()
			report()
		})
	})
}
