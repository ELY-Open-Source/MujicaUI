package core

import (
	"fmt"
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

var iconAction = s.Of(
	s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Radius(theme.ControlRadius), s.TextColor(s.Palette.TextMuted),
	s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	s.Pressed(s.Background(s.Palette.Selection), s.TextColor(s.Palette.Text)))

// IconAction is a square, borderless button showing icon, named label; a click runs onClick.
func IconAction[I ui.SVGValue, L ui.StringValue](icon I, label L, onClick func()) ui.Element {
	const unnamed = "mujica: IconAction requires non-empty label"
	name, fixed := Str(label), reflect.TypeOf(label).Kind() == reflect.String
	if missing(label) || fixed && name() == "" {
		panic(unnamed)
	}
	bare := func() string { return fmt.Sprintf("mujica: IconAction %s requires non-nil icon", name()) }
	if missing(icon) {
		panic(bare())
	}
	if onClick == nil {
		panic("mujica: IconAction " + name() + " requires non-nil onClick")
	}
	var follow func() *ui.SVG
	switch x := any(icon).(type) {
	case func() *ui.SVG:
		follow = x
	case interface{ Get() *ui.SVG }:
		follow = x.Get
	}
	b := ui.ButtonBase().Style(iconAction).OnClick(onClick).Children(func() {
		var mark ui.Element
		if follow == nil {
			mark = ui.Icon(icon)
		} else {
			mark = ui.Icon(func() *ui.SVG {
				svg := follow()
				if svg == nil {
					panic(bare())
				}
				return svg
			})
		}
		mark.Style(s.Size(16, 16))
	})
	if fixed {
		return b.Label(label)
	}
	return b.Label(func() string {
		text := name()
		if text == "" {
			panic(unnamed)
		}
		return text
	})
}
