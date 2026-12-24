package media

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// MediaDevice is one device; IDs are unique within a kind.
type MediaDevice struct {
	ID, Name string
}

// MediaDevices are the caller's lists; nil hides that kind.
type MediaDevices struct {
	Microphones, Cameras, Speakers []MediaDevice
}

// DeviceSelection holds each kind's chosen ID; empty is none.
type DeviceSelection struct {
	Microphone, Camera, Speaker string
}

// deviceKind is one row's icon, message and fields.
type deviceKind struct {
	icon *ui.SVG
	key  string
	list func(MediaDevices) []MediaDevice
	id   func(*DeviceSelection) *string
}

// DeviceSelector chooses a microphone, camera and speaker.
func DeviceSelector(sel *ui.Signal[DeviceSelection], devices func() MediaDevices) ui.Element {
	need(sel, "mujica: DeviceSelector requires non-nil value signal")
	need(devices, "mujica: DeviceSelector requires non-nil devices")
	col := ui.Column().Role(ui.RoleGroup).Label(core.Msg("device_selector.label"))
	col.Style(s.Gap(core.Density().Unit() * 3))
	return col.Children(func() {
		deviceRow(col, sel, devices, deviceKind{core.MediaMic, "device_selector.microphone",
			func(d MediaDevices) []MediaDevice { return d.Microphones }, func(v *DeviceSelection) *string { return &v.Microphone }})
		deviceRow(col, sel, devices, deviceKind{core.MediaCamera, "device_selector.camera",
			func(d MediaDevices) []MediaDevice { return d.Cameras }, func(v *DeviceSelection) *string { return &v.Camera }})
		deviceRow(col, sel, devices, deviceKind{core.MediaSpeaker, "device_selector.speaker",
			func(d MediaDevices) []MediaDevice { return d.Speakers }, func(v *DeviceSelection) *string { return &v.Speaker }})
	})
}

func deviceRow(root ui.Element, sel *ui.Signal[DeviceSelection], devices func() MediaDevices, kind deviceKind) {
	k, u := core.Tokens(), core.Density().Unit()
	list := func() []MediaDevice { return kind.list(devices()) }
	chosen := func() string {
		v := sel.Get()
		return *kind.id(&v)
	}
	options := ui.NewMemoFunc(func() []input.SelectOption[string] {
		all := list()
		out := make([]input.SelectOption[string], len(all))
		for i, d := range all {
			if d.ID == "" {
				panic("mujica: DeviceSelector device without an ID")
			}
			for _, o := range out[:i] {
				if o.Value == d.ID {
					panic("mujica: DeviceSelector duplicate device ID " + d.ID)
				}
			}
			out[i] = input.SelectOption[string]{Value: d.ID, Label: d.Name}
		}
		return out
	}, nil)
	ui.Effect(func() {
		all, id := options.Get(), chosen()
		if list() == nil {
			return
		}
		if _, ok := input.SelectLabel(all, id); id != "" && !ok {
			panic("mujica: DeviceSelector selection " + id + " is not in its list")
		}
	})
	name, none, choose := core.Msg(kind.key), core.Msg("device_selector.none"), core.Msg("device_selector.choose")
	ui.Show(func() bool { return list() != nil }, func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Icon(kind.icon).Style(s.Size(16, 16), s.TextColor(k.TextMuted))
			ui.Text(name).Style(s.Width(96), s.SingleLine(true))
			id := mirror(chosen)
			ui.DynamicOn(func() bool { return len(options.Get()) == 0 }, func(empty bool) {
				hint := choose
				if empty {
					hint = none
				}
				el := input.Select(id, options.Get, input.SelectOptions{Label: name, Placeholder: hint, Empty: none})
				el.Disabled(empty)
				el.OnChange(func() {
					v := sel.Peek()
					*kind.id(&v) = id.Peek()
					if v != sel.Peek() {
						sel.Set(v)
						slog.Debug("mujica: device_selector changed", "selection", v)
						root.SetChanged()
					}
				})
			})
		})
	})
}
